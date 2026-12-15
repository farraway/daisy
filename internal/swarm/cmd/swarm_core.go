package cmd

import (
	"fmt"
	"path/filepath"
	"time"

	"daisy/internal/metrics"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/reconcile"
	"daisy/internal/verb"
)

// Swarms is the swarm's half of the core commands that report on a swarm
// (verb.Swarms), which the cli puts in every Context: internal/commands
// imports no swarm package, and asks this instead.
type Swarms struct{}

var _ verb.Swarms = Swarms{}

// Find is the swarm cwd is in, found as a verb that needs a clone finds
// it (declare.Find).
func (Swarms) Find(c *Context, cwd string) (verb.Place, bool) {
	at, err := declare.Find(c.Ops.FS(), cwd, false)
	return verb.Place(at), err == nil
}

// Secrets is check-secrets' report of the swarm's variables (docs/swarm.md
// section 3, Secret values): forge.token_env's, each keys env's and
// DAISY_MAINTAINER_TOKEN, resolved as the swarm's verbs resolve them,
// from <state>/env, else the environment. swarm.json is read for its
// forge and keys alone; one that cannot be read is a warning, not a
// failure. False when <state>/env is refused, which it says on stdout.
func (Swarms) Secrets(c *Context) bool {
	out := c.Stdout
	cfg, _, err := declare.Load(c.Ops.FS(), place(c).Root)
	if err == nil {
		err = declare.ValidateForge(cfg.Forge)
	}
	if err != nil {
		fmt.Fprintf(c.Stderr, "⚠ %v; the swarm's variables are not checked\n", err)
		return true
	}
	names := cfg.ValueNames()
	path := cfg.Forge.SecretsFile(c.Env.Local)
	fmt.Fprintf(out, "Swarm %s (%s):\n", cfg.Forge.Repo, path)
	vars, err := declare.ReadSecrets(c.Ops, path, c.Stderr, names...)
	if err != nil {
		fmt.Fprintf(out, "❌ %v\n", err)
		return false
	}
	for _, name := range names {
		verb.Secret(out, name, vars[name])
	}
	return true
}

// Reverts is the swarm's merged and reverted pull requests for `daisy
// metrics`, one per <state> of it on this machine, read from that
// state's mirrors (reconcile.ReadPullReverts) on the base its mirrored
// swarm.json names; one with its Problem when there is no state, or the
// mirrored swarm.json names no base.
func (Swarms) Reverts(c *Context, repo string, since time.Time) ([]metrics.SwarmReverts, error) {
	states, err := reconcile.States(c.Ops.FS(), c.Env.Local, repo)
	if err != nil {
		return nil, fmt.Errorf("Error: cannot read %s: %v", filepath.Join(c.Env.Local, "swarm"), err)
	}
	if len(states) == 0 {
		return []metrics.SwarmReverts{{Problem: "no state on this machine"}}, nil
	}
	var out []metrics.SwarmReverts
	for _, state := range states {
		base, err := reconcile.MirroredBase(c.Ops, state, repo)
		if err != nil {
			out = append(out, metrics.SwarmReverts{State: string(state), Problem: err.Error()})
			continue
		}
		pr, err := reconcile.ReadPullReverts(c.Ops, state, base, since)
		if err != nil {
			return nil, fmt.Errorf("Error: cannot read the reverts in %s's mirrors: %v", state, err)
		}
		out = append(out, metrics.SwarmReverts{State: string(state), Base: base, Merged: pr.Merged, Reverted: pr.Reverted, Fetched: pr.Fetched, Read: pr.Read})
	}
	return out, nil
}
