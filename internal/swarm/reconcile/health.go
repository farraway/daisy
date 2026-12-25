package reconcile

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/runner"
	"daisy/internal/swarm/state"
)

// The health of a swarm (docs/swarm.md section 11, `daisy swarm health`;
// decision 203): what <state> and the host say of it, read with no forge
// call, no secret and no model, so it can be read every few minutes.
// A condition that needs no threshold and never clears by itself trips
// (the verb's exit 1); the rest is reported. No age is read: a stalled
// pass, no pass ended and a repeating error wait for their thresholds.

// The words a swarm's apply takes, as the platform view reads its lock:
// held by a process, not held, or not to be told from here.
const (
	ApplyLive    = "live"
	ApplyStale   = "stale"
	ApplyUnknown = "unknown"
)

// The tripping conditions' names, as `Health:` lists them.
const (
	HealthApplyNotRunning = "no apply"
	HealthNotCollected    = "run not collected"
	HealthOwnerHeld       = "owner held"
	HealthQAHeld          = "qa held"
	HealthNoModel         = "no model"
	HealthFaultPause      = "fault pause"
)

// Health is a swarm's conditions: those that trip, then those reported,
// each in the order ReadHealth reads them.
type Health struct {
	Trips   []HealthCondition `json:"trips"`
	Reports []HealthCondition `json:"reports"`
}

// HealthCondition is one condition: its name and what shows it.
type HealthCondition struct {
	Name   string `json:"name"`
	Detail string `json:"detail"`
}

// Tripped is whether any condition trips.
func (h Health) Tripped() bool { return len(h.Trips) > 0 }

// Line is `status`'s Health line's value: `ok`, or the tripped
// conditions' names, each once, ", " between them.
func (h Health) Line() string {
	var names []string
	for _, c := range h.Trips {
		if !slices.Contains(names, c.Name) {
			names = append(names, c.Name)
		}
	}
	if len(names) == 0 {
		return "ok"
	}
	return strings.Join(names, ", ")
}

func (h *Health) trip(name, detail string) { h.Trips = append(h.Trips, HealthCondition{name, detail}) }
func (h *Health) report(name, detail string) {
	h.Reports = append(h.Reports, HealthCondition{name, detail})
}

// HealthIn is what ReadHealth is given beside <state>, read by its
// caller: whether an apply holds the swarm's lock (Apply, one of the
// Apply words, Why when unknown), the declaration (nil, with ConfigWhy,
// when it cannot be read), and the running containers of its member
// images that carry no daisy.swarm label (Strays; StraysWhy when docker
// could not be read; Looked false when they were not looked for).
type HealthIn struct {
	Repo       string // the swarm's <owner>/<repo>
	Apply, Why string
	Config     *declare.Config
	ConfigWhy  string
	Looked     bool
	Strays     []runner.Imaged
	StraysWhy  string
}

// ReadHealth reads a swarm's health from <state> and in. It trips on: no
// apply holding the lock (read in the host's process namespace; one
// that cannot be told is reported); a run whose io/exit is older than
// the running pass's start once that pass is past its collection (a
// pass that should have collected it and did not); an owner hold that
// waits on no issue, and a QA hold, which only `swarm resume` releases;
// a role whose every entry is marked out of capacity on every
// credential it may take; a pause the swarm took on its faults. It
// reports: the maintainer's pause, an owner hold that waits on issues, a
// restart asked for, each capacity line, each stray container, and what
// it could not read.
func ReadHealth(fs ops.FS, st state.Dir, in HealthIn) (Health, error) {
	h := Health{Trips: []HealthCondition{}, Reports: []HealthCondition{}}
	pass := PassRecord(fs, st)
	switch in.Apply {
	case ApplyStale:
		detail := "no apply holds " + st.Lock()
		if pass != nil {
			detail += fmt.Sprintf(" (its last pass, since %s, stopped at %s)", pass.Since, pass.Reason)
		}
		h.trip(HealthApplyNotRunning, detail)
	case ApplyUnknown:
		h.report("apply", "cannot tell whether an apply runs: "+in.Why)
	}
	if err := notCollected(fs, st, pass, &h); err != nil {
		return h, err
	}
	notes := readStateNotes(fs, st, false)
	if o := notes.OwnerHeld; o != nil {
		if len(o.Waits) == 0 {
			h.trip(HealthOwnerHeld, fmt.Sprintf("since %s: %s; it waits on no issue, so only `swarm resume --owner` releases it", o.Since, o.Reason))
		} else {
			h.report("owner held", fmt.Sprintf("since %s: %s; released once %s", o.Since, o.Reason, AreClosed(o.Waits)))
		}
	}
	if q := notes.QAHeld; q != nil {
		h.trip(HealthQAHeld, fmt.Sprintf("since %s: %s; only `swarm resume --qa` releases it", q.Since, q.Reason))
	}
	capacity, err := ReadCapacity(fs, st)
	if err != nil {
		return h, err
	}
	if in.Config != nil {
		for _, line := range noModel(*in.Config, capacity) {
			h.trip(HealthNoModel, line)
		}
	}
	if p := notes.Paused; p != nil {
		if strings.HasPrefix(p.Reason, "swarm fault: ") {
			h.trip(HealthFaultPause, "paused since "+p.Since+": "+p.Reason+"; `swarm resume` lifts it")
		} else {
			detail := "since " + p.Since
			if p.Reason != "" {
				detail += ": " + p.Reason
			}
			h.report("paused", detail)
		}
	}
	if r := notes.RestartRequestedAt; r != nil {
		h.report("restart requested", "at "+*r)
	}
	for _, u := range capacity {
		h.report("capacity", u.String())
	}
	if in.Config == nil && in.ConfigWhy != "" {
		h.report("roles not read", in.ConfigWhy)
	}
	switch {
	case !in.Looked:
	case in.StraysWhy != "":
		h.report("containers not read", in.StraysWhy)
	default:
		for _, c := range in.Strays {
			h.report("stray container", StrayLine(c, in.Repo))
		}
	}
	return h, nil
}

