package cmd

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	iofs "io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"daisy/internal/env"
	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/reconcile"
	"daisy/internal/swarm/runner"
	"daisy/internal/swarm/state"
	"daisy/internal/verb"
)

// The platform view (docs/swarm.md section 11, The platform view;
// decision 194): `--global` on status, pause and resume acts on every
// swarm whose <state> is under $DAISY_LOCAL/swarm, from anywhere, reading
// this machine alone: no clone is needed, no secret is read and the forge
// is never called.

// GlobalFlag is status's, pause's and resume's host-wide form.
const GlobalFlag = "--global"

// procDir is where a lock's holder is looked for (applyHolds).
const procDir = "/proc"

// The three words a swarm's liveness takes.
const (
	live    = reconcile.ApplyLive
	stale   = reconcile.ApplyStale
	unknown = reconcile.ApplyUnknown
)

// machine is env.Machine in c, the verb's start when it finds no swarm.
func machine(c *Context) error {
	m, err := env.Machine(c.Ops)
	if err != nil {
		return err
	}
	c.Env = m
	return nil
}

// platformReport is `swarm status --global`'s report.
type platformReport struct {
	Dir    string          `json:"dir"`
	Swarms []platformSwarm `json:"swarms"`
	// Reserved is the live swarms' max_members summed, ReservedBy how
	// many live swarms it sums, ReservedUnknown how many live swarms'
	// reservation could not be read.
	Reserved        int `json:"reserved"`
	ReservedBy      int `json:"reserved_by"`
	ReservedUnknown int `json:"reserved_unknown"`
	// Running is every container on the host carrying daisy.swarm, null
	// with RunningError when docker cannot be reached; Unlisted those of
	// them no listed swarm's.
	Running      *int                 `json:"running"`
	RunningError *string              `json:"running_error"`
	Unlisted     int                  `json:"unlisted"`
	Credentials  []platformCredential `json:"credentials"`
	verb.Warned
}

// platformSwarm is one <state>: its swarm, whether an apply holds its
// lock (Apply: live, stale or unknown, Holder the lock's line when live,
// Why the reason when unknown), its reservation (null with
// ReservationUnknown when unread), its running members (null when docker
// cannot be reached), its pause and its waits.
type platformSwarm struct {
	Repository         string                   `json:"repository"`
	Host               string                   `json:"host"`
	State              string                   `json:"state"`
	Apply              string                   `json:"apply"`
	Holder             *string                  `json:"holder"`
	Why                *string                  `json:"why"`
	Reservation        *int                     `json:"reservation"`
	ReservationUnknown *string                  `json:"reservation_unknown"`
	Running            []reconcile.StatusMember `json:"running"`
	Paused             *reconcile.StatusSince   `json:"paused"`
	Waits              []string                 `json:"waits"`
}

// platformCredential is a login slot of the host's: busy (null when
// docker cannot be reached) and by whose container, and whether it holds
// a login.
type platformCredential struct {
	Credential string  `json:"credential"`
	Busy       *bool   `json:"busy"`
	By         *string `json:"by"`
	NoLogin    bool    `json:"no_login"`
}

// swarmStatusGlobal is `daisy swarm status --global`.
func swarmStatusGlobal(c *Context) error {
	if c.Flag(WaitingFlag) {
		return UsageError("--waiting reads each swarm's forge; --global reads none: give it in a swarm's clone")
	}
	if err := machine(c); err != nil {
		return err
	}
	return verb.PrintReport(c, func() (*platformReport, error) { return readPlatform(c, procDir) }, func(r *platformReport) { writePlatform(c.Stdout, r) })
}

