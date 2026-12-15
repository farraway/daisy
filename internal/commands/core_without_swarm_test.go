package commands

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"daisy/internal/env"
	"daisy/internal/metrics"
	"daisy/internal/ops"
	"daisy/internal/verb"
)

// stubSwarms is a swarm that is always found and reports one swarm's
// figures: the contrast that makes the nil cases below mean something.
type stubSwarms struct{ found, secrets, reverts int }

func (s *stubSwarms) Find(c *verb.Context, cwd string) (verb.Place, bool) {
	s.found++
	return verb.Place{Root: cwd}, true
}

func (s *stubSwarms) Secrets(c *verb.Context) bool {
	s.secrets++
	c.Stdout.Write([]byte("SWARM SECRETS\n"))
	return true
}

func (s *stubSwarms) Reverts(c *verb.Context, repo string, since time.Time) ([]metrics.SwarmReverts, error) {
	s.reverts++
	return []metrics.SwarmReverts{{State: "/state", Base: "main", Merged: 2, Reverted: 1, Read: true}}, nil
}

func contextFor(t *testing.T, vars map[string]string, cwd string, sw verb.Swarms, flags ...string) (*verb.Context, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var out, errb bytes.Buffer
	o := &ops.Fake{
		GetenvFn: func(k string) string { return vars[k] },
		GetwdFn:  func() (string, error) { return cwd, nil },
		NowFn:    func() time.Time { return time.Date(2026, 11, 12, 14, 5, 0, 0, time.UTC) },
	}
	return &verb.Context{Ops: o, Stdout: &out, Stderr: &errb, Flags: flags, Swarms: sw}, &out, &errb
}

// Without the swarm (Context.Swarms nil: core Daisy) check-secrets reports
// the workspace alone: no swarm is found, so a folder that is no
// workspace is the workspace error, as it is anywhere outside a swarm,
// and a workspace's report has no swarm half. With the swarm hooked in,
// the same workspace gets its swarm half after the workspace's.
func TestCheckSecretsWithoutTheSwarm(t *testing.T) {
	root, ws, other := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(ws, ".daisy"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, ".env.sh"), []byte("export DAISY_ROOT=\"/path/to/daisy\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	vars := map[string]string{"DAISY_ROOT": root, "DAISY_CONFIG": t.TempDir(), "DAISY_LOCAL": t.TempDir(), "HOME": t.TempDir()}

	c, out, errb := contextFor(t, vars, ws, nil)
	if err := CheckSecrets(c); err != nil {
		t.Fatalf("workspace, no swarm: %v (stderr %q)", err, errb)
	}
	if got := out.String(); !strings.Contains(got, "✅ DAISY_ROOT: /path/to...") || strings.Contains(got, "SWARM") {
		t.Errorf("workspace, no swarm: out %q", got)
	}

	c, _, _ = contextFor(t, vars, other, nil)
	if err := CheckSecrets(c); err == nil || !strings.Contains(err.Error(), "Not in a Daisy workspace") {
		t.Errorf("outside a workspace, no swarm: err %v", err)
	}

	sw := &stubSwarms{}
	c, out, _ = contextFor(t, vars, ws, sw)
	if err := CheckSecrets(c); err != nil {
		t.Fatalf("workspace, swarm: %v", err)
	}
	if got := out.String(); sw.found != 1 || sw.secrets != 1 || !strings.Contains(got, "✅ DAISY_ROOT") || !strings.Contains(got, "SWARM SECRETS\n") {
		t.Errorf("workspace, swarm: found %d secrets %d out %q", sw.found, sw.secrets, got)
	}
}

// Without the swarm, metrics lists the swarm's runs a CSV holds in no
// swarm table and no swarm figure (swarms is the empty array in the
// document), where the hooked-in swarm adds its merged and reverted
// counts for each.
func TestMetricsWithoutTheSwarm(t *testing.T) {
	home := t.TempDir()
	csv, err := metrics.AppendCSV(nil, metrics.Row{When: "2026-11-12T10:00:00Z", Kind: metrics.SwarmRun, Source: "acme/swarm-app", Unit: "1-worker-1", Role: "worker"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, "metrics"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(env.MetricsFile(home), csv, 0o644); err != nil {
		t.Fatal(err)
	}
	run := func(sw verb.Swarms, flags ...string) (string, error) {
		c, out, _ := contextFor(t, nil, t.TempDir(), sw, flags...)
		c.Env = env.Env{Home: home}
		err := Metrics(c)
		return out.String(), err
	}

	got, err := run(nil)
	if err != nil || !strings.Contains(got, "Metrics: "+env.MetricsFile(home)) || strings.Contains(got, "merged pulls") {
		t.Errorf("text, no swarm: %v\n%s", err, got)
	}
	got, err = run(nil, "--json")
	var doc struct {
		Rows   int
		Swarms []any
	}
	if jerr := json.Unmarshal([]byte(got), &doc); err != nil || jerr != nil || doc.Rows != 1 || doc.Swarms == nil || len(doc.Swarms) != 0 {
		t.Errorf("--json, no swarm: %v %v rows %d swarms %v\n%s", err, jerr, doc.Rows, doc.Swarms, got)
	}

	sw := &stubSwarms{}
	got, err = run(sw)
	if err != nil || sw.reverts != 1 || !strings.Contains(got, "merged pulls") || !strings.Contains(got, "acme/swarm-app") {
		t.Errorf("text, swarm: %v reverts %d\n%s", err, sw.reverts, got)
	}
}
