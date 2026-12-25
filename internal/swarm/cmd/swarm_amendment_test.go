package cmd

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/reconcile"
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
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{lifecycle.PlanAccepted}) || a.lastComment(1) != mark("architect", 2)+amendment {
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
		return fmt.Sprintf("<!-- daisy-swarm role=reconciler run=%d -->\n**reconciler:**\n\n%s run %d failed: AMENDMENT: off its stage (at %s). Comment on this issue to resume, or run `daisy swarm unblock 1 <comment>`.\n\ncc @jane", k, role, k, label)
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
		if got := labels(a.issue(1)); !slices.Contains(got, lifecycle.Blocked) || !slices.Contains(bodies, note("owner", 1, lifecycle.PlanAccepted)) ||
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
		a.forge.CreateIssue("Drift check", "Check the drift.", []string{lifecycle.ProposalAccepted})
		a.runner.Script(1, "architect", runner.Canned{Out: "AMENDMENT: claim 1 is 90%.\n"})
		a.pass()
		if is, bodies := a.issue(1), a.bodies(1); !reflect.DeepEqual(labels(is), []string{lifecycle.ProposalAccepted, lifecycle.Blocked, lifecycle.Gated}) || !reflect.DeepEqual(bodies, []string{note("architect", 1, lifecycle.ProposalAccepted)}) {
			t.Errorf("labels %q, comments %q", is.Labels, bodies)
		}
		if _, ok := a.jobFile(1, "amendments/1.md"); ok {
			t.Error("an amendment written")
		}
	})
}

// A pending amendment request runs the architect in the stage's role's
// place (section 6, The amendment): the maintainer's `Amendment:` on the
// issue, with no text of the architect's after it, launches the
// architect, not the worker, at plan-1-accepted with a plan, and not the
// reviewers at a review stage, the stage kept, its result recording
// `amendment` and its Task naming the request. The request is no
// direction: once the architect has answered it, the worker's
// # Direction and # Questions leave it out.
func TestLaunchAmendmentRequest(t *testing.T) {
	t.Parallel()
	const request = "Amendment: claim 1's threshold is 90%, not 80%."
	task := func(at string) string {
		return `The maintainer asks for a correction of the accepted plan of issue #1: the comment of jane at ` + at + `, beginning "Amendment:" under "# Thread".`
	}
	t.Run("at plan-1-accepted", func(t *testing.T) {
		a := newApplyWS(t)
		a.planned(oneSlice)
		a.runner.Script(1, "worker", runner.Canned{Out: "QUESTION: Is v1 right?\n"})
		a.pass()
		a.runner.Script(1, "architect", runner.Canned{Out: "ANSWER: yes.\n", Stdout: claudeResult})
		a.pass()
		a.say(issue1, "jane", request)
		at := a.Now().UTC().Format(time.RFC3339)
		a.runner.Script(1, "architect", runner.Canned{Out: "BLOCKED: no probe settles 90%.\n", Stdout: claudeResult})
		a.pass()
		if got := a.launchedRoles(); !reflect.DeepEqual(got, []string{"architect", "worker", "architect", "architect"}) {
			t.Fatalf("launched %q\n%s", got, a.stdout.String())
		}
		if r := a.result("1-architect-3"); !strings.Contains(r, "label swarm:plan-1-accepted\namendment\n") || strings.Contains(r, "relabelled") {
			t.Errorf("architect run 3:\n%s", r)
		}
		if sys := a.file("1-architect-3", "io/system.md"); !strings.Contains(sys, task(at)) || !strings.Contains(sys, `Begin your output with the line "AMENDMENT: <the correction>", or with "BLOCKED: <why>" when you cannot check it sound.`) {
			t.Errorf("architect's system.md:\n%s", sys)
		}
		a.forge.Relabel(issue1, lifecycle.Blocked, "")
		a.forge.Relabel(issue1, lifecycle.Gated, "")
		a.say(issue1, "jane", "Keep 80% then.")
		a.runner.Script(1, "worker", work("v1"))
		a.pass()
		if got := a.launchedRoles(); !reflect.DeepEqual(got, []string{"architect", "worker", "architect", "architect", "worker", "check"}) {
			t.Fatalf("launched %q\n%s", got, a.stdout.String())
		}
		prompt := a.file("1-worker-2", "io/prompt.md")
		if _, direction, _ := strings.Cut(prompt, "\n# Direction\n"); !strings.Contains(direction, "Keep 80% then.") || !strings.Contains(prompt, "\n# Questions\n") || strings.Contains(prompt, request) {
			t.Errorf("worker's prompt.md:\n%s", prompt)
		}
	})
	t.Run("in review", func(t *testing.T) {
		a := newApplyWS(t)
		a.inReview(oneSlice)
		a.say(issue1, "jane", request)
		at := a.Now().UTC().Format(time.RFC3339)
		a.runner.Script(1, "architect", runner.Canned{Out: "BLOCKED: no probe settles 90%.\n", Stdout: claudeResult})
		a.pass()
		if got := a.launchedRoles(); !reflect.DeepEqual(got, []string{"architect", "worker", "check", "architect"}) {
			t.Fatalf("launched %q\n%s", got, a.stdout.String())
		}
		if r := a.result("1-architect-2"); !strings.Contains(r, "label swarm:review-0-ready\namendment\n") || strings.Contains(r, "relabelled") {
			t.Errorf("architect run 2:\n%s", r)
		}
		if sys := a.file("1-architect-2", "io/system.md"); !strings.Contains(sys, task(at)) {
			t.Errorf("architect's system.md:\n%s", sys)
		}
	})
}

