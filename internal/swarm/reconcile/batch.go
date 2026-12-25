package reconcile

import (
	"errors"
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"daisy/internal/gitx"
	"daisy/internal/ops"
	"daisy/internal/swarm/brief"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/mirror"
	"daisy/internal/swarm/runner"
)

// batch is pass step (7), the owner's batch trigger (section 6, G0): the
// owner runs as issue 0 when nothing runs or waits to be collected on
// issue 0, <state>/owner-held is absent, a brief under resources is
// `active` (Held, below) and the pacing condition holds:
// with the triage gate on, no open issue is proposal-posted and the
// routine jobs at proposal-accepted, which Daisy triaged, are fewer than
// owner.max_open_proposals, and the run proposes the difference; off, the
// open proposal-posted and proposal-accepted issues are fewer than that,
// and it proposes the difference. A pass that launches nothing more
// (launchesNothing) reads nothing for it.
func (s *Swarm) batch(running []runner.Running, launch func(*Launch) error) error {
	if s.launchesNothing() {
		return nil
	}
	fs := s.O.FS()
	if _, err := fs.Stat(s.state().Held(string(declare.OwnerRole))); err == nil {
		return nil
	}
	runs, err := Runs(fs, s.state())
	if err != nil {
		return err
	}
	if len(s.busy(running, runs, 0)) > 0 {
		return nil
	}
	briefs, err := s.briefs()
	if err != nil {
		return err
	}
	if NoActiveBrief(briefs) {
		return nil
	}
	open, err := s.issues(forge.Open)
	if err != nil {
		return err
	}
	waiting := 0
	for _, is := range open {
		switch {
		case slices.Contains(is.Labels, lifecycle.ProposalPosted):
			if s.Cfg.Gates.Triage {
				return nil
			}
			waiting++
		case slices.Contains(is.Labels, lifecycle.ProposalAccepted):
			if s.Cfg.Gates.Triage {
				if slices.Contains(is.Labels, lifecycle.ClassArchitecture) {
					continue // triaged by the maintainer
				}
				full, err := s.Forge.Issue(is.Number)
				if err != nil {
					return err
				}
				if ClassOf(full, s.SwarmLogin, s.Cfg.Trusted) != Routine {
					continue
				}
			}
			waiting++
		}
	}
	p := s.Cfg.Owner.MaxOpenProposals - waiting
	if p <= 0 {
		return nil
	}
	// The prompt's reads, the closed list's above all, can be long: they
	// are told as they start and end (section 11, A pass, step 7).
	start := s.O.Now()
	fmt.Fprintln(s.Out, "Owner batch: reading its prompt")
	followUps, err := s.Forge.Issues(forge.Open, lifecycle.FollowUp)
	if err != nil {
		return err
	}
	b := &Batch{Open: open, FollowUps: followUps, Propose: p, Briefs: briefs}
	if b.Main, err = s.redMains(); err != nil { // section 12.1, The red main
		return err
	}
	if b.Closed, err = s.recentlyClosed(b.active()); err != nil {
		return err
	}
	fmt.Fprintf(s.Out, "Owner batch: prompt read in %s (%d recently closed issues, %d open)\n", s.O.Now().Sub(start).Round(time.Second), len(b.Closed), len(open))
	persona, parts, err := s.persona(declare.OwnerRole)
	if err != nil {
		return err
	}
	return launch(&Launch{Job: &Job{Cfg: s.Cfg, Host: s.Cfg.Forge.ForgeHost(), SwarmLogin: s.SwarmLogin, Time: s.O.Now()},
		Role: declare.OwnerRole, K: NextK(runs, 0, declare.OwnerRole, nil), Persona: persona, Parts: parts, Batch: b})
}

