package reconcile

import (
	"fmt"
	"io"
	"slices"

	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
)

// Reread is when a Move reads the issue's labels again before its write.
// The forge has no compare-and-set, so a read right before the write
// narrows the window in which the maintainer's relabel is overwritten to
// the two calls (section 5); the writers differ on purpose in whether
// they make it.
type Reread int

const (
	// AsRead writes on the labels the caller read: a launch's in-progress
	// stage (the pass read them a moment before), a routine job's gate
	// passed, a close's terminal, and the maintainer's verbs, which read
	// the issue at their start.
	AsRead Reread = iota
	// AfterRun is the collection's: the run took a while, so the labels
	// are read again and the move leaves the first of Move.From the issue
	// carries. A closed issue, one already at To, and one that carries
	// none of From but To are left as they are; one that carries neither,
	// the maintainer having moved it during the run, is warned of and
	// left.
	AfterRun
	// AfterMerge is the merge step's and the merge queue's: the merge
	// took a while, so the labels are read again and the move is made
	// only while the issue carries one stage, Move.From's; any other is
	// warned of and left.
	AfterMerge
)

// Move is one move of section 5's table on an issue's stage: row T's
// move from From to To, a stage or a terminal, made with the re-read
// Reread names. From is one stage, but with AfterRun the stages the run's
// issue may carry, in order ("" ignored): the in-progress stage its
// launch wrote, then the stage it was launched on. Its line is Head (""
// for "#<n> "), then `<from> → <to>`, then Tail.
type Move struct {
	T      string
	From   []string
	To     string
	Reread Reread
	Head   string
	Tail   string
}

// Mover is where Moves are written: the forge, the line of each move made
// (Out), a re-read's warning (Err), and the pass's bookkeeping of the
// stages it moved issues to (Moved, Swarm.moved: the copy to the pull
// request), nil for the maintainer's verbs, which no pass follows.
type Mover struct {
	Forge    forge.Adapter
	Out, Err io.Writer
	Moved    func(n int, to string)
}

// mover is the pass's Mover.
func (s *Swarm) mover() Mover {
	return Mover{Forge: s.Forge, Out: s.Out, Err: s.Err, Moved: s.moved}
}

// Made is what a Move did: the stage it left, "" when it wrote nothing,
// and with AfterRun the issue's labels as read, the move made on them
// (never nil once read; nil otherwise), which the collection goes on
// with.
type Made struct {
	From   string
	Labels []string
}

// Move makes mv on the issue at: the labels read again as mv.Reread
// says, the move held to section 5's table (lifecycle.Moves: a move no
// row makes is refused before the write), the relabel, the line on Out,
// and a stage written recorded with Moved (a terminal never is: the
// closed issue's pull requests are not copied to).
func (m Mover) Move(at forge.Ref, mv Move) (Made, error) {
	if !lifecycle.Known(mv.T) {
		return Made{}, fmt.Errorf("#%d: %s is no row of section 5's table", at.N, mv.T)
	}
	var done Made
	from := ""
	switch mv.Reread {
	case AsRead:
		if len(mv.From) != 1 {
			return done, fmt.Errorf("#%d: %s: a move as read leaves one stage, not %q", at.N, mv.T, mv.From)
		}
		from = mv.From[0]
	case AfterRun:
		is, err := m.Forge.Issue(at.N)
		if err != nil {
			return done, err
		}
		done.Labels = append([]string{}, is.Labels...)
		for _, l := range mv.From {
			if l != "" && slices.Contains(is.Labels, l) {
				from = l
				break
			}
		}
		switch {
		case !is.Open, from == mv.To:
			return done, nil
		case from == "" && slices.Contains(is.Labels, mv.To):
			return done, nil
		case from == "":
			now, _ := StageOf(is)
			fmt.Fprintf(m.Err, "⚠ #%d: relabelled to %s during the run; not relabelled\n", at.N, now)
			return done, nil
		}
	case AfterMerge:
		if len(mv.From) != 1 {
			return done, fmt.Errorf("#%d: %s: a move after the merge leaves one stage, not %q", at.N, mv.T, mv.From)
		}
		_, ok, err := stillAt(m.Forge, m.Err, at.N, mv.From[0])
		if err != nil || !ok {
			return done, err
		}
		from = mv.From[0]
	default:
		return done, fmt.Errorf("#%d: %s: no such re-read: %d", at.N, mv.T, mv.Reread)
	}
	if !lifecycle.Moves(mv.T, from, mv.To) {
		return done, fmt.Errorf("#%d: %s is no move of section 5's table from %s to %s", at.N, mv.T, from, mv.To)
	}
	if err := m.Forge.Relabel(at, from, mv.To); err != nil {
		return done, err
	}
	if m.Moved != nil && lifecycle.IsStage(mv.To) {
		m.Moved(at.N, mv.To)
	}
	if done.Labels != nil {
		done.Labels = append(slices.DeleteFunc(done.Labels, func(l string) bool { return l == from }), mv.To)
	}
	head := mv.Head
	if head == "" {
		head = fmt.Sprintf("#%d ", at.N)
	}
	fmt.Fprintf(m.Out, "%s%s → %s%s\n", head, from, mv.To, mv.Tail)
	done.From = from
	return done, nil
}

// stillAt is issue n's labels, read again from f, and whether it still
// carries one stage, stage, warning on errw when it was moved during the
// merge step: AfterMerge's read, and the merge step's block's.
func stillAt(f forge.Adapter, errw io.Writer, n int, stage string) ([]string, bool, error) {
	is, err := f.Issue(n)
	if err != nil {
		return nil, false, err
	}
	if now, ok := StageOf(is); !ok || now != stage {
		fmt.Fprintf(errw, "⚠ #%d: relabelled to %s during the merge step; not relabelled\n", n, now)
		return nil, false, nil
	}
	return is.Labels, true, nil
}
