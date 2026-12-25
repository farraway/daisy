package reconcile

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/brief"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/state"
	"daisy/internal/testenv"
)

var t0 = time.Date(2026, 11, 6, 15, 0, 0, 0, time.UTC)

// clock is an Ops whose clock starts at t0 and moves a minute per read,
// so the Fake's entries are ordered.
func clock() ops.Ops {
	n := 0
	return &ops.Fake{NowFn: func() time.Time { n++; return t0.Add(time.Duration(n) * time.Minute) }}
}

func cfg() declare.Config {
	return declare.Config{
		Forge: declare.Forge{Kind: "gitea", API: "https://forge.example.net/api/v1", Repo: "acme/app", CommitEmail: "swarm@example.net"},
		Repos: []declare.Repo{
			{Name: "app", Repo: "acme/app", Check: []string{"make", "check"}, Image: "daisy-member-app:2", Protected: []string{".gitea/", "AGENTS.md"}},
			{Name: "lib", Repo: "acme/lib", Check: []string{}, Image: "daisy-member:1", Protected: []string{}},
		},
		Base: "main", MaxRounds: 5, Timeout: "45m", Resources: declare.Paths("docs/"), Trusted: []string{"jane", "swarm-bot"},
		Gates: declare.Gates{Triage: true, Plan: true, Merge: true},
	}
}

// fixture is the Fake with issue 1, opened by the owner's run 2 toward a
// brief, a trusted comment carrying a heading and an untrusted one.
func fixture() (*forge.Fake, forge.Ref) {
	f := forge.NewFake(clock(), "acme/app", []string{"app", "lib"}, forge.Account{Login: "swarm-bot"})
	f.AddLabels(lifecycle.Labels...)
	n, _ := f.CreateIssue("Drift check", "<!-- daisy-swarm role=owner run=2 -->\n**owner:**\n\nBrief: docs/briefs/b.md — M0\n\n# Why\n\nIt drifts.", []string{"swarm:proposal-accepted"})
	at := forge.Ref{Repo: "app", N: n}
	f.Say(at, "jane", "Yes.\n## Scope\nsmall")
	f.Say(at, "mallory", "evil")
	return f, at
}

func job[R ~string](f *forge.Fake, n int, role R, label string) *Launch {
	is, _ := f.Issue(n)
	pulls, _ := f.Pulls(n, []string{"swarm-bot"})
	j := &Launch{Job: &Job{Cfg: cfg(), Host: "forge.example.net", SwarmLogin: "swarm-bot", N: n, Label: label, Time: t0, Issue: is, Pulls: pulls},
		K: 1, Role: declare.Role(role), Persona: "# " + string(role) + "\n\nYou do it.\n\n```\n# not a heading\n```\n",
		Resources: []Listed{{Mount: "/job/resources/app/docs"}}}
	// The accepted plan as its collection would have written plan.md
	// (readPlan): the thread's, none of these fixtures' cut.
	if e, _, ok := j.Plan(); ok {
		j.planText, j.planned = swarmText(e.Body), true
	}
	return j
}

// The architect's two files on ready, byte for byte (section 7.3 and 7.4):
// the persona's headings shifted and its fence left alone; the Daisy-plan
// Task with the repository prefix and each repository's protected paths;
// one Clone line per repository; Opened by owner without the marker
// lines; the trusted comment's heading shifted under its entry; the
// untrusted one's content omitted.
func TestRenderArchitectReady(t *testing.T) {
	f, at := fixture()
	sys, prompt := Render(job(f, at.N, "architect", "swarm:proposal-accepted"))
	if sys != wantArchitectSystem {
		t.Errorf("system.md:\n%s", sys)
	}
	if prompt != wantArchitectPrompt {
		t.Errorf("prompt.md:\n%s", prompt)
	}
}

// wantCauseSentence ends the closing paragraph (section 7.4).
const wantCauseSentence = "Write one line `Cause: <word>` under any line beginning `BLOCKED:` or `QUESTION:` that you write, even one this text calls the only line, the word naming why you stopped: " +
	"`plan` (the plan, or the issue where there is none, is wrong, unclear or cannot be followed), `prerequisite` (work the job depends on is not merged), " +
	"`main-red` (the base branch is broken: its check fails without your change), `environment` (a tool, the image, a service or the network the run needs fails or is missing), " +
	"`forge-fact` (a fact on the forge you need cannot be read), `kept-work` (work Daisy was to keep or give you is missing: a plan cut short, a kept commit not given back), " +
	"`ruling` (only the maintainer's ruling settles it), `scope` (whether you may change what the plan or the job leaves out), or `capacity` (a provider's limit, quota or credit stopped the work)."

var wantArchitectSystem = `# Persona

## architect

You do it.

` + "```" + `
# not a heading
` + "```" + `

# Output

` + Output("architect") + `

# Resources

Mounted read-only:

- /job/resources/app/docs

<!-- daisy-swarm system: acme/app#1 architect run 1, 2026-11-06T15:00:00Z -->

# Task

Write the plan for issue #1 as a Daisy plan, under these "## " headings in this order: "## Research" (what exists: the files and seams the job touches, what connects to what, and what the change affects, each line naming a path under /job/work), "## Goal", "## Non-goals", "## Constraints", "## Steps" (the slices: a numbered list, "1. " and so on, one item per pull request in the order they are built, each beginning with the name of the repository it changes and a colon ("1. <name>: "), one of app, lib, then the files it changes and the new or changed types and signatures, its claim, and the test that proves the claim, its lines after the first indented so that under "## Steps" only a slice begins a line with a number and a dot; one item when the job is one pull request; a slice that moves a pin to another slice's change comes after that slice), "## Risks", "## Test Plan" (the plan's acceptance: numbered claims, each with the check that proves it and where its test lives), "## Decisions" (each design decision the resources do not record, with its alternative), "## Deferred" and "## Open Questions". When a slice touches more than one component, add a Mermaid diagram of it (a flowchart or a sequence diagram) in a fenced "mermaid" block under that step.

` + planLines + `

` + dependsSentence + `

` + wantBuilderSentence + ` The maintainer reads "## Research" first, then the plan, before any code is written. A worker sees only its slice's repository: quote in the plan any text the worker must copy from another repository, since a plan that says to copy it from there cannot be followed. These paths are protected: app: .gitea/, AGENTS.md, compose.test.yaml; lib: compose.test.yaml. No change to them is pushed; the maintainer makes it. Leave such a change out and say so.

Write your output to /job/io/out.md; that file and the builder plan in /job/io/builder.md are the only things read back, and nothing you write elsewhere outside /job survives. If you cannot do this without an answer from the maintainer, write ` + "`" + `BLOCKED: <your question>` + "`" + ` as the first line of /job/io/out.md instead. ` + wantCauseSentence + `

Write your output to /job/io/out.md, not in your final message.
`

// wantBuilderSentence follows the plan's text in each architect Task text
// that asks for a plan (section 7.4).
const wantBuilderSentence = `Then write the builder plan to /job/io/builder.md, a document of its own, not posted: the plan consolidated for whoever builds it, one section "## Slice <s>" per slice under "## Steps", in their order, each holding all a builder needs for that slice (its files, types and signatures, claim and test, its tests' probes and its "Unsupported:" line, and what of the research, constraints and decisions bears on it), with the Test Plan claims it meets, quoted with their numbers, and the "## " heading of any other section of the plan it relies on, so that it reads without the plan. Daisy gives each worker its slice's step and section. Write it whole each time you write the plan.`

const wantArchitectPrompt = `<!-- daisy-swarm prompt: acme/app#1 architect run 1, 2026-11-06T15:00:00Z -->

# Repository

- Issues: acme/app on forge.example.net
- Clone /job/work/app: acme/app, branch main, base main, check make check
- Clone /job/work/lib: acme/lib, branch main, base main, no check declared
- Job workspace (read-only): /job/memory

# Issue #1: Drift check

Opened by owner, run 2, at 2026-11-06T15:01:00Z. Labels: swarm:proposal-accepted.

Brief: docs/briefs/b.md — M0

## Why

It drifts.

# Job

- Workspace: /job/memory, read-only, kept by Daisy; the forge holds its texts for people, cut when long
- Plan: none: there is no plan.
- Branches: /job/io/branches.md, 0 other open swarm branches

# Thread

## jane at 2026-11-06T15:02:00Z

Yes.
#### Scope
small

## mallory at 2026-11-06T15:03:00Z (not trusted; content omitted)
`

