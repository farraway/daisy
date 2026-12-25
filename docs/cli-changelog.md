# The `daisy` CLI — Changelog

How [docs/cli.md](cli.md), the binary's contract, came to say what it
says. On 2026-12-15 the contract was separated from its build history:
its entries had named the step of the Go port, or of a later plan, that
built or changed each command. What those passages recorded is kept
here, grouped as the contract is, each line dated by the commit that
made the change. The swarm's own history is
[docs/swarm-changelog.md](swarm-changelog.md).

## Command tree

- undated: the Swarm group joined the cli table a verb at a time, as each verb was built.

## Renames

- 2026-11-01: the Go port's renames, each applied to prompts/, templates/, docs/ and AGENTS.md in the commit that ported the command: build became prompt build (2026-11-01), the three hyphenated plan scripts became plan new, plan pickup and plan archive, commit's --home and --not-home became the bare form and --root, init --new was removed (home new, then init), optimize's --dry-run, --force and --list gave way to the briefing and optimize apply, and identity list was added.

## Common behaviour

- 2026-11-01: daisy's usage errors exit 2 since the Go dispatcher (the bash exited 1); while the port was in progress the binary knew every command of either side, so an unknown name never reached the bash.
- 2026-11-01: the bash's default-home fallback, which nothing reachable through daisy read once prompt build was Go, was deleted with the bash.
- 2026-11-01: test needs no workspace, and healthcheck runs the commands' --healthcheck hooks in-process, once the bash was deleted.
- 2026-11-01: optimize lost its API loop: it holds no API key and reads no model or editor setting.
- 2026-11-01: install finds its root without DAISY_ROOT, from the binary's own path; 2026-11-02: it refuses a DAISY_ROOT naming another root.
- 2026-11-10: the swarm verbs find their swarm in a swarm repository's clone, and check-secrets runs in a swarm as well as a workspace; decision [105](swarm/decisions/0105-finding-the-swarm-and-its-secrets-as-built.md).
- 2026-11-12: metrics add writes without committing, as feedback does.
- 2026-11-14: home new's first commit, made by its own add -A and commit since the port, goes through gitx.Repo.Commit as every other home commit.
- 2026-11-15: swarm list, and swarm journal without --mark, run under ReadOnly.
- 2026-11-16: help reads a noun phrase of any length (help swarm prompt lists swarm prompt build; it was exit 2), and the (read-only) mark and each entry's Ops row come from the cli table.
- 2026-11-16: --json on files and swarm status, then on the other read-only commands (status, list, tasks, projects, metrics, swarm list, swarm journal); a caller tells success by the exit code alone.
- 2026-11-16: healthcheck's marks are coloured only on a terminal, never under NO_COLOR or TERM=dumb.
- 2026-11-16: the newcomer's path ends each step with its Next: line (install, home new, home add, init <identity>).
- 2026-11-16: add, cancel and priority join the committing commands; --co-author "Name <email>" on every committing command (DAISY_CO_AUTHOR already gave the trailer).
- 2026-11-27: swarm init and swarm prompt build join the committing commands; decision [178](swarm/decisions/0178-the-maintainers-swarm-commits.md).

## daisy init

- 2026-11-01: daisy init in Go; init --new removed; .cursorignore among the .gitignore entries init adds.
- 2026-11-12: init's bare form re-initializes the binding it is in, and init installs the root's skills and its Read and Edit rules in the workspace, where install had put them in ~/.claude.

## Day, Plans, Homes, Prompts and skills, System (the Go port)

