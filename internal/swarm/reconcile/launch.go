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
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/provider"
	"daisy/internal/swarm/runner"
)

// launch prepares and starts the run of j (section 7.1): for the worker,
// its slice's repository resolved first; its directory and prompt files,
// read back; the clones; the credential; the argv and the result's first
// lines. It reports whether a container started, and once it has written
// the in-progress stage j.Label is that stage. A run that cannot launch is
// recorded and collected at once; none is made when no slot is free.
func (s *Swarm) launch(j *Job, running []runner.Running) (bool, error) {
	fs := s.O.FS()
	// The entry the run launches on, the persona or a fallback (section
	// 7.10, The fallback); with none, the role waits, nothing made or
	// posted.
	capacity, err := ReadCapacity(fs, s.state())
	if err != nil {
		return false, err
	}
	var on bool
	if j.RunsOn, on, err = s.runsOn(j, capacity); err != nil || !on {
		return false, err
	}
	r := Run{Dir: filepath.Join(s.state(), "runs", fmt.Sprintf("%d-%s-%d", j.N, j.Role, j.K)), N: j.N, K: j.K, Role: j.Role}
	ioDir := filepath.Join(r.Dir, "io")
	if err := fs.MkdirAll(ioDir, 0o755); err != nil {
		return false, err
	}
	now := func() string { return stamp(s.O.Now()) }
	ended := func() string { return endStamp(s.O.Now()) }
	var labelLines []string
	if j.Label != "" {
		labelLines = []string{"label " + j.Label}
	}
	if j.Question {
		labelLines = append(labelLines, "question") // the collection's: an answer, not a plan (section 6, The question)
	}
	if len(j.Requests) > 0 {
		labelLines = append(labelLines, "amendment") // the collection's: an amendment, not a plan (section 6, The amendment)
	}
	failed := func(lines ...string) (bool, error) {
		if err := r.Append(fs, append(labelLines, lines...)...); err != nil {
			return false, err
		}
		return false, s.collect(r)
	}

	// The run's repository and branch: the worker's slice, a reviewer's
	// pull request; the owner and the architect clone every repository.
	var repo declare.Repo
	var round []string // a reviewer's round, which its record reads (section 7.6)
	branch, newBranch := s.Cfg.Base, false
	switch j.Role {
	case "worker":
		sl, name, bad := j.WorkerSlice()
		rp, declared := s.repo(name)
		if len(bad) == 0 && !declared {
			bad = []int{sl}
		}
		if len(bad) > 0 {
			return failed("launch-failed "+ended(), "failed: bad slices: "+numbers(bad))
		}
		repo, branch = rp, fmt.Sprintf("swarm/%d-%d", j.N, sl)
		_, newBranch = j.current()
		newBranch = !newBranch
		// Where the run starts, from the slice's kept commit unless a
		// `Start: base` line says otherwise (section 7.8, The start); a
		// kept file it cannot use blocks the issue alone.
		st, err := s.start(j, sl, repo, branch, !newBranch)
		if err != nil {
			fs.RemoveAll(r.Dir)
			j.blocked, err = s.blockUnusable(j.Issue, err)
			return false, err
		}
		j.Start = st
	case "adversary", "sympathetic":
		cur, _ := j.current()
		repo, _ = s.repo(cur.Repo)
		branch = cur.Head
		rd, _ := j.round(cur)
		round = []string{"round " + strconv.Itoa(rd)}
	}

	// The run's copy of the notes, indexed for the prompt.
	notesDir, notesSHA := filepath.Join(r.Dir, "notes"), ""
	if s.Cfg.Notes {
		w, err := s.notesRepo()
		if err == nil {
			notesSHA, err = w.Export(notesDir)
		}
		if err == nil {
			j.Notes, err = ReadNotes(fs, notesDir)
		}
		if err != nil {
			fs.RemoveAll(r.Dir)
			return false, err
		}
		s.staleness(j.Notes)
	}

	// The swarm's notes about each repository the run works in, at the
	// pass's commit (section 4).
	if j.Repos, err = s.repoNotes(s.noteRepos(j, repo)); err != nil {
		fs.RemoveAll(r.Dir)
		return false, err
	}

	// The resources as system.md lists them (section 7.3).
	if j.Resources, err = s.listing(); err != nil {
		fs.RemoveAll(r.Dir)
		return false, err
	}

	// Praxis and the testing skill from the installed root (section 7.3);
	// one that cannot be read is the swarm fault prompt refused (7.7).
	if readsPraxis(j.Role) {
		if j.Praxis, j.Testing, err = s.praxis(); err != nil {
			return failed("launch-failed "+ended(), "fault: prompt: system.md: "+err.Error())
		}
	}

	// A red main's check output, for the owner's # Main (section 12.1,
	// The red main), written before the launch.
	if j.Batch != nil {
		for _, m := range j.Batch.Main {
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
	if readsBranches(j.Role) {
		ownRepo, ownBranch := repo.Name, branch
		if j.Role == "architect" {
			ownRepo, ownBranch = "", ""
		}
		if j.Branches, err = s.writeBranches(ioDir, ownRepo, ownBranch); err != nil {
			fs.RemoveAll(r.Dir)
			return false, err
		}
	}

	// What the prompt's # Job points to in the job's workspace (section
	// 7.8, The prompt); a file there it cannot use blocks the issue alone.
	if err := j.readMemory(); err != nil {
		fs.RemoveAll(r.Dir)
		j.blocked, err = s.blockUnusable(j.Issue, err)
		return false, err
	}

	// The run's start and deadline, which its Task text names and its
	// record holds (section 7.10, rules 2 and 5).
	timeout, _ := time.ParseDuration(s.Cfg.Timeout) // validated
	at := s.O.Now()
	j.Deadline = at.Add(timeout)
	system, prompt := Render(j)
	// A member text it shows that cannot be read from the job's
	// workspace blocks the issue alone (section 7.8, The prompt).
	if err := j.TextErr(); err != nil {
		fs.RemoveAll(r.Dir)
		j.blocked, err = s.blockUnusable(j.Issue, err)
		return false, err
	}
	for _, f := range []struct{ name, text string }{{"system.md", system}, {"prompt.md", prompt}} {
		p := filepath.Join(ioDir, f.name)
		if err := fs.WriteFile(p, []byte(f.text), 0o644); err != nil {
			return false, err
		}
		back, err := fs.ReadFile(p)
		if err != nil || !bytes.Equal(back, []byte(f.text)) {
			return failed("launch-failed "+ended(), "fault: prompt: "+f.name+": differs")
		}
	}
	if emptyField(prompt) {
		return failed("launch-failed "+ended(), "fault: prompt: prompt.md: empty field")
	}
	if j.Role == "adversary" || j.Role == "sympathetic" {
		// The screenshots # Artifacts lists, where the reviewer opens
		// them (section 7.3).
		if err := copyArtifacts(fs, ioDir, j.Artifacts); err != nil {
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
		return failed("launch-failed "+ended(), "fault: "+refused)
	}

	persona := j.RunsOn
	work := filepath.Join(r.Dir, "work")
	var startLines []string
	var svc *runner.Services // the worker's or a reviewer's test services (sections 7.6 and 7.9)
	var env []string         // its variables: its repository's env, then x-daisy-env's (7.9)
	image, workRepo := repo.Image, repo.Name
	// A clone that fails, or a step of its preparation, is a swarm fault
	// recorded as a launch's (section 7.7), collected at once, so the
	// pair's second reviewer's issue goes home.
	cloneFailed := func(err error) (bool, error) {
		return failed("launch-failed "+ended(), "fault: clone: "+err.Error())
	}
	clone := func(rp declare.Repo, branch, dir string, also ...string) (string, error) {
		return s.git().Clone(rp, branch, s.Cfg.Base, dir, j.Role, s.Cfg.Forge.CommitEmail, declare.CoAuthor(persona.Provider, persona.Model), also...)
	}
	if clonesEvery(j.Role) {
		// The architect revising with the issue's pull request open sees
		// its head, a branch of that repository's clone (section 7.1).
		cur, open := j.current()
		if j.Role == "architect" && open && !j.declared(cur.Repo) {
			fmt.Fprintf(s.Err, "⚠ #%d architect run %d: pull %s#%d's repository is not in repos; its head is not cloned\n", j.N, j.K, cur.Repo, cur.Number)
		}
		for _, rp := range s.Cfg.Repos {
			var also []string
			if j.Role == "architect" && open && cur.Repo == rp.Name {
				also = []string{cur.Head}
			}
			sha, err := clone(rp, s.Cfg.Base, filepath.Join(work, rp.Name), also...)
			if err != nil {
				return cloneFailed(err)
			}
			startLines = append(startLines, "start "+rp.Name+" "+sha)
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
		if j.Role == "worker" && j.Start.SHA != "" && j.Start.SHA != sha {
			// The branch made or moved to the kept commit, or to the
			// branch's head past it, fetched from the mirror's run ref
			// while it names the commit, else from the branch, once
			// pushed (start).
			if err := s.git().StartAt(repo.Name, filepath.Join(work, repo.Name), branch, j.Start.Ref, j.Start.SHA); err != nil {
				return cloneFailed(err)
			}
			sha = j.Start.SHA
			unpushed = j.Start.Unpushed
		}
		startLines = append(startLines, "start "+sha)
		if j.Role == "worker" {
			startLines = append(startLines, "branch "+branch+" in "+repo.Name)
		}
		if unpushed {
			// The kept commits the run starts from, not yet on the
			// slice's branch: its collection pushes them though the run
			// adds none (section 7.9, The classification; 7.6, step 1).
			startLines = append(startLines, "unpushed "+sha)
		}
		// The worker's and a reviewer's variables and test services, at
		// the commit its clone starts from, a reviewer's the head it
		// reviews (sections 7.6, step 4, and 7.9, Beside a reviewer);
		// a file refused runs beside none, the worker's check reporting
		// the refusal if the head still holds it.
		env = repo.EnvLines()
		ts, ok, refused, err := s.git().TestServices(repo, sha, s.Cfg.CredentialEnv())
		switch {
		case err != nil:
			fs.RemoveAll(r.Dir)
			return false, err
		case refused != "":
			fmt.Fprintf(s.Err, "⚠ %stest services refused (%s): launched without them\n", runHead(r), refused)
			startLines = append(startLines, "services "+j.Role+" refused: "+refused)
		case ok:
			v := s.services(r, j.Role, ts)
			svc, env = &v, append(env, ts.Env...)
		}
	}

	// The run's folder, <run>/job at /job, and its children (sections 7.2
	// and 7.8): their mount points made in it as the host user's, so
	// Docker makes none, and none in a checkout.
	jobDir := filepath.Join(r.Dir, "job")
	mounts := []runner.Mount{{Src: jobDir, Dst: JobMount}, {Src: work, Dst: WorkMount}, {Src: ioDir, Dst: IOMount}}
	if s.Cfg.Notes {
		mounts = append(mounts, runner.Mount{Src: notesDir, Dst: NotesMount, ReadOnly: !writesNotes(j.Role)})
		startLines = append(startLines, "notes-base "+notesSHA)
	}
	if len(resourceLines) > 0 {
		mounts = append(mounts, runner.Mount{Src: resDir, Dst: ResourcesMount, ReadOnly: true})
		startLines = append(startLines, resourceLines...)
	}
	if j.Batch == nil {
		// The job's workspace, read-only, for a run on an issue (section
		// 7.8, The mount); a batch run has no job.
		mounts = append(mounts, runner.Mount{Src: s.workspace(j.N), Dst: MemoryMount, ReadOnly: true})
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
	spec := runner.Spec{Name: s.containerName(j.N, j.Role, j.K), Label: fmt.Sprintf("%s/%s#%d/%s", o, rp, j.N, j.Role), User: s.User,
		Mounts: mounts, Workdir: workdir, Image: image,
		Argv: exitMarked(provider.Providers[persona.Provider].Adapter.Command(persona.Model, persona.Effort, workdir, IOMount+"/system.md", IOMount+"/prompt.md", reads)),
		Env:  env}
	if svc != nil {
		// Its own network, not internal: the CLI reaches its API through
		// it as through Docker's default bridge (section 7.2).
		spec.Network = svc.Network
	}

	key := s.Cfg.Keys[persona.Provider]
	var credential string
	var secrets []string
	var slot *runner.Slot
	if key.Env != nil {
		spec.EnvVar, spec.EnvValue = *key.Env, s.Secret(*key.Env)
		secrets = []string{spec.EnvValue}
		credential = "credential " + persona.Provider + " env " + *key.Env
	} else {
		holder := fmt.Sprintf("%s#%d/%s run %d since %s", s.Cfg.Forge.Repo, j.N, j.Role, j.K, now())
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
			return failed(append(startLines, "launch-failed "+ended(), "fault: "+refused.Error())...)
		case err != nil:
			fs.RemoveAll(r.Dir)
			return false, err
		}
		secrets = slot.Secrets
		spec.Credential, spec.Slot, spec.Home = slot.Credential, slot.Dir, prov.Home
		credential = fmt.Sprintf("credential %s slot %d", persona.Provider, slot.J)
	}
	if err := fs.WriteFile(filepath.Join(r.Dir, "argv"), []byte(strings.Join(append([]string{"docker"}, spec.Args()...), "\n")+"\n"), 0o644); err != nil {
		if slot != nil {
			slot.Release()
		}
		return false, err
	}
	lines := append(startLines, labelLines...)
	if j.Batch != nil {
		lines = append(lines, "propose "+strconv.Itoa(j.Batch.Propose))
		if len(j.Batch.FollowUps) > 0 {
			lines = append(lines, followUpsLine(j.Batch.FollowUps))
		}
	}
	// The persona the run is launched with, which its record names
	// whatever swarm.json says by its collection.
	// Its deadline, started plus timeout, which whichever apply holds the
	// run enforces (section 7.10, rule 2).
	lines = append(append(lines, "started "+stamp(at), "deadline "+stamp(at.Add(timeout)), credential, "persona "+persona.Provider+" "+persona.Model+" "+persona.Effort), round...)
	if err := r.Append(fs, lines...); err != nil {
		if slot != nil {
			slot.Release()
		}
		return false, err
	}
	if svc != nil {
		fault, err := s.servicesUp(r, j.Role, *svc)
		if err != nil || fault != "" {
			if slot != nil {
				slot.Release()
			}
			if err != nil {
				return false, err
			}
			return false, errors.Join(r.Append(fs, "launch-failed "+ended(), fault), s.collect(r))
		}
	}
	c, err := s.Runner.Start(spec, j.Deadline.Sub(s.O.Now()), s.warning(r, at, j.Deadline, s.O.Now())) // to the deadline it records
	// The slot's lock is held through the launch alone: the running
	// container's daisy.credential label holds the slot after (section
	// 7.10, rule 2; section 8).
	if slot != nil {
		slot.Release()
	}
	if err != nil {
		return false, errors.Join(r.Append(fs, "launch-failed "+ended(), "fault: launch: "+err.Error()), s.collect(r))
	}
	s.given[r.Dir] = secrets
	s.watch(r.Dir, c, "")
	fmt.Fprintf(s.Out, "%slaunched\n", runHead(r))
	return true, errors.Join(s.capacityNote(j, r, capacity), s.inProgress(j, r))
}

// inProgress writes the in-progress stage of run r of j once its container
// has started (T20, T21): a refused launch never moves the issue, and the
// collection moves it on from either stage, or back (section 5). j.Label
// is then the issue's stage, which the pair's second is launched on.
func (s *Swarm) inProgress(j *Job, r Run) error {
	to := InProgress(j.Role, j.Label)
	if to == "" {
		return nil
	}
	if err := s.Forge.Relabel(forge.Ref{Repo: repoName(s.Cfg.Forge.Repo), N: j.N}, j.Label, to); err != nil {
		return err
	}
	s.moved(j.N, to)
	fmt.Fprintf(s.Out, "%s%s → %s\n", runHead(r), j.Label, to)
	from := j.Label
	j.Label = to
	return r.Append(s.O.FS(), "relabelled "+from+" "+to)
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
		return fmt.Sprintf("%s run %d: ", r.Role, r.K)
	}
	return fmt.Sprintf("#%d %s run %d: ", r.N, r.Role, r.K)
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
			return r.Append(fs, "fault: "+step+": wait: "+l.err.Error())
		case l.exit.TimedOut:
			return s.stepEnded(r, step, step+" timeout", 0, now)
		}
		code, ok := r.stepStatus(fs)
		if !ok {
			return nil // gone with no status: started again, as a step whose apply died (collectAll)
		}
		return s.stepEnded(r, step, fmt.Sprintf("%s exited %d", step, code), code, now)
	}
	if l.err != nil {
		return r.Append(fs, "exited -1 "+now, "fault: wait: "+l.err.Error())
	}
	if l.exit.TimedOut {
		return s.exited(r, "timeout "+now, 0, true)
	}
	code, ok := r.exitStatus(fs)
	if !ok {
		return r.Append(fs, "abandoned "+now) // gone with no status: killed outright (section 7.7)
	}
	return s.exited(r, fmt.Sprintf("exited %d %s", code, now), code, false)
}

// exited records a member's end, end its end line, from the files its sh
// wrote (section 7.10, rule 2): io/stdout and io/stderr copied to
// <run>/stdout and <run>/stderr, its cost and its provider's fault read
// from that stdout with the adapter of the run's own persona line, then
// its failure or fault by its exit status code, or by the wall clock.
func (s *Swarm) exited(r Run, end string, code int, timedOut bool) error {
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
	lines := []string{end}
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
		line := fmt.Sprintf("cost %s tokens %d/%d turns %d", cost, rep.InTokens, rep.OutTokens, rep.Turns)
		if rep.CachedKnown {
			line += fmt.Sprintf(" cached %d", rep.CachedTokens)
		}
		lines = append(lines, line)
	}
	switch {
	case timedOut:
		lines = append(lines, "failed: timeout after "+s.Cfg.Timeout)
	case code >= 125 && code <= 127:
		lines = append(lines, fmt.Sprintf("fault: exit %d", code))
	case rep.Fault != "":
		lines = append(lines, "fault: provider: "+rep.Fault)
	case code != 0:
		lines = append(lines, fmt.Sprintf("failed: exit %d", code))
	}
	return r.Append(fs, lines...)
}

