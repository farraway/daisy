package reconcile

import (
	"daisy/internal/swarm/declare"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"daisy/internal/swarm/fence"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
)

// block is one `# ` block of a rendered system.md: its heading line and
// the text under it, up to the next.
type sysBlock struct{ heading, text string }

// blocksOf is system.md's `# ` blocks in order, a heading in a fenced
// block not being one.
func blocksOf(sys string) []sysBlock {
	var out []sysBlock
	fenced := false
	for _, l := range strings.Split(sys, "\n") {
		if strings.HasPrefix(l, "```") {
			fenced = !fenced
		}
		if !fenced && strings.HasPrefix(l, "# ") {
			out = append(out, sysBlock{heading: l})
			continue
		}
		if len(out) > 0 {
			out[len(out)-1].text += l + "\n"
		}
	}
	return out
}

// headings is the blocks' heading lines.
func headings(bs []sysBlock) []string {
	var hs []string
	for _, b := range bs {
		hs = append(hs, b.heading)
	}
	return hs
}

// lastLine is text's last non-empty line.
func lastLine(text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	return lines[len(lines)-1]
}

// reviewerRuns is each reviewer's system.md on lib#1, slice 1 of
// issue 1, in round 1 (no review yet) and in round 2, a delta review
// (a review of aaa, the head now bbb).
func reviewerRuns(t *testing.T) map[string]string {
	t.Helper()
	runs := map[string]string{}
	for _, role := range []string{"adversary", "sympathetic"} {
		f, at := fixture()
		f.Comment(at, marker("architect", 1)+archPlan)
		m, err := f.CreatePull("lib", "swarm/1-1", "main", "#1 slice 1: Drift check", marker("worker", 1)+"Did it.\n\nRefs acme/app#1")
		if err != nil {
			t.Fatal(err)
		}
		pr := forge.Ref{Repo: "lib", N: m}
		f.Push(pr, "aaa")
		render := func() string {
			pulls, _ := f.Pulls(1, []string{"swarm-bot"})
			j := job(f, at.N, role, "swarm:review-0-ready")
			j.Pulls, j.Pull, j.Check = pulls, thread(f, pr), "No check result for this head."
			sys, _ := Render(j)
			return sys
		}
		runs[role+", round 1"] = render()
		f.Review(pr, forge.Commented, marker(declare.Role(role), 1)+"VERDICT: request-changes\n[blocking] x.go:1 wrong")
		f.Push(pr, "bbb")
		runs[role+", round 2"] = render()
	}
	return runs
}

// The verdict fix's claim (sections 7.3 and 7.4, decision 167 as
// amended): a reviewer's system.md, in round 1 and in a delta round
// alike, holds its output contract as the first `# ` block after
// `# Persona`, `# Output`, with the literal verdict lines and a finding
// line, and its Task ends with the line restating the verdict line, the
// Task stating the verdict nowhere else.
func TestRenderReviewerOutputContractFirst(t *testing.T) {
	const reminder = `Write your output to /job/io/out.md, not in your final message. Begin your output with the line "VERDICT: approve" or "VERDICT: request-changes".`
	runs := reviewerRuns(t)
	if !strings.Contains(runs["adversary, round 2"], "This is round 2 of pull request lib#1") {
		t.Fatalf("round 2 is no delta review:\n%s", runs["adversary, round 2"])
	}
	for name, sys := range runs {
		bs := blocksOf(sys)
		if len(bs) < 3 || bs[0].heading != "# Persona" || bs[1].heading != "# Output" {
			t.Errorf("%s: the blocks are %q, want # Persona, # Output first", name, headings(bs))
			continue
		}
		out := bs[1].text
		lines := strings.Split(out, "\n")
		for _, l := range []string{"VERDICT: approve", "VERDICT: request-changes"} {
			if !slices.Contains(lines, l) {
				t.Errorf("%s: # Output has no line %q alone:\n%s", name, l, out)
			}
		}
		if !slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "[blocking] ") }) ||
			!slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, "[non-blocking] ") }) {
			t.Errorf("%s: # Output has no finding line in its template:\n%s", name, out)
		}
		has(t, name+"'s # Output", out, []string{"Request changes only for a blocking finding"})
		task := bs[len(bs)-1]
		if task.heading != "# Task" || !strings.HasPrefix(lastLine(task.text), reminder+" ") {
			t.Errorf("%s: the last block %q ends %q, want # Task whose last line begins %q", name, task.heading, lastLine(task.text), reminder)
		}
		if n := strings.Count(task.text, "VERDICT: approve"); n != 1 {
			t.Errorf("%s: the Task states the verdict %d times, want once, in its last line:\n%s", name, n, task.text)
		}
	}
	if runs["adversary, round 1"] == "" || blocksOf(runs["adversary, round 1"])[1] != blocksOf(runs["adversary, round 2"])[1] {
		t.Errorf("the adversary's # Output differs between its rounds")
	}
}

