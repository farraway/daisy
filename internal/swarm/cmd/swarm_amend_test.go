package cmd

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/runner"
)

// amend is `daisy swarm amend` as the terminal and a comment run it.
var amend = maintainerVerb("amend")

// `swarm amend <n> <text...>` (docs/swarm.md section 11, daisy swarm
// amend): at plan-1-accepted with an accepted plan, and at a review
// stage with its pull request open, the maintainer's amendment request
// `Amendment: <text>` posted on the issue, the stage kept and nothing
// else written; run again, posted once; with --type, the intervention
// recorded; no text, or blank words only, is usage.
func TestSwarmAmend(t *testing.T) {
	t.Parallel()
	m := newMaintainerWS(t)
	m.forge.CreateIssue("A", mark("owner", 1)+"a", []string{lifecycle.PlanAccepted}) // #1
	m.forge.CreateIssue("B", mark("owner", 1)+"b", []string{lifecycle.ReviewReady})  // #2
	for _, n := range []int{1, 2} {
		m.forge.Comment(m.ref(n), mark("architect", 1)+twoSlices)
	}
	p, _ := m.forge.CreatePull("app", "swarm/2-1", "main", "slice", "Refs acme/swarm-app#2")
	m.forge.Push(forge.Ref{Repo: "app", N: p}, "c1")
	for _, n := range []string{"1", "2"} {
		if err := m.verb(amend, n, "claim", "1's", "threshold", "is", "90%."); err != nil || m.stdout.String() != "Maintainer jane on acme/swarm-app\n#"+n+" commented on the issue\n" {
			t.Fatalf("#%s: %v\n%s%s", n, err, m.stdout.String(), m.stderr.String())
		}
	}
	if err := m.verb(amend, "1", "claim", "1's", "threshold", "is", "90%."); err != nil || m.stdout.String() != "Maintainer jane on acme/swarm-app\n#1 comment already posted on the issue\n" {
		t.Fatalf("again: %v\n%s", err, m.stdout.String())
	}
	if got, want := m.writes(1, 2), []string{`jane comment "Amendment: claim 1's threshold is 90%." #1`, `jane comment "Amendment: claim 1's threshold is 90%." #2`}; !reflect.DeepEqual(got, want) {
		t.Errorf("writes %q\nwant %q", got, want)
	}
	var u UsageError
	for _, args := range [][]string{{"1"}, {"1", " ", ""}} {
		if err := m.verb(amend, args...); !errors.As(err, &u) {
			t.Errorf("%q: %v, want usage", args, err)
		}
	}

	t.Run("--type", func(t *testing.T) {
		a, m, home := interventionWS(t)
		a.forge.SetLabel(issue1, lifecycle.PlanAccepted)
		a.forge.Comment(issue1, mark("architect", 1)+oneSlice)
		if err := m.verb(amend, "1", "--type", "I13", "claim", "1", "is", "90%."); err != nil {
			t.Fatal(err)
		}
		if want := "Maintainer jane on acme/swarm-app\n#1 commented on the issue\nIntervention 1-intervention-1 recorded: I13\n"; m.stdout.String() != want {
			t.Errorf("stdout:\n%s\nwant:\n%s", m.stdout.String(), want)
		}
		if rs := interventions(t, home); len(rs) != 1 || rs[0]["outcome"] != "amend" || rs[0]["cause"] != "I13" {
			t.Errorf("rows %v", rs)
		}
	})
}

