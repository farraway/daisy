package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/runner"
)

// relabelOnList stands in for the maintainer relabelling issue id to the
// label to while a pass runs (section 5: "at any time"): once, when the
// pass lists the open issues of on, before the list is read or after.
type relabelOnList struct {
	*forge.Fake
	on, to string
	id     forge.Ref
	after  bool
	done   bool
}

func (r *relabelOnList) Issues(st forge.State, label string) ([]forge.Issue, error) {
	fire := !r.done && st == forge.Open && label == r.on
	if fire && !r.after {
		r.done = true
		r.Fake.SetLabel(r.id, r.to)
	}
	out, err := r.Fake.Issues(st, label)
	if fire && r.after {
		r.done = true
		r.Fake.SetLabel(r.id, r.to)
	}
	return out, err
}

// The pass acts on an issue as Issue(n) reads it, not as a list read
// earlier did (section 6, rule 1: n carries exactly one swarm:* label and
// R is its role): an issue moved from ready to planned after its stage was
// listed launches no architect.
func TestSwarmPassActsOnTheIssueAsItIs(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:proposal-accepted"})
	a.runner.Script(1, "architect", runner.Canned{Out: archPlan})
	a.tick()
	f := &relabelOnList{Fake: a.forge, on: "swarm:proposal-accepted", to: "swarm:plan-1-accepted", id: issue1, after: true}
	if err := a.apply(f, "--once"); err != nil {
		t.Fatal(err)
	}
	if out := a.stdout.String(); strings.Contains(out, "#1 architect run 1: launched") {
		t.Errorf("the architect launched on #1 at %v:\n%s", labels(a.issue(1)), out)
	}
}

// Rule 2 counts this pass's own launches: an issue the pass launched a
// member on, then relabelled by the maintainer to a later stage before
// that stage is listed, gets no second member in the same pass.
func TestSwarmPassLaunchesOnceAnIssue(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:proposal-accepted"})
	a.runner.Script(1, "architect", runner.Canned{Out: archPlan})
	a.tick()
	f := &relabelOnList{Fake: a.forge, on: "swarm:plan-0-posted", to: "swarm:plan-1-accepted", id: issue1}
	if err := a.apply(f, "--once"); err != nil {
		t.Fatal(err)
	}
	if n := len(a.runner.Launches()); n != 1 {
		t.Errorf("%d members launched on #1 in one pass:\n%s", n, a.stdout.String())
	}
}

// The merge step merges only an open issue whose one swarm:* label is
// approved: one the maintainer also labelled blocked is skipped, as step
// (5) says, and neither merged nor closed.
func TestSwarmMergeStepSkipsTwoLabels(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.edit(func(c *declare.Config) { c.Gates.Merge = false; c.Budget = &declare.Budget{PerDay: 10, Total: 100} })
	a.inReview(oneSlice)
	a.runner.Script(1, "adversary", runner.Canned{Out: approve})
	a.runner.Script(1, "sympathetic", runner.Canned{Out: approve})
	a.pass() // the adversary approves
	a.pass() // the sympathetic reviewer, once the adversary approved: T9
	if got := labels(a.issue(1)); len(got) != 1 || got[0] != "swarm:review-2-approved" {
		t.Fatalf("not approved: %v\n%s", got, a.stdout.String())
	}
	a.forge.As(forge.Account{Login: "jane"}).Relabel(issue1, "", "swarm:blocked")
	a.pass()
	if is, ps := a.issue(1), a.pulls(1); ps[0].Merged || !is.Open {
		t.Errorf("merged %v, open %v, labels %v\n%s", ps[0].Merged, is.Open, is.Labels, a.stdout.String())
	}
}

// failIssue fails the forge's Issue(n) at its call'th call, once.
type failIssue struct {
	gitForge
	call, calls int
}

func (f *failIssue) Issue(n int) (forge.Issue, error) {
	f.calls++
	if f.calls == f.call {
		return forge.Issue{}, errors.New("forge: 502 bad gateway")
	}
	return f.gitForge.Issue(n)
}

