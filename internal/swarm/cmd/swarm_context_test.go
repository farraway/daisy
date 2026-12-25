package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"daisy/internal/metrics"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/runner"
)

// contextOf is a result's `context <name> <bytes>` lines, by name, in
// their order, and its `calls <n>` line's count ("" for none).
func contextOf(result string) (names []string, sizes map[string]int, calls string) {
	sizes = map[string]int{}
	for _, l := range strings.Split(result, "\n") {
		f := strings.Fields(l)
		switch {
		case len(f) == 3 && f[0] == "context":
			n, _ := strconv.Atoi(f[2])
			names = append(names, f[1])
			sizes[f[1]] = n
		case len(f) == 2 && f[0] == "calls":
			calls = f[1]
		}
	}
	return names, sizes, calls
}

// The claim (section 7.6, The input's size; decision 196): a run's result
// records the sizes its system.md and prompt.md were rendered at, the
// files' bytes as the member reads them, and each top-level block's, the
// blocks adding up to the two files; a codex run's records its tool
// calls, each command_execution item its stream completed (one started
// and not completed, an agent message and a file change are none).
func TestLaunchRecordsContextSizes(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.edit(func(c *declare.Config) {
		c.Personas["architect"] = declare.Persona{Provider: "openai", Model: "gpt-6.1-sol", Effort: "medium"}
	})
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:proposal-accepted"})
	a.runner.Script(1, "architect", runner.Canned{Out: archPlan, Stdout: `{"type":"thread.started","thread_id":"t"}
{"type":"turn.started"}
{"type":"item.started","item":{"id":"item_0","type":"command_execution","command":"cat /job/io/system.md"}}
{"type":"item.completed","item":{"id":"item_0","type":"command_execution","command":"cat /job/io/system.md","aggregated_output":"x"}}
{"type":"item.completed","item":{"id":"item_1","type":"agent_message","text":"ok"}}
{"type":"item.started","item":{"id":"item_2","type":"command_execution","command":"ls"}}
{"type":"item.completed","item":{"id":"item_2","type":"command_execution","command":"ls","aggregated_output":"a"}}
{"type":"item.completed","item":{"id":"item_3","type":"file_change"}}
{"type":"item.started","item":{"id":"item_4","type":"command_execution","command":"sleep 9"}}
{"type":"turn.completed","usage":{"input_tokens":100,"cached_input_tokens":50,"output_tokens":10}}
`})
	if err := a.apply(a.forge, "--once"); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	result := a.result("1-architect-1")
	system, _ := os.ReadFile(a.state("runs/1-architect-1/io/system.md"))
	prompt, _ := os.ReadFile(a.state("runs/1-architect-1/io/prompt.md"))
	names, sizes, calls := contextOf(result)
	if sizes["system"] != len(system) || sizes["prompt"] != len(prompt) || len(system) == 0 {
		t.Errorf("context system %d, prompt %d; the files hold %d and %d bytes\n%s", sizes["system"], sizes["prompt"], len(system), len(prompt), result)
	}
	// Each top-level block the files hold, by its heading, is a line.
	want := []string{"system", "prompt", "persona", "output", "praxis", "testing", "repository-notes", "resources", "head", "task", "repository", "issue", "job", "thread"}
	for _, n := range want {
		if _, ok := sizes[n]; !ok {
			t.Errorf("no context line for the %s block:\n%s", n, result)
		}
	}
	sum := 0
	for _, n := range names {
		if n != "system" && n != "prompt" {
			sum += sizes[n]
		}
	}
	if sum != len(system)+len(prompt) {
		t.Errorf("the blocks add up to %d bytes, the files to %d: %v", sum, len(system)+len(prompt), sizes)
	}
	if calls != "2" {
		t.Errorf("calls %q, want 2:\n%s", calls, result)
	}
	// The lines come with the run's first ones, before its start.
	if c, s := strings.Index(result, "\ncontext system "), strings.Index(result, "\nstarted "); c < 0 || s < c {
		t.Errorf("context lines after started:\n%s", result)
	}
}