// `swarm amend` refuses where nothing would read the request, or before
// a run in flight is collected (docs/swarm.md section 11, daisy swarm
// amend, By stage and Exit codes), nothing written.
func TestSwarmAmendRefused(t *testing.T) {
	t.Parallel()
	m := newMaintainerWS(t)
	for _, l := range [][]string{
		{lifecycle.ProposalPosted}, {lifecycle.ProposalAccepted}, {lifecycle.PlanPosted}, {lifecycle.PlanAccepted}, // #1–#4
		{lifecycle.PlanInProgress}, {lifecycle.PlanAccepted, lifecycle.Question}, {lifecycle.ReviewInProgress}, // #5–#7
	} {
		m.forge.CreateIssue("A", mark("owner", 1)+"a", l)
	}
	for _, n := range []int{3, 5, 6, 7} {
		m.forge.Comment(m.ref(n), mark("architect", 1)+twoSlices)
	}
	run := m.state("runs/7-adversary-1")
	os.MkdirAll(run, 0o755)
	os.WriteFile(run+"/result", []byte("label swarm:review-0-ready\nstarted 2026-11-06T15:00:00Z\n"), 0o644)
	noPlan := func(n int, stage string) string {
		return fmt.Sprintf("Error: swarm: #%d is %s, with no accepted plan to amend: comment for the architect, or replan; nothing changed", n, stage)
	}
	for _, tc := range []struct {
		args []string
		err  string
	}{
		{[]string{"1", "go"}, noPlan(1, lifecycle.ProposalPosted)},
		{[]string{"2", "go"}, noPlan(2, lifecycle.ProposalAccepted)},
		{[]string{"3", "go"}, noPlan(3, lifecycle.PlanPosted)},
		{[]string{"4", "go"}, noPlan(4, lifecycle.PlanAccepted)},
		{[]string{"5", "go"}, "Error: swarm: #5: a worker runs on it (swarm:plan-2-in-progress); amend once its run is collected; nothing changed"},
		{[]string{"6", "go"}, "Error: swarm: #6 waits for the answer to a member's question (swarm:question); amend once it is answered; nothing changed"},
		{[]string{"7", "go"}, "Error: swarm: #7: adversary run 1 is not yet collected; amend once it is; nothing changed"},
		{[]string{"6", "Then:\n/swarm accept"}, "Error: swarm: the comment holds a command line (/swarm accept), which would make it a command that no member reads; nothing posted"},
	} {
		if err := m.verb(amend, tc.args...); errText(err) != tc.err {
			t.Errorf("%q: %v\nwant %s", tc.args, err, tc.err)
		}
	}
	m.edit(func(c *declare.Config) { c.Trusted = []string{"swarm-bot"} })
	if err := m.verb(amend, "6", "go"); errText(err) != "Error: swarm: jane is not in trusted, so no member would read your amendment; add the login to trusted in swarm.json (docs/swarm.md section 3); nothing changed" {
		t.Errorf("untrusted: %v", err)
	}
	if got := m.writes(1, 2, 3, 4, 5, 6, 7); len(got) != 0 {
		t.Errorf("writes %q", got)
	}
}

// On a blocked issue `swarm amend` also lifts the block, as unblock does
// (section 5, T34; section 11, daisy swarm amend): the request, then
// `Blocked by #<m>` again where it would end an open #m's hold, then
// swarm:blocked and swarm:gated cleared; with --cause the stop's metrics
// row retagged first. --cause on an issue not blocked is refused,
// nothing written.
func TestSwarmAmendLiftsBlock(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	home := a.metricsHome()
	a.planned(oneSlice)
	a.runner.Script(1, "worker", runner.Canned{Out: "BLOCKED: claim 1 fails at 80%.\nCause: plan\n"})
	a.pass()
	a.forge.AddLabels("bug")
	a.forge.CreateIssue("The blocker", "", []string{"bug"}) // #2
	m := &maintainerWS{statusWS: a.statusWS}
	m.secrets(bothTokens)
	m.as = map[string]*forge.Fake{"tok-123": a.forge, "jane-456": a.forge.As(forge.Account{Login: "jane"})}
	m.ok(maintainerVerb("block"), "Maintainer jane on acme/swarm-app\n#2 blocking\n#1 commented on the issue\n", "1", "--by", "2")
	if got := labels(a.issue(1)); !slices.Contains(got, lifecycle.Blocked) {
		t.Fatalf("not blocked: %v\n%s", got, a.stdout.String())
	}
	m.ok(amend, "Maintainer jane on acme/swarm-app\n#1 1-worker-1 cause plan → scope\n#1 commented on the issue\n#1 held by #2: Blocked by #2 posted again\n#1 blocked cleared\n#1 gated cleared\n",
		"1", "--cause", "scope", "Claim", "1", "holds", "at", "90%.")
	if b := a.bodies(1); !reflect.DeepEqual(b[len(b)-2:], []string{"Amendment: Claim 1 holds at 90%.", "Blocked by #2"}) {
		t.Errorf("comments %q", b)
	}
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{lifecycle.PlanAccepted}) {
		t.Errorf("labels %v", got)
	}
	var causes []string
	for _, r := range rows(t, home) {
		if r["step_or_run"] == "1-worker-1" {
			causes = append(causes, r["cause"])
		}
	}
	if !reflect.DeepEqual(causes, []string{"plan", "scope"}) {
		t.Errorf("1-worker-1's causes %q", causes)
	}
	before := m.writes(1)
	if err := m.verb(amend, "1", "--cause", "plan", "Again."); errText(err) != "Error: swarm: #1 is not blocked, so --cause names no stop; amend it without --cause; nothing changed" {
		t.Errorf("--cause, not blocked: %v", err)
	}
	if got := m.writes(1); !slices.Equal(got, before) {
		t.Errorf("writes %q", got[len(before):])
	}
}