// max_members counts every container of the swarm running at once, a
// worker run's check included (section 6, rule 4): with max_members 1, a
// check started in step (3), collecting a run left uncollected, leaves no
// room for a launch in step (5) of the same pass.
func TestSwarmPassCountsAStartedCheck(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.edit(func(c *declare.Config) { c.MaxMembers = 1 })
	a.planned(oneSlice)
	a.runner.Script(1, "worker", work("v1"))
	a.tick()
	// The third Issue read is the collection's: the first two are step
	// (5)'s, at plan-1-accepted and at the plan-2-in-progress the launch
	// wrote.
	if err := a.apply(&failIssue{gitForge: a.git(), call: 3}, "--once"); err == nil {
		t.Fatalf("the worker's collection did not fail:\n%s", a.stdout.String())
	}
	a.forge.CreateIssue("Second", "Another job.", []string{"swarm:proposal-accepted"})
	a.runner.Script(2, "architect", runner.Canned{Out: archPlan})
	a.pass()
	if out := a.stdout.String(); !strings.Contains(out, "#1 worker run 1: check started") || strings.Contains(out, "#2 architect run 1: launched") {
		t.Errorf("a check and a member at once under max_members 1:\n%s", out)
	}
}

// out.md is the member's: a link it leaves there is never followed (section
// 7.5), so it cannot make apply read a host file and post it; the run has no
// output.
func TestSwarmOutputLinkIsNotFollowed(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	host := filepath.Join(a.ws, "host-secret.txt")
	if err := os.WriteFile(host, []byte("HOST-SECRET-0123456789\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:proposal-accepted"})
	a.runner.Script(1, "architect", runner.Canned{Work: func(work string) error {
		return os.Symlink(host, filepath.Join(filepath.Dir(work), "io", "out.md"))
	}})
	a.pass()
	if body := strings.Join(a.bodies(1), "\n"); strings.Contains(body, "HOST-SECRET") || !strings.Contains(body, "failed: no output") {
		t.Errorf("the issue's thread:\n%s", body)
	}
}

// apply reports a problem of <state>/env once, at its start, however
// often the pass then reads a secret (section 11, Stderr: as init).
func TestSwarmApplyWarnsOnceAboutTheSecretsFile(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.secrets("export GITEA_TOKEN=\"tok-123\"\nsource ./other.sh\n")
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:proposal-accepted"})
	a.runner.Script(1, "architect", runner.Canned{Out: archPlan})
	a.pass()
	if n := strings.Count(a.stderr.String(), a.secretsFile()+" line 2"); n != 1 {
		t.Errorf("warned %d times:\n%s", n, a.stderr.String())
	}
}

// A paused pass merges nothing (section 11, pause): with the merge gate
// off, an approved issue stays approved and its pull request open until
// resume.
func TestSwarmPausedPassMergesNothing(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.edit(func(c *declare.Config) { c.Gates.Merge = false; c.Budget = &declare.Budget{PerDay: 10, Total: 100} })
	a.inReview(oneSlice)
	a.runner.Script(1, "adversary", runner.Canned{Out: approve})
	a.runner.Script(1, "sympathetic", runner.Canned{Out: approve})
	a.pass() // the adversary approves
	a.pass() // the sympathetic reviewer, once the adversary approved: T9, approved
	if err := a.verb(SwarmPause); err != nil {
		t.Fatal(err)
	}
	a.pass()
	if ps := a.pulls(1); ps[0].Merged || !reflect.DeepEqual(labels(a.issue(1)), []string{"swarm:review-2-approved"}) {
		t.Errorf("a paused pass merged: %+v %v\n%s", ps[0], labels(a.issue(1)), a.stdout.String())
	}
	a.resume()
	a.pass() // the merge queue's check, not run while paused (section 12.1)
	a.pass()
	if ps := a.pulls(1); !ps[0].Merged {
		t.Errorf("not merged after resume:\n%s", a.stdout.String())
	}
}

// A worker that writes BLOCKED: in swarm:review-3-changes-requested posts it on the pull
// request, whose thread the worker reads there; unblock comments there,
// so the worker runs again (section 6, rule 3), not on the issue, where
// it would see its own BLOCKED: as the newest entry and run no more.
func TestSwarmUnblockReviewedRunsTheWorker(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.inReview(oneSlice)
	a.runner.Script(1, "adversary", runner.Canned{Out: requestChanges})
	a.runner.Script(1, "sympathetic", runner.Canned{Out: approve})
	a.pass() // the adversary's request for changes alone: T10, reviewed
	a.runner.Script(1, "worker", runner.Canned{Out: "BLOCKED: should main.go say v2 or v3?\n"})
	a.pass() // T17: blocked
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:review-3-changes-requested", lifecycle.Blocked, lifecycle.Gated}) {
		t.Fatalf("not blocked: %v\n%s", got, a.stdout.String())
	}
	m := &maintainerWS{statusWS: a.statusWS}
	m.secrets(bothTokens)
	m.as = map[string]*forge.Fake{"tok-123": a.forge, "jane-456": a.forge.As(forge.Account{Login: "jane"})}
	if err := m.verb(swarmUnblock, "1", "v2, as the plan says."); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(m.stdout.String(), "#1 commented on pull app#1\n#1 blocked cleared\n#1 gated cleared\n") {
		t.Errorf("unblock:\n%s", m.stdout.String())
	}
	before := len(a.runner.Launches())
	a.runner.Script(1, "worker", work("v2"))
	a.pass()
	if len(a.runner.Launches()) == before {
		t.Errorf("no worker after unblock to swarm:review-3-changes-requested:\n%s", a.stdout.String())
	}
}

