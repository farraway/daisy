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
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/provider"
	"daisy/internal/swarm/runner"
)

// launch prepares and starts the run of l (section 7.1): for the worker,
// its slice's repository resolved first; its directory and prompt files,
// read back; the clones; the credential; the argv and the result's first
// lines. It reports whether a container started, and once it has written
// the in-progress stage l.Label is that stage. A run that cannot launch is
// recorded and collected at once; none is made when no slot is free.
// Each step's error says what becomes of the run (abandon).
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
	if err := fs.MkdirAll(filepath.Join(r.Dir, "io"), 0o755); err != nil {
		return false, err
	}
	labels := labelLines(l)
	p, err := s.prepare(l, r)
	if err != nil {
		return s.abandon(l, r, labels, err)
	}
	cred, err := s.credential(l, p, capacity, running)
	if err != nil {
		return s.abandon(l, r, labels, err)
	}
	c, err := s.startHolding(l, r, p, cred, labels)
	if err != nil {
		return s.abandon(l, r, labels, err)
	}
	s.given[r.Dir] = cred.secrets
	s.watch(r.Dir, c, "")
	fmt.Fprintf(s.Out, "%slaunched\n", runHead(r))
	return true, errors.Join(s.capacityNote(l, r, capacity), s.inProgress(l, r))
}

// labelLines are the lines of the result that say what the run was
// launched on, which its collection reads: the issue's stage, and
// whether the run answers a question or an amendment.
func labelLines(l *Launch) []entry {
	var lines []entry
	if l.Label != "" {
		lines = []entry{keyLabel.line(l.Label)}
	}
	if l.Question {
		lines = append(lines, keyQuestion.line()) // the collection's: an answer, not a plan (section 6, The question)
	}
	if len(l.Requests) > 0 {
		lines = append(lines, keyAmendment.line()) // the collection's: an amendment, not a plan (section 6, The amendment)
	}
	return lines
}

// A launch step's error says what becomes of the run's directory
// (abandon): one of these, or any other error, which removes it.
type (
	// failure is a run that failed to launch, recorded and collected at
	// once (section 7.7): its label lines, then start, the
	// launch_failed line and why. Once the result's first lines are
	// written (written), launch_failed and why alone, the run collected
	// though their append fail.
	failure struct {
		start   []entry
		why     entry
		written bool
	}
	// mayBlock is an error given to blockUnusable once the directory is
	// removed: a file of the job's the launch cannot use blocks the
	// issue alone; any other is returned.
	mayBlock struct{ err error }
	// kept is an error that leaves the directory as it is.
	kept struct{ err error }
	// noSlot: no slot is free; the directory is removed and its removal's
	// error returned.
	noSlot struct{}
)

func (f failure) Error() string  { return string(f.why) }
func (b mayBlock) Error() string { return b.err.Error() }
func (k kept) Error() string     { return k.err.Error() }
func (noSlot) Error() string     { return runner.ErrNoSlot.Error() }

// abandon is the one end of a launch that started no container, by its
// step's error (failure, mayBlock, kept, noSlot; any other removes the
// run's directory): labels are the run's label lines.
func (s *Swarm) abandon(l *Launch, r Run, labels []entry, err error) (bool, error) {
	fs := s.O.FS()
	switch e := err.(type) {
	case failure:
		lines := []entry{keyLaunchFailed.line(endStamp(s.O.Now())), e.why}
		if e.written {
			return false, errors.Join(r.Append(fs, lines...), s.collect(r))
		}
		if err := r.Append(fs, slices.Concat(labels, e.start, lines)...); err != nil {
			return false, err
		}
		return false, s.collect(r)
	case mayBlock:
		fs.RemoveAll(r.Dir)
		l.blocked, err = s.blockUnusable(l.Issue, e.err)
		return false, err
	case kept:
		return false, e.err
	case noSlot:
		return false, fs.RemoveAll(r.Dir)
	}
	fs.RemoveAll(r.Dir)
	return false, err
}

