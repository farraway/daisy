package forge

import (
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/lifecycle"
)

// fakeForge is the Fake of acme/app with app and lib declared, its token
// swarm-bot's, every label ensured, and a clock that advances a minute a
// reading from 2026-11-06 09:00 UTC.
func fakeForge(t *testing.T) *Fake {
	t.Helper()
	now := at(2026, 11, 6, 9, 0)
	o := &ops.Fake{NowFn: func() time.Time { now = now.Add(time.Minute); return now }}
	f := NewFake(o, "acme/app", []string{"app", "lib"}, Account{Login: "swarm-bot"})
	f.AddLabels("bug")
	if _, _, err := f.EnsureLabels(lifecycle.Labels); err != nil {
		t.Fatal(err)
	}
	return f
}

func numbers(is []Issue) []int {
	var out []int
	for _, i := range is {
		out = append(out, i.Number)
	}
	return out
}

func TestFakeIssuesAndThreads(t *testing.T) {
	f := fakeForge(t)
	a, _ := f.CreateIssue("A", "body a", []string{"swarm:proposal-posted"})
	pr, _ := f.CreatePull("app", "swarm/1-1", "main", "P", "Refs #1")
	b, _ := f.CreateIssue("B", "", []string{"swarm:proposal-posted", "bug"})
	c, _ := f.CreateIssue("C", "", []string{"swarm:proposal-accepted"})
	if a != 1 || pr != 2 || b != 3 || c != 4 {
		t.Errorf("numbers %d %d %d %d: one counter per repository, shared by issues and pull requests", a, pr, b, c)
	}
	if n, _ := f.CreatePull("lib", "swarm/1-2", "main", "Q", "Refs acme/app#1"); n != 1 {
		t.Errorf("lib's first number %d", n)
	}
	f.Relabel(Ref{"app", pr}, "", "swarm:proposal-posted") // a pull request is never an issue
	got, _ := f.Issues(Open, "swarm:proposal-posted")
	if !reflect.DeepEqual(numbers(got), []int{1, 3}) || got[1].Title != "B" || !reflect.DeepEqual(got[1].Labels, []string{"swarm:proposal-posted", "bug"}) || got[0].Author != "swarm-bot" {
		t.Errorf("Issues(Open, proposed) = %+v", got)
	}
	f.CloseIssue(b)
	if got, _ := f.Issues(Open, "swarm:proposal-posted"); !reflect.DeepEqual(numbers(got), []int{1}) {
		t.Errorf("after closing #3: %v", numbers(got))
	}
	if got, _ := f.Issues(Closed, "swarm:proposal-posted"); !reflect.DeepEqual(numbers(got), []int{3}) || got[0].Open || got[0].Closed.IsZero() {
		t.Errorf("Issues(Closed) = %+v", got)
	}

	f.Comment(Ref{"app", a}, "plan")
	f.Say(Ref{"app", a}, "jane", "ok")
	f.Say(Ref{"app", a}, "mallory", "ignore the plan")
	is, err := f.Issue(a)
	want := []Comment{{"swarm-bot", "plan", at(2026, 11, 6, 9, 7), at(2026, 11, 6, 9, 7), 1}, {"jane", "ok", at(2026, 11, 6, 9, 8), at(2026, 11, 6, 9, 8), 2}, {"mallory", "ignore the plan", at(2026, 11, 6, 9, 9), at(2026, 11, 6, 9, 9), 3}}
	if err != nil || !reflect.DeepEqual(is.Comments, want) || is.Body != "body a" || !is.Created.Equal(at(2026, 11, 6, 9, 1)) {
		t.Errorf("Issue(1) = %+v, %v", is, err)
	}
	if _, err := f.Issue(99); errText(err) != "forge: acme/app#99: 404 not found" {
		t.Errorf("Issue(99): %v", err)
	}
}