// has reports each part missing from text, and each forbidden one in it.
func has(t *testing.T, what, text string, parts []string, forbidden ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("%s lacks %q:\n%s", what, p, text)
		}
	}
	for _, p := range forbidden {
		if strings.Contains(text, p) {
			t.Errorf("%s holds %q:\n%s", what, p, text)
		}
	}
}

const archPlan = "## Research\n\n- /work/app/x.go\n\n## Steps\n\n1. lib: the library.\n2. app: the pin.\n\n```mermaid\n1. app: not a slice\n```\n\n## Test Plan\n\n1. it works.\n"

// planned is the fixture with the architect's plan accepted, slice 1 open
// in lib on head aaa, reviewed once by both, a line comment by jane, and
// the check of the worker run that pushed it under state.
func planned(t *testing.T) (*forge.Fake, forge.Ref, forge.Ref, state.Dir) {
	f, at := fixture()
	f.Comment(at, marker("architect", 1)+archPlan)
	f.Say(at, "jane", "Go ahead.")
	m, err := f.CreatePull("lib", "swarm/1-1", "main", "#1 slice 1: Drift check", marker("worker", 1)+"Did it.\n\nRefs acme/app#1")
	if err != nil {
		t.Fatal(err)
	}
	pr := forge.Ref{Repo: "lib", N: m}
	f.Push(pr, "aaa")
	f.Review(pr, forge.Commented, marker("adversary", 1)+"VERDICT: request-changes\n[blocking] x.go:1 wrong")
	f.Review(pr, forge.Commented, marker("sympathetic", 1)+"VERDICT: approve\nfine")
	f.SayOnLine(pr, "jane", "x.go", 3, "why?")
	state := state.Dir(t.TempDir())
	run := state.Run("1-worker-1")
	os.MkdirAll(run, 0o755)
	os.WriteFile(filepath.Join(run, "result"), []byte("pushed aaa\ncheck exited 2 2026-11-06T15:00:00Z\n"), 0o644)
	var out []string
	for i := 1; i <= 25; i++ {
		out = append(out, "line "+itoa(i))
	}
	os.WriteFile(filepath.Join(run, "check.out"), []byte(strings.Join(out, "\n")+"\n"), 0o644)
	return f, at, pr, state
}

func thread(f *forge.Fake, pr forge.Ref) *PullThread {
	cs, _ := f.PullComments(pr)
	rs, _ := f.Reviews(pr)
	ls, _ := f.ReviewComments(pr)
	return &PullThread{cs, rs, ls}
}

// The architect on planning while its slice is open (after T11): the
// revise text with the open-slice sentence, naming the head's branch in
// the repository's clone; the pull request, its thread,
// the check's last 20 lines and the earlier pull requests in its prompt.
func TestRenderArchitectOpenSlice(t *testing.T) {
	f, at, pr, state := planned(t)
	j := job(f, at.N, "architect", "swarm:plan-0-posted")
	j.Pull = thread(f, pr)
	runs, _ := Runs(ops.Real().FS(), state)
	j.Check = CheckSection(ops.Real().FS(), runs, 1, "aaa", []string{"make", "check"}, "45m")
	sys, prompt := Render(j)
	has(t, "system.md", sys, []string{`Revise your plan for issue #1 in answer to the latest comment.`,
		"a diagram where a slice touches more than one component.\n\n" + planLines + "\n\n" + dependsSentence + "\n\n" + wantBuilderSentence + ` A worker sees only`,
		`that file and the builder plan in /job/io/builder.md are the only things read back`,
		`Pull request lib#1, slice 1, is open: it reached the review limit, or the maintainer returned the issue to you, and its reviews under "# Pull request" are the input. Its head is the branch swarm/1-1 in /job/work/lib, beside main: "git diff main...swarm/1-1" there is the change they judged. Revise the plan`})
	has(t, "prompt.md", prompt, []string{"# Earlier pull requests\n\nNone.\n\n# Pull request lib#1: #1 slice 1: Drift check\n\nBranch swarm/1-1 into main; head aaa.\n\nDid it.\n\nRefs acme/app#1\n\n## Thread\n\n",
		"### adversary, run 1, at 2026-11-06T15:07:00Z, on aaa: request-changes\n\n[blocking] x.go:1 wrong\n\n### sympathetic, run 1, at 2026-11-06T15:08:00Z, on aaa: approve\n\n### jane at 2026-11-06T15:09:00Z, on x.go:3 at aaa\n\nwhy?",
		"# Check\n\nmake check on aaa: exit 2\n\n    line 6\n", "    line 25\n"},
		"line 5\n", "<!-- daisy-swarm role=worker", "VERDICT:", "## Earlier rounds")
}

// The architect on planning without a plan while its slice is open (the
// fast lane's pull request at the review limit, T11, section 7.3): the
// plan's Task text, not the revision's, with the open-slice sentence and
// the pull request in its prompt.
func TestRenderArchitectOpenSliceWithoutAPlan(t *testing.T) {
	f, at := fixture()
	m, err := f.CreatePull("lib", "swarm/1-1", "main", "#1 slice 1: Drift check", marker("worker", 1)+"Did it.\n\nRefs acme/app#1")
	if err != nil {
		t.Fatal(err)
	}
	pr := forge.Ref{Repo: "lib", N: m}
	f.Push(pr, "aaa")
	f.Review(pr, forge.Commented, marker("adversary", 1)+"VERDICT: request-changes\n[blocking] x.go:1 wrong")
	j := job(f, at.N, "architect", "swarm:plan-0-posted")
	j.Pull, j.Check = thread(f, pr), "No check result for this head."
	sys, prompt := Render(j)
	has(t, "system.md", sys, []string{`Write the plan for issue #1 as a Daisy plan, under these "## " headings in this order: `,
		`Pull request lib#1, slice 1, is open: it reached the review limit, or the maintainer returned the issue to you, and its reviews under "# Pull request" are the input. Its head is the branch swarm/1-1 in /job/work/lib, beside main`},
		"Revise your plan")
	has(t, "prompt.md", prompt, []string{"# Pull request lib#1: #1 slice 1: Drift check\n\nBranch swarm/1-1 into main; head aaa.\n", "[blocking] x.go:1 wrong", "# Check\n\nNo check result for this head."})
}

// The worker on planned, slice 2 after slice 1 merged: its repository from
// the plan, the pin sentence, Not established, the protected paths, the
// plan's pointer in # Job and not its body, the Direction since it, slice
// 1 under Earlier with its merge commit, no pull request yet.
func TestRenderWorkerNextSlice(t *testing.T) {
	f, at, pr, _ := planned(t)
	if err := f.Merge(pr, "aaa"); err != nil {
		t.Fatal(err)
	}
	pulls, _ := f.Pulls(1, []string{"swarm-bot"})
	j := job(f, at.N, "worker", "swarm:plan-1-accepted")
	sys, prompt := Render(j)
	has(t, "system.md", sys, []string{
		`Implement slice 2 of the accepted plan for issue #1 (it declares 2) in acme/app, on the branch checked out in /job/work/app (swarm/1-2).`,
		`Commit with git; do not push.`, `Run "make check" before you finish and quote its last result.`,
		`End what you write with a line "Not established:"`,
		`write "BLOCKED: slice <i> is not merged".`, `These paths are protected: .gitea/, AGENTS.md, compose.test.yaml.`, mergeBase})
	has(t, "prompt.md", prompt, []string{"- Clone /job/work/app: acme/app, branch swarm/1-2, base main, check make check\n",
		"\n- Plan: /job/memory/plan.md, architect run 1, 143 bytes, 2 slices\n",
		"# Direction\n\n## jane at 2026-11-06T15:05:00Z\n\nGo ahead.\n\n# Earlier pull requests\n\n- lib#1 swarm/1-1 merged " + pulls[0].MergeSHA + ": #1 slice 1: Drift check\n"},
		"# Pull request", "# Check", "Yes.", "# Plan", "#### Research", "```mermaid")
}

