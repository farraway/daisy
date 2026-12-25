package reconcile

import (
	"bytes"
	"daisy/internal/swarm/declare"
	"errors"
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"slices"
	"strings"

	"daisy/internal/ops"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/mirror"
	"daisy/internal/swarm/runner"
)

// collection is one run's collection (section 7.6): each step first
// checked on the forge and skipped when done there, each step done
// appended to the result, so a collection interrupted by an error is
// retried whole at the next pass without posting twice.
type collection struct {
	s     *Swarm
	r     Run
	res   Result
	head  string // the run's prefix on stdout
	label string // the stage the run was launched on, by its current name
	is    forge.Issue
	at    forge.Ref // the issue
}

// collect posts what an ended run produced and moves the label (section
// 7.6); a worker run whose check is due starts it and is collected once
// the check has ended.
func (s *Swarm) collect(r Run) error {
	res, err := r.Result(s.O.FS())
	if err != nil {
		return err
	}
	if res.Collected() {
		return nil
	}
	switch r.Kind { // no member ran (section 12.1, rules 3 and 4)
	case MergeCheck:
		return s.collectMerge(r, res)
	case MainCheck:
		return s.collectMain(r, res)
	}
	if res.End() == "" {
		return nil
	}
	if step, _ := pending(res); step != "" {
		return nil
	}
	// No container of the run runs now: its test services go first,
	// whatever its outcome (section 7.6, step 4).
	if res, err = s.servicesDown(r, res); err != nil {
		return err
	}
	c := &collection{s: s, r: r, res: res, head: runHead(r), label: res.Label(), at: s.issueRef(r.N)}
	if res.Abandoned() {
		return c.abandoned()
	}
	if err := c.notes(); err != nil {
		return err
	}
	if r.N == 0 {
		return c.batch()
	}
	worker := r.Role == declare.WorkerRole && !res.LaunchFailed()
	if worker {
		if err := c.fetch(); err != nil {
			return err
		}
	}
	// A worker's second failed fetch is a failure of the work even after
	// a fault: its issue is blocked, not relaunched on a clone that cannot
	// be read.
	if reason, ok := c.res.Fault(); ok && !(worker && len(c.res.FetchFailures()) >= 2) {
		fmt.Fprintf(s.Out, "%sfault (%s)\n", c.head, reason)
		if err := c.markCapacity(); err != nil {
			return err
		}
		if worker {
			if err := c.keep(); err != nil {
				return err
			}
		}
		if err := c.restore(); err != nil {
			return err
		}
		return c.end("fault")
	}
	if c.is, err = s.Forge.Issue(r.N); err != nil {
		return err
	}
	if !c.is.Open {
		fmt.Fprintf(s.Err, "⚠ #%d closed during the run; nothing posted\n", r.N)
		return c.end("discarded")
	}
	pulls, err := s.pulls(r.N)
	if err != nil {
		return err
	}
	if err := c.writeHeld(pulls); err != nil {
		return err
	}
	var pull *forge.Pull
	if r.Role.OnPull() {
		pull = c.runPull(pulls)
		onPull := r.Role != declare.WorkerRole || c.label == lifecycle.ChangesRequested
		if pull != nil && !pull.Open || pull == nil && onPull && !res.LaunchFailed() {
			if err := c.restore(); err != nil {
				return err
			}
			return c.end("discarded")
		}
		if !worker && pull != nil && !res.StartedFrom(pull.HeadSHA) {
			if !c.res.Stale() {
				if err := c.step(keyStale.line(pull.HeadSHA)); err != nil {
					return err
				}
			}
			if err := c.restore(); err != nil {
				return err
			}
			return c.end("stale")
		}
	}
	if reason, ok := c.res.Failed(); ok {
		return c.fail(reason)
	}
	out, err := r.Output(s.O.FS())
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return err
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return c.fail("no output")
	}
	secrets := s.secretsOf(r, c.res)
	if hit(out, secrets) {
		return c.fail("secret in output: out.md")
	}
	text := string(out)
	first, _, _ := strings.Cut(text, "\n")
	questionRun := res.Question()
	amendmentRun := res.Amendment()
	if word := offStage(r.Role, first, c.label, questionRun, amendmentRun); word != "" {
		return c.fail(word + " off its stage")
	}
	kind := textKind(r.Role, text, questionRun)
	amends := amendmentRun && kind != textBlocked
	// An architect's text that is a plan comes with its builder plan, or
	// none, read and checked as out.md is (section 7.8, The builder plan),
	// and so does an amendment, which may re-issue it.
	plan := !amends && isPlan(r.Role, text, questionRun)
	// The architect's OVERRULED: at the round limit's first time stands
	// the head as the adversary's approval would, and is no plan (section
	// 7.11, rule 8; T33).
	var over *forge.Pull
	if cur := len(pulls) - 1; r.Role == declare.ArchitectRole && !questionRun && strings.HasPrefix(text, overruled) && cur >= 0 && pulls[cur].Open &&
		AtTheLimitsFirst(c.is, pulls[cur], s.owner(), s.SwarmLogin, s.Cfg.Trusted) {
		over, plan = &pulls[cur], false
	}
	var builder []byte
	if plan || amends {
		if builder, err = r.Builder(s.O.FS()); err != nil && !errors.Is(err, iofs.ErrNotExist) {
			return err
		}
		if hit(builder, secrets) {
			return c.fail("secret in output: builder.md")
		}
		if len(bytes.TrimSpace(builder)) == 0 {
			builder = nil
		}
	}
	if amends {
		return c.amended(amendmentText(text), builder, pulls)
	}
	switch kind {
	case textBlocked:
		return c.blocked(text, pull)
	case textPassedOn:
		return c.toMaintainer(text, first)
	case textAsked:
		return c.ask(text)
	case textAnswer:
		return c.answer(text)
	}
	switch r.Role {
	case declare.OwnerRole:
		if err := c.comment(r.Role, text); err != nil {
			return err
		}
		if c.label == lifecycle.ProposalPosted && !s.Cfg.Gates.Triage {
			if err := c.relabel("T4", lifecycle.ProposalAccepted); err != nil {
				return err
			}
		}
	case declare.ArchitectRole:
		if over != nil {
			return c.overrule(text, *over)
		}
		// On plan-1-accepted (the rulings changed, section 6), STANDS:
		// confirms the plan, which stays accepted; a revised plan goes
		// to the plan gate (T27), or with it off is accepted as written.
		confirms := c.label == lifecycle.PlanAccepted && strings.HasPrefix(strings.TrimRight(first, "\r "), stands)
		if _, bad := SliceRepos(string(out), s.Cfg.RepoNames(), s.mirrors()); len(bad) > 0 && !confirms {
			return c.fail("bad slices: " + numbers(bad))
		}
		if plan {
			if err := s.writePlan(r.N, text, builder); err != nil {
				return err
			}
		}
		if err := c.comment(r.Role, text); err != nil {
			return err
		}
		t, to := "", ""
		switch {
		case c.label == lifecycle.ProposalAccepted && s.Cfg.Gates.Plan:
			t, to = "T5", lifecycle.PlanPosted
		case c.label == lifecycle.ProposalAccepted:
			t, to = "T6", lifecycle.PlanAccepted
		case c.label == lifecycle.PlanAccepted && !confirms && s.Cfg.Gates.Plan:
			t, to = "T27", lifecycle.PlanPosted
		}
		if to != "" {
			if err := c.relabel(t, to); err != nil {
				return err
			}
		}
	case declare.WorkerRole:
		return c.worker(text, pull)
	default:
		return c.review(text, *pull, pulls)
	}
	return c.end("posted")
}

