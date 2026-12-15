package forge

import "testing"

// TestCurrentPull: the current pull request is the last of Pulls' list,
// the largest slice's, open, merged or closed; none in an empty list.
func TestCurrentPull(t *testing.T) {
	if cur, ok := CurrentPull(nil); ok || cur.Number != 0 {
		t.Errorf("no pulls: %v %v", cur, ok)
	}
	pulls := []Pull{{Repo: "app", Number: 3, Head: "swarm/7-1", Merged: true}, {Repo: "lib", Number: 4, Head: "swarm/7-2"}}
	if cur, ok := CurrentPull(pulls); !ok || cur.Number != 4 || cur.Repo != "lib" {
		t.Errorf("two slices: %v %v, want lib#4", cur, ok)
	}
}
