package reconcile

import (
	"daisy/internal/swarm/declare"
	"errors"
	"fmt"
	iofs "io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"daisy/internal/gitx"
)

// The prompt's # Job (section 7.8, The prompt): a prompt on an issue
// carries pointers into the job's workspace, mounted at MemoryMount, and
// a few lines of summary in place of the bodies the workspace holds.

// memory is what # Job points to in the job's workspace beyond the plan,
// as readMemory read it at the launch, so that Render reads no file.
type memory struct {
	slice      int    // the slice the Slice, Report, Rounds and Check lines name; 0 for none
	repo       string // its repository
	sliceFile  bool   // slices/<slice>/slice.md is there
	builder    int64  // builder.md's bytes, when hasBuilder
	hasBuilder bool   // builder.md is there
	report     string // the run of the worker's newest report on the slice, its texts/ file there
	rounds     int    // the slice's completed rounds, its rounds/ files
	lastRound  int    // the latest round's number, its file rounds/<lastRound>.md
	latest     string // the latest round, `<r> on <short sha>: <verdicts>, <b> blocking`
	check      bool   // checks/<head>.log is there for the current pull request's head
	kept       []string
	noPlanFile bool // plan.md is not there, the plan read in memory from the runs (runOutputs.JobPlan)
}

// readMemory reads, from the job's workspace through runOutputs, what the
// run's # Job points to (section 7.8, The prompt, by role): for the
// worker and the reviewers, the slice they work on; the builder plan;
// the worker's newest report; the slice's rounds; the failed check of the
// current head; for the architect, each slice's kept commit. A file that
// is not there names nothing and its line is left out; one there that
// cannot be read, or is not Daisy's, is the error, the job's own
// (unusableError).
func (l *Launch) readMemory() error {
	l.mem = memory{}
	if l.Batch != nil {
		return nil
	}
	if _, planned := l.PlanText(); planned {
		sz, err := l.size("plan.md")
		if err != nil {
			return err
		}
		l.mem.noPlanFile = sz < 0
	}
	if l.Role == declare.OwnerRole {
		return nil
	}
	cur, open := l.current()
	switch l.Role {
	case declare.WorkerRole:
		l.mem.slice, l.mem.repo, _ = l.WorkerSlice()
	case declare.ArchitectRole:
		if open {
			l.mem.slice = sliceOf(cur, l.N)
		}
	default:
		l.mem.slice, l.mem.repo = sliceOf(cur, l.N), cur.Repo
	}
	var err error
	if l.mem.builder, err = l.size("builder.md"); err != nil {
		return err
	}
	l.mem.hasBuilder = l.mem.builder >= 0
	if l.Role == declare.ArchitectRole {
		if l.mem.kept, err = l.keptLines(); err != nil {
			return err
		}
	} else if _, planned := l.PlanText(); planned {
		sz, err := l.size(path.Join("slices", itoa(l.mem.slice), "slice.md"))
		if err != nil {
			return err
		}
		l.mem.sliceFile = sz >= 0
	}
	if l.mem.slice == 0 || !open {
		return nil
	}
	if l.Role != declare.ArchitectRole {
		if _, m, ok := l.newestReport(cur); ok {
			run := outputRun(l.N, m)
			if sz, err := l.size(path.Join("texts", run+".md")); err != nil {
				return err
			} else if sz >= 0 {
				l.mem.report = run
			}
		}
	}
	if err := l.readRounds(); err != nil {
		return err
	}
	sz, err := l.size(path.Join("checks", cur.HeadSHA+".log"))
	l.mem.check = sz >= 0
	return err
}

// size is the bytes of the job's workspace file rel, -1 when it is not
// there; a file there that cannot be read is the error, the job's own.
func (j *Job) size(rel string) (int64, error) {
	fi, err := j.Outputs.FS.Lstat(j.memoryPath(rel))
	if errors.Is(err, iofs.ErrNotExist) {
		return -1, nil
	}
	if err != nil {
		return -1, workspaceUnusable(j.N, rel, 0, err)
	}
	return fi.Size(), nil
}

// memoryPath is the host path of the job's workspace file rel.
func (j *Job) memoryPath(rel string) string {
	return j.Outputs.State.Job(j.N, filepath.FromSlash(rel))
}

var (
	roundFile    = regexp.MustCompile(`^([1-9][0-9]*)\.md$`)
	roundHeading = regexp.MustCompile(`^# Round ([1-9][0-9]*) on ([0-9A-Za-z]+)$`)
	roundReview  = regexp.MustCompile(`^## (adversary|sympathetic), run [1-9][0-9]*: (approve|request-changes|comment)$`)
)

