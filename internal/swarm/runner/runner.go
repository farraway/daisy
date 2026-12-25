// Package runner is the swarm's seam to Docker (docs/swarm.md sections
// 7.1, 7.2 and 13): one container per run, a member or a check, started
// with its argv and a wall clock, the running set read from `docker ps`,
// and the login slots a run takes. Docker is the real runner over
// Ops.Start and Ops.Exec; Fake records launches and answers with canned
// output. A check or a worker run may have a product's test services
// beside it (Services): a private network and a container per service.
package runner

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"daisy/internal/ops"
)

// Mount is one bind mount.
type Mount struct {
	Src, Dst string
	ReadOnly bool
}

// Spec is one container as section 7.2 writes it: a member, or with no
// credential, a check or a dependency step.
type Spec struct {
	Name, Label, User string // --name, the daisy.swarm label, --user uid:gid
	// Credential is a slot's `<provider>/<j>` and Slot its directory,
	// mounted at /credential, Home the variable that names the mount as
	// the CLI's home (CODEX_HOME, GROK_HOME); EnvVar and EnvValue an env
	// credential, read by docker from its standard input. At most one of
	// the two.
	Credential, Slot, Home string
	EnvVar, EnvValue       string
	// Network is the container's network: "" Docker's default bridge,
	// "none" the check's without test services, or the network of the
	// run's or check's test services (Services).
	Network string
	// Env is the repository's env, the dependency step's variables and
	// the test services' x-daisy-env, `<name>=<value>` each, one --env
	// each, in order, before a slot's home.
	Env            []string
	Mounts         []Mount
	Workdir, Image string
	Argv           []string
}

// Args is the `docker` argv, section 7.2's lines in order, the container
// detached (section 7.10, rule 2): its sh writes its output and its exit
// status to files, and no process holds its streams. It holds no secret
// value.
func (s Spec) Args() []string {
	a := []string{"run", "--detach", "--rm", "--pull", "never", "--name", s.Name, "--label", "daisy.swarm=" + s.Label, "--user", s.User,
		"--security-opt", "no-new-privileges", "--stop-timeout", "30"}
	if s.Network != "" {
		a = append(a, "--network", s.Network)
	}
	if s.EnvVar != "" {
		a = append(a, "--env-file", "/dev/stdin")
	}
	if s.Credential != "" {
		a = append(a, "--label", "daisy.credential="+s.Credential, "--mount", "type=bind,"+mountField("src", s.Slot)+","+mountField("dst", "/credential"))
	}
	// No declared variable overrides the credential (section 7.2): the
	// slot's home comes after them all, and one naming an env
	// credential's is refused before a launch (decision 193).
	for _, e := range s.Env {
		a = append(a, "--env", e)
	}
	if s.Credential != "" && s.Home != "" {
		a = append(a, "--env", s.Home+"=/credential")
	}
	for _, m := range s.Mounts {
		v := "type=bind," + mountField("src", m.Src) + "," + mountField("dst", m.Dst)
		if m.ReadOnly {
			v += ",readonly"
		}
		a = append(a, "--mount", v)
	}
	a = append(a, "--workdir", s.Workdir, s.Image)
	return append(a, s.Argv...)
}

// mountField is one key=value of docker's --mount, which docker reads as a
// CSV record: a value holding a comma or a quote is quoted, so a path can
// add no option of its own (`d,src=/etc`).
func mountField(key, value string) string {
	f := key + "=" + value
	if strings.ContainsAny(f, ",\"\r\n") {
		return `"` + strings.ReplaceAll(f, `"`, `""`) + `"`
	}
	return f
}

// Exit is how a container ended: whether the wall clock stopped it, its
// status and its streams being the files its sh wrote (section 7.10,
// rule 2).
type Exit struct{ TimedOut bool }

// Container is a started container; Wait returns once `docker wait` has.
type Container interface{ Wait() (Exit, error) }

