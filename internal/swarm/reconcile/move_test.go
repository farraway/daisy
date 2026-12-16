package reconcile

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
)

// Move, each re-read alone (section 5): the issue as it is after the
// call, the line, the warning and the bookkeeping, and the moves no row
// of the table makes refused before any write.
func TestMove(t *testing.T) {
	pp, pa, p1, p2 := lifecycle.ProposalPosted, lifecycle.ProposalAccepted, lifecycle.PlanAccepted, lifecycle.PlanInProgress
	r0, r1, r2, r3 := lifecycle.ReviewReady, lifecycle.ReviewInProgress, lifecycle.ReviewApproved, lifecycle.ChangesRequested
	for _, c := range []struct {
		name   string
		labels []string // the issue's, as it is when the move reads it
		closed bool
		mv     move
		want   []string // the issue's after
		out    string
		warn   string
		moved  string // the bookkeeping's stage, "" for none
		err    string // "" for none
	}{
		{"as read, the caller's stage left", []string{pp}, false, move{T: "T23", From: []string{pp}, To: pa, Tail: " (auto)"}, []string{pa}, "#1 swarm:proposal-posted → swarm:proposal-accepted (auto)\n", "", pa, ""},
		{"as read, a run's head", []string{r0}, false, move{T: "T21", From: []string{r0}, To: r1, Head: "#1 adversary run 2: "}, []string{r1}, "#1 adversary run 2: swarm:review-0-ready → swarm:review-1-in-progress\n", "", r1, ""},
		{"as read, a terminal is not booked", []string{r2, lifecycle.Blocked}, true, move{T: "T15", From: []string{r2}, To: lifecycle.Done}, []string{lifecycle.Blocked, lifecycle.Done}, "#1 swarm:review-2-approved → swarm:done\n", "", "", ""},
		{"as read, no read: the stage the caller names is left as it is", []string{r1}, false, move{T: "T13", From: []string{r2}, To: p1}, []string{r1, p1}, "#1 swarm:review-2-approved → swarm:plan-1-accepted\n", "", p1, ""},
		{"after the run, the in-progress stage left", []string{p2}, false, move{T: "T8", From: []string{p2, p1}, To: r0, Reread: AfterRun}, []string{r0}, "#1 swarm:plan-2-in-progress → swarm:review-0-ready\n", "", r0, ""},
		{"after the run, the launched-on stage left", []string{p1}, false, move{T: "T8", From: []string{p2, p1}, To: r0, Reread: AfterRun}, []string{r0}, "#1 swarm:plan-1-accepted → swarm:review-0-ready\n", "", r0, ""},
		{"after the run, home already", []string{r0}, false, move{T: "T22", From: []string{r1, r0}, To: r0, Reread: AfterRun}, []string{r0}, "", "", "", ""},
		{"after the run, moved there already", []string{r2}, false, move{T: "T9", From: []string{r1, r0}, To: r2, Reread: AfterRun}, []string{r2}, "", "", "", ""},
		{"after the run, closed", []string{r1}, true, move{T: "T9", From: []string{r1, r0}, To: r2, Reread: AfterRun}, []string{r1}, "", "", "", ""},
		{"after the run, moved by the maintainer", []string{r3}, false, move{T: "T9", From: []string{r1, r0}, To: r2, Reread: AfterRun}, []string{r3}, "", "⚠ #1: relabelled to swarm:review-3-changes-requested during the run; not relabelled\n", "", ""},
		{"after the merge, still approved", []string{r2}, false, move{T: "T32", From: []string{r2}, To: r3, Reread: AfterMerge}, []string{r3}, "#1 swarm:review-2-approved → swarm:review-3-changes-requested\n", "", r3, ""},
		{"after the merge, moved there already is warned of", []string{r3}, false, move{T: "T26", From: []string{r2}, To: r3, Reread: AfterMerge}, []string{r3}, "", "⚠ #1: relabelled to swarm:review-3-changes-requested during the merge step; not relabelled\n", "", ""},
		{"after the merge, two stages", []string{r2, r0}, false, move{T: "T14", From: []string{r2}, To: p1, Reread: AfterMerge}, []string{r2, r0}, "", "⚠ #1: relabelled to swarm:review-0-ready during the merge step; not relabelled\n", "", ""},
		{"no such row", []string{r2}, false, move{T: "T99", From: []string{r2}, To: r3}, []string{r2}, "", "", "", "T99 is no row"},
		{"a row that makes no such move", []string{r2}, false, move{T: "T14", From: []string{r2}, To: r3}, []string{r2}, "", "", "", "T14 is no move of section 5's table from swarm:review-2-approved to swarm:review-3-changes-requested"},
		{"a row that makes no such move, after the run", []string{p1}, false, move{T: "T9", From: []string{p2, p1}, To: r2, Reread: AfterRun}, []string{p1}, "", "", "", "T9 is no move"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := forge.NewFake(clock(), "acme/app", []string{"app"}, forge.Account{Login: "swarm-bot"})
			f.AddLabels(lifecycle.Labels...)
			n, _ := f.CreateIssue("Job", "", c.labels)
			if c.closed {
				f.CloseIssue(n)
			}
			var out, warn bytes.Buffer
			moved := ""
			m := mover{Forge: f, Out: &out, Err: &warn, Moved: func(_ int, to string) { moved = to }}
			_, err := m.move(forge.Ref{Repo: "app", N: n}, c.mv)
			switch {
			case c.err == "" && err != nil:
				t.Fatalf("Move: %v", err)
			case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
				t.Fatalf("Move: %v, want %q", err, c.err)
			}
			is, _ := f.Issue(n)
			if !slices.Equal(is.Labels, c.want) {
				t.Errorf("labels %q, want %q", is.Labels, c.want)
			}
			if out.String() != c.out {
				t.Errorf("out %q, want %q", out.String(), c.out)
			}
			if warn.String() != c.warn {
				t.Errorf("warning %q, want %q", warn.String(), c.warn)
			}
			if moved != c.moved {
				t.Errorf("booked %q, want %q", moved, c.moved)
			}
		})
	}
}