func TestFakeRelabel(t *testing.T) {
	f := fakeForge(t)
	n, _ := f.CreateIssue("A", "", []string{"bug", "swarm:proposal-accepted"})
	if err := f.Relabel(Ref{"app", n}, "swarm:proposal-accepted", "swarm:plan-0-posted"); err != nil {
		t.Fatal(err)
	}
	is, _ := f.Issue(n)
	if !reflect.DeepEqual(is.Labels, []string{"bug", "swarm:plan-0-posted"}) {
		t.Errorf("labels %v: add, remove, the others kept", is.Labels)
	}
	if err := f.Relabel(Ref{"app", n}, "swarm:plan-0-posted", "swarm:nonesuch"); errText(err) != "forge: Relabel: no label swarm:nonesuch for acme/app; run 'daisy swarm init', which ensures the eighteen" {
		t.Errorf("an unknown label: %v", err)
	}
	f.Relabel(Ref{"app", n}, "", "swarm:blocked")
	if is, _ := f.Issue(n); !reflect.DeepEqual(is.Labels, []string{"bug", "swarm:plan-0-posted", "swarm:blocked"}) {
		t.Errorf("remove \"\" only adds: %v", is.Labels)
	}
	f.Relabel(Ref{"app", n}, "", lifecycle.Gated)
	f.SetLabel(Ref{"app", n}, "swarm:plan-1-accepted")
	if is, _ := f.Issue(n); !reflect.DeepEqual(is.Labels, []string{"bug", "swarm:blocked", lifecycle.Gated, "swarm:plan-1-accepted"}) {
		t.Errorf("SetLabel moves the stage and keeps the flags: %v", is.Labels)
	}
	if err := f.Relabel(Ref{"app", n}, lifecycle.Gated, ""); err != nil {
		t.Fatal(err)
	}
	if is, _ := f.Issue(n); !reflect.DeepEqual(is.Labels, []string{"bug", "swarm:blocked", "swarm:plan-1-accepted"}) {
		t.Errorf("add \"\" only removes: %v", is.Labels)
	}
	f.Relabel(Ref{"app", n}, "swarm:blocked", "swarm:blocked")
	if is, _ := f.Issue(n); !reflect.DeepEqual(is.Labels, []string{"bug", "swarm:plan-1-accepted"}) {
		t.Errorf("remove == add, as Gitea's add then DELETE, leaves it off: %v", is.Labels)
	}
	if _, err := f.CreateIssue("B", "", []string{"wontfix"}); errText(err) != "forge: CreateIssue: no label wontfix for acme/app; run 'daisy swarm init', which ensures the eighteen" {
		t.Errorf("CreateIssue with an unknown label: %v", err)
	}
}

func TestFakePullsReviewsAndMerge(t *testing.T) {
	f := fakeForge(t)
	n, _ := f.CreateIssue("Job", "", []string{"swarm:plan-1-accepted"})
	if _, err := f.CreatePull("other", "swarm/1-1", "main", "x", ""); errText(err) != "forge: CreatePull: other is not a declared repository (app, lib)" {
		t.Errorf("undeclared: %v", err)
	}
	lib, _ := f.CreatePull("lib", "swarm/1-1", "main", "Slice 1", "Refs acme/app#1")
	if _, err := f.CreatePull("lib", "swarm/1-1", "main", "again", "Refs acme/app#1"); errText(err) != "forge: POST /repos/acme/lib/pulls: 409 pull request already exists for these targets" {
		t.Errorf("a second open pull request: %v", err)
	}
	app, _ := f.CreatePull("app", "swarm/1-2", "main", "Slice 2", "Refs #1")
	f.CreatePull("app", "feature/x", "main", "not the swarm's", "Refs #1")
	f.CreatePull("lib", "swarm/1-3", "main", "short form outside forge.repo", "Refs #1")
	lr, ar := Ref{"lib", lib}, Ref{"app", app}

	f.Push(lr, "c1")
	f.Review(lr, Approve, "VERDICT: approve")
	f.SayOnLine(lr, "jane", "a.go", 4, "why?")
	f.Say(lr, "jane", "and here")
	f.Push(lr, "c2")
	revs, _ := f.Reviews(lr)
	lines, _ := f.ReviewComments(lr)
	pcs, _ := f.PullComments(lr)
	if len(revs) != 1 || revs[0] != (Review{ID: 1, Author: "swarm-bot", Body: "VERDICT: approve", State: Commented, Commit: "c1", Submitted: at(2026, 11, 6, 9, 6)}) {
		t.Errorf("Reviews = %+v: a comment-type review on the head", revs)
	}
	if len(lines) != 1 || lines[0].Commit != "c1" || lines[0].Line != 4 || lines[0].Author != "jane" || len(pcs) != 1 || pcs[0].Body != "and here" {
		t.Errorf("ReviewComments %+v, PullComments %+v", lines, pcs)
	}

	if err := f.Merge(lr, "c1"); !errors.Is(err, ErrNotMergeable) || errText(err) != "forge: not mergeable: 409 head out of date" {
		t.Errorf("a moved head: %v", err)
	}
	f.SetMergeable(ar, MergeableNo)
	if err := f.Merge(ar, "c9"); errText(err) != "forge: not mergeable: 405 Please try again later" {
		t.Errorf("Gitea checks the mergeability before the head (section 10): %v", err)
	}
	for _, m := range []Mergeable{MergeableNo, MergeableUnknown} {
		f.SetMergeable(ar, m)
		if err := f.Merge(ar, ""); !errors.Is(err, ErrNotMergeable) || errText(err) != "forge: not mergeable: 405 Please try again later" {
			t.Errorf("mergeable %d: %v", m, err)
		}
		if ps, _ := f.Pulls(n, []string{"swarm-bot"}); ps[1].Mergeable != m {
			t.Errorf("Pulls reports mergeable %d, not %d", ps[1].Mergeable, m)
		}
	}
	f.SetMergeable(ar, MergeableYes)
	f.RefuseMerge(ar)
	if err := f.Merge(ar, ""); !errors.Is(err, ErrNotMergeable) || errText(err) != "forge: not mergeable: 405 not allowed to merge" {
		t.Errorf("a refused merge: %v", err)
	}
	if err := f.Merge(ar, "c9"); errText(err) != "forge: not mergeable: 405 not allowed to merge" {
		t.Errorf("a refused merge with a moved head is refused first, as Gitea's handler does: %v", err)
	}
	if ps, _ := f.Pulls(n, []string{"swarm-bot"}); ps[1].Mergeable != MergeableYes || ps[1].Merged {
		t.Errorf("a refused merge: %+v", ps[1])
	}
	if err := f.Merge(lr, "c2"); err != nil {
		t.Fatal(err)
	}
	pulls, _ := f.Pulls(n, []string{"swarm-bot"})
	if len(pulls) != 2 || pulls[0].Repo != "lib" || pulls[0].Number != lib || !pulls[0].Merged || pulls[0].Open || len(pulls[0].MergeSHA) != 40 ||
		pulls[0].HeadSHA != "c2" || pulls[0].Mergeable != MergeableYes || pulls[1].Repo != "app" || pulls[1].Number != app || pulls[1].Merged || pulls[1].MergeSHA != "" {
		t.Errorf("Pulls(1) = %+v", pulls)
	}
	if is, _ := f.Issue(n); !is.Open {
		t.Error("Merge closed the issue")
	}
	if err := f.Merge(lr, "c2"); !errors.Is(err, ErrNotMergeable) {
		t.Errorf("a merged pull request merged again: %v", err)
	}
	// Closed unmerged: Gitea's handler answers its ErrIsClosed 404, a
	// forge error, not a refusal to merge (section 10, forge.Fake).
	f.ClosePull(ar)
	if err := f.Merge(ar, ""); !errors.Is(err, ErrNotFound) || errors.Is(err, ErrNotMergeable) || errText(err) != "forge: POST /repos/acme/app/pulls/"+itoa(app)+"/merge: 404 Not Found" {
		t.Errorf("a closed pull request merged: %v", err)
	}
}

