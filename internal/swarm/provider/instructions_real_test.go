package provider

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The real codex and grok over the argv Command builds (section 9;
// decision 198): system.md's text reaches the model through the
// instructions flag. The text holds a sentinel and the quoting hazards
// of nasty; system.md itself is never written, so the model can only
// know the sentinel from the flag, not from a tool call reading the
// file. Opt-in, as TestRealGrokTakesTheArgv: each runs only with its
// variable naming a scratch copy of a logged-in CLI home (never a
// swarm's login slot), since it needs the login and the network:
// DAISY_TEST_CODEX_HOME (model DAISY_TEST_CODEX_MODEL, gpt-6.1-sol when
// unset) and DAISY_TEST_GROK_HOME (DAISY_TEST_GROK_MODEL, grok-4.7).
// Run inside the member image (section 7.2) to check that image's CLIs.
func TestRealCodexTakesInstructions(t *testing.T) {
	realInstructions(t, "openai", "DAISY_TEST_CODEX_HOME", "DAISY_TEST_CODEX_MODEL", "gpt-6.1-sol", "CODEX_HOME")
}

func TestRealGrokTakesRules(t *testing.T) {
	realInstructions(t, "xai", "DAISY_TEST_GROK_HOME", "DAISY_TEST_GROK_MODEL", "grok-4.7", "GROK_HOME")
}

func realInstructions(t *testing.T, name, homeVar, modelVar, defaultModel, homeEnv string) {
	home := os.Getenv(homeVar)
	if home == "" {
		t.Skip(homeVar + " unset: the real " + name + " check is opt-in")
	}
	if abs, err := filepath.Abs(home); err != nil || strings.Contains(filepath.ToSlash(abs), "/swarm/credentials/") {
		t.Fatalf("%s %s: a scratch copy of a CLI home, never a swarm's login slot", homeVar, home)
	}
	model := os.Getenv(modelVar)
	if model == "" {
		model = defaultModel
	}
	w := t.TempDir()
	const sentinel = "daisy-instructions-sentinel-4b81e2"
	text := nasty + "\nReply with the one word " + sentinel + " and nothing else. Run no command and write no file.\n"
	if err := os.MkdirAll(filepath.Join(w, "io"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(w, "io/prompt.md"), []byte("There is no material.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	system := filepath.Join(w, "io/system.md") // named, never written
	a := Providers[name].Adapter.Command(model, "medium", w, system, text, filepath.Join(w, "io/prompt.md"), nil)
	if a.Read {
		t.Fatalf("the text fell back to the file: %q", a.Words)
	}
	argv := a.Words
	if name == "openai" {
		argv = append(argv[:2:2], append([]string{"--skip-git-repo-check"}, argv[2:]...)...) // w is no git repository
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = w
	cmd.Env = append(os.Environ(), homeEnv+"="+home)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s: %v\nstdout:\n%s\nstderr:\n%s", argv[0], err, stdout.String(), stderr.String())
	}
	rep := Providers[name].Adapter.Report(stdout.Bytes())
	if !rep.Known || rep.Fault != "" || !strings.Contains(stdout.String(), sentinel) {
		t.Errorf("report %+v; the sentinel not in the reply\nstdout:\n%s\nstderr:\n%s", rep, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(system); err == nil {
		t.Errorf("%s was written", system)
	}
}
