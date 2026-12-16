package cmd

// SwarmIntervene is `daisy swarm intervene --type <type> [--issue <n>]
// <note...>` (reconcile.Maintainer.Intervene): the record of an
// intervention no verb makes, a hand edit of swarm.json or a
// hand-published patch, on issue <n> or on none.
func SwarmIntervene(c *Context) error {
	return inSwarm(c, func() error { return swarmIntervene(c) })
}

func swarmIntervene(c *Context) error {
	out, err := maintainerOf(c, nil).Intervene(words(c))
	return said(c, out, err)
}
