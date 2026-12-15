// Package verb is the frame every daisy command runs in: the Context the
// cli builds and the command packages (internal/commands, and
// internal/swarm/cmd for the swarm's verbs) take, the errors the cli reads
// back from them (ErrReported, UsageError) and the --json report
// (PrintReport, WriteJSON).
package verb

import (
	"errors"
	"io"
	"slices"
	"time"

	"daisy/internal/env"
	"daisy/internal/metrics"
	"daisy/internal/ops"
)

// Context is what a command runs with. Flags are the command's own flags
// the cli found leading its arguments, in order, and Values those that
// took a value; Args are the positional arguments after them.
type Context struct {
	Ops    ops.Ops
	Env    env.Env
	Swarm  Place // the swarm a `swarm` verb runs on (docs/swarm.md section 11, Finding the swarm)
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	Flags  []string
	Values []Value
	Args   []string
	// EmptyWords: positional words were given and some were empty, which
	// the cli drops from Args (`feedback ""` is an empty message, not
	// none).
	EmptyWords bool
	// Components are the cli table's --healthcheck hooks, in table order,
	// and Reference the Command Reference it renders: what the health
	// check runs and compares AGENTS.md with.
	Components []Component
	Reference  string
	// Swarms is the swarm's half of the core commands that report on a
	// swarm (check-secrets, metrics), which the cli wires to
	// internal/swarm/cmd's: the one way into the swarm is through the
	// cli. Nil is Daisy without the swarm, and those commands report
	// none.
	Swarms Swarms
}

// Swarms is what a core command asks of the swarm. Its methods take the
// command's Context and write to its streams as the command would.
type Swarms interface {
	// Find is the swarm the folder cwd is in (docs/swarm.md section 11,
	// Finding the swarm, as a verb that needs a clone finds it), and
	// whether there is one.
	Find(c *Context, cwd string) (Place, bool)
	// Secrets writes the check-secrets report of the swarm at c.Swarm,
	// its variables resolved under c.Env.Local; false when its secrets
	// file is refused.
	Secrets(c *Context) bool
	// Reverts is the merged and reverted pull requests of the swarm repo
	// (<owner>/<repo>), one per <state> of it on this machine, merges
	// made since since (all of them when zero); an error is the message
	// for stderr.
	Reverts(c *Context, repo string, since time.Time) ([]metrics.SwarmReverts, error)
}

// Place is where a `swarm` verb found its swarm: internal/swarm/declare's
// Place, which converts to it, held here so that the frame every command
// runs in imports no swarm package. Root is the swarm repository's clone,
// or with Outside the folder init makes the clone in.
type Place struct {
	Root    string
	Outside bool
}

// Component is a command's --healthcheck hook under the command's name.
type Component struct {
	Name  string
	Check func(*Context) error
}

// ErrReported is a failure the command has already explained on its
// streams: exit 1 with nothing more said.
var ErrReported = errors.New("failure already reported")

// Value is a value flag as given: `--workflow plan`.
type Value struct{ Flag, Value string }

// Flag: the flag was given.
func (c *Context) Flag(name string) bool { return slices.Contains(c.Flags, name) }

// Value is the value of the last of the named flags given (a flag and its
// short form are one flag), and whether one was.
func (c *Context) Value(names ...string) (string, bool) {
	v, ok := "", false
	for _, f := range c.Values {
		if slices.Contains(names, f.Flag) {
			v, ok = f.Value, true
		}
	}
	return v, ok
}

// UsageError is a command's own usage error: the cli prints it with the
// command's usage and exits 2, as for one it finds itself. For a rule the
// table cannot state (`optimize apply` takes --rules or --rewrite, not
// both).
type UsageError string

func (u UsageError) Error() string { return string(u) }

// ReadOnly runs a --healthcheck hook under ops.ReadOnly: a precondition
// check writes nothing.
func ReadOnly(run func(*Context) error) func(*Context) error {
	return func(c *Context) error {
		c.Ops = ops.ReadOnly(c.Ops)
		return run(c)
	}
}