// The fast lane: no plan, the issue body and the comments are the job.
func TestRenderWorkerFastLane(t *testing.T) {
	f, at := fixture()
	j := job(f, at.N, "worker", "swarm:plan-1-accepted")
	j.Cfg.Gates.Merge = false
	sys, prompt := Render(j)
	has(t, "system.md", sys, []string{`There is no plan: the issue body and the maintainer's comments under Direction are the job of issue #1.`,
		mergeBase + ` Commit with git`},
		"slice <i>")
	has(t, "prompt.md", prompt, []string{"\n- Plan: none: there is no plan.\n", "# Direction\n\n## jane at", "- Clone /job/work/app: acme/app, branch swarm/1-1,"}, "# Plan")
}

// The worker's own check (section 3, repos[].worker_check; decision
// 199): declared, the check sentence names it, and only it, in place of
// check, the gates sentence still naming check, the argv Daisy runs on
// the pushed head; absent, or the same argv as check, system.md is byte
// for byte check's. Declared with no check, the sentence names it and
// the forge's gates sentence follows, with no "No check command".
func TestRenderWorkerOwnCheck(t *testing.T) {
	f, at := fixture()
	render := func(check, own []string) string {
		j := job(f, at.N, "worker", "swarm:plan-1-accepted")
		j.Cfg.Repos[0].Check, j.Cfg.Repos[0].WorkerCheck = check, own
		sys, _ := Render(j)
		return sys
	}
	mk := []string{"make", "check"}
	unset := render(mk, nil)
	const daisys = `Daisy runs "make check" on the head you push`
	has(t, "unset", unset, []string{`Run "make check" before you finish and quote its last result.`, daisys})
	if same := render(mk, mk); same != unset {
		t.Errorf("worker_check the same as check changed system.md:\n%s", same)
	}
	own := render(mk, []string{"make", "check", "test-quick"})
	want := strings.Replace(unset, `Run "make check" before`, `Run "make check test-quick" before`, 1)
	if own != want {
		t.Errorf("with worker_check, system.md:\n%s\nwant:\n%s", own, want)
	}
	has(t, "worker_check", own, []string{daisys}, `Run "make check" before`)
	alone := render([]string{}, []string{"make", "lint"})
	has(t, "worker_check alone", alone, []string{
		`Run "make lint" before you finish and quote its last result.`,
		"The forge's required checks run before the merge: they are Daisy's gates"},
		"No check command is declared", "Daisy runs \"")
}

// deltaTask is a delta review's text (section 7.4) for round r of
// lib#1, slice 1 of issue #1, since prev, the previous round's findings
// at findings, with what blocks (section 7.11); the verdict is the
// role's # Output and the Task's last line
// (TestRenderReviewerOutputContractFirst).
func deltaTask(r int, prev, findings string) string {
	return `This is round ` + itoa(r) + ` of pull request lib#1, slice 1 of issue #1: review what changed since ` + prev + `, the head you last reviewed. ` +
		`The change to review is "git diff --name-only -z main...HEAD | xargs -0 -r git diff ` + prev + `..HEAD --" in /job/work/lib, a throwaway clone you may build and test in; nothing you change there is kept, and what a merge of main brought in is not this pull request's change. ` +
		`The whole change, "git diff main...HEAD", is there to read where the revision needs it; reviewing it again is not the task. ` +
		`First, for each blocking finding of the previous round, ` + findings + `, and of your review of ` + prev + `, say whether it is closed, or answered with a reason you accept. ` +
		`Then review what changed: check each claim of the plan's Test Plan the revision bears on against it and the check's result, and the worker's "Not established:" lists against what the revision claims.` + "\n\n" +
		blockingList("1", defaultBoundaries) + "\n\n" + convergence("1")
}

// Each reviewer's delta starts from its own last review (section 7.4;
// decision 163's order): with the sympathetic reviewer's last review on
// aaa and the adversary's on bbb, which it alone sent back, each reviews
// the change since its own head on ccc, and both are sent to the
// slice's latest round's file in the job's workspace.
func TestRenderDeltaFromEachReviewersOwnHead(t *testing.T) {
	f, at, pr, _ := planned(t)
	f.Push(pr, "bbb")
	f.Review(pr, forge.Commented, marker("adversary", 2)+"VERDICT: request-changes\n[blocking] y.go:2 still wrong")
	f.Push(pr, "ccc")
	pulls, _ := f.Pulls(1, []string{"swarm-bot"})
	for role, prev := range map[string]string{"adversary": "bbb", "sympathetic": "aaa"} {
		j := job(f, at.N, role, "swarm:review-1-in-progress")
		j.Pulls, j.Pull, j.Check = pulls, thread(f, pr), "No check result for this head."
		j.mem.slice, j.mem.lastRound = 1, 2
		sys, _ := Render(j)
		want := deltaTask(3, prev, "/job/memory/slices/1/rounds/2.md")
		if role == "sympathetic" { // it reads its clone and runs nothing
			want = strings.Replace(want, " you may build and test in", "", 1)
		}
		has(t, role+"'s system.md", sys, []string{want}, `The change is "git diff main...HEAD"`)
	}
}

// The adversary on round 2, a delta review (section 7.4): the other
// reviewer's review of the head left out, its own of the previous head
// in; its Task the previous round's findings and the change since the
// head it last reviewed, not the whole change; the named-test sentence.
func TestRenderAdversaryRoundTwo(t *testing.T) {
	f, at, pr, _ := planned(t)
	f.Push(pr, "bbb")
	f.Review(pr, forge.Commented, marker("sympathetic", 2)+"VERDICT: approve\nstill fine")
	pulls, _ := f.Pulls(1, []string{"swarm-bot"})
	j := job(f, at.N, "adversary", "swarm:review-0-ready")
	j.Pulls, j.Pull, j.Check = pulls, thread(f, pr), "No check result for this head."
	sys, prompt := Render(j)
	has(t, "system.md", sys, []string{deltaTask(2, "aaa", `under "# Pull request"`),
		`For each test that slice 1's item under the plan's Steps names`},
		"These paths are protected", `The change is "git diff main...HEAD"`, "This is round 2. First say")
	has(t, "prompt.md", prompt, []string{"- Clone /job/work/lib: acme/lib, branch swarm/1-1, base main, no check declared", "on aaa: request-changes", "# Check\n\nNo check result for this head."},
		"still fine", "# Direction")
}

// A head the worker answered without a commit (NO CHANGE:) is reviewed
// again: round 2 on the same head, its Task text telling the reviewer to
// judge the answer against its previous review of that head and to raise
// nothing new; the worker's Task text names the form.
func TestRenderAdversaryNoChange(t *testing.T) {
	f, at, pr, _ := planned(t)
	f.Comment(pr, marker("worker", 2)+"NO CHANGE: x.go:1 is right; the plan says so.\n\nNot established: none")
	pulls, _ := f.Pulls(1, []string{"swarm-bot"})
	j := job(f, at.N, "adversary", "swarm:review-0-ready")
	j.Pulls, j.Pull = pulls, thread(f, pr)
	sys, _ := Render(j)
	has(t, "system.md", sys, []string{`This is round 2, on the head you reviewed before (aaa): the worker answered in the thread with "NO CHANGE:" and no commit. First say, for each blocking finding of your previous review, whether the answer resolves it with a reason you accept; raise no new blocking finding, since the code has not changed.`},
		"This is round 2. First say")
	w := job(f, at.N, "worker", "swarm:review-3-changes-requested")
	w.Pulls, w.Pull = pulls, thread(f, pr)
	sys, _ = Render(w)
	has(t, "worker system.md", sys, []string{`The newest entries of pull request lib#1's thread need an answer: the blocking findings of its latest reviews, the maintainer's comments and, when the forge found the approved head not mergeable, Daisy's direction to merge main, or, when checks failed on it, Daisy's note naming them.`,
		`If none needs a change to the code, make no commit and write "NO CHANGE: <why>" as the first line of your output, then your answer point by point: the reviewers judge it against the unchanged head.`})
}

