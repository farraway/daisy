package declare

import "testing"

// Each trait holds the roles the predicate it replaced named, word for
// word (isReviewer, the worker-or-reviewer tests, the owner-or-QA tests,
// writesNotes, readsPraxis, readsBranches, clonesEvery, the
// architect-or-owner tests), and no other: a role's row changes a rule
// only on purpose.
func TestRoleTraits(t *testing.T) {
	for _, r := range append(AllRoles, "reconciler", "") {
		for _, c := range []struct {
			trait string
			got   bool
			want  bool
		}{
			{"Reviews", r.Reviews(), r == "adversary" || r == "sympathetic"},
			{"OnPull", r.OnPull(), r == "worker" || r == "adversary" || r == "sympathetic"},
			{"Proposes", r.Proposes(), r == "owner" || r == "qa"},
			{"Answers", r.Answers(), r == "architect" || r == "owner"},
			{"WritesNotes", r.WritesNotes(), r == "owner" || r == "architect"},
			{"Builds", r.Builds(), r == "architect" || r == "worker"},
			{"ReadsBranches", r.ReadsBranches(), r == "worker" || r == "adversary" || r == "sympathetic" || r == "architect"},
			{"ClonesEvery", r.ClonesEvery(), r == "owner" || r == "architect" || r == "qa"},
		} {
			if c.got != c.want {
				t.Errorf("%q.%s() = %v, want %v", r, c.trait, c.got, c.want)
			}
		}
	}
}
