# 0191. A plan's correction is a numbered amendment

From the roadmap's item that a plan's correction be an amendment, and
the maintainer's rulings of 2026-12-03. Specified ahead of its build,
by the build steps that followed it the same day. Specified in
`docs/swarm.md` section 6, The amendment; section 5, the amendment's
paragraph after the transitions (T34); section 7.5, the paragraph after
the output table; section 7.8, `amendments/<a>.md` and The builder plan
kept consolidated; and section 11, daisy swarm amend. Amends decisions
[132](0132-the-maintainers-word.md) (a block lifted by `amend`),
[138](0138-re-plan-on-request.md) (with a pull request open, a
correction is an amendment, `replan` still refused) and
[158](0158-the-jobs-workspace-is-the-memory.md) and
[159](0159-one-folder-per-run-and-the-builder-plan.md) (their
`amendments/` slot, the roadmap's rule, now this decision's).

**Why.** A job's plan could be changed only by a new plan: the
architect's revision, which runs only between slices or at the round
limit, or a `replan`, refused while the current pull request is open.
With a pull request open, a correction of the plan had no channel. On
a live swarm (2026-11-30) a worker met its issue's goal but blocked on
the plan's claim 3, a CPU threshold that was the architect's estimate;
the maintainer's `unblock` correction on the issue reached neither the
worker, which ruled the comment unsupported against the plan, nor the
adversary, which reads the pull request and gated on claim 3; the
maintainer corrected it on the pull request by hand. On another job
(2026-11-27, its second slice), the architect, which "may not revise
the plan" with a pull request open, wrote a delta "buildable once the
maintainer accepts it", and three worker runs built nothing. And a
correction of the maintainer's own can be unsound: on a third job
(2026-11-18) the worker found counterexamples to it. The roadmap asks that an
answer that changes the plan be a numbered amendment applied to the
job's `plan.md`, so later slices read the amended text.