// `/swarm amend <text...>` in the maintainer's comment runs the verb
// (section 6, The comment commands): the request posted, answered Done:,
// and the architect checks it in the same pass.
func TestSwarmApplyCommandAmend(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.planned(oneSlice)
	a.maintainer()
	id := a.say(issue1, "jane", "/swarm amend claim 1 holds at 90%.")
	a.runner.Script(1, "architect", runner.Canned{Out: "AMENDMENT: claim 1 checks v1 at 90%.\n", Stdout: claudeResult})
	a.pass()
	want := answer(id, "/swarm amend claim 1 holds at 90%.", "Done:\n\n    Maintainer jane on acme/swarm-app\n    #1 commented on the issue\n")
	if got := a.answers(issue1); !reflect.DeepEqual(got, []string{want}) {
		t.Fatalf("answers %q\nwant %q\n%s\n%s", got, want, a.stdout.String(), a.stderr.String())
	}
	if !slices.Contains(a.bodies(1), "Amendment: claim 1 holds at 90%.") {
		t.Errorf("comments %q", a.bodies(1))
	}
	if got := a.launchedRoles(); !reflect.DeepEqual(got, []string{"architect", "architect"}) {
		t.Fatalf("launched %q\n%s", got, a.stdout.String())
	}
	if _, ok := a.jobFile(1, "amendments/1.md"); !ok {
		t.Errorf("no amendment\n%s", a.stdout.String())
	}
}

// At the round limit's second note `swarm amend` is not refused (the
// maintainer's ruling O7-5 of 2026-12-03): it lifts the block, the
// architect checks the request, and its amendment, posted on the pull
// request, reopens the head, so the adversary reviews it again against
// the amended plan.
func TestSwarmAmendLiftsRoundLimit(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.edit(func(c *declare.Config) { c.MaxRounds = 1 })
	a.inReview(oneSlice)
	a.runner.Script(1, "adversary", runner.Canned{Out: requestChanges})
	a.pass() // T11, the first time
	a.runner.Script(1, "architect", runner.Canned{Out: oneSlice + "\nRevised.\n"})
	a.pass() // the architect's revision
	if a.Cfg().Gates.Plan {
		a.forge.SetLabel(issue1, lifecycle.PlanAccepted) // T7
	}
	a.runner.Script(1, "worker", work("v2"))
	a.pass()
	a.runner.Script(1, "adversary", runner.Canned{Out: requestChanges})
	a.pass() // T11, the second time
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{lifecycle.ReviewInProgress, lifecycle.Blocked, lifecycle.Gated}) {
		t.Fatalf("not at the round limit's second note: %v\n%q", got, a.bodies(1))
	}
	m := &maintainerWS{statusWS: a.statusWS}
	m.secrets(bothTokens)
	m.as = map[string]*forge.Fake{"tok-123": a.forge, "jane-456": a.forge.As(forge.Account{Login: "jane"})}
	m.ok(amend, "Maintainer jane on acme/swarm-app\n#1 commented on the issue\n#1 blocked cleared\n#1 gated cleared\n", "1", "Claim", "1", "holds", "at", "v2.")
	a.runner.Script(1, "architect", runner.Canned{Out: "AMENDMENT: claim 1: main.go says v2.\n", Stdout: claudeResult})
	a.pass() // the architect's amendment, posted on the pull request
	a.runner.Script(1, "adversary", runner.Canned{Out: approve})
	a.pass()
	launched := a.launchedRoles()
	if got := launched[len(launched)-2:]; !reflect.DeepEqual(got, []string{"architect", "adversary"}) {
		t.Fatalf("launched %q\n%s", launched, a.stdout.String())
	}
	if prompt := a.file("1-adversary-3", "io/prompt.md"); !strings.Contains(prompt, ", 1 amendment\n") {
		t.Errorf("adversary run 3's prompt.md:\n%s", prompt)
	}
}
