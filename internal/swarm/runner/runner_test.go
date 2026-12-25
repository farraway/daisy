package runner

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/provider"
)

// codexLogin and grokLogin are the slot login hints of the adapter table
// (section 8).
var codexLogin, grokLogin = provider.Providers["openai"].LoginHint, provider.Providers["xai"].LoginHint

func member() Spec {
	return Spec{Name: "daisy-swarm.acme.app.3.architect.1", Label: "acme/app#3/architect", User: "1000:1000",
		Mounts: []Mount{{Src: "/s/runs/3-architect-1/work", Dst: "/work"}, {Src: "/s/runs/3-architect-1/io", Dst: "/work/.swarm"},
			{Src: "/ws/docs", Dst: "/resources/docs", ReadOnly: true}},
		Workdir: "/work/app", Image: "daisy-member-app:2", Argv: []string{"claude", "-p"}}
}

// Section 7.2's two argvs: the member with an env credential, with a
// slot, detached (section 7.10, rule 2), and the check, keyless and
// without a network.
func TestArgs(t *testing.T) {
	env := member()
	env.EnvVar, env.EnvValue = "CLAUDE_CODE_OAUTH_TOKEN", "sk-secret"
	head := []string{"run", "--detach", "--rm", "--pull", "never", "--name", "daisy-swarm.acme.app.3.architect.1", "--label", "daisy.swarm=acme/app#3/architect",
		"--user", "1000:1000", "--security-opt", "no-new-privileges", "--stop-timeout", "30"}
	mounts := []string{"--mount", "type=bind,src=/s/runs/3-architect-1/work,dst=/work", "--mount", "type=bind,src=/s/runs/3-architect-1/io,dst=/work/.swarm",
		"--mount", "type=bind,src=/ws/docs,dst=/resources/docs,readonly", "--workdir", "/work/app", "daisy-member-app:2", "claude", "-p"}
	cat := func(parts ...[]string) []string {
		var out []string
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	if got, want := env.Args(), cat(head, []string{"--env-file", "/dev/stdin"}, mounts); !reflect.DeepEqual(got, want) {
		t.Errorf("env member:\n got %q\nwant %q", got, want)
	}
	if strings.Contains(strings.Join(env.Args(), " "), "sk-secret") {
		t.Error("the env value is on the argv")
	}
	slot := member()
	slot.Credential, slot.Slot, slot.Home = "openai/2", "/l/swarm/credentials/openai/2", "CODEX_HOME"
	if got, want := slot.Args(), cat(head, []string{"--label", "daisy.credential=openai/2", "--mount", "type=bind,src=/l/swarm/credentials/openai/2,dst=/credential",
		"--env", "CODEX_HOME=/credential"}, mounts); !reflect.DeepEqual(got, want) {
		t.Errorf("slot member:\n got %q\nwant %q", got, want)
	}
	slot.Credential, slot.Slot, slot.Home = "xai/1", "/l/swarm/credentials/xai/1", "GROK_HOME"
	if got, want := slot.Args(), cat(head, []string{"--label", "daisy.credential=xai/1", "--mount", "type=bind,src=/l/swarm/credentials/xai/1,dst=/credential",
		"--env", "GROK_HOME=/credential"}, mounts); !reflect.DeepEqual(got, want) {
		t.Errorf("xai slot member:\n got %q\nwant %q", got, want)
	}
	check := Spec{Name: "daisy-swarm.acme.app.3.check.1", Label: "acme/app#3/check", User: "1000:1000", Network: "none",
		Mounts: []Mount{{Src: "/s/runs/3-worker-1/check", Dst: "/job/work/app"}}, Workdir: "/job/work/app", Image: "daisy-member-app:2", Argv: []string{"make", "check"}}
	want := []string{"run", "--detach", "--rm", "--pull", "never", "--name", "daisy-swarm.acme.app.3.check.1", "--label", "daisy.swarm=acme/app#3/check",
		"--user", "1000:1000", "--security-opt", "no-new-privileges", "--stop-timeout", "30", "--network", "none",
		"--mount", "type=bind,src=/s/runs/3-worker-1/check,dst=/job/work/app", "--workdir", "/job/work/app", "daisy-member-app:2", "make", "check"}
	if got := check.Args(); !reflect.DeepEqual(got, want) {
		t.Errorf("check:\n got %q\nwant %q", got, want)
	}
	// With a dependency step: its container on the default network, the
	// cache read-write; the check's offline, the cache read-only; both
	// given the step's environment, one --env each, in order.
	depsEnv := []string{"GOFLAGS=-modcacherw", "GOMODCACHE=/deps/go/mod"}
	deps := Spec{Name: "daisy-swarm.acme.app.3.deps.1", Label: "acme/app#3/deps", User: "1000:1000", Env: depsEnv,
		Mounts: []Mount{{Src: "/s/runs/3-worker-1/check", Dst: "/job/work/app", ReadOnly: true}, {Src: "/s/deps/app", Dst: "/deps"}}, Workdir: "/job/work/app", Image: "daisy-member-app:2", Argv: []string{"go", "mod", "download"}}
	want = []string{"run", "--detach", "--rm", "--pull", "never", "--name", "daisy-swarm.acme.app.3.deps.1", "--label", "daisy.swarm=acme/app#3/deps",
		"--user", "1000:1000", "--security-opt", "no-new-privileges", "--stop-timeout", "30", "--env", "GOFLAGS=-modcacherw", "--env", "GOMODCACHE=/deps/go/mod",
		"--mount", "type=bind,src=/s/runs/3-worker-1/check,dst=/job/work/app,readonly", "--mount", "type=bind,src=/s/deps/app,dst=/deps", "--workdir", "/job/work/app", "daisy-member-app:2", "go", "mod", "download"}
	if got := deps.Args(); !reflect.DeepEqual(got, want) {
		t.Errorf("deps:\n got %q\nwant %q", got, want)
	}
	check.Env = depsEnv
	check.Mounts = append(check.Mounts, Mount{Src: "/s/deps/app", Dst: "/deps", ReadOnly: true})
	want = []string{"run", "--detach", "--rm", "--pull", "never", "--name", "daisy-swarm.acme.app.3.check.1", "--label", "daisy.swarm=acme/app#3/check",
		"--user", "1000:1000", "--security-opt", "no-new-privileges", "--stop-timeout", "30", "--network", "none", "--env", "GOFLAGS=-modcacherw", "--env", "GOMODCACHE=/deps/go/mod",
		"--mount", "type=bind,src=/s/runs/3-worker-1/check,dst=/job/work/app", "--mount", "type=bind,src=/s/deps/app,dst=/deps,readonly", "--workdir", "/job/work/app", "daisy-member-app:2", "make", "check"}
	if got := check.Args(); !reflect.DeepEqual(got, want) {
		t.Errorf("check after deps:\n got %q\nwant %q", got, want)
	}
	// With test services: the check on their network in place of none.
	check.Network = "daisy-swarm.acme.app.3.check.1"
	want[16] = "daisy-swarm.acme.app.3.check.1"
	if got := check.Args(); !reflect.DeepEqual(got, want) {
		t.Errorf("check with services:\n got %q\nwant %q", got, want)
	}
}

// A member's declared variables (repos[].env, x-daisy-env) never
// override its slot (section 7.2): a slot's `--env <home>=/credential`
// comes after every declared --env, so the last value for <home> is the
// slot's. One naming an env credential's variable is refused before a
// launch (decision 193), not here.
func TestArgsCredentialAfterDeclaredEnv(t *testing.T) {
	declared := []string{"CODEX_HOME=/elsewhere", "EXAMPLE_TEST_REDIS_URI=redis://redis:6379"}
	head := []string{"run", "--detach", "--rm", "--pull", "never", "--name", "daisy-swarm.acme.app.3.architect.1", "--label", "daisy.swarm=acme/app#3/architect",
		"--user", "1000:1000", "--security-opt", "no-new-privileges", "--stop-timeout", "30"}
	mounts := []string{"--mount", "type=bind,src=/s/runs/3-architect-1/work,dst=/work", "--mount", "type=bind,src=/s/runs/3-architect-1/io,dst=/work/.swarm",
		"--mount", "type=bind,src=/ws/docs,dst=/resources/docs,readonly", "--workdir", "/work/app", "daisy-member-app:2", "claude", "-p"}
	slot := member()
	slot.Env = declared
	slot.Credential, slot.Slot, slot.Home = "openai/2", "/l/swarm/credentials/openai/2", "CODEX_HOME"
	want := slices.Concat(head, []string{"--label", "daisy.credential=openai/2", "--mount", "type=bind,src=/l/swarm/credentials/openai/2,dst=/credential",
		"--env", "CODEX_HOME=/elsewhere", "--env", "EXAMPLE_TEST_REDIS_URI=redis://redis:6379",
		"--env", "CODEX_HOME=/credential"}, mounts)
	if got := slot.Args(); !reflect.DeepEqual(got, want) {
		t.Errorf("slot member:\n got %q\nwant %q", got, want)
	}
	// The check, with no credential, is given every declared variable.
	check := member()
	check.Env = declared
	if got, want := check.Args(), slices.Concat(head, []string{"--env", declared[0], "--env", declared[1]}, mounts); !reflect.DeepEqual(got, want) {
		t.Errorf("no credential:\n got %q\nwant %q", got, want)
	}
}

// appServices is a check's test services: mongo on tmpfs, redis with a
// command and an environment.
var appServices = Services{Network: "daisy-swarm.acme.app.3.check.1", Internal: true, List: []Service{
	{Name: "mongo", Image: "mongo:7", Tmpfs: []string{"/data/db"}, Ulimits: []string{"nofile=64000:64000"}},
	{Name: "redis", Image: "redis:7", Tmpfs: []string{"/a", "/b"}, Ulimits: []string{"core=0:0", "nproc=10:20"}, Env: []string{"A=1", "B=x y"}, Command: []string{"redis-server", "--save", ""}},
}}

// Section 7.2's services: the network, internal for a check, labelled
// with its name; each service detached on it alone, by its name, from a
// local image, never privileged, removed when stopped, its limits after
// its tmpfs paths and before its environment, each in its order.
func TestServicesArgs(t *testing.T) {
	if got, want := appServices.NetworkArgs(), []string{"network", "create", "--internal", "--label", "daisy.services=daisy-swarm.acme.app.3.check.1", "daisy-swarm.acme.app.3.check.1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("network:\n got %q\nwant %q", got, want)
	}
	worker := Services{Network: "daisy-swarm.acme.app.3.worker.1", List: appServices.List}
	if got, want := worker.NetworkArgs(), []string{"network", "create", "--label", "daisy.services=daisy-swarm.acme.app.3.worker.1", "daisy-swarm.acme.app.3.worker.1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("worker's network:\n got %q\nwant %q", got, want)
	}
	head := []string{"run", "--detach", "--rm", "--pull", "never", "--name", "daisy-swarm.acme.app.3.check.1.%s", "--label", "daisy.services=daisy-swarm.acme.app.3.check.1",
		"--network", "daisy-swarm.acme.app.3.check.1", "--network-alias", "%s", "--security-opt", "no-new-privileges"}
	args := func(name string, rest ...string) []string {
		var out []string
		for _, a := range head {
			out = append(out, strings.ReplaceAll(a, "%s", name))
		}
		return append(out, rest...)
	}
	if got, want := appServices.ServiceArgs(appServices.List[0]), args("mongo", "--tmpfs", "/data/db", "--ulimit", "nofile=64000:64000", "mongo:7"); !reflect.DeepEqual(got, want) {
		t.Errorf("mongo:\n got %q\nwant %q", got, want)
	}
	if got, want := appServices.ServiceArgs(appServices.List[1]), args("redis", "--tmpfs", "/a", "--tmpfs", "/b", "--ulimit", "core=0:0", "--ulimit", "nproc=10:20", "--env", "A=1", "--env", "B=x y", "redis:7", "redis-server", "--save", ""); !reflect.DeepEqual(got, want) {
		t.Errorf("redis:\n got %q\nwant %q", got, want)
	}
}

// Docker.Up makes the network, then starts each service in order; a
// service that cannot start (a missing image: --pull never) is named
// with docker's message and starts none after it. Down removes the
// network's containers and the network by their label, an apply's that
// died included, and with none removes nothing.
func TestDockerServices(t *testing.T) {
	var ran []string
	fail := ""
	o := &ops.Fake{ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
		line := name + " " + strings.Join(args, " ")
		ran = append(ran, line)
		switch {
		case fail != "" && strings.Contains(line, fail):
			return nil, []byte("docker: Error response from daemon: No such image: redis:7.\nSee 'docker run --help'.\n"), errors.New("exit status 125")
		case strings.HasPrefix(line, "docker ps "):
			return []byte("c1\nc2\n"), nil, nil
		case strings.HasPrefix(line, "docker network ls "):
			return []byte("n1\n"), nil, nil
		}
		return nil, nil, nil
	}}
	d := Docker{O: o, Dir: "/ws"}
	if err := d.Up(appServices); err != nil {
		t.Fatal(err)
	}
	want := []string{"docker " + strings.Join(appServices.NetworkArgs(), " "), "docker " + strings.Join(appServices.ServiceArgs(appServices.List[0]), " "), "docker " + strings.Join(appServices.ServiceArgs(appServices.List[1]), " ")}
	if !reflect.DeepEqual(ran, want) {
		t.Errorf("up:\n got %q\nwant %q", ran, want)
	}
	ran, fail = nil, "redis:7"
	if err := d.Up(appServices); err == nil || err.Error() != "redis: docker: Error response from daemon: No such image: redis:7." || len(ran) != 3 {
		t.Errorf("up with a missing image: %v, ran %q", err, ran)
	}
	ran, fail = nil, ""
	if err := d.Down(appServices.Network); err != nil {
		t.Fatal(err)
	}
	label := "label=daisy.services=daisy-swarm.acme.app.3.check.1"
	want = []string{"docker ps --all --quiet --filter " + label, "docker rm --force c1 c2", "docker network ls --quiet --filter " + label, "docker network rm daisy-swarm.acme.app.3.check.1"}
	if !reflect.DeepEqual(ran, want) {
		t.Errorf("down:\n got %q\nwant %q", ran, want)
	}
	ran = nil
	o.ExecFn = func(dir, name string, args ...string) ([]byte, []byte, error) {
		ran = append(ran, name+" "+strings.Join(args, " "))
		return nil, nil, nil
	}
	if err := d.Down(appServices.Network); err != nil || len(ran) != 2 {
		t.Errorf("down with nothing up: %v, ran %q", err, ran)
	}
}