// prepared is what a launch prepares before it takes a credential: the
// run's directory filled, its clones, and the container's spec.
type prepared struct {
	ioDir, notesDir, resDir, work string
	repo                          declare.Repo
	branch                        string
	newBranch                     bool
	round                         []entry // a reviewer's round, which its record reads (section 7.6)
	context                       []entry // the sizes system.md and prompt.md were rendered at (contextLines), then delivery file
	system                        string  // system.md's text, which a CLI's instructions file may hold (section 9)
	notesSHA                      string
	at                            time.Time // the run's start
	timeout                       time.Duration
	resourceLines                 []entry
	startLines                    []entry
	svc                           *runner.Services // the worker's or a reviewer's test services (sections 7.6 and 7.9)
	env                           []string         // its variables: its repository's env, then x-daisy-env's (7.9)
	image, workRepo               string
	spec                          runner.Spec
}

// prepare is the launch's steps before the credential, in their order.
func (s *Swarm) prepare(l *Launch, r Run) (*prepared, error) {
	p := &prepared{ioDir: filepath.Join(r.Dir, "io"), notesDir: filepath.Join(r.Dir, "notes"), resDir: filepath.Join(r.Dir, "resources"), work: filepath.Join(r.Dir, "work")}
	for _, step := range []func(*Launch, Run, *prepared) error{s.prepareBranch, s.prepareInputs, s.writePrompt, s.checkoutResources, s.cloneWork, s.buildSpec} {
		if err := step(l, r, p); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// prepareBranch is the run's repository and branch: the worker's slice,
// a reviewer's pull request; the owner and the architect clone every
// repository.
func (s *Swarm) prepareBranch(l *Launch, r Run, p *prepared) error {
	p.branch = s.Cfg.Base
	switch l.Role {
	case declare.WorkerRole:
		sl, name, bad := l.WorkerSlice()
		rp, declared := s.repo(name)
		if len(bad) == 0 && !declared {
			bad = []int{sl}
		}
		if len(bad) > 0 {
			return failure{why: keyFailed.line("bad slices: " + numbers(bad))}
		}
		p.repo, p.branch = rp, fmt.Sprintf("swarm/%d-%d", l.N, sl)
		_, open := l.current()
		p.newBranch = !open
		// Where the run starts, from the slice's kept commit unless a
		// `Start: base` line says otherwise (section 7.8, The start); a
		// kept file it cannot use blocks the issue alone.
		st, err := s.start(l, sl, p.repo, p.branch, !p.newBranch)
		if err != nil {
			return mayBlock{err}
		}
		l.Start = st
	case declare.AdversaryRole, declare.SympatheticRole:
		cur, _ := l.current()
		p.repo, _ = s.repo(cur.Repo)
		p.branch = cur.Head
		rd, _ := l.round(cur)
		p.round = []entry{keyRound.line(strconv.Itoa(rd))}
	}
	return nil
}

// prepareInputs is what the prompt reads, written to the run's directory
// or set on l before the prompt is rendered.
func (s *Swarm) prepareInputs(l *Launch, r Run, p *prepared) error {
	fs := s.O.FS()
	// The run's copy of the notes, indexed for the prompt.
	if s.Cfg.Notes {
		w, err := s.notesRepo()
		if err == nil {
			p.notesSHA, err = w.Export(p.notesDir)
		}
		if err == nil {
			l.Notes, err = ReadNotes(fs, p.notesDir)
		}
		if err != nil {
			return err
		}
		s.staleness(l.Notes)
	}

	// The swarm's notes about each repository the run works in, at the
	// pass's commit (section 4).
	var err error
	if l.Repos, err = s.repoNotes(s.noteRepos(l, p.repo)); err != nil {
		return err
	}

	// The resources as system.md lists them (section 7.3).
	if l.Resources, err = s.listing(); err != nil {
		return err
	}

	// Praxis and the testing skill from the installed root (section 7.3);
	// one that cannot be read is the swarm fault prompt refused (7.7).
	if l.Role.Builds() {
		if l.Praxis, l.Testing, err = s.praxis(); err != nil {
			return failure{why: keyFault.line("prompt: system.md: " + err.Error())}
		}
	}

	// A red main's check output, for the owner's # Main (section 12.1,
	// The red main), written before the launch.
	if l.Batch != nil {
		for _, m := range l.Batch.Main {
			if err := fs.MkdirAll(filepath.Join(p.ioDir, "main"), 0o755); err != nil {
				return err
			}
			if err := fs.WriteFile(filepath.Join(p.ioDir, "main", m.File()), m.Log, 0o644); err != nil {
				return err
			}
		}
	}

	// The open branches, from the mirrors as the pass fetched them
	// (section 7.8): the architect has no branch of its own. Written
	// before the prompt, whose # Job counts them.
	if l.Role.ReadsBranches() {
		ownRepo, ownBranch := p.repo.Name, p.branch
		if l.Role == declare.ArchitectRole {
			ownRepo, ownBranch = "", ""
		}
		if l.Branches, err = s.writeBranches(p.ioDir, ownRepo, ownBranch); err != nil {
			return err
		}
	}

	// What the prompt's # Job points to in the job's workspace (section
	// 7.8, The prompt); a file there it cannot use blocks the issue alone.
	if err := l.readMemory(); err != nil {
		return mayBlock{err}
	}
	return nil
}

// writePrompt renders the prompt files and reads them back, with the
// run's start and deadline, which its Task text names and its record
// holds (section 7.10, rules 2 and 5), and a reviewer's screenshots.
func (s *Swarm) writePrompt(l *Launch, r Run, p *prepared) error {
	fs := s.O.FS()
	p.timeout, _ = time.ParseDuration(s.Cfg.Timeout) // validated
	p.at = s.O.Now()
	l.Deadline = p.at.Add(p.timeout)
	system, prompt := Render(l)
	// A member text it shows that cannot be read from the job's
	// workspace blocks the issue alone (section 7.8, The prompt).
	if err := l.TextErr(); err != nil {
		return mayBlock{err}
	}
	for _, f := range []struct{ name, text string }{{"system.md", system}, {"prompt.md", prompt}} {
		file := filepath.Join(p.ioDir, f.name)
		if err := fs.WriteFile(file, []byte(f.text), 0o644); err != nil {
			return kept{err}
		}
		back, err := fs.ReadFile(file)
		if err != nil || !bytes.Equal(back, []byte(f.text)) {
			return failure{why: keyFault.line("prompt: " + f.name + ": differs")}
		}
	}
	if emptyField(prompt) {
		return failure{why: keyFault.line("prompt: prompt.md: empty field")}
	}
	p.context, p.system = contextLines(system, prompt), system
	if l.Role.Reviews() {
		// The screenshots # Artifacts lists, where the reviewer opens
		// them (section 7.3).
		if err := copyArtifacts(fs, p.ioDir, l.Artifacts); err != nil {
			return err
		}
	}
	return nil
}

// checkoutResources checks the resources out of the mirrors at the
// pass's commits (section 7.1, step 3).
func (s *Swarm) checkoutResources(l *Launch, r Run, p *prepared) error {
	lines, refused, err := s.checkout(p.resDir)
	if err != nil {
		return err
	}
	if refused != "" {
		return failure{why: keyFault.line(refused)}
	}
	p.resourceLines = lines
	return nil
}

// cloneWork makes the run's clones and their start lines, and the
// worker's or a reviewer's variables and test services. A clone that
// fails, or a step of its preparation, is a swarm fault recorded as a
// launch's (section 7.7), collected at once, so the pair's second
// reviewer's issue goes home.
func (s *Swarm) cloneWork(l *Launch, r Run, p *prepared) error {
	persona := l.RunsOn
	cloneFailed := func(err error) error {
		return failure{why: keyFault.line("clone: " + err.Error())}
	}
	clone := func(rp declare.Repo, branch, dir string, also ...string) (string, error) {
		return s.git().Clone(rp, branch, s.Cfg.Base, dir, string(l.Role), s.Cfg.Forge.CommitEmail, declare.CoAuthor(persona.Provider, persona.Model), also...)
	}
	p.image, p.workRepo = p.repo.Image, p.repo.Name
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
			sha, err := clone(rp, s.Cfg.Base, filepath.Join(p.work, rp.Name), also...)
			if err != nil {
				return cloneFailed(err)
			}
			p.startLines = append(p.startLines, keyStart.line(rp.Name, sha))
		}
		p.image, p.workRepo = s.Cfg.Repos[0].Image, s.Cfg.Repos[0].Name
		return nil
	}
	repo, branch := p.repo, p.branch
	from := branch
	if p.newBranch {
		from = s.Cfg.Base
	}
	sha, err := clone(repo, from, filepath.Join(p.work, repo.Name))
	if err != nil {
		return cloneFailed(err)
	}
	if p.newBranch {
		if err := s.git().Branch(filepath.Join(p.work, repo.Name), branch); err != nil {
			return cloneFailed(err)
		}
	}
	unpushed := false
	if l.Role == declare.WorkerRole && l.Start.SHA != "" && l.Start.SHA != sha {
		// The branch made or moved to the kept commit, or to the
		// branch's head past it, fetched from the mirror's run ref
		// while it names the commit, else from the branch, once
		// pushed (start).
		if err := s.git().StartAt(repo.Name, filepath.Join(p.work, repo.Name), branch, l.Start.Ref, l.Start.SHA); err != nil {
			return cloneFailed(err)
		}
		sha = l.Start.SHA
		unpushed = l.Start.Unpushed
	}
	p.startLines = append(p.startLines, keyStart.line(sha))
	if l.Role == declare.WorkerRole {
		p.startLines = append(p.startLines, branchLine(branch, repo.Name))
	}
	if unpushed {
		// The kept commits the run starts from, not yet on the
		// slice's branch: its collection pushes them though the run
		// adds none (section 7.9, The classification; 7.6, step 1).
		p.startLines = append(p.startLines, keyUnpushed.line(sha))
	}
	// The worker's and a reviewer's variables and test services, at
	// the commit its clone starts from, a reviewer's the head it
	// reviews (sections 7.6, step 4, and 7.9, Beside a reviewer);
	// a file refused runs beside none, the worker's check reporting
	// the refusal if the head still holds it.
	p.env = repo.EnvLines()
	ts, ok, refused, err := TestServices(s.git(), repo, sha, s.Cfg.Secrets())
	switch {
	case err != nil:
		return err
	case refused != "":
		fmt.Fprintf(s.Err, "⚠ %stest services refused (%s): launched without them\n", runHead(r), refused)
		p.startLines = append(p.startLines, servicesKey(string(l.Role), "refused").line(refused))
	case ok:
		v := s.services(r, string(l.Role), ts)
		p.svc, p.env = &v, append(p.env, ts.Env...)
	}
	return nil
}