// qa is pass step (7)'s second trigger, the QA's (section 6,
// The QA trigger): with swarm.json declaring it, the QA
// runs as issue 0 when nothing runs or waits to be collected on issue 0,
// <state>/qa-held is absent and its trigger holds on the first
// repository's base at the pass's commit (qaDue); it reports at
// most owner.max_open_proposals failures, and reads the open and the
// recently closed swarm issues so as to report none twice. A pass that
// launches nothing more (launchesNothing) reads nothing for it.
func (s *Swarm) qa(running []runner.Running, launch func(*Launch) error) error {
	if s.Cfg.QA == nil || s.launchesNothing() {
		return nil
	}
	fs := s.O.FS()
	if _, err := fs.Stat(s.state().Held(string(declare.QARole))); err == nil {
		return nil
	}
	runs, err := Runs(fs, s.state())
	if err != nil {
		return err
	}
	if len(s.busy(running, runs, 0)) > 0 {
		return nil
	}
	if err := s.fetch(); err != nil {
		return err
	}
	if due, err := s.qaDue(runs); err != nil || !due {
		return err
	}
	b := &Batch{Propose: s.Cfg.Owner.MaxOpenProposals}
	if b.Open, err = s.issues(forge.Open); err != nil {
		return err
	}
	if b.Closed, err = s.recentlyClosed(nil); err != nil {
		return err
	}
	persona, parts, err := s.persona(declare.QARole)
	if err != nil {
		return err
	}
	return launch(&Launch{Job: &Job{Cfg: s.Cfg, Host: s.Cfg.Forge.ForgeHost(), SwarmLogin: s.SwarmLogin, Time: s.O.Now()},
		Role: declare.QARole, K: NextK(runs, 0, declare.QARole, nil), Persona: persona, Parts: parts, Batch: b})
}

// qaDue: the QA trigger holds (section 6, The QA
// trigger): on the first repository's base at the pass's commit, since
// the commit the newest completed exploration explored (LastQA; with
// none, since the branch began), qa.merges commits or more on the
// first-parent line, or a tag matching qa.tag.
func (s *Swarm) qaDue(runs []Run) (bool, error) {
	product := s.Cfg.Repos[0].Name
	head := s.commits[product]
	if head == "" {
		return false, nil
	}
	from, err := LastQA(s.O.FS(), runs, product)
	if err != nil {
		return false, err
	}
	e, g := s.Cfg.QA, s.git()
	if from != "" {
		if from, err = s.explored(g, product, head, from); err != nil {
			return false, err
		}
	}
	if e.Merges != nil {
		n, err := g.Merges(product, head, from)
		if err != nil || n >= *e.Merges {
			return err == nil, err
		}
	}
	if e.Tag != nil {
		tags, err := g.TagsSince(product, *e.Tag, head, from)
		return len(tags) > 0, err
	}
	return false, nil
}

// explored is from, the commit the last exploration explored, while
// product's head holds it; else "", counting from the branch's start,
// warned of once a process (s.qaLost) when a force-push took from off
// the branch (section 6, The QA trigger).
func (s *Swarm) explored(g mirror.Git, product, head, from string) (string, error) {
	held := false
	if _, err := g.Run(g.Mirror(product), "cat-file", "-e", from+"^{commit}"); err == nil {
		if held, err = g.IsAncestor(product, from, head); err != nil {
			return "", err
		}
	}
	if held {
		return from, nil
	}
	if s.qaLost != from {
		fmt.Fprintf(s.Err, "⚠ qa: %s's %s no longer holds %s, the commit the last exploration explored (it was force-pushed): its merges are counted from the branch's start\n", product, s.Cfg.Base, gitx.Short(from))
		s.qaLost = from
	}
	return "", nil
}

// LastQA is the commit of the first repository, product, that the
// newest completed exploration explored: the `start <product> <sha>`
// line of the newest qa run whose outcome is posted (it reported
// its failures, or none); "" when no run has.
func LastQA(fs ops.FS, runs []Run, product string) (string, error) {
	runs = slices.Clone(runs)
	slices.SortFunc(runs, func(a, b Run) int { return b.K - a.K })
	for _, r := range runs {
		if r.N != 0 || r.Role != declare.QARole {
			continue
		}
		res, err := r.Result(fs)
		if err != nil {
			return "", err
		}
		if res.Outcome() != "posted" {
			continue
		}
		if sha, ok := res.StartIn(product); ok {
			return sha, nil
		}
	}
	return "", nil
}

