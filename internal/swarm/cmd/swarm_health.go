package cmd

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/reconcile"
	"daisy/internal/swarm/runner"
	"daisy/internal/swarm/state"
	"daisy/internal/verb"
)

// `daisy swarm health [--global] [--json]` (docs/swarm.md section 11,
// `daisy swarm health`; decision 203): a swarm's conditions read from
// its <state>, its declaration and the host's docker, with no forge
// call and no secret; exit 1 when one trips.

// healthReport is health's report for one swarm.
type healthReport struct {
	Repository string           `json:"repository"`
	Host       string           `json:"host"`
	State      string           `json:"state"`
	Health     reconcile.Health `json:"health"`
	verb.Warned
}

// platformHealth is `health --global`'s report: each swarm's under
// $DAISY_LOCAL/swarm.
type platformHealth struct {
	Dir    string             `json:"dir"`
	Swarms []swarmHealthEntry `json:"swarms"`
	verb.Warned
}

type swarmHealthEntry struct {
	Repository string           `json:"repository"`
	Host       string           `json:"host"`
	State      string           `json:"state"`
	Health     reconcile.Health `json:"health"`
}

// SwarmHealth is `daisy swarm health`: in a swarm's clone, its health;
// with --global, every swarm's on this machine, from anywhere. The
// report printed, exit 1 when any condition trips.
func SwarmHealth(c *Context) error {
	if c.Flag(GlobalFlag) {
		return swarmHealthGlobal(c, procDir)
	}
	if err := locate(c, false); err != nil {
		return err
	}
	return swarmHealth(c, procDir)
}

func swarmHealth(c *Context, proc string) error {
	var tripped bool
	err := verb.PrintReport(c, func() (*healthReport, error) {
		cfg, err := forgeOnly(c)
		if err != nil {
			return nil, err
		}
		st := cfg.Forge.State(c.Env.Local)
		h, err := readHealth(c, proc, st, cfg.Forge.Repo, &cfg, "")
		if err != nil {
			return nil, err
		}
		tripped = h.Tripped()
		return &healthReport{Repository: cfg.Forge.Repo, Host: cfg.Forge.Host(), State: string(st), Health: h}, nil
	}, func(r *healthReport) { writeHealth(c.Stdout, "", r.Health) })
	if err == nil && tripped {
		return verb.ErrReported
	}
	return err
}

func swarmHealthGlobal(c *Context, proc string) error {
	if err := machine(c); err != nil {
		return err
	}
	var tripped bool
	err := verb.PrintReport(c, func() (*platformHealth, error) {
		fs := c.Ops.FS()
		r := &platformHealth{Dir: filepath.Join(c.Env.Local, "swarm"), Swarms: []swarmHealthEntry{}}
		states, err := stateDirs(fs, r.Dir)
		if err != nil {
			return nil, fmt.Errorf("Error: swarm: %v", err)
		}
		for _, st := range states {
			rel, _ := filepath.Rel(r.Dir, string(st))
			host, repo, _ := strings.Cut(filepath.ToSlash(rel), "/")
			cfg, why := recordedConfig(fs, st, c.Env.Local)
			h, err := readHealth(c, proc, st, repo, cfg, why)
			if err != nil {
				return nil, err
			}
			tripped = tripped || h.Tripped()
			r.Swarms = append(r.Swarms, swarmHealthEntry{repo, host, string(st), h})
		}
		return r, nil
	}, func(r *platformHealth) {
		if len(r.Swarms) == 0 {
			fmt.Fprintf(c.Stdout, "No swarm on this machine (%s holds no swarm's state)\n", r.Dir)
		}
		for _, s := range r.Swarms {
			writeHealth(c.Stdout, s.Repository+" on "+s.Host+": ", s.Health)
		}
	})
	if err == nil && tripped {
		return verb.ErrReported
	}
	return err
}

// readHealth reads st's health (reconcile.ReadHealth): whether an apply
// holds its lock (liveness), the declaration cfg (nil, why it is not
// read), and the stray containers of its member images.
func readHealth(c *Context, proc string, st state.Dir, repo string, cfg *declare.Config, why string) (reconcile.Health, error) {
	fs := c.Ops.FS()
	in := reconcile.HealthIn{Repo: repo, Config: cfg, ConfigWhy: why}
	in.Apply, _, in.Why = liveness(fs, proc, st)
	if cfg != nil {
		if images := reconcile.MemberImages(*cfg); len(images) > 0 {
			in.Looked = true
			dir, err := c.Ops.Getwd()
			if err != nil {
				dir = c.Env.Local
			}
			cs, err := runner.Docker{O: c.Ops, Dir: dir}.ByImage(images)
			if err != nil {
				in.StraysWhy = err.Error()
			}
			in.Strays = reconcile.Strays(cs)
		}
	}
	h, err := reconcile.ReadHealth(fs, st, in)
	if err != nil {
		return h, fmt.Errorf("Error: swarm: %s: %v", st, err)
	}
	return h, nil
}

// stateHealth is the Health line status and connect show: st's
// conditions read without docker (a stray container trips nothing).
func stateHealth(fs ops.FS, proc string, st state.Dir, cfg declare.Config) (*reconcile.Health, error) {
	in := reconcile.HealthIn{Repo: cfg.Forge.Repo, Config: &cfg}
	in.Apply, _, in.Why = liveness(fs, proc, st)
	h, err := reconcile.ReadHealth(fs, st, in)
	if err != nil {
		return nil, fmt.Errorf("Error: swarm: %v", err)
	}
	return &h, nil
}

// recordedConfig is the swarm.json of the clone <state>/clone records,
// when it is a clone of that swarm now; else why it is not read.
func recordedConfig(fs ops.FS, st state.Dir, local string) (*declare.Config, string) {
	clone := recordedClone(fs, st, local)
	switch {
	case clone == nil:
		return nil, "clone not recorded"
	case !clone.Current:
		return nil, "clone " + clone.Path + " is not a clone of it now"
	}
	cfg, _, err := declare.Load(fs, clone.Path)
	if err != nil {
		return nil, err.Error()
	}
	return &cfg, ""
}

// liveness is whether an apply holds st's lock (applyHolds), read as
// status reads it: a lock file whose holder is not found, read from a
// process namespace other than the host's (a sandbox's or a
// container's, where a live apply's pid is not there to find), is
// unknown, not stale.
func liveness(fs ops.FS, proc string, st state.Dir) (word, holder, why string) {
	word, holder, why = applyHolds(fs, proc, st)
	if word != stale {
		return word, holder, why
	}
	if _, err := fs.Stat(st.Lock()); err == nil && !hostProcesses(fs, proc) {
		return unknown, "", "this process namespace is not the host's (" + filepath.Join(proc, "2", "comm") + " is not kthreadd), so a live apply's pid is not seen"
	}
	return stale, "", ""
}

// writeHealth writes a swarm's health as text, head before `Health:`:
// the Health line, then a line per tripped condition, then a line per
// reported one, `(reported)` before it.
func writeHealth(out io.Writer, head string, h reconcile.Health) {
	fmt.Fprintf(out, "%sHealth: %s\n", head, h.Line())
	for _, t := range h.Trips {
		fmt.Fprintf(out, "  %s: %s\n", t.Name, t.Detail)
	}
	for _, r := range h.Reports {
		fmt.Fprintf(out, "  (reported) %s: %s\n", r.Name, r.Detail)
	}
}
