package reconcile

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
)

// isGated is the maintainer's flag's predicate (section 5): an issue with
// labels, of the job class class (ClassOf), waits for the maintainer when
// it carries one stage and that stage is a gate that is on and holds its
// class (proposal-posted with the triage gate and plan-0-posted with the
// plan gate for an architecture job, review-2-approved with the merge
// gate for both), or it carries swarm:blocked. `apply` sets the flag by
// it and `status`'s Waiting line lists by it, so the forge and the
// terminal agree.
func isGated(labels []string, g declare.Gates, class string) bool {
	stage, ok := StageOf(forge.Issue{Labels: labels})
	if !ok {
		return false
	}
	arch := class != Routine
	gate := map[string]bool{lifecycle.ProposalPosted: g.Triage && arch, lifecycle.PlanPosted: g.Plan && arch, lifecycle.ReviewApproved: g.Merge}[stage]
	return gate || slices.Contains(labels, lifecycle.Blocked)
}

// flags is pass step (8), the maintainer's flag (section 5): first, an
// open issue at the triage or plan gate (classGate) is read with its
// comments for its class, and a routine job's gate passed (autoPass);
// then every open issue is given lifecycle.Gated when Gated holds for its
// labels and class, with the gate note posted on it once the flag is on,
// and every other open issue carrying the flag cleared of it, one with no
// stage or two included, so an open issue carries the flag exactly when
// status lists it as waiting. A note is posted when the flag is added,
// and on an issue whose flag stayed on while it was gated again
// (regated), blocked since among them: one per gating event, and none
// for an event whose relabel failed until a later pass adds the flag.
// Every failure is a warning, and the pass goes on. It returns the open swarm issues it read,
// for the milestone step (nil when the read failed).
func (s *Swarm) flags() []forge.Issue {
	warn := func(format string, a ...any) { fmt.Fprintf(s.Err, "⚠ "+format+"\n", a...) }
	open, err := s.issues(forge.Open)
	swarm := slices.Clone(open)
	if err == nil {
		var flagged []forge.Issue
		if flagged, err = s.Forge.Issues(forge.Open, lifecycle.Gated); err == nil {
			for _, is := range flagged {
				if !slices.ContainsFunc(open, func(o forge.Issue) bool { return o.Number == is.Number }) {
					open = append(open, is)
				}
			}
		}
	}
	if err != nil {
		warn("gated: %v", err)
		return nil
	}
	slices.SortFunc(open, func(a, b forge.Issue) int { return a.Number - b.Number })
	for _, is := range open {
		labels, class := is.Labels, Architecture // the class decides only at a classGate
		var full *forge.Issue                    // is read with its comments, when it was
		if stage, gate := s.classGate(labels); gate != "" {
			read, err := s.Forge.Issue(is.Number)
			if err != nil {
				warn("#%d: class: %v", is.Number, err)
				continue
			}
			full = &read
			if class = ClassOf(read, s.SwarmLogin, s.Cfg.Trusted); class == Routine {
				if labels, err = s.autoPass(read, stage, gate); err != nil {
					warn("#%d: auto: %v", is.Number, err)
				}
			}
		}
		want := isGated(labels, s.Cfg.Gates, class)
		at := s.issueRef(is.Number)
		switch has := slices.Contains(labels, lifecycle.Gated); {
		case want && !has:
			if err := s.Forge.Relabel(at, "", lifecycle.Gated); err != nil {
				warn("#%d: gated: %v", is.Number, err)
				continue
			}
			fmt.Fprintf(s.Out, "#%d gated\n", is.Number)
			if err := s.gateNote(is.Number, open); err != nil {
				warn("#%d: gate note: %v", is.Number, err)
			}
		case want && has:
			if full == nil {
				read, err := s.Forge.Issue(is.Number)
				if err != nil {
					warn("#%d: gate note: %v", is.Number, err)
					continue
				}
				full = &read
			}
			if !s.regated(*full, labels) {
				continue
			}
			if err := s.gateNote(is.Number, open); err != nil {
				warn("#%d: gate note: %v", is.Number, err)
			}
		case !want && has:
			if err := clearFlag(s.Forge, at, labels, lifecycle.Gated, s.Out); err != nil {
				warn("#%d: gated: %v", is.Number, err)
			}
		}
	}
	return swarm
}

// gateHead is a gate note's line after its marker, naming the stage it
// gated (gateText).
var gateHead = regexp.MustCompile(`^\*\*reconciler:\*\* gated at (\S+): `)