// The maintainer's comment on a head both reviewed, with no answer of
// the worker's (section 6, The maintainer's word): round 2 on the same
// head, its Task text naming the comment, not a NO CHANGE: answer, and
// leaving new blocking findings open to what the comment shows.
func TestRenderAdversaryMaintainerComment(t *testing.T) {
	f, at, pr, _ := planned(t)
	f.Say(pr, "jane", "Adversary: x.go:1 is right; the plan says so.")
	pulls, _ := f.Pulls(1, []string{"swarm-bot"})
	j := job(f, at.N, "adversary", "swarm:review-0-ready")
	j.Pulls, j.Pull = pulls, thread(f, pr)
	sys, _ := Render(j)
	has(t, "system.md", sys, []string{`This is round 2, on the head you reviewed before (aaa): the maintainer commented in the thread, with no commit since. First answer the maintainer's comment; then say, for each blocking finding of your previous review, whether it still stands in its light, and raise a new blocking finding only where the comment shows one.`},
		`"NO CHANGE:" and no commit`, "This is round 2. First say")
}

// filler is an entry's prose: about 1.8kB, the size of a real review's
// or report's reasoning, never a finding.
var filler = strings.Repeat("The run explains what it read and why at length. ", 36)

// reviewed is the planned fixture's issue with n rounds on its pull
// request: on head c<r>, the adversary's review with two blocking
// findings, the sympathetic's with one, each with a non-blocking one and
// its reasoning, then the worker's report <r+1> on head c<r+1>; jane's
// comment and line comment after round 1. The description is report 1.
func reviewed(t *testing.T, n int) (*forge.Fake, forge.Ref, forge.Ref) {
	f, at := fixture()
	f.Comment(at, marker("architect", 1)+archPlan)
	m, err := f.CreatePull("lib", "swarm/1-1", "main", "#1 slice 1: Drift check", marker("worker", 1)+"Report 1.\n\n"+filler+"\n\nRefs acme/app#1")
	if err != nil {
		t.Fatal(err)
	}
	pr := forge.Ref{Repo: "lib", N: m}
	f.Push(pr, "c1")
	for r := 1; r <= n; r++ {
		f.Review(pr, forge.Commented, marker("adversary", r)+"VERDICT: request-changes\n[blocking] a.go:"+itoa(r)+" finding A"+itoa(r)+"\n[blocking] b.go:"+itoa(r)+" finding B"+itoa(r)+"\n[non-blocking] c.go:1 a nit\n\n"+filler)
		f.Review(pr, forge.Commented, marker("sympathetic", r)+"VERDICT: request-changes\n[blocking] s.go:"+itoa(r)+" finding S"+itoa(r)+"\n[non-blocking] c.go:2 a nit\n\n"+filler)
		if r == 1 {
			f.Say(pr, "jane", "Keep the API as it is.")
			f.SayOnLine(pr, "jane", "a.go", 7, "Not here.")
		}
		f.Push(pr, "c"+itoa(r+1))
		f.Comment(pr, marker("worker", r+1)+"Report "+itoa(r+1)+".\n\n"+filler)
	}
	return f, at, pr
}

// jobOn is the role's job on the reviewed fixture.
func jobOn[R ~string](f *forge.Fake, at forge.Ref, pr forge.Ref, role R, label string) *Launch {
	pulls, _ := f.Pulls(at.N, []string{"swarm-bot"})
	j := job(f, at.N, role, label)
	j.Pulls, j.Pull, j.Check = pulls, thread(f, pr), "No check result for this head."
	return j
}

// fullThread is the length of every entry's text in the pull request's
// thread: what a prompt carrying the whole thread would hold.
func fullThread(l *Launch) int {
	n := 0
	cur, _ := l.current()
	for _, e := range l.pullEntries(cur) {
		n += len(e.Body)
	}
	return n
}

// The review prompt on round 7 (sections 7.3 and 7.8): no plan, no
// description and no report of the worker's, which # Job points to; the
// previous round's blocking findings without the reviews' bodies, every
// earlier round as one line, and the maintainer's comment and line
// comment in full; under a quarter of the thread it summarises.
func TestRenderReviewCompact(t *testing.T) {
	f, at, pr := reviewed(t, 6)
	j := jobOn(f, at, pr, "adversary", "swarm:review-0-ready")
	sys, prompt := Render(j)
	has(t, "system.md", sys, []string{deltaTask(7, "c6", `under "# Pull request"`)})
	has(t, "prompt.md", prompt, []string{
		"Branch swarm/1-1 into main; head c7.\n\n## Earlier rounds\n",
		"## Earlier rounds\n\n- round on c1: 3 blocking, revised in c2\n- round on c2: 3 blocking, revised in c3\n- round on c3: 3 blocking, revised in c4\n- round on c4: 3 blocking, revised in c5\n- round on c5: 3 blocking, revised in c6\n\n## Thread\n\n### jane at ",
		"\n\nKeep the API as it is.\n\n### jane at ", ", on a.go:7 at c1\n\nNot here.\n\n### adversary, run 6, at ",
		", on c6: request-changes\n\n[blocking] a.go:6 finding A6\n[blocking] b.go:6 finding B6\n\n### sympathetic, run 6, at ",
		", on c6: request-changes\n\n[blocking] s.go:6 finding S6\n\n# Check\n"},
		"Report", "# Plan", "finding A5", "[non-blocking]", "VERDICT:", "round on c6:", filler)
	if full := fullThread(j); len(prompt)*4 >= full {
		t.Errorf("prompt.md is %d bytes, not under a quarter of the thread's %d", len(prompt), full)
	} else {
		t.Logf("round 7: prompt.md %d bytes, the thread %d", len(prompt), full)
	}
}

// A review prompt's length stops growing with the rounds: from round 5
// to 7 it grows by the two round lines, while the thread grows by four
// reviews and two reports.
func TestRenderReviewStopsGrowing(t *testing.T) {
	var sizes, threads []int
	for r := 5; r <= 7; r++ {
		f, at, pr := reviewed(t, r-1)
		j := jobOn(f, at, pr, "sympathetic", "swarm:review-1-in-progress")
		_, prompt := Render(j)
		sizes, threads = append(sizes, len(prompt)), append(threads, fullThread(j))
	}
	t.Logf("rounds 5, 6, 7: prompt.md %v bytes, the thread %v", sizes, threads)
	if d := sizes[2] - sizes[0]; d < 0 || d > 2*len("- round on c5: 3 blocking, revised in c6\n") {
		t.Errorf("prompt.md grew by %d bytes from round 5 to 7: %v", d, sizes)
	}
	if d := threads[2] - threads[0]; d < 4*len(filler) {
		t.Errorf("the fixture's thread grew by %d bytes only: %v", d, threads)
	}
}

// The worker's revision prompt: the latest round's reviews as their
// headings and blocking findings, whole in the job's workspace, the rest
// as lines, the maintainer's entries, and no report of its own, which
// # Job points to (section 7.8, The prompt).
func TestRenderWorkerRevisionCompact(t *testing.T) {
	f, at, pr := reviewed(t, 3)
	f.Review(pr, forge.Commented, marker("adversary", 4)+"VERDICT: request-changes\n[blocking] a.go:4 finding A4\n\nWhy A4.")
	f.Review(pr, forge.Commented, marker("sympathetic", 4)+"VERDICT: approve\n[non-blocking] c.go:9 later\n\nWhy not.")
	j := jobOn(f, at, pr, "worker", "swarm:review-3-changes-requested")
	_, prompt := Render(j)
	has(t, "prompt.md", prompt, []string{
		"## Earlier rounds\n\n- round on c1: 3 blocking, revised in c2\n- round on c2: 3 blocking, revised in c3\n- round on c3: 3 blocking, revised in c4\n\n## Thread\n\n### jane at ",
		"\n\nKeep the API as it is.\n\n", "\n\nNot here.\n\n### adversary, run 4, at ",
		", on c4: request-changes\n\n[blocking] a.go:4 finding A4\n\n### sympathetic, run 4, at ",
		", on c4: approve\n\n# Check"},
		"Report", "finding A3", "### adversary, run 3", "Why A4.", "VERDICT:", "[non-blocking]")
}