// overrule is T33 (section 7.11, rule 8): the architect's OVERRULED:
// posted on pull request p, not on the issue, then the issue relabelled
// review-1-in-progress, where the adversary's request on p's head stands
// as its approval would (standing) and the sympathetic reviewer reviews
// it.
func (c *collection) overrule(text string, p forge.Pull) error {
	ref := forge.Ref{Repo: p.Repo, N: p.Number}
	existing, err := c.s.Forge.PullComments(ref)
	if err != nil {
		return err
	}
	if err := c.sayLong(ref, existing, c.r.Role, c.runText(c.r.Role, text, "")); err != nil {
		return err
	}
	if err := c.relabel("T33", lifecycle.ReviewInProgress); err != nil {
		return err
	}
	return c.end("posted")
}

// The kinds of a run's text by its first line (section 7.5), which its
// collection posts as textKind says.
const (
	textBlocked  = iota // BLOCKED:, posted as it is
	textPassedOn        // the owner's question, passed to the maintainer
	textAsked           // a question, posted as it is
	textAnswer          // an answer, posted marked ANSWER: (answerText)
	textOwn             // the role's own: a plan, a report or a review
)

// textKind is the kind of role's text, out.md as the collection read it,
// on a question run or not.
func textKind(role declare.Role, text string, questionRun bool) int {
	first, _, _ := strings.Cut(text, "\n")
	switch {
	case strings.HasPrefix(strings.TrimRight(first, "\r "), "BLOCKED:"):
		return textBlocked
	case asks(role, first, questionRun) && role == declare.OwnerRole:
		return textPassedOn
	case asks(role, first, questionRun):
		return textAsked
	case questionRun:
		return textAnswer
	}
	return textOwn
}