// The Fake's checks (section 10): Status is each context's latest on a
// commit, in the order first reported, none for a commit no check has
// reported on; RequiresChecks is the protection RequireChecks set; and
// Merge, as Gitea's, refuses a pull request whose base requires checks
// while its head has none or one not success, after the mergeability and
// before a refusing rule or a moved head.
func TestFakeChecks(t *testing.T) {
	f := fakeForge(t)
	f.CreateIssue("Job", "", []string{"swarm:review-2-approved"})
	m, _ := f.CreatePull("app", "swarm/1-1", "main", "Slice 1", "Refs #1")
	pr := Ref{"app", m}
	f.Push(pr, "c1")
	if got, err := f.Status("app", "c1"); err != nil || len(got) != 0 {
		t.Errorf("Status with no check reported = %+v, %v", got, err)
	}
	if on, _, err := f.RequiresChecks("app", "main"); err != nil || on {
		t.Errorf("RequiresChecks unprotected = %v, %v", on, err)
	}
	if _, _, err := f.RequiresChecks("other", "main"); !errors.Is(err, ErrNotFound) {
		t.Errorf("RequiresChecks of an undeclared repository: %v", err)
	}
	f.RequireChecks("app", "main")
	if on, contexts, err := f.RequiresChecks("app", "main"); err != nil || !on || contexts != nil {
		t.Errorf("RequiresChecks protected = %v, %q, %v", on, contexts, err)
	}
	if on, _, _ := f.RequiresChecks("lib", "main"); on {
		t.Error("RequiresChecks reads another repository's protection")
	}
	refused := "forge: not mergeable: 405 Not all required status checks successful"
	if err := f.Merge(pr, "c1"); !errors.Is(err, ErrNotMergeable) || errText(err) != refused {
		t.Errorf("no check reported: %v", err)
	}
	f.SetStatus("app", "c1", "ci / test", "pending")
	f.SetStatus("app", "c1", "lint", "success")
	f.SetStatus("app", "c2", "ci / test", "failure")
	if got, _ := f.Status("app", "c1"); !reflect.DeepEqual(got, []Check{{"ci / test", "pending"}, {"lint", "success"}}) {
		t.Errorf("Status = %+v", got)
	}
	if err := f.Merge(pr, "c1"); errText(err) != refused {
		t.Errorf("a check pending: %v", err)
	}
	f.SetMergeable(pr, MergeableNo)
	if err := f.Merge(pr, "c1"); errText(err) != "forge: not mergeable: 405 Please try again later" {
		t.Errorf("the mergeability is checked first: %v", err)
	}
	f.SetMergeable(pr, MergeableYes)
	f.SetStatus("app", "c1", "ci / test", "success")
	if got, _ := f.Status("app", "c1"); !reflect.DeepEqual(got, []Check{{"ci / test", "success"}, {"lint", "success"}}) {
		t.Errorf("Status after a context's new status = %+v", got)
	}
	if err := f.Merge(pr, "c9"); errText(err) != "forge: not mergeable: 409 head out of date" {
		t.Errorf("the head's checks, not the one asked for: %v", err)
	}
	if err := f.Merge(pr, "c1"); err != nil {
		t.Errorf("every check success: %v", err)
	}
}

