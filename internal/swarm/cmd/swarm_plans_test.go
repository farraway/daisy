package cmd

import (
	"strings"
	"testing"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/lifecycle"
)

// planRow is a swarm run's row with its cause and its tokens in and out
// ("" for none), its issue's note.
func planRow(when, unit, role, outcome, cause, in, out string) string {
	n, _, _ := strings.Cut(unit, "-")
	return csvRow(map[string]string{"when": when, "step_or_run": unit, "role": role, "outcome": outcome, "cause": cause, "tokens_in": in, "tokens_out": out, "notes": "#" + n})
}

// reviewRow is a reviewer run's row: its round and tokens in.
func reviewRow(when, unit, role, outcome, rounds, in string) string {
	n, _, _ := strings.Cut(unit, "-")
	return csvRow(map[string]string{"when": when, "step_or_run": unit, "role": role, "outcome": outcome, "review_rounds": rounds, "tokens_in": in, "notes": "#" + n})
}

// sectionOf is the scorecard's section whose header starts with header,
// the header and its indented lines.
func sectionOf(stdout, header string) string {
	var kept []string
	on := false
	for _, l := range strings.SplitAfter(stdout, "\n") {
		switch {
		case strings.HasPrefix(l, header):
			on = true
		case on && !strings.HasPrefix(l, "  "):
			on = false
		}
		if on {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "")
}

// The claim (section 11, The scorecard, Plans; decision 204): of the
// window's worker runs, the stops (outcome blocked or question) by their
// cause; the plan stops by their first word, QUESTION: for a question,
// BLOCKED: for a blocked outcome; each issue's first posted architect
// run in the window, its tokens' medians. A reviewer's stop, a stop
// before the window and an issue's later architect runs are none of it.
func TestScorecardPlanStopsByFirstWord(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.appendCSV(planRow("2026-11-06T09:30:00Z", "1-worker-0", "worker", "blocked", "plan", "", "") +
		planRow("2026-11-06T10:10:00Z", "1-worker-1", "worker", "question", "plan", "", "") +
		planRow("2026-11-06T10:20:00Z", "1-worker-2", "worker", "blocked", "plan", "", "") +
		planRow("2026-11-06T10:30:00Z", "2-worker-1", "worker", "blocked", "plan", "", "") +
		planRow("2026-11-06T10:40:00Z", "2-worker-2", "worker", "blocked", "env", "", "") +
		planRow("2026-11-06T10:50:00Z", "3-worker-1", "worker", "question", "", "", "") +
		planRow("2026-11-06T11:00:00Z", "3-worker-2", "worker", "posted", "", "", "") +
		planRow("2026-11-06T11:10:00Z", "4-worker-1", "worker", "posted", "", "", "") +
		planRow("2026-11-06T11:20:00Z", "4-adversary-1", "adversary", "blocked", "plan", "", "") +
		// First plans: #5's first posted run, #6's after a failed one;
		// #9's first plan was before the window (the CSV's 09:00 row).
		planRow("2026-11-06T10:30:00Z", "5-architect-1", "architect", "posted", "", "2000000", "25000") +
		planRow("2026-11-06T11:30:00Z", "5-architect-2", "architect", "posted", "", "900000", "9000") +
		planRow("2026-11-06T10:35:00Z", "6-architect-1", "architect", "failed", "", "50000", "0") +
		planRow("2026-11-06T10:45:00Z", "6-architect-2", "architect", "posted", "", "1000000", "15000") +
		planRow("2026-11-06T10:55:00Z", "9-architect-2", "architect", "posted", "", "700000", "7000"))
	a.setNow("2026-11-07T00:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	want := "Plans, since 2026-11-06T10:00:00Z:\n" +
		"  worker stops: 5 of 7 worker runs (71%); by cause, of the worker runs: env 1 (14%), none 1 (14%), plan 3 (43%)\n" +
		"  plan stops by first word, the issue's next run after the stop's collection by its role: QUESTION: 1 (next run: no next run 1); BLOCKED: 2 (next run: no next run 2)\n" +
		"  architect, each issue's first posted run: 2 first plans; tokens median 1500000 in, 20000 out\n"
	if got := sectionOf(a.stdout.String(), "Plans, "); got != want {
		t.Errorf("plans:\n%s\nwant:\n%s", got, want)
	}
}

// The claim (decision 204, the wait): a plan stop waits from its
// collection, its record's time, to its issue's next run's start, by
// that run's role; a run started before the stop, or after the window's
// end, is no answer, and the stop is counted with no next run.
func TestScorecardStopWaitByAnsweringRole(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	done := func(start, end string) string {
		return "started 2026-11-06T" + start + "Z\nexited 0 2026-11-06T" + end + "Z\noutcome posted\ncollected\n"
	}
	a.runResult("1-architect-1", done("10:00:36", "10:04:00"), "")
	a.runResult("2-worker-2", done("11:30:00", "11:50:00"), "")
	a.runResult("3-architect-1", done("10:30:00", "10:40:00"), "")
	a.runResult("4-worker-2", done("12:30:00", "12:40:00"), "")
	a.runResult("5-worker-0", done("09:50:00", "09:55:00"), "")
	a.runResult("6-worker-2", done("14:00:00", "14:10:00"), "")
	a.appendCSV(planRow("2026-11-06T10:00:00Z", "1-worker-1", "worker", "question", "plan", "", "") +
		planRow("2026-11-06T10:00:00Z", "2-worker-1", "worker", "blocked", "plan", "", "") +
		planRow("2026-11-06T10:00:00Z", "3-worker-1", "worker", "blocked", "plan", "", "") +
		planRow("2026-11-06T10:00:00Z", "4-worker-1", "worker", "blocked", "plan", "", "") +
		planRow("2026-11-06T10:00:00Z", "5-worker-1", "worker", "blocked", "plan", "", "") +
		planRow("2026-11-06T10:00:00Z", "6-worker-1", "worker", "blocked", "plan", "", ""))
	a.setNow("2026-11-07T00:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}, Value{Flag: "--until", Value: "2026-11-06T13:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	want := "  plan stops by first word, the issue's next run after the stop's collection by its role: " +
		"QUESTION: 1 (next run: architect 1, median 0.01 h, 0.0 h in all); " +
		"BLOCKED: 5 (next run: architect 1, median 0.50 h, 0.5 h in all; worker 2, median 2.00 h, 4.0 h in all; no next run 2)\n"
	if got := sectionOf(a.stdout.String(), "Plans, "); !strings.Contains(got, want) {
		t.Errorf("plans:\n%s\nwant within:\n%s", got, want)
	}
}

// classWS is a throughput workspace holding #1 and #3 routine (a trusted
// maintainer's class statement) and #2 architecture (no statement), each
// merged once, at 12:00, 13:00 and 14:00, max_rounds 3.
func classWS(t *testing.T) *applyWS {
	a := throughputWS(t)
	a.edit(func(c *declare.Config) { c.MaxRounds = 3 })
	a.setNow("2026-11-06T09:30:00Z")
	for _, title := range []string{"One", "Two", "Three"} {
		a.forge.CreateIssue(title, strings.ToLower(title), []string{lifecycle.PlanAccepted})
	}
	a.forge.Say(a.ref(1), "jane", "Class: routine")
	a.forge.Say(a.ref(3), "jane", "Class: routine")
	a.sizedMerges([]sizedSlice{
		{"1-worker-1", "", "swarm/1-1", 10, 0, "2026-11-06T12:00:00Z"},
		{"2-worker-1", "", "swarm/2-1", 10, 0, "2026-11-06T13:00:00Z"},
		{"3-worker-1", "", "swarm/3-1", 10, 0, "2026-11-06T14:00:00Z"},
	})
	return a
}

// The claim (section 11, The scorecard, By class; decision 204): the
// window's merged slices by their issue's class as ClassOf reads it; the
// reviewed slices' mean review rounds, those reaching max_rounds; each
// reviewer's posted reviews and those whose verdict requests changes.
func TestScorecardByClassRounds(t *testing.T) {
	t.Parallel()
	a := classWS(t)
	for run, out := range map[string]string{
		"1-adversary-1": approve,
		"2-adversary-1": requestChanges, "2-adversary-2": requestChanges, "2-adversary-3": approve, "2-sympathetic-1": requestChanges,
		"3-adversary-1": requestChanges, "3-adversary-2": approve, "3-sympathetic-1": approve,
	} {
		a.runResult(run, "outcome posted\ncollected\n", out)
	}
	a.appendCSV(reviewRow("2026-11-06T11:00:00Z", "1-adversary-1", "adversary", "posted", "1", "") +
		reviewRow("2026-11-06T12:10:00Z", "2-adversary-1", "adversary", "posted", "1", "") +
		reviewRow("2026-11-06T12:20:00Z", "2-adversary-2", "adversary", "posted", "2", "") +
		reviewRow("2026-11-06T12:30:00Z", "2-adversary-3", "adversary", "posted", "3", "") +
		reviewRow("2026-11-06T12:40:00Z", "2-sympathetic-1", "sympathetic", "posted", "3", "") +
		reviewRow("2026-11-06T13:10:00Z", "3-adversary-1", "adversary", "posted", "1", "") +
		reviewRow("2026-11-06T13:20:00Z", "3-adversary-2", "adversary", "posted", "2", "") +
		reviewRow("2026-11-06T13:30:00Z", "3-sympathetic-1", "sympathetic", "posted", "2", ""))
	a.setNow("2026-11-07T00:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	want := "By class, since 2026-11-06T10:00:00Z (the slices merged in it, each by its issue's class as it reads now; max_rounds 3):\n" +
		"  routine: 2 merged slices, 2 reviewed; review rounds 1.50 a reviewed slice, 0 reaching max_rounds (0%); request-changes of the posted reviews: adversary 1 of 3 (33%), sympathetic 0 of 1 (0%); review input 0 tokens per merge (adversary 0, sympathetic 0)\n" +
		"  architecture: 1 merged slices, 1 reviewed; review rounds 3.00 a reviewed slice, 1 reaching max_rounds (100%); request-changes of the posted reviews: adversary 2 of 3 (67%), sympathetic 1 of 1 (100%); review input 0 tokens per merge (adversary 0, sympathetic 0)\n"
	if got := sectionOf(a.stdout.String(), "By class, "); got != want {
		t.Errorf("by class:\n%s\nwant:\n%s", got, want)
	}
}

// The claim (decision 204, review input): a class's review input per
// merge is its merged slices' reviewer runs' tokens_in, a failed run's
// included, over its merged slices, a slice with no review among them;
// a worker's input is none of it.
func TestScorecardByClassReviewInput(t *testing.T) {
	t.Parallel()
	a := classWS(t)
	a.appendCSV(reviewRow("2026-11-06T11:00:00Z", "1-adversary-1", "adversary", "posted", "1", "1000") +
		reviewRow("2026-11-06T11:10:00Z", "1-adversary-2", "adversary", "failed", "", "200") +
		reviewRow("2026-11-06T11:20:00Z", "1-sympathetic-1", "sympathetic", "posted", "1", "500") +
		reviewRow("2026-11-06T12:10:00Z", "2-worker-2", "worker", "posted", "", "9999") +
		reviewRow("2026-11-06T12:20:00Z", "2-adversary-1", "adversary", "posted", "1", "3000") +
		reviewRow("2026-11-06T12:30:00Z", "2-sympathetic-1", "sympathetic", "posted", "1", "2000"))
	a.setNow("2026-11-07T00:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	got := sectionOf(a.stdout.String(), "By class, ")
	for _, want := range []string{
		"  routine: 2 merged slices, 1 reviewed; review rounds 1.00 a reviewed slice, 0 reaching max_rounds (0%); request-changes of the posted reviews: adversary 0 of 1 (0%), sympathetic 0 of 1 (0%); review input 850 tokens per merge (adversary 600, sympathetic 250)\n",
		"  architecture: 1 merged slices, 1 reviewed; review rounds 1.00 a reviewed slice, 0 reaching max_rounds (0%); request-changes of the posted reviews: adversary 0 of 1 (0%), sympathetic 0 of 1 (0%); review input 5000 tokens per merge (adversary 3000, sympathetic 2000)\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("by class:\n%s\nwant within:\n%s", got, want)
		}
	}
}