// regated: is, flagged, was gated again since its newest gate note
// without the flag being cleared (section 5, one note per gating event):
// blocked, that note is not the blocked gate's (blocked while gated); not
// blocked and gated still at the stage its labels name, that note names
// another stage (a stage moved within one pass, or by hand with the flag
// left on), or is the blocked gate's (a block lifted at a gated stage,
// which `unblock` leaves flagged), or, at plan-0-posted, the architect
// posted a plan after it (a revision, after a comment or the round limit,
// T11). An issue with no gate note (its note refused, or the flag set by
// hand) is not.
func (s *Swarm) regated(is forge.Issue, labels []string) bool {
	note := newestGateNote(is, s.SwarmLogin)
	if note == nil {
		return false
	}
	if slices.Contains(labels, lifecycle.Blocked) {
		return !blockedGate(note.Body)
	}
	return regatedSince(is, labels, *note, s.SwarmLogin)
}

// newestGateNote is the newest of the swarm's gate notes on is, nil when
// it has none.
func newestGateNote(is forge.Issue, swarmLogin string) *forge.Comment {
	var note *forge.Comment
	for i, c := range is.Comments {
		if m, ok := Swarms(commentEntry(c), swarmLogin); ok && m.Kind == "gate" && (note == nil || !c.Created.Before(note.Created)) {
			note = &is.Comments[i]
		}
	}
	return note
}

// regatedSince is regated's test of the issue's newest gate note.
func regatedSince(is forge.Issue, labels []string, note forge.Comment, swarmLogin string) bool {
	stage, _ := StageOf(forge.Issue{Labels: labels})
	_, rest, _ := strings.Cut(note.Body, "\n")
	if h := gateHead.FindStringSubmatch(rest); h == nil || "swarm:"+h[1] != stage || strings.HasPrefix(rest[len(h[0]):], blockedWhy) {
		return true
	}
	plan, _, ok := (&Job{SwarmLogin: swarmLogin, Issue: is}).Plan()
	return stage == lifecycle.PlanPosted && ok && plan.Created.After(note.Created)
}

// CurrentGateNote is the text after the marker line of the gate note
// that put is, read with its comments, in Waiting for you, as the flag
// step posted it (section 5): the newest of its gate notes, while is
// carries swarm:gated and that note is of its gating now, the blocked
// gate's for a blocked issue, else one regated finds no gating since; ok
// is false when no such note is on it yet (the next pass posts it).
func CurrentGateNote(is forge.Issue, swarmLogin string) (text string, ok bool) {
	note := newestGateNote(is, swarmLogin)
	if note == nil || !slices.Contains(is.Labels, lifecycle.Gated) {
		return "", false
	}
	if slices.Contains(is.Labels, lifecycle.Blocked) {
		ok = blockedGate(note.Body)
	} else {
		ok = !regatedSince(is, is.Labels, *note, swarmLogin)
	}
	_, text, _ = strings.Cut(note.Body, "\n")
	return text, ok
}

// clearFlag clears flag from the issue at, whose labels are labels, when it
// carries it: what a maintainer's verb does with the gated flag beside its
// relabel and with the flag it lifts, and the flag step with a stage that
// no longer waits.
func clearFlag(f forge.Adapter, at forge.Ref, labels []string, flag string, out io.Writer) error {
	if !slices.Contains(labels, flag) {
		return nil
	}
	if err := f.Relabel(at, flag, ""); err != nil {
		return err
	}
	fmt.Fprintf(out, "#%d %s cleared\n", at.N, strings.TrimPrefix(flag, "swarm:"))
	return nil
}

// setFlag sets flag on the issue at, whose labels are labels, unless it
// carries it.
func setFlag(f forge.Adapter, at forge.Ref, labels []string, flag string, out io.Writer) error {
	if slices.Contains(labels, flag) {
		return nil
	}
	if err := f.Relabel(at, "", flag); err != nil {
		return err
	}
	fmt.Fprintf(out, "#%d %s\n", at.N, strings.TrimPrefix(flag, "swarm:"))
	return nil
}

// Close closes the issue at, says so (how ends the line), then retires
// its labels (section 5): its stage label replaced by terminal
// (lifecycle.Done or lifecycle.Rejected), row t's move, and every flag
// cleared, labels being the issue's as read before the close, so a
// closed issue keeps no stage and no flag. A refusal after the close is
// an *unretired, naming what it left undone.
func (m mover) Close(at forge.Ref, t, stage string, labels []string, terminal, how string) error {
	if err := m.Forge.CloseIssue(at.N); err != nil {
		return err
	}
	fmt.Fprintf(m.Out, "#%d closed%s\n", at.N, how)
	if _, err := m.move(at, move{T: t, From: []string{stage}, To: terminal}); err != nil {
		return &unretired{Err: err}
	}
	for _, flag := range lifecycle.Flags {
		if err := clearFlag(m.Forge, at, labels, flag, m.Out); err != nil {
			return &unretired{Flag: flag, Err: err}
		}
	}
	return nil
}

// unretired is Close's refusal after the close: of the terminal's
// relabel when Flag is "", else of Flag's removal.
type unretired struct {
	Flag string
	Err  error
}

func (u *unretired) Error() string { return u.Err.Error() }
func (u *unretired) Unwrap() error { return u.Err }
