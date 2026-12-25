package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/reconcile"
	"daisy/internal/verb"
)

// healthWS is a swarm's clone and <state> for `swarm health`: docker's
// answers to `docker ps` and `docker inspect`, and every forge request
// and other command the verb made.
type healthWS struct {
	*statusWS
	ps      string
	inspect string
	http    int
	ran     []string
}

func newHealthWS(t *testing.T) *healthWS {
	h := &healthWS{statusWS: newStatusWS(t)}
	os.MkdirAll(h.state(""), 0o755)
	return h
}

// refusingDoer counts each request and answers none.
type refusingDoer struct{ n *int }

func (d refusingDoer) Do(*http.Request) (*http.Response, error) {
	*d.n++
	return nil, errors.New("no forge in this test")
}

// health runs `swarm health` with flags under ReadOnly, as the cli runs
// it, a lock's holder looked for under proc, the clock at 2026-11-06
// 15:00 UTC.
func (h *healthWS) health(proc string, flags ...string) error {
	h.stdout.Reset()
	h.stderr.Reset()
	o := &ops.Fake{
		GetenvFn: func(k string) string { h.asked = append(h.asked, k); return h.vars[k] },
		NowFn:    fixedClock().Now,
		ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
			if name == "docker" && len(args) > 0 && args[0] == "ps" {
				return []byte(h.ps), nil, nil
			}
			if name == "docker" && len(args) > 0 && args[0] == "inspect" && h.inspect != "" {
				return []byte(h.inspect), nil, nil
			}
			h.ran = append(h.ran, name+" "+strings.Join(args, " "))
			return nil, nil, errors.New("refused by the test")
		},
		HTTPFn: func() ops.Doer { return refusingDoer{&h.http} },
	}
	c := &Context{Ops: o, Stdin: strings.NewReader(""), Stdout: &h.stdout, Stderr: &h.stderr, Flags: flags}
	return verb.ReadOnly(func(c *Context) error {
		return h.at(c, false, func(c *Context) error { return swarmHealth(c, proc) })
	})(c)
}

// fakeProc is a <proc> with a self/fd, its process 2 named second ("" for
// none): "kthreadd" the host's namespace, anything else a sandbox's.
func fakeProc(t *testing.T, second string) string {
	t.Helper()
	proc := t.TempDir()
	os.MkdirAll(filepath.Join(proc, "self", "fd"), 0o755)
	if second != "" {
		writeFile(t, filepath.Join(proc, "2", "comm"), second+"\n")
	}
	return proc
}

// goneLock is a lock file whose holder no <proc> has.
const goneLock = "apply since 2026-11-06T13:00:00Z pid 4242\n"

// The claim (section 11, `daisy swarm health`): read in the host's
// process namespace, a lock no apply holds trips `no apply`,
// exit 1, with the last pass's record; no lock file at all trips too.
func TestHealthApplyNotRunning(t *testing.T) {
	t.Parallel()
	h := newHealthWS(t)
	host := fakeProc(t, "kthreadd")
	writeFile(t, h.state("lock"), goneLock)
	writeFile(t, h.state("pass"), "since 2026-11-06T14:00:00Z: (7) owner batch\n")
	err := h.health(host)
	want := "Health: no apply\n  no apply: no apply holds " + h.state("lock") + " (its last pass, since 2026-11-06T14:00:00Z, stopped at (7) owner batch)\n"
	if !errors.Is(err, verb.ErrReported) || h.stdout.String() != want {
		t.Errorf("a lock no apply holds: %v\n%s\nwant:\n%s", err, h.stdout.String(), want)
	}
	os.Remove(h.state("lock"))
	os.Remove(h.state("pass"))
	if err := h.health(fakeProc(t, "zsh")); !errors.Is(err, verb.ErrReported) || !strings.HasPrefix(h.stdout.String(), "Health: no apply\n") {
		t.Errorf("no lock file, from a sandbox: %v\n%s", err, h.stdout.String())
	}
}

// The claim: from a process namespace not the host's (a sandbox's, a
// container's), a lock whose holder is not found cannot be told from a
// live one: health says it cannot tell, trips nothing, exit 0.
func TestHealthApplyUnknownInASandbox(t *testing.T) {
	t.Parallel()
	for _, second := range []string{"zsh", ""} {
		h := newHealthWS(t)
		writeFile(t, h.state("lock"), goneLock)
		proc := fakeProc(t, second)
		err := h.health(proc)
		want := "Health: ok\n  (reported) apply: cannot tell whether an apply runs: this process namespace is not the host's (" +
			filepath.Join(proc, "2", "comm") + " is not kthreadd), so a live apply's pid is not seen\n"
		if err != nil || h.stdout.String() != want {
			t.Errorf("process 2 %q: %v\n%s\nwant:\n%s", second, err, h.stdout.String(), want)
		}
	}
}

