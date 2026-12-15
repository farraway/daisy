package reconcile

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"daisy/internal/gitx"
	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
)

// The merge queue (section 12.1, rule 3; decision 169): each
// repository's approved heads, in the order their pairs completed, are
// checked one at a time on the commit that merges the head into base, in
// a run `<state>/runs/<n>-merge-<k>` that no member runs, and neither the
// merge step nor `swarm merge` merges a head without a passed merge
// check on base as it is now.

// approved is an issue the pass's step (5) read at review-2-approved,
// kept for the queue so that it reads neither again.
type approved struct {
	is    forge.Issue
	pulls []forge.Pull
}

// queued is a head in a repository's merge queue: issue is's current
// pull request cur, approved at head by the pair whose later review, of
// run k, completed at at; or, review, cur's head, which its pair is
// reviewing (decision 186).
type queued struct {
	is     forge.Issue
	cur    forge.Pull
	head   string
	k      int
	at     time.Time
	review bool
}

// mergeLine is a merge check's first result line, `merge <name> <head>
// into <base sha> at <merge sha>` (section 2).
type mergeLine struct{ name, head, base, sha string }

func (m mergeLine) String() string {
	return fmt.Sprintf("merge %s %s into %s at %s", m.name, m.head, m.base, m.sha)
}

// mergeOf is the merge check's first result line, ok false when lines
// hold none.
func mergeOf(lines []string) (m mergeLine, ok bool) {
	l, ok := Has(lines, "merge")
	f := strings.Fields(l)
	if !ok || len(f) != 7 || f[3] != "into" || f[5] != "at" {
		return mergeLine{}, false
	}
	return mergeLine{f[1], f[2], f[4], f[6]}, true
}

// mergeRef is the mirror's ref of the merge check of branch
// swarm/<n>-<s>, refs/swarm-merge/<n>-<s>, which its check clones.
func mergeRef(branch string) string {
	return "refs/swarm-merge/" + strings.TrimPrefix(branch, "swarm/")
}

// MergeChecked is how the newest merge check of issue n's head on the
// base commit base stands under state: "passed", "failed", "running"
// (not yet collected), or "" when none was started.
func MergeChecked(fs ops.FS, state string, n int, head, base string) (string, error) {
	runs, err := Runs(fs, state)
	if err != nil {
		return "", err
	}
	got, newest := "", 0
	for _, r := range runs {
		if r.Role != "merge" || r.N != n || r.K < newest {
			continue
		}
		lines, err := r.Result(fs)
		if err != nil {
			return "", err
		}
		if m, ok := mergeOf(lines); !ok || m.head != head || m.base != base {
			continue
		}
		newest = r.K
		_, passed := Has(lines, "passed")
		_, failed := Has(lines, "failed")
		_, done := Has(lines, "collected")
		switch {
		case passed:
			got = "passed"
		case failed:
			got = "failed"
		case !done:
			got = "running"
		default:
			got = "" // a fault: checked again
		}
	}
	return got, nil
}

// mergeBase is the commit refs/heads/<base> is at in the repository's
// mirror as its last fetch left it, "" when it has none.
func (s *Swarm) mergeBase(name string) string {
	g := s.git()
	return g.Head(g.Mirror(name), "refs/heads/"+s.Cfg.Base)
}

// mergeChecking is the repositories whose merge check is not yet
// collected: one runs at a time in each (section 12.1, rule 3).
func (s *Swarm) mergeChecking(runs []Run) (map[string]bool, error) {
	busy := map[string]bool{}
	for _, r := range runs {
		if r.Role != "merge" {
			continue
		}
		lines, err := r.Result(s.O.FS())
		if err != nil {
			return nil, err
		}
		if _, done := Has(lines, "collected"); !done {
			if m, ok := mergeOf(lines); ok {
				busy[m.name] = true
			}
		}
	}
	return busy, nil
}

// pairCompleted is when the pair approving head completed: the newest
// swarm review of head by the adversary or the sympathetic reviewer.
func pairCompleted(reviews []forge.Review, head, swarmLogin string) time.Time {
	var at time.Time
	for _, r := range reviews {
		m, ok := Swarms(reviewEntry(r), swarmLogin)
		if ok && (m.Role == "adversary" || m.Role == "sympathetic") && r.Commit == head && r.Submitted.After(at) {
			at = r.Submitted
		}
	}
	return at
}

