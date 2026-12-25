package cmd

import (
	"strings"
	"testing"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/runner"
)

// strayPs is `docker ps` in ByImage's columns: a hand-run container of
// the member image, unlabelled; a run's, labelled; another image's.
const strayPs = "e714344be6e2\tdaisy-member-example:9\t\t6 days ago\n" +
	"0a1b2c3d4e5f\tdaisy-member-example:9\tacme/swarm-app#3/worker\t2 minutes ago\n" +
	"9f8e7d6c5b4a\tpostgres:16\t\t6 days ago\n"

// The claim (R9-B, the maintainer's request of 2026-12-15): health
// reports a running container of a member image, any tag, that carries
// no daisy.swarm label, and trips nothing on it (report only until the
// maintainer rules); a run's container and another image's are not
// listed.
func TestHealthListsStrayContainers(t *testing.T) {
	t.Parallel()
	h := newHealthWS(t)
	hold(t, h.state(""))
	h.edit(func(c *declare.Config) {
		for i := range c.Repos {
			c.Repos[i].Image = "daisy-member-example:8"
		}
	})
	h.ps = strayPs
	if err := h.health(procDir); err != nil || h.stdout.String() != "Health: ok\n"+
		"  (reported) stray container: container e714344be6e2 (daisy-member-example:9, up 6 days) runs a member image and no run of acme/swarm-app\n" {
		t.Errorf("%v\n%s", err, h.stdout.String())
	}
}

// The claim (R9-B): under ReadOnly, health finds a stray container of a
// member image rebuilt since it started, which `docker ps` shows by id.
func TestHealthListsAStrayOfARebuiltImage(t *testing.T) {
	t.Parallel()
	h := newHealthWS(t)
	hold(t, h.state(""))
	h.edit(func(c *declare.Config) {
		for i := range c.Repos {
			c.Repos[i].Image = "daisy-member-example:9"
		}
	})
	h.ps = "e714344be6e2\tsha256:" + strings.Repeat("1", 64) + "\t\t6 days ago\n"
	h.inspect = "daisy-member-example:9\n"
	if err := h.health(procDir); err != nil || !strings.Contains(h.stdout.String(), "container e714344be6e2 (daisy-member-example:9, up 6 days)") {
		t.Errorf("%v\n%s", err, h.stdout.String())
	}
}

// memberImage gives every declared repository image.
func (a *applyWS) memberImage(image string) {
	a.edit(func(c *declare.Config) {
		for i := range c.Repos {
			c.Repos[i].Image = image
		}
	})
}

// The claim (R9-B): a pass warns of a running container of a member
// image, any tag, that no run started (no daisy.swarm label), with its
// id, image and age, and goes on; a container of another image is not
// named.
func TestApplyWarnsAStrayMemberContainer(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.memberImage("daisy-member-example:9")
	a.runner.Imaged = []runner.Imaged{
		{ID: "e714344be6e2", Image: "daisy-member-example:8", Up: "6 days ago"},
		{ID: "9f8e7d6c5b4a", Image: "postgres:16", Up: "6 days ago"},
	}
	a.pass()
	want := "⚠ container e714344be6e2 (daisy-member-example:8, up 6 days) runs a member image and no run of acme/swarm-app\n"
	if strings.Count(a.stderr.String(), "runs a member image") != 1 || !strings.Contains(a.stderr.String(), want) {
		t.Errorf("stderr:\n%s\nwant:\n%s", a.stderr.String(), want)
	}
}

// The claim (R9-B): a container a run started, labelled daisy.swarm, is
// the swarm's own and no warning names it, whatever swarm's label it
// carries.
func TestApplyKnowsItsOwnContainers(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.memberImage("daisy-member-example:9")
	a.runner.Imaged = []runner.Imaged{
		{ID: "0a1b2c3d4e5f", Image: "daisy-member-example:9", Swarm: "acme/swarm-app#3/worker", Up: "2 minutes ago"},
		{ID: "1b2c3d4e5f6a", Image: "daisy-member-example:9", Swarm: "acme/other#1/worker", Up: "2 minutes ago"},
	}
	a.pass()
	if strings.Contains(a.stderr.String(), "runs a member image") {
		t.Errorf("stderr:\n%s", a.stderr.String())
	}
}