// offStage is the word role's output opens with, first its first line,
// when the stage it ran on (label, a question run or not) does not offer
// it (section 7.5): the architect's STANDS: but on plan-1-accepted, the
// architect's or the owner's QUESTION: but on a question run, and
// AMENDMENT: but as the architect's on a question run or on an amendment
// request (the owner never amends); on an amendment request, the
// architect's STANDS:, QUESTION:, ANSWER: and OVERRULED:; "" for any
// other output.
func offStage(role declare.Role, first, label string, questionRun, amendmentRun bool) string {
	first = strings.TrimRight(first, "\r ")
	if amendmentRun {
		for _, w := range []string{stands, question, answer, overruled} {
			if strings.HasPrefix(first, w) {
				return w
			}
		}
		return ""
	}
	switch {
	case (role == declare.OwnerRole || role == declare.ArchitectRole && !questionRun) && strings.HasPrefix(first, amendment):
		return amendment
	case questionRun:
	case role.Answers() && strings.HasPrefix(first, question):
		return question
	case role == declare.ArchitectRole && strings.HasPrefix(first, stands) && label != lifecycle.PlanAccepted:
		return stands
	}
	return ""
}

// isPlan: role's text, on a question run or not, is an architect's plan,
// which its collection writes to the job's workspace with its builder
// plan (section 7.8).
func isPlan(role declare.Role, text string, questionRun bool) bool {
	return role == declare.ArchitectRole && !questionRun && onThePlan(text) && !strings.HasPrefix(text, stands)
}

func (c *collection) step(line entry) error {
	if err := c.r.Append(c.s.O.FS(), line); err != nil {
		return err
	}
	c.res = append(c.res, string(line))
	return nil
}

// end records the run (record), then the outcome and `collected`, and removes the run's clones,
// its folder and its checkout of the resources.
func (c *collection) end(outcome string) error {
	fs := c.s.O.FS()
	if err := c.record(outcome); err != nil {
		return err
	}
	if err := c.r.Append(fs, keyOutcome.line(outcome), keyCollected.line()); err != nil {
		return err
	}
	c.s.collected++
	if outcome == "fault" {
		c.s.faulted = append(c.s.faulted, c.r.Dir)
	}
	delete(c.s.given, c.r.Dir)
	return errors.Join(removeTree(fs, filepath.Join(c.r.Dir, "work")), removeTree(fs, filepath.Join(c.r.Dir, "job")), removeTree(fs, filepath.Join(c.r.Dir, "check")), removeTree(fs, filepath.Join(c.r.Dir, "resources")), c.dropNotes())
}

// removeTree removes a tree a member or a check wrote: when RemoveAll
// fails (a directory left unreadable, mode 000, cannot be listed), each
// directory in it, never through a link, is given the owner's rights,
// then the removal is made again (section 7.6).
func removeTree(fs ops.FS, dir string) error {
	if fs.RemoveAll(dir) == nil {
		return nil
	}
	var open func(string)
	open = func(d string) {
		fs.Chmod(d, 0o700)
		entries, _ := fs.ReadDir(d)
		for _, e := range entries {
			p := filepath.Join(d, e.Name())
			if fi, err := fs.Lstat(p); err == nil && fi.IsDir() {
				open(p)
			}
		}
	}
	open(dir)
	return fs.RemoveAll(dir)
}

