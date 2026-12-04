package cmd

import (
	"reflect"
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
	if prompt := a.file("1-worker-2", "io/prompt.md"); !strings.Contains(prompt, "\n- Plan: /job/memory/plan.md, architect run 1, ") {
		t.Errorf("worker run 2's prompt.md:\n%s", prompt)
	}
}