// A check another apply started, outlived its timeout: stopped, recorded
// and said on stdout as any collection step is (section 11, Stdout).
func TestSwarmOrphanCheckTimeoutIsSaid(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:plan-1-accepted"})
	run := "1-worker-1"
	os.MkdirAll(a.state("runs/"+run+"/work"), 0o755)
	os.WriteFile(a.state("runs/"+run+"/result"), []byte("start aaaa\nbranch swarm/1-1 in app\nlabel swarm:plan-1-accepted\nstarted 2026-11-06T13:00:00Z\ncredential anthropic env CLAUDE_CODE_OAUTH_TOKEN\nexited 0 2026-11-06T13:10:00Z\nfetched bbbb\ncheck started 2026-11-06T13:11:00Z\n"), 0o644)
	a.runner.Others = []runner.Running{{Name: "daisy-swarm.acme.swarm-app.1.check.1", Swarm: "acme/swarm-app#1/check"}}
	a.tick()
	a.apply(a.git(), "--once")
	if !strings.Contains(a.result(run), "check timeout ") || !strings.Contains(a.stdout.String(), "#1 worker run 1: check timeout\n") {
		t.Errorf("result:\n%s\nstdout:\n%s", a.result(run), a.stdout.String())
	}
}

// relabelOnComment is the maintainer relabelling issue 1 to `to` while the
// collection posts: after its read of the issue, before its relabel.
type relabelOnComment struct {
	*forge.Fake
	to   string
	done bool
}

func (r *relabelOnComment) Comment(at forge.Ref, body string) error {
	err := r.Fake.Comment(at, body)
	if !r.done && at == issue1 {
		r.done = true
		r.Fake.SetLabel(issue1, r.to)
	}
	return err
}

// A collection reads the labels right before it relabels: the maintainer's
// move while the run was posted is kept, with the warning, never joined by
// a second swarm:* label (section 5).
func TestSwarmCollectionRelabelReadsTheLabelsAgain(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:proposal-accepted"})
	a.runner.Script(1, "architect", runner.Canned{Out: archPlan})
	a.tick()
	if err := a.apply(&relabelOnComment{Fake: a.forge, to: "swarm:plan-1-accepted"}, "--once"); err != nil {
		t.Fatal(err)
	}
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:plan-1-accepted"}) || !strings.Contains(a.stderr.String(), "relabelled to swarm:plan-1-accepted during the run") {
		t.Errorf("labels %v\nstderr:\n%s", got, a.stderr.String())
	}
}

// relabelOnMerge is the maintainer relabelling issue 1 while the merge
// step merges.
type relabelOnMerge struct {
	gitForge
	done bool
}

func (r *relabelOnMerge) Merge(pr forge.Ref, head string) error {
	if !r.done {
		r.done = true
		r.Fake.SetLabel(issue1, "swarm:proposal-accepted")
	}
	return r.gitForge.Merge(pr, head)
}

// The merge step reads the labels again right before its relabel: the
// maintainer's move during the merge is kept, with the warning.
func TestSwarmMergeStepRelabelReadsTheLabelsAgain(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.edit(func(c *declare.Config) { c.Gates.Merge = false; c.Budget = &declare.Budget{PerDay: 10, Total: 100} })
	a.inReview(oneSlice)
	a.runner.Script(1, "adversary", runner.Canned{Out: approve})
	a.runner.Script(1, "sympathetic", runner.Canned{Out: approve})
	a.pass() // the adversary approves
	a.pass() // the sympathetic reviewer, once the adversary approved: T9
	a.forge.RefuseMerge(forge.Ref{Repo: "app", N: 1})
	a.tick()
	a.apply(&relabelOnMerge{gitForge: a.git()}, "--once")
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:proposal-accepted"}) || !strings.Contains(a.stderr.String(), "relabelled to swarm:proposal-accepted during the merge step") {
		t.Errorf("labels %v\nstdout:\n%s\nstderr:\n%s", got, a.stdout.String(), a.stderr.String())
	}
}

