package lifecycle

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// described is how a row of section 5's table names a stage it does not
// write out, by the row and the stage: T10 and T11 leave review-0-ready
// "as T9" does, when T21's write was refused.
var described = map[string]string{
	"T10 " + ReviewReady:      "as T9",
	"T11 " + ReviewReady:      "as T9",
	"T22 " + PlanInProgress:   "the in-progress stage a run's launch wrote",
	"T22 " + PlanAccepted:     "the stage the run was launched on",
	"T22 " + ChangesRequested: "the stage the run was launched on",
	"T31 " + ReviewReady:      "a review stage",
	"T31 " + ReviewInProgress: "a review stage",
	"T31 " + ReviewApproved:   "a review stage",
	"T31 " + ChangesRequested: "a review stage",
}

// named: the row holds the description, one being given.
func named(row, description string) bool {
	return description != "" && strings.Contains(row, description)
}

// sectionFiveRow is a row of section 5's table in docs/swarm.md.
var sectionFiveRow = regexp.MustCompile("^\\| (T[0-9]+) \\|")

// Transitions is section 5's table (docs/swarm.md): every row of the
// spec's table is one of its ids, and each of its transitions names, in
// that row, the labels it moves between, its gate and its setter, so a
// row renumbered, retargeted or given to another setter fails here
// before the explorer (reconcile's TestExploreLifecycle) checks Daisy's
// writes against a table the spec no longer has.
func TestSectionFiveTable(t *testing.T) {
	b, err := os.ReadFile("../../../docs/swarm.md")
	if err != nil {
		t.Fatal(err)
	}
	_, five, ok := strings.Cut(string(b), "\n## 5. ")
	five, _, _ = strings.Cut(five, "\n## 6. ")
	if !ok {
		t.Fatal("docs/swarm.md has no section 5 heading, ## 5.")
	}
	rows := map[string]string{}
	var ids []string
	for _, l := range strings.Split(five, "\n") {
		if m := sectionFiveRow.FindStringSubmatch(l); m != nil {
			rows[m[1]] = l
			ids = append(ids, m[1])
		}
	}
	var mine []string
	for _, tr := range Transitions {
		if !slices.Contains(mine, tr.ID) {
			mine = append(mine, tr.ID)
		}
		row, ok := rows[tr.ID]
		if !ok {
			t.Errorf("%s: no such row in docs/swarm.md section 5", tr.ID)
			continue
		}
		labels := append(slices.Clone(tr.From), strings.TrimLeft(tr.To, "+-"))
		for _, l := range labels {
			switch {
			case l == "" || l == Any:
			case l == Closed:
				if !strings.Contains(row, "closed") {
					t.Errorf("%s: the row closes nothing:\n%s", tr.ID, row)
				}
			case !strings.Contains(row, l) && !strings.Contains(row, "`"+strings.TrimPrefix(l, "swarm:")+"`") && !named(row, described[tr.ID+" "+l]):
				t.Errorf("%s: the row names no %s:\n%s", tr.ID, l, row)
			}
		}
		if tr.Gate != "" && !strings.Contains(row, tr.Gate) {
			t.Errorf("%s: the row holds under no %s:\n%s", tr.ID, tr.Gate, row)
		}
		if setter := map[bool]string{true: "Daisy", false: "the maintainer"}[tr.Daisy]; !strings.Contains(row, setter) {
			t.Errorf("%s: the row's setter is not %s:\n%s", tr.ID, setter, row)
		}
	}
	if !slices.Equal(ids, mine) {
		t.Errorf("section 5's rows are %v; Transitions has %v", ids, mine)
	}
}
