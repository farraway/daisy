# 0199. The worker's own check

From a live swarm's report of 2026-12-15, filed on the maintainer's
yes. Built on 2026-12-24: `docs/swarm.md` sections 3
(`repos[].worker_check`, the error table, `repos[].check`), 7.4 (every
worker text's check sentence), 7.9 (The declaration), 7.11 (rule 9,
the gates sentence) and 11 (the wizard keeps the file's).

**Why.** The worker's Task told it `Run "<check>" before you finish and
quote its last result.`, `<check>` the repository's `check`, since the
Task's first build. Daisy then runs the same `check` on the head the
worker pushes (7.6, step 4), and the merge check runs it again on the
merge unless its tree already passed (decision
[186](0186-the-merge-check-keyed-on-trees.md)). So every slice ran the
whole check at least twice, and the worker's run was the one no gate
read. On the live swarm a full run took about 9 minutes on 8 cores (45
to 58 CPU-minutes a worker run); with four members at once the
machine's load reached 40 to 76 on 16 cores, and under that load
Daisy's own check failed in its environment (a package untouched by the
change hit its test timeout), blocking issues for the maintainer. The
swarm's repository notes told the worker to run a faster target and
leave the full check to Daisy; the Task's sentence, later in
`system.md` and more specific, overrode them in every run sampled.

**The rule.** A repository may declare `worker_check`, one argv as
`check` is (each element non-empty; `[]` refused, the field removed to
name `check`). The worker's check sentence names it in place of
`check`; the gates sentence after it (rule 9) still names `check`,
which Daisy runs on the pushed head, so the worker knows its own run is
not the gate. Absent, the sentence is `check`'s, and `system.md` is
byte for byte as before. Nothing else reads it: Daisy's check after a
worker run, the merge check, the check of `base` and the `# Repository`
clone line all name or run `check`. A repository with `check` `[]` may
declare one: the worker is told to run it, and the forge's gates
sentence follows, as with no check. `init` asks for none and keeps the
file's, as it keeps `check`.

**Alternatives.** The Task's sentence deferring to the repository's
notes ("Run the check the repository notes name for a worker, or, where
they name none, `<check>`") needed no new field, but the swarm then
depends on a sentence in prose it cannot validate, and an unclear one
brings back today's behaviour silently. Dropping the sentence, so the
worker runs only what its persona prompt suggests, changes every
swarm's prompts and loses the quoted result the reviewers read, for the
swarms the full check costs little. Refusing `worker_check` without
`check`, as `deps` is refused, would forbid a repository whose only
check is the worker's (a linter), which nothing requires.

**Left open.** A separate `repos[].merge_check`, the argv the merge
check runs (asked on 2026-12-11, so that the merge gate can be
stricter than each worker round's), changes the tree rule of decision
186, which credits a worker run's passed `check` at the merge: it waits
for the maintainer's decision.

**As built (2026-12-24).** `declare.Repo.WorkerCheck`
(`worker_check,omitempty`) and `Repo.OwnCheck`; `checkRepos` refuses an
empty element and `[]`; the wizard copies the file's; the worker's Task
(`task.go`) names `OwnCheck` in the check sentence and `Check` in the
gates sentence. Tests: `TestRenderWorkerOwnCheck` (declared: only the
sentence changes, the gates sentence still `check`'s; absent or equal
to `check`: `system.md` byte for byte; with `check` `[]`: the sentence
and the forge's gates), `TestValidateNamesTheField`'s two rows,
`TestFormatWorkerCheck` (written after `check` on the repository's
line, read back byte for byte, `[]` from the file refused),
`TestWizardKeepsTheFilesWorkerCheck`.