// An issue's roles are decided once a pass (section 6): with the
// adversary's launch on review-0-ready refused (its slot has no login)
// and the issue moved to review-1-in-progress before the pass reads that
// stage, the adversary is not launched again in that pass. Under decision
// [163](docs/swarm/decisions/0163-the-sympathetic-reviewer-after-the-adversary-approves.md)
// the adversary launches alone on review-0-ready, so no sibling launch of
// the pass moves the issue on (the sympathetic reviewer's used to); the
// maintainer's relabel while the pass runs (section 5: "at any time")
// stands in for it.
func TestSwarmPassDecidesAnIssueOnce(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	os.Remove(filepath.Join(a.local, "swarm", "credentials", "openai", "1", "auth.json"))
	a.inReview(oneSlice)
	a.tick()
	f := &relabelOnList{Fake: a.forge, on: "swarm:review-1-in-progress", to: "swarm:review-1-in-progress", id: issue1}
	if err := a.apply(f, "--once"); err != nil {
		t.Fatal(err)
	}
	if !f.done {
		t.Fatal("the pass did not read review-1-in-progress")
	}
	if r := a.result("1-adversary-1"); strings.Count(r, "launch-failed") != 1 || !strings.HasSuffix(r, "outcome fault\ncollected\n") {
		t.Errorf("the adversary launched again in the pass:\n%s", r)
	}
	if _, err := os.Stat(a.state("runs/1-adversary-2")); err == nil {
		t.Error("adversary run 2 in the same pass")
	}
	if _, err := os.Stat(a.state("runs/1-sympathetic-1")); err == nil {
		t.Error("the sympathetic reviewer launched before the adversary approved")
	}
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:review-1-in-progress"}) {
		t.Errorf("labels %v\n%s", got, a.stdout.String())
	}
}

// readLog records a pass's reads of issues and pull requests, in order.
type readLog struct {
	gitForge
	mu    *sync.Mutex
	reads *[]string
}

func (f readLog) add(r string) { f.mu.Lock(); defer f.mu.Unlock(); *f.reads = append(*f.reads, r) }

func (f readLog) Issues(st forge.State, label string) ([]forge.Issue, error) {
	f.add(fmt.Sprintf("Issues %d %s", st, label))
	return f.gitForge.Issues(st, label)
}

func (f readLog) Issue(n int) (forge.Issue, error) {
	f.add(fmt.Sprintf("Issue %d", n))
	return f.gitForge.Issue(n)
}

func (f readLog) Pulls(n int, openers []string) ([]forge.Pull, error) {
	f.add(fmt.Sprintf("Pulls %d", n))
	return f.gitForge.Pulls(n, openers)
}

// PullsOf is one read of the pull requests of ns, as an adapter that
// lists each repository once makes it; its own, not forge.PullsOf's
// fallback, which TestSwarmBatchPullsOfFallbackSamePrompt holds to it.
func (f readLog) PullsOf(ns []int, openers []string) (map[int][]forge.Pull, error) {
	f.add(fmt.Sprintf("PullsOf %v", ns))
	out := map[int][]forge.Pull{}
	for _, n := range ns {
		ps, err := f.gitForge.Pulls(n, openers)
		if err != nil {
			return nil, err
		}
		out[n] = ps
	}
	return out, nil
}

func (f readLog) ReviewComments(r forge.Ref) ([]forge.ReviewComment, error) {
	f.add(fmt.Sprintf("ReviewComments %s#%d", r.Repo, r.N))
	return f.gitForge.ReviewComments(r)
}

// passReads is one pass, as pass runs it, and the reads it made.
func (a *applyWS) passReads() []string {
	a.t.Helper()
	var reads []string
	a.tick()
	if err := a.apply(readLog{a.git(), &sync.Mutex{}, &reads}, "--once"); err != nil {
		a.t.Fatalf("%v\nstdout:\n%s\nstderr:\n%s", err, a.stdout.String(), a.stderr.String())
	}
	return reads
}