// blocked is a process that exits with code when released.
type blocked struct {
	release chan struct{}
	code    int
}

func (p *blocked) Wait() (int, error) { <-p.release; return p.code, nil }
func (p *blocked) Kill() error        { return nil }

// Docker.Start of a detached container (section 7.10, rule 2) runs
// `docker run --detach` to its end, the env value on its standard input
// only; Wait is `docker wait` on the container's name, and at the wall
// clock it stops the container by name and reports a timeout.
func TestDockerStartAndTheWallClock(t *testing.T) {
	var stdin string
	var started, execs []string
	var mu sync.Mutex // execs: docker wait runs beside the stop
	waited := make(chan struct{})
	fire := make(chan time.Time, 1)
	var asked time.Duration
	o := &ops.Fake{
		StartFn: func(dir, name string, in io.Reader, stdout, stderr io.Writer, args ...string) (ops.Process, error) {
			if in != nil {
				b, _ := io.ReadAll(in)
				stdin = string(b)
			}
			started = append(started, name+" "+strings.Join(args[:2], " "))
			io.WriteString(stdout, "0123abcd\n")
			p := &blocked{release: make(chan struct{})}
			close(p.release)
			return p, nil
		},
		AfterFn: func(d time.Duration) <-chan time.Time { asked = d; return fire },
		ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
			mu.Lock()
			execs = append(execs, name+" "+strings.Join(args, " "))
			mu.Unlock()
			if args[0] == "wait" {
				<-waited
				return []byte("137\n"), nil, nil
			}
			close(waited)
			return nil, nil, nil
		},
	}
	s := member()
	s.EnvVar, s.EnvValue = "CLAUDE_CODE_OAUTH_TOKEN", "sk-secret"
	c, err := Docker{O: o, Dir: "/ws"}.Start(s, 45*time.Minute, Warning{})
	if err != nil {
		t.Fatal(err)
	}
	if stdin != "CLAUDE_CODE_OAUTH_TOKEN=sk-secret\n" || !reflect.DeepEqual(started, []string{"docker run --detach"}) {
		t.Errorf("stdin %q, started %q", stdin, started)
	}
	fire <- time.Time{}
	exit, err := c.Wait()
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(execs)
	if asked != 45*time.Minute || !exit.TimedOut || !reflect.DeepEqual(execs, []string{"docker stop --time 30 daisy-swarm.acme.app.3.architect.1", "docker wait daisy-swarm.acme.app.3.architect.1"}) {
		t.Errorf("timer %v, exit %+v, execs %q", asked, exit, execs)
	}

	// Without a timeout: Wait returns once docker wait has, nothing
	// stopped; a container already gone (--rm) is no error.
	for _, gone := range []bool{false, true} {
		execs, stdin = nil, "none"
		o.ExecFn = func(dir, name string, args ...string) ([]byte, []byte, error) {
			execs = append(execs, name+" "+strings.Join(args, " "))
			if gone {
				return nil, []byte("Error response from daemon: No such container: daisy-swarm.acme.app.3.architect.1\n"), errors.New("exit status 1")
			}
			return []byte("0\n"), nil, nil
		}
		c, _ = Docker{O: o, Dir: "/ws"}.Start(member(), time.Hour, Warning{})
		exit, err = c.Wait()
		if err != nil || exit.TimedOut || !reflect.DeepEqual(execs, []string{"docker wait daisy-swarm.acme.app.3.architect.1"}) || stdin != "none" {
			t.Errorf("gone %v: exit %+v, err %v, execs %q, stdin %q", gone, exit, err, execs, stdin)
		}
	}
}

