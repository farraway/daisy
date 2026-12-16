package reconcile

import (
	"bytes"
	"errors"
	"fmt"
	iofs "io/fs"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/provider"
	"daisy/internal/swarm/runner"
)

// launch prepares and starts the run of l (section 7.1): for the worker,
// its slice's repository resolved first; its directory and prompt files,
// read back; the clones; the credential; the argv and the result's first
// lines. It reports whether a container started, and once it has written
// the in-progress stage l.Label is that stage. A run that cannot launch is
// recorded and collected at once; none is made when no slot is free.
func (s *Swarm) launch(l *Launch, running []runner.Running) (bool, error) {
	fs := s.O.FS()
	// The entry the run launches on, the persona or a fallback (section
	// 7.10, The fallback); with none, the role waits, nothing made or
	// posted.
	capacity, err := ReadCapacity(fs, s.state())
	if err != nil {
		return false, err
	}
	var on bool
	if l.RunsOn, on, err = s.runsOn(l, capacity); err != nil || !on {
		return false, err
	}
	r := Run{Dir: s.state().Run(fmt.Sprintf("%d-%s-%d", l.N, l.Role, l.K)), N: l.N, K: l.K, Role: l.Role}
	ioDir := filepath.Join(r.Dir, "io")
	if err := fs.MkdirAll(ioDir, 0o755); err != nil {
		return false, err
	}
	now := func() string { return stamp(s.O.Now()) }
	ended := func() string { return endStamp(s.O.Now()) }
	var labelLines []entry
	if l.Label != "" {
		labelLines = []entry{keyLabel.line(l.Label)}
	}
	if l.Question {
		labelLines = append(labelLines, keyQuestion.line()) // the collection's: an answer, not a plan (section 6, The question)
	}
	if len(l.Requests) > 0 {
		labelLines = append(labelLines, keyAmendment.line()) // the collection's: an amendment, not a plan (section 6, The amendment)
	}
	failed := func(lines ...entry) (bool, error) {
		if err := r.Append(fs, append(labelLines, lines...)...); err != nil {
			return false, err
		}
		return false, s.collect(r)
	}

	// The run's repository and branch: the worker's slice, a reviewer's
	// pull request; the owner and the architect clone every repository.
	var repo declare.Repo
	var round []entry // a reviewer's round, which its record reads (section 7.6)
	branch, newBranch := s.Cfg.Base, false
	switch l.Role {
	case declare.WorkerRole:
		sl, name, bad := l.WorkerSlice()
		rp, declared := s.repo(name)
		if len(bad) == 0 && !declared {
			bad = []int{sl}
		}
		if len(bad) > 0 {
			return failed(keyLaunchFailed.line(ended()), keyFailed.line("bad slices: "+numbers(bad)))
		}
		repo, branch = rp, fmt.Sprintf("swarm/%d-%d", l.N, sl)
		_, newBranch = l.current()
		newBranch = !newBranch
		// Where the run starts, from the slice's kept commit unless a
		// `Start: base` line says otherwise (section 7.8, The start); a
		// kept file it cannot use blocks the issue alone.
		st, err := s.start(l, sl, repo, branch, !newBranch)
		if err != nil {
			fs.RemoveAll(r.Dir)
			l.blocked, err = s.blockUnusable(l.Issue, err)
			return false, err
		}
		l.Start = st
	case declare.AdversaryRole, declare.SympatheticRole:
		cur, _ := l.current()
		repo, _ = s.repo(cur.Repo)
		branch = cur.Head
		rd, _ := l.round(cur)
		round = []entry{keyRound.line(strconv.Itoa(rd))}
	}

	// The run's copy of the notes, indexed for the prompt.
	notesDir, notesSHA := filepath.Join(r.Dir, "notes"), ""
	if s.Cfg.Notes {
		w, err := s.notesRepo()
		if err == nil {
			notesSHA, err = w.Export(notesDir)
		}
		if err == nil {
			l.Notes, err = ReadNotes(fs, notesDir)
		}
		if err != nil {
			fs.RemoveAll(r.Dir)
			return false, err
		}
		s.staleness(l.Notes)
	}

	// The swarm's notes about each repository the run works in, at the
	// pass's commit (section 4).
	if l.Repos, err = s.repoNotes(s.noteRepos(l, repo)); err != nil {
		fs.RemoveAll(r.Dir)
		return false, err
	}

	// The resources as system.md lists them (section 7.3).
	if l.Resources, err = s.listing(); err != nil {
		fs.RemoveAll(r.Dir)
		return false, err
	}

	// Praxis and the testing skill from the installed root (section 7.3);
	// one that cannot be read is the swarm fault prompt refused (7.7).
	if l.Role.Builds() {
		if l.Praxis, l.Testing, err = s.praxis(); err != nil {
			return failed(keyLaunchFailed.line(ended()), keyFault.line("prompt: system.md: "+err.Error()))
		}
	}

	// A red main's check output, for the owner's # Main (section 12.1,
	// The red main), written before the launch.
	if l.Batch != nil {
		for _, m := range l.Batch.Main {
			if err := fs.MkdirAll(filepath.Join(ioDir, "main"), 0o755); err != nil {
				fs.RemoveAll(r.Dir)
				return false, err
			}
			if err := fs.WriteFile(filepath.Join(ioDir, "main", m.File()), m.Log, 0o644); err != nil {
				fs.RemoveAll(r.Dir)
				return false, err
			}
		}
	}

	// The open branches, from the mirrors as the pass fetched them
	// (section 7.8): the architect has no branch of its own. Written
	// before the prompt, whose # Job counts them.
	if l.Role.ReadsBranches() {
		ownRepo, ownBranch := repo.Name, branch
		if l.Role == declare.ArchitectRole {
			ownRepo, ownBranch = "", ""
		}
		if l.Branches, err = s.writeBranches(ioDir, ownRepo, ownBranch); err != nil {
			fs.RemoveAll(r.Dir)
			return false, err
		}
	}

	// What the prompt's # Job points to in the job's workspace (section
	// 7.8, The prompt); a file there it cannot use blocks the issue alone.
	if err := l.readMemory(); err != nil {
		fs.RemoveAll(r.Dir)
		l.blocked, err = s.blockUnusable(l.Issue, err)
		return false, err
	}

	// The run's start and deadline, which its Task text names and its
	// record holds (section 7.10, rules 2 and 5).
	timeout, _ := time.ParseDuration(s.Cfg.Timeout) // validated
	at := s.O.Now()
	l.Deadline = at.Add(timeout)
	system, prompt := Render(l)
	// A member text it shows that cannot be read from the job's
	// workspace blocks the issue alone (section 7.8, The prompt).
	if err := l.TextErr(); err != nil {
		fs.RemoveAll(r.Dir)
		l.blocked, err = s.blockUnusable(l.Issue, err)
		return false, err
	}
	for _, f := range []struct{ name, text string }{{"system.md", system}, {"prompt.md", prompt}} {
		p := filepath.Join(ioDir, f.name)
		if err := fs.WriteFile(p, []byte(f.text), 0o644); err != nil {
			return false, err
		}
		back, err := fs.ReadFile(p)
		if err != nil || !bytes.Equal(back, []byte(f.text)) {
			return failed(keyLaunchFailed.line(ended()), keyFault.line("prompt: "+f.name+": differs"))
		}
	}
	if emptyField(prompt) {
		return failed(keyLaunchFailed.line(ended()), keyFault.line("prompt: prompt.md: empty field"))
	}
	if l.Role.Reviews() {
		// The screenshots # Artifacts lists, where the reviewer opens
		// them (section 7.3).
		if err := copyArtifacts(fs, ioDir, l.Artifacts); err != nil {
			fs.RemoveAll(r.Dir)
			return false, err
		}
	}

	// The resources, checked out of the mirrors at the pass's commits
	// (section 7.1, step 3).
	resDir := filepath.Join(r.Dir, "resources")
	resourceLines, refused, err := s.checkout(resDir)
	if err != nil {
		fs.RemoveAll(r.Dir)
		return false, err
	}
	if refused != "" {
		return failed(keyLaunchFailed.line(ended()), keyFault.line(refused))
	}

	persona := l.RunsOn
	work := filepath.Join(r.Dir, "work")
	var startLines []entry
	var svc *runner.Services // the worker's or a reviewer's test services (sections 7.6 and 7.9)
	var env []string         // its variables: its repository's env, then x-daisy-env's (7.9)
	image, workRepo := repo.Image, repo.Name
	// A clone that fails, or a step of its preparation, is a swarm fault
	// recorded as a launch's (section 7.7), collected at once, so the
	// pair's second reviewer's issue goes home.
	cloneFailed := func(err error) (bool, error) {
		return failed(keyLaunchFailed.line(ended()), keyFault.line("clone: "+err.Error()))
	}
	clone := func(rp declare.Repo, branch, dir string, also ...string) (string, error) {
		return s.git().Clone(rp, branch, s.Cfg.Base, dir, string(l.Role), s.Cfg.Forge.CommitEmail, declare.CoAuthor(persona.Provider, persona.Model), also...)
	}
	if l.Role.ClonesEvery() {
		// The architect revising with the issue's pull request open sees
		// its head, a branch of that repository's clone (section 7.1).
		cur, open := l.current()
		if l.Role == declare.ArchitectRole && open && !l.declared(cur.Repo) {
			fmt.Fprintf(s.Err, "⚠ #%d architect run %d: pull %s#%d's repository is not in repos; its head is not cloned\n", l.N, l.K, cur.Repo, cur.Number)
		}
		for _, rp := range s.Cfg.Repos {
			var also []string
			if l.Role == declare.ArchitectRole && open && cur.Repo == rp.Name {
				also = []string{cur.Head}
			}
			sha, err := clone(rp, s.Cfg.Base, filepath.Join(work, rp.Name), also...)
			if err != nil {
				return cloneFailed(err)
			}
			startLines = append(startLines, keyStart.line(rp.Name, sha))
		}
		image, workRepo = s.Cfg.Repos[0].Image, s.Cfg.Repos[0].Name
	} else {
		from := branch
		if newBranch {
			from = s.Cfg.Base
		}
		sha, err := clone(repo, from, filepath.Join(work, repo.Name))
		if err != nil {
			return cloneFailed(err)
		}
		if newBranch {
			if err := s.git().Branch(filepath.Join(work, repo.Name), branch); err != nil {
				return cloneFailed(err)
			}
		}
		unpushed := false
		if l.Role == declare.WorkerRole && l.Start.SHA != "" && l.Start.SHA != sha {
			// The branch made or moved to the kept commit, or to the
			// branch's head past it, fetched from the mirror's run ref
			// while it names the commit, else from the branch, once
			// pushed (start).
			if err := s.git().StartAt(repo.Name, filepath.Join(work, repo.Name), branch, l.Start.Ref, l.Start.SHA); err != nil {
				return cloneFailed(err)
			}
			sha = l.Start.SHA
			unpushed = l.Start.Unpushed
		}
		startLines = append(startLines, keyStart.line(sha))
		if l.Role == declare.WorkerRole {
			startLines = append(startLines, branchLine(branch, repo.Name))
		}
		if unpushed {
			// The kept commits the run starts from, not yet on the
			// slice's branch: its collection pushes them though the run
			// adds none (section 7.9, The classification; 7.6, step 1).
			startLines = append(startLines, keyUnpushed.line(sha))
		}
		// The worker's and a reviewer's variables and test services, at
		// the commit its clone starts from, a reviewer's the head it
		// reviews (sections 7.6, step 4, and 7.9, Beside a reviewer);
		// a file refused runs beside none, the worker's check reporting
		// the refusal if the head still holds it.
		env = repo.EnvLines()
		ts, ok, refused, err := TestServices(s.git(), repo, sha, s.Cfg.Secrets())
		switch {
		case err != nil:
			fs.RemoveAll(r.Dir)
			return false, err
		case refused != "":
			fmt.Fprintf(s.Err, "⚠ %stest services refused (%s): launched without them\n", runHead(r), refused)
			startLines = append(startLines, servicesKey(string(l.Role), "refused").line(refused))
		case ok:
			v := s.services(r, string(l.Role), ts)
			svc, env = &v, append(env, ts.Env...)
		}
	}

	// The run's folder, <run>/job at /job, and its children (sections 7.2
	// and 7.8): their mount points made in it as the host user's, so
	// Docker makes none, and none in a checkout.
	jobDir := filepath.Join(r.Dir, "job")
	mounts := []runner.Mount{{Src: jobDir, Dst: JobMount}, {Src: work, Dst: WorkMount}, {Src: ioDir, Dst: IOMount}}
	if s.Cfg.Notes {
		mounts = append(mounts, runner.Mount{Src: notesDir, Dst: NotesMount, ReadOnly: !l.Role.WritesNotes()})
		startLines = append(startLines, keyNotesBase.line(notesSHA))
	}
	if len(resourceLines) > 0 {
		mounts = append(mounts, runner.Mount{Src: resDir, Dst: ResourcesMount, ReadOnly: true})
		startLines = append(startLines, resourceLines...)
	}
	if l.Batch == nil {
		// The job's workspace, read-only, for a run on an issue (section
		// 7.8, The mount); a batch run has no job.
		mounts = append(mounts, runner.Mount{Src: s.state().Job(l.N), Dst: MemoryMount, ReadOnly: true})
	}
	for _, m := range mounts[1:] {
		if err := fs.MkdirAll(filepath.Join(jobDir, path.Base(m.Dst)), 0o755); err != nil {
			fs.RemoveAll(r.Dir)
			return false, err
		}
	}
	// A CLI that is not confined starts in its checkout and is given
	// /job, which holds all else (section 9's D).
	workdir := Workdir(persona.Provider, workRepo)
	var reads []string
	if workdir != JobMount {
		reads = []string{JobMount}
	}
	o, rp, _ := strings.Cut(s.Cfg.Forge.Repo, "/")
	spec := runner.Spec{Name: s.containerName(l.N, string(l.Role), l.K), Label: fmt.Sprintf("%s/%s#%d/%s", o, rp, l.N, l.Role), User: s.User,
		Mounts: mounts, Workdir: workdir, Image: image,
		Argv: exitMarked(provider.Providers[persona.Provider].Adapter.Command(persona.Model, persona.Effort, workdir, IOMount+"/system.md", IOMount+"/prompt.md", reads)),
		Env:  env}
	if svc != nil {
		// Its own network, not internal: the CLI reaches its API through
		// it as through Docker's default bridge (section 7.2).
		spec.Network = svc.Network
	}

	key := s.Cfg.Keys[persona.Provider]
	var credential entry
	var secrets []string
	var slot *runner.Slot
	if key.Env != nil {
		spec.EnvVar, spec.EnvValue = *key.Env, s.Secret(*key.Env)
		secrets = []string{spec.EnvValue}
		credential = credentialLine(persona.Provider, "env", *key.Env)
	} else {
		holder := fmt.Sprintf("%s#%d/%s run %d since %s", s.Cfg.Forge.Repo, l.N, l.Role, l.K, now())
		var err error
		prov := provider.Providers[persona.Provider]
		slots := freeSlots(persona, *key.Slots, capacity) // none a line names with the model (section 7.10)
		// nor one at its token budget (rule 4): another slot may be free
		if key.Tokens != nil {
			spent, err := readSpent(fs, s.state())
			if err != nil {
				fs.RemoveAll(r.Dir)
				return false, err
			}
			at := credentials{spent: spent, now: s.O.Now()}
			slots = slices.DeleteFunc(slots, func(n int) bool {
				_, reached := at.budget(key.Tokens, persona.Provider+"/"+strconv.Itoa(n)).reached()
				return reached
			})
		}
		slot, err = runner.TakeSlot(fs, s.Runner, s.slotDir(persona.Provider), persona.Provider, slots, prov.LoginHint, holder, running)
		var refused *runner.SlotRefused
		switch {
		case errors.Is(err, runner.ErrNoSlot):
			return false, fs.RemoveAll(r.Dir)
		case errors.As(err, &refused):
			return failed(append(startLines, keyLaunchFailed.line(ended()), keyFault.line(refused.Error()))...)
		case err != nil:
			fs.RemoveAll(r.Dir)
			return false, err
		}
		secrets = slot.Secrets
		spec.Credential, spec.Slot, spec.Home = slot.Credential, slot.Dir, prov.Home
		credential = credentialLine(persona.Provider, "slot", strconv.Itoa(slot.J))
	}
	if err := fs.WriteFile(filepath.Join(r.Dir, "argv"), []byte(strings.Join(append([]string{"docker"}, spec.Args()...), "\n")+"\n"), 0o644); err != nil {
		if slot != nil {
			slot.Release()
		}
		return false, err
	}
	lines := append(startLines, labelLines...)
	if l.Batch != nil {
		lines = append(lines, keyPropose.line(strconv.Itoa(l.Batch.Propose)))
		if len(l.Batch.FollowUps) > 0 {
			lines = append(lines, followUpsLine(l.Batch.FollowUps))
		}
	}
	// The persona the run is launched with, which its record names
	// whatever swarm.json says by its collection.
	// Its deadline, started plus timeout, which whichever apply holds the
	// run enforces (section 7.10, rule 2).
	lines = append(append(lines, keyStarted.line(stamp(at)), keyDeadline.line(stamp(at.Add(timeout))), credential, keyPersona.line(persona.Provider, persona.Model, persona.Effort)), round...)
	if err := r.Append(fs, lines...); err != nil {
		if slot != nil {
			slot.Release()
		}
		return false, err
	}
	if svc != nil {
		fault, err := s.servicesUp(r, string(l.Role), *svc)
		if err != nil || fault != "" {
			if slot != nil {
				slot.Release()
			}
			if err != nil {
				return false, err
			}
			return false, errors.Join(r.Append(fs, keyLaunchFailed.line(ended()), fault), s.collect(r))
		}
	}
	c, err := s.Runner.Start(spec, l.Deadline.Sub(s.O.Now()), s.warning(r, at, l.Deadline, s.O.Now())) // to the deadline it records
	// The slot's lock is held through the launch alone: the running
	// container's daisy.credential label holds the slot after (section
	// 7.10, rule 2; section 8).
	if slot != nil {
		slot.Release()
	}
	if err != nil {
		return false, errors.Join(r.Append(fs, keyLaunchFailed.line(ended()), keyFault.line("launch: "+err.Error())), s.collect(r))
	}
	s.given[r.Dir] = secrets
	s.watch(r.Dir, c, "")
	fmt.Fprintf(s.Out, "%slaunched\n", runHead(r))
	return true, errors.Join(s.capacityNote(l, r, capacity), s.inProgress(l, r))
}

