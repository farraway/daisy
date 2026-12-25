package cmd

import (
	"errors"
	"io"
	"strings"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/reconcile"
)

// MaintainerTokenEnv is the variable the maintainer's verbs take their
// token from (docs/swarm.md section 11): the maintainer's own, never the
// swarm's. `apply`, `status` and `init` never read it, and swarm.json's
// forge.token_env may not name it.
const MaintainerTokenEnv = declare.MaintainerTokenEnv

// typeFlag names the type of the maintainer's intervention a verb makes
// (docs/swarm.md section 11, The interventions' record).
const typeFlag = "--type"

// Maintainer is `daisy swarm <name> <n>`, the maintainer's verb of
// reconcile.MaintainerVerbs named name (docs/swarm.md section 11; the
// verbs are reconcile.Maintainer's methods), as the cli's table runs it.
// A name that is none panics, as the table is built.
func Maintainer(name string) func(*Context) error {
	run := maintainerVerb(name)
	return func(c *Context) error { return inSwarm(c, func() error { return run(c, openForge) }) }
}

// SwarmPause is `daisy swarm pause [<n>] | --global`: with <n>, the
// maintainer's hold on issue n, swarm:paused set (section 6, rule 1);
// without, the whole swarm paused (pauseSwarm); with --global, every swarm
// of the machine (holdGlobal).
func SwarmPause(c *Context) error {
	if c.Flag(GlobalFlag) {
		return holdGlobal(c, true)
	}
	return inSwarm(c, func() error { return maintainerVerb("pause")(c, openForge) })
}

// SwarmResume is `daisy swarm resume [<n>] | --global`: with <n>,
// swarm:paused cleared from issue n; without, the whole swarm resumed
// (resumeSwarm); with --global, every swarm of the machine (holdGlobal).
func SwarmResume(c *Context) error {
	if len(releaseOnly(c)) > 0 && len(c.Args) > 0 {
		return UsageError("--owner, --qa, --capacity and --main release a hold of the whole swarm's; an issue's resume clears its swarm:paused alone")
	}
	if c.Flag(GlobalFlag) {
		return holdGlobal(c, false)
	}
	return inSwarm(c, func() error { return maintainerVerb("resume")(c, openForge) })
}

// wholeSwarm is pause's and resume's form without <n>, the whole swarm's
// hold, the host's, which no comment runs.
var wholeSwarm = map[string]func(*Context) error{"pause": pauseSwarm, "resume": resumeSwarm}

// maintainerVerb is the verb of reconcile.MaintainerVerbs named name, with
// its --type (reconcile.Maintainer.Typed), as the terminal runs it on the
// forge open opens: its lines printed, its refusal returned.
func maintainerVerb(name string) func(*Context, opener) error {
	v, ok := reconcile.Verb(name)
	if !ok {
		panic("swarm: no maintainer's verb " + name)
	}
	return func(c *Context, open opener) error {
		m, w := maintainerOf(c, open), words(c)
		if hold, ok := wholeSwarm[name]; ok && len(c.Args) == 0 {
			out, err := m.Typed(v, w, func(reconcile.Words) (string, error) { return captured(c, hold) })
			return said(c, out, err)
		}
		out, err := m.Run(name, w)
		return said(c, out, err)
	}
}

// maintainerOf is where c's maintainer's verbs run, over the forge open
// opens.
func maintainerOf(c *Context, open opener) reconcile.Maintainer {
	return reconcile.Maintainer{O: c.Ops, Place: place(c), Root: c.Env.Root, Config: c.Env.Config, Local: c.Env.Local, Open: open, Err: c.Stderr}
}

// words is c's arguments as a maintainer's verb reads them.
func words(c *Context) reconcile.Words {
	w := reconcile.Words{Args: c.Args}
	for _, v := range c.Values {
		w.Leading = append(w.Leading, reconcile.FlagValue(v))
	}
	return w
}

// said prints what a maintainer's verb printed on c's stdout and returns
// its refusal (cliError).
func said(c *Context, out string, err error) error {
	io.WriteString(c.Stdout, out)
	return cliError(err)
}

// cliError is a refusal of reconcile's as the cli reads one, a
// reconcile.UsageError as usage.
func cliError(err error) error {
	if u := reconcile.UsageError(""); errors.As(err, &u) {
		return UsageError(u)
	}
	return err
}

// captured runs act on c, what it prints on stdout returned: a verb of
// this package's that reconcile.Maintainer.Typed records.
func captured(c *Context, act func(*Context) error) (string, error) {
	var out strings.Builder
	sub := *c
	sub.Stdout = &out
	err := act(&sub)
	return out.String(), err
}
