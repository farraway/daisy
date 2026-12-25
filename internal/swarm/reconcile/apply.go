package reconcile

import (
	"errors"
	"fmt"
	"io"
	iofs "io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/fence"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/mirror"
	"daisy/internal/swarm/runner"
	"daisy/internal/swarm/state"
)

// Swarm is one `swarm apply`'s view of its swarm: the declaration, the
// forge, Docker and <state> (section 11, apply), and the containers this
// process started and has not yet collected. The caller sets Cfg before
// each pass, re-read and validated (pass step 1).
type Swarm struct {
	O          ops.Ops
	Place      declare.Place // where the swarm was found (section 11, Finding the swarm)
	WS, Local  string        // WS is Place.Root
	Root       string        // $DAISY_ROOT, the installed root: PraxisFile and TestingFile (section 7.3)
	Config     string        // $DAISY_CONFIG, where the registry names the home <state>/home names
	Cfg        declare.Config
	Forge      forge.Adapter
	Runner     runner.Runner
	SwarmLogin string
	User       string                   // the host's uid:gid
	Secret     func(name string) string // a variable as check-secrets resolves it
	// Open opens the forge under the maintainer's token for a comment
	// command's verb (section 6, The comment commands; Maintainer.Comment).
	// Nil runs none.
	Open     Opener
	Stopping func() bool // the loop was signalled: launch nothing more (nil: never)
	Out, Err io.Writer

	// What outlives a pass, for the process's life.
	live       map[string]*live     // run directory → its container in flight
	given      map[string][]string  // run directory → the secrets its member was given
	faulted    []string             // the runs this process collected in a fault since faultPause last looked
	closedRead bool                 // the milestone step has read the closed issues once
	driftSeen  bool                 // a pass has compared the configuration with the pushed head (drift)
	drifting   []string             // the paths that drifted at the last comparison
	unchecked  []string             // the warnings warnUnchecked printed last
	strays     []string             // the stray containers warnStrays warned of last
	qaLost     string               // the explored commit base no longer holds, warned of (explored)
	ciTold     []string             // the lines warnCI printed last
	passStart  time.Time            // when the running pass began: <state>/pass's time
	closedSeen map[int]closedThread // closed issue → its thread's word for the batch's closed list, as last read (recentlyClosed)

	pass // this pass's, made anew at each pass's start (newPass); a Swarm used outside a pass has the zero pass
}

// pass is what one pass reads, counts and remembers, and the next pass
// starts without: Pass makes it anew (newPass) before its step (2).
type pass struct {
	mine      int                  // the swarm's containers running at the pass's start
	started   int                  // containers this process started in this pass, members and checks
	moves     map[int]string       // issue → the stage this pass moved it to after step (5) gave its pull request the label
	collected int                  // runs collected in this pass
	fetched   bool                 // this pass has fetched the mirrors
	commits   map[string]string    // the pass's commits, by repository (Commits), in a swarm repository's clone; read once fetched
	pinErr    map[string]error     // a reference's pin this pass's fetch did not bring, by its name; read once fetched
	ci        []CIDiffer           // the repositories whose CI differs, as warnCI read them this pass
	ciErr     error                // warnCI's read refused this pass: notify tells nothing
	followUps *followUpsFiler      // the pass's follow-ups, the issues carrying swarm:follow-up read once (listPulls)
	approved  []approved           // the review-2-approved issues step (5) read, for the merge queue
	reviewing []approved           // the review-0-ready and review-1-in-progress issues step (5) read, for the merge queue
	awaiting  []queued             // the heads the merge step found waiting for their merge check (gate off)
	mains     map[string]MainState // each repository's base as the pass read it (section 12.1, rule 4), nil until read
	verdicts  Verdicts             // the checks' verdicts mains was read with
	fixOpen   map[int]bool         // a breaking job's issue read open or closed this pass
}

// newPass is a pass's state at its start, mine of the swarm's containers
// running: the moves and the breaking jobs' issues recorded from here
// (a Swarm outside a pass records neither).
func newPass(mine int) pass {
	return pass{mine: mine, moves: map[int]string{}, fixOpen: map[int]bool{}}
}

// openers is whose pull requests are the swarm's (section 10, Pulls):
// the swarm's login and trusted's, so a maintainer's own counts and any
// other login's never does.
func openers(swarmLogin string, trusted []string) []string {
	return append(slices.Clone(trusted), swarmLogin)
}

// pulls is issue n's swarm pull requests, by slice: Pulls with the
// swarm's openers.
func (s *Swarm) pulls(n int) ([]forge.Pull, error) {
	return s.Forge.Pulls(n, openers(s.SwarmLogin, s.Cfg.Trusted))
}

// pullsOf is pulls for each issue of ns, by issue, read at once
// (forge.PullsOf: one listing of each declared repository when the
// adapter lists so): for a loop over issues that writes no pull request
// between the read and its use.
func (s *Swarm) pullsOf(ns []int) (map[int][]forge.Pull, error) {
	return forge.PullsOf(s.Forge, ns, openers(s.SwarmLogin, s.Cfg.Trusted))
}