// A batch trigger whose launch the pass would refuse reads nothing
// (section 11, A pass, step 7): with every member slot taken by a running
// container, the trigger otherwise due makes the pass read what it reads
// with the trigger held, so none of the open or closed lists, the
// follow-ups, or a closed issue's pull requests and thread, and launches
// nothing; with a slot free the same pass reads them and runs it.
func TestSwarmBatchTriggerReadsNothingWithNoSlotFree(t *testing.T) {
	t.Parallel()
	hold := func(a *applyWS, role string) {
		os.WriteFile(a.state(role+"-held"), []byte("held 2026-11-06T14:00:00Z: test\n"), 0o644)
	}
	full := func(a *applyWS) {
		a.edit(func(c *declare.Config) { c.MaxMembers = 1 })
		a.forge.CreateIssue("Old", "x", []string{"swarm:proposal-accepted"})
		n, _ := a.forge.CreateIssue("Done", "Brief: docs/briefs/a.md — M1 The drift\n", []string{"swarm:review-2-approved"})
		a.forge.CloseIssue(n)
		// #1 stays at its stage, its member running, and takes the slot.
		a.runner.Others = []runner.Running{{Name: "daisy-swarm.acme.swarm-app.1.architect.9", Swarm: "acme/swarm-app#1/architect"}}
	}
	// check runs the held pass, then the due one with no slot free and
	// with one free, the trigger's run being runs/0-<role>-1.
	check := func(t *testing.T, a *applyWS, role string) {
		a.passReads() // the first pass's own work (milestones) done
		held := a.passReads()
		os.Remove(a.state(role + "-held"))
		due := a.passReads()
		if !reflect.DeepEqual(due, held) {
			t.Errorf("with no slot free the %s's trigger read:\n%q\nwant the held pass's:\n%q", role, due, held)
		}
		for _, r := range due {
			if r == "PullsOf [2]" || r == "Issue 2" {
				t.Errorf("with no slot free the pass read the closed #2: %s", r)
			}
		}
		if _, err := os.Stat(a.state("runs/0-" + role + "-1")); err == nil {
			t.Fatalf("the %s ran with no slot free", role)
		}
		a.edit(func(c *declare.Config) { c.MaxMembers = 2 })
		a.publish("a slot")
		reads := a.passReads()
		if _, err := os.Stat(a.state("runs/0-" + role + "-1")); err != nil {
			t.Errorf("the %s did not run with a slot free: %v\n%s", role, err, a.stdout.String())
		}
		if !slices.Contains(reads, "PullsOf [2]") || !slices.Contains(reads, "Issue 2") {
			t.Errorf("with a slot free the %s's trigger did not read the closed #2: %q", role, reads)
		}
	}
	t.Run("owner", func(t *testing.T) {
		a := newApplyWS(t)
		full(a)
		a.release()
		hold(a, "owner")
		a.runner.Script(0, "owner", runner.Canned{Out: "## One\nA.\n"})
		check(t, a, "owner")
	})
	t.Run("qa", func(t *testing.T) {
		a := newApplyWS(t)
		full(a)
		a.qa(declare.QA{Merges: ptr(1)})
		a.land("app", map[string]string{"login.go": "package app\n"}, "the login page")
		hold(a, "qa")
		a.runner.Script(0, "qa", runner.Canned{Out: "NO FAILURE: /login\n"})
		check(t, a, "qa")
	})
}

// pullReads is how many of reads read pull requests, Pulls or PullsOf.
func pullReads(reads []string) int {
	k := 0
	for _, r := range reads {
		if strings.HasPrefix(r, "Pulls") {
			k++
		}
	}
	return k
}

// closedWithPulls closes k issues of the active brief, each with a merged
// pull request in app.
func (a *applyWS) closedWithPulls(k int) {
	a.t.Helper()
	for i := 0; i < k; i++ {
		n, _ := a.forge.CreateIssue(fmt.Sprintf("Done %d", i), "Brief: docs/briefs/a.md — M1 The drift\n", []string{lifecycle.Done})
		m, err := a.forge.CreatePull("app", fmt.Sprintf("swarm/%d-1", n), "main", fmt.Sprintf("acme/swarm-app#%d slice 1: Done %d", n, i), "Refs acme/swarm-app#"+strconv.Itoa(n))
		if err != nil {
			a.t.Fatal(err)
		}
		pr := forge.Ref{Repo: "app", N: m}
		a.forge.Push(pr, "c0ffee0")
		if err := a.forge.Merge(pr, "c0ffee0"); err != nil {
			a.t.Fatal(err)
		}
		a.forge.CloseIssue(n)
	}
}

