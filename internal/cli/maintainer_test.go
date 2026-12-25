package cli

import (
	"slices"
	"strings"
	"testing"

	"daisy/internal/swarm/reconcile"
)

// The maintainer's verbs are one table, reconcile.MaintainerVerbs, which
// the comment commands and the terminal's --type both read; this table's
// row of each says the same: the rows reading their value flags after
// <n> (FlagsAfter) are exactly the verbs; each row's Values are the
// verb's flags and --type; its Usage, less ` [--type <type>]`, is `swarm
// <name> <n>` and the verb's words (pause's and resume's <n> optional,
// and their ` | --global`); and its arity is the verb's: each count of
// words after <n> the verb takes, with <n> and --type's two words,
// within the row's Min and Max, the largest (when bounded) its Max.
func TestMaintainerVerbsAreTheTables(t *testing.T) {
	t.Parallel()
	var rows []string
	for _, cmd := range table {
		if cmd.FlagsAfter {
			rows = append(rows, cmd.Name)
		}
	}
	var verbs []string
	for _, v := range reconcile.MaintainerVerbs {
		verbs = append(verbs, "swarm "+v.Name)
	}
	slices.Sort(rows)
	slices.Sort(verbs)
	if !slices.Equal(rows, verbs) {
		t.Fatalf("rows reading flags after <n> %q, the maintainer's verbs %q", rows, verbs)
	}
	for _, v := range reconcile.MaintainerVerbs {
		cmd, _, ok := match([]string{"swarm", v.Name})
		if !ok {
			t.Fatalf("no row for %s", v.Name)
		}
		if want := append(slices.Clone(v.Flags), "--type"); !slices.Equal(cmd.Values, want) {
			t.Errorf("%s: Values %q, the verb's flags and --type %q", v.Name, cmd.Values, want)
		}
		usage := strings.Replace(cmd.Usage, " [--type <type>]", "", 1)
		if v.Name == "pause" || v.Name == "resume" {
			usage = strings.Replace(strings.TrimSuffix(usage, " | --global"), "[<n>]", "<n>", 1)
			usage = strings.Replace(usage, " [--owner] [--qa] [--capacity] [--main]", "", 1) // the whole swarm's holds, resume's alone
		}
		if want := "swarm " + v.Name + " <n>" + v.Args; usage != want {
			t.Errorf("%s: Usage %q, the verb's %q", v.Name, cmd.Usage, want)
		}
		largest := -1
		for k := range 12 {
			if !v.Takes(k) {
				continue
			}
			largest = k
			if 1+k < cmd.Min || cmd.Max != Unbounded && 1+k+2 > cmd.Max {
				t.Errorf("%s takes %d words after <n>; the row's arity is %d to %d", v.Name, k, cmd.Min, cmd.Max)
			}
		}
		if cmd.Max != Unbounded && 1+largest+2 != cmd.Max {
			t.Errorf("%s takes at most %d words after <n>; the row's Max is %d", v.Name, largest, cmd.Max)
		}
	}
}

// The verbs that record an intervention, reconcile.RecordedVerbs, which
// the scorecard's Surface lists unused (decision 205), are exactly the
// rows taking --type, in this table's order or any other.
func TestRecordedVerbsAreTheTablesTyped(t *testing.T) {
	t.Parallel()
	var rows []string
	for _, cmd := range table {
		if slices.Contains(cmd.Values, "--type") {
			rows = append(rows, cmd.Name)
		}
	}
	var verbs []string
	for _, v := range reconcile.RecordedVerbs() {
		verbs = append(verbs, "swarm "+v)
	}
	slices.Sort(rows)
	slices.Sort(verbs)
	if !slices.Equal(rows, verbs) {
		t.Fatalf("rows taking --type %q, the verbs recording an intervention %q", rows, verbs)
	}
}
