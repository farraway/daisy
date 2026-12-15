package state

import (
	"path/filepath"
	"reflect"
	"testing"

	"daisy/internal/ops"
)

// Every path is <state>'s file of section 2, as the code joined it by
// hand before Dir.
func TestPaths(t *testing.T) {
	d := Dir("/l/swarm/forge.example.net/acme/app")
	for got, want := range map[string]string{
		d.Env(): "env", d.Lock(): "lock", d.Home(): "home", d.Clone(): "clone",
		d.ConnectSeen(): "connect-seen", d.Journal(): "journal", d.JournalLock(): "journal.lock",
		d.Notified(): "notified", d.Notes(): "notes", d.Paused(): "paused", d.Restart(): "restart",
		d.Capacity(): "capacity", d.Auto(): "auto", d.Held("owner"): "owner-held", d.Held("qa"): "qa-held",
		d.MainUnchecked(): "main-unchecked", d.Runs(): "runs", d.Run("3-worker-1"): "runs/3-worker-1",
		d.Job(3): "jobs/3", d.Job(3, "texts", "a.md"): "jobs/3/texts/a.md", d.Mirrors(): "git",
		d.Mirror("app"): "git/app", d.Reference("lib"): "references/lib", d.Deps("app"): "deps/app",
		d.Command(42): "commands/42",
	} {
		if want = filepath.Join(string(d), filepath.FromSlash(want)); got != want {
			t.Errorf("%s, want %s", got, want)
		}
	}
}

// The pause as both its writers write it and the pass reads it, and
// resume's release of its files, in the order resume reports them.
func TestPauseAndRelease(t *testing.T) {
	fs, d := ops.Real().FS(), Dir(t.TempDir())
	if l := d.PausedLine(fs); l != "" {
		t.Errorf("not paused: %q", l)
	}
	if err := d.Pause(fs, "2026-11-06T14:00:00Z", "swarm fault: docker gone"); err != nil {
		t.Fatal(err)
	}
	if b, _ := fs.ReadFile(d.Paused()); string(b) != "paused 2026-11-06T14:00:00Z: swarm fault: docker gone\n" {
		t.Errorf("paused file %q", b)
	}
	if l := d.PausedLine(fs); l != "paused 2026-11-06T14:00:00Z: swarm fault: docker gone" {
		t.Errorf("line %q", l)
	}
	fs.WriteFile(d.Paused(), nil, 0o644)
	if l := d.PausedLine(fs); l != "paused" {
		t.Errorf("an empty pause: %q", l)
	}
	fs.WriteFile(d.MainUnchecked(), []byte("x\n"), 0o644)
	fs.WriteFile(d.Held("qa"), []byte("x\n"), 0o644)
	removed, err := d.Release(fs)
	if err != nil || !reflect.DeepEqual(removed, []string{"paused", "qa-held", "main-unchecked"}) {
		t.Errorf("released %q, %v", removed, err)
	}
	if removed, err := d.Release(fs); err != nil || len(removed) != 0 {
		t.Errorf("released again %q, %v", removed, err)
	}
}