// The owner's batch reads its closed list's pull requests at once,
// however many closed issues the list holds (section 7.3; section 10,
// An optional addition): the pass's pull request reads are as many
// with 25 closed issues (20 recent, 5 older ones of the active brief)
// as with 2, and each closed issue's merged pull request is still
// counted in the prompt.
func TestSwarmBatchReadsPullsOncePerBatch(t *testing.T) {
	t.Parallel()
	batch := func(closed int) (pulls int, prompt string) {
		a := newApplyWS(t)
		a.closedWithPulls(closed)
		a.release()
		a.runner.Script(0, "owner", runner.Canned{Out: "## Next\nNext.\n"})
		pulls = pullReads(a.passReads())
		return pulls, a.file("0-owner-1", "io/prompt.md")
	}
	few, _ := batch(2)
	many, prompt := batch(25)
	if many != few {
		t.Errorf("the pass read pull requests %d times with 25 closed issues, %d with 2: the batch reads them per closed issue", many, few)
	}
	if got := strings.Count(prompt, "; 1 merged pull requests"); got != 25 {
		t.Errorf("%d closed issues with their merged pull request counted, want 25:\n%s", got, prompt)
	}
}

// hidePullsOf is an adapter that is no forge.PullsOfer: reconcile reads
// its pull requests issue by issue.
type hidePullsOf struct{ forge.Adapter }

// An adapter with no PullsOf gives the owner's batch the prompt one with
// it gives, through forge.PullsOf's fallback (section 10, An optional
// addition): the same pass over the same closed issues writes the same
// prompt through either.
func TestSwarmBatchPullsOfFallbackSamePrompt(t *testing.T) {
	t.Parallel()
	prompt := func(f func(*applyWS) forge.Adapter) string {
		a := newApplyWS(t)
		a.closedWithPulls(3)
		a.release()
		a.runner.Script(0, "owner", runner.Canned{Out: "## Next\nNext.\n"})
		a.tick()
		if err := a.apply(f(a), "--once"); err != nil {
			t.Fatalf("%v\n%s", err, a.stderr.String())
		}
		return a.file("0-owner-1", "io/prompt.md")
	}
	var reads []string
	listed := prompt(func(a *applyWS) forge.Adapter { return readLog{a.git(), &sync.Mutex{}, &reads} })
	each := prompt(func(a *applyWS) forge.Adapter { return hidePullsOf{a.git()} })
	if !slices.ContainsFunc(reads, func(r string) bool { return strings.HasPrefix(r, "PullsOf ") }) {
		t.Fatalf("the pass made no PullsOf read: %q", reads)
	}
	if listed == "" || listed != each {
		t.Errorf("the prompt through PullsOf:\n%s\nthrough Pulls for each issue:\n%s", listed, each)
	}
}

// openWithPulls opens k issues at proposal-accepted, each with an open
// pull request in app.
func (a *applyWS) openWithPulls(k int) {
	a.t.Helper()
	for i := 0; i < k; i++ {
		n, _ := a.forge.CreateIssue(fmt.Sprintf("Open %d", i), "x", []string{lifecycle.ProposalAccepted})
		if _, err := a.forge.CreatePull("app", fmt.Sprintf("swarm/%d-1", n), "main", fmt.Sprintf("acme/swarm-app#%d slice 1: Open %d", n, i), "Refs acme/swarm-app#"+strconv.Itoa(n)); err != nil {
			a.t.Fatal(err)
		}
	}
}

// Pass step (8) lists the open issues' pull requests from one read of
// them all (section 11, A pass, step 8): after the pass's last issue
// listing (step 8's own), a pass over 8 open issues with a pull request
// each reads pull requests as often as one over 2, and each issue's
// block still lists its pull request. (Step 5 reads each staged issue's
// pull requests on its own, between writes, before that listing.)
func TestSwarmPassListsPullsOncePerPass(t *testing.T) {
	t.Parallel()
	pass := func(open int) int {
		a := newApplyWS(t)
		a.edit(func(c *declare.Config) { c.Gates.Triage = true }) // held at proposal-accepted, unlaunched
		a.publish("gated")
		a.openWithPulls(open)
		a.passReads() // the first pass's own work done
		reads := a.passReads()
		last := -1
		for i, r := range reads {
			if strings.HasPrefix(r, "Issues ") {
				last = i
			}
		}
		for n := 1; n <= open; n++ {
			if !strings.Contains(a.issue(n).Body, "**Pull requests:** slice 1 ") {
				t.Errorf("#%d's block does not list its pull request:\n%s", n, a.issue(n).Body)
			}
		}
		return pullReads(reads[last+1:])
	}
	if few, many := pass(2), pass(8); many != few || few != 1 {
		t.Errorf("step 8 read pull requests %d times with 8 open issues, %d with 2, want once: it reads them per issue", many, few)
	}
}