// live is a container this process started, a member or a worker run's
// check: done is closed once its Wait has returned, with how and when it
// ended.
type live struct {
	step    string // "" for a member, "deps" or "check" for a worker run's step (section 7.6, step 4)
	adopted bool   // started by another process, held to its deadline (section 7.10, rule 2)
	done    chan struct{}
	exit    runner.Exit
	err     error
	at      time.Time // when its Wait returned: the run's end line's time
}

func (s *Swarm) stopping() bool { return s.Stopping != nil && s.Stopping() }

// launchesNothing: the pass launches nothing more (section 6, rule 4):
// every member slot is taken, by the containers running at the pass's
// start and those it started since, a check included, or the swarm is
// paused, a second fault in a row included, or the loop was signalled.
func (s *Swarm) launchesNothing() bool {
	return s.mine+s.started >= s.Cfg.MaxMembers || s.paused() != "" || s.stopping()
}

func (s *Swarm) state() state.Dir { return s.Cfg.Forge.State(s.Local) }
func (s *Swarm) owner() string    { return owner(s.Cfg) }

// outputs is where the pass reads whole a run's output the forge holds
// cut (runOutputs).
func (s *Swarm) outputs() runOutputs { return runOutputs{FS: s.O.FS(), State: s.state()} }

func (s *Swarm) git() mirror.Git { return mirror.Git{O: s.O, WS: s.WS, State: s.state()} }

func (s *Swarm) repo(name string) (declare.Repo, bool) {
	for _, r := range s.Cfg.Repos {
		if r.Name == name {
			return r, true
		}
	}
	return declare.Repo{}, false
}

// Pass is one pass of `apply` (section 11): first, with the merge gate
// off, the warning of each repository with no check (warnUnchecked);
// (2) the containers this
// process started that have ended, and every run left uncollected,
// collected, then each line of <state>/capacity whose reset has passed
// removed (section 7.10); (3) the abandoned and the orphans over time, then the
// owner's hold released when every issue it waits on is closed; (4) paused;
// (5) each stage's issues, their pull requests given the issue's label,
// and the role rule's launches up to max_members; (6) the merge step with
// the merge gate off; (7) the owner's batch trigger, then the
// QA's; (8) the comparison with CI told (warnCI), then unless
// signalled, the maintainer's flag set and cleared by the stages, each
// open issue's pull requests listed in its body, then the forge
// milestones mirroring the briefs, and with notify each new item
// waiting for the maintainer told (section 5, Notify); in a swarm
// repository's clone, Drift (section 11); (9) the summary line. With
// wait (`--once`), every container launched is waited for and collected,
// a worker run's check included, before (8), so that the flag follows
// the labels the collections moved and a batch's proposals are put in
// their milestones in the pass that ran it. A forge, git or docker error
// is returned after the pass's other work; (8) only warns.
func (s *Swarm) Pass(wait bool) error {
	s.passStart = s.O.Now()
	s.step("(2) running set")
	defer s.passEnd()
	if s.live == nil {
		s.live, s.given = map[string]*live{}, map[string][]string{}
	}
	if p, ok := s.Forge.(interface{ NewPass() }); ok {
		p.NewPass() // an adapter's reads held for one pass (the gitea adapter's label ids)
	}
	if d, ok := s.Forge.(forge.Declarer); ok {
		names := make([]string, len(s.Cfg.Repos))
		for i, r := range s.Cfg.Repos {
			names[i] = r.Name
		}
		d.Declare(names) // swarm.json's repositories as this pass read them, not the start's
	}
	s.warnUnchecked()
	running, err := s.Runner.Running()
	if err != nil {
		return err
	}
	s.warnStrays()
	mine := 0
	for _, c := range running {
		if strings.HasPrefix(c.Swarm, s.Cfg.Forge.Repo+"#") {
			mine++
		}
	}
	s.pass = newPass(mine)
	s.step("(3) collection")
	errs := []error{s.collectAll(running, !wait), s.expireCapacity(), s.release()}
	launched := 0
	s.step("(5) stages")
	if paused := s.paused(); paused != "" {
		fmt.Fprintf(s.Out, "Paused since %s (%s): launching nothing\n", strings.TrimPrefix(paused, "paused "), s.state().Paused())
		errs = append(errs, s.stages(running, nil))
	} else {
		launch := func(l *Launch) error {
			if s.launchesNothing() {
				return nil
			}
			if err := s.fetch(); err != nil {
				return err
			}
			ok, err := s.launch(l, running)
			if ok {
				launched++
			}
			s.faultPause()
			return err
		}
		if err := s.stages(running, launch); err != nil {
			errs = append(errs, err)
		} else {
			merged := map[string]bool{} // the repositories whose base the merge step moved
			if !s.Cfg.Gates.Merge && s.paused() == "" && !s.stopping() {
				s.step("(6) merge step")
				errs = append(errs, s.mergeStep(merged))
			}
			// The main checks (section 12.1, rule 4), then the merge
			// queue's (rule 3), under either gate, each a launch of the
			// pass.
			s.step("(6) main checks")
			k, err := s.mainChecks(merged)
			launched += k
			errs = append(errs, err)
			if err == nil {
				s.step("(6) merge queue")
				k, err = s.mergeQueue(merged)
				launched += k
				errs = append(errs, err)
			}
			s.step("(7) owner batch")
			errs = append(errs, s.batch(running, launch))
			s.step("(7) qa batch")
			errs = append(errs, s.qa(running, launch))
		}
	}
	if wait {
		s.step("drain")
		errs = append(errs, s.Drain())
	}
	s.step("(8) flag, pull requests, milestones, notify")
	s.warnCI()
	if !s.stopping() {
		open := s.flags()
		s.copyMoved()
		s.listPullsOf(open)
		s.milestones(open)
		s.notify()
	}
	s.drift()
	s.step("(8) journal")
	errs = append(errs, s.Journal())
	fmt.Fprintf(s.Out, "Pass %s: launched %d, collected %d, running %d\n", s.O.Now().Format("15:04:05"), launched, s.collected, s.mine)
	return errors.Join(errs...)
}

