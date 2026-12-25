package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"testing"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/provider"
	"daisy/internal/swarm/runner"
)

// The claim (section 9; decision 198): whichever way system.md reaches
// the CLI, Render's bytes are the same and the record reads the file.
// A codex architect's system.md is carried in -c
// developer_instructions=<TOML string>, which reads back as the file's
// bytes; once the repository notes take it over the platform's one-word
// limit, the prompt line names the file instead and the result says
// `delivery file`. Either way the file is written, <run>/argv keeps one
// argument a line (the carried word mentions the file), and the run's
// row hashes the file: its prompt_hash the file's sha256, its
// config_hash the persona's, the same for both runs.
func TestRenderSameBytesEitherDelivery(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	home := a.metricsHome()
	a.edit(func(c *declare.Config) {
		c.Personas["architect"] = declare.Persona{Provider: "openai", Model: "gpt-6.1-sol", Effort: "medium"}
	})
	a.forge.CreateIssue("Small", "Check the drift.", []string{"swarm:proposal-accepted"})
	a.runner.Script(1, "architect", runner.Canned{Out: archPlan})
	if err := a.apply(a.forge, "--once"); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	a.write("repos/app.md", "# App\n\n"+strings.Repeat("A line of the repository's notes.\n", 4200))
	a.publish("notes")
	a.forge.CreateIssue("Large", "Check the drift again.", []string{"swarm:proposal-accepted"})
	a.runner.Script(2, "architect", runner.Canned{Out: archPlan})
	if err := a.apply(a.forge, "--once"); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}

	const recorded = "developer_instructions=<the text of /job/io/system.md>"
	byRun := map[string]map[string]string{}
	for _, r := range rows(t, home) {
		byRun[r["step_or_run"]] = r
	}
	hashes := map[string]string{}
	for n, run := range map[int]string{1: "1-architect-1", 2: "2-architect-1"} {
		system, err := os.ReadFile(a.state("runs/" + run + "/io/system.md"))
		if err != nil || len(system) == 0 {
			t.Fatalf("%s: system.md not written: %v", run, err)
		}
		var spec runner.Spec
		for _, s := range a.runner.Launches() {
			if strings.HasSuffix(s.Label, "#"+strconv.Itoa(n)+"/architect") {
				spec = s
			}
		}
		var word string
		for _, w := range spec.Argv {
			if strings.HasPrefix(w, "developer_instructions=") {
				word = w
			}
		}
		last := spec.Argv[len(spec.Argv)-1]
		result := a.result(run)
		argv, _ := os.ReadFile(a.state("runs/" + run + "/argv"))
		if got, want := strings.Count(string(argv), "\n"), len(spec.Args())+1; got != want {
			t.Errorf("%s: argv holds %d lines, the docker run argv %d words", run, got, want)
		}
		if n == 1 {
			text, err := strconv.Unquote(strings.TrimPrefix(word, "developer_instructions="))
			if err != nil || text != string(system) {
				t.Errorf("%s: the carried text (%v) is not system.md's %d bytes:\n%.200q", run, err, len(system), word)
			}
			if strings.Contains(last, "system.md") || strings.Contains(result, "\ndelivery ") {
				t.Errorf("%s: prompt line %q, result:\n%s", run, last, result)
			}
			if !strings.Contains(string(argv), "\n"+recorded+"\n") {
				t.Errorf("%s: argv does not record the carried word as %q:\n%.2000s", run, recorded, argv)
			}
		} else {
			if len(system) <= provider.MaxArg || word != "" {
				t.Fatalf("%s: system.md %d bytes, carried word %.80q", run, len(system), word)
			}
			if !strings.HasPrefix(last, "Read /job/io/system.md: it is your persona and your task.") || !strings.Contains(result, "\ndelivery file\n") {
				t.Errorf("%s: prompt line %q, result:\n%s", run, last, result)
			}
			if strings.Contains(string(argv), recorded) {
				t.Errorf("%s: argv records a carried word:\n%.2000s", run, argv)
			}
		}
		row := byRun[run]
		sum := sha256.Sum256(system)
		if row == nil || row["prompt_hash"] != hex.EncodeToString(sum[:]) || row["config_hash"] == "" {
			t.Errorf("%s: row %v; system.md's sha256 %x", run, row, sum)
			continue
		}
		hashes[run] = row["config_hash"]
	}
	if hashes["1-architect-1"] != hashes["2-architect-1"] {
		t.Errorf("config_hash differs by delivery: %v", hashes)
	}
}
