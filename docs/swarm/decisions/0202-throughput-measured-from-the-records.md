# 0202. Throughput measured from the records

From the roadmap's throughput part (R10, the maintainer's order of
2026-12-14: throughput second) and its measured baseline of 2026-12-24,
which found the swarm idle most of the time with capacity rarely the
cause: the measuring half, before any rule changes how work is paced or
ordered. Built on 2026-12-24: `docs/swarm.md` section 11 (`daisy swarm
status`, Throughput; The scorecard, Throughput, slice size and Rounds
by slice size). Records only: nothing
new is recorded, nothing a member reads changes, and no figure is held
to a threshold.

**The problem.** The baseline was a script outside Daisy, over the run
folders and the host's service journal by hand: members running per
minute, the time no member ran split by what held the work, lead time
split into its stages, owner runs per proposal. The rules it points at
(pacing by what can start, the owner released by events, finishing
first) each need the same reading before and after, from the swarm's
own records.

**The choices.**

1. **Members are containers, from the run records.** A member runs from
   its `started` line to its `exited` or `timeout` line; a check, a
   worker run's or a merge or main check's, from its dependency step's
   start (or its `check started`) to its `check exited`, as `stage
   time` times it, and unlike it a rerun's check beside the one it runs
   again and a check that timed out, to its `check timeout`. Each is one
   member while it runs, as the pass counts
   the slots it fills (section 6, rule 4), so a worker's check and
   another run overlap as they ran. A run or a check with no end on
   record whose run is not collected is still running, to the window's
   end: left out, a member an hour into its job would read as idle time
   in `status`. The sweep is over time, not minutes
   sampled, so a figure is exact to the second of the lines.
   Alternatives: minute sampling (as the baseline's script did: the same
   figures to a minute, at a cost per minute of window); the metrics
   CSV's rows (dated by the run's end, with no start).
2. **A run's collection is its last end.** The records hold no
   collection time; a run is read as collected at its container's or
   its check's end, whichever is later, which the next pass follows
   within `interval`. A pass held longer (the owner batch's stall before
   2026-12-24) is read as no wait. Alternative: the result file's
   modification time (what the baseline used; it moves with any later
   line, a retag or a backfill).
3. **The time no member ran, by its first cause.** A moment no member
   runs is counted under the first of these that holds then, in this
   precedence: **owner held** (a batch run whose outcome was `failed` or
   `blocked`, from its collection to the next owner run's start or a
   recorded resume); **held proposals** (a proposal the swarm created
   whose body declares a `Depends:` on another issue, from its opening
   to its first architect run, its closing or the closing of the last
   issue it declares); **blocked** (an issue
   after a run's `blocked` outcome, from that run's collection to the
   issue's next run or its closing); **capacity** (a role after a run's
   capacity fault, section 7.10, from its collection to that role's
   next run); else **other** (nothing due, a gate, pass latency). The
   order goes from what stops every new job to what stops one: while
   the owner is held nothing new is proposed; a held proposal holds a
   pacing slot; a blocked issue waits on the maintainer; a capacity mark
   on one model. Alternatives: every cause that holds counted (the
   shares add up past the time); a cause per proposal count (three
   held, one held; the baseline's finer split, kept for a later
   reading).
4. **A pause is no time the swarm could run.** Paused time is dropped
   from every figure, the members and the causes alike, and shown on
   its own: from an issue-0 `pause` intervention to the next issue-0
   `resume` (the record `--type` makes, section 11), and from
   `<state>/paused`'s time to the window's end. A recorded pause resumed
   without `--type` ends at the first member launched more than five
   minutes into it (a launch begun before the pause has its grace): a
   paused swarm launches none, and left open the pause would drop every
   figure after it. A pause made without
   `--type` is recorded nowhere Daisy reads, so it reads as time no
   member ran (the 123-hour pause of 2026-12-17 is one). Recording every
   pause is a new record, the maintainer's question, not this
   decision's. The scorecard's `members` line and `status`'s line say
   what a reader would otherwise mistake: an unrecorded pause, or for
   `status`, which reads only the pause now in force, an ended one,
   reads as time no member ran. The pause a swarm fault makes is
   recorded no more than a bare one.