// step records in <state>/pass the step the pass is at, `since <the
// pass's start>: <step>` (section 2), which status shows once the pass
// has outlived interval (section 11); a refused write is a warning.
func (s *Swarm) step(name string) {
	line := "since " + s.passStart.UTC().Format(time.RFC3339) + ": " + name + "\n"
	if err := s.O.FS().WriteFile(s.state().Pass(), []byte(line), 0o644); err != nil {
		fmt.Fprintf(s.Err, "⚠ %s not written: %v\n", s.state().Pass(), err)
	}
}

// passEnd removes <state>/pass at the pass's end, however it ends.
func (s *Swarm) passEnd() {
	if err := s.O.FS().Remove(s.state().Pass()); err != nil && !errors.Is(err, iofs.ErrNotExist) {
		fmt.Fprintf(s.Err, "⚠ %s not removed: %v\n", s.state().Pass(), err)
	}
}

// fetch brings the mirrors up to date, once per pass, before the pass's
// first launch or its first reading of the briefs (section 7.1, step
// 1): the swarm repository's first; each declared repository's; with
// notes the notes' clone; and each reference's pin when its mirror lacks
// it, a pin not fetched being each run's fault (resource refused), not
// the pass's. The pass's commits are then read from the mirrors.
func (s *Swarm) fetch() error {
	if s.fetched {
		return nil
	}
	g := s.git()
	if err := g.FetchSwarm(repoName(s.Cfg.Forge.Repo)); err != nil {
		return err
	}
	for _, r := range s.Cfg.Repos {
		if err := g.Fetch(r); err != nil {
			return err
		}
	}
	if s.Cfg.Notes {
		w, err := s.notesRepo()
		if err == nil {
			err = w.Refresh()
		}
		if err != nil {
			return err
		}
	}
	s.pinErr = map[string]error{}
	for _, r := range s.Cfg.References {
		if _, err := g.FetchPin(r); err != nil {
			s.pinErr[r.Name] = err
		}
	}
	s.commits = Commits(g, s.Cfg)
	s.fetched = true
	return nil
}

// Drain waits for every container this process started, collecting each
// run as it ends (a worker run's check started and waited for in turn):
// `--once`'s, the loop draining nothing (section 7.10, rule 2).
func (s *Swarm) Drain() error {
	var errs []error
	for {
		// The runs it launched, not those it holds for another process.
		dirs := slices.Sorted(func(yield func(string) bool) {
			for d, l := range s.live {
				if !l.adopted && !yield(d) {
					return
				}
			}
		})
		if len(dirs) == 0 {
			break
		}
		for _, dir := range dirs {
			<-s.live[dir].done
			r, _ := runOf(dir)
			if err := s.settle(r); err != nil {
				errs = append(errs, err)
				continue
			}
			if err := s.collect(r); err != nil {
				errs = append(errs, err) // retried at the next pass
			}
		}
	}
	s.faultPause()
	return errors.Join(errs...)
}

