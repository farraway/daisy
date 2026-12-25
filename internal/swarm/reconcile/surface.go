package reconcile

import (
	"slices"
	"time"

	"daisy/internal/metrics"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
)

// The scorecard's ledger readings (section 11, The scorecard, By role's
// swarm text and Surface; decision 205): what a member reads of the
// swarm's own text, and the surface the maintainer uses against the one
// built. Readings only: no figure is held to a limit, none warns.

// SwarmTextBlocks is the top-level blocks of a member's system.md whose
// text is the swarm's own, not Daisy's (tally's names of Render's
// headings): the persona, the prompt parts and the repositories' notes.
var SwarmTextBlocks = []string{"persona", "prompt-part", "repository-notes"}

// swarmTextBytes is a measured run's bytes of each SwarmTextBlocks block, in
// that order, from its context lines' bytes; 0 for a block its input
// held none of (a persona with no prompt part).
func swarmTextBytes(bytes map[string]int) []int {
	out := make([]int, len(SwarmTextBlocks))
	for i, b := range SwarmTextBlocks {
		out[i] = bytes[b]
	}
	return out
}

// RecordedVerbs is the verbs that record an intervention with --type
// (section 11, The interventions' record): the maintainer's verbs on an
// issue (MaintainerVerbs, pause and resume on the whole swarm recorded
// under the same names), restart and intervene, in that order. The
// cli's table gives --type to these alone (internal/cli's
// TestRecordedVerbsAreTheTablesTyped holds the two alike).
func RecordedVerbs() []string {
	var names []string
	for _, v := range MaintainerVerbs {
		names = append(names, v.Name)
	}
	return append(names, "restart", "intervene")
}

// Surface is the window's surface used against the surface built: the
// intervention rows by the verb that made them (their outcome), and the
// RecordedVerbs with none, in that order; the roles swarm.json declares
// and those of declare.AllRoles it does not, in AllRoles' order; and the
// window's issues (Issues of them: each opened in the window or with a
// record in it), the lifecycle.Labels they carry as the forge holds them
// now, issues per label, and the labels none carries, in Labels' order.
type Surface struct {
	Verbs                map[string]int
	VerbsUnused          []string
	Declared, Undeclared []declare.Role
	Issues               int
	Labels               map[string]int
	LabelsUnused         []string
}

// surface reads the window's Surface from its records (those at or
// after since) and the issues read (opened up to the window's end).
func (s *Swarm) surface(recs []scoreRecord, issues []forge.Issue, since time.Time) Surface {
	sf := Surface{Verbs: map[string]int{}, Labels: map[string]int{}}
	inWindow := map[int]bool{}
	for _, r := range recs {
		if r.when.Before(since) {
			continue
		}
		inWindow[r.n] = true
		if r.Kind == metrics.Intervention {
			sf.Verbs[r.Outcome]++
		}
	}
	for _, v := range RecordedVerbs() {
		if sf.Verbs[v] == 0 {
			sf.VerbsUnused = append(sf.VerbsUnused, v)
		}
	}
	for _, role := range declare.AllRoles {
		if _, ok := s.Cfg.Personas[role]; ok {
			sf.Declared = append(sf.Declared, role)
		} else {
			sf.Undeclared = append(sf.Undeclared, role)
		}
	}
	for _, is := range issues {
		if !inWindow[is.Number] && is.Created.Before(since) {
			continue
		}
		sf.Issues++
		for _, l := range is.Labels {
			if slices.Contains(lifecycle.Labels, l) {
				sf.Labels[l]++
			}
		}
	}
	for _, l := range lifecycle.Labels {
		if sf.Labels[l] == 0 {
			sf.LabelsUnused = append(sf.LabelsUnused, l)
		}
	}
	return sf
}

// addText adds a measured run's swarm-text bytes (swarmTextBytes) to Text.
func (rs *RoleScore) addText(bytes map[string]int) {
	if rs.Text == nil {
		rs.Text = make([][]int, len(SwarmTextBlocks))
	}
	for i, n := range swarmTextBytes(bytes) {
		rs.Text[i] = append(rs.Text[i], n)
	}
}
