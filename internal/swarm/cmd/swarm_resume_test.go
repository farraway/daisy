package cmd

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"
)

// allHeld writes every file the bare resume removes into state: the pause,
// both holds, a Fable capacity line and an unchecked base.
func allHeld(t *testing.T, state string) {
	t.Helper()
	writeFile(t, filepath.Join(state, "paused"), "paused 2026-11-06T14:00:00Z\n")
	writeFile(t, filepath.Join(state, "owner-held"), "held 2026-11-06T14:00:00Z: a title over 200 characters\n")
	writeFile(t, filepath.Join(state, "qa-held"), "held 2026-11-06T14:00:00Z: proposed nothing\n")
	writeFile(t, filepath.Join(state, "capacity"), "anthropic/env claude-fable-5-2 until resume: out of usage credits\n")
	writeFile(t, filepath.Join(state, "main-unchecked"), "app 0123abc\n")
}

// kept is which of resume's files are left in state, in its order.
func kept(state string) []string {
	var out []string
	for _, name := range []string{"paused", "owner-held", "qa-held", "capacity", "main-unchecked"} {
		if fileExists(filepath.Join(state, name)) {
			out = append(out, name)
		}
	}
	return out
}

// The claim (R9-E; the 12-16 case: a resume for the owner's hold cleared
// a capacity mark before its reset): `resume --owner` removes the owner's
// hold alone, the capacity line and the pause kept; each other flag
// removes its own file alone; a flag whose file is not there says so;
// with an issue the flags are usage.
func TestResumeOwnerKeepsCapacity(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	allHeld(t, a.state(""))
	resume := func(flags ...string) (string, error) {
		a.stdout.Reset()
		err := a.verb(func(c *Context) error { c.Flags = flags; return SwarmResume(c) })
		return a.stdout.String(), err
	}
	if out, err := resume(OwnerFlag); err != nil || out != "Owner batch released\n" ||
		fmt.Sprint(kept(a.state(""))) != "[paused qa-held capacity main-unchecked]" {
		t.Errorf("--owner: %v %q, kept %v", err, out, kept(a.state("")))
	}
	if out, err := resume(OwnerFlag); err != nil || out != "Owner batch not held\n" {
		t.Errorf("--owner again: %v %q", err, out)
	}
	if out, err := resume(QAFlag, MainFlag); err != nil || out != "QA released\nMain checks released: each unchecked base is checked again at the next pass\n" ||
		fmt.Sprint(kept(a.state(""))) != "[paused capacity]" {
		t.Errorf("--qa --main: %v %q, kept %v", err, out, kept(a.state("")))
	}
	if out, err := resume(CapacityFlag); err != nil || out != "Capacity released: every model is tried again at the next pass\n" ||
		fmt.Sprint(kept(a.state(""))) != "[paused]" {
		t.Errorf("--capacity: %v %q, kept %v", err, out, kept(a.state("")))
	}
	u := UsageError("")
	if err := a.verb(func(c *Context) error { c.Flags, c.Args = []string{OwnerFlag}, []string{"12"}; return SwarmResume(c) }); !errors.As(err, &u) {
		t.Errorf("resume 12 --owner: %v", err)
	}
}

// The claim (R9-E): the bare resume is unchanged, every file removed.
func TestResumeBareReleasesAll(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	allHeld(t, a.state(""))
	if err := a.verb(SwarmResume); err != nil || a.stdout.String() != "Resumed: members launch at the next pass\nOwner batch released\nQA released\n"+
		"Capacity released: every model is tried again at the next pass\nMain checks released: each unchecked base is checked again at the next pass\n" ||
		len(kept(a.state(""))) != 0 {
		t.Errorf("%v %q, kept %v", err, a.stdout.String(), kept(a.state("")))
	}
}

// The claim (R9-E): `resume --global --owner` removes every swarm's
// owner hold alone, each swarm headed by its name.
func TestResumeGlobalOwner(t *testing.T) {
	t.Parallel()
	local := t.TempDir()
	app := filepath.Join(local, "swarm", "example.com", "acme", "swarm-app")
	old := filepath.Join(local, "swarm", "example.com", "acme", "swarm-old")
	allHeld(t, app)
	writeFile(t, filepath.Join(old, "capacity"), "anthropic/env claude-fable-5-2 until resume: out of usage credits\n")
	p := newPlatform(t, local)
	if err := p.run(SwarmResume, false, t.TempDir(), []string{GlobalFlag, OwnerFlag}, nil); err != nil {
		t.Fatalf("%v\n%s", err, p.stderr.String())
	}
	want := "acme/swarm-app on example.com:\n  Owner batch released\nacme/swarm-old on example.com:\n  Owner batch not held\n"
	if p.stdout.String() != want || fmt.Sprint(kept(app)) != "[paused qa-held capacity main-unchecked]" || fmt.Sprint(kept(old)) != "[capacity]" {
		t.Errorf("stdout:\n%s\nwant:\n%s\nkept %v %v", p.stdout.String(), want, kept(app), kept(old))
	}
}