// briefs is the briefs the batch reads (section 7.3): at the pass's
// commits, the mirrors fetched first (section 7.1, step 1), so that the
// trigger and the prompt read what is pushed.
func (s *Swarm) briefs() ([]brief.Brief, error) {
	if err := s.fetch(); err != nil {
		return nil, err
	}
	return Briefs(s.O, s.Place, s.Cfg, s.state(), s.commits)
}

// NoActiveBrief is the hold on the owner's batch trigger while no brief
// under resources is `active` (section 6, G0): the owner proposes the
// next jobs of an active brief, and with none it would propose from the
// whole tree; status names the hold on its State line.
func NoActiveBrief(briefs []brief.Brief) bool {
	return !slices.ContainsFunc(briefs, func(b brief.Brief) bool { return b.Status == "active" })
}

// issues is every swarm issue in state, listed by forge.SwarmLabels, by
// number.
func (s *Swarm) issues(state forge.State) ([]forge.Issue, error) {
	var out []forge.Issue
	for _, label := range forge.SwarmLabels(state) {
		is, err := s.Forge.Issues(state, label)
		if err != nil {
			return nil, err
		}
		for _, i := range is {
			if !slices.ContainsFunc(out, func(o forge.Issue) bool { return o.Number == i.Number }) {
				out = append(out, i)
			}
		}
	}
	slices.SortFunc(out, func(a, b forge.Issue) int { return a.Number - b.Number })
	return out, nil
}

// recentlyClosed is the batch prompt's closed list (section 7.3): the
// swarm issues closed in the last 30 days, newest first, at most 20, then
// every other closed issue whose Brief: line names an active brief,
// oldest first; each with its merged pull requests and its newest counted
// comment that is not the swarm's.
func (s *Swarm) recentlyClosed(active []brief.Brief) ([]Closed, error) {
	closed, err := s.issues(forge.Closed)
	if err != nil {
		return nil, err
	}
	recent, older := Recent(closed, s.O.Now())
	var rest []forge.Issue
	for _, is := range older {
		path, _ := BriefOf(is, s.SwarmLogin)
		if slices.ContainsFunc(active, func(b brief.Brief) bool { return b.Path == path }) {
			rest = append(rest, is)
		}
	}
	slices.Reverse(rest)
	list := append(recent, rest...)
	ns := make([]int, len(list))
	for i, is := range list {
		ns[i] = is.Number
	}
	pulls, err := s.pullsOf(ns) // the list is closed and the walk writes nothing: one read for all
	if err != nil {
		return nil, err
	}
	var out []Closed
	for _, is := range list {
		c := Closed{Issue: is}
		for _, p := range pulls[is.Number] {
			if p.Merged {
				c.Merged++
			}
		}
		last, err := s.closedLast(is)
		if err != nil {
			return nil, err
		}
		c.Last = last
		out = append(out, c)
	}
	return out, nil
}

// closedThread is what a closed issue's thread gave the closed list (its
// newest counted comment not the swarm's), and what it was read under:
// the issue's update time and comment count as the listing reported
// them, and the trusted logins.
type closedThread struct {
	updated  time.Time
	comments int
	trusted  string
	last     string
}

// closedLast is closed issue is's newest comment by a trusted login that
// is neither the swarm's nor a command ("" for none), read with
// Issue(n) only when the issue changed since this process last read it
// (section 7.3): its listing's update time or comment count differs, or
// the trusted logins do; an issue listed with no update time is read
// every time.
func (s *Swarm) closedLast(is forge.Issue) (string, error) {
	key := closedThread{updated: is.Updated, comments: is.CommentCount, trusted: strings.Join(s.Cfg.Trusted, "\n")}
	if seen, ok := s.closedSeen[is.Number]; ok && !is.Updated.IsZero() && seen.updated.Equal(key.updated) && seen.comments == key.comments && seen.trusted == key.trusted {
		return seen.last, nil
	}
	full, err := s.Forge.Issue(is.Number)
	if err != nil {
		return "", err
	}
	for _, cm := range full.Comments {
		e := commentEntry(cm)
		if _, swarm := Swarms(e, s.SwarmLogin); !swarm && !isCommand(cm.Body) && slices.ContainsFunc(s.Cfg.Trusted, func(l string) bool { return strings.EqualFold(l, cm.Author) }) {
			key.last = cm.Body
		}
	}
	if s.closedSeen == nil {
		s.closedSeen = map[int]closedThread{}
	}
	s.closedSeen[is.Number] = key
	return key.last, nil
}

