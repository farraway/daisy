package cmd

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
)

// amend is `daisy swarm amend` as the terminal and a comment run it.
var amend = typed(amendVerb)

// `swarm amend <n> <text...>` (docs/swarm.md section 11, daisy swarm
// amend): at plan-1-accepted with an accepted plan, and at a review
// stage with its pull request open, the maintainer's amendment request
// `Amendment: <text>` posted on the issue, the stage kept and nothing
// else written; run again, posted once; with --type, the intervention
// recorded; no text, or blank words only, is usage.
func TestSwarmAmend(t *testing.T) {
	t.Parallel()
	m := newMaintainerWS(t)
	m.forge.CreateIssue("A", mark("owner", 1)+"a", []string{forge.PlanAccepted}) // #1
	m.forge.CreateIssue("B", mark("owner", 1)+"b", []string{forge.ReviewReady})  // #2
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
		a.forge.SetLabel(issue1, forge.PlanAccepted)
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
		{forge.ProposalPosted}, {forge.ProposalAccepted}, {forge.PlanPosted}, {forge.PlanAccepted}, // #1–#4
		{forge.PlanInProgress}, {forge.PlanAccepted, forge.Question}, {forge.ReviewInProgress}, // #5–#7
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
		{[]string{"1", "go"}, noPlan(1, forge.ProposalPosted)},
		{[]string{"2", "go"}, noPlan(2, forge.ProposalAccepted)},
		{[]string{"3", "go"}, noPlan(3, forge.PlanPosted)},
		{[]string{"4", "go"}, noPlan(4, forge.PlanAccepted)},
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