// collectAll is pass steps (2) and (3): each container of this process
// that has ended recorded, each run left uncollected collected, each
// check whose apply died started again, and of the runs another apply
// started whose container is gone, one whose member finished (Finished)
// marked ended and collected from it, any other abandoned, and one whose
// container has outlived timeout stopped and abandoned.
func (s *Swarm) collectAll(running []runner.Running, adopt bool) error {
	fs := s.O.FS()
	runs, err := Runs(fs, s.state())
	if err != nil {
		return err
	}
	slices.SortFunc(runs, func(a, b Run) int { return strings.Compare(a.Dir, b.Dir) })
	timeout, _ := time.ParseDuration(s.Cfg.Timeout) // validated
	over := func(at string) bool {
		t, err := time.Parse(time.RFC3339, at)
		return err == nil && s.O.Now().Sub(t) > timeout
	}
	isRunning := func(name string) bool {
		return slices.ContainsFunc(running, func(c runner.Running) bool { return c.Name == name })
	}
	var errs []error
	for _, r := range runs {
		if l := s.live[r.Dir]; l != nil {
			select {
			case <-l.done:
				if err := s.settle(r); err != nil {
					errs = append(errs, err)
					continue
				}
			default:
				// Its wait has not returned: collected all the same once
				// its container is gone and its status written (section
				// 7.10, rule 2; request F36), else left to its wait.
				name, status := s.containerName(r.N, r.Word(), r.K), r.exitStatus
				if l.step != "" {
					name, status = s.containerName(r.N, stepName(r, l.step), r.K), r.stepStatus
				}
				if _, ok := status(fs); !ok || isRunning(name) {
					continue
				}
				delete(s.live, r.Dir)
			}
		}
		res, err := r.Result(fs)
		if err != nil {
			errs = append(errs, err) // the pass's error; the runs after it collected all the same
			continue
		}
		if res.Collected() {
			continue
		}
		now := endStamp(s.O.Now())
		if res.End() == "" && !r.Check() { // a merge or main check has no member, its steps alone (section 12.1)
			started, ok := res.Started()
			if !ok {
				continue
			}
			name := s.containerName(r.N, r.Word(), r.K)
			end, more, own := keyAbandoned, []entry(nil), true
			detached := res.Detached() // launched detached, by this build (section 7.10, rule 2)
			code, exited := r.exitStatus(fs)
			deadline, _ := res.Deadline()
			switch {
			case isRunning(name) && detached && s.O.Now().Before(deadline):
				// Held to the deadline its record names, by a timer
				// (section 7.10, rule 2): the loop adopts it.
				if adopt {
					warn := runner.Warning{}
					if at, ok := res.StartedAt(); ok && !res.Warned() {
						warn = s.warning(r, at, deadline, s.O.Now())
					}
					s.hold(r.Dir, s.Runner.Watch(name, deadline, warn), "", true)
				}
				continue
			case isRunning(name) && detached:
				// Past its deadline: stopped, a timeout of its own.
				if err := s.Runner.Stop(name); err != nil {
					errs = append(errs, err)
					continue
				}
				own = false // its end line is exited's
				if err := s.exited(r, keyTimeout.line(now), 0, true); err != nil {
					return err
				}
			case isRunning(name):
				if !over(started) {
					continue
				}
				if err := s.Runner.Stop(name); err != nil {
					errs = append(errs, err)
					continue
				}
			case detached && exited:
				// Collected from its files, with its cost and its
				// provider's fault, whichever apply launched it.
				own = false // its end line is exited's
				if err := s.exited(r, keyExited.line(strconv.Itoa(code), now), code, false); err != nil {
					return err
				}
			case detached:
			default:
				if ended, res := r.Finished(fs); ended {
					end, more = keyEnded, res // its member finished: collected from out.md as its own pass would
				}
			}
			// The end line first: collect restores the issue's stage and
			// only then records `collected`, so a forge error is retried.
			if own {
				if err := r.Append(fs, append([]entry{end.line(now)}, more...)...); err != nil {
					return err
				}
			}
		}
		if step, at := pending(res); step != "" {
			name := s.containerName(r.N, stepName(r, step), r.K)
			since, _ := res.SinceRerun()
			deadline, detached := since.StepDeadline(step)
			switch {
			case isRunning(name) && detached && s.O.Now().Before(deadline):
				if adopt {
					s.hold(r.Dir, s.Runner.Watch(name, deadline, runner.Warning{}), step, true)
				}
				continue
			case isRunning(name) && (detached || over(at)):
				if err := s.Runner.Stop(name); err != nil {
					errs = append(errs, err)
					continue
				}
				if err := s.stepEnded(r, step, stepKey(step, "timeout").line(), 0, now); err != nil {
					return err
				}
			case isRunning(name):
				continue
			default:
				// Gone: collected from the files its sh wrote, or with
				// none started again (section 7.10, rule 2).
				code, ok := r.stepStatus(fs)
				if !ok {
					if err := s.startStep(r, res, step); err != nil {
						errs = append(errs, err)
					}
					continue
				}
				if err := s.stepEnded(r, step, stepKey(step, "exited").line(strconv.Itoa(code)), code, now); err != nil {
					return err
				}
			}
		}
		if err := s.collect(r); err != nil {
			errs = append(errs, err)
		}
	}
	s.faultPause()
	return errors.Join(errs...)
}

// pending is the worker run's step, its dependency step ("deps") or its
// check, that started and has no end line yet, and when it started; ""
// when neither is. A rerun's step is read from the lines after `check
// rerun` (section 7.9).
func pending(res Result) (step, at string) {
	res, _ = res.SinceRerun()
	for _, step := range []string{"deps", "check"} {
		at, started := res.StepStartedLast(step) // the last: a step started again
		if !started {
			continue
		}
		_, exited := res.StepExited(step)
		_, fault := res.Fault()
		if !exited && !res.StepTimedOut(step) && !fault {
			return step, at
		}
	}
	return "", ""
}

// paused is the pause's line, "" when the swarm is not paused
// (state.Dir.PausedLine).
func (s *Swarm) paused() string { return s.state().PausedLine(s.O.FS()) }