// readRounds counts the slice's completed rounds, the files of its
// rounds/ directory, and summarises the latest from its file (section
// 7.8, A round's file): its head, each review's verdict and the
// [blocking] lines of its reviews (its diff's lines, each beginning
// with a diff's mark, are neither).
func (l *Launch) readRounds() error {
	rel := path.Join("slices", itoa(l.mem.slice), "rounds")
	entries, err := l.Outputs.FS.ReadDir(l.memoryPath(rel))
	if errors.Is(err, iofs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return workspaceUnusable(l.N, rel, 0, err)
	}
	latest := 0
	for _, e := range entries {
		if m := roundFile.FindStringSubmatch(e.Name()); m != nil {
			r, _ := strconv.Atoi(m[1])
			l.mem.rounds, latest = l.mem.rounds+1, max(latest, r)
		}
	}
	if latest == 0 {
		return nil
	}
	file := path.Join(rel, itoa(latest)+".md")
	b, err := l.Outputs.FS.ReadFile(l.memoryPath(file))
	if err != nil {
		return workspaceUnusable(l.N, file, 0, err)
	}
	lines := strings.Split(string(b), "\n")
	h := roundHeading.FindStringSubmatch(lines[0])
	if h == nil || h[1] != itoa(latest) {
		return workspaceUnusable(l.N, file, 0, errors.New("not a round's file: its first line is not `# Round <r> on <sha>`"))
	}
	var verdicts []string
	blocking := 0
	for _, line := range lines[1:] {
		if m := roundReview.FindStringSubmatch(line); m != nil {
			verdicts = append(verdicts, m[1]+" "+m[2])
		} else if strings.HasPrefix(line, "[blocking]") {
			blocking++
		}
	}
	l.mem.lastRound = latest
	l.mem.latest = fmt.Sprintf("%d on %s: %s, %d blocking", latest, gitx.Short(h[2]), strings.Join(verdicts, ", "), blocking)
	return nil
}

// keptLines is the architect's Kept lines: a line per slice whose kept
// file is there, `slice <s>: <short sha>, worker run <k>`, by slice.
func (j *Job) keptLines() ([]string, error) {
	entries, err := j.Outputs.FS.ReadDir(j.memoryPath("slices"))
	if errors.Is(err, iofs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, workspaceUnusable(j.N, "slices", 0, err)
	}
	var sls []int
	for _, e := range entries {
		if s, err := strconv.Atoi(e.Name()); err == nil && s > 0 && itoa(s) == e.Name() {
			sls = append(sls, s)
		}
	}
	slices.Sort(sls)
	var out []string
	for _, s := range sls {
		rel := path.Join("slices", itoa(s), "kept")
		b, err := j.Outputs.FS.ReadFile(j.memoryPath(rel))
		if errors.Is(err, iofs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, workspaceUnusable(j.N, rel, 0, err)
		}
		m := keptRe.FindStringSubmatch(strings.TrimSuffix(string(b), "\n"))
		if m == nil || m[1] != itoa(j.N) {
			return nil, workspaceUnusable(j.N, rel, 0, errors.New("not one line `<n>-worker-<k> <sha>`"))
		}
		out = append(out, fmt.Sprintf("slice %d: %s, worker run %s", s, gitx.Short(m[3]), m[2]))
	}
	return out, nil
}