// dropNotes removes the run's copy of the notes, kept when they were not
// pushed (`notes kept`), for the maintainer.
func (c *collection) dropNotes() error {
	if c.res.NotesKept() {
		return nil
	}
	return c.s.O.FS().RemoveAll(filepath.Join(c.r.Dir, "notes"))
}

// say posts text marked for role and this run at at (sayLong).
func (c *collection) say(at forge.Ref, existing []forge.Comment, role declare.Role, text string) error {
	return c.sayLong(at, existing, role, c.runText(role, text, ""))
}

// sayLong posts l marked for role and this run at at, by section 7.5's
// rule (prepare), unless existing (its comments) holds it: a reconciler
// note is told by its whole body, since its marker carries the reported
// run's number; then its continuations (continued).
func (c *collection) sayLong(at forge.Ref, existing []forge.Comment, role declare.Role, l long) error {
	text, more, err := c.prepare(l)
	if err != nil {
		return err
	}
	body := marker(role, c.r.K) + text
	if !slices.ContainsFunc(existing, func(e forge.Comment) bool {
		m, ok := Swarms(commentEntry(e), c.s.SwarmLogin)
		return ok && m.Role == role && m.Run == c.r.K && (role != reconciler || c.ownNote(e, body))
	}) {
		if err := c.s.Forge.Comment(at, body); err != nil {
			return err
		}
		fmt.Fprintln(c.s.Out, c.head+"posted comment")
		if err := c.step(keyPosted.line("comment")); err != nil {
			return err
		}
	}
	return c.continued(at, existing, l, more)
}

// ownNote: e, a reconciler note marked with this run's number, is this
// run's own, told by its whole body and its time, at or after the run
// started: a run of the other reviewer with the same number may have
// posted the same words before it, the reviewers' numbers no longer
// advancing together (decision
// [163](docs/swarm/decisions/0163-the-sympathetic-reviewer-after-the-adversary-approves.md)).
func (c *collection) ownNote(e forge.Comment, body string) bool {
	started, _ := c.res.StartedAt()
	return e.Body == body && !e.Created.Before(started)
}

// comment posts on the issue.
func (c *collection) comment(role declare.Role, text string) error {
	return c.say(c.at, c.is.Comments, role, text)
}

// stage is the stage of the run the issue carries now: the in-progress
// stage its launch wrote (InProgress), else the stage it was launched on;
// "" when it carries neither, the maintainer (or, for the pair's second
// reviewer, the first's T22) having moved it. Its home is not its stage:
// the pair's second reviewer, launched on review-1-in-progress, finds the
// issue at review-0-ready only when it was moved there during the run.
func (c *collection) stage() string {
	for _, l := range c.stages() {
		if l != "" && slices.Contains(c.is.Labels, l) {
			return l
		}
	}
	return ""
}

// stages are the stages the run's issue may carry, in the order stage
// reads them: the in-progress stage its launch wrote ("" for none), then
// the stage it was launched on.
func (c *collection) stages() []string { return []string{InProgress(c.r.Role, c.label), c.label} }

// relabel is row t's move of the open issue from the run's stage (stage)
// to to, the labels read again first (AfterRun): an issue the maintainer
// moved during the run is skipped with a warning, a move already made is
// skipped, and a closed issue is left as it is.
func (c *collection) relabel(t, to string) error {
	mv, err := c.s.mover().move(c.at, move{T: t, From: c.stages(), To: to, Reread: AfterRun, Head: c.head})
	if mv.Labels != nil {
		c.is.Labels = mv.Labels
	}
	if err != nil || mv.From == "" {
		return err
	}
	return c.step(keyRelabelled.line(mv.From, to))
}

// reviewReady is the worker's run moving the issue to review-0-ready:
// T8 from a run launched on plan-1-accepted, T12 from one on
// review-3-changes-requested.
func (c *collection) reviewReady() error {
	if c.label == lifecycle.PlanAccepted {
		return c.relabel("T8", lifecycle.ReviewReady)
	}
	return c.relabel("T12", lifecycle.ReviewReady)
}