**The rule** (the maintainer's rulings of 2026-12-03), quoted by
`docs/swarm.md` section 6, The amendment:

1. **The channel.** A new maintainer's verb, `swarm amend <n> <text>`
   (written here without the program's name until its build adds it
   to the command table, which every `daisy` phrase in the documents
   must name). The correction becomes a numbered amendment in the
   job's `plan.md`, which every role reads; it is posted on the issue
   and on the open pull request.
2. **Checked by the architect.** The architect checks the maintainer's
   amendment, its probes as the roadmap asks of a plan, before the roles act
   on it; the amendment that lands in `plan.md` is the architect's
   checked text.
3. **A block lifted.** On a blocked job `amend` also lifts the block
   (the maintainer's word, decision 132); it takes `--type`, and
   `--cause`, as `unblock` does.
4. **All of the roadmap's item.** Besides `amend`, an architect's answer to a
   question that changes the plan is collected as a numbered amendment
   too, so later slices read it.

**The reading.** Where the rulings leave the mechanism open, the
simplest reading consistent with section 6 and section 7.8:

- **The request is a comment, as the re-plan's is (decision 138).**
  The verb posts the maintainer's word `Amendment: <text>` on the issue,
  an *amendment request*, pending while no text of the architect's
  follows it on the issue thread. No label marks it: the architect
  runs once its own word is not the newest, as rule 3 reads every
  role, and a request typed by hand is one too.
- **The architect runs with the pull request open, in the stage's
  role's place.** While a request is pending at `swarm:plan-1-accepted`
  with an accepted plan or at a review stage, the architect is the role
  that runs, reading the issue thread, launched on the issue's stage
  with no in-progress stage, as the question's answerer is (rule 2
  holds the issue while it runs); its `result` records `amendment`. So
  no member acts on a request before the architect has checked it: the
  stage's role does not run while it is pending, and the request
  reaches no member's prompt but the architect's (`# Direction` and
  `# Questions` leave out `Amendment:` comments).
- **Its output.** The checked text, beginning `AMENDMENT:` (Daisy adds
  it when the text does not begin so), or `BLOCKED: <why>`, the
  architect refusing a request it cannot check sound: T17, the
  maintainer's (G4), who amends again, re-plans or unblocks. `STANDS:`,
  `QUESTION:`, `ANSWER:` and `OVERRULED:` from it are the failure *off
  its stage* (decision 185).
- **A plan-changing answer is the architect's word for it.** The
  architect answering a question writes `AMENDMENT:` in place of
  `ANSWER:` when its answer changes the plan: collected as T29 (the
  flag cleared, the asker's stage resumed) and as an amendment. Daisy
  reads no other sign of a changed plan. The owner's answers, from the
  briefs, never amend: its `AMENDMENT:` is off its stage.
- **The collection.** The text is written as `amendments/<a>.md`,
  `<a>` counted from 1 over the job's life, `plan.md` rewritten with it
  last under `## Amendment <a>: architect run <k>, <time>` (section
  7.8's slot), then posted on the issue and, while it is open, on the
  current pull request. The run may write `<run>/io/builder.md`, the
  builder plan re-issued with the amendment, which replaces
  `builder.md` and cuts every slice's `slice.md` again, as a plan's
  does; without one `builder.md` stays. An amendment is never a plan,
  never the plan's basis and never a revision `status` counts; a new
  plan drops the amendments from `plan.md`, their files kept.
- **On the pull request it reopens the head**, as the maintainer's
  word there does (decision 132, In review): a review submitted before
  it no longer stands, so in `swarm:review-0-ready` and
  `swarm:review-1-in-progress` both reviewers review again with the
  amended plan; at `swarm:review-3-changes-requested` the worker, whose
  thread's newest counted entry it is, runs; at
  `swarm:review-2-approved` it holds the merge (the maintainer's ruling
  of 2026-12-03): a head the amendment reopened after its approval
  does not merge until both reviewers approve it again, and the
  collection that posts it relabels the issue `swarm:review-0-ready`
  (T35; the maintainer's ruling of 2026-12-03), no block and no
  maintainer's step, so the pair reviews it again from the next pass;
  with the merge gate on, `swarm merge` refuses the amended head until
  then (a ruling the same day). A request still pending holds no merge (a ruling on an open
  question), and the maintainer's own comment there still neither
  wakes a role nor holds the merge.
- **The verb.** Its usage is
  `swarm amend <n> [--cause <word>] [--type <type>] <text...>`,
  the flags as `unblock`'s. `amend` acts at `swarm:plan-1-accepted` with an
  accepted plan and at the four review stages, and refuses with what to
  do first, as `replan` does, where nothing would read the request
  (no accepted plan: `swarm:proposal-posted`, `swarm:proposal-accepted`,
  `swarm:plan-0-posted`, the fast lane), where a run is in flight
  (`swarm:plan-2-in-progress`, a run not yet collected), at
  and at `swarm:question` (the question first). On a blocked issue it
  lifts the block as `unblock` does, at the round limit's second note
  too (the maintainer's ruling of 2026-12-03, below), after posting the request and posting
  `Blocked by #<m>` again where the request would end that hold: T34.
  The pending request then runs the architect, not the stage's role.
  It posts the request on the issue whatever the stage, since the
  architect reads the issue thread; the checked amendment reaches the
  pull request at its collection.
- **`replan` is unchanged** (decision 138 amended in what it offers,
  not in what it refuses): with the current pull request open it still
  refuses, and a correction of the plan meanwhile is an amendment.

**Alternatives.** A label beside the stage, `swarm:amendment`, as
`swarm:question` is: it would show on the forge and in `status`, but it
needs `init` and every live swarm to create a label, and the request
alone already tells rule 3 who runs (decision 138 chose the comment
over a label for the same reason). Posting the maintainer's request on
the pull request as well: the reviewers and the worker would read it
before the architect checked it, against ruling 2, and as the
maintainer's word on the pull request it would reopen the head before
there was anything to review against. A refusal of its own, a
`REFUSED:` word: `BLOCKED:` already takes a text to the maintainer and
needs no new row. Daisy deciding which answers change the plan (an
answer naming a claim of the Test Plan, say): no such test tells a
clarification from a correction, and the architect, who wrote the
plan, can. Every answer an amendment: it would grow `plan.md` with
facts that change nothing. The amendment as a new basis (The rulings),
so that `# Direction` starts after it: a re-plan request posted before
it would be dropped unanswered.

**Open questions** (each a reading taken above; the alternative is the
maintainer's to rule):

1. With a request pending at `swarm:review-2-approved` and the merge
   gate off, the merge step still merges (it is no role); holding the
   merge for the architect's check would be a new hold.
2. A request the architect refuses with `BLOCKED:` blocks the issue;
   the alternative is to post the refusal and leave the stage running
   on the plan as it stood, with no block.
3. Several requests pending are checked in one run, one amendment for
   all; the alternative is one run, and one amendment, per request.
4. A re-issue of the builder plan is the architect's judgement, asked
   for by its Task text when the amendment changes what a slice
   builds; the alternative is a re-issue at every amendment.
5. *Ruled* (the maintainer, 2026-12-03): `amend` at the round
   limit's second note is not refused, as `unblock` is there: it lifts
   that block, the architect checks the request, and the amendment,
   posted on the pull request, reopens the head, so the adversary
   reviews it again against the amended plan. This reverses the
   reading first written here, a refusal as `unblock`'s.
6. `amend` refuses at `swarm:question`; it could instead answer the
   question, the architect's amendment clearing the flag.
7. `amend` from a comment, `/swarm amend <text...>`, as the other
   verbs run from one (section 6, The comment commands): specified with
   the verb, its line in that section's list of commands added at the
   build.

**As built (2026-12-03).** The architect's answer that changes the
plan: `collection.answer` in `internal/swarm/reconcile/question.go`
posts a question run's architect text beginning `AMENDMENT:` as it is
(no `ANSWER: ` added), clears `swarm:question` (T29), and first
collects it with `collection.amend` in `amendment.go`:
`amendments/<a>.md`, `<a>` one more than the largest there, and
`plan.md` rewritten with the text last under
`## Amendment <a>: architect run <k>, <time>`, `<time>` the
collection's, recorded as the result's `amended <a> at <time>` before
either file is written, so a collection retried writes the same
amendment once; a job with no `plan.md` gets its amendment's file
alone. `onThePlan` leaves out `AMENDMENT:`, so neither the accepted
plan (`Job.Plan`) nor `status`'s plan count takes one. Its post on the
pull request is ahead of its build. Test: `TestSwarmApplyAnswerAmends`.

**As built (2026-12-03).** The reads: `jobSection` in
`internal/swarm/reconcile/job.go` adds `, <a> amendments` to `# Job`'s
Plan line, `<a>` the lines of `plan.md` beginning
`## Amendment <a>: `; `Job.questions` in `question.go` shows the
swarm's `AMENDMENT:` texts beside its questions and answers; and
`offStage` in `collect.go` fails the owner's `AMENDMENT:`, and the
architect's outside a question run, as *off its stage*. A worker's or a
reviewer's text beginning `AMENDMENT:` is its own text, as before: the
word is offered to neither, so it is read as no word (section 7.5
names the architect's and the owner's). Tests:
`TestJobPlanLineCountsAmendments`, `TestOffItsStageAmendment`, and
`TestSwarmApplyAnswerAmends` for `# Questions`.

**As built (2026-12-03).** The pending request in the role rule:
`Job.requests` in `internal/swarm/reconcile/amendment.go` is the
maintainer's counted comments beginning `Amendment:` after the
architect's newest text on the issue thread; `Job.amendable` is
`swarm:plan-1-accepted` with an accepted plan or a review stage. The
pass (`apply.go`), with no `swarm:question` on the issue, sets the
turn's `Answerer` to the architect and the job's `Requests`, so the
architect runs in the stage's role's place on the issue thread, at
`swarm:review-2-approved` too, where no role runs otherwise; the
re-plan's rulings and request are not read while one is pending (the
architect answers the request first). The launch writes `amendment`
after the `label` line (`launch.go`), no in-progress stage being
written for the architect; the Task text is section 7.4's row
(`task.go`), the builder plan's re-issue left out until a collection
reads it. `Job.direction` and `Job.questions` leave the requests out.
Until the request's collection (below) the run's `AMENDMENT:` was *off its stage*. Test:
`TestLaunchAmendmentRequest`.

**As built (2026-12-03).** The collection of the architect's run on a
pending request: `collect` in `internal/swarm/reconcile/collect.go`
reads the result's `amendment` line; `offStage` fails its `STANDS:`,
`QUESTION:`, `ANSWER:` and `OVERRULED:` as *off its stage*; its
`BLOCKED:` is T17 from the stage it was launched on, as any; any other
text goes to `collection.amended` in `amendment.go`: marked
`AMENDMENT: ` when it does not begin so (`amendmentText`), collected
by `amend` as the answer's is (above), posted on the issue, then
on the current pull request while it is open, the stage kept and no
plan or slice read from it. The post on the pull request reopens no
head yet (the reopening's, below, which the rule's "On the pull request it
reopens the head" separates from the post); the run's builder plan is
not read, and the plan-changing answer is not posted on the pull
request. Test: `TestSwarmApplyAmendmentCollected`.

**As built (2026-12-03).** The reopening and the re-issue:
`Reopenings` in `internal/swarm/reconcile/thread.go` takes the
architect's amendment posted on the pull request (its comment marked
`role=architect` whose text begins `AMENDMENT:`, `amends`) as a
reopening beside the worker's answer without a commit and the
maintainer's comment, so in `swarm:review-0-ready` and
`swarm:review-1-in-progress` a review from before it stands no more and
the adversary runs again, and the rounds counted it as any reopening
until the reopening was made no round (below).
The collection (`collect.go`) reads an amendment run's
`<run>/io/builder.md` as a plan's (a secret in it fails the run), and
`collection.amended` in `amendment.go` hands one that is not blank to
`reissue`: `builder.md` replaced whole and each slice of the accepted
plan, `plan.md` before its first amendment heading, cut again
(`writeBuilder` in `workspace.go`, which `writePlan` now calls); with
none, `builder.md` and the slices stay. The run's Task text asks for
the re-issue when the amendment changes what a slice builds, its
closing the plan's (`reissueSentence` in `task.go`, section 7.4's row).
The reviewer's Task text after an amendment's reopening is the one
after the maintainer's comment, and the worker's earlier rounds read
`reviewed again after the maintainer's comment` for it. Tests:
`TestSwarmApplyAmendmentReopensHead`,
`TestSwarmApplyAmendmentReissuesBuilderPlan`.

**As built (2026-12-03).** The verb: `daisy swarm amend <n> [--type
<type>] <text...>`, its command table row in `internal/cli/table.go`,
`SwarmAmend` and `swarmAmend` in
`internal/swarm/cmd/swarm_maintainer.go`, `--type` read as the other
verbs read it (`typed`). The words after `<n>` are one comment,
refused as `replan`'s direction is (the swarm's marker, a command
line), blank or none usage; posted on the issue as
`reconcile.AmendmentText`, `Amendment: <text>`, once however often
the verb is run. It refuses a login not in `trusted`, `swarm:question`,
`swarm:plan-2-in-progress`, a stage where a pending request runs no
architect (`reconcile.Amendable`, the role rule's own reading: no
accepted plan) and a run not yet collected, each with section 11's
message. The block's lift, T34, `--cause` and the comment command are
built next (below): until then the verb on a blocked issue posts its request
and lifts nothing, and `amend` is no comment command. Tests:
`TestSwarmAmend`, `TestSwarmAmendRefused`.

**As built (2026-12-03).** The block's lift and the comment command:
`swarmAmend` in `internal/swarm/cmd/swarm_maintainer.go`, on an issue
carrying `swarm:blocked`, posts the request, then each `Blocked by
#<m>` again and clears the flag (`sayAndRehold`, `lift`, as
`unblock`'s; T34, its row in section 5's table and in the explorer's,
`lifecycle_test.go`), at the round limit's second note too (ruling 5 above:
no refusal there); `--cause <word>`, read by `valueFlags`, which
`unblock`'s flags now share, retags the stop first, and is refused on
an issue not blocked. `amend` joins `commentVerbs`, so
`/swarm amend [--cause <word>] <text...>` runs it, and the answers'
list of comment commands names it. Tests:
`TestSwarmAmendLiftsBlock`, `TestSwarmApplyCommandAmend`,
`TestSwarmAmendLiftsRoundLimit`.

**As built (2026-12-03).** The architect is offered `AMENDMENT:`:
the question's Task text in `internal/swarm/reconcile/task.go` asks the
architect to write a plan-changing answer as `AMENDMENT: <the
correction>` in place of `ANSWER:`, its reminder (`architectReminder`)
names it, and the architect's `# Output` block (`roleOutputs`) lists it,
for that answer and for the maintainer's amendment request. Until then
the answer's collection (above) ran only on an `AMENDMENT:` the architect wrote
unprompted. Every architect run's `prompt_hash` changes with its
`# Output` block, and a question run's and a request run's with their
Task texts; no `config_hash` (the block is left out of it) and no
persona default changes. Test: `TestQuestionTaskOffersAmendment`.

**As built (2026-12-03).** The reopening is no round (the maintainer's
ruling of 2026-12-03): `roundReopenings` in
`internal/swarm/reconcile/thread.go` is `Reopenings` less the
architect's amendments, and every count of the rounds (`Rounds`) reads
it: the round limit at a review's collection (`worker.go`), the
reviewer's `This is round <r>` (`task.go`), the pull request's
`review round <r>` in the issue's block (`pulls.go`), the merge gate's
note (`gate.go`) and the scorecard's `review_rounds` (`count.go`). A
head the pair completed on before the amendment and reviews again
after it is still in that round, so the reviews after it do not reach
`max_rounds` where the reviews before it did not. What a reopening
runs is unchanged: the trigger rule, the pair at a review's collection
and the round files under `slices/<s>/rounds/` still read every
reopening, the amendment's among them, and the maintainer's comment
still counts a round. Test: `TestSwarmAmendmentReopeningIsNoRound`.

**As built (2026-12-03).** An amended head merges only re-reviewed
(the maintainer's ruling of 2026-12-03): `ApprovedHead` in
`internal/swarm/reconcile/merge.go` takes a head as approved only when
both newest reviews were submitted after the newest of the architect's
amendments posted on the pull request (`amendmentsPosted` in
`thread.go`, which `Reopenings` now joins to `roundReopenings`). A head
reopened after its approval has then no head both reviews approve, so
no reader merges it until both reviewers approve again (T9). (This
build first left the merge step at `swarm:review-2-approved` to refuse it
as it refuses a head no review approves, T16, the note and
`swarm:blocked`, with the maintainer's relabel to
`swarm:review-0-ready`; corrected the same day: an amendment posted
at `swarm:review-2-approved` no longer reaches the merge step there,
its collection sends the issue back to review, T35, below.)
Every reader of `ApprovedHead` reads it so: the merge queue (12.1), the
merge gate's note (`gate.go`), the issue's pull request block (`open,
approved`, `pulls.go`) and the maintainer's `swarm merge`, which with
the gate on now refuses such a head as one no review approves. The
maintainer's comment is read by none of them, as before. Test:
`TestSwarmApplyAmendedHeadWaitsForReview`.

**As built (2026-12-03).** An amended approved head goes back to
review by itself (the maintainer's ruling of 2026-12-03): the
collection of the architect's run on a pending amendment request
(`amended` in `internal/swarm/reconcile/amendment.go`), launched on
`swarm:review-2-approved`, posts the amendment on the open pull request
and then relabels the issue `swarm:review-0-ready` (`relabel`, as T33's
`overrule` posts and relabels), a new row of section 5, T35 (T32 being
decision 169's), in the explorer's table too. No block and no maintainer's step:
the trigger rule runs the adversary on the reopened head from the next
pass, then the sympathetic reviewer, and once both approve (T9) the
merge step merges it. The re-review hold in `ApprovedHead` stays,
the merge gate on too (a ruling the same day). A request still pending holds
no merge, and the maintainer's own comment there neither wakes a role
nor relabels (the ruling on the open question, unchanged). An issue the maintainer
moved off `swarm:review-2-approved` during the run is not relabelled
(`relabel`'s warning), and an amendment that finds the pull request
merged is posted on the issue alone and moves nothing. Test:
`TestSwarmApplyAmendedHeadWaitsForReview`, reworked.