- 2026-11-01: the port to Go, each command's bash script deleted as its Go form landed: status and files; log, done, tasks and projects; new-day, new-week and rotate; prompt build, list and help (help's Command Reference rendered from the table once the bash was gone); init, clean, install, home and identity list; plan new, pickup and archive; feedback, eval and optimize; healthcheck, check-secrets, commit and test, with daisy.sh. Until healthcheck was Go, log and done ran the bash healthcheck.sh through Ops.Exec; prompt build's --output, which the bash init passed, went with the bash init.
- 2026-11-01: help <skill> ends the Rules section at an `# ` heading too; before, an `# ` heading and what followed it to the next `## ` were printed as rules.
- 2026-11-01: new-day and new-week lose the pending-feedback nudge, with optimize's --list.
- 2026-11-01: rotate's invariant restated: every rotated block is in exactly one month file and one year file, and in the last-14 window while among the fourteen most recently rotated, where it had said "exactly one window file".
- 2026-11-01: commit refuses a home inside the root's repository; before, its commit was path-scoped into the root's history, which a push publishes. A top-level home/ is root content since; the bash excluded it as the pre-split layout.
- 2026-11-02: new-day and new-week resolve their template home-first, as prompts are.
- 2026-11-02: install refuses a DAISY_ROOT that resolves to another root than the binary's, and an rc line naming another root no longer reads as installed: a stale export had sent an install, and ~/bin/daisy, to the old root.
- 2026-11-13: optimize's rewrite threshold is 3, fixed; it was 10.
- 2026-11-12: daisy metrics and metrics add (2026-11-15: metrics --swarm and --since, for /daisy swarm connect's metrics since a model or prompt change).
- 2026-11-15: daisy version, and make install-dev's check of the installed commit.
- 2026-11-16: daisy files <name> prints one resolved path.
- 2026-11-16: daisy add, cancel and priority; before, the agent edited todo.txt and today.md by hand.
- 2026-11-16: a start rotates only into a period not yet started; a quick start on a started day prints the started-day line naming today.md's date (it printed `✅ Day already started: <YYYY-MM-DD> <Day>`, the clock's date).
- 2026-11-16: daisy metrics gains tokens_cached and the per-plan lines (tokens per code line, the figure the 2026-11-15 design review compared plans by), the reverted steps and pull requests, and the reviews' effect; metrics.csv gains tokens_cached, then review_effect, at the end of its header. 2026-11-19: cause; 2026-11-21: config_hash.
- 2026-11-21: new-day --force and new-week --force start their period all the same, archiving the block of the same date.

## Swarm