// The architect's revision prompt keeps every round's blocking findings
// (it reworks the plan from them) but not the reviews' bodies, and has
// no round lines.
func TestRenderArchitectKeepsEveryFinding(t *testing.T) {
	f, at, pr := reviewed(t, 5)
	j := jobOn(f, at, pr, "architect", "swarm:plan-0-posted")
	_, prompt := Render(j)
	var findings []string
	for r := 1; r <= 5; r++ {
		findings = append(findings, ", on c"+itoa(r)+": request-changes\n\n[blocking] a.go:"+itoa(r)+" finding A"+itoa(r)+"\n[blocking] b.go:"+itoa(r)+" finding B"+itoa(r)+"\n\n### sympathetic, run "+itoa(r)+", at ")
	}
	has(t, "prompt.md", prompt, append(findings, "\n\nKeep the API as it is.\n\n", "\n\nReport 6.\n\n"),
		"## Earlier rounds", "[non-blocking]", "VERDICT:", "Report 5.", "The run explains what it read and why at length. ###")
	if strings.Count(prompt, filler) != 2 { // the description and the newest report
		t.Errorf("prompt.md holds %d bodies:\n%s", strings.Count(prompt, filler), prompt)
	}
}

// An answer without a commit ends its round as a line says, and the
// previous round on the same head shows both reviewers' findings: the
// other reviewer's review of the head before the answer is the previous
// round's, not this one's. The worker's answers are # Job's Report.
func TestRenderRoundLinesAnswer(t *testing.T) {
	f, at, pr, _ := planned(t)
	f.Comment(pr, marker("worker", 2)+"NO CHANGE: x.go:1 is right.\n\nNot established: none")
	j := jobOn(f, at, pr, "sympathetic", "swarm:review-0-ready")
	_, prompt := Render(j)
	has(t, "prompt.md", prompt, []string{"## Thread\n\n### adversary, run 1, at 2026-11-06T15:07:00Z, on aaa: request-changes\n\n[blocking] x.go:1 wrong\n\n### sympathetic, run 1, at 2026-11-06T15:08:00Z, on aaa: approve\n\n### jane at 2026-11-06T15:09:00Z, on x.go:3 at aaa\n\nwhy?\n\n# Check"},
		"## Earlier rounds", "NO CHANGE:")
	f.Review(pr, forge.Commented, marker("adversary", 2)+"VERDICT: request-changes\n[blocking] x.go:1 still wrong")
	f.Review(pr, forge.Commented, marker("sympathetic", 2)+"VERDICT: approve\nfine")
	f.Push(pr, "bbb")
	f.Comment(pr, marker("worker", 3)+"Fixed x.go:1.")
	j = jobOn(f, at, pr, "adversary", "swarm:review-0-ready")
	_, prompt = Render(j)
	has(t, "prompt.md", prompt, []string{"## Earlier rounds\n\n- round on aaa: 1 blocking, answered without a commit\n\n## Thread\n\n### jane at 2026-11-06T15:09:00Z, on x.go:3 at aaa\n\nwhy?\n\n### adversary, run 2, at 2026-11-06T15:11:00Z, on aaa: request-changes\n\n[blocking] x.go:1 still wrong\n\n### sympathetic, run 2, at 2026-11-06T15:12:00Z, on aaa: approve\n\n# Check"},
		"NO CHANGE:", "x.go:1 wrong", "Fixed x.go:1.")
}

// The owner on a proposed issue without a counted comment, and the batch
// over a resources tree: the active brief in, a done one and a file
// without Status left out; None. for each empty list.
func TestRenderOwner(t *testing.T) {
	f := forge.NewFake(clock(), "acme/app", []string{"app", "lib"}, forge.Account{Login: "swarm-bot"})
	f.AddLabels(lifecycle.Labels...)
	n, _ := f.CreateIssue("Idea", "Do it.", []string{"swarm:proposal-posted"})
	f.Say(forge.Ref{Repo: "app", N: n}, "mallory", "hi")
	j := job(f, n, "owner", "swarm:proposal-posted")
	j.Cfg.Gates.Triage = false
	sys, prompt := Render(j)
	has(t, "system.md", sys, []string{`Issue #1 has no comment yet: say whether its body is a job the swarm can do and is worth doing next, and what is unclear in it. Then restate the whole job as it now stands: the architect plans from your answer.`})
	has(t, "prompt.md", prompt, []string{"Opened by swarm-bot at "})
	// The protected list the default owner prompt says the Task names
	// (section 4): each repository's, as the batch's text names them.
	has(t, "system.md", sys, []string{`the architect plans from your answer. The protected paths are app: .gitea/, AGENTS.md, compose.test.yaml; lib: compose.test.yaml.`})

	var briefs []brief.Brief
	for _, name := range []string{"docs/briefs/a.md", "docs/briefs/b.md"} {
		text := map[string]string{"docs/briefs/a.md": "# A\nStatus: active\nFirst.\n\n## M1\n\nDo.\n", "docs/briefs/b.md": "Status: done\n"}[name]
		b, _ := brief.Read(name, "swarm-app/"+name, []byte(text))
		briefs = append(briefs, b)
	}
	b := job(f, 0, "owner", "")
	b.Batch = &Batch{Briefs: briefs, Propose: 3}
	sys, prompt = Render(b)
	has(t, "batch system.md", sys, []string{`Propose up to 3 new jobs for acme/app, most important first, toward the first milestone`,
		// The title's limit (section 7.5), which Daisy's reading enforces.
		`Start each with a line "## <title>", its title 1 to 200 characters, then a line "Brief: <path> — <milestone>"`})
	has(t, "batch prompt.md", prompt, []string{"# Briefs\n\n## docs/briefs/a.md (Status: active; mounted at /job/resources/swarm-app/docs/briefs/a.md)\n\n### A\nStatus: active\nFirst.\n\n#### M1\n",
		"# Open swarm issues\n\nNone.\n\n# Follow-ups\n\nNone.\n\n# Recently closed\n\nNone.\n"}, "b.md", "notes.md", "# Issue", "# Thread")
}

// copyQuote is the architect's sentence when more than one repository is
// declared (section 7.4): the worker sees one.
const copyQuote = `A worker sees only its slice's repository: quote in the plan any text the worker must copy from another repository, since a plan that says to copy it from there cannot be followed.`

// The architect is told to quote what the worker must copy from another
// repository, writing a plan and revising one, while more than one
// repository is declared; with one, it is not.
func TestRenderArchitectQuotes(t *testing.T) {
	f, at := fixture()
	sys, _ := Render(job(f, at.N, "architect", "swarm:proposal-accepted"))
	has(t, "system.md", sys, []string{"before any code is written. " + copyQuote + " These paths are protected"})
	f.Comment(at, marker("architect", 1)+archPlan)
	f.Say(at, "jane", "Smaller.")
	sys, _ = Render(job(f, at.N, "architect", "swarm:plan-0-posted"))
	has(t, "revise system.md", sys, []string{"Revise your plan for issue #1", copyQuote})
	j := job(f, at.N, "architect", "swarm:plan-0-posted")
	j.Cfg.Repos = j.Cfg.Repos[:1]
	sys, _ = Render(j)
	has(t, "one repository's system.md", sys, nil, "A worker sees only")
}

// issueRevisions is the fixture's issue with the owner's triage, then
// n plans by the architect, each about 1.8kB, with jane's comment after
// each; the plans before the newest are superseded.
func issueRevisions(n int) (*forge.Fake, forge.Ref) {
	f, at := fixture()
	f.Comment(at, marker("owner", 3)+"The job, restated.")
	for r := 1; r <= n; r++ {
		f.Comment(at, marker("architect", r)+"## Research\n\nPlan "+itoa(r)+".\n\n"+filler+"\n\n## Steps\n\n1. app: it.\n")
		f.Say(at, "jane", "Answer "+itoa(r)+".")
	}
	return f, at
}