// faultPause writes <state>/paused when the two most recently ended runs
// both ended in a swarm fault that is no capacity fault (section 7.7;
// section 7.10, The fallback), by their end lines' times
// (endStamp; a tie by run directory), and the newer was collected in a
// fault by this process since faultPause last looked: a pause the
// maintainer resumed is not taken again from the same two runs.
func (s *Swarm) faultPause() {
	mine := s.faulted
	s.faulted = nil
	if len(mine) == 0 || s.paused() != "" {
		return
	}
	fs := s.O.FS()
	runs, err := Runs(fs, s.state())
	if err != nil {
		return
	}
	type ended struct {
		at     time.Time
		dir    string
		reason string
	}
	var es []ended
	for _, r := range runs {
		res, _ := r.Result(fs)
		if !res.Collected() {
			continue
		}
		e := ended{dir: r.Dir, at: res.LastEnd()}
		if reason, ok := res.Fault(); ok && !isCapacity(reason) {
			// A capacity fault counts towards no pause (section 7.10):
			// it is read as no fault, so neither of two in a row is one.
			e.reason = reason
		}
		es = append(es, e)
	}
	slices.SortFunc(es, func(a, b ended) int {
		if c := a.at.Compare(b.at); c != 0 {
			return c
		}
		return strings.Compare(a.dir, b.dir)
	})
	if len(es) < 2 || es[len(es)-1].reason == "" || es[len(es)-2].reason == "" || !slices.Contains(mine, es[len(es)-1].dir) {
		return
	}
	if err := s.state().Pause(fs, stamp(s.O.Now()), "swarm fault: "+es[len(es)-1].reason); err != nil {
		fmt.Fprintf(s.Err, "Error: swarm: %v\n", err)
	}
}

func (s *Swarm) containerName(n int, word string, k int) string {
	o, repo, _ := strings.Cut(s.Cfg.Forge.Repo, "/")
	return fmt.Sprintf("daisy-swarm.%s.%s.%d.%s.%d", o, repo, n, word, k)
}

// StageOf is the issue's one stage label (lifecycle.IsStage: the flag and
// the terminals are none); ok is false with none or more than one
// (section 5: an issue with two is skipped).
func StageOf(is forge.Issue) (stage string, ok bool) {
	n := 0
	for _, l := range is.Labels {
		if lifecycle.IsStage(l) {
			stage, n = l, n+1
		}
	}
	return stage, n == 1
}

// stageOrder is section 5's labels in order: every stage is read, its
// current pull request given its label, and the stages with a role
// launched.
var stageOrder = lifecycle.Stages