// A detached container docker cannot start (a missing image: `docker
// run --detach` exits 125) is Start's error, docker's first line in it:
// nothing started, nothing to wait for.
func TestDockerStartRefused(t *testing.T) {
	o := &ops.Fake{
		StartFn: func(dir, name string, in io.Reader, stdout, stderr io.Writer, args ...string) (ops.Process, error) {
			io.WriteString(stderr, "Unable to find image 'daisy-member-app:2' locally\ndocker: Error response from daemon: No such image\n")
			p := &blocked{release: make(chan struct{}), code: 125}
			close(p.release)
			return p, nil
		},
	}
	if _, err := (Docker{O: o, Dir: "/ws"}).Start(member(), time.Hour, Warning{}); err == nil || err.Error() != "docker run: exit 125: Unable to find image 'daisy-member-app:2' locally" {
		t.Errorf("err %v", err)
	}
}

// A stop that fails at the wall clock (the container gone already, --rm)
// is still a timeout, reported once docker wait has returned, never
// before.
func TestDockerStopFailingStillWaits(t *testing.T) {
	fire := make(chan time.Time, 1)
	returned, waited := make(chan struct{}), make(chan struct{})
	o := &ops.Fake{
		StartFn: func(dir, name string, in io.Reader, stdout, stderr io.Writer, args ...string) (ops.Process, error) {
			p := &blocked{release: make(chan struct{})}
			close(p.release)
			return p, nil
		},
		AfterFn: func(time.Duration) <-chan time.Time { return fire },
		ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
			if args[0] == "wait" {
				<-waited
				return []byte("137\n"), nil, nil
			}
			return nil, []byte("Error response from daemon: No such container"), errors.New("exit status 1")
		},
	}
	c, err := Docker{O: o, Dir: "/ws"}.Start(member(), time.Minute, Warning{})
	if err != nil {
		t.Fatal(err)
	}
	fire <- time.Time{}
	var exit Exit
	go func() { exit, err = c.Wait(); close(returned) }()
	select {
	case <-returned:
		t.Fatal("Wait returned before docker wait did")
	case <-time.After(50 * time.Millisecond):
	}
	close(waited)
	<-returned
	if err != nil || !exit.TimedOut {
		t.Errorf("exit %+v, err %v", exit, err)
	}
}