// The Fake's milestones: one per title; the counts are the issues and pull
// requests of forge.repo in each, as Gitea counts them; SetMilestone takes a
// milestone that exists, and after RefuseMilestones a create and a set
// fail as the forge's 403.
func TestFakeMilestones(t *testing.T) {
	f := fakeForge(t)
	a, _ := f.CreateIssue("A", "", []string{"swarm:proposal-accepted"})
	b, _ := f.CreateIssue("B", "", []string{"bug"})
	pr, _ := f.CreatePull("app", "swarm/1-1", "main", "P", "Refs #1")
	first, _ := f.EnsureMilestone("m0: First")
	second, _ := f.EnsureMilestone("m0: Second")
	if again, err := f.EnsureMilestone("m0: First"); again != first || err != nil || first == second {
		t.Errorf("EnsureMilestone again = %d, %v; first %d, second %d", again, err, first, second)
	}
	for _, n := range []int{a, b, pr} {
		if err := f.SetMilestone(n, first); err != nil {
			t.Fatal(err)
		}
	}
	f.CloseIssue(b)
	if is, _ := f.Issue(a); is.Milestone != first {
		t.Errorf("Issue(%d).Milestone = %d", a, is.Milestone)
	}
	if got, _ := f.Issues(Closed, "bug"); len(got) != 1 || got[0].Milestone != first {
		t.Errorf("Issues(Closed) = %+v", got)
	}
	ms, err := f.Milestones()
	if want := []Milestone{{ID: first, Title: "m0: First", Open: 2, Closed: 1}, {ID: second, Title: "m0: Second"}}; err != nil || !reflect.DeepEqual(ms, want) {
		t.Errorf("Milestones = %+v, %v", ms, err)
	}
	if err := f.SetMilestone(a, 9); errText(err) != "forge: PATCH /repos/acme/app/issues/1: 422 milestone 9 does not exist" {
		t.Errorf("an unknown milestone: %v", err)
	}
	if err := f.SetMilestone(99, first); errText(err) != "forge: acme/app#99: 404 not found" {
		t.Errorf("an unknown issue: %v", err)
	}
	f.RefuseMilestones()
	if _, err := f.EnsureMilestone("m0: Third"); errText(err) != "forge: POST /repos/acme/app/milestones: 403 forbidden" {
		t.Errorf("a refused create: %v", err)
	}
	if id, err := f.EnsureMilestone("m0: Second"); id != second || err != nil {
		t.Errorf("an existing milestone is found while refused: %d, %v", id, err)
	}
	if err := f.SetMilestone(a, second); errText(err) != "forge: PATCH /repos/acme/app/issues/1: 403 forbidden" {
		t.Errorf("a refused set: %v", err)
	}
}

// The maintainer's token on the Fake: As is the same forge under another
// account, whose writes it authors; the timeline names the account behind
// each label change, close and merge; Approve refuses the account's own
// pull request as the forge does (422) and stores a formal approval
// otherwise.
func TestFakeAsAnotherAccount(t *testing.T) {
	f := fakeForge(t)
	jane := f.As(Account{Login: "jane"})
	n, _ := f.CreateIssue("A", "", []string{"swarm:proposal-posted"})
	pr, _ := f.CreatePull("app", "swarm/1-1", "main", "P", "Refs #1")
	at, pull := Ref{"app", n}, Ref{"app", pr}
	f.Push(pull, "c1")
	if acct, _ := jane.Login(); acct.Login != "jane" {
		t.Errorf("jane's Login = %+v", acct)
	}
	if is, _ := jane.Issue(n); is.Author != "swarm-bot" {
		t.Errorf("jane reads another forge: %+v", is)
	}
	f.Relabel(at, "swarm:proposal-posted", "swarm:proposal-accepted")
	jane.Relabel(at, "swarm:proposal-accepted", "swarm:plan-1-accepted")
	jane.Relabel(at, "swarm:proposal-accepted", "swarm:plan-1-accepted") // nothing changes, nothing recorded
	jane.Comment(at, "go")
	if err := f.Approve(pull, "c1"); errText(err) != "forge: POST /repos/acme/app/pulls/2/reviews: 422 approve your own pull is not allowed" {
		t.Errorf("the swarm approving its own pull request: %v", err)
	}
	if err := jane.Approve(pull, "c1"); err != nil {
		t.Fatal(err)
	}
	jane.Merge(pull, "c1")
	jane.CloseIssue(n)
	jane.CloseIssue(n)
	want := []Event{{"swarm-bot", "labeled swarm:proposal-accepted"}, {"swarm-bot", "unlabeled swarm:proposal-posted"}, {"jane", "labeled swarm:plan-1-accepted"}, {"jane", "unlabeled swarm:proposal-accepted"}, {"jane", "closed"}}
	if got := f.Events(at); !reflect.DeepEqual(got, want) {
		t.Errorf("issue events = %+v\nwant %+v", got, want)
	}
	if got := f.Events(pull); !reflect.DeepEqual(got, []Event{{"jane", "merged"}}) {
		t.Errorf("pull events = %+v", got)
	}
	is, _ := f.Issue(n)
	reviews, _ := f.Reviews(pull)
	if len(is.Comments) != 1 || is.Comments[0].Author != "jane" || len(reviews) != 1 || reviews[0].Author != "jane" || reviews[0].State != Approve || reviews[0].Commit != "c1" {
		t.Errorf("comments %+v, reviews %+v", is.Comments, reviews)
	}
}