// inProgress writes the in-progress stage of run r of l once its container
// has started (T20, T21): a refused launch never moves the issue, and the
// collection moves it on from either stage, or back (section 5). l.Label
// is then the issue's stage, which the pair's second is launched on.
func (s *Swarm) inProgress(l *Launch, r Run) error {
	to := InProgress(l.Role, l.Label)
	if to == "" {
		return nil
	}
	if err := s.Forge.Relabel(s.issueRef(l.N), l.Label, to); err != nil {
		return err
	}
	s.moved(l.N, to)
	fmt.Fprintf(s.Out, "%s%s → %s\n", runHead(r), l.Label, to)
	from := l.Label
	l.Label = to
	return r.Append(s.O.FS(), keyRelabelled.line(from, to))
}

// exitScript runs the provider's argv under sh, its standard output and
// error to /job/io/stdout and /job/io/stderr, and once the CLI has exited
// writes its exit status to /job/io/exit (<run>/io/exit): the files any
// apply collects the run from, the container run detached (sections
// 7.2 and 7.10, rule 2). A container killed outright writes no status.
// It is the image's own sh, so no image is rebuilt for it.
const exitScript = `"$@" >` + IOMount + `/stdout 2>` + IOMount + `/stderr; s=$?; echo "$s" >` + IOMount + `/exit; exit "$s"`

