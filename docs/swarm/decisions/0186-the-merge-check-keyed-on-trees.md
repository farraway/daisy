# 0186. The merge check keyed on trees, and started with the review

From Step T1 of the plan implementing the 2026-11-19 swarm roadmap (the
maintainer's request of 2026-11-29, "We should prioritise this as it
frees up significant resource"). Specified before its build:
`docs/swarm.md` section 12.1, rule 3 and The merge queue (rule 3); to
be built at Steps T2 to T5 of that plan, each marking there what it
builds. Amends decision [169](0169-integration-control.md) (rule 3).

**The evidence.** Measured on a live swarm from 2026-11-27 to
2026-11-29: each merge ran the declared check three or four times, 15
to 19 minutes each, in the same image: the check of the worker run on
the pushed head (7.6, step 4), the forge's CI on the same head, and the
merge check after both approvals. The worker merges `base` before it
pushes, so while `base` has not moved since, the merge commit's tree is
the head's, which the worker run's check has passed. Over twelve merges
the merge check took 15 to 21 minutes, all of it after the approval,
and two approvals together waited 35 to 40 minutes for the second.

**The rule**, quoted in the same words by `docs/swarm.md` section 12.1:

3. **The merge queue.** Each repository's approved heads form one queue,
   in the order their pairs completed, and Daisy checks them one at a
   time: the first without a passed merge check on `base` as it is now;
   a head its pair is reviewing joins the queue after them, so that its
   check runs beside the review. The merge check runs the repository's
   check, in its declared environment, on the commit that merges the
   head into `base`; when that commit's tree is one a check has already
   passed (a merge or main check, or the check of the worker run that
   pushed the head), the merge check is recorded passed without running
   it. Neither the merge step nor `swarm merge` merges a head without a
   passed merge check on `base` as it is now; a failed one goes back to
   the worker with its log, at once when the head is approved, or, when
   it failed while the pair reviewed the head, once the pair approves
   it, with no new check (a change the pair requests supersedes it).

**Keyed on trees.** Rule 4 already knows a commit of `base` green by
its tree, whichever check passed it; the merge check now reads the same
verdicts. A merge commit whose tree a merge or main check passed, or
whose tree is the approved head's own and the worker run that fetched
that head ran its check to exit 0, is recorded passed with no
container: its run `<n>-merge-<k>` holds the merge, its `tree`, `passed`,
`already <run>` (the run whose check passed it) and `collected`, so
`MergeChecked` and `ReadVerdicts` read it as a check that ran, and rule
4 sees the merged `base` green with no main check. The journal says so,
`<n>-merge-<k>: tree <short tree> already passed at <run>; merging`. A
record takes no member slot, so it is made when none is free, and it
holds no other head of its repository. When `base` has moved since the
worker merged it, the tree is new and the check runs as before: that is
the case the merge check exists for, two changes each green alone that
fail together.

**Started with the review.** The pair's review takes about 25 minutes,
longer than the check. A head at `swarm:review-0-ready` or
`swarm:review-1-in-progress` is queued at its pull request's current
head, after every approved head of its repository, so its merge check
runs beside the review and the approval finds it passed on `base` as it
is now, with no second check; a head or `base` that moved since is
checked again (or recorded passed by its tree). A failure found then
posts nothing and relabels nothing, the pair's stage being the
reviewers'; it stands, the head not checked again on that `base`, and
when the pair approves that head it is T32 at once, with no new check;
when the pair requests a change instead, the revision is a new head and
the failure is superseded.

**Alternatives.** The check keyed on the head and `base` as before
repeats the worker run's check whenever `base` has not moved, which is
most merges. A tree any worker run's check passed, not only the
approved head's own, would cover a head whose tree another run happened
to reach, which the usual case does not need and the records do not
key: the worker run's result names the commit it fetched, not its tree.
Starting the check at the approval wastes no check on a round whose
pair requests changes (about one round in five) but puts the whole
check after the approval; started with the review, the check costs a
wasted run on those rounds and saves 15 to 20 minutes on every other.
Sending an early failure back at once would relabel the issue under a
pair mid-review and void the review it was writing; holding it to the
approval leaves the review whole and sends the head back with the
failure's log as T32 does. Not covered here: whether a merge waits for
the forge's CI, and the worker's own final run of the check (the
request's items 3 and 4).

**As built (Step T2, the tree key).** `passedBy` in
`internal/swarm/reconcile/queue.go`, asked by `startMerge` once the
merge commit is written: a merge or main check's verdict on the tree
(`ReadVerdicts`, followed through `already <run>` to the check that
ran), else, the tree the head's own, the issue's worker run that fetched
the head in that repository with its check at `exit 0`. Differences
from the words above: the record still waits for a member slot and for
a repository with no merge check running, and ends the queue's turn for
the repository (Step T3 lifts the wait for a slot and the end of the
turn, not the wait for a repository's running check). Tests: `TestSwarmMergeCheckSkippedOnAPassedTree`,
`TestSwarmMergeCheckRunsOnBasePlusHead` (`base` moved: the check runs).

**As built (Step T3, no slot).** `mergeQueue` runs unless the swarm is
paused or stopping; `startMerge` takes `launch` (a slot free and the
repository's turn not taken) and returns what it did, a record passing
the turn to the next head. With no slot free a conflict, a head the
mirror cannot read and a tree no check passed wait, nothing written.
A repository with a merge check running still records nothing until it
is collected, as it started nothing before. Test:
`TestSwarmMergeCheckSkipNeedsNoSlot`.

**As built (Step T4, beside the review).** Step (5) keeps the issues at
`swarm:review-0-ready` and `swarm:review-1-in-progress`;
`reviewingHeads` queues each current head with no merge check of it on
`base` as it is now, after the approved heads, under either gate; a
conflict or an unreadable head waits for the approval. A failure found
beside the review posts and relabels nothing and is not run again while
the pair reviews; Step T5 sends it back at the approval.
An issue read at two stages in one pass is queued once, its merge ref
written once a pass. Tests: `TestSwarmMergeCheckStartsWithTheReview`,
`TestSwarmEarlyMergeCheckAgainWhenBaseMoved`,
`TestSwarmMergeRefWrittenOnceAPass`.

**As built (Step T5, the early failure).** `mergeFailed` in
`internal/swarm/reconcile/queue.go` records a failure found while the
pair reviews the head checked `held`, posting and relabelling nothing;
at the approval, on the same head and `base`, `heldFailure` makes T32
from that run (the log its collection wrote, no container, no merge
commit) and records `sent back`, so a head approved again after it is
checked anew, as after any T32. An environment failure (7.9) beside the
review is not held: the approval checks the head again and a persisting
one blocks, as before. Alternative: mark nothing and send back any
failed check found at the approval; that would also send back, with no
new check, a head the maintainer relabels approved after a T32, which
is checked again today. Test: `TestSwarmEarlyMergeCheckFailureAtApproval`.