// The architect's revision prompt (sections 7.3 and 7.8): the newest
// plan, the accepted one, its heading and pointer; the owner's newest
// entry whole, each earlier plan its heading alone, every comment not the
// swarm's whole.
func TestRenderIssueThreadCompact(t *testing.T) {
	f, at := issueRevisions(3)
	_, prompt := Render(job(f, at.N, "architect", "swarm:plan-0-posted"))
	has(t, "prompt.md", prompt, []string{
		"# Thread\n\n## jane at 2026-11-06T15:02:00Z\n\nYes.\n#### Scope\nsmall\n\n## mallory at 2026-11-06T15:03:00Z (not trusted; content omitted)\n\n## owner, run 3, at 2026-11-06T15:04:00Z\n\nThe job, restated.\n\n",
		"## architect, run 1, at 2026-11-06T15:05:00Z (superseded by run 3; content omitted)\n\n## jane at 2026-11-06T15:06:00Z\n\nAnswer 1.\n\n## architect, run 2, at 2026-11-06T15:07:00Z (superseded by run 3; content omitted)\n\n## jane at 2026-11-06T15:08:00Z\n\nAnswer 2.\n\n## architect, run 3, at 2026-11-06T15:09:00Z (the accepted plan: whole in /job/memory/plan.md)\n\n## jane at 2026-11-06T15:10:00Z\n\nAnswer 3.\n"},
		"Plan 1.", "Plan 2.", "Plan 3.")
	if c := strings.Count(prompt, filler); c != 0 {
		t.Errorf("prompt.md holds %d plan bodies:\n%s", c, prompt)
	}
	o := job(f, at.N, "owner", "swarm:proposal-posted")
	_, prompt = Render(o)
	has(t, "owner prompt.md", prompt, []string{"The job, restated.", "(superseded by run 3; content omitted)", "(the accepted plan: whole in /job/memory/plan.md)"}, "Plan 2.", "Plan 3.")
}

// The thread stops growing with the plan's revisions: from the fifth plan
// to the seventh it grows by the superseded plans' headings and the
// maintainer's answers, not by the plans.
func TestRenderIssueThreadStopsGrowing(t *testing.T) {
	var sizes []int
	for r := 5; r <= 7; r++ {
		f, at := issueRevisions(r)
		_, prompt := Render(job(f, at.N, "architect", "swarm:plan-0-posted"))
		sizes = append(sizes, len(prompt))
	}
	t.Logf("plans 5, 6, 7: prompt.md %v bytes", sizes)
	per := len("## architect, run 5, at 2026-11-06T15:13:00Z (superseded by run 7; content omitted)\n\n## jane at 2026-11-06T15:14:00Z\n\nAnswer 5.\n\n")
	if d := sizes[2] - sizes[0]; d < 0 || d > 2*per {
		t.Errorf("prompt.md grew by %d bytes from the fifth plan to the seventh: %v", d, sizes)
	}
}

// The accepted plan keeps its pointer when the architect's newest entry
// is a BLOCKED: question: the plan is what the revision revises.
func TestRenderIssueThreadKeepsPlan(t *testing.T) {
	f, at := issueRevisions(2)
	f.Comment(at, marker("architect", 3)+"BLOCKED: which API?")
	_, prompt := Render(job(f, at.N, "architect", "swarm:plan-0-posted"))
	has(t, "prompt.md", prompt, []string{"## architect, run 1, at 2026-11-06T15:05:00Z (superseded by run 3; content omitted)", "## architect, run 2, at 2026-11-06T15:07:00Z (the accepted plan: whole in /job/memory/plan.md)", "BLOCKED: which API?"}, "Plan 1.", "Plan 2.")
}

// The reconciler's notes in # Thread (section 7.3): the newest whole, an
// older one its heading alone, as for the swarm's other roles.
func TestRenderIssueThreadNewestNote(t *testing.T) {
	f, at := fixture()
	f.Comment(at, marker("reconciler", 1)+"architect run 1 is blocked (at swarm:proposal-accepted). Answer, then remove swarm:blocked to resume.")
	f.Say(at, "jane", "Use the corpus.")
	f.Comment(at, marker("reconciler", 2)+"architect run 2 failed: no output (at swarm:proposal-accepted). Remove swarm:blocked to resume.")
	_, prompt := Render(job(f, at.N, "architect", "swarm:proposal-accepted"))
	has(t, "prompt.md", prompt, []string{"\n\n## reconciler, run 1, at 2026-11-06T15:04:00Z (superseded by run 2; content omitted)\n\n## jane at 2026-11-06T15:05:00Z\n\nUse the corpus.\n\n" +
		"## reconciler, run 2, at 2026-11-06T15:06:00Z\n\narchitect run 2 failed: no output (at swarm:proposal-accepted). Remove swarm:blocked to resume.\n"},
		"is blocked (at")
}

// mergeBase is the worker's first instruction in every Task text, the
// merge gate on or off (section 7.4).
const mergeBase = `Before anything else, run "git merge --no-edit main"; if it conflicts, resolve each conflict, keeping what both sides meant, and commit the merge, or, if you cannot, write "BLOCKED: main conflicts in <files>" instead, naming the conflicting files.`

// Every worker run merges base first, whatever its stage and the merge
// gate: a slice with a plan, the fast lane, and an answer to the reviews.
func TestRenderWorkerMergesBase(t *testing.T) {
	for _, gate := range []bool{true, false} {
		f, at, pr, _ := planned(t)
		fast, fastAt := fixture()
		pulls, _ := f.Pulls(1, []string{"swarm-bot"})
		answer := job(f, at.N, "worker", "swarm:review-3-changes-requested")
		answer.Pulls, answer.Pull = pulls, thread(f, pr)
		for name, j := range map[string]*Launch{
			"slice":     job(f, at.N, "worker", "swarm:plan-1-accepted"),
			"fast lane": job(fast, fastAt.N, "worker", "swarm:plan-1-accepted"),
			"answer":    answer,
		} {
			j.Cfg.Gates.Merge = gate
			sys, _ := Render(j)
			has(t, fmt.Sprintf("%s, merge gate %v", name, gate), sys, []string{mergeBase})
		}
	}
}

// The worker answering a pull request sent back because checks failed
// on its approved head (T26): its Task text names Daisy's note among the
// entries to answer (section 7.4), as it names the direction to merge.
func TestRenderWorkerChecksFailed(t *testing.T) {
	f, at, pr, _ := planned(t)
	p, _ := f.Pulls(1, []string{"swarm-bot"})
	f.Comment(pr, marker("reconciler", 1)+checksFailed("acme", at.N, p[0], "aaa", []forge.Check{{Context: "ci/test", State: "failure"}}))
	j := job(f, at.N, "worker", "swarm:review-3-changes-requested")
	j.Pulls, j.Pull = p, thread(f, pr)
	sys, prompt := Render(j)
	has(t, "system.md", sys, []string{`Daisy's direction to merge main, or, when checks failed on it, Daisy's note naming them. Address each on the branch`})
	has(t, "prompt.md", prompt, []string{"The checks on pull request [acme/lib#1]"})
}

// The worker's first slice of a plan: no pin sentence; lib, protecting
// nothing of its own, protects its test services file.
func TestRenderWorkerFirstSlice(t *testing.T) {
	f, at := fixture()
	f.Comment(at, marker("architect", 1)+archPlan)
	sys, prompt := Render(job(f, at.N, "worker", "swarm:plan-1-accepted"))
	has(t, "system.md", sys, []string{"Implement slice 1 of the accepted plan for issue #1 (it declares 2) in acme/lib", "These paths are protected: compose.test.yaml."}, "slice <i>")
	has(t, "prompt.md", prompt, []string{"- Clone /job/work/lib: acme/lib, branch swarm/1-1, base main, no check declared"})
}

