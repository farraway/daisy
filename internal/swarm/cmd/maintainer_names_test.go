package cmd

import (
	"bytes"

	"daisy/internal/swarm/reconcile"
)

// The names this package's tests run the maintainer's verbs by, kept
// from when the verbs lived here: each verb without its --type (the
// verb's own words alone, as reconcile.MaintainerVerb.Do reads them),
// issue n's hold, a comment command's run, and the comment commands'
// names. The verbs themselves are reconcile.Maintainer's.

var (
	swarmTriage  = untyped("triage")
	swarmAccept  = untyped("accept")
	swarmClass   = untyped("class")
	swarmApprove = untyped("approve")
	swarmMerge   = untyped("merge")
	swarmUnblock = untyped("unblock")
	swarmBlock   = untyped("block")
	swarmReplan  = untyped("replan")
	swarmClose   = untyped("close")
)

// untyped is the maintainer's verb named name as the terminal runs it,
// its --type read by no one.
func untyped(name string) func(*Context, opener) error {
	v, ok := reconcile.Verb(name)
	if !ok {
		panic("no maintainer's verb " + name)
	}
	return func(c *Context, open opener) error {
		out, err := v.Do(maintainerOf(c, open), words(c))
		return said(c, out, err)
	}
}

// swarmHold is pause (or resume) untyped: with <n>, issue n's hold, else
// the whole swarm's.
func swarmHold(c *Context, open opener, pause bool) error {
	name := "resume"
	if pause {
		name = "pause"
	}
	if len(c.Args) == 0 {
		return wholeSwarm[name](c)
	}
	return untyped(name)(c, open)
}

// runComment runs the comment command words name on issue n, printing to
// out (reconcile.Maintainer.Comment).
func runComment(c *Context, open opener, n int, words []string, out *bytes.Buffer) error {
	said, err := maintainerOf(c, open).Comment(n, words)
	out.WriteString(said)
	return err
}

// commentVerbs is the comment commands, by name.
var commentVerbs = func() (vs []struct{ name string }) {
	for _, v := range reconcile.MaintainerVerbs {
		vs = append(vs, struct{ name string }{v.Name})
	}
	return vs
}()
