package cmd

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/reconcile"
)

// swarmTextClause is a By role line's swarm-text clause (decision 205).
var swarmTextClause = regexp.MustCompile(`; swarm text median persona [0-9]+, prompt-part [0-9]+, repository-notes [0-9]+ bytes`)

// without205 is a scorecard's output less what decision 205 added, for
// the tests written before it: By role's swarm-text clauses
// (swarmTextClause) and the Surface section, its header and its indented
// lines; the rest exactly as printed.
func without205(stdout string) string {
	var kept []string
	skipping := false
	for _, l := range strings.SplitAfter(swarmTextClause.ReplaceAllString(stdout, ""), "\n") {
		switch {
		case strings.HasPrefix(l, "Surface, "):
			skipping = true
			continue
		case skipping && strings.HasPrefix(l, "  "):
			continue
		}
		skipping = false
		kept = append(kept, l)
	}
	return strings.Join(kept, "")
}

// sectionOf is the indented lines of the scorecard's section whose
// header starts with head, "" when there is none.
func surfaceSectionOf(stdout, head string) string {
	_, after, ok := strings.Cut(stdout, "\n"+head)
	if !ok {
		return ""
	}
	var lines []string
	for _, l := range strings.SplitAfter(after, "\n")[1:] {
		if !strings.HasPrefix(l, "  ") {
			break
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "")
}

// The claim (section 11, The scorecard, By role; decision 205): a role's
// line reads the median bytes of the swarm's own text its measured runs
// read, the persona, the prompt parts and the repositories' notes, a run
// whose input held no such block counted at 0; a role with no measured
// run reads none, as its sizes say.
func TestScorecardSwarmTextByRole(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.setNow("2026-11-06T10:00:00Z")
	a.runResult("1-worker-1", "context system 5000\ncontext prompt 600\ncontext head 50\ncontext persona 400\ncontext prompt-part 200\ncontext repository-notes 1000\ncontext task 900\noutcome posted\ncollected\n", "")
	a.runResult("1-worker-2", "context system 7000\ncontext prompt 400\ncontext head 50\ncontext persona 400\ncontext repository-notes 3000\ncontext task 900\noutcome posted\ncollected\n", "")
	// 1-worker-3's result predates the lines: a run, not measured.
	a.runResult("1-worker-3", "outcome posted\ncollected\n", "")
	a.appendCSV(runRow("2026-11-06T10:10:00Z", "1-worker-1", "worker", "posted", "") +
		runRow("2026-11-06T10:20:00Z", "1-worker-2", "worker", "posted", "") +
		runRow("2026-11-06T10:30:00Z", "1-worker-3", "worker", "posted", ""))
	a.setNow("2026-11-06T12:00:00Z")
	if err := a.scorecard(); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	want := "  architect, —: runs 1; input — tokens a run, — per merge (1 run without usage); system.md and prompt.md unmeasured; calls uncounted\n" +
		"  worker, —: runs 3; input — tokens a run, — per merge (3 runs without usage); system.md median 6000 bytes, prompt.md median 500 bytes (2 of 3 runs measured); " +
		"swarm text median persona 400, prompt-part 100, repository-notes 2000 bytes; calls uncounted\n"
	if got := surfaceSectionOf(a.stdout.String(), "By role, "); got != want {
		t.Errorf("By role:\n%s\nwant:\n%s", got, want)
	}
	if got := without205(a.stdout.String()); strings.Contains(got, "swarm text") || strings.Contains(got, "Surface, ") {
		t.Errorf("without205 left decision 205's text:\n%s", got)
	}
}

// The claim (section 11, The scorecard, Surface; decision 205): the
// window's intervention rows are counted by the verb that made them, and
// every verb that records one and made none in the window is listed, in
// the verbs' order; a row before --since counts for none.
func TestScorecardVerbsUnused(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.appendCSV(swarmIntervention("2026-11-06T09:30:00Z", 1, "resume") +
		swarmIntervention("2026-11-06T10:00:00Z", 2, "unblock") +
		swarmIntervention("2026-11-06T10:05:00Z", 3, "merge") +
		swarmIntervention("2026-11-06T10:10:00Z", 4, "unblock"))
	a.setNow("2026-11-06T12:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T09:45:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	// Every verb that records one, less the two with a row in the window.
	none := slices.DeleteFunc(reconcile.RecordedVerbs(), func(v string) bool { return v == "unblock" || v == "merge" })
	want := "  verbs recorded with --type: unblock 2, merge 1; none recorded: " + strings.Join(none, ", ") + "\n"
	if got := surfaceSectionOf(a.stdout.String(), "Surface, "); !strings.HasPrefix(got, want) {
		t.Errorf("Surface:\n%s\nwant to start:\n%s", got, want)
	}
	if !strings.Contains(a.stdout.String(), "\nSurface, since 2026-11-06T09:45:00Z:\n") {
		t.Errorf("no Surface heading naming the window:\n%s", a.stdout.String())
	}
}

// The claim (section 11, The scorecard, Surface; decision 205): the
// roles swarm.json declares are read against every role built, the QA
// among them, in the roles' order.
func TestScorecardRolesDeclared(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.setNow("2026-11-06T12:00:00Z")
	if err := a.scorecard(); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	want := "  roles declared: owner, architect, worker, adversary, sympathetic; built, not declared: qa\n"
	if got := surfaceSectionOf(a.stdout.String(), "Surface, "); !strings.Contains(got, want) {
		t.Errorf("Surface:\n%s\nwant it to hold:\n%s", got, want)
	}
	a.edit(func(c *declare.Config) { c.Personas[declare.QARole] = c.Personas[declare.OwnerRole] })
	if err := a.scorecard(); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	want = "  roles declared: owner, architect, worker, adversary, sympathetic, qa; built, not declared: none\n"
	if got := surfaceSectionOf(a.stdout.String(), "Surface, "); !strings.Contains(got, want) {
		t.Errorf("QA declared, Surface:\n%s\nwant it to hold:\n%s", got, want)
	}
}

// The claim (section 11, The scorecard, Surface; decision 205): the
// window's issues, each opened in the window or with a record in it, are
// read for the swarm's labels they carry as they stand, issues per
// label, and every label of the eighteen none carries is listed in their
// order; an issue opened before the window with no record in it, and a
// label not the swarm's, count for none.
func TestScorecardLabelsUnused(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.setNow("2026-11-06T09:10:00Z")
	a.forge.CreateIssue("Before", "before", []string{lifecycle.Blocked, lifecycle.ProposalPosted}) // #1: no record in the window
	a.forge.CreateIssue("Ran", "ran", []string{lifecycle.PlanAccepted, lifecycle.Blocked})         // #2: a run in the window
	a.setNow("2026-11-06T10:00:00Z")
	a.forge.AddLabels("bug")
	if _, err := a.forge.CreateIssue("New", "new", []string{lifecycle.PlanAccepted, "bug"}); err != nil { // #3: opened in the window
		t.Fatal(err)
	}
	a.appendCSV(runRow("2026-11-06T10:30:00Z", "2-worker-1", "worker", "posted", ""))
	a.setNow("2026-11-06T12:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T09:45:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	var unused []string
	for _, l := range lifecycle.Labels {
		if l != lifecycle.PlanAccepted && l != lifecycle.Blocked {
			unused = append(unused, l)
		}
	}
	want := "  labels on the 2 issues of the window, as they stand: " + lifecycle.PlanAccepted + " 2, " + lifecycle.Blocked + " 1; on none: " + strings.Join(unused, ", ") + "\n"
	if got := surfaceSectionOf(a.stdout.String(), "Surface, "); !strings.HasSuffix(got, want) {
		t.Errorf("Surface:\n%s\nwant to end:\n%s", got, want)
	}
}