// Watch holds a container another process started to the deadline its
// run records (section 7.10, rule 2): a timer of the time left, then
// its stop and a timeout.
func TestDockerWatchStopsAtTheDeadline(t *testing.T) {
	now := time.Date(2026, 11, 6, 15, 0, 0, 0, time.UTC)
	fire := make(chan time.Time, 1)
	waited := make(chan struct{})
	var asked time.Duration
	var mu sync.Mutex
	var execs []string
	o := &ops.Fake{
		NowFn:   func() time.Time { return now },
		AfterFn: func(d time.Duration) <-chan time.Time { asked = d; return fire },
		ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
			mu.Lock()
			execs = append(execs, name+" "+strings.Join(args, " "))
			mu.Unlock()
			if args[0] == "wait" {
				<-waited
				return []byte("137\n"), nil, nil
			}
			close(waited)
			return nil, nil, nil
		},
	}
	c := Docker{O: o, Dir: "/ws"}.Watch("daisy-swarm.acme.app.3.architect.1", now.Add(20*time.Minute), Warning{})
	fire <- time.Time{}
	exit, err := c.Wait()
	slices.Sort(execs)
	if err != nil || !exit.TimedOut || asked != 20*time.Minute ||
		!reflect.DeepEqual(execs, []string{"docker stop --time 30 daisy-swarm.acme.app.3.architect.1", "docker wait daisy-swarm.acme.app.3.architect.1"}) {
		t.Errorf("exit %+v %v, timer %v, execs %q", exit, err, asked, execs)
	}
}

