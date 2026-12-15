package reconcile

import (
	"testing"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
)

// TestIssueRef: an issue's ref is the swarm repository's name, without
// its owner, and the issue's number.
func TestIssueRef(t *testing.T) {
	s := &Swarm{Cfg: declare.Config{Forge: declare.Forge{Repo: "acme/swarm-app"}}}
	if got := s.issueRef(12); got != (forge.Ref{Repo: "swarm-app", N: 12}) {
		t.Errorf("issueRef(12) = %v", got)
	}
}