// stages is pass step (5): for each label in order, each open issue's
// thread and pull requests read, its current pull request given the
// issue's label, and launch called with the job of every issue whose role
// the trigger rule says runs (section 6), by stage then number; launch nil
// launches nothing (paused).
func (s *Swarm) stages(running []runner.Running, launch func(*Launch) error) error {
	fs := s.O.FS()
	runs, err := Runs(fs, s.state())
	if err != nil {
		return err
	}
	decided := map[int]bool{} // an issue's roles are decided once a pass, though its launch moves it to a stage read later
	for _, label := range stageOrder {
		issues, err := s.Forge.Issues(forge.Open, label)
		if err != nil {
			return err
		}
		for _, listed := range issues {
			n := listed.Number
			is, pulls, ok, err := s.atStage(n, label)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			// The job's workspace built once, before any launch on it
			// (section 7.8, Rollout); a file of the job's it cannot use
			// blocks the issue alone, its workspace not built.
			if blocked, err := s.replay(is, pulls); err != nil {
				if _, err = s.blockUnusable(is, err); err != nil {
					return fmt.Errorf("#%d: workspace: %w", n, err)
				}
				continue
			} else if blocked {
				if is, pulls, ok, err = s.atStage(n, label); err != nil {
					return err
				} else if !ok {
					continue
				}
			}
			// The comment commands before the role rule, so that what
			// they wrote is read as it is now (section 6).
			if ran, err := s.commands(is, pulls); err != nil {
				return err
			} else if ran {
				if is, pulls, ok, err = s.atStage(n, label); err != nil {
					return err
				} else if !ok {
					continue
				}
			}
			j := &Job{Cfg: s.Cfg, Host: s.Cfg.Forge.ForgeHost(), SwarmLogin: s.SwarmLogin, N: n, Label: label, Time: s.O.Now(), Issue: is, Pulls: pulls, Known: s.mirrors(), Outputs: s.outputs()}
			cur, open := j.current()
			if open {
				if err := s.copyLabel(n, cur, label); err != nil {
					return err
				}
			}
			delete(s.moves, n) // copied as it is now; a launch below records its move again
			if slices.Contains(is.Labels, lifecycle.Blocked) {
				// The maintainer's word lifts the block, paused or not,
				// at a stage with a role or none (section 6).
				if err := s.lift(j, cur, open); err != nil {
					return err
				}
				is = j.Issue
			}
			switch label { // the merge queue's, read once (section 12.1, rule 3)
			case lifecycle.ReviewApproved:
				s.approved = append(s.approved, approved{is, pulls})
			case lifecycle.ReviewReady, lifecycle.ReviewInProgress:
				s.reviewing = append(s.reviewing, approved{is, pulls})
			}
			roles := stageRoles[label]
			// A pending amendment request runs the architect in the
			// stage's role's place, at review-2-approved too (section 6,
			// The amendment).
			amending := !slices.Contains(is.Labels, lifecycle.Question) && len(j.requests()) > 0 && j.amendable()
			if len(roles) == 0 && !amending || launch == nil || decided[n] {
				continue
			}
			if held := Held(is.Labels); held != "" {
				continue // rule 1: blocked, or paused by the maintainer
			}
			review := onPull(label)
			if review && !open {
				fmt.Fprintf(s.Err, "⚠ #%d: %s but its current pull request is not open; skipped\n", n, label)
				continue
			}
			// The plan and rule 1's hold before the pull request's thread is
			// read: a held issue costs the forge no read but its dependencies.
			if err := j.readPlan(); err != nil {
				if _, err = s.blockUnusable(is, err); err != nil {
					return fmt.Errorf("#%d: %w", n, err)
				}
				continue
			}
			if deps, err := OpenDependencies(s.Forge, n, j.dependencies(s.Cfg.Trusted), s.Err); err != nil {
				return err
			} else if len(deps) > 0 {
				continue // rule 1: an open dependency, declared or the maintainer's `Blocked by #<m>` (section 12.1, rule 1)
			}
			marks := marksOf(IssueThread(is), s.SwarmLogin)
			if open {
				if j.Pull == nil {
					if j.Pull, err = s.pullThread(cur); err != nil {
						return err
					}
				}
				j.Check = CheckSection(fs, runs, n, cur.HeadSHA, s.repoCheck(cur.Repo), s.Cfg.Timeout)
				j.Artifacts = Artifacts(fs, runs, n, cur.HeadSHA)
				marks = append(marks, marksOf(j.pullEntries(cur), s.SwarmLogin)...)
			}
			turn := Turn{Label: label, Running: s.busy(running, runs, n)}
			questioned := slices.Contains(is.Labels, lifecycle.Question)
			if label == lifecycle.PlanAccepted && !open && len(turn.Running) == 0 && !questioned && !amending {
				// Between slices: rulings changed since the plan, or the
				// maintainer's re-plan request, run the architect in the
				// worker's place (section 6).
				if j.Rulings, err = s.replan(j); err != nil {
					return err
				}
				if e, ok := j.asked(); ok {
					j.Replan = &e
				}
				turn.Replan = len(j.Rulings) > 0 || j.Replan != nil
			}
			turn.Thread = IssueThread(j.Issue)
			switch {
			case questioned:
				// The question's answerer reads the issue thread, where
				// the question is, at any stage (section 6).
				turn.Answerer, j.Question = Answerer(is, s.SwarmLogin), true
			case amending:
				turn.Answerer, j.Requests = declare.ArchitectRole, j.requests()
			case review:
				turn.Thread, turn.Reviews, turn.Head = j.roleThread(cur), j.Pull.Reviews, cur.HeadSHA
			}
			decided[n] = true
			roles = Triggered(turn, s.SwarmLogin, s.Cfg.Trusted)
			if label == lifecycle.PlanAccepted && !open && slices.Contains(roles, declare.WorkerRole) && !s.launchesNothing() {
				// Rule 2 of section 12.1: a slice's first build waits
				// while it overlaps another issue's open slice (read
				// from the mirror as the launch would fetch it, and not
				// at all when no launch can follow).
				if err := s.fetch(); err != nil {
					return err
				}
				if m, err := s.touchRead().overlapping(j); err != nil {
					return fmt.Errorf("#%d: %w", n, err)
				} else if m != 0 {
					continue
				}
			}
			if slices.Contains(roles, declare.WorkerRole) && !s.launchesNothing() {
				// Rule 4 of section 12.1: no worker launches on a
				// repository whose base is red, but on the fix's issue.
				repo := cur.Repo
				if !open {
					_, repo, _ = j.WorkerSlice()
				}
				if held, err := s.redHolds(j, repo); err != nil {
					return fmt.Errorf("#%d: %w", n, err)
				} else if held {
					roles = slices.DeleteFunc(roles, func(r declare.Role) bool { return r == declare.WorkerRole })
				}
			}
			for _, role := range roles {
				persona, parts, err := s.persona(role)
				if err != nil {
					return err
				}
				// The pair's second is launched on j, so on the stage the
				// first's launch wrote, and the in-progress write is made
				// once.
				l := &Launch{Job: j, Role: role, K: NextK(runs, n, role, marks), Persona: persona, Parts: parts}
				if err := launch(l); err != nil {
					return err
				}
				if l.blocked {
					break // the issue is blocked, its note posted once (section 7.8, Rollout)
				}
			}
		}
	}
	return nil
}