func TestDockerRunning(t *testing.T) {
	o := &ops.Fake{ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
		if got := name + " " + strings.Join(args, " "); got != `docker ps --filter label=daisy.swarm --format {{.Names}} {{.Label "daisy.swarm"}} {{.Label "daisy.credential"}}` {
			t.Errorf("exec %s", got)
		}
		return []byte("daisy-swarm.acme.app.3.adversary.1 acme/app#3/adversary openai/1\ndaisy-swarm.acme.app.4.check.2 acme/app#4/check \n"), nil, nil
	}}
	got, err := Docker{O: o}.Running()
	want := []Running{{"daisy-swarm.acme.app.3.adversary.1", "acme/app#3/adversary", "openai/1"}, {"daisy-swarm.acme.app.4.check.2", "acme/app#4/check", ""}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%+v %v", got, err)
	}
	o.ExecFn = func(string, string, ...string) ([]byte, []byte, error) {
		return nil, []byte("Cannot connect to the Docker daemon\n"), errors.New("exit status 1")
	}
	if _, err := (Docker{O: o}).Running(); err == nil || err.Error() != "docker: Cannot connect to the Docker daemon" {
		t.Errorf("%v", err)
	}
}

// slots is a credentials directory of n openai slots, each logged in.
func slots(t *testing.T, n int) string {
	dir := t.TempDir()
	for j := 1; j <= n; j++ {
		d := filepath.Join(dir, itoa(j))
		os.MkdirAll(filepath.Join(d, "sessions"), 0o700)
		os.WriteFile(filepath.Join(d, "auth.json"), []byte(`{"tokens":{"access_token":"`+strings.Repeat("a", 31)+itoa(j)+`","id":"short"}}`), 0o600)
		os.WriteFile(filepath.Join(d, "config.toml"), []byte("model = \"x\"\n"), 0o600)
	}
	return dir
}

