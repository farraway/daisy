# 0205. Ledger readings in the scorecard

From the roadmap's rules-ledger part (R8, the maintainer's order of
2026-12-14: the rules ledger last) and its measured baseline of
2026-12-25, which counted the swarm's own text by hand from the swarm
repositories and the verbs used from the metrics CSV by a script: the
reading half, before any rule on pruning or on new surface. Built on
2026-12-25: `docs/swarm.md` section 11 (The scorecard, By role's swarm
text and Surface). Records only: nothing new is recorded, nothing a
member reads changes, and no figure is held to a threshold or warns.

**The problem.** The ledger's measures are how much of the swarm's own
text each member reads (the persona, its prompt parts and the
repositories' notes, which a prune shrinks) and how much of what Daisy
built the maintainer uses (verbs, roles, labels), so that surface added
or kept can be read against use. The first was a hand count over the
swarm repositories' files, which says what the files hold, not what a
member read; the second a script over the CSV.

**The choices.**

1. **The swarm's text from the run's own context lines.** A run's
   result already holds the bytes of each top-level block of its input
   (decision [196](0196-context-measured-per-run.md)); the persona,
   prompt-part and repository-notes blocks are the swarm's text. By
   role prints their medians over the measured runs beside system.md's
   and prompt.md's, a run whose input held no such block counted at 0
   (a persona with no prompt part reads 0, not unmeasured). So the
   figure is what members read, a worker only its repository's notes,
   the owner and the architect every repository's. Alternative: the
   files' bytes at the swarm repository's head (what the baseline
   counted; it says nothing of which role reads which file, and moves
   before a restart puts the change before any member).
2. **Verbs by their record.** The verbs counted are the intervention
   records' `outcome`, the verb that made the record; the verbs listed
   unused are those that can make one, the rows of the cli table that
   take `--type`, which a test holds equal to `RecordedVerbs`. A verb
   run without `--type` records nothing and so reads as unused: the
   line reads recorded use, as the rest of the scorecard does.
   Read-only verbs record nothing and are not listed. Alternative: the
   journal's lines (they name no verb for the interventions made at the
   terminal).
3. **Roles against the declaration now.** swarm.json's `personas` as
   it is when the scorecard runs against every role built
   (`declare.AllRoles`). Alternative: the roles that ran in the window
   (By role already shows them).
4. **Labels as the issues stand.** The window's issues (opened in it,
   or with a record in it) and the eighteen labels they carry now, from
   the issue list the scorecard reads already: a stage label an issue
   moved past is not counted, so the line reads where issues stand,
   not every label they passed through. Alternative: the labels from
   the runs' `label` and `relabelled` lines (the stages a run was
   launched on and moved to: the flags a maintainer sets by hand are
   not in them), or each issue's timeline (a forge call per issue).
5. **No limit, no warning.** Every figure is a reading; whether a verb,
   role or label is retired, and whether a new one must cite a reading,
   is the maintainer's (R8's questions), not this decision's.

**Measured against the baseline** (read-only; the live metrics CSV and
the measured runs' results copied to a scratch state, a fake forge with
no issue). Verbs, 2026-11-22 to the baseline's last row (2026-12-25
02:44 UTC, the evening of 2026-12-24 where the baseline was taken),
both swarms added: unblock 89, merge 37, intervene 30, resume 28, pause
19, amend 10, block 5, close 5, replan 4, restart 3, and triage, accept,
class and approve none: the baseline's 230 rows exactly. Ending at
2026-12-24 23:59:59 UTC leaves two rows out (unblock 88, intervene 29).
Roles: five declared in each swarm, the QA built and not declared, as
the baseline found. The swarm's text, the runs measured from
2026-12-24: repository-notes median 27,678 bytes for the busier swarm's
architect (the baseline's 27.5K, every repository's notes, the
headings added) and 17,464 for the other's owner and architect (17.4K);
that swarm's worker and reviewers 11,303 (its own repository's notes;
the baseline's 13.8K median was the busier swarm's at Step 14); the
busier swarm's worker and reviewers 2,999 (all its measured worker
runs were in its smaller repository, so not the baseline's 14.4K);
personas 1.6–2.6K, prompt parts 0 or 650. Labels need the forge, not
read here.