// The claim (decision 203): `status --global`, read from a sandbox, calls
// a swarm whose lock's holder it cannot find unknown, never stale, as
// single-swarm status does; `health --global` from there trips nothing on
// it; read in the host's namespace, both call it stale.
func TestHealthGlobalSandboxNotStale(t *testing.T) {
	t.Parallel()
	local := t.TempDir()
	st := filepath.Join(local, "swarm", "example.com", "acme", "swarm-app")
	writeFile(t, filepath.Join(st, "lock"), goneLock)
	p := newPlatform(t, local)
	for _, c := range []struct {
		second, word string
		tripped      bool
	}{{"zsh", unknown, false}, {"kthreadd", stale, true}} {
		proc := fakeProc(t, c.second)
		var r *platformReport
		err := p.run(func(ctx *Context) error {
			if err := machine(ctx); err != nil {
				return err
			}
			var err error
			r, err = readPlatform(ctx, proc)
			return err
		}, true, t.TempDir(), nil, nil)
		if err != nil || len(r.Swarms) != 1 || r.Swarms[0].Apply != c.word {
			t.Errorf("status --global, process 2 %s: %v %+v", c.second, err, r)
		}
		err = p.run(func(ctx *Context) error { return swarmHealthGlobal(ctx, proc) }, true, t.TempDir(), nil, nil)
		if errors.Is(err, verb.ErrReported) != c.tripped || strings.Contains(p.stdout.String(), "no apply") != c.tripped ||
			!strings.HasPrefix(p.stdout.String(), "acme/swarm-app on example.com: Health: ") {
			t.Errorf("health --global, process 2 %s: %v\n%s", c.second, err, p.stdout.String())
		}
	}
}

// finishedRun writes run name's io/exit, its status 0, dated at, and its
// result, collected or not.
func (h *healthWS) finishedRun(name string, at time.Time, collected bool) {
	h.t.Helper()
	dir := h.state("runs/" + name)
	writeFile(h.t, filepath.Join(dir, "io", "exit"), "0\n")
	os.Chtimes(filepath.Join(dir, "io", "exit"), at, at)
	result := "started 2026-11-06T14:00:00Z\n"
	if collected {
		result += "collected\n"
	}
	writeFile(h.t, filepath.Join(dir, "result"), result)
}

// The claim: a run whose io/exit is older than the running pass's start,
// that pass past its collection and the run not collected, trips `run not
// collected`; one that exited during the running pass does not, nor one
// before it while the pass is still collecting, nor one collected.
func TestHealthFinishedRunNotCollected(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 11, 6, 14, 50, 0, 0, time.UTC)
	for _, c := range []struct {
		name      string
		exited    time.Time
		step      string
		collected bool
		trips     bool
	}{
		{"exited before an ended collection", start.Add(-time.Minute), "(7) owner batch", false, true},
		{"exited during the running pass", start.Add(time.Minute), "(7) owner batch", false, false},
		{"the pass still collecting", start.Add(-time.Minute), "(3) collection", false, false},
		{"collected", start.Add(-time.Minute), "(7) owner batch", true, false},
		{"its check still running", start.Add(-time.Minute), "(7) owner batch", false, false},
	} {
		h := newHealthWS(t)
		hold(t, h.state(""))
		writeFile(t, h.state("pass"), "since "+start.Format(time.RFC3339)+": "+c.step+"\n")
		h.finishedRun("3-worker-1", c.exited, c.collected)
		if c.name == "its check still running" {
			writeFile(t, h.state("runs/3-worker-1/result"), "started 2026-11-06T14:00:00Z\ncheck started 2026-11-06T14:49:30Z\n")
		}
		err := h.health(procDir)
		want := "Health: ok\n"
		if c.trips {
			want = "Health: run not collected\n  run not collected: 3-worker-1 exited at 2026-11-06T14:49:00Z, before the running pass's start (2026-11-06T14:50:00Z), which is at (7) owner batch\n"
		}
		if errors.Is(err, verb.ErrReported) != c.trips || h.stdout.String() != want {
			t.Errorf("%s: %v\n%s\nwant:\n%s", c.name, err, h.stdout.String(), want)
		}
	}
}