// stepScript runs a step's argv, the check's or the dependency step's,
// under sh, its standard output and error together to /job/step/out and
// once it has exited its status to /job/step/exit (<run>/step/), the
// files any apply collects the step from (section 7.10, rule 2).
const stepScript = `"$@" >` + StepMount + `/out 2>&1; s=$?; echo "$s" >` + StepMount + `/exit; exit "$s"`

// StepMount is where a step's <run>/step/ is mounted.
const StepMount = "/job/step"

// attachedExitScript is the exit mark of a run launched attached, before
// the detached run (section 7.10, Rollout): its streams were docker run's,
// its io/exit the same mark.
const attachedExitScript = `"$@"; s=$?; echo "$s" >` + IOMount + `/exit; exit "$s"`

// stepMarked is a step's argv run under stepScript.
func stepMarked(argv []string) []string {
	return append([]string{"sh", "-c", stepScript, "sh"}, argv...)
}

// exitMarked is argv run under exitScript.
func exitMarked(argv []string) []string {
	return append([]string{"sh", "-c", exitScript, "sh"}, argv...)
}

// runHead is the run's prefix on stdout: `#<n> <role> run <k>: `, a
// batch run's `<role> run <k>: ` (the owner's, the QA's).
func runHead(r Run) string {
	if r.N == 0 {
		return fmt.Sprintf("%s run %d: ", r.Word(), r.K)
	}
	return fmt.Sprintf("#%d %s run %d: ", r.N, r.Word(), r.K)
}