// readPlatform reads the platform's report, a lock's holder looked for
// under proc.
func readPlatform(c *Context, proc string) (*platformReport, error) {
	o := c.Ops
	fs := o.FS()
	r := &platformReport{Dir: filepath.Join(c.Env.Local, "swarm"), Swarms: []platformSwarm{}, Credentials: []platformCredential{}}
	states, err := stateDirs(fs, r.Dir)
	if err != nil {
		return nil, fmt.Errorf("Error: swarm: %v", err)
	}
	dir, err := o.Getwd()
	if err != nil {
		dir = c.Env.Local
	}
	all, derr := runner.Docker{O: o, Dir: dir}.Running()
	if derr != nil {
		msg := derr.Error()
		r.RunningError = &msg
	} else {
		n := len(all)
		r.Running = &n
	}
	listed := 0
	for _, st := range states {
		rel, _ := filepath.Rel(r.Dir, string(st))
		host, repo, _ := strings.Cut(filepath.ToSlash(rel), "/")
		s := platformSwarm{Repository: repo, Host: host, State: string(st), Waits: []string{}}
		var holder, why string
		s.Apply, holder, why = liveness(fs, proc, st)
		if holder != "" {
			s.Holder = &holder
		}
		if why != "" {
			s.Why = &why
		}
		if n, why := reservation(fs, st, c.Env.Local); why != "" {
			s.ReservationUnknown = &why
		} else {
			s.Reservation = &n
		}
		if derr == nil {
			s.Running = reconcile.Members(all, repo)
			listed += len(s.Running)
		}
		w, err := reconcile.ReadStateWaits(fs, st)
		if err != nil {
			return nil, fmt.Errorf("Error: swarm: %s: %v", st, err)
		}
		s.Paused, s.Waits = w.State.Paused, waits(w)
		if s.Apply == live {
			if s.Reservation != nil {
				r.Reserved += *s.Reservation
				r.ReservedBy++
			} else {
				r.ReservedUnknown++
			}
		}
		r.Swarms = append(r.Swarms, s)
	}
	if r.Running != nil {
		r.Unlisted = *r.Running - listed
	}
	if r.Credentials, err = slots(fs, filepath.Join(r.Dir, "credentials"), all, derr == nil); err != nil {
		return nil, fmt.Errorf("Error: swarm: %v", err)
	}
	return r, nil
}

// applyHolds is whether an apply holds state's lock now, read without
// taking it (taking it for a moment could make an apply starting then
// refuse, decision 133): the lock file names its holder's pid, as Lock
// writes it, `<holder> pid <pid>`, and the swarm is live while that
// process holds the file open, as apply holds it for its life (its
// /proc/<pid>/fd links to it); stale with no lock file, a pid no process
// has, or a process that does not hold it (a pid used again); unknown,
// and why, when the platform has no <proc>/self/fd or the holder's
// descriptors cannot be read. holder is the lock's line when live.
func applyHolds(fs ops.FS, proc string, state state.Dir) (word, holder, why string) {
	lock := state.Lock()
	b, err := fs.ReadFile(lock)
	if errors.Is(err, iofs.ErrNotExist) {
		return stale, "", ""
	}
	if err != nil {
		return unknown, "", err.Error()
	}
	line := reconcile.FirstLine(b)
	pid := 0
	if i := strings.LastIndex(line, " pid "); i >= 0 {
		pid, _ = strconv.Atoi(line[i+len(" pid "):])
	}
	if pid <= 0 {
		return unknown, "", lock + " names no pid"
	}
	if _, err := fs.ReadDir(filepath.Join(proc, "self", "fd")); err != nil {
		return unknown, "", "no " + filepath.Join(proc, "self", "fd") + " to find a lock's holder in"
	}
	fds := filepath.Join(proc, strconv.Itoa(pid), "fd")
	entries, err := fs.ReadDir(fds)
	if errors.Is(err, iofs.ErrNotExist) {
		return stale, "", ""
	}
	if err != nil {
		return unknown, "", err.Error()
	}
	target, err := fs.EvalSymlinks(lock)
	if err != nil {
		return unknown, "", err.Error()
	}
	for _, e := range entries {
		if l, err := fs.Readlink(filepath.Join(fds, e.Name())); err == nil && l == target {
			return live, line, ""
		}
	}
	return stale, "", ""
}

// reservation is the max_members of the swarm.json in the clone
// <state>/clone records, read when it is a clone of that swarm now
// (swarm list's check); else why it is unknown.
func reservation(fs ops.FS, state state.Dir, local string) (int, string) {
	clone := recordedClone(fs, state, local)
	switch {
	case clone == nil:
		return 0, "clone not recorded"
	case !clone.Current:
		return 0, "clone " + clone.Path + " is not a clone of it now"
	}
	cfg, _, err := declare.Load(fs, clone.Path)
	if err != nil {
		return 0, err.Error()
	}
	if cfg.MaxMembers < 1 {
		return 0, declare.File(clone.Path) + " declares no max_members"
	}
	return cfg.MaxMembers, ""
}