// buildSpec is the container's spec: the run's folder, <run>/job at
// /job, and its children (sections 7.2 and 7.8), their mount points
// made in it as the host user's, so Docker makes none, and none in a
// checkout.
func (s *Swarm) buildSpec(l *Launch, r Run, p *prepared) error {
	fs := s.O.FS()
	persona := l.RunsOn
	jobDir := filepath.Join(r.Dir, "job")
	mounts := []runner.Mount{{Src: jobDir, Dst: JobMount}, {Src: p.work, Dst: WorkMount}, {Src: p.ioDir, Dst: IOMount}}
	if s.Cfg.Notes {
		mounts = append(mounts, runner.Mount{Src: p.notesDir, Dst: NotesMount, ReadOnly: !l.Role.WritesNotes()})
		p.startLines = append(p.startLines, keyNotesBase.line(p.notesSHA))
	}
	if len(p.resourceLines) > 0 {
		mounts = append(mounts, runner.Mount{Src: p.resDir, Dst: ResourcesMount, ReadOnly: true})
		p.startLines = append(p.startLines, p.resourceLines...)
	}
	if l.Batch == nil {
		// The job's workspace, read-only, for a run on an issue (section
		// 7.8, The mount); a batch run has no job.
		mounts = append(mounts, runner.Mount{Src: s.state().Job(l.N), Dst: MemoryMount, ReadOnly: true})
	}
	for _, m := range mounts[1:] {
		if err := fs.MkdirAll(filepath.Join(jobDir, path.Base(m.Dst)), 0o755); err != nil {
			return err
		}
	}
	// A CLI that is not confined starts in its checkout and is given
	// /job, which holds all else (section 9's D).
	workdir := Workdir(persona.Provider, p.workRepo)
	var reads []string
	if workdir != JobMount {
		reads = []string{JobMount}
	}
	// system.md's text in the file the CLI reads its instructions from,
	// <run>/instructions/<name> mounted read-only where the CLI looks,
	// its mount point made first when it lies in /job; or the file named,
	// the CLI unable to read the text as written: recorded, as system.md
	// is still what the record reads (section 9; decision 198).
	argv := provider.Providers[persona.Provider].Adapter.Command(persona.Model, persona.Effort, workdir, IOMount+"/system.md", p.system, IOMount+"/prompt.md", reads)
	if argv.Read {
		p.context = append(p.context, deliveryFileLine())
	}
	if f := argv.File; f.Dir != "" {
		dir := filepath.Join(r.Dir, "instructions")
		if err := fs.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := fs.WriteFile(filepath.Join(dir, f.Name), []byte(f.Text), 0o644); err != nil {
			return err
		}
		if rel, ok := strings.CutPrefix(f.Dir, JobMount+"/"); ok {
			if err := fs.MkdirAll(filepath.Join(jobDir, filepath.FromSlash(rel)), 0o755); err != nil {
				return err
			}
		}
		mounts = append(mounts, runner.Mount{Src: dir, Dst: f.Dir, ReadOnly: true})
	}
	o, rp, _ := strings.Cut(s.Cfg.Forge.Repo, "/")
	p.spec = runner.Spec{Name: s.containerName(l.N, string(l.Role), l.K), Label: fmt.Sprintf("%s/%s#%d/%s", o, rp, l.N, l.Role), User: s.User,
		Mounts: mounts, Workdir: workdir, Image: p.image,
		Argv: exitMarked(argv.Words),
		Env:  p.env}
	if p.svc != nil {
		// Its own network, not internal: the CLI reaches its API through
		// it as through Docker's default bridge (section 7.2).
		p.spec.Network = p.svc.Network
	}
	return nil
}