func (s *Swarm) slotDir(p string) string { return filepath.Join(s.Local, "swarm", "credentials", p) }

// watch waits for a started container in the background, a member or
// a worker run's step ("deps" or "check"): once its Wait has returned,
// done is closed.
func (s *Swarm) watch(dir string, c runner.Container, step string) {
	s.started++
	s.hold(dir, c, step, false)
}

// hold waits for c in the background, done closed once its Wait has
// returned; adopted is a container another process started, which this
// one holds to its deadline (section 7.10, rule 2) and Drain does not
// wait for.
func (s *Swarm) hold(dir string, c runner.Container, step string, adopted bool) {
	l := &live{step: step, done: make(chan struct{}), adopted: adopted}
	s.live[dir] = l
	go func() {
		defer close(l.done)
		l.exit, l.err = c.Wait()
		l.at = s.O.Now()
	}()
}

// settle records how an ended container of this process ended (sections
// 2 and 7.7): a member's end line, its streams, cost and failure or fault
// read from the files its sh wrote (exited, section 7.10, rule 2); a
// step's output, <step>.out, and end line.
func (s *Swarm) settle(r Run) error {
	l := s.live[r.Dir]
	delete(s.live, r.Dir)
	fs := s.O.FS()
	now := endStamp(l.at)
	if step := l.step; step != "" {
		switch {
		case l.err != nil:
			return r.Append(fs, keyFault.line(step+": wait: "+l.err.Error()))
		case l.exit.TimedOut:
			return s.stepEnded(r, step, stepKey(step, "timeout").line(), 0, now)
		}
		code, ok := r.stepStatus(fs)
		if !ok {
			return nil // gone with no status: started again, as a step whose apply died (collectAll)
		}
		return s.stepEnded(r, step, stepKey(step, "exited").line(strconv.Itoa(code)), code, now)
	}
	if l.err != nil {
		return r.Append(fs, keyExited.line("-1", now), keyFault.line("wait: "+l.err.Error()))
	}
	if l.exit.TimedOut {
		return s.exited(r, keyTimeout.line(now), 0, true)
	}
	code, ok := r.exitStatus(fs)
	if !ok {
		return r.Append(fs, keyAbandoned.line(now)) // gone with no status: killed outright (section 7.7)
	}
	return s.exited(r, keyExited.line(strconv.Itoa(code), now), code, false)
}