// mergeQueue is rule 3's start of the merge checks, after the merge step
// (section 11, apply, step 6): for each repository with a check that the
// merge step merged nothing into and with no merge check running, the
// first queued head without a passed merge check on base as it is now,
// checked on the merge commit, and before it every head whose merge's
// tree a check has passed, recorded passed with no container (passedBy),
// which needs no member slot. It reads the forge only when the swarm is
// not paused, and only for the heads its own records do not show checked
// or running: with the merge gate off the merge step's reads are its own
// (s.awaiting); with it on, the approved issues step (5) read, then each
// one's reviews and dependencies. It returns the checks started.
func (s *Swarm) mergeQueue(merged map[string]bool) (int, error) {
	if s.paused() != "" || s.stopping() || len(s.Cfg.Repos) == 0 {
		return 0, nil
	}
	checked := slices.ContainsFunc(s.Cfg.Repos, func(r declare.Repo) bool { return len(r.Check) > 0 && !merged[r.Name] })
	if !checked || len(s.approved)+len(s.awaiting)+len(s.reviewing) == 0 {
		return 0, nil
	}
	runs, err := Runs(s.O.FS(), s.state())
	if err != nil {
		return 0, err
	}
	busy, err := s.mergeChecking(runs)
	if err != nil {
		return 0, err
	}
	// A repository's queue checks a head only on a green base, or, base
	// red, the fix's head (section 12.1, rule 4).
	var fixErr error
	open := func(is forge.Issue, name string) bool {
		r, ok := s.repo(name)
		if !ok || len(r.Check) == 0 || merged[name] || busy[name] || fixErr != nil {
			return false
		}
		st, err := s.mainState(name)
		if err == nil && st.Red && !st.Unchecked {
			ok, err = s.fixes(st, is)
		} else {
			ok = st.Green
		}
		fixErr = err
		return ok && err == nil
	}
	heads := s.awaiting
	if s.Cfg.Gates.Merge {
		if heads, err = s.queuedHeads(open); err != nil {
			return 0, err
		}
	}
	reviewing, err := s.reviewingHeads(open)
	if err != nil {
		return 0, err
	}
	heads = append(slices.Clip(heads), reviewing...)
	by := map[string][]queued{}
	// An issue step (5) read twice, relabelled between two of its stages,
	// is queued once, so that its merge ref is written once a pass: a
	// second MergeCommit would move the ref under the check just started.
	queuedOnce := map[int]bool{}
	for _, q := range heads {
		if !queuedOnce[q.is.Number] && open(q.is, q.cur.Repo) {
			queuedOnce[q.is.Number] = true
			by[q.cur.Repo] = append(by[q.cur.Repo], q)
		}
	}
	if fixErr != nil {
		return 0, fixErr
	}
	started := 0
	for _, name := range slices.Sorted(maps.Keys(by)) {
		qs := by[name]
		slices.SortFunc(qs, func(a, b queued) int {
			return cmp.Or(cmpBool(a.review, b.review), a.at.Compare(b.at), a.is.Number-b.is.Number)
		})
		// The first head a record cannot pass takes the repository's
		// turn, a check started (a slot free) or the head sent back; the
		// heads after it are only recorded.
		turn := true
		for _, q := range qs {
			got, err := s.startMerge(q, runs, turn && !s.launchesNothing())
			if err != nil {
				return started, err
			}
			switch got {
			case mergeStarted:
				started++
				turn = false
			case mergeEnded:
				turn = false
			}
		}
	}
	return started, nil
}

// mergeStart is what startMerge did with a head: recorded it passed by
// its tree, sent it back on a failure held to its approval (both with no
// container, passing the turn), started its check, ended its turn without a check (sent
// back, blocked, or a fault), or, not let launch, nothing.
type mergeStart int

const (
	mergeWaits mergeStart = iota
	mergeRecorded
	mergeSentBack
	mergeStarted
	mergeEnded
)

// cmpBool orders false before true.
func cmpBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