// The claim (section 11, The scorecard, By role; decision 196): the window's
// runs by role, and by model within it, give the input a run (over the
// runs with usage) and per merge of the window's, the median system.md
// and prompt.md bytes of the measured runs and the median calls of the
// counted; a run whose folder is gone, or whose row reports no usage,
// is counted as such, and one whose launch failed is a run but neither
// measured nor counted, whatever its lines; no limit is named.
func TestScorecardByRoleInputPerMerge(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	home := a.metricsHome()
	a.setNow("2026-11-06T15:00:00Z")
	a.forge.CreateIssue("One", "one", []string{lifecycle.ProposalAccepted})

	work := t.TempDir()
	gitIn(t, work, "init", "-q", "-b", "main")
	gitIn(t, work, "commit", "-q", "--allow-empty", "-m", "first")
	gitIn(t, work, "checkout", "-q", "-b", "swarm/1-1", "main")
	os.WriteFile(filepath.Join(work, "f"), []byte("f"), 0o644)
	gitIn(t, work, "add", "-A")
	gitIn(t, work, "commit", "-q", "-m", "slice")
	head := strings.TrimSpace(gitIn(t, work, "rev-parse", "HEAD"))
	gitIn(t, work, "checkout", "-q", "main")
	merge := osexec.Command("git", "-c", "user.name=T", "-c", "user.email=t@example.net", "merge", "-q", "--no-ff", "-m", "Merge swarm/1-1", "swarm/1-1")
	merge.Dir, merge.Env = work, append(os.Environ(), "GIT_COMMITTER_DATE=2026-11-06T18:00:00Z")
	if out, err := merge.CombinedOutput(); err != nil {
		t.Fatalf("git merge: %v %s", err, out)
	}
	gitIn(t, a.state("git/app"), "fetch", "-q", work, "+refs/heads/*:refs/heads/*")

	a.runResult("1-worker-1", "branch swarm/1-1 in app\npushed "+head+"\ncontext system 5000\ncontext prompt 600\ncontext persona 100\ncalls 40\noutcome posted\ncollected\n", "")
	a.runResult("1-worker-2", "context system 7000\ncontext prompt 400\ncalls 61\noutcome posted\ncollected\n", "")
	a.runResult("1-adversary-1", "context system 3000\ncontext prompt 900\noutcome posted\ncollected\n", "")
	// 1-architect-1's folder is gone; 1-worker-3's result predates the lines.
	a.runResult("1-worker-3", "outcome posted\ncollected\n", "")
	a.runResult("1-adversary-2", "context system 9000\ncontext prompt 90\nlaunch-failed 2026-11-06T17:10:00Z\noutcome failed\ncollected\n", "")

	csvFile := filepath.Join(home, "metrics", "metrics.csv")
	os.MkdirAll(filepath.Dir(csvFile), 0o755)
	os.WriteFile(csvFile, []byte(strings.Join(metrics.Header, ",")+"\n"+
		"2026-11-06T15:30:00Z,swarm-run,acme/swarm-app,1-architect-1,architect,anthropic,claude-fable-5-2,high,,,,posted,,,,,,,,,,,,,,,#1,,,\n"+
		"2026-11-06T16:00:00Z,swarm-run,acme/swarm-app,1-worker-1,worker,openai,gpt-6.1-sol,medium,,,,posted,,1000,100,1100,,0.5,,,,,,,,,#1,800,,\n"+
		"2026-11-06T16:30:00Z,swarm-run,acme/swarm-app,1-worker-2,worker,anthropic,claude-opus-5-5,medium,,,,posted,,3000,300,3300,,0.5,,,,,,,,,#1,800,,\n"+
		"2026-11-06T16:40:00Z,swarm-run,acme/swarm-app,1-worker-3,worker,openai,gpt-6.1-sol,medium,,,,posted,,2000,200,2200,,0.5,,,,,,,,,#1,800,,\n"+
		"2026-11-06T17:00:00Z,swarm-run,acme/swarm-app,1-adversary-1,adversary,xai,grok-4.7,high,,,,posted,1,500,50,550,,0.25,,,,,,,,,#1,0,,\n"+
		"2026-11-06T17:10:00Z,swarm-run,acme/swarm-app,1-adversary-2,adversary,xai,grok-4.7,high,,,,failed,,,,,,,,,,,,,,,#1,,,\n"), 0o644)
	a.setNow("2026-11-08T14:00:00Z")
	if err := a.scorecard(); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	want := "By role, every record:\n" +
		"  architect, claude-fable-5-2: runs 1; input — tokens a run, 0 per merge (1 run without usage); system.md and prompt.md unmeasured; calls uncounted\n" +
		"  worker: runs 3; input 2000 tokens a run, 6000 per merge; system.md median 6000 bytes, prompt.md median 500 bytes (2 of 3 runs measured); calls median 50 (2 of 3 runs counted)\n" +
		"    gpt-6.1-sol: runs 2; input 1500 tokens a run, 3000 per merge; system.md median 5000 bytes, prompt.md median 600 bytes (1 of 2 runs measured); calls median 40 (1 of 2 runs counted)\n" +
		"    claude-opus-5-5: runs 1; input 3000 tokens a run, 3000 per merge; system.md median 7000 bytes, prompt.md median 400 bytes (1 of 1 runs measured); calls median 61 (1 of 1 runs counted)\n" +
		"  adversary, grok-4.7: runs 2; input 500 tokens a run, 500 per merge (1 run without usage); system.md median 3000 bytes, prompt.md median 900 bytes (1 of 2 runs measured); calls uncounted\n"
	if _, got, _ := strings.Cut(without204(without202(a.stdout.String())), "\nBy role"); "By role"+got != want {
		t.Errorf("stdout:\n%s\nwant it to end:\n%s", a.stdout.String(), want)
	}
	if !strings.Contains(a.stdout.String(), "1 slices merged; 6 runs, 6.0 per merge; input 6500 tokens per merge") {
		t.Errorf("summary:\n%s", a.stdout.String())
	}
}