// The merge step's and the queue's relabel re-reads the issue after the
// merge (AfterMerge): an issue the maintainer moved meanwhile is warned
// of and left, not written on the stage the step read before the merge.
func TestMergeRelabelReadsAgain(t *testing.T) {
	f := forge.NewFake(clock(), "acme/app", []string{"app"}, forge.Account{Login: "swarm-bot"})
	f.AddLabels(lifecycle.Labels...)
	n, _ := f.CreateIssue("Job", "", []string{lifecycle.ReviewReady})
	var out, warn bytes.Buffer
	s := &Swarm{Forge: f, Out: &out, Err: &warn}
	if err := s.mergeRelabel(forge.Ref{Repo: "app", N: n}, "T32", lifecycle.ChangesRequested); err != nil {
		t.Fatal(err)
	}
	is, _ := f.Issue(n)
	if !slices.Equal(is.Labels, []string{lifecycle.ReviewReady}) || out.Len() != 0 {
		t.Errorf("labels %q, out %q: the moved issue was written on", is.Labels, out.String())
	}
	if want := "⚠ #1: relabelled to swarm:review-0-ready during the merge step; not relabelled\n"; warn.String() != want {
		t.Errorf("warning %q, want %q", warn.String(), want)
	}
}

// refuseRelabel is the forge refusing every Relabel that adds or removes
// label.
type refuseRelabel struct {
	*forge.Fake
	label string
}

func (f refuseRelabel) Relabel(at forge.Ref, remove, add string) error {
	if f.label != "" && (remove == f.label || add == f.label) {
		return errors.New("refused")
	}
	return f.Fake.Relabel(at, remove, add)
}

// Close, both closes' (the merge step's and the maintainer's): the
// issue closed and said so, then its stage given the terminal and every
// flag cleared; a refusal after the close is an *unretired naming what
// it left, the terminal's relabel (Flag "") or the flag, and a refused
// close is the forge's error as it stands.
func TestMoverClose(t *testing.T) {
	r2 := lifecycle.ReviewApproved
	for _, c := range []struct {
		name, refuse string
		want         []string // the issue's labels after
		open         bool     // the issue left open
		out          string
		left         *unretired // nil: none
	}{
		{"made", "", []string{lifecycle.Done}, false, "#1 closed (last slice merged)\n#1 swarm:review-2-approved → swarm:done\n#1 gated cleared\n#1 paused cleared\n", nil},
		{"the relabel refused", lifecycle.Done, []string{r2, lifecycle.Gated, lifecycle.Paused}, false, "#1 closed (last slice merged)\n", &unretired{}},
		{"a flag refused", lifecycle.Paused, []string{lifecycle.Paused, lifecycle.Done}, false, "#1 closed (last slice merged)\n#1 swarm:review-2-approved → swarm:done\n#1 gated cleared\n", &unretired{Flag: lifecycle.Paused}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := forge.NewFake(clock(), "acme/app", []string{"app"}, forge.Account{Login: "swarm-bot"})
			f.AddLabels(lifecycle.Labels...)
			labels := []string{r2, lifecycle.Gated, lifecycle.Paused}
			n, _ := f.CreateIssue("Job", "", labels)
			var out bytes.Buffer
			err := mover{Forge: refuseRelabel{f, c.refuse}, Out: &out, Err: io.Discard}.Close(forge.Ref{Repo: "app", N: n}, "T15", r2, labels, lifecycle.Done, " (last slice merged)")
			var left *unretired
			switch {
			case c.left == nil && err != nil:
				t.Fatalf("Close: %v", err)
			case c.left != nil && (!errors.As(err, &left) || left.Flag != c.left.Flag || err.Error() != "refused"):
				t.Fatalf("Close: %#v, want an unretired naming %q", err, c.left.Flag)
			}
			is, _ := f.Issue(n)
			if is.Open != c.open || !slices.Equal(is.Labels, c.want) || out.String() != c.out {
				t.Errorf("open %v, labels %q, out %q; want %v, %q, %q", is.Open, is.Labels, out.String(), c.open, c.want, c.out)
			}
		})
	}
}
