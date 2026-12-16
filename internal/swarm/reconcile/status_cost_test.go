package reconcile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/state"
)

// The runs' cost sums are rounded to six decimals before they go into
// status's document: runs of 0.1 and 0.2 give 0.3 today and in all, not
// 0.30000000000000004.
func TestThroughputRoundsCosts(t *testing.T) {
	state := state.Dir(t.TempDir())
	for i, cost := range []string{"0.1", "0.2"} {
		dir := state.Run([]string{"1-worker-1", "2-worker-1"}[i])
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "result"), []byte("started 2026-11-21T09:00:00Z\ncost "+cost+"\noutcome posted\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	o := &ops.Fake{NowFn: func() time.Time { return time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC) }}
	tp, err := throughput(o, state)
	if err != nil {
		t.Fatal(err)
	}
	if tp.Cost.All != 0.3 || tp.Cost.Today != 0.3 {
		t.Errorf("cost all %v, today %v; want 0.3 and 0.3", tp.Cost.All, tp.Cost.Today)
	}
}

// A result that holds a key twice is read by status's throughput from its
// last line of the key's form, as it was before the Result type: the later
// outcome, label and cost stand, a cost line with `-` or a label line of
// another form leaves the one before it. The collection and the launch
// read the first (Result.Outcome and the like), so both are pinned.
func TestThroughputReadsTheLastOfAKey(t *testing.T) {
	state := state.Dir(t.TempDir())
	dir := state.Run("1-worker-1")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	lines := "label swarm:plan-accepted\nlabel swarm:plan-2-in-progress\nlabel swarm:odd extra\n" +
		"started 2026-11-21T09:00:00Z\nexited 0 2026-11-21T09:01:00Z\n" +
		"outcome blocked\noutcome posted\noutcome posted extra\n" +
		"cost 0.5 tokens 1/1 turns 1\ncost 2.5 tokens 1/1 turns 1\ncost - tokens 1/1 turns 1\n"
	if err := os.WriteFile(filepath.Join(dir, "result"), []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}
	o := &ops.Fake{NowFn: func() time.Time { return time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC) }}
	tp, err := throughput(o, state)
	if err != nil {
		t.Fatal(err)
	}
	if tp.Runs.Posted != 1 || tp.Runs.Blocked != 0 {
		t.Errorf("runs %+v; want the last outcome, posted", tp.Runs)
	}
	if tp.Cost.All != 2.5 || tp.Cost.Uncosted != 0 {
		t.Errorf("cost %+v; want the last cost that reports one, 2.5", tp.Cost)
	}
	if st := tp.StageTime["swarm:plan-2-in-progress"]; st.Runs != 1 {
		t.Errorf("stage times %+v; want the run under its last label", tp.StageTime)
	}

	res := Result(strings.Split(strings.TrimSpace(lines), "\n"))
	if res.Outcome() != "blocked" || res.Label() != "swarm:plan-accepted" {
		t.Errorf("first reads: outcome %q, label %q", res.Outcome(), res.Label())
	}
	if res.LastOutcome() != "posted" || res.LastLabel() != "swarm:plan-2-in-progress" {
		t.Errorf("last reads: outcome %q, label %q", res.LastOutcome(), res.LastLabel())
	}
	p := Result{"persona claude opus high", "persona claude sonnet low", "persona a b"}
	if p.LastModel() != "sonnet" {
		t.Errorf("last model %q; want sonnet", p.LastModel())
	}
	if _, m, _, _ := p.Persona(); m != "opus" {
		t.Errorf("first model %q; want opus", m)
	}
	c := Result{"cost 1 tokens 10/5 turns 2", "cost 3 tokens 20/5 turns 4"}
	if u, ok := c.LastCost(); !ok || u.turns != "4" {
		t.Errorf("last cost %+v %v; want turns 4", u, ok)
	}
	if u, ok := c.Cost(); !ok || u.turns != "2" {
		t.Errorf("first cost %+v %v; want turns 2", u, ok)
	}
	if _, ok := (Result{"cost 1 tokens 10/5 turns 2", "cost 9"}).LastCost(); ok {
		t.Error("the last cost line is of another form, as the old reader read it: no usage")
	}
}

// A run is stale when its start line is not `start <head>`: with no start
// line it is stale against a pull request whose head is empty too, as it
// was before the Result type.
func TestStartedFrom(t *testing.T) {
	for _, c := range []struct {
		res  Result
		sha  string
		want bool
	}{
		{Result{"start abc"}, "abc", true},
		{Result{"start abc"}, "abd", false},
		{Result{"label x"}, "", false},
		{Result{"start"}, "", false},
		{nil, "", false},
	} {
		if got := c.res.StartedFrom(c.sha); got != c.want {
			t.Errorf("%v from %q: %v; want %v", c.res, c.sha, got, c.want)
		}
	}
}