// waits is a swarm's waits as the text and JSON name them, in <state>'s
// order (section 2): the restart asked for, the owner's batch and the QA
// held, each model unavailable, each base unchecked.
func waits(w reconcile.StateWaits) []string {
	out := []string{}
	s := w.State
	if s.RestartRequestedAt != nil {
		out = append(out, "restart requested at "+*s.RestartRequestedAt)
	}
	if h := s.OwnerHeld; h != nil {
		line := "owner batch held: " + h.Reason
		if len(h.Waits) > 0 {
			line += " (released once " + reconcile.AreClosed(h.Waits) + ")"
		}
		out = append(out, line)
	}
	if h := s.QAHeld; h != nil {
		out = append(out, "qa held: "+h.Reason)
	}
	for _, u := range w.Unavailable {
		out = append(out, "unavailable "+u)
	}
	for _, m := range w.MainUnchecked {
		out = append(out, "main unchecked "+m)
	}
	return out
}

// slots is every login slot under dir, `<provider>/<j>`, and every one a
// running container's daisy.credential label names: busy when one does,
// with its daisy.swarm label, when read is set (docker answered).
func slots(fs ops.FS, dir string, all []runner.Running, read bool) ([]platformCredential, error) {
	type key struct {
		provider string
		j        int
	}
	found := map[key]bool{}
	providers, err := fs.ReadDir(dir)
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return nil, err
	}
	for _, p := range providers {
		if !p.IsDir() {
			continue
		}
		entries, err := fs.ReadDir(filepath.Join(dir, p.Name()))
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if j, err := strconv.Atoi(e.Name()); e.IsDir() && err == nil && j > 0 {
				found[key{p.Name(), j}] = true
			}
		}
	}
	by := map[key]string{}
	for _, r := range all {
		provider, num, ok := strings.Cut(r.Credential, "/")
		if j, err := strconv.Atoi(num); ok && err == nil {
			found[key{provider, j}] = true
			by[key{provider, j}] = r.Swarm
		}
	}
	keys := make([]key, 0, len(found))
	for k := range found {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b key) int { return cmp.Or(cmp.Compare(a.provider, b.provider), cmp.Compare(a.j, b.j)) })
	out := []platformCredential{}
	for _, k := range keys {
		cred := platformCredential{Credential: k.provider + "/" + strconv.Itoa(k.j)}
		fi, err := fs.Lstat(filepath.Join(dir, k.provider, strconv.Itoa(k.j), "auth.json"))
		cred.NoLogin = err != nil || !fi.Mode().IsRegular() || fi.Size() == 0
		if read {
			s, busy := by[k]
			cred.Busy = &busy
			if busy {
				cred.By = &s
			}
		}
		out = append(out, cred)
	}
	return out, nil
}

