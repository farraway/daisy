# 0204. Plans and review by class in the scorecard

From the roadmap's plan and review parts (R5 and R6, their remainder)
and their measured baseline of 2026-12-24, which found plan stops the
larger cost (a third of them written `BLOCKED:` and waiting on the
maintainer where the architect answers a `QUESTION:` in the same pass)
and the review levers left small. The measuring half, before any rule
changes what the architect writes, what the worker may change or how a
job's class shapes its review. Built on 2026-12-24: `docs/swarm.md`
section 11 (The scorecard, Plans and By class). Records only: nothing
new is recorded, nothing a member reads changes, and no figure is held
to a limit.

**The problem.** The baseline was a script outside Daisy over the run
folders: worker stops by cause, plan stops by first word and what
answered them, the architect's first plans, and reviews split by job
class. The rules it points at (the architect verifying its probes,
normative and illustrative detail, a plan stop asked as a question,
review and the round limit by class) each need the same reading before
and after, from the swarm's own records.

**The choices.**

1. **Plans reads the window's records, as the summary does.** The
   worker stops are the summary's (`outcome` `blocked` or `question`),
   split by the row's `cause`; a stop with none is `none`, as a
   slice's stops are. Alternative: the stops a slice's line counts
   (Daisy's own faults among them, and the records of merged slices
   alone: a stop on a job never merged would not count).
2. **A stop's first word is its outcome.** A worker's `question`
   outcome is its `QUESTION:` output and `blocked` its `BLOCKED:`
   (7.4), so the first word needs no read of `out.md`. Only the plan
   stops are split, the part a plan can answer.
3. **The wait is to the issue's next run, by that run's role.** From
   the stop (its record's `when`, the stopped run's end, so the wait
   holds the time to its collection) to the first run of its issue started after it and not
   after the window's end, named by its word: the architect's run is an
   answer or an amendment, a worker's the run after the maintainer's
   unblock. The median and the sum are printed: the sum is the waiting
   a rule would remove. A stop whose issue has no such run is counted
   apart. Alternatives: the time to the issue's next record (dated by
   the run's end, not its start); the time from the stop's collection,
   which only the journal line records.
4. **A first plan is an issue's first posted architect run.** Of every
   record up to `--until`, so a first plan made before `--since` is not
   the window's and a re-plan is never a first; a failed run before it
   is not one. Its tokens in and out by median, those that report usage.
   Alternative: the architect's runs at `proposal-accepted` (the label
   is in the result, not the row; a re-plan from that stage would
   count).
5. **By class is over the window's merged slices, by the class as the
   issue reads now.** A slice's class is `ClassOf`'s (section 5: the
   label, else the newest class statement, else architecture), read
   from `Issue(n)`, which the scorecard already reads for a first
   slice's opening and now reads for every merged issue once, with
   `Login()` for the swarm's account the statements are read against.
   A job reclassed since its review reads as its class now. Its counts
   are the records a slice's line counts, so a class's review input per
   merge adds up to the slices' reviews. Alternatives: the class a
   run's prompt states (`Class:` in `prompt.md`, the baseline's: the
   class at each run, but only for runs whose prompt names it); the
   pull requests reviewed in the window, merged or not (the baseline's:
   a PR not merged has no merge to divide by).
6. **Reaching the limit is `review rounds` at `max_rounds` or more.**
   The slice's highest round, as its line prints it, against
   `max_rounds` as swarm.json declares it when the scorecard runs, as
   Throughput reads `max_members` (decision 202). A request for changes
   is a posted review whose `out.md` gives that verdict, as the
   approval that stood is read (7.11, The balance); a run whose
   `out.md` is gone requested none.
7. **Two sections beside Throughput, no line changed.** Plans and By
   class follow Rounds by slice size and precede Throughput; no slice
   or summary line changes, so a reader of the earlier sections reads
   them as before.

**Measured (the baseline's tables through the scorecard).** The
baseline's figures reproduce within the window-edge and definition
differences choices 3–5 name; the comparison is in the step's record.

**The sweep of the review work's deferred defects (2026-12-24).** Built
with the measuring half, records and fixes, no new rule:

8. **An overruled request for changes is the approval it stands as, in
   the runs' readers too.** Section 7.11 already reads the adversary's
   request for changes the architect overruled at the round limit as
   its approval wherever Daisy reads the pair from the forge; a review's
   `review_effect` and the scorecard's approval that stood, read from
   the runs, did not, so the overruled review's effect stayed unknown
   and its head counted no approval. The overruled review is the newest
   posted adversary review of the issue that ended before the start of
   the architect's run whose collection moved the issue to
   `review-1-in-progress` (T33's one move). The overrule's collection
   supersedes that review's row, which no later adversary run would.
   Alternatives: credit the
   architect's run with the approval (a reviewer configuration's balance
   would lose a head its review let through); a result line recorded at
   the overrule's collection (a new record; the runs already tell it).
9. **`swarm merge` files the last slice's follow-up before the close.**
   No pass reads a closed issue, so a follow-up the listing after the
   close failed to file was lost, against rule 6. The verb files it
   first; a failure leaves the issue approved, its pull request merged,
   and `merge again` finds it merged and goes on (with the merge gate
   off, the next pass's merge step may close it first, as below); the
   listing after the close finds it filed. The listing itself, a view,
   stays after the close and a warning. Alternatives: the whole listing
   before the close (every write order moves, the block naming a stage
   the issue is leaving); a pass reading recently closed issues for an
   unfiled follow-up (a read per pass for a rare failure).

   **The merge step is unchanged, pending the maintainer's ruling.** It
   closes first, so a follow-up its listing fails to file is still lost.
   Filing before its close would hold the issue at
   `review-2-approved` while the filing fails, with a warning each pass
   and no note or flag, for good on a permanent failure: a new hold,
   which is the maintainer's to rule on.
10. **A retried collection names the pull request it created.** A
    worker's collection retried after its `CreatePull` finds the pull
    request its marker opens and writes the `created pull <m>` line the
    first try did not, which the scorecard reads a slice's pull request
    from.
11. **Words made true.** The architect's `# Output` names `OVERRULED:`;
    the round limit's first note says the architect judges the last
    round, then overrules or revises (a note in the old words still
    hands the issue on); section 5's diagram draws T33.

Left for the maintainer: an `OVERRULED:` whose limit note is no longer
the issue's newest counted entry at the collection (a maintainer's
comment during the run) is collected as plan text, as section 7.11
specifies ("read again at the collection"); whether the overrule then
stands (the thread as at the launch), the run fails, or the comment
wins with the output discarded is a choice of behaviour, not a fix.

Section 11 (The scorecard); for the sweep, sections 2, 5, 7.4, 7.6,
7.11 and 12.