// movedAway: the open issue, read again, carries neither the run's stage
// nor, with home, the run's home, the maintainer having moved it during
// the run, so a flag set there (flag) is skipped; now is the stage it
// carries, "" for none.
func (c *collection) movedAway(home bool) (now string, moved bool, err error) {
	is, err := c.s.Forge.Issue(c.r.N)
	if err != nil {
		return "", false, err
	}
	c.is.Labels = is.Labels
	if !is.Open || c.stage() != "" || home && slices.Contains(is.Labels, c.home()) {
		return "", false, nil
	}
	now, _ = StageOf(is)
	return now, true, nil
}

// notBlocked ends a reconciler note that blocked nothing, the issue moved
// during the run to now (movedAway).
func notBlocked(now string) string {
	if now == "" {
		now = "no stage"
	}
	return "The issue was moved to " + now + " during the run" + notBlockedTail
}

// notBlockedTail is notBlocked's end, which blocks reads.
const notBlockedTail = ", so it is not blocked."

// resumeWith is a blocking note's sentence naming how the block on issue
// n is lifted (section 6, The maintainer's word; T18): verb ("Comment",
// "Answer") on where, the thread the stage's role reads the maintainer
// in (answeredOn), or `daisy swarm unblock` with its word.
func resumeWith(n int, where, verb, word string) string {
	return fmt.Sprintf("%s on %s to resume, or run `daisy swarm unblock %d <%s>`.", verb, where, n, word)
}

// answeredOn is the thread whose maintainer's comment lifts a block at
// stage: the pull request's in the stages whose role reads it (onPull),
// else the issue's, where the note is.
func answeredOn(stage string) string {
	if onPull(stage) {
		return "its pull request"
	}
	return "this issue"
}

// home is where a run that does not move the issue on leaves it (section
// 5, T22): review-0-ready for a reviewer, whichever of the pair it was,
// and the stage it was launched on for every other role.
func (c *collection) home() string {
	if (c.r.Role.Reviews()) && reviewing(c.label) {
		return lifecycle.ReviewReady
	}
	return c.label
}

// restore takes the issue back home (T22), the in-progress stage undone:
// a run that ends without moving the issue on, a fault, stale, discarded
// or abandoned, leaves it where the role rule finds it again.
func (c *collection) restore() error {
	if InProgress(c.r.Role, c.label) == "" && c.home() == c.label {
		return nil // the launch wrote none, and home is where it launched
	}
	return c.relabel("T22", c.home())
}

// abandoned ends a run whose apply died before its container ended
// (section 7.7): a worker run's commits fetched and kept (7.6, steps 1
// and 2), the issue restored, the run collected, its clone removed.
func (c *collection) abandoned() error {
	if c.r.Role == declare.WorkerRole {
		if err := c.abandonedFetch(); err != nil {
			return err
		}
	}
	if c.r.N != 0 {
		if err := c.restore(); err != nil {
			return err
		}
	}
	fs := c.s.O.FS()
	if err := c.record("abandoned"); err != nil {
		return err
	}
	if err := c.r.Append(fs, keyOutcome.line("abandoned"), keyCollected.line()); err != nil {
		return err
	}
	return errors.Join(removeTree(fs, filepath.Join(c.r.Dir, "work")), removeTree(fs, filepath.Join(c.r.Dir, "job")), removeTree(fs, filepath.Join(c.r.Dir, "resources")), c.dropNotes())
}

// abandonedFetch is an abandoned worker run's steps 1 and 2 (section 7.6):
// what was fetched is kept, an error past the fetch (the trailer's log)
// the pass's; a fetch that fails is retried as fetch retries it, the
// first failure recorded and the pass's error. A clone that reaches
// outside itself or holds no branch, or a second failure in a row, keeps
// nothing, with the warning, so the run is still collected.
func (c *collection) abandonedFetch() error {
	err := c.fetchRef()
	if c.res.Fetched() != "" {
		return errors.Join(err, c.keep())
	}
	if !errors.Is(err, mirror.ErrForeignClone) && !errors.Is(err, mirror.ErrNoBranch) {
		if err := c.step(keyFetchFailed.line(c.fetchReason(err))); err != nil {
			return err
		}
		if len(c.res.FetchFailures()) < 2 {
			return err
		}
	}
	fmt.Fprintf(c.s.Err, "⚠ #%d worker run %d: abandoned; commits not kept (%s)\n", c.r.N, c.r.K, oneLine.Replace(err.Error()))
	return nil
}