// A reviewer's account of a claim outside its slice is a line of its own
// (section 7.5; decision 172): both reviewers' # Output says so and
// names the range on one line that the check reads as no claim's line,
// and the line it names, `[checked] claims 6-18: …`, is indeed the
// account of none of claims 6 to 18 (four live reviews, 2026-12-09 to
// 2026-12-23, failed on such a line).
func TestReviewerOutputAsksALinePerClaimOutsideTheSlice(t *testing.T) {
	const asked = "(a claim not in this slice too, on a line of its own: say so and how you know; a line naming several claims, such as `[checked] claims 6-18: not in this slice`, accounts for none of them)"
	for _, role := range []string{"adversary", "sympathetic"} {
		has(t, role+"'s # Output", Output(declare.Role(role)), []string{asked})
	}
	_, line, _ := strings.Cut(asked, "such as `")
	line, _, _ = strings.Cut(line, "`")
	want := []int{6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18}
	if got := unchecked(want, "VERDICT: approve\n"+line+"\n"); !slices.Equal(got, want) {
		t.Errorf("%q accounts for claims: unchecked %v, want %v", line, got, want)
	}
}

// The batch roles' # Output names the title limit where it names the
// `## <title>` line (section 7.4), the limit Proposals reads (7.5): a
// title of 200 characters starts a job and one of 201 starts none. Ten
// owner batches from 2026-12-01 to 2026-12-24, on both swarms, were held
// on "title over 200 characters", the limit stated only inside the
// Task's long paragraph.
func TestBatchOutputNamesTheTitleLimit(t *testing.T) {
	const limit = "its title one line of at most 200 characters, the detail in the body: a longer title starts no job"
	for _, role := range []string{"owner", "qa"} {
		has(t, role+"'s # Output", Output(declare.Role(role)), []string{"`## <title>`, " + limit})
	}
	for n, jobs := range map[int]int{200: 1, 201: 0} {
		if _, _, _, ps := Proposals("## " + strings.Repeat("t", n) + "\nBody.\n"); len(ps) != jobs {
			t.Errorf("a title of %d characters: %d jobs, want %d", n, len(ps), jobs)
		}
	}
}

