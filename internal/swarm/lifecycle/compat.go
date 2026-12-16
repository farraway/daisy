package lifecycle

// The readers of old records: the stages' names before the rename of
// decision 74, which the forge adapter's EnsureLabels also renames on the
// forge. A run recorded before the rename is read under the new names;
// retiring them needs every <state> on a live machine and every forge's
// labels past it.

// Renamed is each stage label's name before the rename of decision 74
// (docs/swarm/decisions/0074-the-label-vocabulary.md) by the name that
// replaced it: EnsureLabels renames a
// label found under its old name, and a run recorded before the rename
// is read under the new one. swarm:blocked keeps its name, as a flag.
var Renamed = map[string]string{
	"swarm:proposed":  ProposalPosted,
	"swarm:ready":     ProposalAccepted,
	"swarm:planning":  PlanPosted,
	"swarm:planned":   PlanAccepted,
	"swarm:in-review": ReviewReady,
	"swarm:approved":  ReviewApproved,
	"swarm:reviewed":  ChangesRequested,
}

// Current is label under its current name: a stage's old name (Renamed)
// is its new one, any other label itself.
func Current(label string) string {
	if n, ok := Renamed[label]; ok {
		return n
	}
	return label
}
