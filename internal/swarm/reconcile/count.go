package reconcile

import (
	"daisy/internal/swarm/declare"
	"regexp"
	"slices"
	"strings"
	"time"

	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
)

// Counts is one issue's correction counts in `swarm status`'s Throughput
// (section 11), read from the forge: the plans, the blocks and,
// per swarm pull request, its review rounds and the maintainer's entries.
type Counts struct {
	Plans  int // the architect's plans in the issue thread; the revisions are those after the first
	Blocks int // the reconciler's notes that blocked the issue
	Pulls  []PullCounts
}

// PullCounts is one pull request's review rounds and maintainer entries.
type PullCounts struct {
	Repo       string
	Number     int
	Rounds     int // Rounds over all its reviews
	Maintainer int // comments but commands (isCommand), reviews and line comments by a trusted login not the swarm's
}

// Revisions is the plans after the first.
func (c Counts) Revisions() int { return max(0, c.Plans-1) }

// Count is is's Counts (is with its comments), pulls being Pulls(n) and
// threads each pull request's thread, in the same order.
func Count(is forge.Issue, pulls []forge.Pull, threads []PullThread, swarmLogin string, trusted []string) Counts {
	var c Counts
	for _, cm := range is.Comments {
		m, ok := Swarms(commentEntry(cm), swarmLogin)
		switch {
		case !ok:
		case m.Role == declare.ArchitectRole && onThePlan(swarmText(cm.Body)) && !strings.HasPrefix(swarmText(cm.Body), stands):
			c.Plans++
		case blocks(m, cm.Body):
			c.Blocks++
		}
	}
	maintainer := func(login string) bool {
		return !strings.EqualFold(login, swarmLogin) && slices.ContainsFunc(trusted, func(l string) bool { return strings.EqualFold(l, login) })
	}
	for i, p := range pulls {
		t := threads[i]
		pc := PullCounts{Repo: p.Repo, Number: p.Number, Rounds: Rounds(t.Reviews, roundReopenings(pullComments(t.Comments), swarmLogin, trusted), swarmLogin, time.Time{}, "")}
		for _, cm := range t.Comments {
			if maintainer(cm.Author) && !isCommand(cm.Body) {
				pc.Maintainer++
			}
		}
		for _, r := range t.Reviews {
			if maintainer(r.Author) {
				pc.Maintainer++
			}
		}
		for _, l := range t.Lines {
			if maintainer(l.Author) {
				pc.Maintainer++
			}
		}
		c.Pulls = append(c.Pulls, pc)
	}
	return c
}

// roundLimitNote is the round limit's note after the first, from its
// start: the words alone could be a member's path quoted in a failure's
// note, or its words before 2026-11-13 (roundLimitAgainBefore).
var roundLimitNote = regexp.MustCompile(`^Review round [0-9]+ of [0-9]+ on \S+ (?:` + roundLimitAgain + `|` + roundLimitAgainBefore + `) \(at ` + lifecycle.ReviewInProgress + `\)\.`)

// blocks: the swarm's entry marked m, with body, is a reconciler note that
// blocked its issue: every note but those that hand the issue on
// (handsOn), the gate notes, which say why the issue waits, and the auto
// notes, which say why it did not.
func blocks(m Mark, body string) bool {
	text := swarmText(body)
	return m.Role == reconciler && m.Kind == "" && !slices.ContainsFunc(handsOn, func(tail string) bool { return strings.HasSuffix(text, tail) })
}

// handsOn is the ends of the reconciler's notes that block nothing: the
// round limit's first, which returns the issue to the architect (T11),
// in its words before 2026-12-24 too;
// a note on an issue the maintainer moved during the run (notBlocked),
// which T17 left as it was; and the note that rulings changed since the
// plan, on which the architect runs (section 6).
var handsOn = []string{architectJudges, architectRevisesBefore, notBlockedTail, rulingsTail}

// blockingNote is the newest of the reconciler's notes on is that blocked
// it (blocks); ok is false when there is none.
func blockingNote(is forge.Issue, swarmLogin string) (e Entry, ok bool) {
	thread := IssueThread(is)
	slices.SortStableFunc(thread, func(a, b Entry) int { return a.Created.Compare(b.Created) })
	for i := len(thread) - 1; i >= 0; i-- {
		if m, swarm := Swarms(thread[i], swarmLogin); swarm && blocks(m, thread[i].Body) {
			return thread[i], true
		}
	}
	return Entry{}, false
}

// atTheRoundLimit: the newest of the reconciler's notes that blocked is
// (blockingNote) is a round limit's note after the first, which leaves
// the issue at review-1-in-progress, or at review-0-ready when T21's
// write was refused, where no role runs, the pair having completed on
// the head (section 6; section 11, unblock).
func atTheRoundLimit(is forge.Issue, swarmLogin string) bool {
	e, ok := blockingNote(is, swarmLogin)
	return ok && roundLimitNote.MatchString(swarmText(e.Body))
}
