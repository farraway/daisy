# 0170. Capacity: fallback models, adopted runs, slots per role, token pacing and the deadline

From the roadmap's capacity work (capacity is a resource Daisy manages), specified on 2026-11-21. Specified before its build: `docs/swarm.md` section 7.10, with the changes it makes marked in sections 1, 2, 3, 5, 6, 7.2, 7.4, 7.7, 8, 9 and 11; to be built in later steps, the fallback and the adoption first. Amends decisions [5](0005-budget.md) (a token pacing beside the money budget), [24](0024-the-container.md) (the container runs detached), [26](0026-the-wall-clock-is-applys-not-stop-timeouts.md) (the wall clock is the run's record's), [62](0062-the-lifecycle-and-the-verbs-as-first-built.md) and [89](0089-the-pass-and-the-gates.md) (a capacity fault pauses nothing) and [137](0137-restart-onto-a-new-build-when-idle.md) (a restart waits for no idle pass).

**The maintainer's rulings of 2026-11-19:**
ordered models per persona, across providers; a refused model or
provider unavailable until its stated reset; the change noted on the
issue and notified (reversing section 1's "no fallback on a
provider's failure"). Launches paced to token budgets per subscription
provider that the maintainer declares in `swarm.json`, no defaults; the
money `budget` stays shown, not enforced. A restart adopts
running containers, each run's stdout to a file in its run directory,
the new process enforcing their wall clock. And of 2026-11-15: "Once an agent consumes 80% of its limit inform it and
ask it to consider breaking up the work."

**The evidence.** Provider quotas and credits stopped the swarm six
times in eight days (2026-11-12 an OpenAI usage limit, 3.4 h paused;
xAI's 402 on 11-14 and 11-18; Fable's credits on 11-15 to 17, five
architect runs failed; OpenAI's limit again from 11-19 04:37Z), each
needing a ruling and a hand edit of `swarm.json`, five of eleven
persona commits forced by quota or undoing such a change. Review slots
on one provider queued nine jobs (`I11`). New builds waited 23 h in all
for an idle pass (`I10`); a finished run went uncollected for up to 20
minutes; an architect lost 45 minutes of planning at its time
limit with nothing written. The service journal holds the
messages: `You've hit your usage limit. … try again at 3:53 PM.`
(codex) and `API error (status 402 Payment Required): Grok Build usage
balance exhausted` (grok), the second stating no reset.

**The rules**, quoted in the same words by `docs/swarm.md` section 7.10:

1. **Fallback.** A persona may list `fallback` models in order, and a
   run of the role launches on the first of the persona and its
   fallbacks whose model is available on a free credential of its
   provider. A provider's fault for a limit, a quota or the credit makes
   that model unavailable on that credential until the reset its
   message states, or until `swarm resume` when it states none; it
   pauses nothing and blocks nothing, and each change is noted on the
   issue and notified.
2. **Adoption.** Every container Daisy starts runs detached and writes
   its output and its exit status to files in its run's directory, so
   any `apply` collects a run whose container is gone, with its cost
   and its fault, and stops one at the deadline its run records,
   whichever `apply` launched it. A restart re-executes at the first
   pass's end after the request or a new build, members running.
3. **Slots per role.** A persona's, or a fallback's, `slots` names the
   slots of its provider it may take; `status` shows each role's queue
   and names the bottleneck.
4. **Pacing.** A credential whose provider declares `tokens` in `keys`
   is not given to a launch while the tokens of its runs started in the
   last 24 hours have reached `per_day`, or those of the last 7 days
   `per_week`; the money `budget` stays shown and not enforced.
5. **The deadline.** A member is told its deadline; at 80% of its
   `timeout` Daisy writes `/job/io/deadline`, asking it to write its
   output now or propose how to split the work; a run stopped at its
   deadline has the output it had written posted with its failure.

**The unit of capacity is a model on a credential.** A slot is one
login with its own quota, and the roadmap's own example, the architect
on `claude-fable-5-2` then `claude-opus-5-5`, falls back within one
`anthropic` credential when Fable's credit is spent: so a capacity
fault marks the pair the run used, its credential (`env`, or slot `j`)
and its model, not the provider. Marking the whole provider was the
alternative; it would skip the roadmap's fallback, and a quota that is
the account's costs one more faulted run per model, each failing at its
first request. The faulted run stays a swarm fault (T22, relaunched)
but counts towards no pause: the pause on two faults in a row exists to
stop a broken machine, and a quota is not one. With no entry
available the role waits, nothing posted: no job fails for capacity.

**A stated reset, or the maintainer.** The reset is read from the
fault's message by the provider's adapter (`Reset`), the only reader
of each CLI's words: `codex`'s `try again at <h>:<mm> <AM|PM>` is the
first such time after the fault in UTC, the container's zone (the
image sets no `TZ`), *to confirm* on the next such fault; no other
message is known to state one. A message that states none (xAI's 402,
a balance only a payment refills) leaves the pair unavailable until
the bare `swarm resume`, the maintainer's word, as a fault's pause is
today. A retry after a fixed time was the alternative; it is a limit
no ruling set (praxis rule 16), and a probe run against a spent
balance fails as the first did.

**The collection reads the run as it was launched.** A run's stdout is
read with the adapter of its own `persona` line: the role's persona in
`swarm.json` may be another by the time the run is collected, the
moment a fallback or a hand edit makes it so (built on 2026-11-21;
before it, the collection read the current one).

**The note is the issue's, not a stage's.** A run on an issue
launched on another entry than the role's previous run there gets one
`kind=capacity` note, and one more when it is back on the persona; like
the gate note it is no counted entry, so it wakes no role and no prompt
shows it. Notify tells each unavailable pair once, by its line. The
scorecard's By configuration separates a fallback's runs already, which
is how the roadmap asks to see what a weaker model costs.

**Detached containers, their output in files.** The ruling asked for
each run's standard output in a file of its run directory; Daisy makes
every container write its output and its exit status into its run's
directory (the member's `sh` already writes `<run>/io/exit`, the exit mark of decision
[86](0086-the-collections-kept-lines.md), here extended to `<run>/io/stdout` and
`<run>/io/stderr`; a step's into `<run>/step/`), and runs it `--detach`, so no
process holds a container's streams. Any `apply` then collects any run
by its record, with its cost and its provider's fault, which an
*ended* run lost; and the deadline is a line of the record, `started`
plus `timeout`, which whichever process holds the run enforces by a
timer, to the second. Keeping `docker run` attached and having a new
process read `docker logs` of an adopted container was the alternative:
it keeps the output in the daemon's log driver rather than the run's
directory, and needs each container kept after its exit until
collected. The uncollected finished run (a run of this process whose
wait had not returned was skipped) is gone by construction: no wait is left to
return.

**The restart waits for nothing.** With every run held by its record,
the loop re-executes at the end of the first pass after a request or a
new build, and its successor holds the runs; the idle pass, which kept
builds waiting 23 h, goes. A signal likewise ends the loop at its pass's
end without draining, so `systemctl stop` leaves members running for
the next `apply`. The build is told by size, modification time and
change time (a copy that keeps the times was missed by size and
modification time), hashed when one changes.

**Slots per role and the bottleneck.** `personas.<role>.slots` (and an
entry's) lists the slots of its provider it may take, so the maintainer
gives the reviewers their own logins rather than editing `max_members`
or the slots by hand; absent, every slot, as now. `status`'s
`Capacity:` block shows each role's queue, what holds it and the role
with the most issues waiting for a credential: intervention
`I11`'s remedy. A pool object under `keys` was the alternative; it would name
the roles in two places.

**Pacing by tokens, per credential, over the last day and week.** The
maintainer declares `keys.<provider>.tokens`, no default, counted for
each credential apart, since a slot is one login with its own quota; a
credential that has reached its budget is passed over as an
unavailable one is, so pacing and the fallback are one mechanism. The
windows are the 24 hours and 7 days before a launch, as the providers'
own limits roll, rather than calendar days; the tokens are those the
run's record counts, the cache's included. Spreading the budget evenly
over the window (an allowance growing with the hour) was the
alternative; it is a second limit no ruling set. The money `budget`
stays as section 3 specifies it.

**The deadline told, the warning written, the partial output posted.**
Every Task text names the run's deadline and the file
`/job/io/deadline`, which Daisy writes at 80% of `timeout`: no CLI
takes a message into a running session, and a file the member is told
to look at is the one channel all three have. At the deadline the run
is stopped as before (`docker stop --time 30`, no new grace period),
and the output it had written is posted with the timeout's note, after
the secret check, never read as the role's text, so a half plan informs
the maintainer without becoming the plan.

**As built: `fallback` declared (2026-11-21).** `personas.<role>.fallback` is read
strictly, each entry exactly the persona's four fields; an entry's
`slots` waits for rule 3's build and is refused until then as an
unknown field (built on 2026-11-26, below). Validation reads the persona, then each entry in order,
each field by the persona's rule, naming `fallback[<i>]`; an entry with
the provider, model and effort of an earlier one is refused naming the
earlier (`the same as personas.<role>` or `the same as
personas.<role>.fallback[<j>]`), so one model at another effort is
another entry. An entry's provider without a credential is refused as a
persona's is, `keys: no credential for provider "<p>"`, after `keys`'
own checks. `Format` writes the list after `co_author` on the persona's
line, each entry as one object; `init` asks nothing of it and keeps the
file's, whatever its answers for the persona. Tests:
`TestValidateNamesTheField`, `TestFormatFallback`,
`TestWizardKeepsFallback`.

**As built: the collection reads the launched persona (2026-11-21).** The adapter that
reads a collected run's stdout, its usage, cost and provider fault, is
its record's `persona` line's; a run without the line, launched before
2026-11-12 or refused before its credential, is read by the provider its argv names, and failing that
by `swarm.json`'s, the order its metrics row already took, now one
function for both. Test: `TestSwarmCollectsWithTheLaunchedPersona`.

**As built: `Reset` (2026-11-21).** Each adapter has `Reset(fault, at)`. `codex`'s reads
the first `try again at <h>:<mm> <AM|PM>` in the message, `<h>` 1 to 12
and the marker in capitals as the live journal writes them (`12:05 AM`
is 00:05, `12:30 PM` 12:30), as that time on `at`'s day in UTC, or the
next day's when that is not after `at`, so a fault in the very minute
it names is read as the next day's; any other shape states none.
`claude`'s and `grok`'s state none, `claude`'s `usage limit
reached|<number>` among them: the number is no reset a ruling read.
Test: `TestReset`.

**As built: the capacity line, the launch and no pause (2026-11-21).**
The collection of
a run in a fault whose message is a capacity fault writes its line to
`<state>/capacity`, the credential from its `credential` line
(`<provider>/env` or `<provider>/<j>`), the model from its `persona`
line, the time `Reset` reads from the run's end, RFC 3339 in UTC, the
reason the provider's message as its `fault:` line holds it; a batch
run's fault the same. A run without either line, launched by an older
Daisy, writes none. Each launch reads the file first and takes the
first entry with a credential: an `env` one no line names with the
entry's model, or a slot of its provider that no running container
holds (the running set read again then) and no line names with the
model; the slot taken is then the first such that is free, as before.
An entry passed over for a busy slot is passed over as a spent one is,
so a role with a fallback no longer waits for its persona's slot. With
none, the role waits before anything of the run is made: no run
directory, nothing posted, and a block the launch's preparation would
have found (a kept file it cannot use, bad slices) waits with it. A
line not of the file's form is the pass's error naming the file and
the line, which the bare `resume` clears. Two faults in a row pause
only when neither is a capacity fault: a capacity fault is read as no
fault by the pause's rule. A line whose time has passed is removed
after the pass's collections and before its launches, its `Capacity:`
line printed; its journal line is not queued, since the journal's
lines are a run's each and this one names none (open, for the
maintainer). The bare `resume` removes the file, printing `Capacity
released: every model is tried again at the next pass`. The worker's
commits, and a notes commit, carry the `co_author` of the entry the run
launched on, found in `swarm.json` by its `persona` line (the persona's
when none matches). `runner.TakeSlot` takes the slots it may take as a
list, which rule 3 narrows. Tests: `TestSwarmFallbackOnACapacityFault`,
`TestSwarmCapacityUntilTheReset`, `TestSwarmResumeClearsCapacity`,
`TestSwarmRoleWaitsWithNoModelAvailable`.

**As built: the note and notify (2026-11-21).** At a launch on an issue, once its
container has started, the entry it launched on is compared with the
`persona` line of the role's newest run there by number that has one;
an issue with none is compared with the persona, so a first run on a
fallback is noted and a first run on the persona is not. On a fallback
the note names the persona in `in place of` (not the previous run's
entry) and, after a colon, each line of `<state>/capacity` whose
provider and model are an entry's passed over, `; ` between them; an
entry passed over for a busy slot alone has no line, and with no line
the note ends at the persona. Back on the persona it is `… again.` Its
marker is a reconciler's kind, so no count, trigger or prompt reads
it; `apply` prints `#<n> capacity note posted`. A batch run's change is
not written: the journal's lines are a run's each, and that line
belongs to no run (open, with the removal's line). Notify's item is
each line of `<state>/capacity`, its key the line, told after a fault's
pause. Tests: `TestSwarmCapacityNoteOnTheIssue`,
`TestSwarmNotifiesCapacity`.

**As built: the detached member (2026-11-22).** A member runs `docker run --detach
--rm`, its `sh` writing the CLI's streams to `/job/io/stdout` and
`/job/io/stderr` beside `/job/io/exit`. `docker run --detach` is run
to its end, once the container has started; a status other than 0 (a
missing image's 125) is the launch's failure, `launch-failed` and
`fault: launch: docker run: exit <code>: <docker's first line of
error>`, since no container started and nothing is left to collect,
where an attached run's was *Docker's own exit*, `exited <code>`;
a 125 to 127 of the CLI's, which the `sh` writes, is still `fault:
exit <code>`. This process waits on its member with `docker wait
<name>`, a container already gone (`No such container`) no error, and
keeps the wall clock as a timer of `timeout` from the launch, which
stops it and makes it a timeout. Once the wait returns the collection
reads `<run>/io/exit`: a status is `exited <code> <time>`, `<run>/io/stdout`
and `<run>/io/stderr` copied to `<run>/stdout` and `<run>/stderr`, each read
only when a regular file (a link is never followed, as `out.md`), the
cost and the provider's fault read from that stdout; no status, the
container killed outright, is `abandoned <time>` (7.7), where an
attached run's was `failed: exit 137`. The slot's lock is released once
`docker run --detach` has returned; the secret check reads the slot's
login again at the collection, beside what the launch read. A run
launched attached, before the build, keeps its exit mark,
`"$@"; s=$?; …`, which *ended* still reads. Tests:
`TestMemberArgvDetachedWithStdoutFile`, `TestArgs`,
`TestDockerStartAndTheWallClock`, `TestDockerStartRefused`.

**As built: the step's files (2026-11-22).** The check and the dependency step run
`docker run --detach`, their argv under `sh -c '"$@" >/job/step/out
2>&1; s=$?; echo "$s" >/job/step/exit; exit "$s"' sh`, `<run>/step/`
removed and made again before each step starts (a rerun's too, 7.9)
and mounted at `/job/step` after the step's other mounts; every
container Daisy starts is now detached, so the attached `docker run`
and its streams are gone from the runner. At a step's end its `out` is
written to `<run>/check.out` or `<run>/deps.out` (an empty one when it
left none, and at a timeout what it had written), its `exit` the
status of `<step> exited <code>`, 125 to 127 its fault as before. A
step whose container is gone, its apply's or another's, with its
`exit` written is collected from these files; with none, a step
whose apply died or a container killed outright, it is started again,
as a step whose apply died was. Test:
`TestSwarmCheckCollectedFromItsFiles`.

**As built: any apply collects any run (2026-11-22).** A launch records
`deadline <time>` after `started <time>`, `started` plus `timeout`,
and a step `<step> deadline <time>` after `<step> started <time>`: the
line that tells a run launched detached, by this build, from one
launched before it. At each pass a run with `started`, no end line and
a `deadline` line whose container is gone is collected from its files:
with `<run>/io/exit` holding a number, `exited <code> <time>` (the
pass's time), its streams copied, its cost and its provider's fault
read, as its own process's collection does; with none, abandoned. A
run without the line is collected by the rules before (*ended*, its
out.md and no cost). A run or a step of this process whose wait has
not returned is collected the same way once its container is gone from
the pass's running set and its status is written, its wait then
forgotten: a wait is a wake-up, the files the record. A
container gone with no status while its wait has not returned is left
to its wait, which a timer's stop ends as a timeout. Tests:
`TestSwarmApplyCollectsItsOwnFinishedRun`,
`TestSwarmAdoptedRunKeepsItsCostAndFault`.

**As built: the deadline enforced whoever launched the run (2026-11-22).** A pass that
finds a run's container running, the run launched detached (its
`deadline` line), compares the pass's time with the recorded deadline:
past it, the container is stopped (`docker stop --time 30`) and the run
recorded `timeout <time>` and `failed: timeout after <timeout>`, its
streams copied and its cost read, and collected as a timeout (T17),
not abandoned; before it, the loop holds the run as its own with a
timer at that deadline (`Runner.Watch`: `docker wait`, and the stop at
the deadline, a timeout), which a later pass records as it records its
own launches. `--once` holds none, its passes stopping a run past its
deadline. A step likewise by its `<step> deadline` line, stopped as a
`<step> timeout`. This process's own launches keep their timer of
`timeout`, now set to the deadline the launch recorded. A run launched
before the build keeps *orphan over time*, by `started` and `timeout`.
`failed: timeout after <timeout>` names `swarm.json`'s `timeout` as
before, not the run's own recorded span. `--once`'s drain waits for
the runs it launched, never for one it holds for another process.
Tests: `TestSwarmAdoptedRunStoppedAtItsDeadline`,
`TestDockerWatchStopsAtTheDeadline`.

**As built: the restart and the signal (2026-11-22).** After a pass that no
signal ended, the loop re-executes when `<state>/restart` exists or a
new build has stood a pass, whatever runs: no idle pass is waited for,
and `Restart pending` is gone. `<r>` is the containers of this swarm a
new read of the running set holds (a failed read is `⚠ restart:
<error>; not restarted at this pass`, as before); stdout says `Restart
(<why>): <r> running; re-executing <daisy> swarm apply` and the
journal line `apply re-executed (<why>), <r> running`. Before the exec,
and before the loop ends at a signal, each container this process held
whose wait has returned has its end line written (`Record`), so the
next process collects it as it ended, a timer's timeout among them,
rather than as abandoned. The build's stamp is its size, modification
time and change time (`ops.ChangeTime`, `st_ctim` on Linux,
`st_ctimespec` on Darwin, FreeBSD and NetBSD, none elsewhere, where
size and modification time tell it alone), the content hashed when one
changed, a new build waiting a pass as before. A signal ends
the loop at its pass's end, exit 0, with no drain: the second signal's
exit 130, which ended a drain, goes with it. `swarm restart` says
`the running apply re-executes itself at the end of its next pass`.
Tests: `TestSwarmApplyRestartsWithMembersRunning`,
`TestSwarmApplyRestartSeesAPreservedTimesCopy`,
`TestSwarmApplyRestartWaitsForTheCollection` (revised: an uncollected
run no longer holds the restart, the next process collects it),
`TestSwarmRestartRequested`, `TestSwarmApplyLoop`.

**As built: `claude`'s usage credits (2026-11-22).** A model that runs on usage
credits the account has spent ends a `claude` run in an `is_error` result
whose message is `You're out of usage credits. Switch to another model …`;
its 429 and its code, `model_requires_usage_credits`, are the fields
`api_error_status` and `api_error` beside it, so no word of the message
was one of `Capacity`'s, and four architect runs on `claude-fable-5-2`
ended `failed: exit 1` and blocked their issues. `out of usage credits`
joins the limit's words, so the result is a provider fault and a capacity
fault: `capacity` in its record, its line in `<state>/capacity` until
`resume` (`claude`'s `Reset` reads none), the role launched on its next
entry, nothing paused or blocked. The shape was read from Claude Code
2.1.328's binary (the message's two forms in a headless run and the
result's schema), and the status, the code and the message from the live
runs' report; it was confirmed on 2026-11-22 on the standard output of
four live architect runs, `196-architect-1` to `199-architect-1`: each
is one JSON object with `is_error` true, `api_error_status` 429,
`api_error` `model_requires_usage_credits` and `result` `You're out of
usage credits. Switch to another model to continue.` Reading `api_error_status` 429 or the code instead was the alternative: it
would catch the refusal's other texts (`<model> requires usage credits.`,
a monthly spend limit, a team's pooled budget), but the fault's text is
what `Capacity` reads again from the run's `fault:` line, so the code
would have to be written into it, and those texts are not this step's
claim. Tests: `TestClaudeOutOfUsageCredits`,
`TestSwarmFallbackOnACapacityFault`, `TestSwarmApplyRecordsDaisysOwnCause`.

**As built: slots per role (2026-11-26).** `personas.<role>.slots`, and a fallback
entry's `slots`, list the slots of the provider's `slots` credential
the entry may take, each 1 to that count, none twice, one or more; on
a provider whose credential is `env` it is refused, `<provider>'s credential is env, which has no slots`. `Format` writes it after `co_author`, an entry's inside its
object; `init` keeps the file's. A launch takes the entry's slots in
their order, the first free one no line of `<state>/capacity` names
with the model, so `runner.TakeSlot` is given that list; an entry
without `slots` takes every slot, lowest first, as before. `status`'s
`Capacity:` block reads each role's queue as the role rule decides it
(rules 1 to 3 of section 6) from the issues, their pull requests'
threads, the running set and the runs' records; the re-plan between
slices, which reads the rulings from the mirrors, is not read, the
worker standing there for the architect, and the owner's batch and the
QA are no issue's and count in no queue. A queue waits when the swarm
is paused (`swarm paused`), when this
swarm's running containers fill `max_members` (`max_members reached`)
or no entry has a credential it may take, each entry's why joined by
`; `: `<provider>/<credential> <model> unavailable until <time>` per
credential a line names with the model, and `no free slot of
<provider> <j>, …` for the slots a running container holds. The
bottleneck is the first role, in section 3's order, of those with the
most issues waiting. Tests: `TestTakeSlotForARole`,
`TestSwarmStatusCapacity`, `TestValidateNamesTheField`,
`TestFormatFallback`.

**As built: pacing by tokens (2026-11-26).** `keys.<provider>.tokens`, `{"per_day",
"per_week"}`, one or both, each an integer above 0 (`no budget
(per_day or per_week)`, `<n> is not greater than 0`). A launch reads
each run's record, its `credential` line naming the credential, its
`started` line the time and its `cost` line's input and output the
tokens, a run without a cost line counting none; a credential whose
runs started in the 24 hours, or the 7 days, before the launch have
reached that window's limit is passed over as a line of
`<state>/capacity` makes it, the same `heldBy`, so pacing and the
fallback are one mechanism. The time it frees, which `status` shows, is
per window the start of the run, oldest first, whose leaving brings the
rest below the limit, plus the window, the later of the two when both
are reached. `status`'s `Capacity:` block names it `<provider>/<credential>
at its token budget until <time>` and prints a line per credential of a
provider with `tokens`, its tokens in each window against the limits
declared. Tests: `TestSwarmPacedByATokenBudget`,
`TestValidateNamesTheField`.

**As built: the deadline (2026-11-26).** The launch reads the clock once, before
the Task text is written: the run's `started` and `deadline` lines and
the deadline its text names are that time and that time plus
`timeout`, so the three agree; reading it again for the record, after
the clones, was the alternative, and would name a deadline earlier than
the one enforced by the clones' time. Every Task text's closing
paragraph ends `Your run is stopped at <deadline> (<timeout> after its
start). If /job/io/deadline appears, …`. The warning's timer is the
runner's, `runner.Warning` given to `Start` and `Watch`, beside the wall
clock's in `docker wait`'s select, so no loop's own clock is read for
it; the adopting loop arms it from its adoption unless the record holds
`warned`, and `--once`, which holds no adopted run, warns none. At it
the process writes `<run>/io/deadline`, `80% of your time is used
(<used> of <timeout>); you are stopped at <deadline>. Write your output
now; if the work cannot finish, write what you have and propose how to
split it.`, `<used>` 80% of the run's span rounded to the second, and
records `warned <time>`, or `warning not written: <error>` when the
file cannot be written (the timer's goroutine prints nothing; a
result's appends are serialized for it). A run stopped at its deadline
is a timeout as before; its T17 note then holds, after the failure's
sentence and before the resume sentence, `Its output when it was
stopped:` and its `out.md` trimmed, in paragraphs of their own, cut by
7.5's rule as the note's head, or, holding a secret the member was
given, `Its output when it was stopped held a secret the member was
given and is not posted.`; the text is never read as the role's. Tests:
`TestTaskTextNamesTheDeadline`, `TestSwarmDeadlineWarnedAt80Percent`,
`TestSwarmTimeoutPostsItsPartialOutput`,
`TestDockerWarnsBeforeTheWallClock`.

**As built: the maintainer's rulings on that build's open questions (2026-11-26).**
While the swarm is paused, every waiting queue's why in `status`'s
`Capacity:` block, and the bottleneck's, is `swarm paused`, before
`max_members reached` and the entries' whys, as `max_members` is named
when it holds them. A role's why keeps every entry's, as built. A
`slots` list on an entry whose provider's credential is `env` is
refused naming the cause, `<provider>'s credential is env, which has no
slots`, where it was `<provider> takes no slot`, the words of
`keys.<provider>.slots` for a provider whose adapter takes none, which
stay. Tests: `TestSwarmStatusCapacity`, `TestValidateNamesTheField`.

**As built: xAI's resource-exhausted (2026-12-24).** `grok`'s error
object `resource-exhausted: The model is currently at capacity due to
high demand. …` is a capacity fault naming no reset, read by the word
`resource-exhausted` among `limitWords`. Two adversary runs on
`grok-4.7` (2026-12-10 on one swarm, 2026-12-16 on another) had ended
`failed: exit 1` and blocked their issues, each released by hand with
`unblock`; they now fall back to the role's next entry, the line in
`<state>/capacity` held until `resume` as for every fault stating no
reset. The refusal is for high demand, not a spent balance: its message
asks to try again and states no time, and the next xAI run of each of
the two swarms, started within 25 minutes, succeeded. The line stays all the same,
on that slot alone, so a spike that refuses a run on each slot keeps both
reviewers off the model until `resume`. Test:
`TestGrokResourceExhausted`.

**As built: `claude`'s other credit refusals (2026-12-24).** The
siblings of `out of usage credits` that the 2026-11-22 entry left out,
`<model> requires usage credits. Switch models to continue.`, `You've
hit your monthly spend limit. …` and a team's pooled group budget
(Claude Code 2.1.358's strings; no live run has met them), are
capacity faults naming no reset, read by `requires usage credits`,
`spend limit` and `group budget` among `limitWords`, where they had
ended `failed: exit 1`. The message, not the result's 429, is read, as
before, so `Capacity` reads the `fault:` line again alike. A spend
limit or a budget may state its reset (`It resets …`); `claude`'s
`Reset` reads none, so its line is held until `resume`. Test:
`TestClaudeCreditRefusalsAreCapacity`.