// Decision 172's first claim: both reviewers' # Output asks an approval
// for a `[checked] claim <n>:` line per claim of the Test Plan and,
// from round 2, a `[closed]` line per earlier blocking finding it
// judges closed, its approval template showing both right after the
// verdict line; every reviewer Task's last line reminds of the
// `[checked]` lines, and from round 2 of the `[closed]` lines too.
func TestReviewerOutputAsksForCheckedLines(t *testing.T) {
	const (
		checked = `An approval then holds a line "[checked] claim <n>: <how you checked it>" for each claim of the plan's Test Plan.`
		closed  = `From this round it also holds a line "[closed] <the finding's file:line or kind>: <how its reproduction now passes>" for each earlier blocking finding you judge closed.`
	)
	for _, role := range []string{"adversary", "sympathetic"} {
		out := Output(declare.Role(role))
		_, approval, ok := strings.Cut(out, "```text\nVERDICT: approve\n")
		if !ok {
			t.Fatalf("%s's # Output has no approval template:\n%s", role, out)
		}
		lines := strings.Split(approval, "\n")
		if len(lines) < 2 || lines[0] != "[checked] claim <n>: <how it was checked; the probe and what it showed>" ||
			lines[1] != "[closed] <the earlier blocking finding's file:line or kind>: <how its reproduction now passes>" {
			t.Errorf("%s's approval template does not begin with the [checked] and [closed] lines:\n%s", role, approval)
		}
		has(t, role+"'s # Output", out, []string{
			"one line `[checked] claim <n>: <how it was checked; the probe and what it showed>` for each claim of the plan's Test Plan",
			"from round 2, one line `[closed] <the earlier blocking finding's file:line or kind>: <how its reproduction now passes>` for each blocking finding of the previous round, or of your last review, that you judge closed",
		})
	}
	runs := reviewerRuns(t)
	f, _, pr, _ := planned(t)
	f.Say(pr, "jane", "Adversary: x.go:1 is right.")
	pulls, _ := f.Pulls(1, []string{"swarm-bot"})
	j := job(f, 1, "adversary", "swarm:review-0-ready")
	j.Pulls, j.Pull, j.Check = pulls, thread(f, pr), "No check result for this head."
	runs["adversary, round 2, the maintainer's comment"], _ = Render(j)
	for name, sys := range runs {
		bs := blocksOf(sys)
		task := bs[len(bs)-1].text
		last := lastLine(task)
		// Every Task of a round after the first says so: "This is round <r>".
		later := regexp.MustCompile(`This is round [0-9]+`).MatchString(task)
		if name == "adversary, round 2" && !later {
			t.Fatalf("%s: no round sentence:\n%s", name, task)
		}
		if !strings.Contains(last, checked) || strings.Contains(last, closed) != later {
			t.Errorf("%s: the Task's last line, want the [checked] reminder and, from round 2, the [closed] one:\n%s", name, last)
		}
	}
}