// jobSection is the prompt's # Job (section 7.8, The prompt): each line
// that names something, in the spec's order, but `- Plan: none: there is
// no plan.` for a job with none (the owner's left out).
func (l *Launch) jobSection() string {
	at := func(rel string) string { return MemoryMount + "/" + rel }
	lines := []string{"- Workspace: " + MemoryMount + ", read-only, kept by Daisy; the forge holds its texts for people, cut when long"}
	plan, planned := l.PlanText()
	_, pm, _ := l.Plan()
	S := max(1, len(Slices(plan)))
	switch {
	case planned && l.mem.noPlanFile: // its line names nothing: the plan is its entry in # Thread
	case planned:
		line := fmt.Sprintf("- Plan: %s, architect run %d, %s, %s", at("plan.md"), pm.Run, plural(len(plan), "byte"), plural(S, "slice"))
		if a := len(amendmentHeading.FindAllString(plan, -1)); a > 0 {
			line += ", " + plural(a, "amendment")
		}
		lines = append(lines, line)
	case l.Role != declare.OwnerRole:
		lines = append(lines, "- Plan: none: there is no plan.")
	}
	if planned && l.mem.hasBuilder {
		lines = append(lines, fmt.Sprintf("- Builder plan: %s, architect run %d, %s", at("builder.md"), pm.Run, plural(int(l.mem.builder), "byte")))
	}
	if l.mem.sliceFile {
		line := fmt.Sprintf("- Slice: %s, slice %d of %d in %s", at(path.Join("slices", itoa(l.mem.slice), "slice.md")), l.mem.slice, S, l.mem.repo)
		if ls := sliceLines(plan); l.mem.slice <= len(ls) {
			step := ls[l.mem.slice-1]
			if m := sliceRepo.FindStringSubmatch(step); m != nil {
				step = step[len(m[0]):]
			} else {
				step = step[len(sliceLine.FindString(step)):]
			}
			line += ": " + step
		}
		lines = append(lines, line)
	}
	if l.Role == declare.WorkerRole && l.Start.From != "" {
		lines = append(lines, "- Start: "+l.startLine())
	}
	if l.mem.report != "" {
		lines = append(lines, fmt.Sprintf("- Report: %s, the worker's newest report on slice %d", at("texts/"+l.mem.report+".md"), l.mem.slice))
	}
	if l.mem.rounds > 0 {
		lines = append(lines, fmt.Sprintf("- Rounds: %s/, %d completed; the latest, %s", at(path.Join("slices", itoa(l.mem.slice), "rounds")), l.mem.rounds, l.mem.latest))
	}
	if l.mem.check {
		cur, _ := l.current()
		first, _, _ := strings.Cut(l.Check, "\n")
		first = strings.Replace(first, " on "+cur.HeadSHA+": ", " on "+gitx.Short(cur.HeadSHA)+": ", 1)
		lines = append(lines, fmt.Sprintf("- Check: %s, %s", at("checks/"+cur.HeadSHA+".log"), first))
	}
	for _, k := range l.mem.kept {
		lines = append(lines, "- Kept: "+k)
	}
	if l.Role.ReadsBranches() {
		other := "other open swarm branches"
		if l.Branches == 1 {
			other = "other open swarm branch"
		}
		lines = append(lines, fmt.Sprintf("- Branches: %s/branches.md, %d %s", IOMount, l.Branches, other))
	}
	return "# Job\n\n" + strings.Join(lines, "\n")
}

// startLine is the worker's Start line after its `- Start: ` (section
// 7.8, The start): where its clone starts, and why.
func (l *Launch) startLine() string {
	st := l.Start
	cur, _ := l.current()
	_, k, _ := strings.Cut(strings.TrimPrefix(st.Kept, itoa(l.N)+"-"), "worker-")
	none := l.Cfg.Base
	if st.From == "head" {
		none = "the pull request's head " + gitx.Short(cur.HeadSHA)
	}
	switch {
	case st.From == "kept":
		return fmt.Sprintf("%s, worker run %s's kept commits", gitx.Short(st.SHA), k)
	case st.From == "moved":
		return fmt.Sprintf("the pull request's head %s, which moved past worker run %s's kept commits %s", gitx.Short(st.SHA), k, gitx.Short(st.KeptSHA))
	case st.By != "":
		return fmt.Sprintf("%s (Start: base, %s at %s); worker run %s's kept commits %s are left as they are", none, st.By, stamp(st.At), k, gitx.Short(st.KeptSHA))
	}
	return none
}

// sliceSentence is the worker's and the reviewers' Task text's direction
// to their slice (section 7.4; decision 200): with a builder plan the
// slice is the run's plan, read first, and the builder plan and the plan
// are read by section, where the slice or the Task names one; without
// one the slice is the plan's step alone, and the plan's other sections
// bear on it. Either way with the commands that list a file's "## "
// sections and read one, and, for an amended plan, the command that reads
// its amendments, which the slice may not hold; "" when there is no
// slice file (no plan).
func (l *Launch) sliceSentence() string {
	if !l.mem.sliceFile {
		return ""
	}
	slice := fmt.Sprintf("Read slice %d, %s/slices/%d/slice.md, first; ", l.mem.slice, MemoryMount, l.mem.slice)
	plan := MemoryMount + "/plan.md"
	commands := `"grep -n '^## ' <file>" lists a file's sections, and "sed -n '<first>,<last>p' <file>" reads one.`
	var out string
	if l.mem.hasBuilder {
		out = slice + "it is this run's plan. Read the builder plan, " + MemoryMount + "/builder.md, and the plan, " + plan + ", only by section, where the slice or this Task names one: " + commands
	} else {
		out = slice + "it is this run's step of the plan. Read the plan's other sections that bear on it, in " + plan + ", by section: " + commands
	}
	if text, _ := l.PlanText(); amendmentHeading.MatchString(text) {
		out += ` The plan ends with its amendments, which the slice may not hold: read them all, "sed -n '/^## Amendment /,$p' ` + plan + `", and where one differs from the slice, the amendment holds.`
	}
	return out
}
