package reconcile

import (
	"fmt"
	"slices"
	"strings"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/runner"
)

// warnStrays warns of each running container of a member image that
// carries no daisy.swarm label, `⚠ container <id> (<image>, up <age>)
// runs a member image and no run of <owner>/<repo>` (section 11, A pass,
// step 2), at the process's first pass and again whenever the set
// changes, as warnUnchecked warns; a docker failure is warned of the
// same way. A warning only: Daisy stops no container it did not start.
func (s *Swarm) warnStrays() {
	var lines, set []string // set is what the lines tell of, less each one's age
	if images := MemberImages(s.Cfg); len(images) > 0 {
		cs, err := s.Runner.ByImage(images)
		if err != nil {
			lines = []string{"member containers not read: " + err.Error()}
			set = lines
		}
		for _, c := range Strays(cs) {
			lines = append(lines, StrayLine(c, s.Cfg.Forge.Repo))
			set = append(set, c.ID+" "+c.Image)
		}
	}
	if slices.Equal(set, s.strays) {
		return
	}
	s.strays = set
	for _, l := range lines {
		fmt.Fprintln(s.Err, "⚠ "+l)
	}
}

// MemberImages is the declared repositories' images, each once, in
// swarm.json's order.
func MemberImages(cfg declare.Config) []string {
	var out []string
	for _, r := range cfg.Repos {
		if r.Image != "" && !slices.Contains(out, r.Image) {
			out = append(out, r.Image)
		}
	}
	return out
}

// Strays is those of containers (runner.ByImage's, of the member
// images) that carry no daisy.swarm label: no run of any swarm's
// started them, as a hand-run check in a member image (section 11, A
// pass, step 2). A labelled one is its swarm's, which the platform view
// counts.
func Strays(containers []runner.Imaged) []runner.Imaged {
	var out []runner.Imaged
	for _, c := range containers {
		if c.Swarm == "" {
			out = append(out, c)
		}
	}
	return out
}

// StrayLine is a stray container as apply warns of it and health
// reports it, repo the swarm's: its id, image and docker's running time.
func StrayLine(c runner.Imaged, repo string) string {
	return fmt.Sprintf("container %s (%s, up %s) runs a member image and no run of %s", c.ID, c.Image, strings.TrimSuffix(c.Up, " ago"), repo)
}