// lift is the maintainer's word read on blocked issue j.Issue (section 6,
// The maintainer's word): the threads its stage's role reads the
// maintainer in (roleThread; with the current pull request not open, at
// a stage whose role reads it, none), and the issue thread too when the
// block is a question passed to the maintainer, whose asker reads the
// issue's comments under # Questions; when the maintainer's comment
// there lifts the block (Lifting), swarm:blocked is cleared and
// j.Issue's labels with it. The pull request's thread it reads is kept
// in j.Pull.
func (s *Swarm) lift(j *Job, cur forge.Pull, open bool) error {
	var words []Entry
	switch {
	case onPull(j.Label) && open:
		var err error
		if j.Pull, err = s.pullThread(cur); err != nil {
			return err
		}
		words = j.roleThread(cur)
	case !onPull(j.Label):
		words = IssueThread(j.Issue)
	}
	if onPull(j.Label) && AtAQuestion(j.Issue, s.SwarmLogin) {
		words = append(words, IssueThread(j.Issue)...)
	}
	e, ok := Lifting(j.Issue, words, s.SwarmLogin, s.Cfg.Trusted)
	if !ok {
		return nil
	}
	fmt.Fprintf(s.Out, "#%d block answered by %s at %s\n", j.N, e.Author, stamp(e.Created))
	at := s.issueRef(j.N)
	if err := clearFlag(s.Forge, at, j.Issue.Labels, lifecycle.Blocked, s.Out); err != nil {
		return err
	}
	j.Issue.Labels = slices.DeleteFunc(slices.Clone(j.Issue.Labels), func(l string) bool { return l == lifecycle.Blocked })
	return nil
}

// atStage is issue n with its comments and its pull requests, ok when
// it is open and carries label as its one stage: one moved or closed
// since the list was read is read at its own stage, or at the next pass,
// and one carrying two stages is skipped with a warning.
func (s *Swarm) atStage(n int, label string) (is forge.Issue, pulls []forge.Pull, ok bool, err error) {
	if is, err = s.Forge.Issue(n); err != nil {
		return is, nil, false, err
	}
	var stages []string
	for _, l := range is.Labels {
		if lifecycle.IsStage(l) {
			stages = append(stages, l)
		}
	}
	if len(stages) > 1 {
		if stages[0] == label {
			fmt.Fprintf(s.Err, "⚠ #%d: carries %s and %s; skipped\n", n, stages[0], stages[1])
		}
		return is, nil, false, nil
	}
	if !is.Open || len(stages) == 0 || stages[0] != label {
		return is, nil, false, nil
	}
	pulls, err = s.pulls(n)
	return is, pulls, err == nil, err
}

func (s *Swarm) repoCheck(name string) []string {
	r, _ := s.repo(name)
	return r.Check
}

// busy is rule 2: the roles of this swarm's containers running on issue
// n (in the pass's running set, or started by this process since, this
// pass's launches included; a check's as `check`), and of the runs on n
// with an end line and no `collected`.
func (s *Swarm) busy(running []runner.Running, runs []Run, n int) []string {
	roles := busyOn(s.O.FS(), s.Cfg.Forge.Repo, running, runs, n)
	for dir, l := range s.live {
		if r, ok := runOf(dir); ok && r.N == n {
			word := r.Word()
			if l.step != "" {
				word = stepName(r, l.step)
			}
			roles = append(roles, word)
		}
	}
	return roles
}

// busyOn is rule 2 as the records and the running set show it, which
// status reads too: the roles of swarm repo's containers running on issue
// n (a check's as `check`), and of the runs on n with an end line and no
// `collected`.
func busyOn(fs ops.FS, repo string, running []runner.Running, runs []Run, n int) []string {
	prefix := fmt.Sprintf("%s#%d/", repo, n)
	var roles []string
	for _, c := range running {
		if role, ok := strings.CutPrefix(c.Swarm, prefix); ok {
			roles = append(roles, role)
		}
	}
	for _, r := range runs {
		if r.N != n {
			continue
		}
		res, _ := r.Result(fs)
		if res.Ended() && !res.Collected() {
			roles = append(roles, r.Word())
		}
	}
	return roles
}

// moved records that this pass moved issue n to stage to, for copyMoved.
func (s *Swarm) moved(n int, to string) {
	if s.moves != nil {
		s.moves[n] = to
	}
}

// copyMoved is the copy of step (5) made again, after the flags, for each
// issue the pass moved since step (5) read it (a launch's in-progress
// stage, a collection in the drain of --once, the merge step's, a routine
// job's gate passed): its open current pull request given the stage the
// move wrote, so the pull request's label does not lag the issue's by a
// pass (section 5). A failure is a warning; the next pass copies again.
func (s *Swarm) copyMoved() {
	for _, n := range slices.Sorted(maps.Keys(s.moves)) {
		pulls, err := s.pulls(n)
		if cur, ok := forge.CurrentPull(pulls); err == nil && ok && cur.Open {
			err = s.copyLabel(n, cur, s.moves[n])
		}
		if err != nil {
			fmt.Fprintf(s.Err, "⚠ #%d: pull request label: %v\n", n, err)
		}
	}
}

// copyLabel gives the issue's open current pull request the issue's stage
// label (section 5): one of its own stage labels other than the issue's
// replaced, or the label added; any other label, the flag among them, kept.
func (s *Swarm) copyLabel(n int, p forge.Pull, label string) error {
	var own []string
	for _, l := range p.Labels {
		if lifecycle.IsStage(l) {
			own = append(own, l)
		}
	}
	if len(own) == 1 && own[0] == label {
		return nil
	}
	remove := ""
	for _, l := range own {
		if l != label {
			remove = l
			break
		}
	}
	if err := s.Forge.Relabel(forge.Ref{Repo: p.Repo, N: p.Number}, remove, label); err != nil {
		return err
	}
	fmt.Fprintf(s.Out, "#%d pull %s#%d: %s\n", n, p.Repo, p.Number, label)
	return nil
}