// Recent is closed split as the batch prompt's closed list reads it
// (section 7.3): the issues closed in the last 30 days, newest first, at
// most 20, and the others, newest first.
func Recent(closed []forge.Issue, now time.Time) (recent, older []forge.Issue) {
	closed = slices.Clone(closed)
	slices.SortStableFunc(closed, func(a, b forge.Issue) int { return b.Closed.Compare(a.Closed) })
	for _, is := range closed {
		if now.Sub(is.Closed) <= 30*24*time.Hour && len(recent) < 20 {
			recent = append(recent, is)
		} else {
			older = append(older, is)
		}
	}
	return recent, older
}

var (
	proposalLine = regexp.MustCompile(`^## (.+)$`)
	metLine      = regexp.MustCompile(`^Met: (.+)$`)
	triagedLine  = regexp.MustCompile(`^Triaged: #([0-9]+): (.+)$`)
	retitledLine = regexp.MustCompile(`^Retitled: #([0-9]+):(.*)$`)
	followUpLine = regexp.MustCompile(`^Follow-up: #([0-9]+)(?:[^0-9]|$)`)
)

// reportLine: l is one of the owner's report lines a batch run's out.md
// may open with before its first proposal or its BLOCKED: line, a
// `Met:`, `Triaged:` or `Retitled:` line (section 7.5).
func reportLine(l string) bool {
	return metLine.MatchString(l) || triagedLine.MatchString(l) || retitledLine.MatchString(l)
}

// reportLines is the report lines a batch run's out.md opens with
// (reportLine), blank lines among them left out, each without its
// trailing spaces.
func reportLines(out string) []string {
	var ls []string
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		l = strings.TrimRight(l, " ")
		if l == "" {
			continue
		}
		if !reportLine(l) {
			break
		}
		ls = append(ls, l)
	}
	return ls
}

// Triage is a batch run's `Triaged: #<f>: <why>` line (section 7.5): the
// owner's word that follow-up f has no item left to propose.
type Triage struct {
	N   int
	Why string
}

// Triaged is the Triaged: lines among the report lines a batch run's
// out.md opens with (reportLines), in order.
func Triaged(out string) []Triage {
	var ts []Triage
	for _, l := range reportLines(out) {
		if m := triagedLine.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[1])
			ts = append(ts, Triage{n, strings.TrimSpace(m[2])})
		}
	}
	return ts
}

// Retitle is a batch run's `Retitled: #<f>: <title>` line (section 7.5):
// the owner's title for follow-up f, naming its findings' cause.
type Retitle struct {
	N     int
	Title string
}

// Retitled is the Retitled: lines among the report lines a batch run's
// out.md opens with (reportLines), in order, each title trimmed.
func Retitled(out string) []Retitle {
	var rs []Retitle
	for _, l := range reportLines(out) {
		if m := retitledLine.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[1])
			rs = append(rs, Retitle{n, strings.TrimSpace(m[2])})
		}
	}
	return rs
}

// noFailure begins the QA's output when every route and control it
// drove worked (section 7.5).
const noFailure = "NO FAILURE:"

// Proposal is one job a batch run proposes (section 7.5).
type Proposal struct{ Title, Body string }

