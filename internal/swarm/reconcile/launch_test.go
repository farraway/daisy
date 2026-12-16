package reconcile

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"daisy/internal/swarm/lifecycle"
)

// TestAbandon is what becomes of a launch that started no container, by
// its step's error: the run's directory removed or kept, the run
// recorded as failing to launch and collected, its label lines first
// unless the result's first lines are already written, the issue blocked
// on a file of the job's it cannot use, and the error returned.
func TestAbandon(t *testing.T) {
	refused := errors.New("disk full")
	for _, tc := range []struct {
		name      string
		err       error
		lines     []entry // the result's lines before the launch ended
		gone      bool    // the run's directory removed
		result    string  // the result's text, its launch-failed time cut, when kept
		returned  error
		collected bool
		blocked   bool
	}{
		{name: "other", err: refused, gone: true, returned: refused},
		{name: "kept", err: kept{refused}, returned: refused},
		{name: "no slot", err: noSlot{}, gone: true},
		{name: "failure", err: failure{start: []entry{keyStart.line("abc")}, why: keyFault.line("prompt: prompt.md: empty field")},
			result: "label swarm:review-0-ready\nstart abc\nlaunch-failed\nfault: prompt: prompt.md: empty field\n", collected: true},
		{name: "failure once written", err: failure{why: keyFault.line("launch: no socket"), written: true}, lines: []entry{keyStart.line("abc"), keyLabel.line("swarm:review-0-ready")},
			result: "start abc\nlabel swarm:review-0-ready\nlaunch-failed\nfault: launch: no socket\n", collected: true},
		{name: "mayBlock, an unusable file", err: mayBlock{&unusableError{file: "jobs/2/plan.md", k: 1, err: refused}}, gone: true, blocked: true},
		{name: "mayBlock, another error", err: mayBlock{refused}, gone: true, returned: refused},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			s := w.s
			s.live, s.given, s.pass = map[string]*live{}, map[string][]string{}, newPass(0)
			running, err := s.Runner.Running()
			w.must(err)
			var l *Launch
			w.must(s.stages(running, func(c *Launch) error {
				if l == nil && c.N == 2 && c.Role == "adversary" {
					l = c
				}
				return nil
			}))
			if l == nil {
				t.Fatal("no adversary launch on #2")
			}
			r := Run{Dir: s.state().Run("2-adversary-1"), N: 2, K: 1, Role: "adversary"}
			w.must(w.fs.MkdirAll(r.Dir+"/io", 0o755))
			w.must(r.Append(w.fs, tc.lines...))

			ok, err := s.abandon(l, r, labelLines(l), tc.err)
			if ok || !errors.Is(err, tc.returned) || (tc.returned == nil) != (err == nil) {
				t.Errorf("abandon = %v, %v; want false, %v", ok, err, tc.returned)
			}
			if _, err := w.fs.Stat(r.Dir); (err != nil) != tc.gone {
				t.Errorf("the run's directory removed: %v; want %v", err != nil, tc.gone)
			}
			if !tc.gone {
				b, _ := w.fs.ReadFile(r.Dir + "/result")
				text := string(b)
				if i := strings.Index(text, "launch-failed "); i >= 0 {
					text = text[:i+len("launch-failed")] + text[i+strings.Index(text[i:], "\n"):]
				}
				if !strings.HasPrefix(text, tc.result) || strings.Contains(text, "\ncollected\n") != tc.collected {
					t.Errorf("result:\n%s\nwant it to begin:\n%s\ncollected %v", text, tc.result, tc.collected)
				}
			}
			if blocked := slices.Contains(w.issue(2).Labels, lifecycle.Blocked); blocked != tc.blocked || l.blocked != tc.blocked {
				t.Errorf("#2 blocked: %v, l.blocked %v; want %v", blocked, l.blocked, tc.blocked)
			}
		})
	}
}