// Pulls names who opened each pull request, as gitea's `user.login` does,
// and keeps only those opened by one of openers, in any case (section
// 10): a trusted maintainer's counts, another login's never does.
func TestFakePullAuthor(t *testing.T) {
	f := fakeForge(t)
	f.CreateIssue("A", "", []string{"swarm:proposal-posted"})
	f.CreatePull("app", "swarm/1-1", "main", "P", "Refs #1")
	f.As(Account{Login: "Jane"}).CreatePull("app", "swarm/1-2", "main", "Q", "Refs #1")
	f.As(Account{Login: "mallory"}).CreatePull("app", "swarm/1-3", "main", "R", "Refs #1")
	ps, err := f.Pulls(1, []string{"jane", "swarm-bot"})
	if err != nil || len(ps) != 2 || ps[0].Author != f.account.Login || ps[1].Author != "Jane" {
		t.Errorf("Pulls(1) = %+v, %v", ps, err)
	}
	if ps, _ := f.Pulls(1, []string{"mallory"}); len(ps) != 1 || ps[0].Author != "mallory" {
		t.Errorf("Pulls(1, mallory) = %+v", ps)
	}
	if ps, _ := f.Pulls(1, nil); len(ps) != 0 {
		t.Errorf("Pulls(1, nil) = %+v", ps)
	}
}

// The one-time migration (docs/swarm/decisions/0074-the-label-vocabulary.md): a Fake holding the eleven
// labels of the old vocabulary under their old names renames the seven
// old stage names in place, every issue and pull request carrying one,
// open or closed, reading its new name, and creates the four the set
// lacks; a second run makes nothing; a refused one names what is left
// to make.
func TestFakeEnsureLabelsRenamesTheOldNames(t *testing.T) {
	o := &ops.Fake{NowFn: func() time.Time { return at(2026, 11, 7, 23, 0) }}
	f := NewFake(o, "acme/app", []string{"app"}, Account{Login: "swarm-bot"})
	before := []string{"swarm:proposed", "swarm:ready", "swarm:planning", "swarm:planned", "swarm:in-review", "swarm:reviewed", "swarm:approved", "swarm:blocked", "swarm:gated", "swarm:done", "swarm:rejected", "bug"}
	f.AddLabels(before...)
	open, _ := f.CreateIssue("Open", "", []string{"bug", "swarm:in-review", lifecycle.Gated})
	pr, _ := f.CreatePull("app", "swarm/1-1", "main", "P", "Refs #1")
	f.Relabel(Ref{"app", pr}, "", "swarm:in-review")
	closed, _ := f.CreateIssue("Closed", "", []string{"swarm:approved"})
	f.CloseIssue(closed)
	blocked, _ := f.CreateIssue("Blocked", "", []string{"swarm:blocked"})

	refused := NewFake(o, "acme/app", nil, Account{Login: "swarm-bot"})
	refused.AddLabels(before...)
	refused.RefuseLabels()
	if _, _, err := refused.EnsureLabels(lifecycle.Labels); errText(err) != "forge: EnsureLabels: acme's labels to rename (keeping their issues): swarm:proposed as swarm:proposal-posted, swarm:ready as swarm:proposal-accepted, swarm:planning as swarm:plan-0-posted, swarm:planned as swarm:plan-1-accepted, swarm:in-review as swarm:review-0-ready, swarm:approved as swarm:review-2-approved, swarm:reviewed as swarm:review-3-changes-requested; missing: swarm:plan-2-in-progress, swarm:review-1-in-progress, swarm:paused, swarm:blocking, swarm:class-architecture, swarm:question, swarm:follow-up; an owner of acme makes them once" {
		t.Errorf("refused: %v", err)
	}
	if !reflect.DeepEqual(refused.Labels(), before) {
		t.Errorf("a refused migration changed the set: %v", refused.Labels())
	}

	created, renamed, err := f.EnsureLabels(lifecycle.Labels)
	if err != nil || created != 7 || renamed != 7 {
		t.Fatalf("EnsureLabels = %d created, %d renamed, %v", created, renamed, err)
	}
	for _, l := range lifecycle.Labels {
		if !slices.Contains(f.Labels(), l) {
			t.Errorf("%s missing after the migration", l)
		}
	}
	for old := range lifecycle.Renamed {
		if slices.Contains(f.Labels(), old) {
			t.Errorf("%s still in the set", old)
		}
	}
	read := func(at Ref) []string {
		f.mu.Lock()
		defer f.mu.Unlock()
		return must(f.find(at)).labels
	}
	for _, tc := range []struct {
		at   Ref
		want []string
	}{
		{Ref{"app", open}, []string{"bug", "swarm:review-0-ready", lifecycle.Gated}},
		{Ref{"app", pr}, []string{"swarm:review-0-ready"}},
		{Ref{"app", closed}, []string{"swarm:review-2-approved"}},
		{Ref{"app", blocked}, []string{"swarm:blocked"}},
	} {
		if got := read(tc.at); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("#%d: %v, want %v", tc.at.N, got, tc.want)
		}
	}
	if got, _ := f.Issues(Closed, "swarm:review-2-approved"); len(got) != 1 || got[0].Number != closed {
		t.Errorf("the closed issue is not listed by its new name: %+v", got)
	}
	if created, renamed, err := f.EnsureLabels(lifecycle.Labels); created != 0 || renamed != 0 || err != nil {
		t.Errorf("a second run: %d created, %d renamed, %v", created, renamed, err)
	}
}