// launchCredential is the credential a run is launched with: its
// result's line, the secrets its member is given, and the slot whose
// lock the launch holds, nil for a key in a variable.
type launchCredential struct {
	line    entry
	secrets []string
	slot    *runner.Slot
}

// release is the slot's lock released, when the credential holds one.
func (c launchCredential) release() {
	if c.slot != nil {
		c.slot.Release()
	}
}

// credential is the run's credential, set on its spec: the key's
// variable, or a free slot taken, none a capacity line names with the
// model (section 7.10) nor one at its token budget (rule 4).
func (s *Swarm) credential(l *Launch, p *prepared, capacity []Unavailable, running []runner.Running) (launchCredential, error) {
	fs := s.O.FS()
	persona := l.RunsOn
	key := s.Cfg.Keys[persona.Provider]
	if key.Env != nil {
		p.spec.EnvVar, p.spec.EnvValue = *key.Env, s.Secret(*key.Env)
		return launchCredential{line: credentialLine(persona.Provider, "env", *key.Env), secrets: []string{p.spec.EnvValue}}, nil
	}
	holder := fmt.Sprintf("%s#%d/%s run %d since %s", s.Cfg.Forge.Repo, l.N, l.Role, l.K, stamp(s.O.Now()))
	prov := provider.Providers[persona.Provider]
	slots := freeSlots(persona, *key.Slots, capacity) // none a line names with the model (section 7.10)
	// nor one at its token budget (rule 4): another slot may be free
	if key.Tokens != nil {
		spent, err := readSpent(fs, s.state())
		if err != nil {
			return launchCredential{}, err
		}
		at := credentials{spent: spent, now: s.O.Now()}
		slots = slices.DeleteFunc(slots, func(n int) bool {
			_, reached := at.budget(key.Tokens, persona.Provider+"/"+strconv.Itoa(n)).reached()
			return reached
		})
	}
	slot, err := runner.TakeSlot(fs, s.Runner, s.slotDir(persona.Provider), persona.Provider, slots, prov.LoginHint, holder, running)
	var refused *runner.SlotRefused
	switch {
	case errors.Is(err, runner.ErrNoSlot):
		return launchCredential{}, noSlot{}
	case errors.As(err, &refused):
		return launchCredential{}, failure{start: p.startLines, why: keyFault.line(refused.Error())}
	case err != nil:
		return launchCredential{}, err
	}
	p.spec.Credential, p.spec.Slot, p.spec.Home = slot.Credential, slot.Dir, prov.Home
	return launchCredential{line: credentialLine(persona.Provider, "slot", strconv.Itoa(slot.J)), secrets: slot.Secrets, slot: slot}, nil
}