func itoa(n int) string { return string(rune('0' + n)) }

// Section 7.1, step 4: the lowest free slot; the snapshot, a held lock and
// the running set read again under the lock each pass a slot over; none
// free; the slot cleared of all but auth.json, its secrets read.
func TestTakeSlot(t *testing.T) {
	fs := ops.Real().FS()
	dir := slots(t, 3)
	r := &Fake{}
	s, err := TakeSlot(fs, r, dir, "openai", []int{1, 2, 3}, codexLogin, "acme/app#3/adversary run 1", nil)
	if err != nil || s.J != 1 || s.Credential != "openai/1" {
		t.Fatalf("%+v %v", s, err)
	}
	if entries, _ := os.ReadDir(s.Dir); len(entries) != 1 || entries[0].Name() != "auth.json" {
		t.Errorf("slot 1 holds %v", entries)
	}
	if !reflect.DeepEqual(s.Secrets, []string{strings.Repeat("a", 31) + "1"}) {
		t.Errorf("secrets %q", s.Secrets)
	}
	// Slot 1's lock is held; slot 2 is busy in the snapshot; slot 3 busy
	// only in the running set read again.
	r.Others = []Running{{Name: "x", Swarm: "other/repo#1/adversary", Credential: "openai/3"}}
	if _, err := TakeSlot(fs, r, dir, "openai", []int{1, 2, 3}, codexLogin, "h", []Running{{Credential: "openai/2"}}); !errors.Is(err, ErrNoSlot) {
		t.Errorf("all busy: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "3.lock")); len(b) == 0 {
		t.Error("slot 3 was not locked before the re-read")
	}
	r.Others = nil
	s3, err := TakeSlot(fs, r, dir, "openai", []int{1, 2, 3}, codexLogin, "h", []Running{{Credential: "openai/2"}})
	if err != nil || s3.J != 3 {
		t.Fatalf("%+v %v", s3, err)
	}
	s3.Release()
	s.Release()
	if s, err := TakeSlot(fs, r, dir, "openai", []int{1, 2, 3}, codexLogin, "h", nil); err != nil || s.J != 1 {
		t.Errorf("after release: %+v %v", s, err)
	} else {
		s.Release()
	}
}

// An auth.json that is a link is *slot refused*; its target is untouched
// and the lock released.
func TestTakeSlotRefusesALink(t *testing.T) {
	fs := ops.Real().FS()
	dir := slots(t, 1)
	target := filepath.Join(t.TempDir(), "host-auth.json")
	os.WriteFile(target, []byte("{}"), 0o600)
	auth := filepath.Join(dir, "1", "auth.json")
	os.Remove(auth)
	os.Symlink(target, auth)
	_, err := TakeSlot(fs, &Fake{}, dir, "openai", []int{1}, codexLogin, "h", nil)
	var refused *SlotRefused
	if !errors.As(err, &refused) || err.Error() != "slot openai/1: auth.json is not a regular file" {
		t.Fatalf("%v", err)
	}
	if b, _ := os.ReadFile(target); string(b) != "{}" {
		t.Error("the link's target changed")
	}
	release, err := fs.Lock(filepath.Join(dir, "1.lock"), "x")
	if err != nil {
		t.Fatalf("the lock was kept: %v", err)
	}
	release()
}

// No directory for the provider (no login was ever made) is *slot
// refused* with the login's hint, as a slot directory without auth.json
// is (section 7.1, step 4).
func TestTakeSlotWithoutTheProviderDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "openai")
	_, err := TakeSlot(ops.Real().FS(), &Fake{}, dir, "openai", []int{1}, codexLogin, "h", nil)
	var refused *SlotRefused
	if !errors.As(err, &refused) || err.Error() != "slot openai/1: no login; run 'CODEX_HOME="+filepath.Join(dir, "1")+" codex login -c cli_auth_credentials_store=file'" {
		t.Fatalf("%v", err)
	}
}

