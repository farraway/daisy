package reconcile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/state"
	"daisy/internal/testenv"
)

// jobFiles writes each file of issue n's workspace under state, as the
// collections would have written it (section 7.8, The files).
func jobFiles(t *testing.T, state state.Dir, n int, files map[string]string) {
	t.Helper()
	for rel, text := range files {
		p := state.Job(n, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const (
	keptSHA = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	// builderPlan is the builder plan of archPlan, 66 bytes.
	builderPlan = "## Slice 1\n\nBuild the library in lib.\n\n## Slice 2\n\nPin it in app.\n"
	// round1 is slice 1's first round, as writeRound writes it.
	round1 = "# Round 1 on aaa\n\nSlice 1, pull request lib#1. The round before: none.\n\n" +
		"## adversary, run 1: request-changes\n\nWhole: /job/memory/texts/1-adversary-1.md\n\n[blocking] x.go:1 wrong\n[non-blocking] y.go:2 a nit\n\n" +
		"## sympathetic, run 1: approve\n\nWhole: /job/memory/texts/1-sympathetic-1.md\n"
)

// planWorkspace is the planned fixture's workspace: the plan, its builder
// plan and slice 1's files, a completed round on aaa, the failed check of
// aaa, the worker's report, and a kept commit of worker run 2.
func planWorkspace(t *testing.T, state state.Dir) {
	jobFiles(t, state, 1, map[string]string{
		"plan.md":              archPlan,
		"builder.md":           builderPlan,
		"slices/1/slice.md":    "1. lib: the library.\n\n## Slice 1\n\nBuild the library in lib.\n",
		"slices/2/slice.md":    "2. app: the pin.\n\n## Slice 2\n\nPin it in app.\n",
		"slices/1/kept":        "1-worker-2 " + keptSHA + "\n",
		"slices/1/rounds/1.md": round1,
		"checks/aaa.log":       "make check on aaa: exit 2\n\nline 25\n",
		"texts/1-worker-1.md":  "Did it.\n\nNot established: none\n",
	})
}

// memoryJob is role's job on the planned fixture, its workspace read as
// the launch reads it (readMemory), the check of aaa failed, two other
// branches open and, for the worker, a start from worker run 2's kept
// commit.
func memoryJob(t *testing.T, role, label string) *Launch {
	t.Helper()
	f, at, pr, state := planned(t)
	planWorkspace(t, state)
	j := jobOn(f, at, pr, role, label)
	j.Outputs = runOutputs{FS: ops.Real().FS(), State: state}
	j.Check = "make check on aaa: exit 2\n\n    line 25"
	j.Branches = 2
	if role == "worker" {
		j.Start = Start{From: "kept", SHA: keptSHA, Ref: "refs/swarm-runs/1-worker-2", Kept: "1-worker-2", KeptSHA: keptSHA}
	}
	if err := j.readMemory(); err != nil {
		t.Fatal(err)
	}
	return j
}

// The worker's prompt.md, byte for byte, continuing its open pull request
// (section 7.3; 7.8, The prompt): # Repository names the workspace; # Job,
// after # Issue, points into it, every line the worker reads; no # Plan,
// no description and no report of the worker's; the latest round's
// reviews as their headings and [blocking] lines alone.
func TestRenderWorkerJob(t *testing.T) {
	j := memoryJob(t, "worker", "swarm:review-3-changes-requested")
	if _, prompt := Render(j); prompt != wantWorkerPrompt {
		t.Errorf("prompt.md:\n%s", prompt)
	}
}

const wantWorkerPrompt = `<!-- daisy-swarm prompt: acme/app#1 worker run 1, 2026-11-06T15:00:00Z -->

# Repository

- Issues: acme/app on forge.example.net
- Clone /job/work/lib: acme/lib, branch swarm/1-1, base main, no check declared
- Job workspace (read-only): /job/memory

# Issue #1: Drift check

Opened by owner, run 2, at 2026-11-06T15:01:00Z. Labels: swarm:proposal-accepted.

Brief: docs/briefs/b.md — M0

## Why

It drifts.

# Job

- Workspace: /job/memory, read-only, kept by Daisy; the forge holds its texts for people, cut when long
- Plan: /job/memory/plan.md, architect run 1, 143 bytes, 2 slices
- Builder plan: /job/memory/builder.md, architect run 1, 66 bytes
- Slice: /job/memory/slices/1/slice.md, slice 1 of 2 in lib: the library.
- Start: bbbbbbb, worker run 2's kept commits
- Report: /job/memory/texts/1-worker-1.md, the worker's newest report on slice 1
- Rounds: /job/memory/slices/1/rounds/, 1 completed; the latest, 1 on aaa: adversary request-changes, sympathetic approve, 1 blocking
- Check: /job/memory/checks/aaa.log, make check on aaa: exit 2
- Branches: /job/io/branches.md, 2 other open swarm branches

# Earlier pull requests

None.

# Pull request lib#1: #1 slice 1: Drift check

Branch swarm/1-1 into main; head aaa.

## Thread

### adversary, run 1, at 2026-11-06T15:07:00Z, on aaa: request-changes

[blocking] x.go:1 wrong

### sympathetic, run 1, at 2026-11-06T15:08:00Z, on aaa: approve

### jane at 2026-11-06T15:09:00Z, on x.go:3 at aaa

why?

# Check

make check on aaa: exit 2

    line 25
`

// The reviewers', the architect's and the owner's # Job (section 7.8,
// The prompt, by role): a reviewer's Report, Rounds and Check and no
// Start; the architect's Kept, a line per slice with a kept commit, and,
// its pull request open, Rounds and Check, but no Slice or Report; the
// owner's Workspace and Plan alone. None has # Plan; the architect's and
// the owner's # Thread show the accepted plan as its heading and pointer.
func TestRenderJobByRole(t *testing.T) {
	const (
		workspace = "# Job\n\n- Workspace: /job/memory, read-only, kept by Daisy; the forge holds its texts for people, cut when long\n- Plan: /job/memory/plan.md, architect run 1, 143 bytes, 2 slices\n"
		builder   = "- Builder plan: /job/memory/builder.md, architect run 1, 66 bytes\n"
		slice     = "- Slice: /job/memory/slices/1/slice.md, slice 1 of 2 in lib: the library.\n"
		report    = "- Report: /job/memory/texts/1-worker-1.md, the worker's newest report on slice 1\n"
		rounds    = "- Rounds: /job/memory/slices/1/rounds/, 1 completed; the latest, 1 on aaa: adversary request-changes, sympathetic approve, 1 blocking\n- Check: /job/memory/checks/aaa.log, make check on aaa: exit 2\n"
		branches  = "- Branches: /job/io/branches.md, 2 other open swarm branches\n"
		pointer   = "## architect, run 1, at 2026-11-06T15:04:00Z (the accepted plan: whole in /job/memory/plan.md)\n\n## jane at"
	)
	for _, role := range []string{"adversary", "sympathetic"} {
		_, prompt := Render(memoryJob(t, role, "swarm:review-0-ready"))
		has(t, role+"'s prompt.md", prompt, []string{"\n\n" + workspace + builder + slice + report + rounds + branches + "\n# Earlier pull requests\n",
			"Branch swarm/1-1 into main; head aaa.\n\n## Thread\n\n### jane at"},
			"# Plan", "- Start:", "- Kept:", "Did it.")
	}
	_, prompt := Render(memoryJob(t, "architect", "swarm:plan-0-posted"))
	has(t, "architect's prompt.md", prompt, []string{"\n\n" + workspace + builder + rounds + "- Kept: slice 1: bbbbbbb, worker run 2\n" + branches + "\n# Thread\n",
		pointer, "Branch swarm/1-1 into main; head aaa.\n\nDid it."},
		"- Slice:", "- Report:", "- Start:", "#### Research", "it works.")
	_, prompt = Render(memoryJob(t, "owner", "swarm:proposal-posted"))
	has(t, "owner's prompt.md", prompt, []string{"\n\n" + workspace + "\n# Thread\n", pointer}, "- Builder plan:", "- Branches:", "#### Research")
}

// A job with no plan (the fast lane): Plan says so, and no slice, builder
// plan or kept commit is pointed to; the owner's has no Plan line.
func TestRenderJobWithoutPlan(t *testing.T) {
	f, at := fixture()
	state := state.Dir(t.TempDir())
	for _, c := range []struct {
		role, label string
		want        []string
		not         []string
	}{
		{"worker", "swarm:plan-1-accepted", []string{"\n- Plan: none: there is no plan.\n- Start: main\n- Branches: /job/io/branches.md, 0 other open swarm branches\n\n# Direction\n"}, []string{"- Slice:", "# Plan"}},
		{"architect", "swarm:proposal-accepted", []string{"\n- Plan: none: there is no plan.\n- Branches: /job/io/branches.md, 1 other open swarm branch\n\n# Thread\n"}, nil},
		{"owner", "swarm:proposal-posted", []string{"cut when long\n\n# Thread\n"}, []string{"- Plan:"}},
	} {
		j := job(f, at.N, c.role, c.label)
		j.Outputs = runOutputs{FS: ops.Real().FS(), State: state}
		j.Start = Start{From: "base"}
		if c.role == "architect" {
			j.Branches = 1
		}
		if err := j.readMemory(); err != nil {
			t.Fatal(err)
		}
		_, prompt := Render(j)
		has(t, c.role+"'s prompt.md", prompt, c.want, c.not...)
	}
}

// The worker's Start line names where its clone starts and why (section
// 7.8, The start), in each of the rule's cases.
func TestRenderStartLine(t *testing.T) {
	at := time.Date(2026, 11, 6, 16, 0, 0, 0, time.UTC)
	const head = "cccccccccccccccccccccccccccccccccccccccc"
	for _, c := range []struct {
		st   Start
		open bool
		want string
	}{
		{Start{From: "kept", SHA: keptSHA, Kept: "1-worker-2", KeptSHA: keptSHA}, false, "- Start: bbbbbbb, worker run 2's kept commits\n"},
		{Start{From: "base"}, false, "- Start: main\n"},
		{Start{From: "head"}, true, "- Start: the pull request's head aaa\n"},
		{Start{From: "base", Kept: "1-worker-2", KeptSHA: keptSHA, By: "jane", At: at}, false,
			"- Start: main (Start: base, jane at 2026-11-06T16:00:00Z); worker run 2's kept commits bbbbbbb are left as they are\n"},
		{Start{From: "head", Kept: "1-worker-2", KeptSHA: keptSHA, By: "architect run 3", At: at}, true,
			"- Start: the pull request's head aaa (Start: base, architect run 3 at 2026-11-06T16:00:00Z); worker run 2's kept commits bbbbbbb are left as they are\n"},
		{Start{From: "moved", SHA: head, Ref: "refs/heads/swarm/1-1", Kept: "1-worker-2", KeptSHA: keptSHA}, true,
			"- Start: the pull request's head ccccccc, which moved past worker run 2's kept commits bbbbbbb\n"},
	} {
		f, at, pr, state := planned(t)
		if !c.open {
			if err := f.Merge(pr, "aaa"); err != nil {
				t.Fatal(err)
			}
		}
		j := job(f, at.N, "worker", "swarm:plan-1-accepted")
		if c.open {
			j = jobOn(f, at, pr, "worker", "swarm:review-3-changes-requested")
		}
		j.Outputs, j.Start = runOutputs{FS: ops.Real().FS(), State: state}, c.st
		if err := j.readMemory(); err != nil {
			t.Fatal(err)
		}
		_, prompt := Render(j)
		has(t, c.st.From+"'s prompt.md", prompt, []string{"\n" + c.want})
	}
}

// # Direction holds the maintainer's comments since the plan's newest
// basis (section 7.8, The prompt): a re-plan request the architect
// answered STANDS: is no longer direction; a comment after it is.
func TestRenderDirectionSinceStands(t *testing.T) {
	f, at := fixture()
	f.Comment(at, marker("architect", 1)+archPlan)
	f.Say(at, "jane", "Before the plan stood.")
	f.Comment(at, marker("architect", 2)+"STANDS: the slices answer it.")
	f.Say(at, "jane", "After it stood.")
	_, prompt := Render(job(f, at.N, "worker", "swarm:plan-1-accepted"))
	has(t, "prompt.md", prompt, []string{"# Direction\n\n## jane at 2026-11-06T15:07:00Z\n\nAfter it stood.\n"}, "Before the plan stood.")
}

// The worker's and the reviewers' Task texts send them to the slice
// first, then to the builder plan and the plan (section 7.4); without a
// builder plan, to the plan alone; the fast lane, to neither. The
// architect's builder sentence says that Daisy gives each worker its
// slice's step and section.
func TestTaskSendsToTheSlice(t *testing.T) {
	const withBuilder = sliceIsThePlan + ` Read the builder plan, /job/memory/builder.md, and the plan, /job/memory/plan.md, ` + bySection
	for _, c := range []struct{ role, label string }{{"worker", "swarm:review-3-changes-requested"}, {"adversary", "swarm:review-0-ready"}, {"sympathetic", "swarm:review-0-ready"}} {
		sys, _ := Render(memoryJob(t, c.role, c.label))
		has(t, c.role+"'s system.md", sys, []string{withBuilder})
	}
	j := memoryJob(t, "worker", "swarm:review-3-changes-requested")
	os.Remove(filepath.Join(string(j.Outputs.State), "jobs", "1", "builder.md"))
	if err := j.readMemory(); err != nil {
		t.Fatal(err)
	}
	sys, prompt := Render(j)
	has(t, "system.md without a builder plan", sys, []string{sliceIsTheStep}, "builder.md", "this run's plan")
	has(t, "prompt.md without a builder plan", prompt, nil, "- Builder plan:")
	f, at := fixture()
	fast := job(f, at.N, "worker", "swarm:plan-1-accepted")
	fast.Outputs = runOutputs{FS: ops.Real().FS(), State: state.Dir(t.TempDir())}
	if err := fast.readMemory(); err != nil {
		t.Fatal(err)
	}
	sys, _ = Render(fast)
	has(t, "the fast lane's system.md", sys, nil, "/job/memory/slices")
	sys, _ = Render(job(f, at.N, "architect", "swarm:proposal-accepted"))
	has(t, "architect's system.md", sys, []string{`so that it reads without the plan. Daisy gives each worker its slice's step and section. Write it whole each time you write the plan.`})
}

// The slice sentence's parts (section 7.4; decision 200): the slice is
// the run's plan, and the builder plan and the plan are read by section;
// without a builder plan the slice is the plan's step alone.
const (
	sliceIsThePlan = `Read slice 1, /job/memory/slices/1/slice.md, first; it is this run's plan.`
	bySection      = `only by section, where the slice or this Task names one: "grep -n '^## ' <file>" lists a file's sections, and "sed -n '<first>,<last>p' <file>" reads one.`
	sliceIsTheStep = `Read slice 1, /job/memory/slices/1/slice.md, first; it is this run's step of the plan. Read the plan's other sections that bear on it, in /job/memory/plan.md, by section: "grep -n '^## ' <file>" lists a file's sections, and "sed -n '<first>,<last>p' <file>" reads one.`
	readAmendments = ` The plan ends with its amendments, which the slice may not hold: read them all, "sed -n '/^## Amendment /,$p' /job/memory/plan.md", and where one differs from the slice, the amendment holds.`
)

// The worker's and the reviewers' Task, in each round and with or without
// a builder plan, says that the slice is this run's plan and sends them to
// the builder plan and the plan by section, never whole "as you need them"
// (section 7.4; decision 200).
func TestTaskTextSliceIsThePlan(t *testing.T) {
	runs := map[string]*Launch{
		"worker":                     memoryJob(t, "worker", "swarm:review-3-changes-requested"),
		"adversary":                  memoryJob(t, "adversary", "swarm:review-0-ready"),
		"sympathetic":                memoryJob(t, "sympathetic", "swarm:review-0-ready"),
		"adversary, a delta round":   delta(t, "adversary"),
		"sympathetic, a delta round": delta(t, "sympathetic"),
	}
	old := []string{"as you need them", "as you need it", "first; then the"}
	for name, j := range runs {
		task := taskOf(t, mustSys(j))
		has(t, name+"'s Task", task, []string{sliceIsThePlan + ` Read the builder plan, /job/memory/builder.md, and the plan, /job/memory/plan.md, ` + bySection}, old...)
	}
	for _, role := range []string{"worker", "adversary", "sympathetic"} {
		label := "swarm:review-0-ready"
		if role == "worker" {
			label = "swarm:review-3-changes-requested"
		}
		j := memoryJob(t, role, label)
		os.Remove(filepath.Join(string(j.Outputs.State), "jobs", "1", "builder.md"))
		if err := j.readMemory(); err != nil {
			t.Fatal(err)
		}
		task := taskOf(t, mustSys(j))
		has(t, role+"'s Task without a builder plan", task, []string{sliceIsTheStep}, append(old, "builder.md", "this run's plan", "amendments")...)
	}
}

// An amended plan's amendments are in plan.md alone, not in the slice cut
// from the accepted plan, so the worker and the reviewers are sent to
// them (section 7.4; decision 200); a plan with none says nothing of them.
func TestTaskTextSliceNamesTheAmendments(t *testing.T) {
	for _, role := range []string{"worker", "adversary", "sympathetic"} {
		label := "swarm:review-0-ready"
		if role == "worker" {
			label = "swarm:review-3-changes-requested"
		}
		j := memoryJob(t, role, label)
		has(t, role+"'s Task before an amendment", taskOf(t, mustSys(j)), nil, "amendments")
		jobFiles(t, j.Outputs.State, 1, map[string]string{"plan.md": archPlan + "\n## Amendment 1: architect run 2, 2026-11-06T15:00:00Z\n\nAMENDMENT: lib keeps its name.\n", "built": ""})
		if err := j.readPlan(); err != nil {
			t.Fatal(err)
		}
		if err := j.readMemory(); err != nil {
			t.Fatal(err)
		}
		has(t, role+"'s Task after an amendment", taskOf(t, mustSys(j)), []string{bySection + readAmendments})
	}
}

// mustSys is the run's rendered system.md.
func mustSys(j *Launch) string {
	sys, _ := Render(j)
	return sys
}

// The architect's builder sentence asks each slice's section to quote the
// Test Plan claims it meets with their numbers and to name by its heading
// any other section of the plan it relies on, so that the worker's and the
// reviewers' reads by section have a target (section 7.4; decision 200).
func TestArchitectSliceCarriesItsClaims(t *testing.T) {
	f, at := fixture()
	for _, label := range []string{"swarm:proposal-accepted", "swarm:plan-0-posted"} {
		if label == "swarm:plan-0-posted" {
			f.Comment(at, marker("architect", 1)+archPlan)
		}
		sys, _ := Render(job(f, at.N, "architect", label))
		has(t, label+": the architect's Task", taskOf(t, sys), []string{
			`bears on it), with the Test Plan claims it meets, quoted with their numbers, and the "## " heading of any other section of the plan it relies on, so that it reads without the plan.`,
		})
	}
}

// A file of the workspace # Job reads that is there and cannot be read is
// the job's own failure (section 7.7), never a line left out.
func TestReadMemoryUnusable(t *testing.T) {
	testenv.SkipAsRoot(t)
	for _, rel := range []string{"slices/1/rounds/1.md", "slices/1/kept"} {
		f, at, pr, state := planned(t)
		planWorkspace(t, state)
		os.Chmod(state.Job(1, filepath.FromSlash(rel)), 0o000)
		j := jobOn(f, at, pr, "architect", "swarm:plan-0-posted")
		j.Outputs = runOutputs{FS: ops.Real().FS(), State: state}
		err := j.readMemory()
		var u *unusableError
		if !errors.As(err, &u) || u.file != "jobs/1/"+rel {
			t.Errorf("%s unreadable: %v", rel, err)
		}
	}
}

// Each line is left out when its file is not in the job's workspace
// (section 7.8, The prompt): with no texts/ file for the report, no
// checks/ log for the head and no slice.md, the worker has no Report,
// Check or Slice line and its Task text no slice sentence; with no
// plan.md (a built job's removed, its plan read in memory from the
// runs), no Plan line and no pointer in # Thread, the plan shown as
// its entry instead.
func TestRenderJobLinesLeftOut(t *testing.T) {
	f, at, pr, state := planned(t)
	planWorkspace(t, state)
	for _, rel := range []string{"texts/1-worker-1.md", "checks/aaa.log", "slices/1/slice.md"} {
		os.Remove(state.Job(1, filepath.FromSlash(rel)))
	}
	j := jobOn(f, at, pr, "worker", "swarm:review-3-changes-requested")
	j.Outputs, j.Check = runOutputs{FS: ops.Real().FS(), State: state}, "make check on aaa: exit 2\n\n    line 25"
	if err := j.readMemory(); err != nil {
		t.Fatal(err)
	}
	sys, prompt := Render(j)
	has(t, "prompt.md", prompt, []string{"\n- Plan: /job/memory/plan.md, ", "\n- Rounds: "}, "- Report:", "- Check:", "- Slice:")
	has(t, "system.md", sys, nil, "Read slice")

	os.Remove(state.Job(1, "plan.md"))
	for _, role := range []string{"worker", "architect"} {
		j := jobOn(f, at, pr, role, map[string]string{"worker": "swarm:review-3-changes-requested", "architect": "swarm:plan-0-posted"}[role])
		j.Outputs = runOutputs{FS: ops.Real().FS(), State: state}
		if err := j.readMemory(); err != nil {
			t.Fatal(err)
		}
		_, prompt := Render(j)
		has(t, role+"'s prompt.md without plan.md", prompt, nil, "/job/memory/plan.md", "- Plan: none")
	}
	a := jobOn(f, at, pr, "architect", "swarm:plan-0-posted")
	a.Outputs = runOutputs{FS: ops.Real().FS(), State: state}
	if err := a.readMemory(); err != nil {
		t.Fatal(err)
	}
	_, prompt = Render(a)
	has(t, "architect's prompt.md without plan.md", prompt, []string{"## architect, run 1, at 2026-11-06T15:04:00Z\n\n#### Research\n"})
}

// Commits are named short wherever # Job names one (section 7.8): the
// head in Check and in a Start from the pull request's head, a round's
// head in Rounds; the latest round is the highest numbered, 10 after 9
// and 2.
func TestRenderJobShortCommits(t *testing.T) {
	const head = "dddddddddddddddddddddddddddddddddddddddd"
	f, at, pr, state := planned(t)
	f.Push(pr, head)
	planWorkspace(t, state)
	files := map[string]string{"checks/" + head + ".log": "make check on " + head + ": exit 2\n"}
	for _, r := range []int{1, 2, 9, 10} {
		files["slices/1/rounds/"+itoa(r)+".md"] = "# Round " + itoa(r) + " on " + head + "\n\n## adversary, run " + itoa(r) + ": approve\n\n## sympathetic, run " + itoa(r) + ": approve\n"
	}
	jobFiles(t, state, 1, files)
	j := jobOn(f, at, pr, "worker", "swarm:review-3-changes-requested")
	j.Outputs, j.Check = runOutputs{FS: ops.Real().FS(), State: state}, "make check on "+head+": exit 2\n\n    line 25"
	j.Start = Start{From: "head"}
	if err := j.readMemory(); err != nil {
		t.Fatal(err)
	}
	_, prompt := Render(j)
	has(t, "prompt.md", prompt, []string{"\n- Start: the pull request's head ddddddd\n",
		"\n- Rounds: /job/memory/slices/1/rounds/, 4 completed; the latest, 10 on ddddddd: adversary approve, sympathetic approve, 0 blocking\n",
		"\n- Check: /job/memory/checks/" + head + ".log, make check on ddddddd: exit 2\n"})
}

// Every member text a prompt shows is read from the job's workspace,
// texts/<run>.md, whole, never from its post (section 7.8, The prompt):
// an owner's text cut on the forge reads whole in the architect's
// # Thread, with no note; a review cut on the forge has its [blocking]
// lines listed whole, the one past the cut among them, and counted so
// in its round's line; a note a comment quotes stays as written. No Task
// text names a copy.
func TestRenderTextsFromTheWorkspace(t *testing.T) {
	note := func(run string) string { return "[truncated by Daisy; the whole output is in runs/" + run + "]" }
	f, at, pr, state := planned(t)
	f.Say(at, "jane", "Quoting:\n"+note("1-owner-9"))
	f.Comment(at, marker("owner", 4)+"Long.\n"+note("1-owner-4"))
	f.Push(pr, "bbb")
	f.Review(pr, forge.Commented, marker("adversary", 2)+"VERDICT: request-changes\n[blocking] a.go:2 seen\n"+note("1-adversary-2"))
	f.Review(pr, forge.Commented, marker("sympathetic", 2)+"VERDICT: approve\n")
	f.Push(pr, "ccc")
	planWorkspace(t, state)
	jobFiles(t, state, 1, map[string]string{
		"texts/1-owner-4.md":     "Long.\nThe rest of the owner's text.\n",
		"texts/1-adversary-2.md": "VERDICT: request-changes\n[blocking] a.go:2 seen\n" + filler + "\n[blocking] z.go:2 past the cut\n",
	})
	io := filepath.Join(state.Run("1-owner-9"), "io")
	os.MkdirAll(io, 0o755)
	os.WriteFile(filepath.Join(io, "out.md"), []byte("never read\n"), 0o644)

	arch := memoryJob(t, "architect", "swarm:plan-0-posted")
	arch.Outputs.State = state
	arch.Issue, _ = f.Issue(at.N)
	arch.Pull = thread(f, pr)
	arch.Pulls, _ = f.Pulls(at.N, []string{"swarm-bot"})
	if err := arch.readMemory(); err != nil {
		t.Fatal(err)
	}
	sys, prompt := Render(arch)
	has(t, "architect's prompt.md", prompt, []string{"\n\nLong.\nThe rest of the owner's text.\n", "Quoting:\n" + note("1-owner-9") + "\n",
		", on bbb: request-changes\n\n[blocking] a.go:2 seen\n[blocking] z.go:2 past the cut\n"},
		note("1-owner-4"), "outputs", "never read", note("1-adversary-2"))
	has(t, "architect's system.md", sys, nil, "60,000", "outputs")

	adv := memoryJob(t, "adversary", "swarm:review-0-ready")
	adv.Outputs.State = state
	adv.Issue, _ = f.Issue(at.N)
	adv.Pull = thread(f, pr)
	adv.Pulls, _ = f.Pulls(at.N, []string{"swarm-bot"})
	if err := adv.readMemory(); err != nil {
		t.Fatal(err)
	}
	_, prompt = Render(adv)
	has(t, "adversary's prompt.md", prompt, []string{"- round on aaa: 1 blocking, revised in bbb\n",
		", on bbb: request-changes\n\n[blocking] a.go:2 seen\n[blocking] z.go:2 past the cut\n"}, "truncated", "outputs")
}

// A text file of the workspace a prompt shows that is there and cannot
// be read is the job's own failure (section 7.7), the run not launched.
func TestReadTextUnusable(t *testing.T) {
	testenv.SkipAsRoot(t)
	f, at, pr, state := planned(t)
	planWorkspace(t, state)
	jobFiles(t, state, 1, map[string]string{"texts/1-adversary-1.md": "VERDICT: request-changes\n[blocking] x.go:1 wrong\n"})
	os.Chmod(state.Job(1, "texts", "1-adversary-1.md"), 0o000)
	j := jobOn(f, at, pr, "worker", "swarm:review-3-changes-requested")
	j.Outputs = runOutputs{FS: ops.Real().FS(), State: state}
	if err := j.readMemory(); err != nil {
		t.Fatal(err)
	}
	Render(j)
	var u *unusableError
	if err := j.TextErr(); !errors.As(err, &u) || u.file != "jobs/1/texts/1-adversary-1.md" {
		t.Errorf("an unreadable text: %v", err)
	}
}

// # Job's Plan line counts the amendments plan.md holds (section 7.8,
// The prompt): `, <a> amendments` after the slices, in the singular for
// one, left out for none.
func TestJobPlanLineCountsAmendments(t *testing.T) {
	const one = "\n## Amendment 1: architect run 2, 2026-11-10T09:00:00Z\n\nAMENDMENT: claim 1 is 90%.\n"
	const two = "\n## Amendment 2: architect run 3, 2026-11-10T10:00:00Z\n\nAMENDMENT: lib keeps its name.\n"
	for _, tc := range []struct{ plan, want string }{
		{archPlan, "143 bytes, 2 slices\n"},
		{archPlan + one, "226 bytes, 2 slices, 1 amendment\n"},
		{archPlan + one + two, "313 bytes, 2 slices, 2 amendments\n"},
	} {
		f, at, pr, state := planned(t)
		planWorkspace(t, state)
		jobFiles(t, state, 1, map[string]string{"plan.md": tc.plan, "built": ""})
		j := jobOn(f, at, pr, "worker", "swarm:review-3-changes-requested")
		j.Outputs = runOutputs{FS: ops.Real().FS(), State: state}
		if err := j.readPlan(); err != nil {
			t.Fatal(err)
		}
		if err := j.readMemory(); err != nil {
			t.Fatal(err)
		}
		_, prompt := Render(j)
		has(t, "prompt.md", prompt, []string{"\n- Plan: /job/memory/plan.md, architect run 1, " + tc.want})
	}
}