// Warning is a member's warning before its wall clock (section 7.10,
// rule 5): After its start, or for one Watch holds after the call,
// while it still runs, its Wait calls Write once. A zero Warning warns
// nothing.
type Warning struct {
	After time.Duration
	Write func()
}

// Running is one container of `docker ps`: its name and its two labels.
type Running struct{ Name, Swarm, Credential string }

// Imaged is a running container of a member image (ByImage): its id,
// its image as docker names it, its daisy.swarm label ("" when it has
// none) and how long it has run, docker's words (`3 days ago`).
type Imaged struct{ ID, Image, Swarm, Up string }

// ImageName is image without its tag or digest: `daisy-member-example:9`
// and `daisy-member-example@sha256:…` are both `daisy-member-example`,
// and a registry's port (`host:5000/x:1`) is kept.
func ImageName(image string) string {
	image, _, _ = strings.Cut(image, "@")
	if i := strings.LastIndex(image, ":"); i > strings.LastIndex(image, "/") {
		image = image[:i]
	}
	return image
}

// OfImages is those of all whose image is one of images, any tag
// (ImageName), in all's order.
func OfImages(all []Imaged, images []string) []Imaged {
	names := map[string]bool{}
	for _, im := range images {
		names[ImageName(im)] = true
	}
	var out []Imaged
	for _, c := range all {
		if names[ImageName(c.Image)] {
			out = append(out, c)
		}
	}
	return out
}

// Services is a step's private network and a product's test services on
// it (section 7.2): Network names the network, which is the name of the
// container it is made for, and prefixes each service's container,
// `<Network>.<service>`; Internal gives it no route out (a check's). The
// network and the containers carry the label daisy.services=<Network>,
// not daisy.swarm: they are their check's or run's, never counted apart.
type Services struct {
	Network  string
	Internal bool
	List     []Service
}

// Service is one test service: its name, which is its address on the
// network, its image, its tmpfs paths, its limits
// (`<name>=<soft>:<hard>`), its environment (`<name>=<value>`) and its
// command, none for the image's own.
type Service struct {
	Name, Image                  string
	Tmpfs, Ulimits, Env, Command []string
}

// NetworkArgs is `docker network create`'s argv for s.
func (s Services) NetworkArgs() []string {
	a := []string{"network", "create"}
	if s.Internal {
		a = append(a, "--internal")
	}
	return append(a, "--label", "daisy.services="+s.Network, s.Network)
}

// ServiceArgs is the `docker run` argv of v on s's network: detached, on
// that network alone under v's name, from a local image, as its image's
// user, without new privileges, removed once stopped.
func (s Services) ServiceArgs(v Service) []string {
	a := []string{"run", "--detach", "--rm", "--pull", "never", "--name", s.Network + "." + v.Name, "--label", "daisy.services=" + s.Network,
		"--network", s.Network, "--network-alias", v.Name, "--security-opt", "no-new-privileges"}
	for _, t := range v.Tmpfs {
		a = append(a, "--tmpfs", t)
	}
	for _, u := range v.Ulimits {
		a = append(a, "--ulimit", u)
	}
	for _, e := range v.Env {
		a = append(a, "--env", e)
	}
	return append(append(a, v.Image), v.Command...)
}

// Runner starts containers, lists the running set and stops one.
type Runner interface {
	// Start runs s; timeout is its wall clock, at which it is stopped,
	// and warn its warning before it.
	Start(s Spec, timeout time.Duration, warn Warning) (Container, error)
	// Watch is a container another process started, by its name, held
	// to deadline: its Wait returns once it is gone, or at deadline,
	// when it is stopped (section 7.10, rule 2), warn given before it.
	Watch(name string, deadline time.Time, warn Warning) Container
	// Running is every container labelled daisy.swarm, of every swarm.
	Running() ([]Running, error)
	// Stop is `docker stop --time 30 <name>`: the wall clock's stop, and
	// an orphan's (section 7.7).
	Stop(name string) error
	// Up makes s's network and starts each of its services on it, in
	// order; on an error, what it made is left for Down.
	Up(s Services) error
	// Down removes the network's services and the network, whatever of
	// them exists (an apply's that died included); none is no error.
	Down(network string) error
	// ByImage is every running container whose image is one of images,
	// any tag, labelled or not (section 11, A pass, step 2).
	ByImage(images []string) ([]Imaged, error)
}