// The other first-line contracts (the verdict fix; section 7.4): each
// role's system.md holds `# Output` right after `# Persona`, one text
// for every run of the role, naming every first line its Task texts ask
// for (each upper-case `<WORD>:` a rendered Task names, and the owner's
// `Met:`); a question run's Task, whose first line is required, ends
// restating it.
func TestRenderOutputContractsEveryRole(t *testing.T) {
	f, at := fixture()
	f.Comment(at, marker("architect", 1)+archPlan)
	type run struct {
		role, label string
		question    bool
		sys         string
	}
	var runs []run
	add := func(role, label string, set func(j *Launch)) {
		j := job(f, at.N, role, label)
		if set != nil {
			set(j)
		}
		sys, _ := Render(j)
		runs = append(runs, run{role, label, j.Question, sys})
	}
	add("owner", "swarm:proposal-posted", nil)
	add("owner", "swarm:plan-1-accepted", func(j *Launch) { j.Question = true })
	add("owner", "", func(j *Launch) { j.N, j.Batch = 0, &Batch{Propose: 3} })
	add("architect", "swarm:proposal-accepted", nil)
	add("architect", "swarm:plan-1-accepted", nil)
	add("architect", "swarm:plan-1-accepted", func(j *Launch) { j.Question = true })
	add("worker", "swarm:plan-1-accepted", nil)
	add("worker", lifecycle.ChangesRequested, nil)
	add("qa", "", func(j *Launch) { j.N, j.Batch = 0, &Batch{Propose: 2} })
	for name, sys := range reviewerRuns(t) {
		role, label, _ := strings.Cut(name, ", ")
		runs = append(runs, run{role, label, false, sys})
	}
	contracts := map[string][]string{
		"owner":       {"`BLOCKED: ", "`QUESTION: ", "`ANSWER: ", "`Met: ", "`## <title>`"},
		"architect":   {"`BLOCKED: ", "`QUESTION: ", "`ANSWER: ", "`STANDS: "},
		"worker":      {"`BLOCKED: ", "`QUESTION: ", "`NO CHANGE: "},
		"adversary":   {"`BLOCKED: ", "`QUESTION: ", "VERDICT: approve"},
		"sympathetic": {"`BLOCKED: ", "`QUESTION: ", "VERDICT: approve"},
		"qa":          {"`BLOCKED: ", "`NO FAILURE: ", "`## <title>`"},
	}
	reminders := map[string]string{
		"owner":     `Write your output to /job/io/out.md, not in your final message. Begin your output with the line "ANSWER: <your answer>", or with "QUESTION: <the question>" when only the maintainer can settle it.`,
		"architect": `Write your output to /job/io/out.md, not in your final message. Begin your output with the line "ANSWER: <your answer>", or with "AMENDMENT: <the correction>" when your answer changes the plan, or with "QUESTION: <the question>" when the plan, the thread and the resources do not settle it.`,
	}
	word := regexp.MustCompile(`\b[A-Z]{2,}(?: [A-Z]{2,})*:`)
	seen, named := map[string]string{}, map[string][]string{}
	for _, j := range runs {
		sys := j.sys
		bs := blocksOf(sys)
		if len(bs) < 3 || bs[0].heading != "# Persona" || bs[1].heading != "# Output" {
			t.Errorf("%s %s: the blocks are %q, want # Persona, # Output first", j.role, j.label, headings(bs))
			continue
		}
		out, task := bs[1].text, bs[len(bs)-1].text
		if prev, ok := seen[j.role]; ok && prev != out {
			t.Errorf("%s: two runs' # Output differ:\n%s\n----\n%s", j.role, prev, out)
		}
		seen[j.role] = out
		if strings.TrimSpace(out) != Output(declare.Role(j.role)) {
			t.Errorf("%s %s: # Output is not Output(%q), the role's alone:\n%s", j.role, j.label, j.role, out)
		}
		has(t, j.role+"'s # Output", out, contracts[j.role])
		// The closing's Cause sentence names BLOCKED: and QUESTION: for
		// every role, as lines it may write, not as its Task's first line.
		for _, w := range word.FindAllString(strings.ReplaceAll(task, causeSentence, ""), -1) {
			named[j.role] = append(named[j.role], w)
			if !strings.Contains(out, w) {
				t.Errorf("%s %s: the Task names %q, which # Output does not:\n%s", j.role, j.label, w, out)
			}
		}
		if j.question {
			if got := lastLine(task); got != reminders[j.role] {
				t.Errorf("%s question run: the Task ends %q, want %q", j.role, got, reminders[j.role])
			}
			if n := strings.Count(task, `"ANSWER: <your answer>"`); n != 1 {
				t.Errorf("%s question run: the Task states the ANSWER line %d times, want once:\n%s", j.role, n, task)
			}
		}
	}
	if len(seen) != 6 {
		t.Errorf("roles seen %v, want all six", seen)
	}
	// The runs above reach each contract a Task names.
	for role, ws := range map[string][]string{"owner": {"ANSWER:", "BLOCKED:"}, "architect": {"ANSWER:", "STANDS:"}, "worker": {"NO CHANGE:", "QUESTION:", "BLOCKED:"}, "qa": {"NO FAILURE:", "BLOCKED:"}} {
		for _, w := range ws {
			if !slices.Contains(named[role], w) {
				t.Errorf("no %s Task rendered here names %q: %v", role, w, named[role])
			}
		}
	}
}

