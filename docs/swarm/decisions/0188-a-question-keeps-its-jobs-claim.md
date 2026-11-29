# 0188. A question keeps its job's claim

From Step T8 of the plan implementing the 2026-11-19 swarm roadmap (the
maintainer's request of 2026-11-29, "A question loses the job's place",
and the maintainer's yes the same day). Built in `docs/swarm.md`
section 12.1, The overlap (rule 2). Amends the open slice of decision
[169](0169-integration-control.md).

**Why.** A worker's `QUESTION:` takes its issue back to
`swarm:plan-1-accepted` while the architect answers (section 6, The
question; decision [130](0130-swarm-question.md)).
The slice then had no open pull request and no uncollected worker run,
so it was no open slice: an overlapping job could launch in the minute
the answer took, and the asker, relaunched, waited for the whole of the
other job. Seen on a live swarm three times on 2026-11-28 and
2026-11-29, one pair of jobs alternating slices that way for hours.

**The rule.** An open slice is also one whose issue's newest worker run
ended in `QUESTION:` (its result's `outcome question`), until the
issue's next worker run is launched, whether the question was answered
or not (the architect's answer, or the maintainer's when it is passed
on). The asker keeps what it holds, and its relaunch, the issue's next
worker run, is held by no open slice: the claim its question kept is
its own, and two askers whose slices overlap (both running at once
through `Safe with:`, or through plans or branch files that met only
after both launched) would otherwise each hold the other's relaunch for
ever (the maintainer's ruling of 2026-11-29, at the review of Steps T8
to T11). Nothing else of rule 2 changes: the asker's patterns and
branch files are read as for any open slice, `Safe with:` releases it,
and an issue closed holds nothing.

**Alternatives.** Keeping the claim only while `swarm:question` is set
releases it in the pass the architect answers, before the asker
relaunches, which is the minute the overlapping job took. A claim held
by the stage (`swarm:plan-1-accepted` with a kept commit or a slice
begun) would hold for every reason the job went back to the plan, a
block, a re-plan, the maintainer's relabel, which the request did not
ask for.

**As built (Step T8).** `(touchRead).overlapping` in
`internal/swarm/reconcile/depends.go` reads each issue's newest worker
run among `<state>/runs` and keeps a collected one whose result holds
`outcome question` as an open slice, and returns none for a job whose
own newest worker run did. Old run records need nothing: the
outcome line is written by every collection since the question was
built. Tests: `TestSwarmQuestionKeepsTheOverlap`,
`TestSwarmAskerRelaunchesPastAnOverlap`.