// exited records a member's end, end its end line, from the files its sh
// wrote (section 7.10, rule 2): io/stdout and io/stderr copied to
// <run>/stdout and <run>/stderr, its cost and its provider's fault read
// from that stdout with the adapter of the run's own persona line, then
// its failure or fault by its exit status code, or by the wall clock.
func (s *Swarm) exited(r Run, end entry, code int, timedOut bool) error {
	fs := s.O.FS()
	stdout, err := r.ioFile(fs, "stdout")
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return err
	}
	stderr, err := r.ioFile(fs, "stderr")
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return err
	}
	fs.WriteFile(filepath.Join(r.Dir, "stdout"), stdout, 0o644)
	fs.WriteFile(filepath.Join(r.Dir, "stderr"), stderr, 0o644)
	lines := []entry{end}
	result, err := r.Result(fs)
	if err != nil {
		return err
	}
	var rep provider.Report
	if prov, _, _ := s.launched(r, result); provider.Providers[prov].Adapter != nil {
		rep = provider.Providers[prov].Adapter.Report(stdout) // the launched persona's, not swarm.json's now (section 7.10)
	}
	if rep.Known {
		// A cost the CLI did not report is `-`, never 0 (section 3).
		cost := "-"
		if rep.CostKnown {
			cost = strconv.FormatFloat(rep.CostUSD, 'f', -1, 64)
		}
		cached := ""
		if rep.CachedKnown {
			cached = strconv.Itoa(rep.CachedTokens)
		}
		lines = append(lines, costLine(cost, rep.InTokens, rep.OutTokens, rep.Turns, cached))
	}
	switch {
	case timedOut:
		lines = append(lines, keyFailed.line("timeout after "+s.Cfg.Timeout))
	case code >= 125 && code <= 127:
		lines = append(lines, keyFault.line(fmt.Sprintf("exit %d", code)))
	case rep.Fault != "":
		lines = append(lines, keyFault.line("provider: "+rep.Fault))
	case code != 0:
		lines = append(lines, keyFailed.line(fmt.Sprintf("exit %d", code)))
	}
	return r.Append(fs, lines...)
}