// Proposals reads a batch run's out.md (section 7.5): the `Met:` lines
// before the first proposal (beside the `Triaged:` and `Retitled:` lines, Triaged and Retitled), then
// the first line after them when it is a BLOCKED: line (isBlocked, blocked the rest of it, maybe empty), and the
// proposals, each a `## <title>` line (a title of 1 to 200 characters) and
// its body up to the next, blank lines trimmed.
func Proposals(out string) (met []string, blocked string, isBlocked bool, ps []Proposal) {
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	i := 0
	for ; i < len(lines); i++ {
		l := strings.TrimRight(lines[i], " ")
		if m := metLine.FindStringSubmatch(l); m != nil {
			met = append(met, strings.TrimSpace(m[1]))
			continue
		}
		if l != "" && !reportLine(l) {
			break
		}
	}
	if i < len(lines) && strings.HasPrefix(strings.TrimRight(lines[i], " "), "BLOCKED:") {
		return met, strings.TrimSpace(strings.TrimPrefix(lines[i], "BLOCKED:")), true, nil
	}
	var cur *Proposal
	var body []string
	flush := func() {
		if cur != nil {
			cur.Body = strings.Trim(strings.Join(body, "\n"), "\n")
			ps = append(ps, *cur)
		}
	}
	for ; i < len(lines); i++ {
		if m := proposalLine.FindStringSubmatch(lines[i]); m != nil {
			if t := strings.TrimSpace(m[1]); utf8.RuneCountInString(t) >= 1 && utf8.RuneCountInString(t) <= 200 {
				flush()
				cur, body = &Proposal{Title: t}, nil
				continue
			}
		}
		body = append(body, lines[i])
	}
	flush()
	return met, "", false, ps
}

// overlongTitle is the first `## <title>` line's title in a batch run's
// out.md that Proposals passes over for its length, over 200 characters
// (section 7.5); ok false when none is.
func overlongTitle(out string) (title string, ok bool) {
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if m := proposalLine.FindStringSubmatch(l); m != nil {
			if t := strings.TrimSpace(m[1]); utf8.RuneCountInString(t) > 200 {
				return t, true
			}
		}
	}
	return "", false
}

// firstWords is text's first n words, a space between each.
func firstWords(text string, n int) string {
	w := strings.Fields(text)
	return strings.Join(w[:min(n, len(w))], " ")
}

var waitingOn = regexp.MustCompile(`(?i)^waiting on (#\d+(?:\s*,\s*#\d+)*)\s*:`)

// WaitingOn is the issues a batch run's BLOCKED: text names in the form
// its Task text asks for when what is left waits on open issues (section
// 7.4), `waiting on #<n>, #<m>: <why>`; none for any other text, a
// number in passing included.
func WaitingOn(blocked string) []int {
	m := waitingOn.FindStringSubmatch(blocked)
	if m == nil {
		return nil
	}
	var ns []int
	for _, f := range strings.Split(m[1], ",") {
		n, _ := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(f), "#"))
		if !slices.Contains(ns, n) {
			ns = append(ns, n)
		}
	}
	return ns
}

