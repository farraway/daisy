package commands

import (
	"fmt"
	"path/filepath"

	"daisy/internal/env"
	"daisy/internal/verb"
)

var secretRows = []struct{ label, name string }{
	{"DAISY_ROOT", "DAISY_ROOT"},
	{"DAISY_HOME", "DAISY_HOME"},
	{"Webex API", "DAISY_SECRET_WEBEX_API_TOKEN"},
	{"Backstage", "DAISY_SECRET_BACKSTAGE_TOKEN"},
	{"JIRA API", "DAISY_SECRET_JIRA_API_TOKEN"},
	{"GitHub", "DAISY_SECRET_GITHUB_TOKEN"},
}

// CheckSecrets reports which paths and API tokens the workspace's .env.sh
// configures, and, in a swarm (docs/swarm.md section 11, Finding the
// swarm), the swarm's variables as its verbs resolve them, eight
// characters of each at most (the swarm's half is c.Swarms', none without
// it). The files are parsed, never run
// (env.ParseShellEnv); a variable a file does not assign is the
// environment's, as after `source`. A line it cannot read is named on
// stderr. Read-only.
func CheckSecrets(c *Context) error {
	m, err := env.Machine(c.Ops)
	if err != nil {
		return err
	}
	cwd, err := c.Ops.Getwd()
	if err != nil {
		return fmt.Errorf("Error: cannot read the working directory: %v", err)
	}
	ws, wsErr := env.FindWorkspace(c.Ops.FS(), m.Root, cwd)
	var at verb.Place
	inSwarm := false
	if c.Swarms != nil {
		at, inSwarm = c.Swarms.Find(c, cwd)
	}
	if wsErr != nil && !inSwarm {
		return wsErr
	}
	out := c.Stdout
	fmt.Fprint(out, "Checking Daisy environment configuration...\n\n")
	failed := false
	if wsErr == nil {
		if !workspaceSecrets(c, ws) {
			if !inSwarm {
				return verb.ErrReported
			}
			failed = true
		}
	}
	if inSwarm {
		if wsErr == nil {
			fmt.Fprintln(out)
		}
		c.Env, c.Swarm = m, at
		failed = !c.Swarms.Secrets(c) || failed
	}
	fmt.Fprint(out, "\nNote: Only showing first 8 characters of tokens for security\n")
	if failed {
		return verb.ErrReported
	}
	return nil
}

// workspaceSecrets is the report of <ws>/.env.sh; false when it is not a
// file, which it says on stdout.
func workspaceSecrets(c *Context, ws string) bool {
	out := c.Stdout
	path := filepath.Join(ws, ".env.sh")
	if fi, err := c.Ops.FS().Stat(path); err != nil || !fi.Mode().IsRegular() {
		fmt.Fprint(out, "❌ .env.sh not found in workspace\n   Copy template: cp $DAISY_ROOT/templates/env.sh.template .env.sh\n")
		return false
	}
	b, err := c.Ops.FS().ReadFile(path)
	if err != nil {
		fmt.Fprintf(c.Stderr, "Error: cannot read %s: %v\n", path, err)
		return false
	}
	vars, problems := env.ParseShellEnv(b, c.Ops.Getenv)
	for _, p := range problems {
		fmt.Fprintf(c.Stderr, "⚠️  .env.sh %s\n", p)
	}
	for i, row := range secretRows {
		switch i {
		case 0:
			fmt.Fprintln(out, "Core paths:")
		case 2:
			fmt.Fprint(out, "\nAPI tokens:\n")
		}
		v, ok := vars[row.name]
		if !ok {
			v = c.Ops.Getenv(row.name)
		}
		verb.Secret(out, row.label, v)
	}
	return true
}
