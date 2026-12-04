package cmd

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/runner"
)

// The architect's answer that changes the plan (section 6, The
// amendment; section 7.5's R5(c) paragraph): an AMENDMENT: on a question
// run is posted as it is, then T29 (the flag cleared, the stage kept),
// and collected as amendment 1: amendments/1.md holds its text and
// plan.md the accepted plan with it last, under its heading. It is no
// plan: the worker's next prompt still names architect run 1's.
func TestSwarmApplyAnswerAmends(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.planned(oneSlice)
	a.runner.Script(1, "worker", runner.Canned{Out: "QUESTION: Is v1 still right when the CPU check fails at 80%?\n"})
	a.pass()
	const amendment = "AMENDMENT: claim 1's threshold is 90%, not 80%; v1 stands.\n"
	a.runner.Script(1, "architect", runner.Canned{Out: amendment, Stdout: claudeResult})
	a.setNow("2026-11-10T08:59:00Z") // the pass ticks a minute on
	a.pass()
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{forge.PlanAccepted}) || a.lastComment(1) != mark("architect", 2)+amendment {
		t.Fatalf("labels %v, last %q\n%s", got, a.lastComment(1), a.stdout.String())
	}
	if got, ok := a.jobFile(1, "amendments/1.md"); !ok || got != amendment {
		t.Errorf("amendments/1.md (%v): %q", ok, got)
	}
	want := oneSlice + "\n## Amendment 1: architect run 2, 2026-11-10T09:00:00Z\n\n" + amendment
	if got, ok := a.jobFile(1, "plan.md"); !ok || got != want {
		t.Errorf("plan.md (%v):\n%s", ok, got)
	}
	a.runner.Script(1, "worker", work("v1"))
	a.pass()
	if prompt := a.file("1-worker-2", "io/prompt.md"); !strings.Contains(prompt, "\n- Plan: /job/memory/plan.md, architect run 1, ") ||
		!strings.Contains(prompt, ", 1 slice, 1 amendment\n") || !strings.Contains(prompt, "\n\n"+amendment+"\n# ") || !strings.Contains(prompt, "\n# Questions\n") {
		t.Errorf("worker run 2's prompt.md:\n%s", prompt)
	}
}

// AMENDMENT: is offered to the architect's answer alone (section 7.5's
// R5(c) paragraph): the owner's answer beginning so, and the architect's
// outside a question run, are the failure *off its stage*: nothing posted
// but the note, the issue blocked at its stage, no amendment written.
func TestOffItsStageAmendment(t *testing.T) {
	t.Parallel()
	note := func(role string, k int, label string) string {
		return fmt.Sprintf("<!-- daisy-swarm role=reconciler run=%d -->\n**reconciler:**\n\n%s run %d failed: AMENDMENT: off its stage (at %s). Remove swarm:blocked to resume.\n\ncc @jane", k, role, k, label)
	}
	t.Run("the owner's answer", func(t *testing.T) {
		a := newApplyWS(t)
		a.planned(oneSlice)
		a.runner.Script(1, "worker", runner.Canned{Out: "QUESTION: Is v1 right?\n"})
		a.pass()
		a.runner.Script(1, "architect", runner.Canned{Out: "QUESTION: Does the brief name the version?\n", Stdout: claudeResult})
		a.pass()
		a.runner.Script(1, "owner", runner.Canned{Out: "AMENDMENT: the brief asks for v2.\n", Stdout: claudeResult})
		a.pass()
		bodies := a.bodies(1)
		if got := labels(a.issue(1)); !slices.Contains(got, forge.Blocked) || !slices.Contains(bodies, note("owner", 1, forge.PlanAccepted)) ||
			slices.ContainsFunc(bodies, func(b string) bool { return strings.Contains(b, "the brief asks for v2") }) {
			t.Errorf("labels %v, comments %q", got, bodies)
		}
		if r := a.result("1-owner-1"); !strings.Contains(r, "\nfailed: AMENDMENT: off its stage\n") {
			t.Errorf("result:\n%s", r)
		}
		if _, ok := a.jobFile(1, "amendments/1.md"); ok {
			t.Error("an amendment written")
		}
	})
	t.Run("the architect's off a question run", func(t *testing.T) {
		a := newApplyWS(t)
		a.forge.CreateIssue("Drift check", "Check the drift.", []string{forge.ProposalAccepted})
		a.runner.Script(1, "architect", runner.Canned{Out: "AMENDMENT: claim 1 is 90%.\n"})
		a.pass()
		if is, bodies := a.issue(1), a.bodies(1); !reflect.DeepEqual(labels(is), []string{forge.ProposalAccepted, forge.Blocked, forge.Gated}) || !reflect.DeepEqual(bodies, []string{note("architect", 1, forge.ProposalAccepted)}) {
			t.Errorf("labels %q, comments %q", is.Labels, bodies)
		}
		if _, ok := a.jobFile(1, "amendments/1.md"); ok {
			t.Error("an amendment written")
		}
	})
}