5. **`max_members` as declared now.** The used share divides by
   swarm.json's `max_members` as it is when the scorecard runs; the
   header says so. A window across a change reads the share against the
   new value; the mean members and the time no member ran do not depend
   on it. Alternative: the value at each moment from the swarm
   repository's history (a second reading of a file's past for one
   figure).
6. **Lead time in four segments, quartiles.** For each issue's first
   merged slice in the window: its opening (the scorecard's wall's
   start) to its first architect run's start, to the end of its first
   posted architect run from then (its plan), to its first worker run's
   start, to the merge; the median and the quartiles (by the exclusive
   method) of each, a slice whose issue has no architect or no worker
   run on record counted apart. Owner runs per proposal: the owner
   runs started in the window over the proposals they created (their
   `creating` lines); the owner's holds, their count and hours in the
   window.
7. **`status` says the last 24 hours in one line.** The members used
   (mean, against `max_members`) and the time no member ran with its
   largest cause, from the same reading over every swarm issue status
   lists, the long closed too (a run blocked on one holds nothing), and
   the run records status already reads, read once;
   left out for a swarm with no run on record. No threshold: the line
   is a figure, never a warning.

8. **Slice size from the merge commit** (the roadmap's slice sizing,
   its measuring half). A merged slice's size is its merge commit's
   diff against its first parent, counted as the metrics CSV's line
   columns count a range (code, tests and prose; binary files aside):
   what the merge brought to `base`, every round's commits and a
   rebase's included, read from the mirror as its last fetch left it;
   `lines unmeasured` when the mirror cannot give it. A configuration's
   row reads the median over the window's merged slices its runs were
   on, so a reviewer's reads the slices it reviewed. Alternatives: the
   worker runs' line cells (per push, so a slice revised over three
   rounds counts its lines up to three times); files changed (a file
   count says little of a review's load).
9. **Rounds by size in four groups by count.** The window's measured
   slices in their size's order, cut into four groups of as near equal
   a count as can be, each with its size range, its mean review rounds
   and those merged in one round. Whether the architect sizes slices
   to one round waits on this table and on the maintainer; no size is
   proposed as a limit. Alternatives: fixed size bands (a band's edge
   would be a proposed limit); one correlation figure (it hides where
   rounds rise).

**Measured against the baseline** (read-only, the live run records
copied to a scratch state, a fake forge holding the issues' openings
and the owner's `Depends:` lines; the baseline's windows): the busier swarm's
mean members 1.92 / 1.24 / 1.33 against the baseline's 1.87 / 1.22 /
1.30, the time no member ran 22% / 40% / 37% against 23% / 40% / 38%,
held proposals 98% of the idle time since 2026-12-15 against the
baseline's 98%, owner runs per proposal 1.14 / 0.89 / 0.80 exactly,
lead time's segments within 0.04 h of its medians but planned (0.11
against 0.15 h, the collection read at the run's end); since
2026-12-15 only with the unrecorded pause added by hand (choice 4).
Rounds by slice size, the four groups smallest to largest: the
baseline 0.97, 1.19, 1.44, 1.45 rounds a slice (merged in one round
55% to 34%), the week of 2026-12-06 1.41 to 1.70 (73% to 48%), since
2026-12-15 1.24, then 1.43 to 1.57 (81%, then 57%): rounds rise with
size, most from the smallest group to the next.

**Status.** In force. Reads `<state>/runs/*/result`, the metrics CSV's
interventions, `<state>/paused`, the issues the scorecard and status
already read and, for each merged slice in the window, one `git diff
--numstat` in its mirror; writes nothing.