// stepEnded records a step's end, said its end line's words without the
// time, now: <run>/step/out renamed to <run>/<step>.out (an empty one when
// the step left none), a status of 125 to 127 its fault (section 7.10,
// rule 2).
func (s *Swarm) stepEnded(r Run, step string, said entry, code int, now string) error {
	fs := s.O.FS()
	out, err := r.stepFile(fs, "out")
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return err
	}
	if err := fs.WriteFile(filepath.Join(r.Dir, step+".out"), out, 0o644); err != nil {
		return err
	}
	lines := []entry{said.at(now)}
	if code >= 125 && code <= 127 {
		lines = append(lines, keyFault.line(fmt.Sprintf("%s: exit %d", step, code)))
	}
	fmt.Fprintf(s.Out, "%s%s\n", runHead(r), said)
	return r.Append(fs, lines...)
}

// runRef is the mirror's ref for a worker run's commits (section 7.6).
func runRef(r Run) string { return fmt.Sprintf("refs/swarm-runs/%d-worker-%d", r.N, r.K) }

// startStep clones the worker run's fetched head from the mirror into
// <run>/check, mounted at /job/work/<name> as a member's checkout is
// (section 7.9, The paths), and starts step on it (sections 7.2 and 7.6,
// step 4): the dependency step ("deps") on Docker's default network, the clone
// read-only and the swarm's cache for the repository read-write; or the
// check, with no network and, when the repository declares deps, that
// cache read-only; both given the repository's env, then deps' env
// (section 7.9). With the head's test services
// file, the check runs beside its services on their internal network,
// given x-daisy-env too; a file refused runs no check, its refusal the
// check's result. One that cannot start, services included, is a swarm
// fault; one whose apply died is started again, its services taken down
// first.
func (s *Swarm) startStep(r Run, res Result, step string) error {
	fs := s.O.FS()
	repo, _ := s.repo(res.Repo())
	if step == "deps" && repo.Deps == nil { // swarm.json changed since the step started
		return r.Append(fs, keyFault.line("deps: "+repo.Name+" declares no deps"))
	}
	res, err := s.servicesDown(r, res)
	if err != nil {
		return err
	}
	sha := res.Fetched()
	dir, stepDir := filepath.Join(r.Dir, "check"), filepath.Join(r.Dir, "step")
	if err := fs.RemoveAll(dir); err != nil {
		return err
	}
	// The step's files, emptied before each step starts (section 7.10,
	// rule 2).
	if err := fs.RemoveAll(stepDir); err != nil {
		return err
	}
	if err := fs.MkdirAll(stepDir, 0o755); err != nil {
		return err
	}
	if err := s.git().CheckClone(repo.Name, dir, stepRef(r, res), sha); err != nil {
		return err
	}
	var ts declare.TestServices
	var svc bool
	if step == "check" {
		var refused string
		if ts, svc, refused, err = TestServices(s.git(), repo, sha, s.Cfg.Secrets()); err != nil {
			return err
		}
		if refused != "" {
			fmt.Fprintf(s.Out, "%stest services refused (%s): the check did not run\n", runHead(r), refused)
			return r.Append(fs, servicesKey("check", "refused").line(refused))
		}
	}
	o, rp, _ := strings.Cut(s.Cfg.Forge.Repo, "/")
	clone := WorkMount + "/" + repo.Name
	spec := runner.Spec{Name: s.containerName(r.N, stepName(r, step), r.K), Label: fmt.Sprintf("%s/%s#%d/%s", o, rp, r.N, stepName(r, step)), User: s.User, Network: "none",
		Env: repo.EnvLines(), Mounts: []runner.Mount{{Src: dir, Dst: clone}}, Workdir: clone, Image: repo.Image, Argv: stepMarked(repo.Check)}
	if d := repo.Deps; d != nil {
		cache := s.state().Deps(repo.Name)
		if err := fs.MkdirAll(cache, 0o755); err != nil {
			return err
		}
		for _, k := range slices.Sorted(maps.Keys(d.Env)) {
			spec.Env = append(spec.Env, k+"="+d.Env[k])
		}
		spec.Mounts = append(spec.Mounts, runner.Mount{Src: cache, Dst: declare.DepsMount, ReadOnly: step == "check"})
		if step == "deps" {
			spec.Network, spec.Mounts[0].ReadOnly, spec.Argv = "", true, stepMarked(d.Run)
		}
	}
	spec.Mounts = append(spec.Mounts, runner.Mount{Src: stepDir, Dst: StepMount})
	if svc {
		sv := s.services(r, step, ts)
		spec.Network, spec.Env = sv.Network, append(spec.Env, ts.Env...)
		fault, err := s.servicesUp(r, step, sv)
		if err != nil {
			return err
		}
		if fault != "" {
			return r.Append(fs, fault)
		}
	}
	timeout, _ := time.ParseDuration(s.Cfg.Timeout) // validated
	c, err := s.Runner.Start(spec, timeout, runner.Warning{})
	if err != nil {
		return r.Append(fs, keyFault.line(step+": "+err.Error()))
	}
	at := s.O.Now()
	if err := r.Append(fs, stepKey(step, "started").line(stamp(at)), stepKey(step, "deadline").line(stamp(at.Add(timeout)))); err != nil {
		return err
	}
	fmt.Fprintf(s.Out, "%s%s started\n", runHead(r), step)
	s.watch(r.Dir, c, step)
	return nil
}

// warning is run r's warning at 80% of its span, from started to
// deadline, its timer set from now (section 7.10, rule 5): its Write puts
// <run>/io/deadline, `80% of your time is used (<used> of <timeout>); you
// are stopped at <deadline>. …`, for the member to read, and records
// `warned <time>`. It runs on the wait's goroutine, so it prints nothing.
func (s *Swarm) warning(r Run, started, deadline, now time.Time) runner.Warning {
	used := (deadline.Sub(started) * 4 / 5).Round(time.Second)
	text := fmt.Sprintf("80%% of your time is used (%s of %s); you are stopped at %s. Write your output now; if the work cannot finish, write what you have and propose how to split it.\n", used, s.Cfg.Timeout, stamp(deadline))
	return runner.Warning{After: started.Add(used).Sub(now), Write: func() {
		fs := s.O.FS()
		if err := fs.WriteFile(filepath.Join(r.Dir, "io", "deadline"), []byte(text), 0o644); err != nil {
			r.Append(fs, keyUnwarned.line(err.Error()))
			return
		}
		r.Append(fs, keyWarned.line(stamp(s.O.Now())))
	}}
}