// Docker is the runner over the docker CLI.
type Docker struct {
	O   ops.Ops
	Dir string // where docker is run from
}

var _ Runner = Docker{}

// Start runs `docker run --detach` with the env credential on its
// standard input as one line, to its end, which is once the container has
// started: a status other than 0 is the error, docker's first line in it.
// Its Wait has a timer of timeout: when it fires, `docker stop --time 30`
// (section 7.2, the wall clock); and one of warn's After, when it writes
// the warning.
func (d Docker) Start(s Spec, timeout time.Duration, warn Warning) (Container, error) {
	var stdin io.Reader
	if s.EnvVar != "" {
		stdin = strings.NewReader(s.EnvVar + "=" + s.EnvValue + "\n")
	}
	var stdout, stderr bytes.Buffer
	p, err := d.O.Start(d.Dir, "docker", stdin, &stdout, &stderr, s.Args()...)
	if err != nil {
		return nil, err
	}
	code, err := p.Wait()
	if err == nil && code != 0 {
		msg, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
		err = fmt.Errorf("docker run: exit %d: %s", code, msg)
	}
	if err != nil {
		return nil, err
	}
	return &detached{d: d, name: s.Name, timeout: timeout, warn: warn}, nil
}

// Watch holds the container name until deadline, as one Start started:
// `docker wait`, and at deadline its stop.
func (d Docker) Watch(name string, deadline time.Time, warn Warning) Container {
	return &detached{d: d, name: name, timeout: deadline.Sub(d.O.Now()), warn: warn}
}

// detached is a container started `docker run --detach`.
type detached struct {
	d       Docker
	name    string
	timeout time.Duration
	warn    Warning
}

// Wait is `docker wait` on the container, and at the wall clock its stop,
// a timeout whatever it exits with, reported once docker wait has
// returned. A container already gone (--rm) is no error: what it wrote is
// in its run's directory.
func (c *detached) Wait() (Exit, error) {
	done := make(chan error, 1)
	go func() {
		_, stderr, err := c.d.O.Exec(c.d.Dir, "docker", "wait", c.name)
		if err != nil && strings.Contains(string(stderr), "No such container") {
			err = nil
		}
		if err != nil {
			msg, _, _ := strings.Cut(strings.TrimSpace(string(stderr)), "\n")
			err = fmt.Errorf("docker wait %s: %v %s", c.name, err, msg)
		}
		done <- err
	}()
	var warned <-chan time.Time
	if c.warn.Write != nil {
		warned = c.d.O.After(c.warn.After)
	}
	stop := c.d.O.After(c.timeout)
	for {
		select {
		case err := <-done:
			return Exit{}, err
		case <-warned:
			warned = nil
			c.warn.Write()
		case <-stop:
			c.d.Stop(c.name)
			<-done
			return Exit{TimedOut: true}, nil
		}
	}
}

// Stop sends the container its stop signal and, after 30 seconds, kills it.
func (d Docker) Stop(name string) error {
	if _, errb, err := d.O.Exec(d.Dir, "docker", "stop", "--time", "30", name); err != nil {
		return fmt.Errorf("docker stop %s: %v %s", name, err, strings.TrimSpace(string(errb)))
	}
	return nil
}