// reviewingHeads is the heads whose pairs are reviewing them, queued
// after the approved heads so that their merge checks run beside the
// reviews (section 12.1, rule 3; decision 186): each issue step (5) read
// at review-0-ready or review-1-in-progress, neither blocked nor paused,
// its current pull request open in a repository where open says its
// head may be checked, with no open dependency (rule 1), at that pull
// request's head, which has no merge check on base as it is now. A
// check that failed there stands until the approval: the head is not
// checked again on that base. Its dependencies are read only for a head
// the records do not show checked.
func (s *Swarm) reviewingHeads(open func(forge.Issue, string) bool) ([]queued, error) {
	var out []queued
	for _, a := range s.reviewing {
		is, n := a.is, a.is.Number
		if Held(is.Labels) != "" || len(a.pulls) == 0 {
			continue
		}
		cur := a.pulls[len(a.pulls)-1]
		if !cur.Open || cur.HeadSHA == "" || !open(is, cur.Repo) {
			continue
		}
		if err := s.fetch(); err != nil {
			return nil, err
		}
		base := s.mergeBase(cur.Repo)
		if base == "" {
			continue
		}
		if st, err := MergeChecked(s.O.FS(), s.state(), n, cur.HeadSHA, base); err != nil {
			return nil, err
		} else if st != "" {
			continue
		}
		j := &Job{SwarmLogin: s.SwarmLogin, N: n, Issue: is, Outputs: s.outputs()}
		if err := j.readPlan(); err != nil {
			continue // the stage's launch blocks an unusable plan
		}
		if deps, err := OpenDependencies(s.Forge, n, j.dependencies(s.Cfg.Trusted), s.Err); err != nil {
			return nil, err
		} else if len(deps) > 0 {
			continue
		}
		out = append(out, queued{is: is, cur: cur, head: cur.HeadSHA, review: true})
	}
	return out, nil
}

// queuedHeads is, with the merge gate on, the approved heads step (5)
// read that may be checked: open, neither blocked nor paused, the current
// pull request open in a repository where open says its head may be
// checked (its base green, or red and the issue the fix's), with no
// open dependency (rule 1), the head both reviews approve not checked or
// running on base as it is now. An issue whose current head the records
// show passed or running costs no read.
func (s *Swarm) queuedHeads(open func(forge.Issue, string) bool) ([]queued, error) {
	fs := s.O.FS()
	var out []queued
	for _, a := range s.approved {
		is, n := a.is, a.is.Number
		if Held(is.Labels) != "" || len(a.pulls) == 0 {
			continue
		}
		cur := a.pulls[len(a.pulls)-1]
		if !cur.Open || !open(is, cur.Repo) {
			continue
		}
		// base as it is now: the mirrors fetched once a pass, as the pass
		// fetches them (the merge step, gate off, has fetched them).
		if err := s.fetch(); err != nil {
			return nil, err
		}
		base := s.mergeBase(cur.Repo)
		if base == "" {
			continue
		}
		skip := func(head string) (bool, error) {
			st, err := MergeChecked(fs, s.state(), n, head, base)
			return st == "passed" || st == "running", err
		}
		if done, err := skip(cur.HeadSHA); err != nil || done {
			if err != nil {
				return nil, err
			}
			continue
		}
		j := &Job{SwarmLogin: s.SwarmLogin, N: n, Issue: is, Outputs: s.outputs()}
		if err := j.readPlan(); err != nil {
			return nil, fmt.Errorf("#%d: %w", n, err)
		}
		if deps, err := OpenDependencies(s.Forge, n, j.dependencies(s.Cfg.Trusted), s.Err); err != nil {
			return nil, err
		} else if len(deps) > 0 {
			continue
		}
		ref := forge.Ref{Repo: cur.Repo, N: cur.Number}
		reviews, err := s.Forge.Reviews(ref)
		if err != nil {
			return nil, err
		}
		comments, err := s.Forge.PullComments(ref)
		if err != nil {
			return nil, err
		}
		head, k := ApprovedHead(reviews, comments, s.SwarmLogin)
		if head == "" {
			continue
		}
		if head != cur.HeadSHA {
			if done, err := skip(head); err != nil || done {
				if err != nil {
					return nil, err
				}
				continue
			}
		}
		out = append(out, queued{is: is, cur: cur, head: head, k: k, at: pairCompleted(reviews, head, s.SwarmLogin)})
	}
	return out, nil
}