// stillOpen is the issues of ns the forge reads open, the ones the hold
// waits on (section 6, G0): one closed already, or that names no issue,
// is not waited on, so a hold whose every issue is closed is the
// maintainer's to release, never released at the next pass into the
// same BLOCKED:.
func (s *Swarm) stillOpen(ns []int) ([]int, error) {
	var open []int
	for _, n := range ns {
		is, err := s.Forge.Issue(n)
		if errors.Is(err, forge.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if is.Open {
			open = append(open, n)
		}
	}
	return open, nil
}

var waitsLine = regexp.MustCompile(`^0-owner-(\d+) waits (#\d+(?: #\d+)*)$`)

// HoldWaits is what owner-held's second line records (section 2): the
// batch run that wrote the hold and the issues it waits on; none when the
// hold waits on no issue, so only `swarm resume` releases it.
func HoldWaits(held []byte) (k int, waits []int) {
	lines := strings.Split(string(held), "\n")
	if len(lines) < 2 {
		return 0, nil
	}
	m := waitsLine.FindStringSubmatch(strings.TrimSpace(lines[1]))
	if m == nil {
		return 0, nil
	}
	k, _ = strconv.Atoi(m[1])
	for _, f := range strings.Fields(m[2]) {
		n, _ := strconv.Atoi(strings.TrimPrefix(f, "#"))
		waits = append(waits, n)
	}
	return k, waits
}

// release is the owner's hold released by its issues (section 6, G0), at
// each pass after the collections and before the pause: owner-held
// removed once the forge reads every issue it waits on closed, with a
// stdout line and the journal line `0-release-<k>`, k the batch run that
// held it. A hold waiting on no issue (the maintainer's to release) is
// left; an issue that names none no longer is a warning and holds
// nothing, as a dependency the forge does not hold (section 12.1, rule 1).
func (s *Swarm) release() error {
	fs := s.O.FS()
	path := s.state().Held(string(declare.OwnerRole))
	held, err := fs.ReadFile(path)
	if errors.Is(err, iofs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	k, waits := HoldWaits(held)
	if len(waits) == 0 {
		return nil
	}
	// The hold's waits are issue 0's dependencies, read by rule 1's test
	// (section 12.1, rule 5): one the forge does not hold holds nothing,
	// as a dependency's does not (the maintainer's ruling of 2026-11-26).
	open, missing, err := openIssues(s.Forge, waits)
	if err != nil {
		return err
	}
	for _, n := range missing {
		fmt.Fprintf(s.Err, "⚠ owner batch: #%d, which its hold waits on, names no issue; not waited on\n", n)
	}
	if len(open) > 0 {
		return nil
	}
	if err := fs.Remove(path); err != nil {
		return err
	}
	what := "owner batch released: " + issueList(waits) + " closed"
	fmt.Fprintln(s.Out, strings.ToUpper(what[:1])+what[1:])
	now := s.O.Now().UTC()
	return s.queue(now.Format("2006-01-02"), fmt.Sprintf("- %s 0-release-%d: %s", now.Format("1504"), k, what))
}

// AreClosed is `#<n> is closed` or `#<n> #<m> are closed`, the waits of
// a hold as stdout and status name them.
func AreClosed(ns []int) string {
	if len(ns) == 1 {
		return issueList(ns) + " is closed"
	}
	return issueList(ns) + " are closed"
}

func issueList(ns []int) string {
	s := make([]string, len(ns))
	for i, n := range ns {
		s[i] = "#" + strconv.Itoa(n)
	}
	return strings.Join(s, " ")
}

// batch collects a batch run, the owner's or the QA's (sections
// 6, 7.5 and 7.6): each proposal created in order, marked as its role's,
// with swarm:class-architecture unless its Class: line says routine,
// `creating <i>` recorded before its CreateIssue so none is created
// twice; the QA's NO FAILURE: creates none and completes the run;
// a failure, BLOCKED: or nothing proposed writes <state>/<role>-held and
// creates nothing, the owner's BLOCKED: waiting on open issues recording
// them (WaitingOn, stillOpen); a swarm fault writes no hold.
func (c *collection) batch() error {
	s, fs := c.s, c.s.O.FS()
	qa := c.r.Role == declare.QARole
	if reason, ok := c.res.Fault(); ok {
		fmt.Fprintf(s.Out, "%sfault (%s)\n", c.head, reason)
		if err := c.markCapacity(); err != nil {
			return err
		}
		return c.end("fault")
	}
	hold := func(reason, outcome string, waits []int) error {
		path := s.state().Held(string(c.r.Role))
		body, until := "held "+stamp(s.O.Now())+": "+reason+"\n", ""
		if len(waits) > 0 {
			body += fmt.Sprintf("0-owner-%d waits %s\n", c.r.K, issueList(waits))
			until = " until " + AreClosed(waits)
		}
		if err := fs.WriteFile(path, []byte(body), 0o644); err != nil {
			return err
		}
		what := "batch"
		if qa {
			what = string(declare.QARole)
		}
		fmt.Fprintf(s.Out, "%s%s; %s held%s (%s)\n", c.head, reason, what, until, path)
		return c.end(outcome)
	}
	failed := func(reason string) error {
		if _, ok := c.res.Failed(); !ok {
			if err := c.step(keyFailed.line(reason)); err != nil {
				return err
			}
		}
		return hold(reason, "failed", nil)
	}
	if reason, ok := c.res.Failed(); ok {
		return failed(reason)
	}
	out, err := c.r.Output(fs)
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return err
	}
	if strings.TrimSpace(string(out)) == "" {
		return failed("no output")
	}
	if hit(out, s.secretsOf(c.r, c.res)) {
		return failed("secret in output: out.md")
	}
	if first, _, _ := strings.Cut(strings.TrimLeft(string(out), "\n"), "\n"); qa && strings.HasPrefix(first, noFailure) {
		fmt.Fprintf(s.Out, "%sno failure\n", c.head)
		return c.end("posted")
	}
	if !qa {
		if reason := badRetitle(string(out), c.res); reason != "" {
			return failed(reason)
		}
	}
	_, blocked, isBlocked, ps := Proposals(string(out))
	if isBlocked && qa {
		return hold("blocked: "+blocked, "blocked", nil)
	}
	if isBlocked {
		waits, err := s.stillOpen(WaitingOn(blocked))
		if err != nil {
			return err
		}
		if err := c.retitle(string(out)); err != nil {
			return err
		}
		if err := c.triage(string(out), nil); err != nil {
			return err
		}
		return hold("blocked: "+blocked, "blocked", waits)
	}
	if p := c.res.Propose(); len(ps) > p {
		ps = ps[:p]
	}
	if len(ps) == 0 {
		if title, ok := overlongTitle(string(out)); ok {
			return failed("title over 200 characters: " + firstWords(title, 8) + "…")
		}
		return failed("proposed nothing")
	}
	label := lifecycle.ProposalPosted
	if !s.Cfg.Gates.Triage {
		label = lifecycle.ProposalAccepted
	}
	for i, pr := range ps {
		if err := c.propose(i+1, pr, label); err != nil {
			return err
		}
	}
	if !qa {
		if err := c.retitle(string(out)); err != nil {
			return err
		}
		if err := c.triage(string(out), ps); err != nil {
			return err
		}
	}
	return c.end("posted")
}

// followUpsLine is the owner's batch run's result line naming the
// follow-ups under its prompt's "# Follow-ups", `follow-ups #<f> …`,
// which its Retitled: lines may name (badRetitle).
func followUpsLine(followUps []forge.Issue) entry {
	ns := make([]int, len(followUps))
	for i, is := range followUps {
		ns[i] = is.Number
	}
	return keyFollowUps.line(issueList(ns))
}

// badRetitle is the failure of the owner's batch run whose Retitled:
// lines in out (section 7.5) are not each well formed, for a run whose
// result is res: the first naming an issue not under the run's
// "# Follow-ups" (followUpsLine) or giving an empty title; "" when each
// is.
func badRetitle(out string, res Result) string {
	under := res.FollowUps()
	for _, r := range Retitled(out) {
		if !slices.Contains(under, "#"+strconv.Itoa(r.N)) {
			return fmt.Sprintf("bad Retitled line: #%d is not under # Follow-ups", r.N)
		}
		if r.Title == "" {
			return fmt.Sprintf("bad Retitled line: #%d has an empty title", r.N)
		}
	}
	return ""
}

// retitle acts on the owner's Retitled: lines in out (section 7.6), each
// checked by badRetitle before the batch's first write: EditTitle sets
// the follow-up's title and nothing else, with `follow-up #<f>
// retitled` on stdout; a retried collection sets it again, which
// changes nothing.
func (c *collection) retitle(out string) error {
	for _, r := range Retitled(out) {
		if err := c.s.Forge.EditTitle(r.N, r.Title); err != nil {
			return err
		}
		fmt.Fprintf(c.s.Out, "%sfollow-up #%d retitled\n", c.head, r.N)
	}
	return nil
}

// triage acts on the owner's Triaged: lines in out after its proposals
// ps (section 7.6): each naming an open issue carrying swarm:follow-up
// gets the reconciler's note, the owner's reason and the proposals of ps
// whose body names it on a Follow-up: line, unless the issue's newest
// comment is that note already, then is closed, the flag kept, and
// `triaged #<f>` recorded, so a retried collection does neither again; a
// line naming any other issue is ignored with a warning.
func (c *collection) triage(out string, ps []Proposal) error {
	s := c.s
	for _, tr := range Triaged(out) {
		done := keyTriaged.line("#" + strconv.Itoa(tr.N))
		if c.res.Done(done) {
			continue
		}
		is, err := s.Forge.Issue(tr.N)
		if err != nil && !errors.Is(err, forge.ErrNotFound) {
			return err
		}
		if err != nil || !is.Open || !slices.Contains(is.Labels, lifecycle.FollowUp) {
			fmt.Fprintf(s.Err, "⚠ #%d: Triaged names no open follow-up issue; ignored\n", tr.N)
			continue
		}
		var titles []string
		for _, pr := range ps {
			for _, l := range strings.Split(pr.Body, "\n") {
				if m := followUpLine.FindStringSubmatch(strings.TrimSpace(l)); m != nil && m[1] == strconv.Itoa(tr.N) {
					titles = append(titles, `"`+pr.Title+`"`)
					break
				}
			}
		}
		proposed := "no proposal of the batch names it"
		if len(titles) > 0 {
			proposed = "proposed for it: " + strings.Join(titles, ", ")
		}
		note := marker(reconciler, c.r.K) + fmt.Sprintf("The owner triaged this follow-up in its batch run %d: %s; %s.", c.r.K, tr.Why, proposed)
		if k := len(is.Comments); k == 0 || is.Comments[k-1].Body != note {
			if err := s.Forge.Comment(s.issueRef(tr.N), note); err != nil {
				return err
			}
		}
		if err := s.Forge.CloseIssue(tr.N); err != nil {
			return err
		}
		if err := c.step(done); err != nil {
			return err
		}
		fmt.Fprintf(s.Out, "%sfollow-up #%d closed (triaged)\n", c.head, tr.N)
	}
	return nil
}

// propose creates the batch run's proposal i, pr, as an issue labelled
// label, marked as its role's, with swarm:class-architecture unless its
// Class: line says routine; `creating <i>` recorded before its
// CreateIssue so none is created twice. A body longer than the limit
// opens its issue cut (section 7.5), its note naming the batch run, whose
// out.md holds it whole, and its rest follows in continuations on the
// new issue, recorded as a run's are under the name `<run>-<i>.md`, its
// number recorded `created <i> #<m>` so that a retried collection posts
// those not yet posted; no file is attached, the issue not existing
// before its body.
func (c *collection) propose(i int, pr Proposal, label string) error {
	s := c.s
	run := filepath.Base(c.r.Dir)
	l := long{text: pr.Body, run: run, file: fmt.Sprintf("%s-%d.md", run, i), what: fmt.Sprintf("proposal %d of %s run %d", i, c.r.Role, c.r.K)}
	body, more := l.posted("")
	creating := keyCreating.line(strconv.Itoa(i))
	retried := c.res.Done(creating)
	if !retried {
		if err := c.step(creating); err != nil {
			return err
		}
		labels := []string{label}
		if ProposalClass(c.r.Role, pr.Body) != Routine {
			labels = append(labels, lifecycle.ClassArchitecture) // unclassed is architecture
		}
		n, err := s.Forge.CreateIssue(pr.Title, marker(c.r.Role, c.r.K)+body, labels)
		if err != nil {
			return err
		}
		fmt.Fprintf(s.Out, "%sproposed #%d %s\n", c.head, n, pr.Title)
		if len(more) > 0 {
			if err := c.step(createdLine(i, n)); err != nil {
				return err
			}
		}
	}
	if len(more) == 0 {
		return nil
	}
	n, ok := c.res.Created(i)
	if !ok {
		fmt.Fprintf(s.Err, "⚠ %sproposal %d's continuations not posted: its issue's number was not recorded (its creation's reply lost)\n", c.head, i)
		return nil
	}
	var existing []forge.Comment // a retry's: a continuation posted whose line was not recorded
	if retried {
		is, err := s.Forge.Issue(n)
		if err != nil {
			return err
		}
		existing = is.Comments
	}
	return c.continued(s.issueRef(n), existing, l, more)
}
