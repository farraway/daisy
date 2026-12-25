// Package state is <state>, a swarm's runtime state on this machine
// (docs/swarm.md section 2): `<local>/swarm/<forge-host>/<owner>/<repo>`,
// declare.Forge.State's. Each file and directory under it is a method of
// Dir, so that this file answers what <state> holds; the pause, which the
// maintainer's verbs and apply's pass both write, is read and written
// here too.
package state

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"daisy/internal/ops"
)

// Dir is a swarm's <state>.
type Dir string

func (d Dir) join(elem ...string) string {
	return filepath.Join(append([]string{string(d)}, elem...)...)
}

// Env is the swarm's secrets file, <state>/env (section 3, Secret
// values).
func (d Dir) Env() string { return d.join("env") }

// Lock is the file an apply holds its lock on.
func (d Dir) Lock() string { return d.join("lock") }

// Home names the Daisy home whose metrics CSV takes the swarm's rows.
func (d Dir) Home() string { return d.join("home") }

// Clone records the swarm repository's clone `swarm connect` found.
func (d Dir) Clone() string { return d.join("clone") }

// ConnectSeen is the journal line `swarm journal --mark` last marked
// seen.
func (d Dir) ConnectSeen() string { return d.join("connect-seen") }

// Journal is the journal lines not yet pushed to the notes, one per
// run, each `<YYYY-MM-DD> <line>`.
func (d Dir) Journal() string { return d.join("journal") }

// JournalLock is the lock the journal's writers take.
func (d Dir) JournalLock() string { return d.join("journal.lock") }

// Notified records the notifications sent.
func (d Dir) Notified() string { return d.join("notified") }

// Notes is the host's clone of the swarm repository the notes live in.
func (d Dir) Notes() string { return d.join("notes") }

// Paused is the pause, `paused <time>[: <why>]` (PausedLine, Pause).
func (d Dir) Paused() string { return d.join("paused") }

// Pass is the running pass's record, `since <time>: <step>`: when the
// pass began and the step it is at, removed at its end (section 2).
func (d Dir) Pass() string { return d.join("pass") }

// Restart is `daisy swarm restart`'s request, `restart <time>`, that the
// running apply re-execute itself at its first idle pass (section 11,
// The restart).
func (d Dir) Restart() string { return d.join("restart") }

// Capacity is the credentials and models out of capacity (section
// 7.10), which the bare `swarm resume` removes.
func (d Dir) Capacity() string { return d.join("capacity") }

// Auto records the jobs whose triage and plan Daisy passed (a routine
// job's).
func (d Dir) Auto() string { return d.join("auto") }

// Held is the hold on role's batch run's trigger, <state>/<role>-held:
// the owner's owner-held, the QA's qa-held.
func (d Dir) Held(role string) string { return d.join(role + "-held") }

// MainUnchecked is the bases whose main check is not run again until
// the bare `swarm resume` removes it (section 12.1, The red main).
func (d Dir) MainUnchecked() string { return d.join("main-unchecked") }

// Runs is the runs' directory.
func (d Dir) Runs() string { return d.join("runs") }

// Run is the run directory name names, `<n>-<role>-<k>`.
func (d Dir) Run(name string) string { return d.join("runs", name) }

// Job is issue n's job workspace, and a path under it when elem is given.
func (d Dir) Job(n int, elem ...string) string {
	return d.join(append([]string{"jobs", strconv.Itoa(n)}, elem...)...)
}

// Mirrors is the mirrors' directory.
func (d Dir) Mirrors() string { return d.join("git") }

// Mirror is the bare mirror of the repository name.
func (d Dir) Mirror(name string) string { return d.join("git", name) }

// Reference is the reference name's checkout.
func (d Dir) Reference(name string) string { return d.join("references", name) }

// Deps is the dependency cache of the declared repository name, which
// each of its dependency steps writes and each of its checks reads
// (section 7.2).
func (d Dir) Deps(name string) string { return d.join("deps", name) }

// Command is the record of the maintainer's comment command id.
func (d Dir) Command(id int64) string {
	return d.join("commands", strconv.FormatInt(id, 10))
}

// PausedLine is the pause's first line, "paused" for an empty file, ""
// when the swarm is not paused.
func (d Dir) PausedLine(fs ops.FS) string {
	b, err := fs.ReadFile(d.Paused())
	if err != nil {
		return ""
	}
	l, _, _ := strings.Cut(strings.TrimRight(string(b), "\n"), "\n")
	if l == "" {
		l = "paused"
	}
	return l
}

// Pause writes the pause, `paused <since>`, with `: <why>` when why is
// not "".
func (d Dir) Pause(fs ops.FS, since, why string) error {
	line := "paused " + since
	if why != "" {
		line += ": " + why
	}
	return fs.WriteFile(d.Paused(), []byte(line+"\n"), 0o644)
}

// released are the files resume removes, in the order it reports them:
// the pause, whoever wrote it, the owner's and the QA's holds, the
// capacity and the unchecked bases.
var released = []string{"paused", "owner-held", "qa-held", "capacity", "main-unchecked"}

// Release removes those of resume's files present (the pause, the
// owner's and the QA's holds, the capacity, the unchecked bases), and is
// the names of those it removed, in that order.
func (d Dir) Release(fs ops.FS) ([]string, error) { return d.ReleaseOnly(fs, released) }

// ReleaseOnly removes those of names present, each one of resume's files
// (`swarm resume --owner` the owner's hold alone, decision 203), and is
// the names of those it removed, in resume's order.
func (d Dir) ReleaseOnly(fs ops.FS, names []string) ([]string, error) {
	var removed []string
	for _, name := range released {
		if !slices.Contains(names, name) {
			continue
		}
		path := d.join(name)
		if _, err := fs.Lstat(path); err != nil {
			continue
		}
		if err := fs.Remove(path); err != nil {
			return removed, err
		}
		removed = append(removed, name)
	}
	return removed, nil
}