// startMerge starts q's merge check (section 12.1, rule 3): an approved
// head whose check failed on base while its pair reviewed it is sent
// back with that failure (heldFailure); else head merged into base on
// the mirror (MergeCommit); a conflict is T25 at once,
// whichever the merge gate (backToWorker); a head the mirror cannot read
// is blocked with a note, never merged unchecked (the maintainer's ruling
// 5 of 2026-11-21); else the run `<n>-merge-<k>` records the merge and,
// its tree one a check passed (passedBy), that it passed, or its first
// step starts on the merge commit as a worker's check does. Unless
// launch, it only records: a conflict, a head the mirror cannot read and
// a tree no check passed wait for a pass that may launch.
func (s *Swarm) startMerge(q queued, runs []Run, launch bool) (mergeStart, error) {
	n, name := q.is.Number, q.cur.Repo
	base := s.mergeBase(name)
	if !q.review {
		if sent, err := s.heldFailure(q, base, runs); err != nil || sent {
			return mergeSentBack, err
		}
	}
	branch := fmt.Sprintf("swarm/%d-%d", n, sliceOf(q.cur, n))
	sha, files, err := s.git().MergeCommit(name, base, q.head, mergeRef(branch), s.Cfg.Forge.CommitEmail)
	var u UnreadableHead
	switch {
	case (!launch || q.review) && (errors.As(err, &u) || err == nil && sha == ""):
		return mergeWaits, nil // left to a pass that may launch, or to the approval
	case errors.As(err, &u):
		fmt.Fprintf(s.Err, "⚠ #%d: pull %s#%d's head %s not merged on the mirror (%s); blocked\n", n, name, q.cur.Number, gitx.Short(q.head), oneLine.Replace(err.Error()))
		return mergeEnded, s.block(q.is, max(q.k, 1), fmt.Sprintf("The merge check of pull request %s cannot run: the mirror of %s cannot merge its approved head %s into %s at %s (at %s), so it is not merged unchecked (docs/swarm.md section 12.1, The merge queue). Push the head again, or relabel the issue; then remove %s to resume.",
			pullLink(s.owner(), q.cur), name, gitx.Short(q.head), s.Cfg.Base, gitx.Short(base), forge.ReviewApproved, forge.Blocked))
	case err != nil:
		return mergeWaits, err
	case sha == "":
		return mergeEnded, s.backToWorker(q.is, q.cur, q.head, q.k, files)
	}
	g := s.git()
	tree, err := g.run(g.Mirror(name), "rev-parse", sha+"^{tree}")
	if err != nil {
		return mergeWaits, err
	}
	by, err := s.passedBy(name, tree, n, q.head, runs)
	if err != nil || by == "" && !launch {
		return mergeWaits, err
	}
	k := NextK(runs, n, "merge", nil)
	r := Run{Dir: filepath.Join(s.state(), "runs", fmt.Sprintf("%d-merge-%d", n, k)), N: n, K: k, Role: "merge"}
	fs := s.O.FS()
	if err := fs.MkdirAll(r.Dir, 0o755); err != nil {
		return mergeWaits, err
	}
	// The merge's tree, green once the check passes, and `red` when base
	// is red, its head the fix's (section 12.1, rule 4).
	lines := []string{mergeLine{name, q.head, base, sha}.String(), "branch " + branch + " in " + name, "fetched " + sha, "tree " + tree}
	if st, err := s.mainState(name); err != nil {
		return mergeWaits, err
	} else if st.Red {
		lines = append(lines, "red")
	}
	if by != "" {
		lines = append(lines, "passed", "already "+by, "collected")
	}
	if err := r.Append(fs, lines...); err != nil {
		return mergeWaits, err
	}
	s.mainsChanged()
	if by != "" {
		fmt.Fprintf(s.Out, "#%d merge check of pull %s#%d: %s merged into %s at %s: tree %s already passed at %s\n", n, name, q.cur.Number, gitx.Short(q.head), s.Cfg.Base, gitx.Short(base), gitx.Short(tree), by)
		return mergeRecorded, s.QueueJournal(filepath.Base(r.Dir), fmt.Sprintf("tree %s already passed at %s; merging", gitx.Short(tree), by))
	}
	fmt.Fprintf(s.Out, "#%d merge check of pull %s#%d: %s merged into %s at %s\n", n, name, q.cur.Number, gitx.Short(q.head), s.Cfg.Base, gitx.Short(base))
	repo, _ := s.repo(name)
	if err := s.startStep(r, lines, nextStep(repo, lines)); err != nil {
		return mergeEnded, err
	}
	if s.live[r.Dir] == nil {
		return mergeEnded, s.collect(r) // the step could not start: a fault
	}
	return mergeStarted, nil
}

