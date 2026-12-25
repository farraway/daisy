package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strings"
	"testing"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/state"
)

// platform is a machine for --global: $DAISY_ROOT and $DAISY_LOCAL, the
// variables asked for, docker's answer to `docker ps` (its stdout, or
// its error), and the streams.
type platform struct {
	t              *testing.T
	root, local    string
	asked          []string
	ps             string
	psErr          error
	http           int
	stdout, stderr bytes.Buffer
}

func newPlatform(t *testing.T, local string) *platform {
	return &platform{t: t, root: t.TempDir(), local: local}
}

// run runs a --global verb as the cli does, from cwd, with flags, values
// and args: under ops.ReadOnly when readOnly (status), the clock at
// 2026-11-06 15:00 UTC; any command but `docker ps` fails the test.
func (p *platform) run(fn func(*Context) error, readOnly bool, cwd string, flags []string, values []Value, args ...string) error {
	p.stdout.Reset()
	p.stderr.Reset()
	o := &ops.Fake{
		NowFn:   fixedClock().Now,
		GetwdFn: func() (string, error) { return cwd, nil },
		GetenvFn: func(k string) string {
			p.asked = append(p.asked, k)
			return map[string]string{"DAISY_ROOT": p.root, "DAISY_LOCAL": p.local}[k]
		},
		HTTPFn: func() ops.Doer { return refusingDoer{&p.http} },
		ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
			if name == "docker" && len(args) > 0 && args[0] == "ps" {
				if p.psErr != nil {
					return nil, []byte(p.psErr.Error() + "\n"), p.psErr
				}
				return []byte(p.ps), nil, nil
			}
			p.t.Errorf("ran %s %q", name, args)
			return nil, nil, errors.New("refused by the test")
		},
	}
	c := &Context{Ops: o, Stdin: strings.NewReader(""), Stdout: &p.stdout, Stderr: &p.stderr, Flags: flags, Values: values, Args: args}
	if readOnly {
		c.Ops = ops.ReadOnly(o)
	}
	return fn(c)
}

// deadPid is the pid of a process that has exited.
func deadPid(t *testing.T) int {
	t.Helper()
	cmd := osexec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return cmd.Process.Pid
}