// An xai slot without a login is refused with grok's own login line, its
// directory as GROK_HOME (section 8): an empty auth.json, and a slot
// directory grok's other files fill but auth.json is missing from.
func TestTakeSlotRefusesAnXAISlotWithoutALogin(t *testing.T) {
	dir := slots(t, 2)
	os.WriteFile(filepath.Join(dir, "1", "auth.json"), nil, 0o600)
	os.Remove(filepath.Join(dir, "2", "auth.json"))
	for j, d := range []string{filepath.Join(dir, "1"), filepath.Join(dir, "2")} {
		_, err := TakeSlot(ops.Real().FS(), &Fake{}, dir, "xai", []int{1, 2}, grokLogin, "h", []Running{{Credential: "xai/" + itoa(2-j)}})
		var refused *SlotRefused
		want := "slot xai/" + itoa(j+1) + ": no login; run 'GROK_HOME=" + d + " grok login --device-auth'"
		if !errors.As(err, &refused) || err.Error() != want {
			t.Errorf("slot %d: %v", j+1, err)
		}
	}
}

// docker reads --mount as a CSV record: a source holding a comma is quoted
// and adds no option of its own (a resource linked to `d,src=/etc`).
func TestMountSourceWithAComma(t *testing.T) {
	s := member()
	s.Mounts = append(s.Mounts, Mount{Src: "/ws/app/d,src=/etc", Dst: "/resources/app/docs", ReadOnly: true})
	args := s.Args()
	for i := range args {
		if args[i] != "--mount" || !strings.Contains(args[i+1], "/resources/app/docs") {
			continue
		}
		fields, err := csv.NewReader(strings.NewReader(args[i+1])).Read()
		src := ""
		for _, f := range fields {
			if k, v, _ := strings.Cut(f, "="); k == "src" {
				src = v
			}
		}
		if err != nil || src != "/ws/app/d,src=/etc" || len(fields) != 4 {
			t.Errorf("--mount %s: fields %q (%v)", args[i+1], fields, err)
		}
		return
	}
	t.Fatal("no resource mount")
}