// status reads the pull requests of the issues it reports at once
// (section 11, status): a status over 8 open issues with a pull request
// each reads pull requests as often as one over 2.
func TestSwarmStatusReadsPullsOnce(t *testing.T) {
	t.Parallel()
	status := func(open int) int {
		a := newApplyWS(t)
		a.openWithPulls(open)
		var reads []string
		if err := a.status(readLog{a.git(), &sync.Mutex{}, &reads}); err != nil {
			t.Fatalf("%v\n%s", err, a.stderr.String())
		}
		return pullReads(reads)
	}
	if few, many := status(2), status(8); many != few {
		t.Errorf("status read pull requests %d times with 8 open issues, %d with 2", many, few)
	}
}

// The owner's batch tells when its prompt's reads start and end, with
// how long they took and how many issues they read (section 11, A pass,
// step 7), so that a long read is no silent pass.
func TestSwarmBatchTellsItsPromptRead(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.closedWithPulls(3)
	a.release()
	a.runner.Script(0, "owner", runner.Canned{Out: "## Next\nNext.\n"})
	a.pass()
	out := a.stdout.String()
	start := strings.Index(out, "Owner batch: reading its prompt\n")
	end := strings.Index(out, "Owner batch: prompt read in 0s (3 recently closed issues, 0 open)\n")
	launched := strings.Index(out, "owner run 1: launched")
	if start < 0 || end < start || launched < end {
		t.Errorf("the batch's read not told before its launch:\n%s", out)
	}
}

// passStep is the Fake forge that records <state>/pass as each read of
// the closed issues finds it.
type passStep struct {
	gitForge
	seen *[]string
}

func (f passStep) Issues(st forge.State, label string) ([]forge.Issue, error) {
	if st == forge.Closed {
		b, err := os.ReadFile(f.a.state("pass"))
		*f.seen = append(*f.seen, string(b)+fmt.Sprint(err))
	}
	return f.gitForge.Issues(st, label)
}

// A pass records in <state>/pass since when it runs and the step it is
// at, and removes the file at its end (section 2; section 11, A pass):
// the owner batch's reads of the closed issues find `since <the pass's
// start>: (7) owner batch`, and no file is left after the pass.
func TestSwarmPassRecordsItsStep(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.closedWithPulls(1)
	a.release()
	a.runner.Script(0, "owner", runner.Canned{Out: "## Next\nNext.\n"})
	a.tick()
	begin := a.Now().UTC().Format(time.RFC3339)
	var seen []string
	if err := a.apply(passStep{a.git(), &seen}, "--once"); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	if want := "since " + begin + ": (7) owner batch\n<nil>"; !slices.Contains(seen, want) {
		t.Errorf("the closed reads found <state>/pass %q, want %q", seen, want)
	}
	if _, err := os.Stat(a.state("pass")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("<state>/pass left after the pass: %v", err)
	}
}