// The claim: an owner hold that waits on no issue never clears by
// itself and trips; one that waits on issues is reported only, since
// their closing releases it.
func TestHealthOwnerHoldWithoutWaits(t *testing.T) {
	t.Parallel()
	h := newHealthWS(t)
	hold(t, h.state(""))
	writeFile(t, h.state("owner-held"), "held 2026-11-06T12:00:00Z: a title over 200 characters\n")
	if err := h.health(procDir); !errors.Is(err, verb.ErrReported) || h.stdout.String() != "Health: owner held\n"+
		"  owner held: since 2026-11-06T12:00:00Z: a title over 200 characters; it waits on no issue, so only `swarm resume --owner` releases it\n" {
		t.Errorf("no waits: %v\n%s", err, h.stdout.String())
	}
	writeFile(t, h.state("owner-held"), "held 2026-11-06T12:00:00Z: waiting on #7: the parser first\n0-owner-4 waits #7\n")
	if err := h.health(procDir); err != nil || !strings.HasPrefix(h.stdout.String(), "Health: ok\n  (reported) owner held: since 2026-11-06T12:00:00Z: waiting on #7: the parser first; released once #7") {
		t.Errorf("waits on #7: %v\n%s", err, h.stdout.String())
	}
}

// The claim: a role whose every entry is marked out of capacity on every
// credential it may take trips `no model`; with one entry left it is
// reported only, the capacity lines listed.
func TestHealthRoleWithNoModel(t *testing.T) {
	t.Parallel()
	h := newHealthWS(t)
	hold(t, h.state(""))
	h.edit(func(c *declare.Config) {
		p := c.Personas[declare.ArchitectRole]
		p.Fallback = []declare.Entry{opusEntry}
		c.Personas[declare.ArchitectRole] = p
	})
	fable := "anthropic/env claude-fable-5-1 until resume: out of usage credits\n"
	writeFile(t, h.state("capacity"), fable)
	if err := h.health(procDir); err != nil || h.stdout.String() != "Health: ok\n  (reported) capacity: "+fable {
		t.Errorf("a fallback left: %v\n%s", err, h.stdout.String())
	}
	writeFile(t, h.state("capacity"), fable+"anthropic/env claude-opus-5-5 until 2026-11-07T00:00:00Z: usage limit reached\n")
	// The architect's chain, fable then opus, is marked through; the
	// owner's, opus alone, too; the worker's sonnet is not.
	if err := h.health(procDir); !errors.Is(err, verb.ErrReported) || !strings.HasPrefix(h.stdout.String(), "Health: no model\n") ||
		!strings.Contains(h.stdout.String(), "\n  no model: architect: anthropic/env claude-fable-5-1 unavailable until resume; anthropic/env claude-opus-5-5 unavailable until 2026-11-07T00:00:00Z\n") ||
		!strings.Contains(h.stdout.String(), "\n  no model: owner: ") || strings.Contains(h.stdout.String(), "no model: worker") {
		t.Errorf("every entry marked: %v\n%s", err, h.stdout.String())
	}
}

// The claim: a pause the swarm took on its faults trips `fault pause`;
// the maintainer's own pause is reported only.
func TestHealthFaultPause(t *testing.T) {
	t.Parallel()
	h := newHealthWS(t)
	hold(t, h.state(""))
	writeFile(t, h.state("paused"), "paused 2026-11-06T14:00:00Z: swarm fault: docker gone\n")
	if err := h.health(procDir); !errors.Is(err, verb.ErrReported) || h.stdout.String() != "Health: fault pause\n"+
		"  fault pause: paused since 2026-11-06T14:00:00Z: swarm fault: docker gone; `swarm resume` lifts it\n" {
		t.Errorf("a fault's pause: %v\n%s", err, h.stdout.String())
	}
	writeFile(t, h.state("paused"), "paused 2026-11-06T14:00:00Z\n")
	if err := h.health(procDir); err != nil || h.stdout.String() != "Health: ok\n  (reported) paused: since 2026-11-06T14:00:00Z\n" {
		t.Errorf("the maintainer's pause: %v\n%s", err, h.stdout.String())
	}
}

// The claim (the request: forge-free): health, tripped or not, makes no
// forge request, asks for no token, runs no command but `docker ps` and
// writes nothing (under ReadOnly).
func TestHealthMakesNoForgeCall(t *testing.T) {
	t.Parallel()
	h := newHealthWS(t)
	host := fakeProc(t, "kthreadd")
	writeFile(t, h.state("lock"), goneLock)
	writeFile(t, h.state("owner-held"), "held 2026-11-06T12:00:00Z: test\n")
	h.finishedRun("3-worker-1", time.Date(2026, 11, 6, 14, 0, 0, 0, time.UTC), false)
	writeFile(t, h.state("pass"), "since 2026-11-06T14:50:00Z: (7) owner batch\n")
	before := snapshot(t, h.local, h.ws)
	if err := h.health(host); !errors.Is(err, verb.ErrReported) {
		t.Fatalf("%v\n%s", err, h.stdout.String())
	}
	if err := h.health(host, "--json"); !errors.Is(err, verb.ErrReported) {
		t.Fatalf("--json: %v\n%s", err, h.stdout.String())
	}
	if h.http != 0 || len(h.ran) != 0 {
		t.Errorf("%d forge requests, commands %q", h.http, h.ran)
	}
	for _, k := range h.asked {
		if strings.HasSuffix(k, "TOKEN") {
			t.Errorf("asked the environment for %s", k)
		}
	}
	if after := snapshot(t, h.local, h.ws); fmt.Sprint(after) != fmt.Sprint(before) {
		t.Errorf("files changed")
	}
}