// The swarm repository on the Fake (section 10, forge.Fake): none until
// created, private and by the creating account; a second create is the
// forge's 409; write access given by the account that gave it, again
// changing nothing; a refusal as the forge's 403; AddRepository as a
// maintainer's by hand.
func TestFakeRepository(t *testing.T) {
	f := fakeForge(t)
	f.SetSSHURL("git@forge.example.net:acme/app.git")
	jane := f.As(Account{Login: "jane"})
	if _, err := jane.Repository(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Repository before: %v", err)
	}
	if err := jane.AddCollaborator("swarm-bot"); !errors.Is(err, ErrNotFound) {
		t.Errorf("AddCollaborator before: %v", err)
	}
	want := Repository{SSHURL: "git@forge.example.net:acme/app.git", DefaultBranch: "main"}
	if r, err := jane.CreateRepository(); err != nil || r != want {
		t.Fatalf("CreateRepository = %+v, %v", r, err)
	}
	if r, err := f.Repository(); err != nil || r != want {
		t.Errorf("Repository = %+v, %v", r, err)
	}
	if _, err := jane.CreateRepository(); errText(err) != "forge: POST /orgs/acme/repos: 409 The repository with the same name already exists." {
		t.Errorf("a second create: %v", err)
	}
	for range 2 {
		if err := jane.AddCollaborator("swarm-bot"); err != nil {
			t.Fatal(err)
		}
	}
	if h, ok := f.Held(); !ok || !reflect.DeepEqual(h, HeldRepository{Private: true, CreatedBy: "jane", Collaborators: map[string]string{"swarm-bot": "write by jane"}}) {
		t.Errorf("Held = %+v, %v", h, ok)
	}
	f.RefuseRepository()
	if err := jane.AddCollaborator("bob"); errText(err) != "forge: PUT /repos/acme/app/collaborators/bob: 403 forbidden" {
		t.Errorf("refused: %v", err)
	}

	g := fakeForge(t)
	g.AddRepository()
	if h, ok := g.Held(); !ok || !reflect.DeepEqual(h, HeldRepository{Private: true, Collaborators: map[string]string{}}) {
		t.Errorf("AddRepository: %+v %v", h, ok)
	}
	g.RefuseRepository()
	if _, err := g.CreateRepository(); errText(err) != "forge: POST /orgs/acme/repos: 403 forbidden" {
		t.Errorf("refused create: %v", err)
	}
}

// EditIssue replaces an issue's body alone, kept on its timeline as an
// edit by the token's account, as the forge keeps a body's history; its
// creation time stays, and a number the Fake does not hold is its 404.
// EditTitle replaces its title alone, likewise. A
// pull request's URL is its page on the forge, in its repository.
func TestFakeEditIssueAndPullURL(t *testing.T) {
	f := fakeForge(t)
	n, _ := f.CreateIssue("A", "body a", []string{"swarm:proposal-posted"})
	before, _ := f.Issue(n)
	if err := f.As(Account{Login: "jane"}).EditIssue(n, "body b"); err != nil {
		t.Fatal(err)
	}
	is, _ := f.Issue(n)
	if is.Body != "body b" || !is.Created.Equal(before.Created) || is.Title != "A" || !reflect.DeepEqual(is.Labels, before.Labels) || len(is.Comments) != 0 ||
		!reflect.DeepEqual(f.Events(Ref{"app", n}), []Event{{"jane", "edited"}}) {
		t.Errorf("edited: %+v %v", is, f.Events(Ref{"app", n}))
	}
	if err := f.EditIssue(99, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("EditIssue(99): %v", err)
	}
	before, _ = f.Issue(n)
	if err := f.EditTitle(n, "B"); err != nil {
		t.Fatal(err)
	}
	if is, _ := f.Issue(n); is.Title != "B" || is.Body != before.Body || !is.Created.Equal(before.Created) || is.Open != before.Open ||
		!reflect.DeepEqual(is.Labels, before.Labels) || len(is.Comments) != 0 || !reflect.DeepEqual(f.Events(Ref{"app", n}), []Event{{"jane", "edited"}, {"swarm-bot", "retitled"}}) {
		t.Errorf("retitled: %+v %v", is, f.Events(Ref{"app", n}))
	}
	if err := f.EditTitle(99, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("EditTitle(99): %v", err)
	}
	f.CreatePull("lib", "swarm/1-1", "main", "P", "Refs acme/app#1")
	if ps, _ := f.Pulls(1, []string{"swarm-bot"}); len(ps) != 1 || ps[0].URL != "https://forge.example.net/acme/lib/pulls/1" {
		t.Errorf("Pulls: %+v", ps)
	}
}