// A warning is written once at its time while the container runs, and
// the wait goes on to the container's end (section 7.10, rule 5).
func TestDockerWarnsBeforeTheWallClock(t *testing.T) {
	timers := map[time.Duration]chan time.Time{36 * time.Minute: make(chan time.Time, 1), 45 * time.Minute: make(chan time.Time)}
	waited := make(chan struct{})
	o := &ops.Fake{
		StartFn: func(dir, name string, in io.Reader, stdout, stderr io.Writer, args ...string) (ops.Process, error) {
			p := &blocked{release: make(chan struct{})}
			close(p.release)
			return p, nil
		},
		AfterFn: func(d time.Duration) <-chan time.Time { return timers[d] },
		ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
			select { // the container ends once warned, or in a second without
			case <-waited:
			case <-time.After(time.Second):
			}
			return []byte("0\n"), nil, nil
		},
	}
	writes := 0
	c, err := Docker{O: o, Dir: "/ws"}.Start(member(), 45*time.Minute, Warning{After: 36 * time.Minute, Write: func() { writes++; close(waited) }})
	if err != nil {
		t.Fatal(err)
	}
	timers[36*time.Minute] <- time.Time{}
	exit, err := c.Wait()
	if err != nil || exit.TimedOut || writes != 1 {
		t.Errorf("exit %+v %v, %d writes", exit, err, writes)
	}
}

// The claim: ByImage finds a container of a member image whose tag has
// since moved, which `docker ps` shows by the image's id, by the name it
// was started with; one gone before it is inspected is left out, and any
// other refusal is the read's.
func TestDockerByImageAfterARebuild(t *testing.T) {
	old, gone := strings.Repeat("a", 64), strings.Repeat("b", 64)
	refusal := "Error response from daemon: No such container: " + gone
	var inspected []string
	o := &ops.Fake{ExecFn: func(_, _ string, args ...string) ([]byte, []byte, error) {
		id := args[len(args)-1]
		switch {
		case args[0] == "ps":
			return []byte(old + "\tsha256:" + strings.Repeat("1", 64) + "\t\t6 days ago\n" +
				gone + "\tsha256:" + strings.Repeat("2", 64) + "\t\t1 second ago\n" +
				strings.Repeat("c", 64) + "\tpostgres:16\t\t6 days ago\n"), nil, nil
		case args[0] == "inspect" && id == old:
			inspected = append(inspected, id)
			return []byte("daisy-member-example:9\n"), nil, nil
		}
		inspected = append(inspected, id)
		return nil, []byte(refusal + "\n"), errors.New("exit status 1")
	}}
	d := Docker{O: o}
	got, err := d.ByImage([]string{"daisy-member-example:9"})
	want := []Imaged{{ID: "aaaaaaaaaaaa", Image: "daisy-member-example:9", Up: "6 days ago"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%v\n got %+v\nwant %+v", err, got, want)
	}
	if !reflect.DeepEqual(inspected, []string{old, gone}) {
		t.Errorf("inspected %q", inspected)
	}
	refusal = "permission denied"
	if _, err := d.ByImage([]string{"daisy-member-example:9"}); err == nil || err.Error() != "docker: permission denied" {
		t.Errorf("a refused inspect: %v", err)
	}
}