// stepEnded records a step's end, said its end line's words without the
// time, now: <run>/step/out renamed to <run>/<step>.out (an empty one when
// the step left none), a status of 125 to 127 its fault (section 7.10,
// rule 2).
func (s *Swarm) stepEnded(r Run, step, said string, code int, now string) error {
	fs := s.O.FS()
	out, err := r.stepFile(fs, "out")
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return err
	}
	if err := fs.WriteFile(filepath.Join(r.Dir, step+".out"), out, 0o644); err != nil {
		return err
	}
	lines := []string{said + " " + now}
	if code >= 125 && code <= 127 {
		lines = append(lines, fmt.Sprintf("fault: %s: exit %d", step, code))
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
func (s *Swarm) startStep(r Run, lines []string, step string) error {
	fs := s.O.FS()
	repo, _ := s.repo(branchRepo(lines))
	if step == "deps" && repo.Deps == nil { // swarm.json changed since the step started
		return r.Append(fs, "fault: deps: "+repo.Name+" declares no deps")
	}
	lines, err := s.servicesDown(r, lines)
	if err != nil {
		return err
	}
	fetched, _ := Has(lines, "fetched")
	sha := strings.TrimPrefix(fetched, "fetched ")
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
	if err := s.git().CheckClone(repo.Name, dir, stepRef(r, lines), sha); err != nil {
		return err
	}
	var ts declare.TestServices
	var svc bool
	if step == "check" {
		var refused string
		if ts, svc, refused, err = s.git().TestServices(repo, sha, s.Cfg.CredentialEnv()); err != nil {
			return err
		}
		if refused != "" {
			fmt.Fprintf(s.Out, "%stest services refused (%s): the check did not run\n", runHead(r), refused)
			return r.Append(fs, "services check refused: "+refused)
		}
	}
	o, rp, _ := strings.Cut(s.Cfg.Forge.Repo, "/")
	clone := WorkMount + "/" + repo.Name
	spec := runner.Spec{Name: s.containerName(r.N, stepName(r, step), r.K), Label: fmt.Sprintf("%s/%s#%d/%s", o, rp, r.N, stepName(r, step)), User: s.User, Network: "none",
		Env: repo.EnvLines(), Mounts: []runner.Mount{{Src: dir, Dst: clone}}, Workdir: clone, Image: repo.Image, Argv: stepMarked(repo.Check)}
	if d := repo.Deps; d != nil {
		cache := s.depsCache(repo.Name)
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
		return r.Append(fs, "fault: "+step+": "+err.Error())
	}
	at := s.O.Now()
	if err := r.Append(fs, step+" started "+stamp(at), step+" deadline "+stamp(at.Add(timeout))); err != nil {
		return err
	}
	fmt.Fprintf(s.Out, "%s%s started\n", runHead(r), step)
	s.watch(r.Dir, c, step)
	return nil
}

// depsCache is the swarm's dependency cache for the declared repository
// name, <state>/deps/<name>, which each of its dependency steps writes
// and each of its checks reads (section 7.2).
func (s *Swarm) depsCache(name string) string { return filepath.Join(s.state(), "deps", name) }

// branchRepo is the repository of a worker run's `branch <b> in <name>`
// line.
func branchRepo(lines []string) string {
	l, _ := Has(lines, "branch")
	_, name, _ := strings.Cut(l, " in ")
	return name
}

// runBranch is a worker run's branch.
func runBranch(lines []string) string {
	l, _ := Has(lines, "branch")
	b, _, _ := strings.Cut(strings.TrimPrefix(l, "branch "), " in ")
	return b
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
			r.Append(fs, "warning not written: "+err.Error())
			return
		}
		r.Append(fs, "warned "+stamp(s.O.Now()))
	}}
}

// hasWarned: the run's record holds its `warned` line.
func hasWarned(lines []string) bool { _, ok := Has(lines, "warned"); return ok }