// hold takes state's lock as apply takes it, held by this test's process
// until the test ends.
func hold(t *testing.T, state string) string {
	t.Helper()
	os.MkdirAll(state, 0o755)
	release, err := ops.Real().FS().Lock(filepath.Join(state, "lock"), "apply since 2026-11-06T15:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(release)
	return fmt.Sprintf("apply since 2026-11-06T15:00:00Z pid %d", os.Getpid())
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The claims (docs/swarm.md section 11, The platform view): from a
// folder in no clone, under ReadOnly, `swarm status --global` lists
// every <state> under $DAISY_LOCAL/swarm: live while a process holds
// its lock, else stale; its reservation from the clone <state>/clone
// records, unknown with the reason when none is recorded or it is no
// clone of that swarm; its running members from the one `docker ps`; its
// pause and its waits. The total reserved sums the live swarms' alone (a
// stale swarm's 5 is not in it), the total running every container on the
// host; each login slot is busy by its container's label, or free, and
// one without a login says so. No file changes, no forge is opened and
// no token is asked for.
func TestSwarmStatusGlobal(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	sw := filepath.Join(s.local, "swarm")
	app := s.state("")
	old := filepath.Join(sw, "forge.example.net", "acme", "swarm-old")
	zed := filepath.Join(sw, "forge.example.net", "acme", "swarm-zed")
	bare := filepath.Join(sw, "example.com:3000", "acme", "app")

	// acme/swarm-app: live, its clone recorded (max_members 3), waits.
	appHolder := hold(t, app)
	writeFile(t, filepath.Join(app, "clone"), s.ws+"\n")
	writeFile(t, filepath.Join(app, "qa-held"), "held 2026-11-06T14:00:00Z: test\n")
	writeFile(t, filepath.Join(app, "main-unchecked"), "app 0123abc\n")
	writeFile(t, filepath.Join(app, "capacity"), "anthropic/env claude-fable-5-1 until resume: out of credits\n")
	// acme/swarm-old: stale (its apply gone), paused, a clone of it
	// declaring max_members 5.
	oldClone := filepath.Join(t.TempDir(), "swarm-old")
	cfg := s.config()
	cfg.Forge.Repo, cfg.MaxMembers = "acme/swarm-old", 5
	writeFile(t, declare.File(oldClone), string(declare.Format(cfg)))
	os.MkdirAll(filepath.Join(oldClone, ".git"), 0o755)
	writeFile(t, filepath.Join(old, "clone"), oldClone+"\n")
	writeFile(t, filepath.Join(old, "lock"), fmt.Sprintf("apply since 2026-11-01T00:00:00Z pid %d\n", deadPid(t)))
	writeFile(t, filepath.Join(old, "paused"), "paused 2026-11-09T00:38:18Z\n")
	// acme/swarm-zed: live, its recorded clone another swarm's.
	zedHolder := hold(t, zed)
	writeFile(t, filepath.Join(zed, "clone"), s.ws+"\n")
	// acme/app on example.com:3000: no apply ever ran, no clone recorded.
	os.MkdirAll(bare, 0o755)
	// The login slots: openai/1 and xai/1 logged in, openai/2 not.
	creds := filepath.Join(sw, "credentials")
	writeFile(t, filepath.Join(creds, "openai", "1", "auth.json"), `{"tokens":{}}`)
	writeFile(t, filepath.Join(creds, "openai", "1.lock"), "apply pid 1\n")
	writeFile(t, filepath.Join(creds, "openai", "2", "auth.json"), "")
	writeFile(t, filepath.Join(creds, "xai", "1", "auth.json"), `{"key":"x"}`)

	p := newPlatform(t, s.local)
	p.ps = "daisy-swarm.acme.swarm-app.1.worker.1 acme/swarm-app#1/worker openai/1\n" +
		"daisy-swarm.acme.swarm-app.2.check.1 acme/swarm-app#2/check \n" +
		"daisy-swarm.acme.swarm-old.5.adversary.1 acme/swarm-old#5/adversary xai/1\n" +
		"daisy-swarm.other.x.1.worker.1 other/x#1/worker \n"
	elsewhere := t.TempDir()
	before := snapshot(t, s.local, s.ws, oldClone)
	if err := p.run(SwarmStatus, true, elsewhere, []string{GlobalFlag}, nil); err != nil {
		t.Fatalf("%v\n%s", err, p.stderr.String())
	}
	// swarm-old's lock names a process gone: stale as read in the host's
	// process namespace, and from a sandbox's not to be told (decision 203).
	oldApply, oldWord := "stale (no apply holds its lock)", stale
	if !hostProcesses(ops.Real().FS(), procDir) {
		oldApply, oldWord = "unknown whether an apply runs (this process namespace is not the host's ("+filepath.Join(procDir, "2", "comm")+" is not kthreadd), so a live apply's pid is not seen)", unknown
	}
	want := "Platform: " + sw + "\n" +
		"  acme/app on example.com:3000: stale (no apply holds its lock); reserves unknown (clone not recorded); running 0; not paused\n" +
		"  acme/swarm-app on forge.example.net: live (" + appHolder + "); reserves 3; running 2: #1 worker, #2 check; not paused\n" +
		"    waits: qa held: test; unavailable anthropic/env claude-fable-5-1 until resume: out of credits; main unchecked app 0123abc\n" +
		"  acme/swarm-old on forge.example.net: " + oldApply + "; reserves 5; running 1: #5 adversary; paused since 2026-11-09T00:38:18Z\n" +
		"  acme/swarm-zed on forge.example.net: live (" + zedHolder + "); reserves unknown (clone " + s.ws + " is not a clone of it now); running 0; not paused\n" +
		"Reserved: 3 by 1 live swarm, and 1 live swarm's reservation unknown; running 4 (1 of no swarm listed)\n" +
		"Credentials:\n" +
		"  openai/1 busy: acme/swarm-app#1/worker\n" +
		"  openai/2 free, no login\n" +
		"  xai/1 busy: acme/swarm-old#5/adversary\n" +
		"Waiting for you: not read (the forge's): daisy swarm status --waiting in a swarm's clone\n"
	if p.stdout.String() != want || p.stderr.Len() != 0 {
		t.Errorf("stdout:\n%s\nwant:\n%s\nstderr:\n%s", p.stdout.String(), want, p.stderr.String())
	}
	for _, k := range p.asked {
		if strings.HasSuffix(k, "TOKEN") {
			t.Errorf("asked the environment for %s", k)
		}
	}

	// --json: the same facts.
	if err := p.run(SwarmStatus, true, elsewhere, []string{GlobalFlag, "--json"}, nil); err != nil {
		t.Fatalf("%v\n%s", err, p.stderr.String())
	}
	var r platformReport
	if err := json.Unmarshal(p.stdout.Bytes(), &r); err != nil {
		t.Fatalf("%v\n%s", err, p.stdout.String())
	}
	if len(r.Swarms) != 4 || r.Swarms[1].Apply != live || *r.Swarms[1].Holder != appHolder || *r.Swarms[1].Reservation != 3 ||
		r.Swarms[2].Apply != oldWord || *r.Swarms[2].Reservation != 5 || r.Swarms[2].Paused.Since != "2026-11-09T00:38:18Z" ||
		r.Reserved != 3 || r.ReservedBy != 1 || r.ReservedUnknown != 1 || *r.Running != 4 || r.Unlisted != 1 ||
		len(r.Credentials) != 3 || !*r.Credentials[0].Busy || *r.Credentials[0].By != "acme/swarm-app#1/worker" || !r.Credentials[1].NoLogin || *r.Credentials[1].Busy {
		t.Errorf("json: %s", p.stdout.String())
	}
	if after := snapshot(t, s.local, s.ws, oldClone); fmt.Sprint(after) != fmt.Sprint(before) {
		t.Errorf("files changed:\n%v\n%v", before, after)
	}
}

// The claim: --global reads this machine alone. Docker unreachable
// leaves the running members and the slots unknown, and the command
// succeeds; no state at all says so.
func TestSwarmStatusGlobalOffline(t *testing.T) {
	t.Parallel()
	local := t.TempDir()
	p := newPlatform(t, local)
	if err := p.run(SwarmStatus, true, t.TempDir(), []string{GlobalFlag}, nil); err != nil ||
		p.stdout.String() != "Platform: "+filepath.Join(local, "swarm")+"\n  no swarm's state\nReserved: 0 by 0 live swarms; running 0\nCredentials: no login slot\n"+
			"Waiting for you: not read (the forge's): daisy swarm status --waiting in a swarm's clone\n" {
		t.Errorf("none: %v %q", err, p.stdout.String())
	}
	state := filepath.Join(local, "swarm", "example.com", "acme", "swarm-app")
	writeFile(t, filepath.Join(state, "paused"), "paused 2026-11-06T14:00:00Z: swarm fault: docker gone\n")
	writeFile(t, filepath.Join(local, "swarm", "credentials", "openai", "1", "auth.json"), "{}")
	p.psErr = errors.New("permission denied")
	if err := p.run(SwarmStatus, true, t.TempDir(), []string{GlobalFlag}, nil); err != nil {
		t.Fatalf("%v\n%s", err, p.stderr.String())
	}
	want := "Platform: " + filepath.Join(local, "swarm") + "\n" +
		"  acme/swarm-app on example.com: stale (no apply holds its lock); reserves unknown (clone not recorded); running unknown; paused since 2026-11-06T14:00:00Z: swarm fault: docker gone\n" +
		"Reserved: 0 by 0 live swarms; running unknown (docker: permission denied)\n" +
		"Credentials:\n  openai/1 unknown\n" +
		"Waiting for you: not read (the forge's): daisy swarm status --waiting in a swarm's clone\n"
	if p.stdout.String() != want {
		t.Errorf("docker unreachable:\n%s\nwant:\n%s", p.stdout.String(), want)
	}
}

// The claim: whether an apply holds a lock is read without taking it:
// held by a process, live, with the lock's line; no lock file, a pid no
// process has, or a process (this one) that names itself but does not
// hold the lock, stale; a line naming no pid, or a platform without
// <proc>/self/fd, unknown. Under ReadOnly, which refuses Lock.
func TestSwarmGlobalLiveness(t *testing.T) {
	t.Parallel()
	fs := ops.ReadOnly(ops.Real()).FS()
	state := state.Dir(t.TempDir())
	check := func(name, proc, word, holder, why string) {
		t.Helper()
		w, h, y := applyHolds(fs, proc, state)
		if w != word || h != holder || y != why {
			t.Errorf("%s: %q %q %q, want %q %q %q", name, w, h, y, word, holder, why)
		}
	}
	check("no lock", procDir, stale, "", "")
	release, err := ops.Real().FS().Lock(state.Lock(), "apply since 2026-11-06T15:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	line := fmt.Sprintf("apply since 2026-11-06T15:00:00Z pid %d", os.Getpid())
	check("held", procDir, live, line, "")
	empty := t.TempDir()
	check("no proc", empty, unknown, "", "no "+filepath.Join(empty, "self", "fd")+" to find a lock's holder in")
	release()
	check("released, its holder alive", procDir, stale, "", "")
	os.WriteFile(state.Lock(), []byte(fmt.Sprintf("apply since 2026-11-01T00:00:00Z pid %d\n", deadPid(t))), 0o644)
	check("its holder gone", procDir, stale, "", "")
	os.WriteFile(state.Lock(), []byte("apply since 2026-11-01T00:00:00Z\n"), 0o644)
	check("no pid", procDir, unknown, "", state.Lock()+" names no pid")
}

// The claim: `pause --global` pauses every <state>, live or stale,
// saying so per swarm, and one already paused stays as it was; `resume
// --global` resumes each as the bare resume does; the slots' directory is
// no swarm's.
func TestSwarmPauseGlobal(t *testing.T) {
	t.Parallel()
	local := t.TempDir()
	sw := filepath.Join(local, "swarm")
	app := filepath.Join(sw, "example.com", "acme", "swarm-app")
	old := filepath.Join(sw, "example.com", "acme", "swarm-old")
	writeFile(t, filepath.Join(app, "qa-held"), "held 2026-11-06T14:00:00Z: test\n")
	writeFile(t, filepath.Join(old, "paused"), "paused 2026-11-09T00:38:18Z\n")
	writeFile(t, filepath.Join(old, "capacity"), "anthropic/env claude-fable-5-1 until resume: out of credits\n")
	os.MkdirAll(filepath.Join(sw, "credentials", "openai", "1"), 0o700)
	p := newPlatform(t, local)
	if err := p.run(SwarmPause, false, t.TempDir(), []string{GlobalFlag}, nil); err != nil {
		t.Fatalf("%v\n%s", err, p.stderr.String())
	}
	want := "acme/swarm-app on example.com:\n  Paused: no new member will launch (" + filepath.Join(app, "paused") + "); running members finish and are posted\n" +
		"acme/swarm-old on example.com:\n  Already paused since 2026-11-09T00:38:18Z\n"
	if p.stdout.String() != want {
		t.Errorf("pause:\n%s\nwant:\n%s", p.stdout.String(), want)
	}
	if b, _ := os.ReadFile(filepath.Join(app, "paused")); string(b) != "paused 2026-11-06T15:00:00Z\n" {
		t.Errorf("app's paused: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(old, "paused")); string(b) != "paused 2026-11-09T00:38:18Z\n" {
		t.Errorf("old's paused: %q", b)
	}
	if _, err := os.Stat(filepath.Join(sw, "credentials", "paused")); err == nil {
		t.Error("credentials/ paused")
	}
	if err := p.run(SwarmResume, false, t.TempDir(), []string{GlobalFlag}, nil); err != nil {
		t.Fatalf("%v\n%s", err, p.stderr.String())
	}
	want = "acme/swarm-app on example.com:\n  Resumed: members launch at the next pass\n  QA released\n" +
		"acme/swarm-old on example.com:\n  Resumed: members launch at the next pass\n  Capacity released: every model is tried again at the next pass\n"
	if p.stdout.String() != want {
		t.Errorf("resume:\n%s\nwant:\n%s", p.stdout.String(), want)
	}
	for _, f := range []string{filepath.Join(app, "paused"), filepath.Join(app, "qa-held"), filepath.Join(old, "paused"), filepath.Join(old, "capacity")} {
		if _, err := os.Stat(f); err == nil {
			t.Errorf("%s kept", f)
		}
	}
	os.RemoveAll(sw)
	if err := p.run(SwarmPause, false, t.TempDir(), []string{GlobalFlag}, nil); err != nil || p.stdout.String() != "No swarm on this machine ("+sw+" holds no swarm's state)\n" {
		t.Errorf("none: %v %q", err, p.stdout.String())
	}
}

// The claim of `pause --global`, its edges: --global with an issue,
// with --type, or on status with --waiting is usage, and writes
// nothing; a forge comment's `/swarm pause --global` is refused, so a
// comment acts on its own swarm alone.
func TestSwarmGlobalUsage(t *testing.T) {
	t.Parallel()
	local := t.TempDir()
	state := filepath.Join(local, "swarm", "example.com", "acme", "swarm-app")
	os.MkdirAll(state, 0o755)
	p := newPlatform(t, local)
	u := UsageError("")
	if err := p.run(SwarmPause, false, t.TempDir(), []string{GlobalFlag}, nil, "12"); !errors.As(err, &u) {
		t.Errorf("pause --global 12: %v", err)
	}
	if err := p.run(SwarmResume, false, t.TempDir(), []string{GlobalFlag}, []Value{{Flag: typeFlag, Value: "direction"}}); !errors.As(err, &u) {
		t.Errorf("resume --global --type: %v", err)
	}
	if err := p.run(SwarmStatus, true, t.TempDir(), []string{GlobalFlag, WaitingFlag}, nil); !errors.As(err, &u) {
		t.Errorf("status --global --waiting: %v", err)
	}
	if _, err := os.Stat(filepath.Join(state, "paused")); err == nil {
		t.Error("paused by a usage error")
	}
	var out bytes.Buffer
	if err := runComment(&Context{Stderr: &out}, nil, 1, []string{"pause", "--global"}, &out); err == nil ||
		err.Error() != "Error: swarm: usage: /swarm pause [--type <type>] (on the issue or its pull request)" {
		t.Errorf("a comment's --global: %v", err)
	}
}