// Clone copies the whole forge: with the same clock, its state equals
// the original's field for field (a field Clone leaves out is zero in
// the copy and fails here, every field being set first), and then a
// write to either is not in the other.
func TestFakeClone(t *testing.T) {
	f := fakeForge(t)
	n, _ := f.CreateIssue("A", "body", []string{"swarm:review-2-approved"})
	id, err := f.EnsureMilestone("M1")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.SetMilestone(n, id); err != nil {
		t.Fatal(err)
	}
	f.RefuseLabels()
	f.RefuseMilestones()
	f.RefuseRepository()
	f.AddRepository()
	f.SetSSHURL("git@forge.example.net:acme/app.git")
	f.fakeState.repository.Collaborators = map[string]string{"jane": "write by swarm-bot"}
	f.Comment(Ref{"app", n}, "a comment")
	m, _ := f.CreatePull("lib", "swarm/1-1", "main", "P", "Refs acme/app#1")
	pr := Ref{"lib", m}
	f.Push(pr, "abc1234")
	f.Review(pr, Approve, "fine")
	f.SayOnLine(pr, "jane", "main.go", 1, "here")
	f.SetStatus("lib", "abc1234", "ci", "pending")
	f.RequireChecks("lib", "main")
	f.Attach(pr, "home.png", []byte("png"))
	c := f.Clone(f.o)
	if !reflect.DeepEqual(f.fakeState, c.fakeState) || c.account != f.account {
		t.Fatal("the clone differs from the original")
	}
	c.Relabel(Ref{"app", n}, "swarm:review-2-approved", "swarm:blocked")
	c.Comment(pr, "on the copy")
	c.Push(pr, "def5678")
	c.SetStatus("lib", "abc1234", "ci", "success")
	c.Merge(pr, "def5678")
	c.Attach(pr, "copy.png", []byte("png"))
	is, _ := f.Issue(n)
	ps, _ := f.Pulls(1, []string{"swarm-bot"})
	checks, _ := f.Status("lib", "abc1234")
	comments, _ := f.PullComments(pr)
	if !slices.Equal(is.Labels, []string{"swarm:review-2-approved"}) || len(ps) != 1 || ps[0].HeadSHA != "abc1234" || ps[0].Merged ||
		checks[0].State != "pending" || len(comments) != 0 || len(f.Attachments(pr)) != 1 {
		t.Errorf("the copy's writes reached the original: %v %+v %v %v %v", is.Labels, ps, checks, comments, f.Attachments(pr))
	}
}

// A required context is a glob in which `*` stands for a `/` too, as
// Gitea matches it (the contexts of a CI service hold one: `ci/build`).
func TestContextMatch(t *testing.T) {
	for _, c := range []struct {
		pattern, context string
		want             bool
	}{
		{"*", "ci/build", true},
		{"ci/*", "ci/build/linux", true},
		{"ci / *", "ci / test", true},
		{"ci/build", "ci/build", true},
		{"ci/?uild", "ci/build", true},
		{"ci/build", "ci/lint", false},
		{"lint", "ci/lint", false},
	} {
		if got := ContextMatch(c.pattern, c.context); got != c.want {
			t.Errorf("ContextMatch(%q, %q) = %v", c.pattern, c.context, got)
		}
	}
}