// The owner's batch reads a closed issue's thread only when the issue
// changed since the process last read it (section 7.3): in one apply
// process, a second owner launch over 6 unchanged closed issues makes no
// Issue(n) read of them, an issue the maintainer commented on between
// the launches is read again, and the second prompt shows the new
// comment as the first prompt showed the older word.
func TestSwarmBatchReadsClosedThreadsOnlyWhenChanged(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.closedWithPulls(6)
	a.forge.Say(forge.Ref{Repo: "swarm-app", N: 1}, "jane", "Too broad.")
	a.release()
	a.edit(func(c *declare.Config) { c.Owner.MaxOpenProposals = 5 })
	a.publish("proposals")
	a.runner.Script(0, "owner", runner.Canned{Out: "## Next\nBrief: docs/briefs/a.md — M1 The drift\nNext.\n"})
	var (
		mu    sync.Mutex
		reads []string
	)
	a.signals = make(chan os.Signal, 2)
	waits := 0
	a.after = func(time.Duration) <-chan time.Time {
		mu.Lock()
		defer mu.Unlock()
		waits++
		reads = append(reads, "--- pass")
		c := make(chan time.Time, 1)
		switch waits {
		case 1: // owner run 1 launched; this pass collects it
			c <- time.Time{}
		case 2: // its proposal turned down, and a word on #3: owner run 2 is due
			a.forge.CloseIssue(7)
			a.forge.Say(forge.Ref{Repo: "swarm-app", N: 3}, "jane", "Now the edges.")
			c <- time.Time{}
		default:
			a.signals <- os.Interrupt
		}
		return c
	}
	if err := a.apply(readLog{a.git(), &mu, &reads}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	if !strings.Contains(a.stdout.String(), "owner run 2: launched") {
		t.Fatalf("no second owner launch:\n%s", a.stdout.String())
	}
	threads := func(pass int) (ns []int) {
		k := 0
		for _, r := range reads {
			var n int
			switch {
			case r == "--- pass":
				k++
			case k == pass:
				if _, err := fmt.Sscanf(r, "Issue %d", &n); err == nil && n <= 6 && !slices.Contains(ns, n) {
					ns = append(ns, n)
				}
			}
		}
		return ns
	}
	if got := threads(0); !reflect.DeepEqual(got, []int{1, 2, 3, 4, 5, 6}) {
		t.Errorf("owner run 1's pass read the threads of %v, want every closed issue's", got)
	}
	if got := threads(2); !reflect.DeepEqual(got, []int{3}) {
		t.Errorf("owner run 2's pass read the threads of %v, want only #3's, the one changed since run 1", got)
	}
	first, second := a.file("0-owner-1", "io/prompt.md"), a.file("0-owner-2", "io/prompt.md")
	for _, w := range []struct{ prompt, word string }{{first, "Too broad."}, {second, "Too broad."}, {second, "Now the edges."}} {
		if !strings.Contains(w.prompt, w.word) {
			t.Errorf("a prompt lacks %q:\n%s", w.word, w.prompt)
		}
	}
}

// refusedListing is the forge with step (8)'s one read of the open
// issues' pull requests refused, as a declared repository the forge
// fails to list refuses it: PullsOf fails, each issue's Pulls(n) does not.
type refusedListing struct{ gitForge }

func (refusedListing) PullsOf([]int, []string) (map[int][]forge.Pull, error) {
	return nil, errors.New("forge: GET /repos/acme/lib/pulls?…: 500 Internal Server Error")
}

// refusedPulls is the forge, read issue by issue (no PullsOf), with each
// Pulls(n) refused once the pass reaches step (8), as before the one read.
type refusedPulls struct {
	hidePullsOf
	step8 *bool
}

func (f refusedPulls) Issues(st forge.State, label string) ([]forge.Issue, error) {
	if label == "swarm:gated" {
		*f.step8 = true // the flag's list: step (8) has begun
	}
	return f.hidePullsOf.Issues(st, label)
}

func (f refusedPulls) Pulls(n int, openers []string) ([]forge.Pull, error) {
	if *f.step8 {
		return nil, errors.New("forge: GET /repos/acme/lib/pulls?…: 500 Internal Server Error")
	}
	return f.hidePullsOf.Pulls(n, openers)
}

// A refused read of the open issues' pull requests in step (8) is each
// issue's warning, as each refused Pulls(n) was before the one read
// (section 11, A pass, step 8): `⚠ #<n>: pull requests: <error>` for
// every open issue, no block written, and the pass goes on to its end,
// exit 0, as it does through an adapter read issue by issue.
func TestSwarmPassListingRefusedWarnsEachIssue(t *testing.T) {
	t.Parallel()
	pass := func(f func(*applyWS) forge.Adapter) []string {
		a := newApplyWS(t)
		a.edit(func(c *declare.Config) { c.Gates.Triage = true }) // held at proposal-accepted, unlaunched
		a.publish("gated")
		a.openWithPulls(3)
		a.tick()
		if err := a.apply(f(a), "--once"); err != nil {
			t.Fatalf("%v\n%s", err, a.stderr.String())
		}
		if !strings.Contains(a.stdout.String(), "Pass ") {
			t.Errorf("the pass did not end:\n%s", a.stdout.String())
		}
		for n := 1; n <= 3; n++ {
			if strings.Contains(a.issue(n).Body, "**Pull requests:**") {
				t.Errorf("#%d's block written from a refused read:\n%s", n, a.issue(n).Body)
			}
		}
		var warned []string
		for _, l := range strings.Split(a.stderr.String(), "\n") {
			if strings.Contains(l, ": pull requests: ") {
				warned = append(warned, l)
			}
		}
		return warned
	}
	once := pass(func(a *applyWS) forge.Adapter { return refusedListing{a.git()} })
	each := pass(func(a *applyWS) forge.Adapter { return refusedPulls{hidePullsOf{a.git()}, new(bool)} })
	var want []string
	for n := 1; n <= 3; n++ {
		want = append(want, fmt.Sprintf("⚠ #%d: pull requests: forge: GET /repos/acme/lib/pulls?…: 500 Internal Server Error", n))
	}
	if !reflect.DeepEqual(once, want) || !reflect.DeepEqual(each, want) {
		t.Errorf("warnings through the one read:\n%q\nissue by issue:\n%q\nwant:\n%q", once, each, want)
	}
}