// Every role's `# Output` and every Task's last line name the output's
// file (section 7.4, decision 167 as amended), in each kind of Task the
// texts have: `# Output` begins with the sentence naming it, one for
// every role, and the Task ends with a line of its own beginning with
// the sentence naming it, then the reminder where its first line is
// required. A member that missed it in the closing paragraph gave its
// review as its final message and wrote no file.
func TestRenderNamesTheOutputFile(t *testing.T) {
	const (
		block   = "Write your output to the file `/job/io/out.md`: Daisy reads your output from it alone, never from your final message."
		last    = `Write your output to /job/io/out.md, not in your final message.`
		verdict = ` Begin your output with the line "VERDICT: approve" or "VERDICT: request-changes". An approval then holds a line "[checked] claim <n>: <how you checked it>" for each claim of the plan's Test Plan.`
		later   = verdict + ` From this round it also holds a line "[closed] <the finding's file:line or kind>: <how its reproduction now passes>" for each earlier blocking finding you judge closed.`
		answer  = ` Begin your output with the line "ANSWER: <your answer>", or with "AMENDMENT: <the correction>" when your answer changes the plan, or with "QUESTION: <the question>" when the plan, the thread and the resources do not settle it.`
		passed  = ` Begin your output with the line "ANSWER: <your answer>", or with "QUESTION: <the question>" when only the maintainer can settle it.`
	)
	seen := map[string]bool{}
	check := func(name, role, sys, reminder string) {
		t.Helper()
		seen[role] = true
		bs := blocksOf(sys)
		if len(bs) < 3 || bs[1].heading != "# Output" || bs[len(bs)-1].heading != "# Task" {
			t.Errorf("%s: the blocks are %q, want # Persona, # Output … # Task", name, headings(bs))
			return
		}
		if !strings.HasPrefix(bs[1].text, "\n"+block+"\n\n") {
			t.Errorf("%s: # Output does not begin with the sentence naming the file:\n%s", name, bs[1].text)
		}
		task := bs[len(bs)-1].text
		if !strings.HasSuffix(strings.TrimRight(task, "\n"), "\n\n"+last+reminder) {
			t.Errorf("%s: the Task ends %q, want a line of its own %q", name, lastLine(task), last+reminder)
		}
	}
	on := func(name string, j *Launch, reminder string) {
		t.Helper()
		sys, _ := Render(j)
		check(name, string(j.Role), sys, reminder)
	}

	f, at := fixture()
	on("owner, answering", job(f, at.N, "owner", "swarm:proposal-posted"), "")
	on("architect, a plan", job(f, at.N, "architect", "swarm:proposal-accepted"), "")
	on("worker, the fast lane", job(f, at.N, "worker", "swarm:plan-1-accepted"), "")
	bare, _ := f.CreateIssue("Bare", "x", []string{"swarm:proposal-posted"})
	on("owner, no comment", job(f, bare, "owner", "swarm:proposal-posted"), "")

	f, at, pr, _ := planned(t)
	run := func(role, label string, set func(j *Launch)) *Launch {
		pulls, _ := f.Pulls(at.N, []string{"swarm-bot"})
		j := job(f, at.N, role, label)
		j.Pulls, j.Pull, j.Check = pulls, thread(f, pr), "No check result for this head."
		if set != nil {
			set(j)
		}
		return j
	}
	ask := func(j *Launch) { j.Question = true }
	batch := func(j *Launch) { j.N, j.Batch = 0, &Batch{Propose: 2} }
	notes := func(j *Launch) { j.Cfg.Notes = true }
	on("owner, with notes", run("owner", "swarm:proposal-posted", notes), "")
	on("owner, a question", run("owner", "swarm:plan-1-accepted", ask), passed)
	on("owner, batch", run("owner", "", batch), "")
	on("qa, batch", run("qa", "", batch), "")
	on("architect, a question", run("architect", "swarm:plan-1-accepted", ask), answer)
	on("architect, a revision", run("architect", "swarm:plan-0-posted", nil), "")
	on("architect, the rulings", run("architect", "swarm:plan-1-accepted", func(j *Launch) { j.Rulings = []string{"app:docs/r.md"} }), "")
	on("architect, a re-plan", run("architect", "swarm:plan-1-accepted", func(j *Launch) { j.Replan = &Entry{"jane", "Re-plan", t0, true} }), "")
	on("worker, a slice", run("worker", "swarm:plan-1-accepted", nil), "")
	on("worker, changes requested", run("worker", lifecycle.ChangesRequested, nil), "")
	// The reviewers: round 1 and a delta round, then a head reviewed
	// again after the maintainer's comment and after the worker's answer.
	for name, sys := range reviewerRuns(t) {
		role, _, _ := strings.Cut(name, ", ")
		reminder := verdict
		if name == "adversary, round 2" { // the sympathetic reviewer's alone completes no round
			reminder = later
		}
		check(name, role, sys, reminder)
	}
	screenshots := func(j *Launch) { j.Artifacts = []Artifact{{}} }
	f.Say(pr, "jane", "Adversary: x.go:1 is right.")
	on("adversary, the maintainer's comment", run("adversary", "swarm:review-0-ready", nil), later)
	f.Comment(pr, marker("worker", 2)+"NO CHANGE: x.go:1 is right.")
	on("adversary, an answer", run("adversary", "swarm:review-0-ready", screenshots), later)
	on("sympathetic, an answer", run("sympathetic", "swarm:review-1-in-progress", screenshots), later)

	if len(seen) != 6 {
		t.Errorf("roles seen %v, want all six", seen)
	}
}