// Praxis and the testing skill, as the launch read them from the
// installed root, are the architect's and the worker's system.md only
// (section 7.3): after the persona and before the repository notes and
// # Task, praxis whole and the skill without its frontmatter, each
// shifted under its heading; the owner's, the adversary's and the
// sympathetic's carry neither.
func TestRenderPraxisAndTesting(t *testing.T) {
	f, at := fixture()
	const firstRule = "1. **Read before inventing.**"
	for _, c := range []struct {
		role, label string
		reads       bool
	}{
		{"owner", "swarm:proposal-posted", false},
		{"architect", "swarm:proposal-accepted", true},
		{"worker", "swarm:plan-1-accepted", true},
		{"adversary", "swarm:review-0-ready", false},
		{"sympathetic", "swarm:review-0-ready", false},
	} {
		j := job(f, at.N, c.role, c.label)
		j.Praxis = "## Trigger\n\nRead it.\n\n## Rules\n\n" + firstRule + " Understand what exists.\n"
		j.Testing = "---\nname: testing\ndescription: Testing as falsification.\n---\n\nA test is an instrument.\n\n## Rules\n\n1. One claim.\n"
		j.Repos = []RepoNote{{Name: "app", Text: "# App\n\nNotes.\n"}}
		sys, _ := Render(j)
		if !c.reads {
			has(t, c.role+"'s system.md", sys, []string{"\n# Repository notes: app\n"}, firstRule, "# Praxis", "# Testing", "A test is an instrument.")
			continue
		}
		has(t, c.role+"'s system.md", sys, []string{"\n\n# Praxis\n\n### Trigger\n\nRead it.\n\n### Rules\n\n" + firstRule + " Understand what exists.\n\n# Testing\n\nA test is an instrument.\n\n### Rules\n\n1. One claim.\n\n# Repository notes: app\n\n## App\n\nNotes.\n"},
			"name: testing", "description: Testing as falsification.")
		if task, praxis := strings.Index(sys, "\n# Task\n"), strings.Index(sys, "\n# Praxis\n"); praxis < 0 || task < praxis {
			t.Errorf("%s's # Praxis is not before # Task:\n%s", c.role, sys)
		}
	}
	// A praxis or a testing skill that is empty, or whitespace alone, is
	// no section of the system.md of either role that reads them.
	for _, c := range []struct{ role, label string }{{"architect", "swarm:proposal-accepted"}, {"worker", "swarm:plan-1-accepted"}} {
		for _, blank := range []string{"", " \n\t\n  "} {
			j := job(f, at.N, c.role, c.label)
			j.Praxis, j.Testing = blank, blank
			sys, _ := Render(j)
			has(t, fmt.Sprintf("%s's system.md with praxis and testing %q", c.role, blank), sys, nil, "# Praxis", "# Testing")
		}
	}
}

// system.md's # Resources (section 7.3), the last block every run of
// the role shares, before the run's header and # Task, for every role:
// a line per resource in swarm.json's order, its mount, its index page
// when it has one and its note, or None. when none is declared;
// prompt.md names no resource.
func TestRenderResources(t *testing.T) {
	f, at := fixture()
	listed := []Listed{
		{Mount: "/job/resources/app/docs", Index: "/job/resources/app/docs/README.md", Note: "the swarm's docs; reviewers review against the practice pages under practices/"},
		{Mount: "/job/resources/lib/docs/adr", Note: "the ADRs, which are rulings"},
		{Mount: "/job/resources/toupee/src"},
	}
	const want = "\n\n# Resources\n\nMounted read-only:\n\n" +
		"- /job/resources/app/docs (index: /job/resources/app/docs/README.md) — the swarm's docs; reviewers review against the practice pages under practices/\n" +
		"- /job/resources/lib/docs/adr — the ADRs, which are rulings\n" +
		"- /job/resources/toupee/src\n"
	for _, c := range []struct{ role, label string }{
		{"owner", "swarm:proposal-posted"}, {"architect", "swarm:proposal-accepted"}, {"worker", "swarm:plan-1-accepted"},
		{"adversary", "swarm:review-0-ready"}, {"sympathetic", "swarm:review-0-ready"},
	} {
		j := job(f, at.N, c.role, c.label)
		j.Resources = listed
		j.Repos = []RepoNote{{Name: "app", Text: "# App\n\nNotes.\n"}}
		sys, prompt := Render(j)
		if !strings.Contains(sys, "\n\n## App\n\nNotes."+want+"\n<!-- daisy-swarm system: ") {
			t.Errorf("%s's system.md does not end its shared blocks with # Resources:\n%s", c.role, sys)
		}
		has(t, c.role+"'s prompt.md", prompt, nil, "/job/resources", "Resources")
		j.Resources = nil
		if sys, _ := Render(j); !strings.Contains(sys, "\n\n# Resources\n\nNone.\n\n<!-- daisy-swarm system: ") {
			t.Errorf("%s's system.md without resources:\n%s", c.role, sys)
		}
	}
}

// The empty-field check reads Daisy's own lines only (section 7.1, step
// 2): a quoted body's `- Clone ` or `- Issues:` bullet, or a fenced
// `# Issue` line, is no field of the prompt.
func TestEmptyField(t *testing.T) {
	head := "# Repository\n\n- Issues: acme/app on forge.example.net\n- Clone /job/work/app: acme/app, branch main, base main, no check declared\n\n"
	for _, c := range []struct {
		prompt string
		empty  bool
	}{
		{head + "# Issue #1: Drift\n\n- Clone the repo first.\n- Issues: none\n\n```sh\n# Issue tracker\n# Pull request\n```\n", false},
		{head + "# Issue #1: \n", true},
		{"# Repository\n\n- Issues: acme/app on \n", true},
		{"# Repository\n\n- Clone /job/work/app: acme/app, branch , base main, x\n", true},
		{head + "# Issue #1: Drift\n\n# Pull request app#2: \n", true},
		{head + "# Issue #1: Drift\n\n~~~\n```\n# Issue x\n~~~\n# Issue #1: \n", true},
		{head + "# Issue #1: Drift\n\n" + Shift("a pasted log, its fence left open:\n```\n# Pull request x", 1) + "\n\n# Pull request app#2: \n", true},
	} {
		if got := emptyField(c.prompt); got != c.empty {
			t.Errorf("emptyField = %v, want %v:\n%s", got, c.empty, c.prompt)
		}
	}
}

// outputsAt is a scratch <state> holding run's out.md, as the collection
// left it, for each run of runs, and the Outputs reading it.
func outputsAt(t *testing.T, runs map[string]string) runOutputs {
	state := state.Dir(t.TempDir())
	for run, out := range runs {
		io := filepath.Join(state.Run(run), "io")
		os.MkdirAll(io, 0o755)
		os.WriteFile(filepath.Join(io, "out.md"), []byte(out), 0o644)
	}
	return runOutputs{FS: ops.Real().FS(), State: state}
}

// A run's output can be given whole when its out.md is a regular file and
// the run did not fail for a secret in its output (never posted): a link,
// a missing file and a name not a run's are not given, and a file that
// cannot be read is an error (section 7.3). A swarm entry's text a prompt
// shows, with no file in the job's texts/ (a job not yet built), is read
// whole (shownText, Job.text) only when it ends, cut, in the note naming
// its own run on the issue, and that run's output can be given;
// otherwise it is shown as posted: a note naming another run, or the
// same run on another issue, a run whose output cannot be given, a text
// with no note, a note of Daisy's, and a Job with no Outputs (sections
// 7.5 and 7.8).
func TestOutputs(t *testing.T) {
	o := outputsAt(t, map[string]string{"1-architect-1": "the plan\n", "1-architect-9": "another plan\n", "1-adversary-1": "token\n"})
	fs := ops.Real().FS()
	fs.WriteFile(filepath.Join(string(o.State), "runs", "1-adversary-1", "result"), []byte("failed: secret in output: out.md\n"), 0o644)
	os.MkdirAll(filepath.Join(string(o.State), "runs", "1-owner-1", "io"), 0o755)
	os.Symlink(filepath.Join(string(o.State), "runs", "1-architect-1", "io", "out.md"), filepath.Join(o.State.Run("1-owner-1"), "io", "out.md"))
	os.MkdirAll(filepath.Join(string(o.State), "runs", "1-worker-1", "io"), 0o755)
	for run, want := range map[string]string{"1-architect-1": "the plan\n", "1-worker-1": "", "1-adversary-1": "", "1-owner-1": "", "1-owner-2": "", "../runs/1-architect-1": ""} {
		if got, ok, err := o.Text(run); got != want || ok != (want != "") || err != nil {
			t.Errorf("Text(%q) = %q, %v, %v", run, got, ok, err)
		}
	}

	note := func(run string) string { return "\n[truncated by Daisy; the whole output is in runs/" + run + "]" }
	arch := Mark{Role: "architect", Run: 1}
	for _, c := range []struct {
		n      int
		author string
		m      Mark
		text   string
		o      runOutputs
		want   string
	}{
		{1, "swarm-bot", arch, "the pl" + note("1-architect-1"), o, "the plan\n"},
		{1, "swarm-bot", arch, "the pl" + note("1-architect-1") + "\n\n**Check:** ok", o, "the plan\n"},
		{1, "swarm-bot", arch, "the pl" + note("1-architect-9"), o, ""},
		{2, "swarm-bot", arch, "the pl" + note("1-architect-1"), o, ""},
		{1, "swarm-bot", Mark{Role: "adversary", Run: 1}, "tok" + note("1-adversary-1"), o, ""},
		{1, "swarm-bot", Mark{Role: "owner", Run: 1}, "the pl" + note("1-owner-1"), o, ""},
		{1, "swarm-bot", Mark{Role: "worker", Run: 1}, "v1" + note("1-worker-1"), o, ""},
		{1, "swarm-bot", arch, "the pl", o, ""},
		{1, "swarm-bot", Mark{Role: "architect", Run: 1, Kind: "gate"}, "the pl" + note("1-architect-1"), o, ""},
		{1, "swarm-bot", arch, "the pl" + note("1-architect-1"), runOutputs{}, ""},
	} {
		j := &Launch{Job: &Job{SwarmLogin: "swarm-bot", N: c.n, Outputs: c.o}}
		if want, got := cmp.Or(c.want, c.text), j.shownText(c.m, c.text); got != want || j.TextErr() != nil {
			t.Errorf("#%d %s %+v %q: %q, %v; want %q", c.n, c.author, c.m, c.text, got, j.TextErr(), want)
		}
	}

	// An out.md that cannot be read is the error, never taken for the
	// text as posted.
	t.Run("unreadable", func(t *testing.T) {
		testenv.SkipAsRoot(t)
		os.Chmod(filepath.Join(string(o.State), "runs", "1-architect-1", "io", "out.md"), 0o000)
		j := &Launch{Job: &Job{SwarmLogin: "swarm-bot", N: 1, Outputs: o}}
		if j.shownText(arch, "the pl"+note("1-architect-1")); j.TextErr() == nil || !strings.Contains(j.TextErr().Error(), "output 1-architect-1: ") {
			t.Errorf("an unreadable out.md: %v", j.TextErr())
		}
	})
}