// writePlatform writes the platform's report as text (docs/swarm.md
// section 11, The platform view).
func writePlatform(out io.Writer, r *platformReport) {
	fmt.Fprintf(out, "Platform: %s\n", r.Dir)
	if len(r.Swarms) == 0 {
		fmt.Fprintln(out, "  no swarm's state")
	}
	for _, s := range r.Swarms {
		fields := []string{}
		switch s.Apply {
		case live:
			fields = append(fields, "live ("+*s.Holder+")")
		case stale:
			fields = append(fields, "stale (no apply holds its lock)")
		default:
			fields = append(fields, "unknown whether an apply runs ("+*s.Why+")")
		}
		if s.Reservation != nil {
			fields = append(fields, "reserves "+strconv.Itoa(*s.Reservation))
		} else {
			fields = append(fields, "reserves unknown ("+*s.ReservationUnknown+")")
		}
		switch {
		case s.Running == nil:
			fields = append(fields, "running unknown")
		case len(s.Running) == 0:
			fields = append(fields, "running 0")
		default:
			ms := make([]string, len(s.Running))
			for i, m := range s.Running {
				ms[i] = fmt.Sprintf("#%d %s", m.Issue, m.Role)
			}
			fields = append(fields, fmt.Sprintf("running %d: %s", len(s.Running), strings.Join(ms, ", ")))
		}
		if p := s.Paused; p != nil && p.Reason != "" {
			fields = append(fields, "paused since "+p.Since+": "+p.Reason)
		} else if p != nil {
			fields = append(fields, "paused since "+p.Since)
		} else {
			fields = append(fields, "not paused")
		}
		fmt.Fprintf(out, "  %s on %s: %s\n", s.Repository, s.Host, strings.Join(fields, "; "))
		if len(s.Waits) > 0 {
			fmt.Fprintf(out, "    waits: %s\n", strings.Join(s.Waits, "; "))
		}
	}
	line := fmt.Sprintf("Reserved: %d by %s", r.Reserved, verb.Plural(r.ReservedBy, "live swarm", "live swarms"))
	if r.ReservedUnknown > 0 {
		line += fmt.Sprintf(", and %s unknown", verb.Plural(r.ReservedUnknown, "live swarm's reservation", "live swarms' reservations"))
	}
	if r.Running != nil {
		line += fmt.Sprintf("; running %d", *r.Running)
		if r.Unlisted > 0 {
			line += fmt.Sprintf(" (%d of no swarm listed)", r.Unlisted)
		}
	} else {
		line += "; running unknown (" + *r.RunningError + ")"
	}
	fmt.Fprintln(out, line)
	if len(r.Credentials) == 0 {
		fmt.Fprintln(out, "Credentials: no login slot")
	} else {
		fmt.Fprintln(out, "Credentials:")
	}
	for _, k := range r.Credentials {
		var state string
		switch {
		case k.Busy == nil:
			state = "unknown"
		case *k.Busy:
			state = "busy: " + *k.By
		default:
			state = "free"
		}
		if k.NoLogin {
			state += ", no login"
		}
		fmt.Fprintf(out, "  %s %s\n", k.Credential, state)
	}
	fmt.Fprintln(out, "Waiting for you: not read (the forge's): daisy swarm status --waiting in a swarm's clone")
}

// holdGlobal is `daisy swarm pause --global` and `resume --global`: every
// <state> under $DAISY_LOCAL/swarm, live or stale, paused or resumed as
// the bare verb pauses or resumes its own, one swarm's lines after
// another's, each headed by its name.
func holdGlobal(c *Context, pause bool) error {
	verbName := "resume"
	if pause {
		verbName = "pause"
	}
	if len(c.Args) > 0 {
		return UsageError(GlobalFlag + " acts on every swarm; an issue is one swarm's: give swarm " + verbName + " <n> in its clone")
	}
	if _, ok := c.Value(typeFlag); ok {
		return UsageError(GlobalFlag + " records no intervention; --type records one swarm's, in its clone")
	}
	if err := machine(c); err != nil {
		return err
	}
	dir := filepath.Join(c.Env.Local, "swarm")
	states, err := stateDirs(c.Ops.FS(), dir)
	if err != nil {
		return fmt.Errorf("Error: swarm: %v", err)
	}
	if len(states) == 0 {
		fmt.Fprintf(c.Stdout, "No swarm on this machine (%s holds no swarm's state)\n", dir)
		return nil
	}
	for _, st := range states {
		rel, _ := filepath.Rel(dir, string(st))
		host, repo, _ := strings.Cut(filepath.ToSlash(rel), "/")
		fmt.Fprintf(c.Stdout, "%s on %s:\n", repo, host)
		sub := *c
		sub.Stdout = &indented{w: c.Stdout}
		if pause {
			err = pauseState(&sub, st)
		} else {
			err = resumeState(&sub, st)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// indented writes each line it is given two spaces in.
type indented struct{ w io.Writer }

func (i *indented) Write(p []byte) (int, error) {
	text := strings.ReplaceAll(strings.TrimSuffix(string(p), "\n"), "\n", "\n  ")
	if _, err := io.WriteString(i.w, "  "+text+"\n"); err != nil {
		return 0, err
	}
	return len(p), nil
}