// block is T17, swarm:blocked being a flag: the issue taken back home,
// then flagged beside it (section 5), and a question it carried is the
// maintainer's (unquestion).
func (c *collection) block() error {
	if err := c.relabel("T22", c.home()); err != nil {
		return err
	}
	if err := c.flag(lifecycle.Blocked, true); err != nil {
		return err
	}
	return c.unquestion()
}

// flag sets flag (swarm:blocked, or swarm:question) on the open issue at
// the run's stage, or with home at the run's home, where T22 has just
// taken it; the labels read again first: an issue the maintainer moved
// during the run is left as it is.
func (c *collection) flag(flag string, home bool) error {
	is, err := c.s.Forge.Issue(c.r.N)
	if err != nil {
		return err
	}
	c.is.Labels = is.Labels
	at := c.stage() != "" || home && slices.Contains(is.Labels, c.home())
	if !is.Open || !at || slices.Contains(is.Labels, flag) {
		return nil
	}
	if err := c.s.Forge.Relabel(c.at, "", flag); err != nil {
		return err
	}
	c.is.Labels = append(slices.Clone(c.is.Labels), flag)
	fmt.Fprintln(c.s.Out, c.head+strings.TrimPrefix(flag, "swarm:"))
	return c.step(keyFlagged.line(flag))
}

// note posts the reconciler's note on the issue, head then resume and
// kept and the maintainer's mention, then T17. An issue the maintainer
// moved during the run off both the run's stage and its home, which T17
// leaves as it is, gets head and kept then notBlocked in place of resume,
// a note that blocked nothing (blocks) and mentions no one.
func (c *collection) note(head, resume, kept, outcome string) error {
	sep := " " // a head that ends in a paragraph of its own is followed by the next
	if strings.HasSuffix(head, "\n\n") {
		sep = ""
	}
	tail := sep + resume + kept + c.s.mention()
	if now, moved, err := c.movedAway(true); err != nil {
		return err
	} else if moved {
		tail = kept + " " + notBlocked(now)
	}
	// The head, which may name a member's paths, is cut by the rule; the
	// note's end, which says what to do and whom it tells, never is.
	if err := c.sayLong(c.at, c.is.Comments, reconciler, c.runText(reconciler, head, tail)); err != nil {
		return err
	}
	if err := c.block(); err != nil {
		return err
	}
	return c.end(outcome)
}

// fail is a failure of the work (section 7.7): the reason recorded, a
// worker's commits kept, the note and T17.
func (c *collection) fail(reason string) error {
	reason = oneLine.Replace(reason) // as the result holds it, on stdout and in the note alike
	if _, ok := c.res.Failed(); !ok {
		if err := c.step(keyFailed.line(reason)); err != nil {
			return err
		}
	}
	fmt.Fprintf(c.s.Out, "%sfailed (%s)\n", c.head, reason)
	kept, err := c.keptNote()
	if err != nil {
		return err
	}
	head := fmt.Sprintf("%s run %d failed: %s (at %s).", c.r.Role, c.r.K, reason, c.home())
	if strings.HasPrefix(reason, "timeout after ") {
		stopped, err := c.stoppedOutput()
		if err != nil {
			return err
		}
		head += stopped
	}
	return c.note(head, resumeWith(c.is.Number, answeredOn(c.home()), "Comment", "comment"), kept, "failed")
}

// stoppedOutput is what a run stopped at its deadline had written to
// out.md, as its T17 note's head ends with it (section 7.10, rule 5):
// `Its output when it was stopped:` and the text, in paragraphs of their
// own; a sentence in place of a text holding a secret the member was
// given; "" for none. It is never read as the role's text.
func (c *collection) stoppedOutput() (string, error) {
	out, err := c.r.Output(c.s.O.FS())
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return "", err
	}
	text := strings.TrimSpace(string(out))
	switch {
	case text == "":
		return "", nil
	case hit(out, c.s.secretsOf(c.r, c.res)):
		return " Its output when it was stopped held a secret the member was given and is not posted.", nil
	}
	return "\n\nIts output when it was stopped:\n\n" + text + "\n\n", nil
}