// The architect's run on a pending amendment request is collected as an
// amendment (section 7.5's R5(c) paragraph): its text, marked
// AMENDMENT: when it does not begin so, written to amendments/1.md and
// to plan.md under its heading, posted on the issue and on the current
// pull request, which is open, the stage kept. Its BLOCKED: is T17 from
// the stage, and its STANDS: is the failure *off its stage*, neither
// writing an amendment.
func TestSwarmApplyAmendmentCollected(t *testing.T) {
	t.Parallel()
	const request = "Amendment: claim 1's threshold is 90%, not 80%."
	t.Run("in review", func(t *testing.T) {
		a := newApplyWS(t)
		a.inReview(oneSlice)
		a.say(issue1, "jane", request)
		a.runner.Script(1, "architect", runner.Canned{Out: "Claim 1 checks main.go says v1 at 90%.\n", Stdout: claudeResult})
		a.setNow("2026-11-10T08:59:00Z") // the pass ticks a minute on
		a.pass()
		const amendment = "AMENDMENT: Claim 1 checks main.go says v1 at 90%.\n"
		if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{lifecycle.ReviewReady}) || a.lastComment(1) != mark("architect", 2)+amendment {
			t.Fatalf("labels %v, last %q\n%s", got, a.lastComment(1), a.stdout.String())
		}
		p := a.pulls(1)[0]
		if cs := a.comments(forge.Ref{Repo: p.Repo, N: p.Number}); len(cs) == 0 || cs[len(cs)-1].Body != mark("architect", 2)+amendment {
			t.Errorf("the pull request's comments: %+v", cs)
		}
		if got, ok := a.jobFile(1, "amendments/1.md"); !ok || got != amendment {
			t.Errorf("amendments/1.md (%v): %q", ok, got)
		}
		if got, ok := a.jobFile(1, "plan.md"); !ok || got != oneSlice+"\n## Amendment 1: architect run 2, 2026-11-10T09:00:00Z\n\n"+amendment {
			t.Errorf("plan.md (%v):\n%s", ok, got)
		}
		if r := a.result("1-architect-2"); !strings.HasSuffix(r, "outcome posted\ncollected\n") {
			t.Errorf("architect run 2:\n%s", r)
		}
	})
	for _, tc := range []struct{ name, out string }{
		{"BLOCKED:", "BLOCKED: no probe settles 90%.\n"},
		{"STANDS:", "STANDS: the plan holds.\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApplyWS(t)
			a.planned(oneSlice)
			a.say(issue1, "jane", request)
			a.runner.Script(1, "architect", runner.Canned{Out: tc.out, Stdout: claudeResult})
			a.pass()
			got := labels(a.issue(1))
			if !slices.Contains(got, lifecycle.Blocked) || !slices.Contains(got, lifecycle.PlanAccepted) {
				t.Errorf("labels %v\n%s", got, a.stdout.String())
			}
			r := a.result("1-architect-2")
			if off := strings.Contains(r, "\nfailed: STANDS: off its stage\n"); off != (tc.name == "STANDS:") {
				t.Errorf("architect run 2:\n%s", r)
			}
			if _, ok := a.jobFile(1, "amendments/1.md"); ok {
				t.Error("an amendment written")
			}
		})
	}
}