// startHolding writes the argv and the result's first lines, brings up
// the test services and starts the container, the slot's lock held
// through these alone: the running container's daisy.credential label
// holds the slot after (section 7.10, rule 2; section 8). An error
// before the first lines are written keeps the directory as it is.
func (s *Swarm) startHolding(l *Launch, r Run, p *prepared, cred launchCredential, labels []entry) (runner.Container, error) {
	defer cred.release()
	fs := s.O.FS()
	if err := fs.WriteFile(filepath.Join(r.Dir, "argv"), []byte(strings.Join(append([]string{"docker"}, p.spec.Args()...), "\n")+"\n"), 0o644); err != nil {
		return nil, kept{err}
	}
	lines := append(append(p.startLines, labels...), p.context...)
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
	persona := l.RunsOn
	lines = append(append(lines, keyStarted.line(stamp(p.at)), keyDeadline.line(stamp(p.at.Add(p.timeout))), cred.line, keyPersona.line(persona.Provider, persona.Model, persona.Effort)), p.round...)
	if err := r.Append(fs, lines...); err != nil {
		return nil, kept{err}
	}
	if p.svc != nil {
		fault, err := s.servicesUp(r, string(l.Role), *p.svc)
		if err != nil {
			return nil, kept{err}
		}
		if fault != "" {
			return nil, failure{why: fault, written: true}
		}
	}
	c, err := s.Runner.Start(p.spec, l.Deadline.Sub(s.O.Now()), s.warning(r, p.at, l.Deadline, s.O.Now())) // to the deadline it records
	if err != nil {
		return nil, failure{why: keyFault.line("launch: " + err.Error()), written: true}
	}
	return c, nil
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
	t := "T21"
	if to == lifecycle.PlanInProgress {
		t = "T20"
	}
	if _, err := s.mover().move(s.issueRef(l.N), move{T: t, From: []string{l.Label}, To: to, Head: runHead(r)}); err != nil {
		return err
	}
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
// <run>/stdout and <run>/stderr, its cost, its tool calls when the
// output counts them (callsOf) and its provider's fault read from that
// stdout with the adapter of the run's own persona line, then its
// failure or fault by its exit status code, or by the wall clock.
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
	prov, _, _ := s.launched(r, result)
	if provider.Providers[prov].Adapter != nil {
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
	if l, ok := callsOf(prov, stdout); ok {
		lines = append(lines, l)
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