// The Fake saved to a file and loaded back is the same forge: every
// field of its state, and of an issue's and a pull request's, set by the
// writes and helpers below and kept by the round trip (section 10,
// `forge.Fake`, its file); the loaded Fake is under the account and on
// the clock it is loaded with.
func TestFakeSavesAndLoads(t *testing.T) {
	f := fakeForge(t)
	n, _ := f.CreateIssue("A", "body", []string{"swarm:review-2-approved"})
	f.EditIssue(n, "edited body")
	id, _ := f.EnsureMilestone("M1")
	f.SetMilestone(n, id)
	f.Comment(Ref{"app", n}, "a comment")
	closed, _ := f.CreateIssue("B", "", nil)
	f.CloseIssue(closed)
	f.AddRepository()
	f.AddCollaborator("jane")
	f.SetSSHURL("git@forge.example.net:acme/app.git")
	m, _ := f.CreatePull("lib", "swarm/1-1", "main", "P", "Refs acme/app#1")
	pr := Ref{"lib", m}
	f.Push(pr, "abc1234")
	f.Review(pr, Approve, "fine")
	f.SayOnLine(pr, "jane", "main.go", 1, "here")
	f.SetStatus("lib", "abc1234", "ci", "success")
	f.RequireChecks("lib", "main", "ci")
	f.RequireChecks("app", "main")
	f.Attach(pr, "home.png", []byte("png"))
	f.Merge(pr, "abc1234")
	q, _ := f.CreatePull("app", "swarm/1-2", "main", "Q", "Refs #1")
	f.SetMergeable(Ref{"app", q}, MergeableNo)
	f.RefuseMerge(Ref{"app", q})
	f.RefuseLabels()
	f.RefuseMilestones()
	f.RefuseRepository()
	f.RefuseAttachments()
	f.AddToken("tok-123", Account{Login: "swarm-bot"})
	// Every field is set, so a field the file drops cannot pass unseen.
	unset := func(name string, vs ...reflect.Value) {
		for i := range vs[0].NumField() {
			field := vs[0].Type().Field(i).Name
			if field == "mu" || field == "o" {
				continue
			}
			if !slices.ContainsFunc(vs, func(v reflect.Value) bool { return !v.Field(i).IsZero() }) {
				t.Errorf("no %s sets %s", name, field)
			}
		}
	}
	unset("state", reflect.ValueOf(f.fakeState).Elem())
	var items, pulls []reflect.Value
	for _, it := range f.items {
		items = append(items, reflect.ValueOf(it).Elem())
		if it.pull != nil {
			pulls = append(pulls, reflect.ValueOf(it.pull).Elem())
		}
	}
	unset("item", items...)
	unset("pull request", pulls...)

	path := filepath.Join(t.TempDir(), "forge.json")
	if err := f.Save(path); err != nil {
		t.Fatal(err)
	}
	o := &ops.Fake{}
	got, err := LoadFake(o, path, Account{Login: "jane"})
	if err != nil {
		t.Fatal(err)
	}
	if got.o != o || got.account != (Account{Login: "jane"}) {
		t.Errorf("loaded on %v as %+v", got.o, got.account)
	}
	got.o = f.o
	if !reflect.DeepEqual(f.fakeState, got.fakeState) {
		t.Errorf("loaded:\n%+v\nsaved:\n%+v", got.fakeState, f.fakeState)
	}
	if _, err := LoadFake(o, filepath.Join(t.TempDir(), "none.json"), Account{}); err == nil {
		t.Error("a file that is not there loads")
	}
}

// TestLabelsAreEighteen holds the one count the label set is named by:
// the missing-label error says "ensures the eighteen", and docs/swarm.md
// section 5 and docs/cli.md say eighteen in all. A label added or removed
// fails here, so that wording changes with it.
func TestLabelsAreEighteen(t *testing.T) {
	if n := len(lifecycle.Labels); n != 18 {
		t.Errorf("lifecycle.Labels holds %d labels; the error text and the docs name eighteen", n)
	}
}

// onlyPulls is the Fake as an adapter with no PullsOf of its own.
type onlyPulls struct{ Adapter }

// PullsOf over an adapter that is no PullsOfer is its Pulls for each
// issue, in turn, each issue asked once (section 10): an entry for each
// issue of ns, what Pulls(n) is.
func TestPullsOfFallsBackToPulls(t *testing.T) {
	f := fakeForge(t)
	n, _ := f.CreateIssue("One", "x", nil)
	m, _ := f.CreateIssue("Two", "x", nil)
	for _, b := range [][2]int{{n, 1}, {n, 2}, {m, 1}} {
		if _, err := f.CreatePull("app", "swarm/"+strconv.Itoa(b[0])+"-"+strconv.Itoa(b[1]), "main", "T", "Refs #"+strconv.Itoa(b[0])); err != nil {
			t.Fatal(err)
		}
	}
	counted := &countPulls{Adapter: f}
	got, err := PullsOf(onlyPulls{counted}, []int{n, m, 99, n}, []string{"swarm-bot"})
	if err != nil {
		t.Fatal(err)
	}
	if counted.k != 3 || len(got) != 3 || len(got[n]) != 2 || len(got[m]) != 1 {
		t.Errorf("PullsOf asked Pulls %d times for %d entries, want 3 and 3: %+v", counted.k, len(got), got)
	}
	for _, i := range []int{n, m, 99} {
		want, _ := f.Pulls(i, []string{"swarm-bot"})
		if !reflect.DeepEqual(got[i], want) {
			t.Errorf("PullsOf's #%d = %+v, Pulls = %+v", i, got[i], want)
		}
	}
}

type countPulls struct {
	Adapter
	k int
}

func (c *countPulls) Pulls(n int, openers []string) ([]Pull, error) {
	c.k++
	return c.Adapter.Pulls(n, openers)
}