// The amendment's post on the open pull request reopens its head, as
// the maintainer's comment there does (section 6, The amendment and The
// maintainer's word, In review): the adversary's approval from before it
// stands no more, so the next pass runs the adversary again, reading the
// amended plan, not the sympathetic reviewer on the old approval.
func TestSwarmApplyAmendmentReopensHead(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.inReview(oneSlice)
	a.runner.Script(1, "adversary", runner.Canned{Out: approve})
	a.pass() // the adversary approves
	a.say(issue1, "jane", "Amendment: claim 1's threshold is 90%, not 80%.")
	a.runner.Script(1, "architect", runner.Canned{Out: "AMENDMENT: claim 1 checks v1 at 90%.\n", Stdout: claudeResult})
	a.pass() // the amendment, posted on the pull request
	a.runner.Script(1, "adversary", runner.Canned{Out: approve})
	a.pass()
	if got := a.launchedRoles(); !reflect.DeepEqual(got, []string{"architect", "worker", "check", "adversary", "architect", "adversary"}) {
		t.Fatalf("launched %q\n%s", got, a.stdout.String())
	}
	if prompt := a.file("1-adversary-2", "io/prompt.md"); !strings.Contains(prompt, ", 1 slice, 1 amendment\n") {
		t.Errorf("adversary run 2's prompt.md:\n%s", prompt)
	}
}

// An amendment's reopening is no review round (section 6, The
// amendment; the maintainer's ruling of 2026-12-03): a head whose round
// completed before the amendment, reviewed again after it, is still in
// that round, so one round below max_rounds the pair's request for
// changes on it gives the worker its next round (T10), not the round
// limit (T11).
func TestSwarmAmendmentReopeningIsNoRound(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.edit(func(c *declare.Config) { c.MaxRounds, c.Gates.Merge = 2, true })
	a.inReview(oneSlice)
	a.runner.Script(1, "adversary", runner.Canned{Out: approve})
	a.pass()
	a.runner.Script(1, "sympathetic", runner.Canned{Out: approve})
	a.pass() // round 1 completes, approved
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{lifecycle.ReviewApproved, lifecycle.Gated}) {
		t.Fatalf("not approved: %v\n%s", got, a.stdout.String())
	}
	a.say(issue1, "jane", "Amendment: claim 1 also checks main.go's newline.")
	a.runner.Script(1, "architect", runner.Canned{Out: "AMENDMENT: claim 1 checks main.go ends in a newline.\n", Stdout: claudeResult})
	a.pass()                                        // the amendment, posted on the pull request
	a.forge.SetLabel(issue1, lifecycle.ReviewReady) // the maintainer's relabel: review the head again
	a.runner.Script(1, "adversary", runner.Canned{Out: requestChanges})
	a.pass()
	if got := a.launchedRoles(); !reflect.DeepEqual(got, []string{"architect", "worker", "check", "adversary", "sympathetic", "architect", "adversary"}) {
		t.Fatalf("launched %q\n%s", got, a.stdout.String())
	}
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{lifecycle.ChangesRequested}) {
		t.Errorf("after the amendment's review: %v, want %s (T10)\n%q", got, lifecycle.ChangesRequested, a.bodies(1))
	}
	for _, b := range a.bodies(1) {
		if strings.Contains(b, "Review round ") {
			t.Errorf("a round-limit note: %q", b)
		}
	}
}

