# 0200. The slice is the run's plan

From the measured baseline of 2026-12-24 (decision
[196](0196-context-measured-per-run.md)'s records and the hand
measurement before them): the job's workspace (`plan.md`, `builder.md`,
`slices/<s>/slice.md`, the rounds) was 28% of what the worker on
`codex` carried in its calls, 32% from 2026-12-15, a share that each
read pays again in every later call. The worker read `plan.md`,
`builder.md` and `slice.md` whole, as the slice sentence allowed ("then
the builder plan … and the plan, as you need them"). Built on
2026-12-24: `docs/swarm.md` section 7.4 (the slice sentence, the builder
sentence).

**The problem.** Decision [159](0159-one-folder-per-run-and-the-builder-plan.md)
cut each slice's `slice.md` from the plan's step and the builder plan's
section, and the builder sentence already asked each section to hold
all a builder needs, "so that it reads without the plan". The slice
sentence still sent the worker and the reviewers on to both whole
files, so the slice was read beside them, not in their place. Read
read-only on 2026-12-24, the 200 newest live `slice.md` files each
held a builder section; 162 named the Test Plan, 44 by claim number
("Test Plan 1–8", "Test Plan claim 3"), 144 held a `Probe:` line, and
many carried their constraints and decisions under headings of their
own; none named `plan.md` or a plan section by its heading.

**The choices.**

1. **The slice sentence says the slice is this run's plan, and that the
   builder plan and the plan are read only by section, where the slice
   or the Task names one**, with the two commands that list a file's
   `## ` sections and read one (`grep -n '^## ' <file>`, `sed -n
   '<first>,<last>p' <file>`). "Or the Task" covers what the Task
   itself names: the worker reports each Test Plan claim's status and
   the reviewers check them, so `## Test Plan` is a section they read.
   The paths stay in the sentence, and `# Job` keeps its Plan, Builder
   plan and Slice lines, so nothing a member finds today is lost.
   `grep` rather than `rg`: `grep` is in every image that has a shell,
   and nothing guarantees `rg` in a member image.
   Alternative: drop `plan.md` and `builder.md` from the sentence
   altogether; rejected, a slice that names a section, or the Test Plan
   the Task names, must still be readable.
   Two cases the slice does not cover have wording of their own. With no
   builder plan `slice.md` is the plan's step alone, so the sentence calls
   it the run's step and sends the member to the plan's other sections that
   bear on it (2 of the 640 live jobs with a plan). An amendment is appended
   to `plan.md`, while `slice.md` is cut from the plan as accepted, at most
   with a builder section re-issued (decision
   [191](0191-a-plans-correction-is-a-numbered-amendment.md)), so for an
   amended plan (50 of the 640) the sentence adds the command that reads
   every amendment and says that an amendment holds over the slice.

2. **The builder sentence asks each slice's section for the Test Plan
   claims it meets, quoted with their numbers, and the `## ` heading of
   any other section of the plan it relies on.** The live slices cited
   claims by number without their text, and cited no section by its
   heading, so a member following "read by section" had nothing to
   follow. Quoting the claims puts in the slice what the worker reports
   on and the adversary probes; naming a heading gives the read its
   target. No other line of the architect's Task changes.

No limit, count or check is added: nothing refuses a slice that cites
no section, and the Task's other sentences are as they were.

**What it changes for a live swarm.** After a restart onto this build,
every worker and reviewer `system.md` with a plan holds the new
sentence, and every architect `system.md` that asks for a plan the new
builder sentence; their `prompt_hash` changes with them (decision
[196](0196-context-measured-per-run.md)'s records hash the file), so
the scorecard's By configuration splits before from after. The effect
is read by window, as decision
[198](0198-the-task-through-the-instructions-channel.md)'s is: the
`context system` line grows by about 160 bytes (the architect's by
about 130), `context prompt` is unchanged; the saving shows in the worker's `calls` and input per run,
and in the share of its tool outputs that are `/job/memory/` reads
(whole `cat` of `plan.md` and `builder.md` giving way to `sed -n`
ranges), against the 28–32% above. Its quality guard is the reviewers'
blocking findings of kind `claim` and `test`, and stops of cause
`plan`, per merge, which should not rise.

**Status.** In force. Amends decision
[159](0159-one-folder-per-run-and-the-builder-plan.md) (how a worker
and a reviewer read the slice beside the plan) and section 7.4's slice
sentence and builder sentence.