// passedBy is the run whose check passed tree in repository name, so
// that a merge check of that tree is recorded passed without running
// (section 12.1, rule 3; decision 186): a merge or main check that
// passed it (ReadVerdicts), or the run a record of that kind names as
// `already <run>`; else, when tree is head's own, the worker run of
// issue n that fetched head and ran its check to exit 0. It is "" when
// no check passed tree.
func (s *Swarm) passedBy(name, tree string, n int, head string, runs []Run) (string, error) {
	fs := s.O.FS()
	v, err := ReadVerdicts(fs, s.state())
	if err != nil {
		return "", err
	}
	if r, ok := v.Passed[name+" "+tree]; ok {
		lines, err := r.Result(fs)
		if err != nil {
			return "", err
		}
		if l, ok := Has(lines, "already"); ok {
			return strings.TrimPrefix(l, "already "), nil
		}
		return filepath.Base(r.Dir), nil
	}
	g := s.git()
	own, err := g.run(g.Mirror(name), "rev-parse", head+"^{tree}")
	if err != nil || own != tree {
		return "", err
	}
	for _, r := range runs {
		if r.Role != "worker" || r.N != n {
			continue
		}
		lines, err := r.Result(fs)
		if err != nil {
			return "", err
		}
		if !slices.Contains(lines, "fetched "+head) || branchRepo(lines) != name {
			continue
		}
		if result, _, _, _ := checkResult(fs, r, lines, s.Cfg.Timeout); result == "exit 0" {
			return filepath.Base(r.Dir), nil
		}
	}
	return "", nil
}

// collectMerge collects a merge check whose step has ended (section
// 12.1, rule 3): its next step started, as a worker's check is; a pass
// recorded `passed`; a classified failure run again once (7.9) and, again
// classified, the issue blocked, nothing posted on the pull request; any
// other failure T32, the whole output written to the job's workspace as
// checks/<merge sha>.log and the reconciler's note on the pull request,
// then the issue relabelled review-3-changes-requested, whichever the
// merge gate. No member ran: no metrics row, no cause.
func (s *Swarm) collectMerge(r Run, lines []string) error {
	if step, _ := pending(lines); step != "" {
		return nil
	}
	fs := s.O.FS()
	lines, err := s.servicesDown(r, lines)
	if err != nil {
		return err
	}
	m, _ := mergeOf(lines)
	repo, _ := s.repo(m.name)
	c := &collection{s: s, r: r, lines: lines, head: runHead(r), at: forge.Ref{Repo: repoName(s.Cfg.Forge.Repo), N: r.N}}
	if l, ok := Has(lines, "fault"); ok {
		fmt.Fprintf(s.Out, "%sfault (%s)\n", c.head, strings.TrimPrefix(l, "fault: "))
		return c.mergeEnd()
	}
	if _, failed := Has(lines, "failed"); !failed {
		if step := nextStep(repo, lines); step != "" {
			return c.startCheck(step)
		}
		result, out, _, _ := checkResult(fs, r, lines, s.Cfg.Timeout)
		if result == "exit 0" {
			fmt.Fprintf(s.Out, "%smerge check passed (%s on %s at %s)\n", c.head, gitx.Short(m.head), s.Cfg.Base, gitx.Short(m.base))
			if err := c.step("passed"); err != nil {
				return err
			}
			return c.mergeEnd()
		}
		if held, err := c.classify(repo, out); err != nil || held {
			return err
		}
		if err := c.writeCheck(m.sha, fmt.Sprintf("%s (%s merged into %s at %s)", checkLine(repo.Check, m.sha, result), m.head, s.Cfg.Base, m.base), out); err != nil {
			return err
		}
		if err := c.step("failed: merge check: " + result); err != nil {
			return err
		}
	}
	// A failure on a base that has moved since is checked again on base
	// as it is now before the head goes back to the worker (the
	// maintainer's ruling of 2026-11-27): the mirror fetched, a moved
	// base records the check stale, and the queue checks the head again,
	// its failed check on the old base being stale. Whichever pass
	// recorded the failure decides it: a fetch that failed is tried again
	// the next pass, the head not sent back on a base unread.
	if _, stale := Has(c.lines, "stale"); !stale {
		if err := s.git().Fetch(repo); err != nil {
			return err
		}
		if now := s.mergeBase(m.name); now != "" && now != m.base {
			fl, _ := Has(c.lines, "failed")
			fmt.Fprintf(s.Out, "%smerge check failed (%s) on %s at %s, which has moved to %s: checked again\n", c.head, strings.TrimPrefix(fl, "failed: merge check: "), s.Cfg.Base, gitx.Short(m.base), gitx.Short(now))
			if err := c.step("stale " + now); err != nil {
				return err
			}
		}
	}
	if _, stale := Has(c.lines, "stale"); stale {
		return c.mergeEnd()
	}
	return c.mergeFailed(m, repo.Check)
}