// The claim: --global, reading a swarm's recorded clone and its stray
// containers, makes no forge request, asks for no token and runs no
// command but docker's reading ones (p.run fails on another).
func TestHealthGlobalMakesNoForgeCall(t *testing.T) {
	t.Parallel()
	h := newHealthWS(t)
	writeFile(t, h.state("clone"), h.ws+"\n")
	writeFile(t, h.state("lock"), goneLock)
	h.edit(func(c *declare.Config) {
		for i := range c.Repos {
			c.Repos[i].Image = "daisy-member-example:9"
		}
	})
	p := newPlatform(t, h.local)
	p.ps = strayPs
	err := p.run(func(ctx *Context) error { return swarmHealthGlobal(ctx, fakeProc(t, "kthreadd")) }, true, t.TempDir(), nil, nil)
	if !errors.Is(err, verb.ErrReported) || !strings.Contains(p.stdout.String(), "container e714344be6e2 ") {
		t.Errorf("%v\n%s", err, p.stdout.String())
	}
	if p.http != 0 {
		t.Errorf("%d forge requests", p.http)
	}
	for _, k := range p.asked {
		if strings.HasSuffix(k, "TOKEN") {
			t.Errorf("asked the environment for %s", k)
		}
	}
}

// The claim: exit 0 when nothing trips, whatever is reported; exit 1
// (ErrReported) once one condition trips, its report printed first; with
// --json the report is one document, written either way.
func TestHealthExitCodes(t *testing.T) {
	t.Parallel()
	h := newHealthWS(t)
	hold(t, h.state(""))
	writeFile(t, h.state("restart"), "restart 2026-11-06T14:00:00Z\n")
	if err := h.health(procDir); err != nil || h.stdout.String() != "Health: ok\n  (reported) restart requested: at 2026-11-06T14:00:00Z\n" {
		t.Errorf("reported only: %v\n%s", err, h.stdout.String())
	}
	writeFile(t, h.state("qa-held"), "held 2026-11-06T12:00:00Z: proposed nothing\n")
	if err := h.health(procDir); !errors.Is(err, verb.ErrReported) || !strings.HasPrefix(h.stdout.String(), "Health: qa held\n") {
		t.Errorf("tripped: %v\n%s", err, h.stdout.String())
	}
	err := h.health(procDir, "--json")
	var r healthReport
	if !errors.Is(err, verb.ErrReported) || json.Unmarshal(h.stdout.Bytes(), &r) != nil || r.Repository != "acme/swarm-app" ||
		len(r.Health.Trips) != 1 || r.Health.Trips[0].Name != reconcile.HealthQAHeld || len(r.Health.Reports) != 1 {
		t.Errorf("--json: %v\n%s", err, h.stdout.String())
	}
}

// The claim: status's State block carries `Health:`, ok or the tripped
// conditions' names, and connect quotes the same line.
func TestStatusHealthLine(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	if err := s.status(s.forge); err != nil || !strings.Contains(s.stdout.String(), "\nHealth: no apply\nGates: ") {
		t.Errorf("no apply: %v\n%s", err, s.stdout.String())
	}
	hold(t, s.state(""))
	writeFile(t, s.state("owner-held"), "held 2026-11-06T12:00:00Z: test\n")
	if err := s.status(s.forge); err != nil || !strings.Contains(s.stdout.String(), "\nHealth: owner held\nGates: ") {
		t.Errorf("an owner hold: %v\n%s", err, s.stdout.String())
	}
	os.Remove(s.state("owner-held"))
	if err := s.status(s.forge); err != nil || !strings.Contains(s.stdout.String(), "\nHealth: ok\nGates: ") {
		t.Errorf("healthy: %v\n%s", err, s.stdout.String())
	}
	if err := s.readOnly(swarmConnect, s.forge); err != nil || !strings.Contains(s.stdout.String(), "\nHealth: ok\nRunning: ") {
		t.Errorf("connect: %v\n%s", err, s.stdout.String())
	}
}
