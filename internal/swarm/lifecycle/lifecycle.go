// Package lifecycle is the swarm's state machine on the forge
// (docs/swarm.md section 5): the stage labels an open swarm issue carries
// one of, the flags beside the stage, the terminals that replace it at
// the close, and the table of transitions between them, T1–T35, with its
// lookups (Rows, Known, Moves). It is data alone, importing nothing of
// the swarm: the forge adapter ensures the labels, the reconciler and the
// maintainer's verbs write the stages through one Move (reconcile), held
// to the table, and the guards that decide when a
// transition is made (the gates' reads, the rounds, the holds) are the
// reconciler's code.
package lifecycle

import (
	"slices"
	"strings"
)

// The nine stage labels (section 5), grouped by what they are about and
// numbered by how far the stage has got: the state machine, one on each
// open swarm issue. PlanInProgress and ReviewInProgress are written at a
// member's launch and taken back when its run does not succeed.
const (
	ProposalPosted   = "swarm:proposal-posted"
	ProposalAccepted = "swarm:proposal-accepted"
	PlanPosted       = "swarm:plan-0-posted"
	PlanAccepted     = "swarm:plan-1-accepted"
	PlanInProgress   = "swarm:plan-2-in-progress"
	ReviewReady      = "swarm:review-0-ready"
	ReviewInProgress = "swarm:review-1-in-progress"
	ReviewApproved   = "swarm:review-2-approved"
	ChangesRequested = "swarm:review-3-changes-requested"
)

// Stages are the stage labels in lifecycle order.
var Stages = []string{
	ProposalPosted, ProposalAccepted, PlanPosted, PlanAccepted, PlanInProgress,
	ReviewReady, ReviewInProgress, ReviewApproved, ChangesRequested,
}

// The flags sit beside the stage, never one (section 5): Gated, the
// stage waits for the maintainer; Blocked, progress cannot be made until
// the maintainer unblocks it; Paused, the maintainer holds the issue;
// Blocking, the issue blocks another; ClassArchitecture, the job is of
// the architecture class, whose triage and plan gates the maintainer
// keeps; Question, a member asked a question that the architect, then
// the owner, answers or passes on (section 6, The question); FollowUp,
// the issue holds a merged pull request's non-blocking review findings,
// the only swarm label it carries (section 7.11, Follow-ups). Done and Rejected are the terminal
// labels, which replace the stage label when the swarm or the
// maintainer's verbs close an issue.
const (
	Gated    = "swarm:gated"
	Blocked  = "swarm:blocked"
	Paused   = "swarm:paused"
	Blocking = "swarm:blocking"
	Done     = "swarm:done"
	Rejected = "swarm:rejected"

	ClassArchitecture = "swarm:class-architecture"
	Question          = "swarm:question"
	FollowUp          = "swarm:follow-up"
)

// Flags are the flags, in the order section 5 lists them.
var Flags = []string{Gated, Blocked, Paused, Blocking, ClassArchitecture, Question, FollowUp}

// Labels are the eighteen labels `swarm init` and `swarm apply` ensure:
// the stages, the flags and the two terminals.
var Labels = append(append(slices.Clone(Stages), Flags...), Done, Rejected)

// IsStage: l counts as a stage label wherever Daisy reads an issue's one
// stage: a `swarm:*` label other than the flags and the terminals, so an
// unknown `swarm:*` name beside a stage still makes two (section 5).
func IsStage(l string) bool {
	return strings.HasPrefix(l, "swarm:") && !slices.Contains(Flags, l) && l != Done && l != Rejected
}