// mergeFailed is T32 (section 12.1, rule 3) at a merge check's
// collection (sendBack), then the check recorded collected; a check that
// failed while the pair reviews its head is recorded `held`, to be sent
// back at the approval (heldFailure).
func (c *collection) mergeFailed(m mergeLine, check []string) error {
	if err := c.sendBack(m, check, true); err != nil {
		return err
	}
	return c.mergeEnd()
}

// sendBack is T32: the merge check's note on the pull request whose head
// it checked, unless the thread's last word is that note by the swarm
// already (a retry), then the issue relabelled
// review-3-changes-requested. Nothing is posted when the issue has left
// review-2-approved or the pull request is no longer open on that
// branch; when hold and the pair is reviewing that head
// (review-0-ready or review-1-in-progress), the failure stands, recorded
// `held`, until the approval (decision 186).
func (c *collection) sendBack(m mergeLine, check []string, hold bool) error {
	s, n := c.s, c.r.N
	result := strings.TrimPrefix(func() string { l, _ := Has(c.lines, "failed"); return l }(), "failed: merge check: ")
	is, err := s.Forge.Issue(n)
	if err != nil {
		return err
	}
	pulls, err := s.pulls(n)
	if err != nil {
		return err
	}
	branch := runBranch(c.lines)
	stage, ok := StageOf(is)
	if !is.Open || !ok || len(pulls) == 0 || !pulls[len(pulls)-1].Open || pulls[len(pulls)-1].Head != branch {
		stage = ""
	}
	switch {
	case hold && (stage == forge.ReviewReady || stage == forge.ReviewInProgress) && pulls[len(pulls)-1].HeadSHA == m.head:
		fmt.Fprintf(s.Out, "%smerge check failed (%s) while the pair reviews %s: held to the approval\n", c.head, result, gitx.Short(m.head))
		return c.step("held")
	case stage != forge.ReviewApproved:
		fmt.Fprintf(s.Out, "%smerge check failed (%s); the issue has moved since: nothing posted\n", c.head, result)
		return nil
	}
	p := pulls[len(pulls)-1]
	ref := forge.Ref{Repo: p.Repo, N: p.Number}
	comments, err := s.Forge.PullComments(ref)
	if err != nil {
		return err
	}
	fmt.Fprintf(s.Out, "%smerge check failed (%s): back to the worker\n", c.head, result)
	mk := marker("reconciler", c.r.K)
	l := s.mergeNote(n, fmt.Sprintf("The merge check on pull request %s failed: its approved head %s merged into %s at %s fails `%s` (%s). The output is /job/memory/checks/%s.log.",
		pullLink(s.owner(), p), gitx.Short(m.head), s.Cfg.Base, gitx.Short(m.base), declare.ShellLine(check), result, m.sha),
		fmt.Sprintf(" Merge %s into %s, fix what fails and commit; the reviewers then review the new head.", s.Cfg.Base, branch))
	if err := s.postNote(n, ref, comments, mk, l, s.lastNote(comments, mk, l), ""); err != nil {
		return err
	}
	return s.mergeRelabel(n, c.at, forge.ChangesRequested)
}