// Daisy reads a review's blocking findings from its text whole: a review
// cut on the forge whose run's output can be given is counted in its
// round's line, and listed as the previous round's findings, with the
// finding past the cut; with no Outputs, from the text as posted
// (section 7.3).
func TestRenderCutReviewFindingsWhole(t *testing.T) {
	note := func(run string) string { return "\n[truncated by Daisy; the whole output is in runs/" + run + "]" }
	review := func(r string) string {
		return "VERDICT: request-changes\n[blocking] a.go:" + r + " finding A" + r + "\n"
	}
	f, at := fixture()
	f.Comment(at, marker("architect", 1)+archPlan)
	m, _ := f.CreatePull("lib", "swarm/1-1", "main", "#1 slice 1: Drift check", marker("worker", 1)+"Report 1.\n\nRefs acme/app#1")
	pr := forge.Ref{Repo: "lib", N: m}
	whole := map[string]string{}
	for r := 1; r <= 2; r++ {
		f.Push(pr, "c"+itoa(r))
		f.Review(pr, forge.Commented, marker("adversary", r)+review(itoa(r))+note("1-adversary-"+itoa(r)))
		f.Review(pr, forge.Commented, marker("sympathetic", r)+"VERDICT: approve\n")
		f.Comment(pr, marker("worker", r+1)+"Report "+itoa(r+1)+".")
		whole["1-adversary-"+itoa(r)] = review(itoa(r)) + "\n" + filler + "\n[blocking] z.go:" + itoa(r) + " past the cut\n"
	}
	f.Push(pr, "c3")
	j := jobOn(f, at, pr, "adversary", "swarm:review-0-ready")
	j.Outputs = outputsAt(t, whole)
	_, prompt := Render(j)
	has(t, "prompt.md", prompt, []string{"- round on c1: 2 blocking, revised in c2\n",
		", on c2: request-changes\n\n[blocking] a.go:2 finding A2\n[blocking] z.go:2 past the cut\n\n"}, "truncated")
	j.Outputs = runOutputs{}
	_, prompt = Render(j)
	has(t, "prompt.md", prompt, []string{"- round on c1: 1 blocking, revised in c2\n",
		", on c2: request-changes\n\n[blocking] a.go:2 finding A2\n\n"}, "z.go")
}

// skillBody cuts a skill's frontmatter (section 7.3): written with LF or
// CRLF, closed by a `---` line or by `---` ending the text; a text with
// none is kept whole.
func TestSkillBody(t *testing.T) {
	for _, c := range []struct{ name, text, want string }{
		{"LF", "---\nname: testing\n---\n\nA test.\n", "A test.\n"},
		{"CRLF", "---\r\nname: testing\r\n---\r\n\r\nA test.\r\n", "A test.\n"},
		{"closed at the end", "---\nname: testing\n---", ""},
		{"closed at the end, CRLF", "---\r\nname: testing\r\n---", ""},
		{"none", "# Testing\n\nA test.\n", "# Testing\n\nA test.\n"},
		{"never closed", "---\nname: testing\n", "---\nname: testing\n"},
	} {
		if got := skillBody(c.text); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// The round r > 1 Task text's diff, run as written in a reviewer's clone
// (section 7.4): after the worker merged base, it shows the worker's
// change since the previous head, a file whose name holds a space among
// it, and leaves out what the merge brought in, a file the branch does
// not change and one base added; when the branch no longer changes any
// file, it shows nothing, never the whole range.
func TestRoundDiffLeavesOutABaseMerge(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	o := ops.Real()
	dir := t.TempDir()
	run := func(name string, args ...string) string {
		t.Helper()
		out, errb, err := o.Exec(dir, name, args...)
		if err != nil {
			t.Fatalf("%s %v: %v %s", name, args, err, errb)
		}
		return string(out)
	}
	commit := func(files map[string]string, msg string) {
		for f, text := range files {
			os.WriteFile(filepath.Join(dir, f), []byte(text), 0o644)
		}
		run("git", "add", "-A")
		run("git", "-c", "user.name=T", "-c", "user.email=t@example.net", "commit", "-q", "-m", msg)
	}
	run("git", "init", "-q", "-b", "main")
	commit(map[string]string{"a.go": "a1\n", "x.go": "x1\n"}, "base")
	run("git", "checkout", "-q", "-b", "swarm/1-1")
	commit(map[string]string{"a.go": "a2\n"}, "slice")
	run("git", "branch", "aaa") // the previous head the fixture's reviews name
	run("git", "checkout", "-q", "main")
	commit(map[string]string{"x.go": "x2\n", "y.go": "y\n"}, "another slice merged")
	run("git", "checkout", "-q", "swarm/1-1")
	run("git", "-c", "user.name=T", "-c", "user.email=t@example.net", "merge", "-q", "--no-edit", "main")
	commit(map[string]string{"a.go": "a3\n", "s p.go": "s\n"}, "the revision")

	f, at, pr, _ := planned(t)
	f.Push(pr, "bbb")
	f.Review(pr, forge.Commented, marker("sympathetic", 2)+"VERDICT: approve")
	pulls, _ := f.Pulls(1, []string{"swarm-bot"})
	j := job(f, at.N, "adversary", "swarm:review-0-ready")
	j.Pulls, j.Pull = pulls, thread(f, pr)
	sys, _ := Render(j)
	m := regexp.MustCompile(`The change to review is "([^"]+)"`).FindStringSubmatch(sys)
	if m == nil {
		t.Fatalf("no diff in the round 2 Task:\n%s", sys)
	}
	diff := run("sh", "-c", m[1])
	if !strings.Contains(diff, "-a2\n+a3\n") || !strings.Contains(diff, "+++ b/s p.go") || strings.Contains(diff, "x.go") || strings.Contains(diff, "y.go") {
		t.Errorf("%s:\n%s", m[1], diff)
	}
	run("git", "rm", "-q", "s p.go")
	commit(map[string]string{"a.go": "a1\n"}, "the change undone")
	if diff := run("sh", "-c", m[1]); diff != "" {
		t.Errorf("%s with no file changed:\n%s", m[1], diff)
	}
}