// blocked posts the member's BLOCKED: text, on the pull request for the
// worker in reviewed and the reviewers, else on the issue; then the note
// and T17.
func (c *collection) blocked(text string, pull *forge.Pull) error {
	onPull := c.r.Role.Reviews() || c.r.Role == declare.WorkerRole && c.label == lifecycle.ChangesRequested
	if onPull && pull != nil {
		ref := forge.Ref{Repo: pull.Repo, N: pull.Number}
		existing, err := c.s.Forge.PullComments(ref)
		if err != nil {
			return err
		}
		if err := c.say(ref, existing, c.r.Role, text); err != nil {
			return err
		}
	} else if err := c.comment(c.r.Role, text); err != nil {
		return err
	}
	kept, err := c.keptNote()
	if err != nil {
		return err
	}
	resume := resumeWith(c.is.Number, answeredOn(c.home()), "Answer", "answer")
	if c.r.Role.Reviews() {
		resume = "Answer on its pull request to resume." // unblock posts on the issue, which a reviewer does not read
	}
	return c.note(fmt.Sprintf("%s run %d is blocked (at %s).", c.r.Role, c.r.K, c.home()), resume, kept, "blocked")
}

// keptNote keeps a worker run's commits (section 7.6, step 2) and is the
// note's sentence naming their ref; "" when there are none.
func (c *collection) keptNote() (string, error) {
	if c.r.Role != declare.WorkerRole || c.res.LaunchFailed() {
		return "", nil
	}
	if err := c.keep(); err != nil {
		return "", err
	}
	if f := c.res.FetchFailures(); len(f) >= 2 {
		if reason, _ := c.res.Failed(); strings.HasPrefix(reason, "fetch: ") {
			return "", nil // the failure is the fetch's, named already
		}
		return " Its commits could not be fetched from its clone: " + f[len(f)-1] + ".", nil
	}
	if !c.toPush() {
		return "", nil
	}
	return " Its commits are kept in the swarm's mirror as " + runRef(c.r) + ".", nil
}

// runPull is the pull request the run works on: the worker's branch's,
// a reviewer's the issue's current one; nil when there is none.
func (c *collection) runPull(pulls []forge.Pull) *forge.Pull {
	if c.r.Role != declare.WorkerRole {
		if len(pulls) == 0 {
			return nil
		}
		return &pulls[len(pulls)-1]
	}
	branch := c.res.Branch()
	for i := len(pulls) - 1; i >= 0; i-- {
		if pulls[i].Head == branch {
			return &pulls[i]
		}
	}
	return nil
}

func hit(data []byte, secrets []string) bool {
	return slices.ContainsFunc(secrets, func(sec string) bool { return sec != "" && bytes.Contains(data, []byte(sec)) })
}

// secretsOf is what the run's member was given (section 7.6): the env
// value, or the slot's long strings, those this process read at the
// launch and those its credential holds now, read again at the
// collection, since the CLI may have refreshed a slot's login during the
// run and the slot's lock is held through the launch alone (section
// 7.10, rule 2).
func (s *Swarm) secretsOf(r Run, res Result) []string {
	given := slices.Clone(s.given[r.Dir])
	prov, kind, name, _ := res.Credential()
	switch kind {
	case "env":
		return append(given, s.Secret(name))
	case "slot":
		sec, _ := runner.SlotSecrets(s.O.FS(), filepath.Join(s.slotDir(prov), name))
		return append(given, sec...)
	}
	return given
}

// issueRef is issue n of the swarm repository, as the forge's calls on
// an issue take it.
func (s *Swarm) issueRef(n int) forge.Ref {
	return forge.Ref{Repo: repoName(s.Cfg.Forge.Repo), N: n}
}

func repoName(repo string) string { _, r, _ := strings.Cut(repo, "/"); return r }

// mirrors is the repositories <state>/git holds a mirror of: every one
// declared since the swarm began, the swarm repository's among them.
func (s *Swarm) mirrors() []string {
	entries, _ := s.O.FS().ReadDir(s.state().Mirrors())
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}