- 2026-11-06 to 2026-11-09: swarm init, status, apply, pause and resume and the maintainer's verbs built step by step with the swarm; decisions [53](swarm/decisions/0053-the-forge-seam-as-first-built.md) to [96](swarm/decisions/0096-the-configuration-and-the-unit.md) record each step: the issue's pause and resume, swarm block and swarm:blocked a flag on 2026-11-07, swarm class on 2026-11-08, research notes (init's question 35) and the unit's stop waiting one timeout for the drain on 2026-11-09.
- 2026-11-10: revision 6 (the swarm repository the swarm's root) built into swarm init, status, apply, check-secrets and the maintainer's verbs; decisions [105](swarm/decisions/0105-finding-the-swarm-and-its-secrets-as-built.md) to [112](swarm/decisions/0112-the-workspace-layout-retired.md).
- undated: swarm init's max rounds default became 5 with docs/swarm.md revision 5.
- 2026-11-14: swarm metrics --backfill; decision [125](swarm/decisions/0125-backfilling-the-metrics-of-runs-collected-before-item-118.md).
- 2026-11-15: swarm list, swarm journal and swarm restart; swarm replan; decisions [133](swarm/decisions/0133-the-connects-read-helpers.md), [137](swarm/decisions/0137-restart-onto-a-new-build-when-idle.md), [138](swarm/decisions/0138-re-plan-on-request.md).
- 2026-11-16: swarm status --waiting, Waiting for you and Held moved last, nearest the prompt, and its reverted line; swarm journal --issue; swarm metrics --reprice and a reviewer's review_effect; swarm connect; decisions [141](swarm/decisions/0141-reverts-counted-from-the-mirrors.md), [142](swarm/decisions/0142-a-reviews-effect-read-from-the-runs.md), [143](swarm/decisions/0143-the-connect-briefing-as-one-report.md).
- 2026-11-19: swarm metrics records a member's stop's cause and Daisy's own stops', and prints --scorecard; the maintainer's verbs and swarm restart take --type, and swarm intervene; swarm unblock --cause; decisions [153](swarm/decisions/0153-a-cause-on-every-member-stop.md) to [156](swarm/decisions/0156-a-scorecard-per-merged-slice.md).
- 2026-11-20: swarm intervene --issue; swarm unblock --start base; decision [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md).
- 2026-11-21: the scorecard's lines by configuration, grouped by config_hash; swarm resume releases <state>/capacity; decisions [165](swarm/decisions/0165-a-configuration-hash.md), [170](swarm/decisions/0170-capacity.md).
- 2026-11-23: the scorecard gains a slice's escapes and follow-up items, the summary's blocking findings by kind, and by configuration the merged heads and follow-up items.
- 2026-11-26: swarm init's co-author questions retired; decision [176](swarm/decisions/0176-the-co-author-is-the-models.md).
- 2026-11-26: swarm merge waits for a passed merge check on base; 2026-11-27: swarm status's Queue lines, and swarm resume releases <state>/main-unchecked; section 12.1.
- 2026-12-03: swarm amend; decision [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md).
- 2026-12-14: swarm status --global, swarm pause --global and swarm resume --global; decision [194](swarm/decisions/0194-the-platform-divided-by-max-members.md).
- 2026-12-24: swarm status's State line shows ` — pass busy since <time>: <step>`, and --json's state its pass_busy, while apply's running pass is older than interval; swarm apply tells the owner batch's prompt reads as they start and end; decision [195](swarm/decisions/0195-pull-requests-listed-once-per-read-loop.md).
- 2026-12-24: swarm metrics --scorecard gains By role; swarm metrics --backfill appends old runs' context and calls lines; swarm status's Throughput gains its context line; decision [196](swarm/decisions/0196-context-measured-per-run.md).
- 2026-12-24: swarm status says ` — apply not running (its last pass, since <time>, stopped at <step>)`, and --json's state its apply_not_running, in place of pass busy when no apply holds the swarm's lock; decision [197](swarm/decisions/0197-a-closed-thread-read-when-it-changed.md).
- 2026-12-24: swarm metrics --scorecard gains Throughput (members, the time no member ran by cause, lead time in four segments, owner runs per proposal); swarm status's Throughput gains its last 24 h line and --json's throughput its idle_24h; decision [202](swarm/decisions/0202-throughput-measured-from-the-records.md).
- 2026-12-24: swarm metrics --scorecard's slice lines name their size (lines <a>/<r>), By configuration each configuration's median over the merged slices its runs were on, and a Rounds by slice size section follows By role; decision [202](swarm/decisions/0202-throughput-measured-from-the-records.md).
- 2026-12-24: swarm resume --owner, --qa, --capacity and --main, each releasing one hold; decision [203](swarm/decisions/0203-the-swarm-tells-its-silent-stops.md).
- 2026-12-24: swarm health; swarm status and swarm connect show its Health line, and --json's state its health; swarm status --global reads a lock whose holder it cannot find from a sandbox as unknown, not stale; decision [203](swarm/decisions/0203-the-swarm-tells-its-silent-stops.md).
- 2026-12-24: swarm apply warns of a running container of a member image no run started, and swarm health reports it; decision [203](swarm/decisions/0203-the-swarm-tells-its-silent-stops.md).
- 2026-12-24: swarm metrics --scorecard gains Plans (worker stops by cause, plan stops by first word with their waits by the next run's role, the architect's first plans) and By class (the merged slices by class: rounds, reaching max_rounds, request-changes by reviewer, review input per merge) between Rounds by slice size and Throughput; decision [204](swarm/decisions/0204-plans-and-review-by-class-in-the-scorecard.md).
- 2026-12-24: swarm merge files the last slice's follow-up before the close, and exits 1 with the issue left at swarm:review-2-approved when it cannot (run merge again); decision [204](swarm/decisions/0204-plans-and-review-by-class-in-the-scorecard.md).
- 2026-12-24: swarm metrics --scorecard's By role names each role's swarm-text bytes (persona, prompt-part, repository-notes medians), and a Surface section follows By role: verbs recorded and unused, roles declared and not, labels on the window's issues and on none; decision [205](swarm/decisions/0205-ledger-readings-in-the-scorecard.md).
- 2026-12-24: swarm apply collects the runs after one whose result cannot be read, that run still the pass's error.
- 2026-12-24: swarm apply's blocking notes and the blocked gate note name a comment on the thread the stage's role reads, or swarm unblock, as the way to resume, no longer "remove swarm:blocked".
- 2026-12-24: swarm apply reads claude's "requires usage credits", monthly spend limit and pooled group budget refusals as capacity faults, as its out of usage credits; decision [170](swarm/decisions/0170-capacity.md).