// An amended approved head goes back to review by itself (section 5,
// T35; section 6, The amendment; the maintainer's rulings of
// 2026-12-03): with the merge gate off, a head both reviewers approved,
// its merge held by a pending check, then reopened by an amendment
// posted on its pull request, is sent to review-0-ready by the pass
// that posts it, unblocked and with no maintainer verb; its check
// succeeded, it does not merge, and reviewed again and approved by both
// (T9), it merges.
func TestSwarmApplyAmendedHeadWaitsForReview(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	head := a.approvedGateOff()
	a.forge.RequireChecks("app", "main")
	a.forge.SetStatus("app", head, "ci / test", "pending")
	a.say(issue1, "jane", "Amendment: claim 1 also checks main.go's newline.")
	a.runner.Script(1, "architect", runner.Canned{Out: "AMENDMENT: claim 1 checks main.go ends in a newline.\n", Stdout: claudeResult})
	a.pass() // the amendment, posted on the pull request, sends the head back to review
	if !slices.ContainsFunc(a.comments(forge.Ref{Repo: "app", N: 1}), func(c forge.Comment) bool {
		return strings.Contains(c.Body, "AMENDMENT: claim 1 checks main.go ends in a newline.")
	}) || a.pulls(1)[0].Merged {
		t.Fatalf("no amendment on the open pull request\n%s", a.stdout.String())
	}
	if got := labels(a.issue(1)); !a.issue(1).Open || !slices.Contains(got, lifecycle.ReviewReady) || slices.Contains(got, lifecycle.ReviewApproved) || slices.Contains(got, lifecycle.Blocked) ||
		!strings.Contains(a.stdout.String(), lifecycle.ReviewApproved+" → "+lifecycle.ReviewReady+"\n") {
		t.Fatalf("the amended head is not back in review, unblocked: %v\n%s", got, a.stdout.String())
	}
	a.forge.SetStatus("app", head, "ci / test", "success")
	a.runner.Script(1, "adversary", runner.Canned{Out: approve})
	a.runner.Script(1, "sympathetic", runner.Canned{Out: approve})
	a.pass() // the adversary approves the amended head
	if a.pulls(1)[0].Merged || strings.Contains(a.stdout.String(), "refused") {
		t.Fatalf("the amended head merged before its review, or was refused\n%s", a.stdout.String())
	}
	pr := forge.Ref{Repo: "app", N: 1}
	reviews, _ := a.forge.Reviews(pr)
	if got, _ := reconcile.ApprovedHead(reviews, a.comments(pr), "swarm-bot"); got != "" {
		t.Errorf("approved at %s with the sympathetic review from before the amendment", got)
	}
	a.pass() // the sympathetic reviewer: T9
	reviews, _ = a.forge.Reviews(pr)
	staleAdversary := slices.Delete(slices.Clone(reviews), 2, 3) // the adversary's review after the amendment left out
	if got, _ := reconcile.ApprovedHead(staleAdversary, a.comments(pr), "swarm-bot"); len(reviews) != 4 || got != "" {
		t.Errorf("approved at %q with the adversary's review from before the amendment (of %d reviews)", got, len(reviews))
	}
	a.pass()
	if got := a.launchedRoles(); !reflect.DeepEqual(got, []string{"architect", "worker", "check", "adversary", "sympathetic", "architect", "adversary", "sympathetic"}) {
		t.Fatalf("launched %q\n%s", got, a.stdout.String())
	}
	if is := a.issue(1); is.Open || !a.pulls(1)[0].Merged || a.pulls(1)[0].HeadSHA != head || !strings.Contains(a.stdout.String(), "#1 merged pull app#1 (slice 1 of 1)\n") {
		t.Errorf("not merged once reviewed again: %v\n%s", is.Labels, a.stdout.String())
	}
}