// collecting is the steps of a pass up to and through its collection
// (section 11, A pass), and the drain of `--once`, which collects too: a
// pass at any other step has collected what had ended at its start.
var collecting = []string{"(2) running set", "(3) collection", "drain"}

// notCollected trips on each run whose io/exit, the member's status, is
// older than the running pass's start while that pass is past its
// collection and the run's record says it is not collected and has no
// step still running; with no running pass, or one still collecting, none
// is read.
func notCollected(fs ops.FS, st state.Dir, pass *StatusSince, h *Health) error {
	if pass == nil || slices.Contains(collecting, pass.Reason) {
		return nil
	}
	start, err := time.Parse(time.RFC3339, pass.Since)
	if err != nil {
		return nil
	}
	runs, err := Runs(fs, st)
	if err != nil {
		return err
	}
	slices.SortFunc(runs, func(a, b Run) int { return strings.Compare(filepath.Base(a.Dir), filepath.Base(b.Dir)) })
	for _, r := range runs {
		if _, ok := r.exitStatus(fs); !ok {
			continue
		}
		fi, err := fs.Lstat(filepath.Join(r.Dir, "io", "exit"))
		if err != nil || !fi.ModTime().Before(start) {
			continue
		}
		res, err := r.Result(fs)
		if err != nil {
			return err
		}
		if res.Collected() {
			continue
		}
		// A worker run is collected once its check has ended, however
		// many passes that takes (collect).
		if step, _ := pending(res); step != "" {
			continue
		}
		h.trip(HealthNotCollected, fmt.Sprintf("%s exited at %s, before the running pass's start (%s), which is at %s", filepath.Base(r.Dir), stamp(fi.ModTime()), pass.Since, pass.Reason))
	}
	return nil
}

// noModel is a line per role, and per role and by_label entry, whose
// every entry of its chain is marked out of capacity on every credential
// it may take (section 7.10, The fallback): no model is left to it until
// a mark's reset or `swarm resume --capacity`. A token budget reached or
// a slot taken is no mark: it clears by itself.
func noModel(cfg declare.Config, capacity []Unavailable) []string {
	var out []string
	for _, role := range cfg.DeclaredRoles() {
		p := cfg.Personas[role]
		type line struct {
			name  string
			chain []declare.Entry
		}
		lines := []line{{string(role), p.Entries()}}
		for _, b := range p.ByLabel {
			lines = append(lines, line{string(role) + " on " + b.Label, p.Chain([]string{b.Label})})
		}
		for _, l := range lines {
			var whys []string
			for _, e := range l.chain {
				why, marked := markedOut(cfg, e, capacity)
				if !marked {
					whys = nil
					break
				}
				whys = append(whys, why)
			}
			if whys != nil {
				out = append(out, l.name+": "+strings.Join(whys, "; "))
			}
		}
	}
	return out
}

// markedOut is whether a line of capacity names e's model on every
// credential of its provider e may take, and those lines.
func markedOut(cfg declare.Config, e declare.Entry, capacity []Unavailable) (string, bool) {
	key := cfg.Keys[e.Provider]
	var creds []string
	switch {
	case key.Env != nil:
		creds = []string{e.Provider + "/env"}
	case key.Slots != nil:
		for _, j := range mayTake(e, *key.Slots) {
			creds = append(creds, e.Provider+"/"+strconv.Itoa(j))
		}
	}
	if len(creds) == 0 {
		return "", false
	}
	var why []string
	for _, cred := range creds {
		i := slices.IndexFunc(capacity, func(u Unavailable) bool { return u.Credential == cred && u.Model == e.Model })
		if i < 0 {
			return "", false
		}
		why = append(why, fmt.Sprintf("%s %s unavailable until %s", cred, e.Model, capacity[i].Until))
	}
	return strings.Join(why, ", "), true
}