// The claim (section 11, Throughput; decision 196): status shows each role's
// newest measured run, by its end, its system.md and prompt.md bytes and
// its calls when counted, the roles in their order; a run without the
// lines (launched before them) is passed over, as is a newer one whose
// launch failed (no member ran; its launch wrote the lines), and with
// none measured the line is left out; --json carries the same, a null for calls not
// counted. No threshold is named.
func TestStatusShowsContextSizes(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	s.runResult("1-worker-1", ran("plan-1-accepted", "09:00:00", "5m", "context system 4000\ncontext prompt 300\ncalls 12\noutcome posted\ncollected\n"), "")
	s.runResult("2-worker-1", ran("plan-1-accepted", "10:00:00", "5m", "context system 5000\ncontext prompt 600\ncontext task 900\ncalls 30\noutcome posted\ncollected\n"), "")
	s.runResult("3-worker-1", ran("plan-1-accepted", "11:00:00", "5m", "outcome posted\ncollected\n"), "")
	s.runResult("4-worker-1", "label swarm:plan-1-accepted\ncontext system 9000\ncontext prompt 90\nlaunch-failed 2026-11-06T12:00:00Z\nfailed: no credential\noutcome failed\ncollected\n", "")
	s.runResult("1-adversary-1", ran("review-0-ready", "09:30:00", "5m", "context system 3000\ncontext prompt 900\noutcome posted\ncollected\n"), "")
	s.runResult("0-owner-1", ran("", "08:00:00", "5m", "context system 2000\ncontext prompt 70000\noutcome posted\ncollected\n"), "")
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	want := "\n  context      owner 0-owner-1 system.md 2000, prompt.md 70000 bytes; worker 2-worker-1 system.md 5000, prompt.md 600 bytes, 30 calls; adversary 1-adversary-1 system.md 3000, prompt.md 900 bytes\n"
	if !strings.Contains(s.stdout.String(), "\n  stage time ") || !strings.Contains(s.stdout.String(), want) {
		t.Errorf("stdout:\n%s\nwant within:\n%s", s.stdout.String(), want)
	}
	s.flags = []string{"--json"}
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Throughput struct {
			Context json.RawMessage `json:"context"`
		} `json:"throughput"`
	}
	if err := json.Unmarshal(s.stdout.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	wantJSON := `[{"role":"owner","run":"0-owner-1","system_bytes":2000,"prompt_bytes":70000,"calls":null},` +
		`{"role":"worker","run":"2-worker-1","system_bytes":5000,"prompt_bytes":600,"calls":30},` +
		`{"role":"adversary","run":"1-adversary-1","system_bytes":3000,"prompt_bytes":900,"calls":null}]`
	var got bytes.Buffer
	json.Compact(&got, doc.Throughput.Context)
	if got.String() != wantJSON {
		t.Errorf("throughput.context:\n%s\nwant\n%s", doc.Throughput.Context, wantJSON)
	}

	bare := newStatusWS(t)
	bare.runResult("1-worker-1", ran("plan-1-accepted", "09:00:00", "5m", "outcome posted\ncollected\n"), "")
	if err := bare.status(bare.forge); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(bare.stdout.String(), "  context ") {
		t.Errorf("a context line with no run measured:\n%s", bare.stdout.String())
	}
}

