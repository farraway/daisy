package cmd

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/reconcile"
)

// swarmTextFigures is a By role line's swarm-text clause (docs/swarm.md
// section 11, The scorecard, By role; decision 205): `; swarm text median
// persona <a>, prompt-part <b>, repository-notes <c> bytes` over the
// measured runs; "" with none measured, as its sizes say.
func swarmTextFigures(rs reconcile.RoleScore) string {
	if len(rs.System) == 0 || len(rs.Text) != len(reconcile.SwarmTextBlocks) {
		return ""
	}
	parts := make([]string, len(reconcile.SwarmTextBlocks))
	for i, b := range reconcile.SwarmTextBlocks {
		parts[i] = fmt.Sprintf("%s %d", b, reconcile.MedianInt(rs.Text[i]))
	}
	return "; swarm text median " + strings.Join(parts, ", ") + " bytes"
}

// writeSurface writes the scorecard's Surface (docs/swarm.md section 11,
// The scorecard, Surface; decision 205): the verbs used and unused, the
// roles declared and not, the labels the window's issues carry and those
// none does. Readings only: nothing in it is a warning.
func writeSurface(out io.Writer, window string, sf reconcile.Surface) {
	fmt.Fprintf(out, "Surface, %s:\n", window)
	fmt.Fprintf(out, "  verbs recorded with --type: %s; none recorded: %s\n", countsByMost(sf.Verbs), orNoneList(sf.VerbsUnused))
	fmt.Fprintf(out, "  roles declared: %s; built, not declared: %s\n", roleList(sf.Declared), roleList(sf.Undeclared))
	fmt.Fprintf(out, "  labels on the %d issues of the window, as they stand: %s; on none: %s\n", sf.Issues, countsByMost(sf.Labels), orNoneList(sf.LabelsUnused))
}

// countsByMost is counts as `<key> <k>, …`, the largest first and a tie
// by key; `none` for none.
func countsByMost(counts map[string]int) string {
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b string) int {
		if c := cmp.Compare(counts[b], counts[a]); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, counts[k]))
	}
	return orNoneList(parts)
}

// orNoneList is xs joined by ", ", `none` for none.
func orNoneList(xs []string) string {
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, ", ")
}

// roleList is roles' names joined by ", ", `none` for none.
func roleList(roles []declare.Role) string {
	if len(roles) == 0 {
		return "none"
	}
	return declare.RoleNames(roles, ", ")
}