// An amendment run may re-issue the builder plan (section 7.8, The
// builder plan kept consolidated): its Task asks for one when the
// amendment changes what a slice builds, and its /job/io/builder.md
// replaces builder.md whole and cuts every declared slice's slice.md
// again, as a plan's does; an amendment run that writes none leaves
// builder.md and the slices as they were.
func TestSwarmApplyAmendmentReissuesBuilderPlan(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	plan := "## Steps\n\n1. app: change main.go to v1.\n2. app: add notes.md.\n\n## Test Plan\n\n1. main.go says v1.\n"
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{lifecycle.ProposalAccepted})
	a.runner.Script(1, "architect", runner.Canned{Out: plan, IO: builderPlan("## Slice 1\n\nPrint v1 at 80%.\n\n## Slice 2\n\nList v1.\n")})
	a.pass()
	a.forge.SetLabel(issue1, lifecycle.PlanAccepted)
	a.say(issue1, "jane", "Amendment: the threshold is 90%, not 80%.")
	reissued := "## Slice 1\n\nPrint v1 at 90%.\n\n## Slice 2\n\nList v1 and 90%.\n"
	// The amendment's own steps are no slices: the accepted plan's are cut.
	a.runner.Script(1, "architect", runner.Canned{Out: "AMENDMENT: claim 1 checks v1 at 90%.\n\n## Steps\n\n1. app: print v1 at 90%.\n", Stdout: claudeResult, IO: builderPlan(reissued)})
	a.pass()
	if got := a.launchedRoles(); !reflect.DeepEqual(got, []string{"architect", "architect"}) {
		t.Fatalf("launched %q\n%s", got, a.stdout.String())
	}
	if sys := a.file("1-architect-2", "io/system.md"); !strings.Contains(sys, `If the amendment changes what a slice builds, also write the builder plan to /job/io/builder.md again`) ||
		!strings.Contains(sys, "that file and the builder plan in /job/io/builder.md are the only things read back") {
		t.Errorf("architect run 2's system.md:\n%s", sys)
	}
	files := map[string]string{
		"builder.md":        reissued,
		"slices/1/slice.md": "1. app: change main.go to v1.\n\n## Slice 1\n\nPrint v1 at 90%.\n",
		"slices/2/slice.md": "2. app: add notes.md.\n\n## Slice 2\n\nList v1 and 90%.\n",
	}
	check := func(when string) {
		for f, want := range files {
			if got, ok := a.jobFile(1, f); !ok || got != want {
				t.Errorf("%s: %s (%v): %q", when, f, ok, got)
			}
		}
	}
	check("re-issued")
	if _, ok := a.jobFile(1, "slices/3/slice.md"); ok {
		t.Error("the amendment's step cut as slice 3")
	}
	a.say(issue1, "jane", "Amendment: name the threshold in notes.md.")
	a.runner.Script(1, "architect", runner.Canned{Out: "AMENDMENT: notes.md names 90%.\n", Stdout: claudeResult})
	a.pass()
	if _, ok := a.jobFile(1, "amendments/2.md"); !ok {
		t.Fatalf("no amendment 2\n%s", a.stdout.String())
	}
	check("not re-issued")
}

// The architect answering a member's question is offered AMENDMENT: for
// an answer that changes the plan (section 6, The amendment): its Task
// text and reminder name it, and so does its # Output block, the
// architect's output list (section 7.5).
func TestQuestionTaskOffersAmendment(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.planned(oneSlice)
	a.runner.Script(1, "worker", runner.Canned{Out: "QUESTION: Is v1 still right at 80%?\n"})
	a.pass()
	a.runner.Script(1, "architect", runner.Canned{Out: "ANSWER: yes.\n", Stdout: claudeResult})
	a.pass()
	sys := a.file("1-architect-2", "io/system.md")
	output, task, _ := strings.Cut(sys, "\n# Task\n")
	for _, want := range []string{
		`write it as "AMENDMENT: <the correction>" in place of "ANSWER:"`,                             // the text
		`or with "AMENDMENT: <the correction>" when your answer changes the plan, or with "QUESTION:`, // its reminder
	} {
		if !strings.Contains(task, want) {
			t.Errorf("the question's Task lacks %q:\n%s", want, task)
		}
	}
	if !strings.Contains(output, "`AMENDMENT: <the correction>`") {
		t.Errorf("the architect's # Output offers no AMENDMENT:\n%s", output)
	}
}