// The claim (section 11, swarm metrics; decision 196): a backfill gives each
// collected run without them its context lines, tallied from its kept
// io/system.md and io/prompt.md as a launch tallies them, and a codex
// run its calls line from <run>/stdout; a run missing prompt.md gets no
// context lines, a claude run no calls line, a run not collected or
// whose launch failed (no member ran) nothing; a second backfill writes
// nothing more.
func TestBackfillContextFromKeptFiles(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	home := a.metricsHome()
	codex := "codex\nexec\n--json\n--model\ngpt-6.1-sol\n-c\nmodel_reasoning_effort=medium\n--dangerously-bypass-approvals-and-sandbox\n--cd\n/work/app"
	claude := "claude\n-p\n--model\nclaude-sonnet-5-5\n--effort\nlow\n--append-system-prompt-file\n/job/io/system.md"
	system := "# Persona\n\nYou build.\n\n```\n# not a block\n```\n\n# Prompt part: prompts/a.md\n\nA.\n\n# Prompt part: prompts/b.md\n\nB.\n\n<!-- daisy-swarm system: x -->\n\n# Task\n\nDo it.\n"
	prompt := "<!-- daisy-swarm prompt: x -->\n\n# Repository\n\n- r\n\n# Issue #2: Title\n\nBody.\n"
	stream := `{"type":"item.completed","item":{"type":"command_execution","command":"ls"}}` + "\n" +
		`{"type":"item.completed","item":{"type":"command_execution","command":"cat x"}}` + "\n" +
		`{"type":"turn.completed","usage":{"input_tokens":10,"cached_input_tokens":5,"output_tokens":1}}` + "\n"
	ended := "started 2026-11-05T10:00:00Z\nexited 0 2026-11-05T10:05:00Z\noutcome posted\ncollected\n"
	a.oldRun("2-worker-1", true, codex, "start abc\n"+ended)
	a.oldRun("3-worker-1", true, codex, "start abc\n"+ended)
	a.oldRun("4-architect-1", false, claude, "start abc\n"+ended)
	a.oldRun("5-worker-1", true, codex, "start abc\nstarted 2026-11-05T10:00:00Z\n")
	a.oldRun("6-worker-1", true, codex, "start abc\nlaunch-failed 2026-11-05T10:00:00Z\nfailed: no credential\noutcome failed\ncollected\n")
	for _, run := range []string{"2-worker-1", "4-architect-1", "5-worker-1", "6-worker-1"} {
		os.WriteFile(a.state("runs/"+run+"/io/system.md"), []byte(system), 0o644)
		os.WriteFile(a.state("runs/"+run+"/io/prompt.md"), []byte(prompt), 0o644)
	}
	for _, run := range []string{"2-worker-1", "3-worker-1", "4-architect-1", "5-worker-1", "6-worker-1"} {
		os.WriteFile(a.state("runs/"+run+"/stdout"), []byte(stream), 0o644)
	}
	os.WriteFile(a.state("runs/4-architect-1/stdout"), []byte(claudeResult), 0o644)

	if err := a.backfill(); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	csvFile := filepath.Join(home, "metrics", "metrics.csv")
	if want := "✓ Backfilled 4 rows into " + csvFile + " (4 runs collected, 0 with its row already); 2 runs' results given their context lines, 2 their calls line\n"; a.stdout.String() != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", a.stdout.String(), want)
	}
	wantLines := fmt.Sprintf("context system %d\ncontext prompt %d\ncontext persona %d\ncontext prompt-part %d\ncontext head %d\ncontext task %d\ncontext repository %d\ncontext issue %d\n",
		len(system), len(prompt), len("# Persona\n\nYou build.\n\n```\n# not a block\n```\n\n"), len("# Prompt part: prompts/a.md\n\nA.\n\n# Prompt part: prompts/b.md\n\nB.\n\n\n"),
		len("<!-- daisy-swarm system: x -->\n")+len("<!-- daisy-swarm prompt: x -->\n\n"), len("# Task\n\nDo it.\n"), len("# Repository\n\n- r\n\n"), len("# Issue #2: Title\n\nBody.\n"))
	if r := a.result("2-worker-1"); r != "start abc\n"+ended+wantLines+"calls 2\n" {
		t.Errorf("2-worker-1:\n%s\nwant the lines:\n%s", r, wantLines+"calls 2\n")
	}
	if r := a.result("3-worker-1"); r != "start abc\n"+ended+"calls 2\n" {
		t.Errorf("3-worker-1 (no prompt.md):\n%s", r)
	}
	if r := a.result("4-architect-1"); r != "start abc\n"+ended+wantLines {
		t.Errorf("4-architect-1 (claude):\n%s", r)
	}
	if r := a.result("5-worker-1"); strings.Contains(r, "context") || strings.Contains(r, "calls") {
		t.Errorf("5-worker-1 (not collected):\n%s", r)
	}
	if r := a.result("6-worker-1"); strings.Contains(r, "context") || strings.Contains(r, "calls") {
		t.Errorf("6-worker-1 (launch failed):\n%s", r)
	}
	before := map[string]string{}
	for _, run := range []string{"2-worker-1", "3-worker-1", "4-architect-1", "6-worker-1"} {
		before[run] = a.result(run)
	}
	if err := a.backfill(); err != nil {
		t.Fatal(err)
	}
	for run, r := range before {
		if a.result(run) != r {
			t.Errorf("%s changed on a second backfill:\n%s", run, a.result(run))
		}
	}
	if strings.Contains(a.stdout.String(), "context lines") {
		t.Errorf("second backfill: %s", a.stdout.String())
	}
}

// beforeByRole is a scorecard's output less its By role section, the
// header and its indented lines, which the scorecard tests written before
// it (decision 196) do not hold; TestScorecardByRoleInputPerMerge holds
// it. What follows the section, a later section or stray text, is kept;
// what decisions 202 and 204 added is left out first (without202,
// without204), as those tests predate them too.
func beforeByRole(stdout string) string {
	before, after, ok := strings.Cut(without204(without202(stdout)), "By role, ")
	if !ok {
		return stdout
	}
	lines := strings.SplitAfter(after, "\n")[1:]
	for len(lines) > 0 && strings.HasPrefix(lines[0], "  ") {
		lines = lines[1:]
	}
	return before + strings.Join(lines, "")
}