// heldFailure sends q back when the newest merge check of its head on
// base is a failure held while the pair reviewed that head (section
// 12.1, rule 3; decision 186): T32 at the approval with the failure's
// log, which its collection wrote, and no new check; the run then
// records `sent back`, so that a head approved again after it is checked
// anew, as after any T32. It reports whether it sent q back.
func (s *Swarm) heldFailure(q queued, base string, runs []Run) (bool, error) {
	fs := s.O.FS()
	var held Run
	var lines []string
	for _, r := range runs {
		if r.Role != "merge" || r.N != q.is.Number || r.K < held.K {
			continue
		}
		ls, err := r.Result(fs)
		if err != nil {
			return false, err
		}
		if m, ok := mergeOf(ls); ok && m.head == q.head && m.base == base {
			held, lines = r, ls
		}
	}
	_, isHeld := Has(lines, "held")
	_, sent := Has(lines, "sent back")
	if !isHeld || sent {
		return false, nil
	}
	m, _ := mergeOf(lines)
	repo, _ := s.repo(m.name)
	c := &collection{s: s, r: held, lines: lines, head: runHead(held), at: forge.Ref{Repo: repoName(s.Cfg.Forge.Repo), N: held.N}}
	if err := c.sendBack(m, repo.Check, false); err != nil {
		return false, err
	}
	return true, c.step("sent back")
}

// mergeEnvironment is a merge check whose failure is classified again on
// its rerun (section 7.9): the issue blocked as a worker's check
// environment blocks it (T17), the note naming the reason, nothing posted
// on the pull request.
func (c *collection) mergeEnvironment(reason string) error {
	s := c.s
	if _, ok := Has(c.lines, "failed"); !ok {
		if err := c.step("failed: " + checkEnvironment + reason); err != nil {
			return err
		}
	}
	fmt.Fprintf(s.Out, "%sfailed (%s%s)\n", c.head, checkEnvironment, reason)
	is, err := s.Forge.Issue(c.r.N)
	if err != nil {
		return err
	}
	m, _ := mergeOf(c.lines)
	if stage, ok := StageOf(is); is.Open && ok && stage == forge.ReviewApproved {
		if err := s.block(is, c.r.K, fmt.Sprintf("The merge check of %s merged into %s at %s failed in the check environment: %s (at %s). Fix the environment, then remove %s to check it again.",
			gitx.Short(m.head), s.Cfg.Base, gitx.Short(m.base), reason, forge.ReviewApproved, forge.Blocked)); err != nil {
			return err
		}
	}
	return c.mergeEnd()
}

// mergeEnd records the merge check, or the main check, `collected`,
// removes its clone and its step's files, and forgets the pass's
// MainStates (section 12.1, rule 4).
func (c *collection) mergeEnd() error {
	fs := c.s.O.FS()
	if err := c.r.Append(fs, "collected"); err != nil {
		return err
	}
	c.s.collected++
	c.s.mainsChanged()
	return errors.Join(removeTree(fs, filepath.Join(c.r.Dir, "check")), removeTree(fs, filepath.Join(c.r.Dir, "step")))
}

// stepName is the name a run's step container goes by, in its name and
// its label: a worker run's "deps" or "check", a merge check's "merge"
// and a main check's "main" (section 12.1, rules 3 and 4).
func stepName(r Run, step string) string {
	if noMember(r) {
		return r.Role
	}
	return step
}

// stepRef is the mirror's ref a run's step clones: a worker run's
// refs/swarm-runs/<n>-worker-<k>, a merge check's
// refs/swarm-merge/<n>-<s>, a main check's refs/swarm-main.
func stepRef(r Run, lines []string) string {
	switch r.Role {
	case "merge":
		return mergeRef(runBranch(lines))
	case "main":
		return mainRef
	}
	return runRef(r)
}
