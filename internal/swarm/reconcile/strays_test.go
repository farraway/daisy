package reconcile

import (
	"strings"
	"testing"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/runner"
)

// The claim (R9-B; section 11, A pass, step 2): within one apply process
// the stray containers' warning is given at its first pass and again
// only when their set changes, as the `no check` warning is.
func TestApplyWarnsStraysOnChange(t *testing.T) {
	t.Parallel()
	f := &runner.Fake{Imaged: []runner.Imaged{{ID: "e714344be6e2", Image: "daisy-member-example:9", Up: "6 days ago"}}}
	var errb strings.Builder
	s := &Swarm{Cfg: declare.Config{Forge: declare.Forge{Repo: "acme/swarm-app"}, Repos: []declare.Repo{{Name: "app", Image: "daisy-member-example:9"}}}, Runner: f, Err: &errb}
	count := func() int { return strings.Count(errb.String(), "runs a member image") }
	s.warnStrays()
	f.Imaged[0].Up = "7 days ago" // docker's age words move between passes; the set does not
	s.warnStrays()
	if count() != 1 {
		t.Errorf("the same set warned %d times:\n%s", count(), errb.String())
	}
	f.Imaged = append(f.Imaged, runner.Imaged{ID: "1b2c3d4e5f6a", Image: "daisy-member-example:9", Up: "1 minute ago"})
	s.warnStrays()
	if count() != 3 {
		t.Errorf("a changed set: %d warnings:\n%s", count(), errb.String())
	}
}