// config_hash cuts the # Output block out by finding the next `# ` line
// after it (section 7.6), so no Output text may hold a line that begins
// `# `, in a fence or not, nor leave a fence open, as the fence scan
// configHash reads the system.md with reads it (tildes, longer fences
// and info strings included); every role has one, and a role without a
// text gets no block.
func TestOutputTextsHoldNoHeadingLine(t *testing.T) {
	roles := []string{"owner", "architect", "worker", "adversary", "sympathetic", "qa"}
	for role := range roleOutputs {
		if !slices.Contains(roles, string(role)) {
			t.Errorf("%s has an # Output text this test does not check", role)
		}
	}
	for _, role := range roles {
		out := Output(declare.Role(role))
		if out == "" {
			t.Errorf("%s has no # Output text", role)
		}
		var fences fence.Scan
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "# ") {
				t.Errorf("%s: a line of # Output begins `# `: %q", role, l)
			}
			fences.Line(l)
		}
		if fences.Open() != "" {
			t.Errorf("%s: # Output leaves a fence open:\n%s", role, out)
		}
	}
	if Output("reconciler") != "" {
		t.Errorf("a role the swarm does not run has an # Output")
	}
}

// Section 7.4 quotes the reviewers' # Output, the last line's sentence and
// the three reminders as the code has them: the spec's block quote, its
// wrapping undone, is their Output word for word, and each of the others
// is in the spec.
func TestSpecQuotesTheOutputTexts(t *testing.T) {
	b, err := os.ReadFile("../../../docs/swarm.md")
	if err != nil {
		t.Fatal(err)
	}
	spec := string(b)
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	const opens = "> Write your output to the file `/job/io/out.md`"
	_, rest, ok := strings.Cut(spec, "reads:\n\n"+opens)
	if !ok {
		t.Fatal("section 7.4 has no quote of the reviewers' # Output")
	}
	var quote []string
	for _, l := range strings.Split(opens+rest, "\n") {
		if !strings.HasPrefix(l, ">") {
			break
		}
		quote = append(quote, strings.TrimPrefix(l, ">"))
	}
	if got, want := flat(strings.Join(quote, "\n")), flat(Output("adversary")); got != want {
		t.Errorf("section 7.4's quote of the reviewers' # Output:\n%s\nthe code's:\n%s", got, want)
	}
	for _, r := range []string{outputReminder, verdictReminder, checkedReminder, closedReminder, architectReminder, ownerReminder} {
		if !strings.Contains(flat(spec), flat(r)) {
			t.Errorf("section 7.4 does not quote %q", r)
		}
	}
}

// The claim (section 7.11, The round limit; 7.4): the architect's
// # Output names `OVERRULED:`, the first line its Task asks for at the
// round limit's first time when no blocking finding qualifies, beside the
// other first lines it may begin with; no other role's names it.
func TestArchitectOutputNamesOverruled(t *testing.T) {
	has(t, "architect's # Output", Output(declare.ArchitectRole), []string{"- `" + overruled + " <why, finding by finding>`, only when the Task asks you to judge a pull request's last round at the review round limit and no blocking finding qualifies;\n"})
	for _, role := range declare.AllRoles {
		if role != declare.ArchitectRole && strings.Contains(Output(role), overruled) {
			t.Errorf("%s's # Output names %s", role, overruled)
		}
	}
}