func marksOf(thread []Entry, login string) []Mark {
	var out []Mark
	for _, e := range thread {
		if m, ok := Swarms(e, login); ok {
			out = append(out, m)
		}
	}
	return out
}

func (s *Swarm) pullThread(p forge.Pull) (*PullThread, error) {
	ref := forge.Ref{Repo: p.Repo, N: p.Number}
	cs, err := s.Forge.PullComments(ref)
	if err != nil {
		return nil, err
	}
	rs, err := s.Forge.Reviews(ref)
	if err != nil {
		return nil, err
	}
	ls, err := s.Forge.ReviewComments(ref)
	if err != nil {
		return nil, err
	}
	return &PullThread{cs, rs, ls}, nil
}

// CheckSection is the `# Check` section's text for head (section 7.3):
// the check of the worker run that pushed it, or why there is none.
func CheckSection(fs ops.FS, runs []Run, n int, head string, check []string, timeout string) string {
	if len(check) == 0 {
		return "No check is declared."
	}
	for _, r := range runs {
		if r.N != n || r.Role != declare.WorkerRole {
			continue
		}
		res, _ := r.Result(fs)
		if p := res.Pushed(); p == "" || p != head {
			continue
		}
		result, out, _, ok := checkResult(fs, r, res, timeout)
		if !ok {
			break
		}
		tail := lastLines(out)
		for i := range tail {
			tail[i] = "    " + tail[i]
		}
		return checkLine(check, head, result) + "\n\n" + strings.Join(tail, "\n")
	}
	return "No check result for this head."
}

// checkLine is the `# Check` section's line for a check run on head
// with its result (section 7.3).
func checkLine(check []string, head, result string) string {
	return declare.ShellLine(check) + " on " + head + ": " + result
}

// checkResult is a worker run's check as it ended, `exit <code>` or
// `timeout after <timeout>`, or its dependency step's failure or its test
// services file's refusal, either of which ran no check, and the whole
// output of the one that ended the check, file (check.out or deps.out),
// or the refusal and the services file; ok is false when it has no end.
// A check run again is read from the lines after `check rerun`, the
// rerun's result being the check's (section 7.9).
func checkResult(fs ops.FS, r Run, res Result, timeout string) (result, out, file string, ok bool) {
	const noCheck = "; the check did not run"
	res, _ = res.SinceRerun()
	file = "check.out"
	if code := res.DepsFailed(); code != "" {
		result, file = "dependency step exited "+code+noCheck, "deps.out"
	} else if res.StepTimedOut("deps") {
		result, file = "dependency step timed out after "+timeout+noCheck, "deps.out"
	} else if reason := res.ServicesRefused(); reason != "" {
		file, _, _ = strings.Cut(reason, ": ")
		return "test services refused" + noCheck, reason, file, true
	} else if code, ok := res.StepExited("check"); ok {
		result = "exit " + code
	} else if res.StepTimedOut("check") {
		result = "timeout after " + timeout
	} else {
		return "", "", "", false
	}
	b, _ := fs.ReadFile(filepath.Join(r.Dir, file))
	return result, string(b), file, true
}

// lastLines is the tail of a check's output the report and the `# Check`
// section carry: its last 20 lines.
func lastLines(out string) []string {
	tail := strings.Split(strings.TrimRight(out, "\n"), "\n")
	return tail[max(0, len(tail)-20):]
}

var (
	issuesLine = regexp.MustCompile(`^- Issues: [^/\s]+/[^/\s]+ on \S+$`)
	cloneLine  = regexp.MustCompile(`^- Clone /\S*: [^/\s]+/[^,\s]+, branch \S+, base \S+, `)
	issueHead  = regexp.MustCompile(`^# Issue #[0-9]+: \S`)
	pullHead   = regexp.MustCompile(`^# Pull request [^#\s]+#[0-9]+: \S`)
)

// emptyField: a field of `# Repository` or of an issue or pull request
// heading line in the prompt is empty (section 7.1, step 2). Only
// Daisy's own lines are read: the `- Issues:` and `- Clone ` lines of the
// `# Repository` block, and heading lines outside a fenced block (a
// quoted text's headings are shifted below `# `, section 7.3).
func emptyField(prompt string) bool {
	repository, fences := false, fence.Scan{}
	for _, l := range strings.Split(prompt, "\n") {
		if fences.Line(l) {
			continue
		}
		if strings.HasPrefix(l, "# ") {
			repository = l == "# Repository"
		}
		switch {
		case repository && strings.HasPrefix(l, "- Issues:") && !issuesLine.MatchString(l),
			repository && strings.HasPrefix(l, "- Clone ") && !cloneLine.MatchString(l),
			strings.HasPrefix(l, "# Issue ") && !issueHead.MatchString(l),
			strings.HasPrefix(l, "# Pull request ") && !pullHead.MatchString(l):
			return true
		}
	}
	return false
}