// Up runs `docker network create`, then `docker run --detach` for each
// service; a failure names the network or the service, with docker's
// first line of error (a missing image: `No such image: <image>`).
func (d Docker) Up(s Services) error {
	if _, err := d.docker(s.NetworkArgs()...); err != nil {
		return fmt.Errorf("network %s: %v", s.Network, err)
	}
	for _, v := range s.List {
		if _, err := d.docker(s.ServiceArgs(v)...); err != nil {
			return fmt.Errorf("%s: %v", v.Name, err)
		}
	}
	return nil
}

// Down removes, by their label, the network's containers (`docker rm
// --force`) and then the network.
func (d Docker) Down(network string) error {
	label := "label=daisy.services=" + network
	out, err := d.docker("ps", "--all", "--quiet", "--filter", label)
	if err == nil && len(strings.Fields(out)) > 0 {
		_, err = d.docker(append([]string{"rm", "--force"}, strings.Fields(out)...)...)
	}
	if err == nil {
		out, err = d.docker("network", "ls", "--quiet", "--filter", label)
	}
	if err == nil && len(strings.Fields(out)) > 0 {
		_, err = d.docker("network", "rm", network)
	}
	if err != nil {
		return fmt.Errorf("network %s: %v", network, err)
	}
	return nil
}

// docker runs one docker command; its error is docker's first line of
// error, else the exit's.
func (d Docker) docker(args ...string) (string, error) {
	stdout, stderr, err := d.O.Exec(d.Dir, "docker", args...)
	if err != nil {
		msg, _, _ := strings.Cut(strings.TrimSpace(string(stderr)), "\n")
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	return string(stdout), nil
}

// psFormat is the running set's columns: name, daisy.swarm, daisy.credential.
const psFormat = `{{.Names}} {{.Label "daisy.swarm"}} {{.Label "daisy.credential"}}`

// imagedFormat is ByImage's columns, tab-separated: id, image,
// daisy.swarm, running for.
const imagedFormat = "{{.ID}}\t{{.Image}}\t{{.Label \"daisy.swarm\"}}\t{{.RunningFor}}"

// ByImage is `docker ps` of every running container, read for those
// whose image is one of images, any tag (OfImages): one listing whatever
// the images, where `--filter ancestor=` takes one image and resolves its
// tag as it is now. Once a container's tag names another image (a member
// image rebuilt under it) or none, `docker ps` shows the image's id, so
// for such a container alone `docker inspect` reads the name it was
// started with; one gone by then is left out. A failure carries docker's
// first line of error.
func (d Docker) ByImage(images []string) ([]Imaged, error) {
	stdout, err := d.docker("ps", "--no-trunc", "--format", imagedFormat)
	if err != nil {
		return nil, fmt.Errorf("docker: %v", err)
	}
	var all []Imaged
	for _, line := range strings.Split(stdout, "\n") {
		f := strings.Split(line, "\t")
		if len(f) < 4 || f[0] == "" {
			continue
		}
		c := Imaged{ID: f[0], Image: f[1], Swarm: f[2], Up: f[3]}
		if strings.HasPrefix(c.Image, "sha256:") {
			name, err := d.docker("inspect", "--type", "container", "--format", "{{.Config.Image}}", c.ID)
			if err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "no such") {
					continue
				}
				return nil, fmt.Errorf("docker: %v", err)
			}
			c.Image = strings.TrimSpace(name)
		}
		c.ID = c.ID[:min(len(c.ID), 12)] // as `docker ps` shortens it
		all = append(all, c)
	}
	return OfImages(all, images), nil
}

// Running is `docker ps --filter label=daisy.swarm` (section 11, apply's
// pass, step 3); a failure carries docker's first line of error.
func (d Docker) Running() ([]Running, error) {
	stdout, err := d.docker("ps", "--filter", "label=daisy.swarm", "--format", psFormat)
	if err != nil {
		return nil, fmt.Errorf("docker: %v", err)
	}
	var out []Running
	for _, line := range strings.Split(stdout, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		r := Running{Name: f[0], Swarm: f[1]}
		if len(f) > 2 {
			r.Credential = f[2]
		}
		out = append(out, r)
	}
	return out, nil
}
