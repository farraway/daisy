package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/runner"
)

// The claim (section 9; decision 198): whichever way system.md reaches
// the CLI, Render's bytes are the same, the record reads the file, and
// no word of the argv carries its text, which a member listing its
// processes would read. A codex architect's system.md is given in its
// managed config file, <run>/instructions/managed_config.toml mounted read-only
// at /etc/codex, whose developer_instructions reads back as the file's
// bytes; once the repository notes hold a byte that is not UTF-8, the
// prompt line names the file instead and the result says `delivery
// file`, with no instructions file or mount. A grok architect's is
// <run>/instructions/system.md, the file's bytes, mounted read-only at
// /job/.grok/rules, its mount point made in the run's /job. Each run's
// `context system` is the file's size, and each row hashes the file:
// its prompt_hash the file's sha256, its config_hash the persona's, the
// same for both codex runs.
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
	a.write("repos/app.md", "# App\n\nA name the notes spell in Latin-1: caf\xe9.\n")
	a.publish("notes")
	a.forge.CreateIssue("Latin-1", "Check the drift again.", []string{"swarm:proposal-accepted"})
	a.runner.Script(2, "architect", runner.Canned{Out: archPlan})
	if err := a.apply(a.forge, "--once"); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	a.write("repos/app.md", "# App\n\nThe notes again.\n")
	a.publish("notes")
	env := "XAI_API_KEY"
	a.edit(func(c *declare.Config) {
		c.Personas["architect"] = declare.Persona{Provider: "xai", Model: "grok-4.5", Effort: "high"}
		c.Keys["xai"] = declare.Key{Env: &env}
	})
	a.vars["XAI_API_KEY"] = "xai-key-0123456789abcdef0123456789abcdef"
	a.forge.CreateIssue("On grok", "Check the drift on grok.", []string{"swarm:proposal-accepted"})
	var mountPoint error // the rules mount point in the run's /job, at the launch
	a.runner.Script(3, "architect", runner.Canned{Out: archPlan, IO: func(io string) error {
		if fi, err := os.Stat(filepath.Join(filepath.Dir(io), "job/.grok/rules")); err != nil || !fi.IsDir() {
			mountPoint = fmt.Errorf("not a folder: %v", err)
		}
		return nil
	}})
	if err := a.apply(a.forge, "--once"); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}

	byRun := map[string]map[string]string{}
	for _, r := range rows(t, home) {
		byRun[r["step_or_run"]] = r
	}
	hashes := map[string]string{}
	for n, run := range map[int]string{1: "1-architect-1", 2: "2-architect-1", 3: "3-architect-1"} {
		dir := a.state("runs/" + run)
		system, err := os.ReadFile(dir + "/io/system.md")
		if err != nil || len(system) == 0 {
			t.Fatalf("%s: system.md not written: %v", run, err)
		}
		var spec runner.Spec
		for _, s := range a.runner.Launches() {
			if strings.HasSuffix(s.Label, "#"+strconv.Itoa(n)+"/architect") {
				spec = s
			}
		}
		if spec.Image == "" {
			t.Fatalf("%s: not launched", run)
		}
		argv, _ := os.ReadFile(dir + "/argv")
		for _, line := range strings.Split(string(system), "\n") {
			if len(line) < 12 {
				continue
			}
			if slices.ContainsFunc(spec.Argv, func(w string) bool { return strings.Contains(w, line) }) || strings.Contains(string(argv), line) {
				t.Errorf("%s: the argv carries system.md's line %q", run, line)
			}
		}
		if got, want := strings.Count(string(argv), "\n"), len(spec.Args())+1; got != want {
			t.Errorf("%s: argv holds %d lines, the docker run argv %d words", run, got, want)
		}
		last := spec.Argv[len(spec.Argv)-1]
		result := a.result(run)
		if want := "\ncontext system " + strconv.Itoa(len(system)) + "\n"; !strings.Contains(result, want) {
			t.Errorf("%s: no %q in the result:\n%s", run, want[1:len(want)-1], result)
		}
		mount := runner.Mount{Src: dir + "/instructions", Dst: "/etc/codex", ReadOnly: true}
		file := dir + "/instructions/managed_config.toml"
		if n == 3 {
			mount.Dst, file = "/job/.grok/rules", dir+"/instructions/system.md"
		}
		given, ferr := os.ReadFile(file)
		switch n {
		case 1:
			text, err := strconv.Unquote(strings.TrimSuffix(strings.TrimPrefix(string(given), "developer_instructions = "), "\n"))
			if ferr != nil || err != nil || text != string(system) {
				t.Errorf("%s: managed_config.toml (%v, %v) does not set system.md's %d bytes:\n%.200q", run, ferr, err, len(system), given)
			}
		case 2:
			if ferr == nil || slices.ContainsFunc(spec.Mounts, func(m runner.Mount) bool { return strings.HasSuffix(m.Src, "/instructions") }) {
				t.Errorf("%s: an instructions file (%v) or mount for a text not UTF-8: %+v", run, ferr, spec.Mounts)
			}
		case 3:
			if ferr != nil || string(given) != string(system) {
				t.Errorf("%s: the rules file (%v) is not system.md's %d bytes", run, ferr, len(system))
			}
			if mountPoint != nil {
				t.Errorf("%s: the rules mount point in /job: %v", run, mountPoint)
			}
		}
		if n == 2 {
			if !strings.HasPrefix(last, "Read /job/io/system.md: it is your persona and your task.") || !strings.Contains(result, "\ndelivery file\n") {
				t.Errorf("%s: prompt line %q, result:\n%s", run, last, result)
			}
		} else {
			if !slices.Contains(spec.Mounts, mount) {
				t.Errorf("%s: no mount %+v in %+v", run, mount, spec.Mounts)
			}
			if strings.Contains(last, "system.md") || strings.Contains(result, "\ndelivery ") {
				t.Errorf("%s: prompt line %q, result:\n%s", run, last, result)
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
