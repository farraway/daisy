# The swarm — Changelog

How [docs/swarm.md](swarm.md), the swarm's contract, came to say what it
says. Each change to the contract adds a line here, in the commit that
makes it, naming its date, the sections it changed and the decision it
records under [`docs/swarm/decisions/`](swarm/decisions/).

## To 2026-11-15: the Status note

The Status note at the head of docs/swarm.md as it stood on 2026-11-16,
before the split, moved here verbatim but for its plan-step names, now
dates. In it, "section 14" is the
decisions now under `docs/swarm/decisions/`, "item N" is decision N
(`docs/swarm/decisions/NNNN-*.md`), and "the header" is this note.

**Status.** Specified on 2026-11-02 from an agreed design and revised
on 2026-11-02 (revision 2: two conversations, one per forge surface;
configurable human gates with a spending limit; and the changes taken from
a reading of revision 1 against five public talks on software factories,
listed under Sources), on 2026-11-04 (revision 3: what a manual
run of the five roles showed, credential slots and the image's
entrypoint, verified prompt files, the stage copied to pull requests),
from 2026-11-04 to 2026-11-06 (revision 4: the swarm's own forge
account, a board as a view, and one job across the repositories of an
organization), and
on 2026-11-06 (revision 5: the brief as
the swarm's input and the four levels brief, job, plan, slice; the
architect's plan as a standard Daisy plan opening with its Research and
carrying a diagram when a slice spans components; the adversary's check
that each named test fails on `base`; the round limit returning the
issue to the architect; the meta loop's data contract; and two diagrams,
in sections 1 and 5; section 14, items 55–59), and on 2026-11-10
(revision 6, which makes the swarm repository the swarm's root: the
swarm's own repository, `<owner>/swarm-<name>`, holds
`swarm.json`, the persona prompts, the briefs, the research notes, the
docs that span the products and the swarm's notes about each product
repository, `repos/<name>.md`; `daisy swarm` runs from its clone, with
or without a Daisy workspace; product repositories are declared by
forge name; members read pushed content only; the secrets live in
`<state>/env`; `init` creates and seeds the repository; sections 1–4,
7.1–7.3, 7.6, 7.7, 8–11 and 13, and section 14, items 97–104). **Revision 6 is
built:** on 2026-11-10, in changes each amending the
sections it touches with its As built (finding the
swarm with no Daisy workspace, the secrets in `<state>/env` and the
unit's root; section 11, Finding the swarm, and item 105; the product
repositories by forge name, the mirrors' remotes recorded in their
configs, the notes' clone at the swarm
repository's own URL, the readiness read from the mirrors and the
wizard's forge names; item 106; the swarm
repository's mirror, the resources and references checked out of the
mirrors at the pass's commits under one mount, the briefs read there
and the old workspace path of a brief still naming it; item 107;
`repos/<name>.md` in a member's `system.md`, `init`'s
seed of it and Drift; item 108; `init` creating or
adopting the swarm repository with the maintainer's token, cloning it in
a folder holding none, seeding, committing and pushing it, and writing
`<state>/env`; section 10's three repository calls; item 109; a variable
unset at `init` written commented out in `<state>/env`; item 110;
question 3's default
from `init --api <url>`, else `$GITEA_API_URL` or `$GITHUB_API_URL`,
else detection; item 111; and, once the maintainer had
moved every swarm, the workspace layout retired, a swarm run from its
repository's clone alone, with no `repos[].path`, workspace
`resources`, `<ws>/.env.sh`, research wiki or old workspace path of a
brief; section 11, Moving a swarm into its repository, describes the
old files for a maintainer moving a swarm with an older Daisy; item
112). A change of 2026-11-11
amended section 4: the default persona prompts carry the documentation
duties of the architect, the worker and the adversary, and lose the two
sentences that repeated the Task text (item 113). A change of 2026-11-11
amended sections 7.1 and 7.6: a member's clone has no automatic
maintenance, and the check of a worker's clone skips a path gone between
its directory's listing and the check's look at it (item 114). A change of
2026-11-11 amended sections 7.1 and 7.4: the architect run while the
issue's pull request is open has that pull request's head as a branch of
its repository's clone, which the open-slice sentence names (item 115).
A change of 2026-11-11 amended sections 7.1, 7.3 and 7.7: the
architect's and the worker's `system.md` carry the installed root's
praxis and testing skill (item 116). A change of 2026-11-12 amended
sections 2 and 11: `swarm prompt build` rewrites, commits and pushes
each persona prompt of the clone that is still an earlier default, and
keeps an edited one, printing its diff (item 117). A change of
2026-11-12 amended section 11: the `swarm` skill is installed in each
workspace by `daisy init`, with the root's other skills, no longer in
`~/.claude/skills` by `daisy install`. A change of 2026-11-12 amended
sections 2, 3, 7.6, 9 and 11: each collected run is recorded, a line in
the swarm repository's journal and a row in the metrics CSV of the home
`<state>/home` names, and a cost the CLI does not report is recorded as
missing, not as 0 (item 118). A change of 2026-11-12 amended the
header, sections 2–7, 9–11 and 13 and items 76 and 81 in wording only,
to match the code as built (item 76 now points at item 89). A change
of 2026-11-13 amended the header, sections 1, 2, 8–13 and items 4, 18,
19, 22, 28, 47, 50, 51, 55, 61 and 86: section 13 is retitled Seams and
says once that its first table's steps are those of the
specifying plan, and a bare step number elsewhere names that plan;
the self-approval's `422` (and, in section 13, the first real run's
comment-type reviews), the organization labels' `403`, `--effort`
and `codex`'s `--model`, `codex`'s trailer and `--add-dir`, and an
organization label's id across repositories state what the recorded
runs found (sections 8–10 and 12, items 47 and 50), and the points
those passages leave open are marked *not established as of
2026-11-13*; the budget reads as validated, not enforced, wherever it
read as in force; items 18, 22, 61 and 86 are completed; and item 55 is
no longer provisional (the maintainer confirmed it as built on
2026-11-12). A change of 2026-11-13 amended sections 4 and 7.4–7.7:
a brief's `**Status:**` line is read as `Status:`; with one repository
declared, a slice prefix naming no repository the swarm has a mirror
of is the slice's text; the round r > 1 reviewer's diff takes the pull
request's files whole and shows nothing when there are none; the round
limit's note after the first says `again`; a worker's posted text
loses a final CRLF whole; an abandoned worker run's failed fetch is
retried as a worker run's is, and what it fetched is kept whatever
follows; a run's copy of the notes that cannot be read is `notes
kept`; and a mount point the product's tree holds as a file is the
fault *clone failed* (item 119). A change of 2026-11-13 amended
sections 3, 10 and 11: a model with a control or format character is
refused; questions 3 and 5 default from detection when question 2
answers another kind than the file's, the API keeping the origin's
scheme and port; Gitea's `Relabel` removes a name by each of its ids
and its lists read on past a short page; `forge.Fake` answers a merge
of a closed pull request `404`; `init` warns of a kept prompt that
validation refuses and takes a variable of blanks alone as unset, and
its unit quotes `Environment=` and `ExecStart=` and says where to save
it (item 120). A change of 2026-11-13 amended item 23: the base
image's two `FROM` lines name its digest beside its tag.
A change of 2026-11-14 amended
sections 5, 6, 10, 11 and 12: a merge reads the approved head's checks
first, a failed one sending the issue back to the worker (T26) and a
pending one, or none while `base` requires them, waiting for the next
pass (item 121). A change of 2026-11-14 amended sections 2, 3, 7.1–7.3,
7.6, 7.7 and 11: a repository's optional `deps`, a dependency step run
before each of its checks with the network, writing the swarm's cache
for the repository, which the check then reads offline; a step that
fails is the check's result, named as the dependency step's (item 122).
A change of 2026-11-14 amended sections 1 and 4: the default persona
prompts take the general rules a live swarm's maintainer had added by
hand (item 123). A change of 2026-11-14 amended sections 3, 4, 7.3 and
11: a resource may carry a one-line `note`, and every run's `system.md`
lists the resources under `# Resources`, each with its index page and
its note, which the owner's and the architect's defaults read in place
of a path (item 124). A change of 2026-11-14 amended sections 2, 7.6
and 11: `swarm metrics --backfill` writes the row of each collected run
the home's CSV holds none for, as a collection makes it, and a row's
persona, without the run's `persona` line, is the one its argv
launched (item 125). A change of 2026-11-14 amended sections 5, 6,
7.3, 7.6 and 10–12: each issue's body carries a block, after the
owner's marker lines, listing its pull requests, linked, with their
states, which `apply` keeps with the forge seam's new `EditIssue` and
every reader of the body leaves out, and every note about a pull
request links it in its first line (item 126). A change of 2026-11-14
amended sections 7.6 and 11: a run's notes commit conflicting with the
head only where both inserted lines at one place lands with both kept,
a push refused while the head moved is put on the new head and pushed
again, and `status` lists the notes' branches under Waiting for you
(item 127). A change of 2026-11-14 amended sections 3, 5, 6, 7.3–7.6,
11 and 13: a repository's `rulings`, by default its protected
`docs/adr/`, and a job between slices whose plan predates a change to
them runs the architect, not the worker, after a reconciler note naming
the changed files; the architect's `STANDS:` confirms the plan and a
revision goes to the plan gate (T27) (item 128). A change of
2026-11-15 amended sections 2, 7.6 and 9: `gpt-6.1-sol` has a list
price, with a rate for cached input; `codex`'s cached input count is
recorded on the run's `cost` line, in its row's notes and in its journal
line, and the estimate prices cached and uncached input apart (item
129). A change of 2026-11-15 amended sections 2, 5, 6, 7.3–7.5, 10,
11 and 13: a worker's or a reviewer's `QUESTION:` gives its issue the flag
`swarm:question`, on which the architect answers or passes the question
to the owner, who answers or passes it to the maintainer, blocking the
issue; an answer clears the flag and the asker's stage resumes (item
130). A change of 2026-11-15 amended sections 2, 6, 7.3, 7.6, 8, 10,
11 and 13: a line `/swarm <verb> [<words>]` in a comment by a login in
`trusted` other than the swarm's, on an open swarm issue or its current
pull request, is run by `apply`, before the role rule, as the
maintainer's verb on the issue under `DAISY_MAINTAINER_TOKEN`, and
answered once in its thread by the reconciler, the answer naming the
comment's id; an edited comment runs nothing; neither a command nor its
answer wakes a member (item 131).
A change of 2026-11-15 amended sections 5, 6, 7.3, 11 and 13: the
maintainer's plain comment answering a block, on a thread the stage's
role reads, clears `swarm:blocked` at the next pass, which runs the
role; the maintainer's comment on a pull request in review reopens its
head, so both reviewers run again; a comment at `plan-2-in-progress`
is held for the role the run leaves the issue to, and one at
`review-2-approved` wakes no one, which role it should wake being open
(item 132). A change of 2026-11-15 amended sections 2 and 11: `swarm
list`, run anywhere, names each swarm this machine runs, its clone (which
`apply` records in `<state>/clone`), its home and its pause, and `swarm
journal` prints the journal since the line `--mark` last marked seen
(`<state>/connect-seen`), the read helpers of `/daisy swarm connect`
(item 133). A change of 2026-11-15 amended sections 2, 3, 7.2, 7.6,
7.7, 11 and 13: a product's test services file, `compose.test.yaml` at
its root or the file `repos[].services` names, of a stated subset of
Compose, read at the commit run: its services run beside each check on
a private internal network, which the check joins in place of none,
with the file's `x-daisy-env` variables, and beside each worker run on
a private network of its own, and are removed once the check or the
run has ended, whatever its outcome; a file outside the subset runs no
check, its refusal the check's result, and services that cannot start
are a swarm fault (item 134). A change of 2026-11-15 amended sections
2, 6, 7.4, 7.5, 11 and 13: a batch run's `BLOCKED: waiting on #<n>,
#<m>: <why>`, the form its Task text now asks for when what is left
waits on open issues, records the named issues still open in
`owner-held`, and the first pass at which the forge reads every one of
them closed removes the hold, with a journal line, so the batch runs
with no `swarm resume`; a hold waiting on no issue stays the
maintainer's, as does a pause (item 135). A change of 2026-11-15
amended sections 2, 3, 5 and 11: each reconciler note that puts an
issue in Waiting for you, a blocking note or a gate note but the
blocked gate's, ends `cc @<maintainer>`, the first login of `trusted`
that is not the swarm's, so the forge notifies the maintainer; and an
optional `notify` argv is run on the host once per new item waiting
for the maintainer, a swarm fault's pause and the notes branches
included, with its one line on stdin, its failure a warning (item
136). A change of 2026-11-15 amended sections 2 and 11: the `apply`
loop re-executes itself, the same PID and arguments, at the first pass
after which nothing of the swarm is in flight, when a new build stands
at the path of the binary it runs from or `daisy swarm restart`, the
eighteenth verb, asked for it, with a stdout and a journal line; a
build that cannot be executed is a warning, the loop going on (item
137). A change of 2026-11-15 amended sections 1, 5, 6, 7.4 and 11:
`daisy swarm replan <n> [direction...]`, the nineteenth verb, and
`/swarm replan [direction...]` post the maintainer's `Re-plan:
<direction>` on the issue, a counted entry, so the architect plans or
revises at the next pass with no block or unblock; between slices the
request runs the architect in the worker's place as changed rulings
do, merged slices kept (T27); a job with no plan, or in review with its
pull request closed or merged, is moved where the architect reads it
(T31); an open pull request, a run in flight or a question waiting
refuses it (item 138). A change of 2026-11-15 amended sections 1, 2
and 11: the swarm repository may hold `AUTHORITIES.md`, the
maintainer's standing authorities for an agent acting through
`/daisy swarm connect`, which acts without asking only within one,
citing it by its label, and asks everything else; the maintainer
writes the file, `init` does not seed it and Daisy's code does not
read it (item 139).
Built from 2026-11-06 to 2026-11-09, in place of the four build
steps that section 13's first table (now The build's seams, below) numbers, which are those of
the specifying plan (the build takes `swarm init` first;
among its changes that amended this document, on 2026-11-06 `declare`,
the forge calls `init` makes and the verb, amending
sections 3, 8–11, 13 and 14; on 2026-11-06 `status` and the rest of the
`gitea` adapter and `forge.Fake`, amending sections 3, 10, 11, 13 and 14;
on 2026-11-06 the provider and runner seams, the prompt files, the
trigger rule and `apply --once` running the architect, amending sections
2, 7.1, 7.3, 7.6, 9, 10, 11, 13 and 14; on 2026-11-07 the lifecycle,
the gates, the merge step, the owner's batch, `apply`'s loop, `pause`
and `resume`, amending sections 2, 3, 7.1, 7.6, 7.7, 11, 13 and 14; on
2026-11-07 the forge milestones that mirror the briefs, amending
sections 4, 10, 11, 13 and 14; on 2026-11-07 the maintainer's six verbs,
amending
sections 1, 2, 5, 6, 8, 10, 11, 12, 13 and 14; on 2026-11-07 the stages
renamed in groups and numbered, the two in-progress stages, the flags
`swarm:blocked`, `swarm:paused` and `swarm:blocking` with `swarm block`
and an issue's `pause` and `resume`, and the empty `co_author`, amending
sections 1–7, 10–13 and 14; on 2026-11-08 the research wiki, amending
sections 2, 3, 7.1–7.4, 7.6, 11, 13 and 14; on 2026-11-08 the job classes
and `swarm class`, amending sections 1–3, 5, 6, 7.3–7.5, 10–13 and 14;
on 2026-11-09 the swarm's own repository and `notes`, amending sections
2–4, 7.1–7.4, 7.6, 8, 11, 13 and 14; on 2026-11-09 the `xai` login slot,
amending sections 1, 3, 7.1, 7.2, 7.7, 8, 9, 11, 13 and 14; on 2026-11-09
the configuration's kept lines, amending sections 3, 11, 13 and 14; and
the configuration's and the unit's, amending sections 3, 11, 13
and 14);
the board, the GitHub adapter and the `budget` wait for a run that needs
them. The maintainer reads the sections each code
step's hand-back cites (a decision of 2026-11-06, in place of a
reading of the whole before the first code step), and section 14 lists
the places where the document chose between readings. `docs/cli.md`'s entry for the Swarm group points here:
this document is the contract for the nineteen verbs, the configuration they
read, the forge calls they make, the containers they run and every file
they write.

## From 2026-11-16

- 2026-11-16: the document split in three. Section 14's 139 items
  became the decision records `docs/swarm/decisions/0001-…` to
  `0139-…`, one file per item, each its item's text verbatim under a
  title line; the Status note moved here; sections 1–13 kept their
  numbers, each "section 14, item N" in them now a link to decision N,
  and the two "(item 7)" and "(item 4)" that named the manual run's
  checklist now say so. The convention for a change to the contract
  became: its
  sections, a decision file and a line here (docs/swarm.md, Changing
  this document). No choice of the contract changed, so no decision
  file was added.
- 2026-11-16: every adapter's input count holds the cache's input,
  the metrics CSV gains `tokens_cached` and fills `tokens_total`, and
  `swarm metrics --reprice [--dry-run]` supersedes the rows written
  before; sections 1, 2, 7.6, 9 and 11; decision
  [140](swarm/decisions/0140-every-providers-input-count-holds-its-cache.md).
- 2026-11-16: `swarm status`'s Throughput gains the `reverted`
  line, the merged swarm pull requests and those a revert on `base`
  names, read from the mirrors as last fetched; section 11; decision
  [141](swarm/decisions/0141-reverts-counted-from-the-mirrors.md).
- 2026-11-16: a reviewer run's metrics row records `review_effect`,
  its blocking findings when its role's next review approves a new
  head, the earlier review's row superseded at that collection and
  `swarm metrics --reprice` making it for runs recorded before; 7.6,
  section 11; decision
  [142](swarm/decisions/0142-a-reviews-effect-read-from-the-runs.md).
- 2026-11-16: `daisy swarm connect [--json]`, the twentieth verb,
  prints the connect briefing as one read-only report: status's
  State, Running, Waiting for you with each issue's gate note, Held
  and runs lines, the journal since the mark by issue, the open
  questions, `AUTHORITIES.md` quoted verbatim and the swarm's metrics
  since the last model or prompt change; Daisy reads `AUTHORITIES.md`
  only to quote it; sections 2 and 11; decision
  [143](swarm/decisions/0143-the-connect-briefing-as-one-report.md).
- 2026-11-16: the default reviewers name, in a non-blocking
  finding of its own, a check over the whole tree that can recognise
  every instance of a finding's kind, and count as findings a
  workaround of a design clash (naming whether the plan or the change
  makes it) and a comment or description arguing a shortcut is
  acceptable instead of fixing it or listing it as not done; the
  owner's smallest job may be one that removes the cause of a
  repeated review finding the maintainer's comments, the resources or
  the repository notes record; section 4; decision
  [144](swarm/decisions/0144-a-recurring-finding-asks-for-a-check.md).
- 2026-11-16: with `gates.merge` false, each repository whose
  `check` is empty is warned of by `apply` (`⚠ swarm.json: repos[<i>]
  (<name>) has no check and gates.merge is false: no check of Daisy's
  runs on its pull requests before the merge step merges them`, at the
  first pass and when the set changes) and listed by `status` and
  `connect` under Waiting for you as `no check <name>`
  (`waiting.no_check`), which notify tells; never refused; sections 2,
  3, 5, 11 and 12; decision
  [145](swarm/decisions/0145-a-merge-with-no-check-is-warned-of.md).
- 2026-11-16: the lifecycle is explored, every sequence of up to
  five events over two issues checked against four invariants and
  section 5's table (`TestExploreLifecycle` in `internal/swarm/reconcile`),
  `forge.Fake` gaining `Clone(o)` to fork the forge at each state;
  sections 10 and 13; decision
  [146](swarm/decisions/0146-the-lifecycle-is-explored.md).
- 2026-11-17: every worker's Task text asks for a screenshot of
  each page its change alters, under `/work/.swarm/artifacts/`; the
  collection takes each regular PNG, JPEG or WebP file at the
  directory's top, never through a link, warns of and records anything
  else, searches it for the member's secrets and attaches it to the pull
  request through the new forge method `Attach` (Gitea's
  `issueCreateIssueAttachment`; GitHub's adapter will refuse it, having
  no such endpoint), a refusal recorded `not attached`; each reviewer's
  prompt lists the head's screenshots under `# Artifacts`, copied into
  its own `/work/.swarm/artifacts/`, with a Task sentence asking it to
  judge them; sections 2, 7.3, 7.4, 7.6, 7.7, 10 and 13; decision
  [147](swarm/decisions/0147-screenshots-reach-the-pull-request-and-the-reviewers.md).
- 2026-11-17: a member's text Daisy cut on the forge reaches
  each later member that acts on it whole: the run's `out.md` copied to
  the member's `/work/.swarm/outputs/<n>-<role>-<k>.md`, the cut's note
  in its prompt naming that file, and a Task sentence listing the files,
  the plan by name; the plan, a review and a pull request's description
  alike; sections 2, 7.2, 7.3, 7.4, 7.5 and 13; decision
  [148](swarm/decisions/0148-a-text-cut-on-the-forge-reaches-the-member-whole.md).
- 2026-11-17: Daisy reads a member's text it cut on the forge
  whole, from the run's `out.md` under decision 148's rules, wherever it
  reads more than its first lines: the plan's slices (the worker's
  slice, its Task text and `# Plan` heading, the merge step, `swarm
  merge`, `status` and notify), the plan and merge gates' notes, and a
  review's `[blocking]` lines and their count in a later prompt, so a
  plan whose `## Steps` the cut reaches is no longer closed after its
  first slice; with the out.md gone, the forge's text as before;
  sections 7.3, 7.5 and 13; decision
  [149](swarm/decisions/0149-daisy-reads-a-text-it-cut-whole.md).
- 2026-11-17: every text Daisy posts on the forge that carries
  a member's words (a member's text, the reconciler's notes on a run,
  the gate note; not yet the merge step's notes, the rulings note or a
  proposal's body) reaches it whole: one longer than 60 000 bytes is
  posted cut, what Daisy writes
  after it (a worker's check block, a note's last sentences, the gate
  note's decision and mention) never cut, its whole text attached to
  the issue as `<n>-<role>-<k>.md` (`<n>-gate.md` for the gate note)
  and linked from the cut's note, or, where the forge refuses the file
  (GitHub among them), its rest in numbered continuations after it,
  marked `role=reconciler kind=continued`, which no rule counts and no
  prompt shows; `Attach` takes an issue as well; sections 5, 6, 7.3,
  7.5, 7.6, 10 and 13; decision
  [150](swarm/decisions/0150-a-long-text-is-posted-whole.md).
- 2026-11-17: QA, a sixth role a swarm declares or not
  (`qa`, `{"merges": <n>, "tag": <pattern>}`, with
  `personas.qa`; no default number), runs as issue 0 after that
  many commits on the first repository's `base` first-parent line, or
  a tag matching the pattern, since its last completed exploration;
  it drives the product from the page map the maintainer keeps in the
  first repository's notes, in that repository's image, and files each
  failure as a proposal marked `role=qa`, classed by its first
  line, which enters at T1 or T2 as the owner's do, or writes `NO
  FAILURE:`; a failure, `BLOCKED:` or nothing proposed writes
  `<state>/qa-held`, which `status` names and `resume` removes;
  sections 2, 3, 4, 5, 6, 7.1–7.7, 11 and 13; decision
  [151](swarm/decisions/0151-a-qa-run-after-merges.md).
- 2026-11-19: the models the live swarm ran without a price each have
  a list price from their provider's pricing page, the cached input
  apart, `claude-fable-5-2`, `gpt-6.2-astra`, `gpt-6-luna` and `grok-4.7`
  added, and the cached rates of `claude-fable-5-1`, `claude-opus-5-5`
  and `claude-sonnet-5-5`; one rate per model, so the estimate is below
  the bill for a cache write and for a `grok-4.7` request past 200,000
  prompt tokens; section 9; decision
  [152](swarm/decisions/0152-every-model-in-use-priced-from-its-providers-page.md).
- 2026-11-19: a member's stop names its cause, one line `Cause:
  <word>` under its `BLOCKED:` or `QUESTION:` line, which every Task
  text's closing paragraph asks for, the word one of the roadmap's
  `plan`, `prerequisite`, `main-red`, `environment`, `forge-fact`,
  `kept-work`, `ruling`, `scope` and `capacity`, each defined in one
  line; the run's metrics row records it in a new last column,
  `cause`, for a run whose outcome is `blocked` or `question`, empty
  for any other, for a stop without the line and, with a warning, for
  a word outside the vocabulary; Daisy's own stops name none yet;
  sections 7.4, 7.5, 7.6 and 11; decision
  [153](swarm/decisions/0153-a-cause-on-every-member-stop.md).
- 2026-11-19: Daisy's own stops record a cause from the same nine
  words, read from the run's `fault:` or `failed:` line: a fault
  `environment`, a provider's limit, quota or credit `capacity`, bad
  slices `plan`, a protected path `scope`, a failed fetch
  `environment`, every other failure empty; the merge step's blocks
  have no record; `swarm unblock <n> --cause <word>` supersedes the row
  of the run whose stop it releases with that cause, by the metrics
  CSV's own rule for a correction, before its comment; sections 7.5,
  7.6, 7.7 and 11; decision
  [154](swarm/decisions/0154-daisys-own-stops-carry-a-cause.md).
- 2026-11-19: the maintainer's interventions are recorded: every verb
  that changes the swarm's state on the maintainer's behalf (`triage`,
  `accept`, `class`, `approve`, `merge`, `unblock`, `block`, `replan`,
  `close`, `pause`, `resume` and `restart`; also from a comment
  command) takes `--type <type>`, one of the catalogue's `I1` to `I14`,
  and once its writes are made records the intervention, a metrics row
  of a new kind, `intervention` (the type in `cause`, the verb in
  `outcome`, run `<n>-intervention-<k>`), and a journal line; `daisy
  swarm intervene --type <type> <note...>` records an act no verb
  makes; the journal queue takes `<state>/journal.lock` and its push
  keeps a line queued since; sections 2, 6, 7.6 and 11; decision
  [155](swarm/decisions/0155-interventions-recorded.md).
- 2026-11-19: `daisy swarm metrics --scorecard [--since <time>]`
  prints a row per merged slice (a merge commit in the mirrors whose
  second parent a worker run pushed, as the reverted line reads one),
  computed from the metrics CSV's last rows, the mirrors and each
  issue's opening on the forge, and writes nothing: the runs by role,
  the uncached, cached and output tokens, the estimate at list price, a
  row without one counted $0 and named, the wall-clock from the issue's
  opening (or the previous slice's merge), the review rounds, the stops
  by cause and the interventions by type, then a summary of the
  roadmap's baseline figures over the window; a revert that a later
  revert names (a reapply) no longer counts, in `status`, `daisy
  metrics` and the scorecard; `status`'s Throughput counts runs ending
  in a question apart and adds the runs' estimate at list price; a
  run's row is dated by its end, as a backfill dates it; a journal line
  with no persona says `unknown persona`; `--backfill` supersedes the
  earlier reviews' rows whose effect a backfilled review decides,
  `--reprice` keeps an effect the runs read unknown and drops `<c>
  cached input` from a row's notes beside `tokens_cached`; sections 2,
  7.6 and 11; decision
  [156](swarm/decisions/0156-a-scorecard-per-merged-slice.md) (0141
  amended).
- 2026-11-19: `daisy swarm metrics --scorecard` takes `--until
  <time>`, inclusive as `--since` is, leaving out every record and
  merge after it, of the slices' lines as of the summary, the window
  ending at it or now, whichever is earlier; `--until` before
  `--since`, or without `--scorecard`, is usage; section 11; decision
  [157](swarm/decisions/0157-the-scorecard-window-ends-at-until.md)
  (0156 amended).
- 2026-11-19, design: the job's workspace is the memory, specified
  ahead of its build. Section 1's principle amended: members have no
  memory, but each job has a workspace Daisy keeps, and the forge
  thread is its human record, whose posts may be cut; section 7.8 gives
  `<state>/jobs/<n>/` (`plan.md` with its amendments' slot,
  `slices/<s>/slice.md`, `kept` and `rounds/<r>.md`, `checks/<sha>.log`
  and `texts/`), written by `apply` alone at collection, mounted
  read-only at `/work/.job`, kept after the issue closes; the open
  branches in each run's io at its launch; the next worker run's start
  from the slice's kept commit unless a `Start: base` line of the
  architect's answer or the maintainer's unblocking comment says
  otherwise; every checkout at `/work/<name>`, the mounts beside the
  checkouts, a confined CLI started in `/work`; the prompt's `# Job`
  pointers in place of the bodies; Daisy's own reads from the
  workspace; decisions 148 and 149 retired once built, 150 kept as the
  human record's; a job in flight built by replaying its runs; sections
  1, 2, 7.1 to 7.6, 7.8, 9 and 11; decision
  [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md).
- 2026-11-19, design revised: every member run is
  one folder, `/job` (`<run>/job`, read-write, the run's own), its
  checkouts at `/job/work/<name>` for every role, its io at `/job/io`
  (was `/work/.swarm`), its notes and resources at `/job/notes` and
  `/job/resources`, the job's workspace read-only at `/job/memory` (was
  `/work/.job`); a confined CLI starts in `/job`, every other in its
  checkout with `/job` its one `--add-dir`; no mount in a checkout and
  none in a read-only mount; the check and the dependency step keep
  `/work`. The architect's builder plan is a document of its own,
  `<run>/io/builder.md` beside the plan's `out.md`, secret-checked, not
  posted, kept as the workspace's `builder.md` and re-issued whole with
  each revised plan (and an amendment, once amendments are
  designed), each
  `slice.md` the slice's step and its `## Slice <s>` section; the plan's
  required `## For the builder` section is retired. `swarm merge`
  refuses a job with no workspace yet whose cut plan's `out.md` is
  gone; a revised plan's `Start: base` line resets the start; the
  collection's step 1 reads `<run>/work/<name>/.git`; `branches.md`'s
  readers named; a review whose round can no longer complete written to
  `texts/` at the next collection. Sections 1, 2, 7.1 to 7.6, 7.8, 8, 9
  and 11; decision
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md)
  (0158 amended).
- 2026-11-19, one check, one environment, failures classified (specified
  ahead of its build, section 7.9): the product's check
  environment declared once, `repos[].image`, `check` and `deps`, the
  test services file (gaining `ulimits` and block scalars) and a new
  `repos[].env`, given to the worker's and the reviewers' runs, the
  dependency step and the check; the check's and the dependency step's
  clone at `/job/work/<name>` once the members are there; the
  resources and the notes outside every checkout as decision 159 lays
  them out; test services beside a reviewer; the workflows CI runs on a
  pull request compared with the declaration (targets, services,
  variables) at `<base>`, a difference a warning on `apply`'s stderr,
  `status`'s Waiting for you (`ci differs <name>`), notify and `init`'s
  readiness, never a block. A check failure in packages the change does
  not touch (Go: the failing packages against the change's files and
  the module's imports) or holding one of five infrastructure
  signatures is run again once before any post; one that persists is
  the failure *check environment*, the issue blocked with cause
  `environment`, nothing posted for the worker or the reviewers; a
  worker run that starts from unpushed kept commits and adds none is
  not *no commits*. Sections 1, 2, 3, 5, 7.2, 7.5 to 7.9 and 11;
  decisions
  [160](swarm/decisions/0160-one-declared-check-environment.md) and
  [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md)
  (0122, 0134 and 0159 amended).
- 2026-11-19, the maintainer's answers at the checkpoint (specified
  ahead of its build, section 7.9): CI builds the declared image itself,
  from the product's Dockerfile, which a new `repos[].dockerfile` names
  (the repository's root its context), in a step on the runner's
  Docker, whose base is local to the swarm's host (never as a job's
  `container:`, which the runner's `force_pull` would pull), the
  daemon's layer cache shared with the maintainer's builds, and runs
  the check's targets in it, the checkout copied in at
  `/job/work/<name>` and the job's network joined; the comparison with
  CI checks that a job builds from the declared Dockerfile and reads
  the targets, the services and the variables from those jobs' runs in
  the image, a mismatch still a warning; the limit, a runner whose
  Docker does not hold the base, stated. A signature classifies a
  failure as the environment's only when no package the change touches
  fails: a touched package's failure is the worker's. Sections 1, 3,
  7.6, 7.7 and 7.9; decision
  [162](swarm/decisions/0162-ci-builds-the-declared-image.md) (0160 and
  0161 amended).
- 2026-11-19, built: `texts/`: the collection of a run on an issue
  writes each member text it posts whole to the job's workspace,
  `<state>/jobs/<n>/texts/<n>-<role>-<k>.md`, before its post, a review
  held until its round completes or can no longer complete; nothing
  reads the files yet. Section 7.8's `texts/` row says which collection
  writes a review whose round can no longer complete (the first that is
  not a fault's or an abandoned run's, which post nothing) and
  that one whose `out.md` is gone is not written; sections 2, 7.5, 7.6
  and 7.8 mark `texts/` built.
- 2026-11-19, built: `plan.md`, `builder.md`, the slices' `slice.md`:
  the architect's texts that ask for a plan ask for the builder plan
  too, in `/work/.swarm/builder.md` (the builder sentence, and the plan
  closing naming it read back); the collection of an architect's plan
  reads it as `out.md` is read, secret-checked with it (*secret in
  output* naming `builder.md`), never posted, and writes `plan.md`, the
  plan whole, `builder.md`, or removes it when the run wrote none, and
  each declared slice's `slice.md`, its item under `## Steps` and then
  its `## Slice <s>` section; nothing reads them yet, and no post, and
  no prompt but the architect's, changes. Section 7.4 states the builder
  sentence and the plan closing, the sentence telling the architect
  that Daisy gives each worker its section joining at the switch;
  section 7.8's rows say a failed run writes no plan, a `builder.md`
  holding only whitespace is none, and how a slice is cut (fenced
  lines, the first section, a plan without slice lines); sections 2,
  7.5, 7.6, 7.7, 7.8 and 13 mark them built and name `builder.md`
  where the secret check is listed.
- 2026-11-19, built: the slices' `kept` and `rounds/`, and `checks/`:
  a worker run with commits writes its slice's `kept`, `<n>-worker-<k>
  <sha>`, whatever its outcome, at step 2 for a run that keeps its ref
  and after the push for one that pushed, unless its commits fail step
  3's secret check or change a protected path, which step 2 now checks
  again before it writes, so a blocked, question, fault or abandoned
  run's commits are checked too (the run's outcome and its ref
  unchanged); a check that failed writes `checks/<sha>.log`, its `#
  Check` line and its whole output, which the secret check now reads
  whole (a hit outside the posted tail is *secret in output* naming the
  file, nothing written, posted or pushed); and the review that
  completes a round writes its slice's `rounds/<r>.md`, numbered over
  the life of the slice's pull requests, holding the head, each
  review's verdict and finding lines, and the diff since the round
  before in the pull request's files, computed in the mirror. Nothing
  reads them yet. Section 7.8 states the round file's two cases it left
  open (the maintainer's comment reopening the head, and commits that
  change none of the pull request's files), where the findings are read
  from and the diff's fence; sections 2, 7.6, 7.7, 7.8, 8 and 13 mark
  them built and name the failed check's whole output where the secret
  check is listed.
- 2026-11-19, the round file never holds a transition back: a round
  whose head, or the round before's, the mirror no longer holds (the
  branch force-pushed past it and the commit pruned, or the mirror made
  again) writes its file with `The changes since round <r-1> cannot be
  shown: <sha> is not in the mirror.` in place of the diff, and the
  review's collection makes T9, T10 or T11 as it would, where it
  returned the diff's error and the issue waited at every pass; any
  other failure of the diff is still an error of the collection.
  Section 7.8's round-file form states the sentence; no decision.
- 2026-11-19, the rollout: a job open at a stage without the new
  marker `<state>/jobs/<n>/built` is built once, in pass step (5)
  before the role rule reads it, by replaying its collected runs'
  collection writes in the order they ended, through the functions that
  write at collection, so the replay is byte for byte the workspace
  their collections write; `built`, an empty file, is written last, and
  a new issue is replayed over no run before its first launch. The
  marker, not the directory's absence, is the trigger, since every
  collection since `texts/` makes the directory. A file of `texts/`,
  `rounds/` or `checks/` that is there is never rewritten, so a replay
  over a partial workspace completes it without rewriting what a
  collection wrote; the plan's text is read from `texts/` when it is
  there. A run collected elsewhere, pruned, or whose `out.md` is gone
  adds its text from its post, a cut's note replaced by `[truncated by
  Daisy; the rest is not available to you]`; when the plan `plan.md` is
  left holding is so taken, the replay blocks the issue with the
  reconciler's note naming the missing `out.md`. `swarm merge` refuses
  a job without `built` whose plan the replay would take cut, before any
  write. Sections 2, 7.6, 7.8 and 11 state the marker, the order, the
  written-once files, the note's text and what is built; `status`'s and
  the other verbs' in-memory build comes with their reads. No decision.
- 2026-11-20, a replay failure blocks only its issue: a failure that
  is the job's own, met by the replay of its workspace, by the read of
  its texts whole in pass step (5) or by the merge step's read of its
  plan, blocks its issue alone (T17, the reconciler's note naming the
  file and the cause, posted once), writes no `built` and launches or
  merges nothing for it, and the pass goes on with every other issue,
  where it returned the pass's error and stopped every launch of the
  swarm: a file of one of its runs or of its workspace that is there
  and cannot be read, or a worker's report posted with no check result
  whose repository now declares a check. A forge's read refused, a
  mirror's git error or a write is still the pass's error. Sections
  7.5, 7.7 (a new row, a job's file Daisy cannot use) and 7.8 (the
  Rollout, Daisy's own reads) state it. No decision: it applies the
  maintainer's rule of 2026-11-18, that an unreadable `out.md` blocks
  only its issue with a note naming the file.
- 2026-11-20, built: the run's folder, `/job`, but for `/job/memory`:
  every member's container mounts `<run>/job` at `/job` and in it
  `/job/work` (`<run>/work`, a folder of clones, `/job/work/<name>` for
  every role, the worker's and a reviewer's included), `/job/io` (was
  `/work/.swarm`), `/job/notes` and `/job/resources` (were `/work/.notes`
  and `/work/.resources`); their mount points are made in `<run>/job`,
  none in a clone, and a clone's `.git/info/exclude` gains no line for
  them, so a product's tree holding `.swarm`, `.notes` or `.resources`
  no longer refuses the launch (*clone failed*'s mount-point case gone;
  a mount point that cannot be made in `<run>/job` is the pass's error,
  as the launch's other writes are). A CLI that is not confined starts
  in its checkout, `/job/work/<name>`, with `D` `/job` alone; `grok`
  starts in `/job`, and its prompt's `Working directory` line names the
  checkout for every role. Every path Daisy's own texts name moved with
  the mounts: the provider's argv (`/job/io/system.md`,
  `/job/io/prompt.md`, `/job/io/out.md`), the exit mark, the Task texts
  (the closing paragraph, the builder plan at `/job/io/builder.md`, the
  screenshots at `/job/io/artifacts/`, each clone at
  `/job/work/<name>`), the prompt's `# Repository`, `# Research notes`,
  `# Resources`, `# Briefs` and `# Artifacts` lines, and the copies of
  a cut text at `/job/io/outputs/`. The collection reads the worker's
  clone at `<run>/work/<name>` (at `<run>/work` for a run launched
  before, which has no `<run>/job`) and removes `<run>/job` with
  `<run>/work`. The persona prompts' defaults and the `swarm` skill
  still name `/work` until a later entry of the same date; the check
  and the dependency step keep `/work` until 2026-11-21. Sections 2, 3,
  7.1 to 7.4, 7.6 to 7.9 and 9 state it. No decision: it builds decision
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- 2026-11-20, the persona prompts on `/job`: the default persona
  prompts name the checkouts under `/job/work` where they named `/work`
  (the owner's and the architect's code under `/job/work`, the worker's
  branch and each reviewer's build in its clone under `/job/work`), each
  new default's sha256 appended to `defaultHistory`, so that `swarm
  prompt build` rewrites a prompt still at the default before it; the
  `swarm` skill names `/job`'s paths and has the maintainer's agent look
  for `/work` in an edited prompt and the repositories' notes, which
  `prompt build` never writes. Sections 4, 7.4 (the adversary's rollback
  sentence named `/work` where the Task text names `/job/work/<name>`),
  7.8 (the move's costs) and 11 (prompt build's table of earlier
  defaults) state it. No decision: it builds decision
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- 2026-11-20, the workspace's mount and the open branches: a run on an
  issue (every role's but the owner's and the QA's batch runs) mounts
  `<state>/jobs/<n>` read-only at `/job/memory`, after the resources'
  line, its mount point made in `<run>/job` with the others; before the
  launch of a worker's, a reviewer's or the architect's run,
  `<run>/io/branches.md` is written from the pass's mirrors, a line per
  open swarm branch but the run's own, in the repositories' declared
  order, then by issue and slice, a branch with no merge base with
  `<base>` saying `no history in common with <base>` in place of its
  files (the order, that line, and that the architect's run has no own
  branch, stated in 7.8, The open branches, where the spec left them
  open). No prompt or Task
  text names either until the switch. Sections 2, 7.1, 7.2, 7.8
  and 9 mark them built. No decision: it builds decisions
  [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md) and
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- 2026-11-20, the start: a worker run on a slice starts from the
  slice's kept commit (`slices/<s>/kept`, read at its launch), its
  branch `swarm/<n>-<s>` made, or moved forward, there in its clone, the
  commit fetched from the mirror's run ref, or from the branch once
  pushed, so that its push is a fast-forward; from the branch's head
  when a push not the run's moved the branch past the kept run; and
  where it would with no kept run (`<base>`, or the open pull request's
  head) when the architect's answer or revised plan, or the
  maintainer's counted comment on the issue or its current pull request
  (`swarm unblock`'s, or the word that lifts the block), carries the
  line `Start: base` since the kept run ended. The kept commit and its
  ref stay. Where 7.8 left it open, stated there: the kept run's end
  read from its result (none readable: no line counts), an entry in the
  second it ended counted, the architect's text read whole, a kept
  commit no ref of the mirror holds (the kept run's ref naming it, or
  the slice's branch holding it) taken as none with a warning, and a
  `kept` Daisy cannot use blocking the issue (7.7). The worker's
  `# Job` line naming its start comes with the switch. Sections
  7.1, 7.7, 7.8 and 11. No decision: it builds decisions
  [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md) and
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- 2026-11-20, Daisy's own reads: Daisy's reads past a member text's
  first lines read the job's workspace. The plan's slices and their
  repositories (the worker's slice, the count in its Task text and
  under `# Plan`'s heading, the merge step's, `swarm merge`'s,
  `status`'s and notify's) and the plan gate's note from `plan.md`; the
  merge gate's note's non-blocking findings and the architect's text a
  `Start: base` line is looked for in from `texts/`. A file there that
  cannot be read is met as an `out.md` is (7.5, 7.7). Where 7.8 left it
  open, stated there: a job without `built`, or whose `plan.md` is not
  there, has its plan built in memory as the replay would write it (so
  a file removed from a built workspace is read again from the runs,
  never taken for no plan), a text with no file in `texts/` is read as
  the replay would take it, and a plan so built that is taken cut from
  its post is blocked at the merge step as the replay blocks it. A
  review's `[blocking]` lines and their count stay a prompt's read until
  the switch. Sections 2, 7.5, 7.7, 7.8 and 11, and section
  13's row.
  No decision: it builds decisions
  [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md) and
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- 2026-11-20, the switch, its first part: the pointers: a
  prompt on an issue carries `# Job` after `# Issue`, pointers into the
  job's workspace by role (7.8, The prompt), and `# Repository`'s line
  `- Job workspace (read-only): /job/memory`; `# Plan` is gone, the
  accepted plan in `# Thread` is its heading and pointer, the worker's
  reports (the pull request's description among them) are `# Job`'s
  Report line in the worker's and the reviewers' prompts, the worker's
  latest round is its reviews' `[blocking]` lines, and `# Direction`
  starts at the plan's newest basis, the plan or the architect's newest
  `STANDS:` after it. The worker's and the reviewers' Task texts gain
  the slice sentence, and the architect's builder sentence its last
  sentence, `Daisy gives each worker its slice's step and section.` The
  launch writes `branches.md` before the prompt, which counts its
  lines. Where 7.8 left it open, stated there: what each line reads, a
  line left out when its file is not there, the verdicts' form, the
  singular for one, a `plan.md` not there leaving the Plan line out and
  the plan as its `# Thread` entry, and a file there Daisy cannot use (a
  round's file or a `kept` not Daisy's) blocking the issue (7.7), the
  pair's second reviewer not launched after it. Decisions
  [24](swarm/decisions/0024-the-container.md) and
  [87](swarm/decisions/0087-grok-sees-only-its-working-folder.md)
  amended to the run's folder. Sections 2, 7.3, 7.4, 7.5 and 7.8. The
  prompt's reads of the texts it shows from `texts/`, and the retirement
  of the copies to `/job/io/outputs/` and of decisions 148's and 149's
  reads, are the switch's second part. No new decision: it
  builds decisions
  [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md) and
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- 2026-11-20, the switch, its second part: the prompt's reads:
  every member text a prompt shows (an entry of `# Thread` or
  `# Questions`, the architect's view of a pull request's description
  and thread, a review's `[blocking]` lines and their count) is read
  from the job's workspace, `texts/`, as the prompt is rendered, for
  the texts it shows alone; with no file there, as Daisy's own reads
  take it (its run's `out.md` when Daisy cut it, else as posted). No cut
  text reaches a prompt: decision 148's copies to `/job/io/outputs/`,
  its rewritten note and its Task sentence are retired, and so is the
  pass's read of every cut text on the threads (`readWhole`); a text
  file that cannot be read blocks the issue at the launch (7.7), so a
  built job's `out.md` that cannot be read no longer blocks it, nothing
  reading it. Decisions
  [148](swarm/decisions/0148-a-text-cut-on-the-forge-reaches-the-member-whole.md)
  and [149](swarm/decisions/0149-daisy-reads-a-text-it-cut-whole.md)
  amended (149's "the one place a read can fail" corrected). Sections 2,
  7.2, 7.3, 7.4, 7.5, 7.7, 7.8 and 13. No new decision: it builds
  decision [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md).
- 2026-11-20, a maintainer's answer: the plan gate's note
  names the builder plan after the slices, `` - Builder plan:
  `<state>/<file>` on the swarm's host, <b> bytes; not posted. ``, the
  workspace's `builder.md` or, with the plan read in memory, its run's
  `<run>/io/builder.md`, or `- Builder plan: none; each slice's worker is
  given its step alone.` The builder plan is still not posted. Sections
  5 and 7.8. Decision
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md)
  amended, its open question answered.
- 2026-11-20, a maintainer's answer: a worker's
  report posted with no check result, whose repository has declared a
  check since, is replayed with the no-check block it was posted with,
  `**Check:** none declared.`, the block its run's records give, and
  the job is built, where it blocked its issue (since earlier that day)
  with a note whose only remedy was removing the run's `out.md`. A job's
  own failure is
  now only a file of it there that cannot be read. Sections 7.7 (a
  job's file Daisy cannot use) and 7.8 (Rollout). Decision
  [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md)
  amended.
- 2026-11-20, a maintainer's answer: `swarm
  unblock <n> --start base <comment...>`, and `/swarm unblock --start
  base <comment...>` in a comment, post the comment with the line
  `Start: base` and a blank line first, so the slice's next worker run
  starts where it would with no kept run; `--start` takes `base` alone,
  and `--cause` or `--start` given twice is usage. Sections 6 (The
  comment commands), 7.8 (The start) and 11. Decision
  [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md)
  amended.
- 2026-11-20, attach-or-split's files and failures (scheduled by the
  maintainer's answer of 2026-11-18): an upload that fails with any
  error, not only a refusal, continues the text in comments, so a
  forge's `5xx` on its uploads neither keeps a run uncollected nor loses
  a first gating's note; the gate note's file is `<n>-gate-<time>.md`,
  each gating's its own. Sections 5 and 7.5, 7.6's retry, and the tests
  row. Decision
  [150](swarm/decisions/0150-a-long-text-is-posted-whole.md) amended.
- 2026-11-20, attach-or-split's reach (scheduled by the maintainer's
  answer of 2026-11-18): the merge step's notes and the rulings note are
  posted
  by 7.5's rule, their last sentence never cut, attached as
  `<n>-merge-<time>.md` and `<n>-rulings-<time>.md` or continued, their
  retries reading the thread's last word past the swarm's
  continuations; a proposal's body longer than the limit opens its issue
  cut and continues on it (`created <i> #<m>` recorded), and a member
  and the triage gate note read it whole from the batch run's
  `out.md`. Sections 6 (the rulings), 7.5, 7.6 (the result's lines) and
  12, and the tests row. Decision
  [150](swarm/decisions/0150-a-long-text-is-posted-whole.md) amended.
- 2026-11-20, a maintainer's answer: `swarm
  intervene --type <type> --issue <n> <note...>` records the
  intervention on issue `<n>`, `<n>-intervention-<k>`, its notes and
  journal line ending `#<n>`, so the scorecard counts it on the issue's
  slice; without `--issue` it stays on issue 0; `<n>` is not looked up
  on the forge, and one not an issue number, or `--issue` twice, is
  usage. The opening's list of the verbs, and section 11 (The
  interventions' record, daisy swarm intervene). Decision
  [155](swarm/decisions/0155-interventions-recorded.md) amended.
- 2026-11-20, one declared check environment: `repos[].env` built
  for the worker's run, the dependency step and the check, given before
  `deps.env`'s and `x-daisy-env`'s, refused when a name is not a
  variable name, is a secret's or is also in `deps.env`, or a value
  holds a newline; `init` keeps it. The reviewers' runs wait for a later
  entry. Sections 3 (`repos[].env`, the field order, the error table),
  7.2
  (`--env`, the check environment's block) and 7.9's opening. Decision
  [160](swarm/decisions/0160-one-declared-check-environment.md)
  amended.
- 2026-11-20, a maintainer's answer:
  `repos[].dockerfile` built as a field: a relative, clean path, not
  `.` nor ending `/`, one line, as `services` is (which now refuses `.`
  too), written after `image` and kept by `init`; the declared file is
  protected by default, a worker's change to it the failure *protected
  path changed* without the path in `protected`, matched whole, and the
  Task texts name it among the protected paths. The comparison with CI
  waits for a later entry. Sections 3 (the field order,
  `repos[].dockerfile`, `repos[].protected`, the error table), 7.4, 7.6
  (step 3), 7.9 and 11
  (daisy swarm init, the fields not asked). Decision [162](swarm/decisions/0162-ci-builds-the-declared-image.md)
  amended.
- 2026-11-20: the test services file's `ulimits` built, a limit's name
  to one number or to exactly `soft` and `hard`, digits without a
  leading `0`, `soft` not above `hard`, run as
  `--ulimit <name>=<soft>:<hard>` in name order after `--tmpfs`; the YAML subset reads literal and folded block
  scalars (`|`, `>`, alone or with `-` or `+`), an indentation indicator
  refused by line; a flow mapping open at its line's end, which
  panicked, refused. Sections 3 (`repos[].services`), 7.2 (the services'
  `docker run`, the check environment's block) and 7.9 (the opening, the
  comparison with CI). Decision
  [160](swarm/decisions/0160-one-declared-check-environment.md)
  amended.
- 2026-11-20: the adversary's and the sympathetic reviewer's runs get
  their repository's `env` and the test services file read at the head
  they review, on a network of their own named as the run's container,
  with `x-daisy-env`, made, warned of when refused and removed at the
  collection as a worker's are (`services <role> up|down|refused`);
  without either, a reviewer's argv is unchanged. Sections 2 (the
  result's lines), 3 (`repos[].services`, `repos[].env`), 7.2 (the
  member's `(variables)` and `(services)` lines, the arguments, the check
  environment's block), 7.6 (step 4), 7.7, 7.9 (the opening, Beside a
  reviewer), 11 (stdout, stderr) and the test plan. Decision
  [160](swarm/decisions/0160-one-declared-check-environment.md)
  amended.
- 2026-11-20: the YAML subset reads a mapping or a list as a list
  item (`- name: x` with its further keys at its first key's
  indentation, `- - a`, a dash alone with its item below), nested, so a
  workflow's `steps`, `services` and matrix `include` are read; forms
  it read as text where PyYAML reads otherwise (a merge or null key,
  plain text beginning with an indicator, a tab outside quotes, flow
  entries empty or of one pair, a quote inside plain text hiding a
  comment) are refused by line or read as YAML does, an empty item
  stays refused; the services file refuses a list where a field takes
  none by that field's error. Sections 3 (`repos[].services`) and 7.9 (the comparison with
  CI). Decision
  [160](swarm/decisions/0160-one-declared-check-environment.md)
  amended.
- 2026-11-20: the comparison with CI built as a function,
  `declare.CompareCI`, of the forge's kind, the declaration, the test
  services file and the workflow files as read, returning 7.9's lines
  (not yet told); where 7.9 was silent it reads a step's `run` as
  the shell splits it, a `${{ … }}` within its word, docker's options as
  docker does, a build without `-f` as of `Dockerfile`, a job's or
  workflow's `defaults.run.working-directory` as the step's, the
  network's line with `dockerfile` declared alone, and orders the lines.
  Sections 3 (`repos[].env`, `repos[].dockerfile`) and 7.9 (the opening,
  the comparison with CI). Decision
  [162](swarm/decisions/0162-ci-builds-the-declared-image.md) amended.
- 2026-11-20: the comparison with CI told, read from each declared
  repository's mirror at `<base>` with git's read commands alone:
  `apply` prints its lines on stderr in step (8) at the process's first
  pass and again when the set changes, `status` lists `ci differs
  <name>` after `no check` (`waiting.ci_differs`, `connect` too),
  notify tells `<owner>/<repo> waits for you: ci differs <name>` once,
  and `init`'s readiness prints each line as `⚠ Readiness: …`; a test
  services file refused at `<base>` is a line of its own and the
  comparison is made without it. Sections 2 (`<state>/notified`), 3
  (`repos[].env`, `repos[].dockerfile`), 5 (Notify), 7.9 (the opening,
  the comparison with CI) and 11 (`init`, `apply`, `status`), and the
  swarm skill's Waiting for you table. Decision
  [162](swarm/decisions/0162-ci-builds-the-declared-image.md) amended.
- 2026-11-20: the classification built as a function,
  `reconcile.Classify`, of the failed step's output, the change's
  paths, the head's Go facts and whether the step timed out, and the
  facts' reading from the mirror, `Git.GoFacts` (not yet called: it is
  from 2026-11-21); where 7.9 was silent it reads a `FAIL<tab>` line's
  path to its first
  blank or tab, resolves imports through every module and `vendor`
  directory of the head, each local `replace` and each symbolic link to
  a directory, counts a package's test files' imports for it
  alone, holds every package at or below a `go.work` or a module below
  the root, naming no package directory, or with a file whose imports
  Go's parser refuses as touched, holds a package the change deletes or
  moves away touched with its importers, and a submodule the change
  moves touched with every package that has an import, ignores ASCII
  case alone and names the earliest signature. Section 7.9 (the opening, the
  classification). Decision
  [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md)
  amended.
- 2026-11-21: the collection classifies a worker's failed check or
  dependency step before the push, runs a classified failure again
  once (`check rerun: <reason>`, `check-1.out` or `deps-1.out`, the
  stdout line) and holds one classified again as the failure check
  environment, cause `environment`, nothing pushed, posted on the pull
  request or written to `checks/`; on the maintainer's answer of
  2026-11-21, a Go head's output naming no failing package is not
  classified, whatever signature it holds; the change and the head's
  facts are read only for an output that could be classified, and a
  check's rerun beside a dependency step is the check's alone.
  Sections 1 (the scope's check row), 2, 7.5, 7.6, 7.7, 7.8, 7.9 (the
  opening, the classification) and 11 (apply's stdout), each check
  environment marker of the rerun now built. Decisions
  [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md)
  and [162](swarm/decisions/0162-ci-builds-the-declared-image.md)
  amended.
- 2026-11-21: a worker run that starts from kept commits not yet on
  the slice's branch records `unpushed <sha>` at its launch, and,
  fetching its start unchanged, has those commits to push: not *no
  commits*, its collection goes on to the secret check, the check and
  the push, and a `NO CHANGE:` first line from such a start is a
  revision's text; `kept` still names the kept run, and a run that
  does not push keeps the commits as its own ref, which the note of
  a failure or a `BLOCKED:` names. Sections 2, 5 (T12), 6 (an answer without a commit), 7.1,
  7.5, 7.6 (steps 1 and 2, the check environment's paragraph, the
  trailer, the screenshots and the worker's row of the calls), 7.7 (no
  commits),
  7.8 (Rollout) and 7.9 (the rerun's table, the classification's As
  built). Decision
  [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md)'s
  After the block is lifted, built.
- 2026-11-21: the check's and the dependency step's clone mounted at
  `/job/work/<name>`, their working directory, as a member's checkout
  is. Sections 3 (`repos[].deps`), 7.2 (the check's and the dependency
  step's argvs and rows, The run's folder, the check environment's
  paragraph), 7.8 (The costs) and 7.9 (The paths' As built). Decision
  [160](swarm/decisions/0160-one-declared-check-environment.md)'s
  paths, built.
- 2026-11-21: the sympathetic reviewer after the adversary approves. On
  `review-0-ready` the adversary launches alone; the sympathetic
  reviewer launches on a head once the adversary's review of it
  approves, in the pass that collects the approval; the adversary's
  request for changes completes the pair with its one review (T10,
  T11 at the limit); a round is a head on which the pair is complete,
  so `max_rounds` counts review cycles as before; the default
  sympathetic prompt drops its reading guide. Sections 4 (the
  sympathetic's row and prompt), 5 (the stages, the in-progress
  stages, T10, T21, Runs that do not move the label), 6 (rule 3's
  table, the role rule, the rounds, The maintainer's word), 7.3 (the
  rounds), 7.6 (the reviewers' calls), 7.8 (a round's file) and 11
  (the defaults' history). Decision
  [163](swarm/decisions/0163-the-sympathetic-reviewer-after-the-adversary-approves.md),
  amending decisions
  [78](swarm/decisions/0078-the-pass-does-not-wait-the-pair-in-one-pass.md)
  and
  [14](swarm/decisions/0014-sequential-reviewers-each-blind-to-the-other-on-the-head.md).
- 2026-11-21: each role's effect measurable in the new order. A review's
  `review_effect` is read from its role's next review on the same pull
  request whatever round (a higher `round` line), not the next round
  only; the scorecard groups the window's runs by role and
  configuration (provider, model, effort, prompt hash). Sections 7.6
  (The run's record) and 11 (The scorecard). Decisions
  [142](swarm/decisions/0142-a-reviews-effect-read-from-the-runs.md)
  and [156](swarm/decisions/0156-a-scorecard-per-merged-slice.md)
  amended, and decision
  [163](swarm/decisions/0163-the-sympathetic-reviewer-after-the-adversary-approves.md)'s
  scorecard paragraph.
- 2026-11-21: prompt parts, added to a role's prompt rather than edited
  into it. `swarm.json`'s `prompt_parts` names files in the clone and
  the roles each is added to, after `prompts/<role>.md`, as its own
  section, in the list's order; validation refuses a path outside the
  clone, a missing or empty file, an unknown role and an empty `roles`;
  the run's `prompt_hash` covers them; `swarm prompt build` replaces an
  unedited prompt whole, the swarm's additions in parts. Sections 3, 4,
  7.3, 7.6 and 11, and the swarm skill. Decision
  [164](swarm/decisions/0164-prompt-parts-added-to-a-roles-prompt.md).
- 2026-11-21: a configuration hash. The metrics CSV gains `config_hash`,
  the sha256 of the role's prompt and its prompt parts as the run's
  `system.md` holds them (its `# Persona` line up to its `# Task`
  line), made at the collection and by `--backfill`, and by
  `--reprice` from a run's kept `system.md`; the scorecard groups by
  provider, model, effort and `config_hash` (`config <hash>`, `config
  unknown` for rows without one), `prompt_hash` kept as it was. Sections
  7.6 (The run's record) and 11 (the reprice, The scorecard). Decision
  [165](swarm/decisions/0165-a-configuration-hash.md), amending
  decisions [156](swarm/decisions/0156-a-scorecard-per-merged-slice.md)
  and [164](swarm/decisions/0164-prompt-parts-added-to-a-roles-prompt.md).
- 2026-11-21: the spec reconciled with the build of the job's workspace
  and of the check environment, prose only.
  The markers "specified ahead of its build" of what those have
  built now say built, with their steps: sections 1 (the principle,
  the scope's check row), 2 (the layout's `jobs/<n>/` and
  `check-1.out`, the files' `jobs/<n>/` row, the result's `check
  rerun`), 7.2 and 7.6 (the check environment's paragraphs), 7.7 (The
  job's workspace), 7.8 (its head), 7.9 (its head, naming what the check
  environment leaves to the product
  and its maintainer) and 11 (the job's workspace's paragraph);
  `amendments/`, the board, the GitHub adapter and the budget stay
  specified ahead of their
  build. Section 7.9's rulings gain the Go head's qualifier of
  2026-11-21, its paths no longer say the check's clone is `/work`, and
  section 7.6's step 2 names a worker's question among the runs that
  keep their ref. Decisions
  [134](swarm/decisions/0134-a-products-test-services-beside-its-check.md),
  [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md),
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md),
  [160](swarm/decisions/0160-one-declared-check-environment.md),
  [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md)
  and [162](swarm/decisions/0162-ci-builds-the-declared-image.md) name
  the steps that built them. No decision of its own: no choice is made.
- 2026-11-21, on the maintainer's answers: the test services file
  (`repos[].services`, else
  `compose.test.yaml`) protected by default, as the declared Dockerfile
  is, and named in the Task texts' protected paths; a slot's `--env
  <home>=/credential` after every declared `--env`, and a member's
  declared line naming its `env` credential's variable left out;
  `dockerfile` and `services` refusing a NUL, a `.git` element and a
  space at either end; a dependency step's failure classified by a
  signature whatever the head. Sections 3, 7.2, 7.4, 7.6 (step 3) and
  7.9. Decision
  [166](swarm/decisions/0166-the-services-file-protected-and-the-credential-last.md),
  amending decisions
  [160](swarm/decisions/0160-one-declared-check-environment.md),
  [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md)
  and [162](swarm/decisions/0162-ci-builds-the-declared-image.md).
- 2026-11-21: the system prompt's stable blocks first. `system.md`
  writes
  the persona, its prompt parts, praxis and the testing skill, the
  repository notes and the resources first, and the run's header line
  and `# Task` last, so that runs of one role share a prefix a
  provider's prompt cache keeps; `config_hash` reads from `# Persona`
  to the first block after the prompt parts, so one persona with its
  parts hashes alike in either order. Sections 4 (The swarm's notes
  about a repository), 7.3 (the layout, The order) and 7.6 (The run's
  record). Decision
  [167](swarm/decisions/0167-the-system-prompt-stable-blocks-first.md),
  amending decisions [102](swarm/decisions/0102-repos-name-md.md),
  [108](swarm/decisions/0108-the-swarms-notes-about-each-repository-and-drift-as-built.md),
  [116](swarm/decisions/0116-the-architect-and-the-worker-read-daisys-praxis-and-testing.md),
  [164](swarm/decisions/0164-prompt-parts-added-to-a-roles-prompt.md)
  and [165](swarm/decisions/0165-a-configuration-hash.md).
- 2026-11-21: a delta review. A reviewer's round r > 1 on a head with
  commits since its own last review is given the previous round's
  findings (the slice's latest round's file in the job's workspace) and
  the change since that review as its task, the whole change readable
  but not the task; a finding on code unchanged since is non-blocking;
  a reviewer with no review of its own on the pull request reviews the
  whole change; round 1 and the rounds on an unchanged head are as
  before. The scorecard reads its before and after as two windows.
  Sections 7.4 (the reviewers' row) and 11 (The scorecard). Decision
  [168](swarm/decisions/0168-a-delta-review.md), amending decisions
  [15](swarm/decisions/0015-severity-per-finding.md),
  [63](swarm/decisions/0063-the-adversarys-fail-against-base-check-is-bounded.md)
  and
  [163](swarm/decisions/0163-the-sympathetic-reviewer-after-the-adversary-approves.md).
- 2026-11-21: the default reviewer personas follow the delta Task. The
  adversary's and the sympathetic reviewer's defaults no longer say
  "Read the whole diff": each reads the diff the Task names, the whole
  diff in round 1 and what the Task names in a later round, so neither
  contradicts a delta round's Task; their sha256 appended to the table
  of earlier defaults. Sections 4 (the adversary's and the sympathetic
  reviewer's default prompts) and 11 (The table of earlier defaults).
  Decision [168](swarm/decisions/0168-a-delta-review.md), amended with
  an As built note.
- 2026-11-21: `swarm status`'s reverted line reads `(fetch time
  unknown)`
  when a mirror holding `base` was read but none records a fetch, where
  it said `(no mirror fetched)`; its document's cost sums are rounded to
  six decimals; `swarm list` and `swarm connect` say "any positional
  argument". Section 11 (`daisy swarm status`'s Throughput, `daisy swarm
  list`, `daisy swarm connect`). Decision
  [141](swarm/decisions/0141-reverts-counted-from-the-mirrors.md),
  amended with an As built note.
- 2026-11-21, integration control (specified ahead of its build):
  machine-read `Depends:` declarations (the
  proposal's, the plan's, a maintainer's comment; the newest stands)
  and several `Blocked by` comments together hold a job while a
  dependency is open; a slice's `Touches:` patterns hold its first
  build while it overlaps an open slice of another issue, unless
  marked `Safe with:`; a merge queue per repository checks the first
  approved head without a passed merge check on `base` as it is now,
  on the commit that merges it, and neither the merge step nor `swarm
  merge` merges a head without one, a failure going back to the worker
  with its log (T32) and a conflict found there at once (T25); `base`
  is checked when its tree is one no check passed, and while it is red
  the repository's worker launches and queue wait but for the fix, the
  breaking job's when open, else the owner's next proposal; the owner
  proposes dependent work rather than holding its batch, its hold read
  as issue 0's dependencies; a required context not yet reported holds
  a merge. Sections 1, 2, 5, 6, 7.3, 7.4, 7.7, 7.8, 7.9, 10, 11 and 12,
  and the new 12.1. Decision
  [169](swarm/decisions/0169-integration-control.md), amending
  decisions [51](swarm/decisions/0051-dependency-order-and-pins.md),
  [81](swarm/decisions/0081-conflicts-handled-by-the-swarm.md),
  [93](swarm/decisions/0093-the-collection-and-the-merge-step.md) and
  [135](swarm/decisions/0135-the-owners-hold-released-by-its-issues.md).
- 2026-11-21, capacity (specified ahead of its build, the fallback and
  the adoption to be built first): a persona's
  `fallback` models, tried in order, a capacity fault making its model
  unavailable on its credential until the reset its message states or
  the bare `swarm resume`, pausing nothing, each change noted on the
  issue and notified, and the collection reading a run with its own
  persona's adapter; every container detached, writing its output and
  exit status to its run's directory, so any `apply` collects any run
  with its cost and fault and enforces its recorded deadline, a
  restart re-executing with members running and a new build told by
  its change time too; `slots` per persona and a `Capacity:`
  block naming the bottleneck; `keys.<provider>.tokens` pacing each
  credential over the last day and week; the deadline told, a warning
  file at 80% of `timeout`, the partial output posted with a timeout.
  Sections 1, 2, 3, 5, 6, 7.2, 7.4, 7.7, 8, 9 and 11, and the
  new 7.10. Decision [170](swarm/decisions/0170-capacity.md), amending
  decisions [5](swarm/decisions/0005-budget.md),
  [24](swarm/decisions/0024-the-container.md),
  [26](swarm/decisions/0026-the-wall-clock-is-applys-not-stop-timeouts.md),
  [62](swarm/decisions/0062-the-lifecycle-and-the-verbs-as-first-built.md),
  [89](swarm/decisions/0089-the-pass-and-the-gates.md) and
  [137](swarm/decisions/0137-restart-onto-a-new-build-when-idle.md).
- 2026-11-21: every role's `system.md` holds its output contract,
  `# Output`, right after `# Persona` and before the prompt parts, one
  text per role naming the first lines its output may or must begin
  with (a reviewer's literal `VERDICT:` lines with a template); a Task
  whose first line is required, a reviewer's and a question's, ends
  with a reminder restating it, and the reviewer's verdict sentence
  leaves its row's text; `config_hash` leaves the block out. A smaller
  model's reviews had lost their verdict line under the order of stable
  blocks first. Sections 7.3, 7.4, 7.6 and 11. Decision
  [167](swarm/decisions/0167-the-system-prompt-stable-blocks-first.md)
- 2026-11-21, capacity: the fallback: `personas.<role>.fallback`
  built as a field, each entry the persona's four fields, validated as
  the persona's, its provider with a credential in `keys`, no entry
  twice; written after `co_author` on the persona's line and kept by
  `init`. An entry's `slots` waits for the slots per role (2026-11-26).
  Section 3 (the field, the error table). Decision
  [170](swarm/decisions/0170-capacity.md)
  amended.
- 2026-11-21, the fallback: a collected run's output read with the
  adapter of its own `persona` line, not the role's persona as
  `swarm.json` has it at the collection. Section 7.10 (The fallback).
  Decision [170](swarm/decisions/0170-capacity.md) amended.
- 2026-11-21, the fallback: `Reset` built per provider adapter, the
  reset a capacity fault's message states: `codex`'s `try again at
  <h>:<mm> <AM|PM>` as the first such time after the fault in UTC,
  none for `claude` and `grok`. Section 9. Decision
  [170](swarm/decisions/0170-capacity.md) amended.
- 2026-11-21, the fallback: `<state>/capacity` built, a capacity
  fault's line written at its collection until its stated reset or the
  bare `swarm resume`; at a launch the first of the persona and its
  fallback whose model is available on a free credential, the role
  waiting with none, nothing made or posted; a capacity fault counting
  towards no pause; a line removed at the first pass after its reset,
  and the file by the bare `resume`; a fallback's commits carrying its
  `co_author`. Sections 2 (the tree), 7.7, 7.10 and 11 (pause and
  resume). Decision [170](swarm/decisions/0170-capacity.md) amended.
- 2026-11-21, the fallback: the `kind=capacity` note on the issue when
  a run launches on another entry than the role's newest run there, and
  when it is back on the persona, no counted entry; notify telling each
  line of `<state>/capacity` once. A batch run's journal line waits.
  Sections 2 (`<state>/notified`), 5 (Notify), 6 (Trust), 7.10 and 11
  (apply's stdout). Decision [170](swarm/decisions/0170-capacity.md)
  amended.
- 2026-11-21: a run's row has no `cost_estimated` when its `cost` line's
  `cached <c>` is over its `<in>`. Section 7.6 (The run's record).
  Decision [140](swarm/decisions/0140-every-providers-input-count-holds-its-cache.md),
  amended with an As built note.
- 2026-11-22, adoption: a member runs `docker run --detach`, its
  `sh` writing the CLI's standard output and error to `/job/io/stdout`
  and `/job/io/stderr` beside `/job/io/exit`, and its collection reads
  its status, streams, cost and fault from those files; a refused
  `docker run --detach` is the launch's fault, a container gone with no
  status abandoned; a slot's lock held through the launch alone.
  Sections 7.2, 7.10 and 8. Decision
  [170](swarm/decisions/0170-capacity.md) amended.
- 2026-11-22, adoption: the check and the dependency step run
  detached, their `sh` writing their output and status to
  `<run>/step/` (`out`, `exit`), emptied before each step and renamed
  to `check.out` or `deps.out` at its end; a step gone with its status
  written is collected from those files by any `apply`, one with none
  started again. Sections 7.2 and 7.10. Decision
  [170](swarm/decisions/0170-capacity.md) amended.
- 2026-11-22, adoption: a launch records the run's `deadline`, a
  step's `<step> deadline`; any `apply` collects a detached run whose
  container is gone from its files, `exited <code>` with its cost and
  its provider's fault, its own process's while its wait has not
  returned among them. Sections 7.7 and 7.10. Decision
  [170](swarm/decisions/0170-capacity.md) amended.
- 2026-11-22, adoption: the run's recorded deadline enforced whoever
  launched it: a container found running past it stopped and its run a
  timeout, one before it held by the loop with a timer at it. Sections
  7.7 and 7.10. Decision [170](swarm/decisions/0170-capacity.md)
  amended.
- 2026-11-22, adoption: the restart re-executes at the end of the
  first pass after the request, or of the pass after the one that saw a
  new build, its members running on and held by the process it starts;
  the build told by its change time too; a signal ends the loop
  at its pass's end without a drain, exit 0, the exit 130 of a second
  signal gone. Sections 7.10 and 11. Decision
  [170](swarm/decisions/0170-capacity.md) amended.
- 2026-11-22, review by risk, with an end, and the parts of a later
  roadmap phase it needs (specified ahead of its build, to be built
  once the maintainer had ruled on its open questions): a review
  finding blocks only when the slice's claim fails, a test the plan
  names is missing or fails, a defect in the changed code meets a
  realistic user or
  input, or the revision introduced a fault, a fixed list in Daisy's
  Task text for both reviewers, each blocking finding naming its kind
  and its reproduction; "realistic" read from each repository's notes'
  `## Trust boundaries`, which `init` seeds; the plan's Test Plan names
  each test's probe and each slice its unsupported setups, the worker
  reporting each probe and the adversary checking them, a probe of its
  own non-blocking; a finding closed by its own reproduction, and from
  round 2 only an unclosed one, the revision's fault or a failing claim
  blocking; every non-blocking finding of a merged pull request filed
  once by Daisy as a follow-up issue (`swarm:follow-up`, the eighteenth
  label), which the owner's batch triages (`# Follow-ups`, `Follow-up:`
  and `Triaged:` lines); the scorecard's escapes (reverts, `Defect in:`
  issues and hand fixes) and follow-up items proved real, by
  configuration; the round limit's outcome left to the maintainer; the
  worker's Task naming Daisy's gates; the default reviewer, architect
  and worker prompts' designed text. Sections 4, 5, 6, 7.3, 7.4, 7.5,
  7.6, 11 and 12, and the new 7.11. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), amending
  decisions [15](swarm/decisions/0015-severity-per-finding.md),
  [63](swarm/decisions/0063-the-adversarys-fail-against-base-check-is-bounded.md),
  [144](swarm/decisions/0144-a-recurring-finding-asks-for-a-check.md),
  [156](swarm/decisions/0156-a-scorecard-per-merged-slice.md) and
  [168](swarm/decisions/0168-a-delta-review.md).
- 2026-11-22, the rulings: the maintainer ruled on decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md)'s open
  questions. At the round limit the architect judges the outstanding
  blocking findings and writes `OVERRULED:` when none qualifies, the
  sympathetic reviewer then reviewing and its approval going to the
  merge gate, `max_rounds` unchanged (specified ahead of its build, built
  2026-11-26); the live swarm's token rules go into the default reviewer
  prompts; the default trust boundaries stand; `swarm merge` files the
  follow-up under the maintainer's token (specified ahead of its build,
  built later that day). Sections 5, 7.11 and 12 and the same decision.
- 2026-11-22, the blocking sentence (rules 1, 2 and 4 of section 7.11):
  every reviewer's Task lists the four kinds of finding that block, as
  paragraphs of its own, "realistic" read by the repository notes'
  `## Trust boundaries` or, with none, the default; the reviewers'
  `# Output` block defers to the list and its template shows a blocking
  finding's kind and reproduction. Sections 4, 6, 7.4 and 7.11. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-22, convergence (rule 5 of section 7.11): after the list of
  what
  blocks, a delta round's Task says when a blocking finding is closed and
  that only an unclosed one, the revision's fault or a claim the head
  fails blocks, in place of its sentence on code changed since the
  previous head; a reviewer whose first review falls in a later round is
  bound by the round; the worker answers, rather than fixes, a blocking
  finding that is none of the kinds. Sections 6, 7.4 and 7.11. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-22, the probes and the unsupported setups (rules 3 and 4 of
  section 7.11): each architect text that asks for a plan asks for a
  `Probe:` line for each claim's test and an `Unsupported:` line in each
  slice's item, which the builder plan's slice section holds; the worker
  applies and reports each named probe; the adversary checks them after
  its rollback, a probe of its own non-blocking. Sections 7.4 and 7.11.
  Decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As
  built.
- 2026-11-22, Daisy's gates (rule 9 of section 7.11): every worker's
  Task
  says, after its check sentence, that the declared check and the forge's
  required checks are Daisy's gates, and that a part of them its
  container cannot run is listed, not a stop. Sections 7.4 and 7.11.
  Decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As
  built.
- 2026-11-22, the defaults (rules 1 to 5 and 9 of section 7.11): the
  architect's, the worker's and the two reviewers' default prompts take
  the rules, and the reviewers' the token rules the maintainer ruled in
  (neither reruns the check; the adversary runs the probes and stops once
  its scope is checked; the sympathetic reviewer reads and runs nothing,
  its Task not offering its clone to build and test in); `swarm init`
  seeds `## Trust boundaries` in the notes it writes. Sections 4, 7.4 and
  7.11. Decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md),
  As built.
- 2026-11-22, `Defect in:` (rule 7 of section 7.11): the owner's and the
  QA's batch texts ask a job whose failure is the change of a merged
  swarm pull request to name it on a `Defect in: <name>#<m>` line.
  Sections 7.4 and 7.11. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-22, wording: a wording-only change adds no decision file
  (Changing this document, and the root's `AGENTS.md`); the `swarm`
  skill's reach is a clone or a folder holding one (section 1), and it
  pushes the clone's files when the maintainer asks (sections 1 and 11).
  Outside this document, the skill pulls (`git pull --ff-only`) before
  that push, logs a rejected draft as rejected and names `swarm list`
  and `swarm metrics`.
- 2026-11-22, the output's file: every role's `# Output` begins with the
  sentence naming `/job/io/out.md`, the file Daisy reads, never the final
  message, and every Task text ends with a line of its own naming it, the
  reminder, where there is one, after it. `prompt_hash` changes for every
  role, no `config_hash`. Sections 7.3 and 7.4. Decision
  [167](swarm/decisions/0167-the-system-prompt-stable-blocks-first.md), As
  built.
- 2026-11-22: `claude`'s `You're out of usage credits. Switch to another
  model …` (429, `model_requires_usage_credits`) is a capacity fault
  naming no reset, no longer `failed: exit 1`. Sections 7.7 and 9.
  Decision [170](swarm/decisions/0170-capacity.md), As built.
- 2026-11-22: `swarm block <n> --by <m>` holds whether placed before or
  after `swarm unblock <n>`: `unblock` posts `Blocked by #<m>` again after
  its comment on the issue when that comment would end an open #m's hold,
  each of the two once however often the verb is run. Sections 5, 6 and
  11. Decision [74](swarm/decisions/0074-the-label-vocabulary.md), As built.
- 2026-11-22: every maintainer's verb says where its comment went, `#<n>
  commented on the issue` or `#<n> commented on pull <name>#<m>` (and
  `comment already posted` likewise), where `unblock` printed `#<n>
  commented` for the issue. Section 11. Decision
  [91](swarm/decisions/0091-the-maintainers-verbs-and-status.md), As
  built.
- 2026-11-22: the interventions' catalogue gains `I15` (a review round
  limit
  extended), `I16` (a bad verdict) and `I17` (a prompt changed), taken by
  every `--type` and counted by the scorecard; the existing types keep
  their numbers. Section 11. Decision
  [155](swarm/decisions/0155-interventions-recorded.md), As built.
- 2026-11-22: a gate note's quoted line over 120 characters is cut
  before a
  Markdown link the cut would split, so a link is kept whole or left out.
  Section 5. Decision
  [76](swarm/decisions/0076-the-gate-note-and-an-answer-without-a-commit.md),
  As built.
- 2026-11-22: an issue flagged at a gate and then blocked, its newest
  gate
  note not the blocked gate's, gets the blocked gate's note at the next
  pass, once; before, a block at a gated stage posted none. Section 5.
  Decision
  [76](swarm/decisions/0076-the-gate-note-and-an-answer-without-a-commit.md),
  As built.
- 2026-11-22, the label (rule 6 of section 7.11): `swarm:follow-up` is
  the
  seventh flag and the eighteenth label, which `init` and `apply`
  ensure; `Issues(state, "")` lists every issue in the state, no label
  filter, in the Gitea adapter and the fake. Sections 2, 5, 10 and 11.
  Decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As
  built.
- 2026-11-22, the follow-up's filing (rule 6 of section 7.11): when an
  issue's pull requests are listed (step 8 of a pass, the merge step,
  `swarm merge` under the maintainer's token), each merged pull request
  the block does not yet show merged has the non-blocking findings of
  every round's swarm reviews, each once and read whole where Daisy cut
  them, filed as one issue carrying `swarm:follow-up`, before the
  block's write, unless one is filed already. Sections 5, 6, 7.8, 7.11,
  11 and 12. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-22, the owner's batch reads the follow-ups (rule 6 of section
  7.11): its prompt holds `# Follow-ups` after `# Open swarm issues`,
  each open follow-up's numbered items, and its Task text asks it to
  propose a job of the items worth fixing on a `Follow-up:` line and to
  write `Triaged:` for a follow-up with nothing left to propose. The
  owner's `prompt_hash` changes. Sections 7.3, 7.4, 7.11 and 11.
  Decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As
  built.
- 2026-11-22, `Triaged:` closes the follow-up (rule 6 of section 7.11):
  the
  owner's batch's `Triaged: #<f>: <why>` lines, read beside its `Met:`
  lines before a proposal or a `BLOCKED:` line, each close the open
  follow-up they name after the reconciler's note giving the reason and
  the batch's proposals that name it; a line naming any other issue is
  ignored with a warning. Sections 7.5, 7.6, 7.11 and 11. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-22: the interventions' catalogue gains `I18` (a persona's
  model or
  effort changed), taken by every `--type` and counted by the scorecard
  as `I15` to `I17` are. Section 11. Decision
  [155](swarm/decisions/0155-interventions-recorded.md), As built.
- 2026-11-22, wording only: the shape of `claude`'s out of usage credits
  result, *to confirm* since earlier that day, is confirmed on four live
  architect runs' output. Section 9. Decision
  [170](swarm/decisions/0170-capacity.md), As built.
- 2026-11-22, wording only: the blocked gate's pull request link sits in
  its `<why>`, not in a quoted line the cut shortens, and the cut's known
  limits are named; `unblock`'s `Blocked by #<m>` posted again is stated
  as built, each of its two comments once however often it is run.
  Sections 5 and 11, docs/cli.md. Decision
  [76](swarm/decisions/0076-the-gate-note-and-an-answer-without-a-commit.md),
  As built.
- 2026-11-23, escapes and follow-ups (rule 7 of section 7.11): each
  slice's scorecard line ends with its escapes (its merge reverted, the
  issues whose `Defect in:` line names its pull request, the hand
  commits on `base` whose message does), each made up to `--until`, and
  its follow-up's items with those a merged job's `Follow-up:` line
  names; the summary adds their totals. The scorecard reads every
  issue, open and closed, and the worker runs' `created pull` lines.
  Sections 7.11 and 11, docs/cli.md. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-23, the balance by configuration (rule 7 of section 7.11): an
  adversary's or a sympathetic reviewer's line in By configuration adds
  the merged heads its runs approved, the approval standing, with those
  slices' escapes, and the follow-up items its runs raised with those
  proved real. Sections 7.11 and 11, docs/cli.md. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-23, blocking findings by kind (rule 7 of section 7.11): the
  scorecard's summary ends with the window's posted reviews' blocking
  findings counted by the kind the word after `[blocking]` names, a line
  naming none `unnamed`. The balance is built; rule 8, the round
  limit's `OVERRULED:`, stays specified ahead of its build. Sections 7.11
  and 11, docs/cli.md. Decisions
  [156](swarm/decisions/0156-a-scorecard-per-merged-slice.md) and
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-23, an approval accounts for its slice: the reviewers' `#
  Output`
  asks an approval for a `[checked] claim <n>:` line per claim of the
  plan's Test Plan and, from round 2, a `[closed]` line per earlier
  blocking finding it judges closed, its approval template showing both;
  every reviewer Task's last line reminds of them. Sections 7.4 and
  7.11. Decision
  [172](swarm/decisions/0172-an-approval-accounts-for-its-slice.md).
- 2026-11-23, the check: an approval without the `[checked]` line of a
  claim in the plan's Test Plan is a bad verdict, its reason naming the
  claims missing, the run failed and the issue blocked; no review is
  posted and none rerun. Sections 7.5, 7.7 and 7.11. Decision
  [172](swarm/decisions/0172-an-approval-accounts-for-its-slice.md), As
  built.
- 2026-11-23, the kind (the maintainer's ruling of 2026-11-22): a review
  whose `[blocking]` line names no kind of the blocking sentence's list,
  or `unclosed` in round 1, is a bad verdict, its reason quoting the
  line; the scorecard's count and the check read the kind one way.
  Sections 7.5, 7.7 and 7.11. Decision
  [172](swarm/decisions/0172-an-approval-accounts-for-its-slice.md), As
  built.
- 2026-11-23, realistic bounds every kind (the maintainer's ruling of
  2026-11-22): the blocking sentence states, in a paragraph of its own
  after the list, that a finding of any kind blocks only when a
  realistic user, input or repository state meets it, as the trust
  boundaries and the slice's `Unsupported:` line define it, and, for
  tooling that builds or tests the code, a case the repository has
  today; a test that survives the probe the plan names for it still
  blocks. The later rounds' narrowing keeps the bound, and the worker
  answers a finding no realistic case meets. Sections 7.4 and 7.11.
  Decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As
  built.
- 2026-11-23, a documentation-only slice's claim (the maintainer's
  ruling of 2026-11-22): the blocking sentence's claim item adds that on
  a
  slice that changes only documentation a claim blocks only on a false
  statement the slice added or changed, the reviewer judging whether the
  slice is one; the worker's sentence on a finding that does not block
  and the sympathetic reviewer's default say the same, the default's
  hash appended to the table of earlier defaults, whose counts are
  brought up to date. Sections 4, 7.11 and 11. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-25, a trigger that cannot launch reads nothing: step (7)'s
  owner's and QA's triggers make no read when the pass launches nothing
  more (no member slot free, the swarm paused or a signal received),
  asked through the function the launch asks; with a slot free they read
  and launch as before. Section 11. Decision
  [173](swarm/decisions/0173-a-trigger-that-cannot-launch-reads-nothing.md),
  As built.
- 2026-11-25, a follow-up titled by its job: a follow-up is filed titled
  `<k> findings left by #<n>: <the issue's title>`, where it was
  `Follow-up: <owner>/<name>#<m> (#<n>, slice <s>)`; its body, label and
  deduplication are unchanged. Section 7.11 and `docs/cli.md`'s `swarm
  merge`. Decision [174](swarm/decisions/0174-the-follow-up-title.md).
- 2026-11-25, the owner's retitle: a `Retitled: #<f>: <title>` line
  among
  the owner's report lines sets the title of a follow-up it leaves open
  to its findings' cause (`EditTitle`, new on the forge adapter), and
  nothing else of it; one naming an issue not under the run's `# Follow-ups`,
  recorded at the launch in a `follow-ups` result line, or with an empty
  title fails the run. Sections 2, 7.4, 7.5, 7.6, 7.7, 7.11, 10 and 11,
  and `docs/cli.md`'s `apply`. Decision
  [174](swarm/decisions/0174-the-follow-up-title.md), As built.
- 2026-11-26, the round limit as ruled (option (b), the maintainer's
  ruling of 2026-11-22): at the limit's first time the architect's
  Task holds the judgement, after the open-slice sentence, asking it to
  judge the last round's blocking findings against rules 1 and 5 and
  to write `OVERRULED: <why, finding by finding>` when none qualifies;
  Daisy then posts it on the pull request, writes no plan and returns
  the issue to `swarm:review-1-in-progress`, T33, new in section 5's
  table and the explorer's, where the adversary's overruled request
  stands as its approval would, so the sympathetic reviewer reviews the
  head and its approval goes to the merge gate as T9's does; the
  follow-up files the overruled findings marked `outstanding at the
  round limit`. Sections 5, 6, 7.4, 7.5, 7.6 and 7.11, and
  `docs/cli.md`'s `swarm merge`. Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-11-26, slots per role (rule 3): `personas.<role>.slots`, on a
  persona or a fallback entry, the slots of its provider it may take,
  in their order, validated against `keys.<provider>.slots`; `status`
  gains its `Capacity:` block after `Personas:`, each role's queue and
  running members and what holds a waiting queue, the lines of
  `<state>/capacity` and the bottleneck, JSON `capacity`. Sections 3, 6,
  7.10, 8 and 11, and `docs/cli.md`'s `swarm status`. Decision
  [170](swarm/decisions/0170-capacity.md), As built.
- 2026-11-26, pacing (rule 4): `keys.<provider>.tokens`, `{"per_day",
  "per_week"}`, paces each credential of the provider: one whose runs
  started in the last 24 hours, or 7 days, have reached the limit is
  passed over as an unavailable one is, and `status` names the time it
  frees and each credential's tokens. Sections 1, 3, 6 and 7.10, and
  `docs/cli.md`'s `swarm status`. Decision
  [170](swarm/decisions/0170-capacity.md), As built.
- 2026-11-26, the deadline (rule 5): every Task text's
  closing paragraph names the run's deadline and `/job/io/deadline`;
  at 80% of the run's span the process holding it writes that file and
  records `warned <time>`; a run stopped at its deadline has the output
  it had written posted with its T17 note, after the secret check,
  never read as the role's text. Sections 2, 7.4, 7.7 and 7.10.
  Decision [170](swarm/decisions/0170-capacity.md), As built.
- 2026-11-26, the maintainer's rulings on the capacity rules' open
  questions: a paused
  swarm's waiting queues and bottleneck are held by `swarm paused` in
  `status`'s `Capacity:` block; an entry's `slots` on an `env`
  credential is refused `<provider>'s credential is env, which has no
  slots`. Sections 3 and 7.10. Decision
  [170](swarm/decisions/0170-capacity.md), As built.
- 2026-11-26, a role's model by label (the maintainer's request of
  2026-11-26): `personas.<role>.by_label`, an ordered list of entries
  each a fallback entry's fields after a `label`, any label, none empty
  or twice, each field and its `slots` validated as a fallback entry's;
  `init` writes none and keeps the file's; written on the persona's line
  after `fallback`. Section 3. Decision
  [175](swarm/decisions/0175-a-roles-model-by-label.md).
- 2026-11-26, a role's model by label: on a run on an issue the first
  `by_label` entry whose label the issue carries heads the role's
  entries, the persona and its `fallback` after it, unchanged; a run
  with no issue never matches; the run's `persona` line, the capacity
  note and the worker's `co_author` follow the chosen entry; `status`
  shows each entry under `Personas:` and as its own `Capacity:` line,
  JSON `personas.<role>.by_label` and `capacity`'s `label`. Sections 1,
  7.10 and 11, and `docs/cli.md`'s `swarm status`. Decision
  [175](swarm/decisions/0175-a-roles-model-by-label.md), As built.
- 2026-11-26, the maintainer's ruling on the model by label's open
  question: a `by_label`
  entry with the provider, model and effort of the persona, or of an
  earlier `by_label` entry, is refused, `the same as personas.<role>`
  or `the same as personas.<role>.by_label[<j>]`, as a fallback
  duplicate is; one the same as a `fallback` entry stays valid. Sections
  3 and 7.10. Decision
  [175](swarm/decisions/0175-a-roles-model-by-label.md), As built.
- 2026-11-26, dependencies and touches (rules 1, 2 and 5 of section
  12.1):
  an issue's newest `Depends:` declaration (the proposal's, the plan's,
  or a maintainer's comment that is the line alone) and every `Blocked
  by #<m>` among the maintainer's newest comments hold its launches and
  its merge while one is open; a declaration is no counted entry; a
  slice's first build waits while its `Touches:` patterns or branch
  files overlap another issue's open slice, unless `Safe with:` names
  it; the owner's hold is released through the same test; `status`'s
  `Held:` names `#<n> blocked by #<m>` per dependency and `#<n> overlaps
  #<m>`, JSON `held.overlaps`; the triage and plan gates' notes gain `-
  Depends:` and `- Touches:`; the owner's batch Task text asks for both
  lines after `Class:` and for dependent work to be proposed, the
  architect's for the plan's `Depends:` and each slice's `Touches:` and
  `Safe with:`. Sections 1, 5, 6, 7.4, 11 and 12.1, and `docs/cli.md`'s
  `swarm status`. Decision
  [169](swarm/decisions/0169-integration-control.md), As built.
- 2026-11-26, the maintainer's rulings on the dependency rules' open
  questions: the default
  owner prompt proposes a job whose dependencies are open, naming them on
  its `Depends:` line, in place of waiting for them to close; an issue
  the owner's batch hold waits on that the forge does not hold holds
  nothing, as a dependency's does not, with the warning `not waited on`.
  Sections 1, 4 and 6. Decision
  [169](swarm/decisions/0169-integration-control.md), As built.
- 2026-11-26, the maintainer's ruling "Co-author should always match the
  model": `co_author` leaves swarm.json, on the persona, a fallback
  entry and a `by_label` entry alike; a run's `Co-Authored-By:` value is
  derived from the provider and the model it launched with, `<model>
  <noreply@anthropic.com>`, `<noreply@openai.com>` or `<noreply@x.ai>`,
  stamped by the hook on every role's clone, with no `""` and no way to
  turn it off; a file still holding `co_author` is refused naming the
  field, and `init` drops it, keeping the rest; the wizard's co-author
  questions (22–26) are retired, the others keeping their numbers; the
  collection's unstamped check and the notes' commit derive it from the
  run's `persona` line. Sections 3, 7.1, 7.6, 7.10, 9 and 11, and
  `docs/cli.md`'s `swarm init`. Decision
  [176](swarm/decisions/0176-the-co-author-is-the-models.md), amending
  decisions [52](swarm/decisions/0052-every-role-names-its-model-the-commits-author-and-co-author.md)
  and [175](swarm/decisions/0175-a-roles-model-by-label.md).
- 2026-11-26, the maintainer's ruling on the co-author's open question:
  `init`, dropping
  the retired `co_author`, says so before `✓ Wrote swarm.json`, `✓
  Dropped co_author from <k> entries: the co-author trailer is now the
  model's`. Section 11's `init` stdout and `docs/cli.md`'s. Decision
  [176](swarm/decisions/0176-the-co-author-is-the-models.md), As built.
- 2026-11-26, the merge queue (rule 3 of section 12.1, with the
  maintainer's ruling of 2026-11-21): each repository's approved heads
  are checked one at a time, in the order their pairs completed, on the
  commit that merges the head into `base` (`refs/swarm-merge/<n>-<s>`,
  the run `<n>-merge-<k>`); the merge step and `swarm merge` merge no
  head without a passed merge check on `base` as it is now, a merge
  ending its repository's merges for the pass; a conflict the queue's
  merge finds is T25 at once, a failed check T32 with its log at
  `checks/<merge sha>.log`, a check failing in the environment again on
  its rerun a block; a head the mirror cannot read is blocked with a
  note, never merged unchecked; a required context that has not reported
  holds the merge (`RequiresChecks` returns the contexts). Sections 2,
  5, 7.7, 10, 12 and 12.1. Decision
  [169](swarm/decisions/0169-integration-control.md), As built.
- 2026-11-27, the maintainer's ruling on the merge queue's open
  question: a merge check
  that failed on a `base` that has moved since is checked again on
  `base` as it is now before the head goes back to the worker; a
  failure on `base` as it is now is still T32 at once, a conflict T25.
  Section 12.1. Decision
  [169](swarm/decisions/0169-integration-control.md), As built.
- 2026-11-27, the red main (rule 4 of section 12.1): a commit of `base`
  whose tree no check has passed or failed is checked by a main check,
  `0-main-<k>`, a merge check recording its merge's tree so the forge's
  merge of a passed head is green with no run; while `base` is red no
  worker launches on its repository and its queue checks no head but the
  fix's, the queue waiting for a green `base`; the fix goes to the
  breaking job's worker when its issue is open, else to the owner's next
  proposal (`# Main`, `Fixes: <name>`, `owner-held` released); a main
  check failing in the environment writes `<state>/main-unchecked`,
  which the bare `resume` removes; red and green are journalled;
  `status` gains the `Queue <name>:` line and `main red`/`main
  unchecked`, which notify tells, and the merge gate note `- Merge
  check:`. Sections 1, 2, 5, 6, 7.3, 7.4, 7.7, 7.8, 7.9, 11 and 12.1;
  `docs/cli.md`'s status and resume. Decision
  [169](swarm/decisions/0169-integration-control.md), As built.
- 2026-11-27, the maintainer's rulings on the red main's open questions:
  the main
  checks' fetch, once a pass while a member slot is free, stands as
  built; with no green commit known, the owner's `# Main` lists the
  merges back to the oldest commit any check recorded, and with none the
  newest merge alone. Section 12.1. Decision
  [169](swarm/decisions/0169-integration-control.md), As built.
- 2026-11-27: `forge.Fake` saves its state to a JSON file (`Save`) and
  loads it back (`LoadFake`, given the account and the clock). Section
  10, `forge.Fake`. Decision
  [177](swarm/decisions/0177-the-fake-forges-file.md).
- 2026-11-27: `DAISY_FORGE=<file>`, a test seam, makes every swarm verb
  open the fake forge the file holds (`forge.OpenFile`, the file's
  `tokens` giving each token's account) in place of the declared one.
  Section 10, The fake forge's file; `docs/cli.md`'s Environment read.
  Decision [177](swarm/decisions/0177-the-fake-forges-file.md).
- 2026-11-27: the acceptance cases for `swarm init` and `swarm status`
  over the fake forge's file, and `fixture_fake_forge`. Section 10, The
  fake forge's file, As built. Decision
  [177](swarm/decisions/0177-the-fake-forges-file.md).
- 2026-11-27, the maintainer's ruling on the fake forge's open question:
  a fake forge's
  file whose `forge.repo` or declared repositories are not `swarm.json`'s
  is refused, naming both. Section 10, The fake forge's file;
  `docs/cli.md`'s Environment read. Decision
  [177](swarm/decisions/0177-the-fake-forges-file.md), As built.
- 2026-11-27: the default architect prompt names a slice's documents
  in its item under `## Steps` and in the Test Plan claims it meets,
  where it named "each slice's acceptance claims", which the Task text
  puts in the plan-wide `## Test Plan`; its sha256 appended to the table
  of earlier defaults. Sections 4 and 11. Wording; no decision.
- 2026-11-27: `swarm prompt build`'s commit names the commit
  the binary was built from, ` (modified)` kept as `daisy version`
  prints it, not `$DAISY_ROOT`'s `HEAD`, and its clone's origin is
  checked before any write; `swarm init` and `swarm prompt build` take
  `--co-author` (else `DAISY_CO_AUTHOR`) and end their commit with that
  trailer. Section 11's `init` and `prompt build`; `docs/cli.md`'s
  Commits. Decision
  [178](swarm/decisions/0178-the-maintainers-swarm-commits.md).
- 2026-11-27: the worker's Task text at
  `swarm:review-3-changes-requested` names, among the entries to answer,
  Daisy's note naming the checks that failed on the approved head (T26);
  the owner's at `swarm:proposal-posted` names the protected paths, the
  list its default prompt says the Task names. Section 7.4. Wording; no
  decision.
- 2026-11-27: the QA trigger counts from the branch's start when the
  first repository's base no longer holds the explored commit (a
  force-push), warned of once a process, where `rev-list` failed the pass
  while the mirror lacked the commit; the QA's Task text asks with each
  failure for a browser test that reproduces it, in the framework the
  repository notes name or else Playwright. Sections 6, 7.4 and 11's
  `apply` stderr; `docs/cli.md`'s. Decision
  [179](swarm/decisions/0179-the-qa-after-a-force-push.md).
- 2026-11-27: a revising architect whose open pull
  request's repository is no longer declared is launched with a warning
  that its head is not cloned, the open-slice sentence saying the head
  is not in `/job/work`; the testing skill's frontmatter is cut from a
  CRLF file and from one whose closing `---` ends the file; a re-plan
  request counts when it follows the architect's word in the thread,
  one in the same second included. Sections 6, 7.3, 7.4 and 11's
  `apply` stderr; `docs/cli.md`'s. Decision
  [180](swarm/decisions/0180-three-reconcile-edges.md).
- 2026-11-27: `swarm close` names each of the issue's
  pull requests it leaves open; every maintainer's verb refuses a
  comment holding a command line, the check `replan` alone made, its
  message now naming the comment; `swarm init`'s readiness warnings
  carry `apply`'s warning of a repository with no check under
  `gates.merge` false. Section 11's maintainer's verbs, `replan` and
  `init`; `docs/cli.md`'s. Decision
  [181](swarm/decisions/0181-the-maintainers-verbs-close-their-gaps.md).
- 2026-11-27: `swarm status`'s `stage time` counts a worker run's
  check from `deps started` when the dependency step ran before it.
  Section 11's Throughput. Decision
  [182](swarm/decisions/0182-the-check-time-counts-the-dependency-step.md).
- 2026-11-27: only a comment holding a command line is left out of
  the count; a body, a review or a line comment holding one is counted.
  The batch prompt's closed issue quotes no command, and `status`'s
  maintainer comments leave command comments out. Sections 6, 7.3 and
  11's Throughput. Decision
  [183](swarm/decisions/0183-a-command-is-a-comments.md).
- 2026-11-27: `swarm connect`'s metrics since the last model or
  prompt change are cut at the first run on a newer Daisy root, its
  rows' `root_sha`, when that is later than the clone's newest commit
  to `swarm.json` or `prompts/` (`--json`'s `root_change`). Section 11's
  connect; `prompts/swarm-connect.md` rule 2; `docs/cli.md`'s. Decision
  [184](swarm/decisions/0184-the-connects-metrics-cut-at-a-newer-root.md).
- 2026-11-27, the maintainer's questions: an
  architect's `STANDS:` off `swarm:plan-1-accepted`, or an architect's
  or owner's `QUESTION:` outside a question run, fails the run, T17
  `failed: <word> off its stage`, the issue blocked, where the text was
  posted as the role's own. Sections 5 (T17), 7.5 and 7.7. Decision
  [185](swarm/decisions/0185-a-word-off-its-stage-fails.md).
- 2026-11-27, wording only: the worked example's product
  is the placeholder `app`, its test variables `APP_TEST_MONGO_URI` and
  `APP_TEST_REDIS_URI` and its product base `daisy-member-app:1`, where
  a live product was named. Sections 3, 7.6, 7.9 and 13. Wording; no
  decision.
- 2026-11-29, the maintainer's request of 2026-11-29 (specified ahead of
  its build): rule 3's merge check is
  keyed on trees, recorded passed without running, and with no member
  slot, when the merge commit's tree is one a merge or main check, or
  the worker run's check of the head, has passed, the journal saying
  so; a head its pair is reviewing is queued after the approved heads,
  so its check runs beside the review, and a failure found then is sent
  back once the pair approves, with no new check. Section 12.1. Decision
  [186](swarm/decisions/0186-the-merge-check-keyed-on-trees.md),
  amending decision [169](swarm/decisions/0169-integration-control.md).
- 2026-11-29: a merge check whose merge commit's tree a merge or main
  check, or the worker run's check of the head, has passed is recorded
  passed without running (`passed`, `already <run>`, `collected`), the
  journal queuing `<n>-merge-<k>: tree <short tree> already passed at
  <run>; merging`; `base` merged so is green with no main check.
  Section 12.1. Decision
  [186](swarm/decisions/0186-the-merge-check-keyed-on-trees.md), As
  built.
- 2026-11-29: a merge check recorded passed by its tree needs no member
  slot and holds no other head of its repository: the queue records
  every such head in a pass, a full `max_members` notwithstanding, the
  first head it cannot record taking the repository's turn. Section
  12.1. Decision
  [186](swarm/decisions/0186-the-merge-check-keyed-on-trees.md), As
  built.
- 2026-11-29: the merge queue takes, after the approved heads, the
  current
  head of an issue at `swarm:review-0-ready` or
  `swarm:review-1-in-progress`, so its merge check runs (or is recorded
  passed by its tree) beside the pair's review and stands at the
  approval on `base` unmoved; a moved head or `base` is checked again. A
  failure found then posts and relabels nothing until a later entry of
  that day. Section 12.1. Decision
  [186](swarm/decisions/0186-the-merge-check-keyed-on-trees.md), As
  built.
- 2026-11-29: a merge check that fails while the pair reviews the head
  is
  recorded `held` and, once the pair approves that head on the same
  `base`, sent back as T32 with its log and no new check, then recorded
  `sent back`. Section 12.1. Decision
  [186](swarm/decisions/0186-the-merge-check-keyed-on-trees.md), As
  built.
- 2026-11-29: a worker run whose check passed posts the commit status
  `swarm/check`, `success`, on the head it pushed (`PostStatus`, a new
  forge call), a refused post a warning; section 12 says whether the
  merge waits for the forge's CI. Sections 7.6, 10 and 12. Decision
  [187](swarm/decisions/0187-the-worker-check-as-a-commit-status.md).
- 2026-11-29: the default worker prompt says Daisy runs the declared
  check
  on the pushed head after the run, so a last full run of it is
  optional, the tests the change touches still run while it builds;
  `swarm prompt build` brings an unedited worker prompt to it. Section
  4, the worker's default. No decision: the contract is unchanged.
- 2026-11-29: a slice whose issue's newest worker run ended in
  `QUESTION:`
  stays an open slice for rule 2 until the issue's next worker run is
  launched, so an overlapping job no longer launches while the asker
  waits for its answer; the asker's relaunch is held by no open slice,
  its kept claim its own. Section 12.1, The overlap. Decision
  [188](swarm/decisions/0188-a-question-keeps-its-jobs-claim.md).
- 2026-11-29: an overlap confined to the repository's top-level `docs/`
  holds nothing; a `Touches:` pattern under `docs/` and a branch file
  under it are left out of rule 2's test. Section 12.1, rule 2 and The
  overlap. Decision
  [189](swarm/decisions/0189-an-overlap-in-docs-holds-nothing.md).
- 2026-11-29: the owner's batch Task text names the title's limit, a
  proposal's `## <title>` 1 to 200 characters, as Daisy reads it
  (7.5). Section 7.4, the owner's batch text. No decision: the limit is
  unchanged.
- 2026-11-29: a batch run that proposes nothing because each `## `
  line's
  title is over 200 characters fails with the reason `title over 200
  characters: <the title's first eight words>…` instead of *proposed
  nothing*, held as before. Sections 7.5 and 7.7. No decision: the
  failure's path is unchanged, only its reason.
- 2026-11-30, specified ahead of its build: rule 2 reads a `Touches:`
  pattern without `/` as meeting another only on a last element both
  may match, never a directory's, and one naming a file at the root of
  `base` as that one path, so a root `Makefile` no longer holds a
  slice under `ui/` or `server/`. Section 12.1, rule 2 and The overlap.
  Decision
  [190](swarm/decisions/0190-a-pattern-without-a-slash-overlaps-on-its-last-element.md).
- 2026-11-30: rule 2's pattern pair test reads a pattern without `/` as
  a
  last element, apart from a directory and meeting a whole path or
  another last element only on a last element both may match, so
  `Makefile` no longer meets a pattern whose last element cannot be
  `Makefile`, nor `*.md` `*.go`. Section 12.1, The overlap. Decision
  [190](swarm/decisions/0190-a-pattern-without-a-slash-overlaps-on-its-last-element.md),
  As built.
- 2026-11-30: rule 2's test reads a slice's root files as their one
  path,
  meeting a branch file only when it is that path and a pattern only
  when it is equal or a pattern without `/` that matches it. Section
  12.1, The overlap. Decision
  [190](swarm/decisions/0190-a-pattern-without-a-slash-overlaps-on-its-last-element.md),
  As built.
- 2026-11-30: rule 2's pass and `status` read a `Touches:` pattern
  without
  `/`, `*`, `?` or `[` as a root file when `base` in the repository's
  mirror holds a file of that name at its root, so a root
  `server_gates_test.go` no longer holds a slice that changes a file of
  that name elsewhere. Section 12.1, The overlap. Decision
  [190](swarm/decisions/0190-a-pattern-without-a-slash-overlaps-on-its-last-element.md),
  As built.
- 2026-11-30: the owner's batch Task text and the architect's plan texts
  write a `Touches:` entry as a directory ending `/`, a file at the
  repository's root by its name, a file name without `/` at any depth
  otherwise, or a path that may hold `*`, as rule 2 now reads them
  (decision
  [190](swarm/decisions/0190-a-pattern-without-a-slash-overlaps-on-its-last-element.md)).
  Section 7.4, the owner's batch text and the integration control (12.1)
  markers. No decision: wording only.
- 2026-12-03, the maintainer's rulings of 2026-12-03 (specified ahead of
  its build): a correction of a job's plan is a
  numbered amendment, the architect's checked text, written to
  `amendments/<a>.md` and applied to `plan.md`, posted on the issue and
  on the open pull request, whose head it reopens; the maintainer asks
  for one with the new verb `swarm amend <n> <text>`, whose
  `Amendment:` request runs the architect in the stage's role's place,
  at `swarm:plan-1-accepted` with a plan or a review stage, and which
  on a blocked issue lifts the block (T34); the architect's answer to a
  question that changes the plan is written `AMENDMENT:` and collected
  as one too. Sections 1, 2, 5 (T34), 6 (The amendment), 7.5, 7.8 and 11 (daisy swarm amend, `replan`'s By stage).
  Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  amending 132, 138, 158 and 159.
- 2026-12-03: the architect's answer to a question that begins
  `AMENDMENT:` is posted as it is, clears `swarm:question` (T29) and is
  collected as a numbered amendment, `amendments/<a>.md` and `plan.md`
  with it last under `## Amendment <a>: architect run <k>, <time>`; no
  `AMENDMENT:` text is a plan. Sections 1, 2, 6 (The amendment), 7.5
  and 7.8. Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: `# Job`'s Plan line counts the amendments `plan.md` holds,
  `# Questions` shows an `AMENDMENT:` answer as it shows `ANSWER:`, and
  the owner's `AMENDMENT:`, or the architect's outside a question run,
  is the failure *off its stage*. Sections 6 (The amendment), 7.5 and
  7.8 (The prompt). Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: a pending amendment request, the maintainer's `Amendment:`
  with no text of the architect's after it, runs the architect in the
  stage's role's place at `swarm:plan-1-accepted` with a plan and at
  the review stages, no in-progress stage written, its result
  recording `amendment`, with its own Task text; `# Direction` and
  `# Questions` leave the request out. Sections 6 (The amendment) and
  7.4. Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: the architect's run on a pending amendment request is
  collected: its text, marked `AMENDMENT:`, written to
  `amendments/<a>.md` and `plan.md` and posted on the issue and the
  open pull request, the stage kept; its `BLOCKED:` is T17 from the
  stage, and its `STANDS:`, `QUESTION:`, `ANSWER:` or `OVERRULED:` is
  the failure *off its stage*. The post reopens no head yet. Sections
  1, 2, 5 (T17), 6 (The amendment), 7.5 and 7.8. Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: the amendment's post on the open pull request reopens its
  head, as the maintainer's comment does, so both reviewers review
  again; an amendment run's `<run>/io/builder.md` re-issues the builder
  plan, replacing `builder.md` and cutting every slice again, its Task
  text asking for one when the amendment changes what a slice builds.
  Sections 5, 6 (The amendment, the rounds, rule 3), 7.3, 7.4, 7.5,
  7.6, 7.8 (The builder plan kept consolidated) and 7.11. Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: `daisy swarm amend <n> [--type <type>] <text...>` posts
  the
  maintainer's amendment request, `Amendment: <text>`, on the issue at
  `swarm:plan-1-accepted` with a plan and at the review stages, and
  refuses where nothing would read it; its command table row,
  `docs/cli.md`, AGENTS.md's reference and the swarm skill. Sections 6
  (The amendment) and 11 (daisy swarm amend, The interventions'
  record). Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: `daisy swarm amend` on a blocked issue lifts the block as
  `unblock` does (T34, joining section 5's table), `Blocked by #<m>`
  posted again, with `--cause` as `unblock`'s; at the round limit's
  second note it lifts the block too, the amendment reopening the head
  for the adversary (the maintainer's ruling of 2026-12-03, reversing
  decision 191's refusal and closing its open question 5); and
  `/swarm amend` is a comment command. Sections 5 (T34), 6 (the role
  rule, The maintainer's word, The comment commands) and 11 (daisy
  swarm amend). Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  amended and As built.
- 2026-12-03: the architect answering a member's question is offered
  `AMENDMENT: <the correction>` for an answer that changes the plan, in
  its Task text, its reminder and its `# Output` block, which also names
  it for the maintainer's amendment request. Sections 6 (The amendment)
  and 7.4. Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: the amendment's reopening of the head is no review round
  (the maintainer's ruling of 2026-12-03): the head reviewed again after
  it stays in its round, so an amendment never brings a pull request to
  `max_rounds`; the maintainer's comment still counts one. Section 6
  (the rounds, The amendment). Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: a head an amendment reopened after its approval merges
  only
  approved again by both reviewers (the maintainer's ruling of
  2026-12-03): the approved head is approved by reviews submitted after
  the newest amendment posted on the pull request, so the merge step
  refuses the amended head (T16) until the pair approves it again; a
  pending request and the maintainer's comment hold no merge. Sections
  6 (The amendment) and 12 (the merge step). Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: an approved head an amendment reopened goes back to review
  by itself (the maintainer's ruling of 2026-12-03): the collection
  that posts the amendment on the open pull request relabels the issue
  from `swarm:review-2-approved` to `swarm:review-0-ready`, a new
  transition, T35, so the pair reviews it again with no block and no
  maintainer's step, where the entry before left it to the merge step's
  refusal (T16) and the maintainer's relabel. Sections 5 (T35), 6 (The
  amendment), 7.5 and 12 (the merge step). Decision
  [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md),
  As built.
- 2026-12-03: the project and the swarm, recorded as
  direction (the maintainer's ruling of 2026-12-03): the issues, docs,
  notes, prompts and rules a project's, the reconciler and its members
  a swarm several projects could share; each field of section 3's
  table placed and three unclean seams named; not built, the split
  following a later roadmap phase. No contract change; section 1
  points to it. Decision
  [192](swarm/decisions/0192-the-project-and-the-swarm.md).
- 2026-12-06, on the maintainer's answers of 2026-12-04 and 2026-12-06:
  a test services
  file whose `x-daisy-env` names a secret's variable (a `keys` `env`,
  `forge.token_env`, `DAISY_MAINTAINER_TOKEN`, the names `repos[].env`
  refuses) is refused, naming the variable and the secret, as a file
  outside the subset is (the member launched without it, the check
  not run), where, since 2026-11-21, the member's declared line was left
  out of the argv. Sections 3 (`repos[].services`) and 7.2. Decision
  [193](swarm/decisions/0193-a-declared-variable-over-an-env-credential-refuses-the-file.md),
  amending decision
  [166](swarm/decisions/0166-the-services-file-protected-and-the-credential-last.md).
- 2026-12-06, the maintainer's rulings of 2026-12-06 on open questions:
  rule 5 names a test the plan names that goes missing from the head,
  from round 2, as a claim the head no longer shows; neither reviewer's
  default has a failing check request changes, Daisy's check already
  gating the head; the adversary's default says Daisy ran the whole
  check only where `# Check` gives its result; rule 2 narrowed: an
  input across an untrusted boundary is realistic when it gives an
  attacker something or corrupts data or behaviour, not whatever its
  content, and the adversary's default follows; section 6 (G0 and The
  QA trigger) says a batch trigger reads nothing when rule 4 refuses
  its launch, in section 11's words (no choice: no decision); the
  capacity note after the maintainer changes a persona's
  model, no fallback naming the old one, names the new model and the
  one the last run ran on, not `again` (a gap filled: no decision).
  Sections 4 (the reviewers' defaults), 6, 7.10 (The note), 7.11
  (rules 2 and 5, the trust boundaries) and 11 (the table of earlier
  defaults). Decision
  [171](swarm/decisions/0171-review-by-risk-with-an-end.md), As built.
- 2026-12-06, the slots gap of the test services' secrets (the
  maintainer's ruling of 2026-12-06, a rule question asked alone): the
  secrets' list also holds, for each
  `keys` provider on `slots`, the variables section 9's table gives its
  CLI's credential (`OPENAI_API_KEY`, `CODEX_API_KEY` for `openai`), so
  `repos[].env` and a test services file's `x-daisy-env` refuse them;
  they hold no value of the swarm's, so `<state>/env` and
  `check-secrets` do not name them. Sections 3 (Secret values,
  `repos[].env`, `repos[].services`) and 7.2. Decision
  [193](swarm/decisions/0193-a-declared-variable-over-an-env-credential-refuses-the-file.md),
  As built.
- 2026-12-14, the platform view (the maintainer's rulings of 2026-12-06,
  a swarm's boundary is the platform, and of 2026-12-14, the flag
  `--global`): `swarm status --global` lists, from anywhere and reading
  this machine alone (no forge, no secret), every `<state>` under
  `$DAISY_LOCAL/swarm`, live while a process holds its lock (read from
  the holder's `/proc/<pid>/fd`, the lock never taken) or else stale,
  with its reservation (`max_members` from the recorded clone's
  `swarm.json`, or unknown and why), its running members, its pause and
  the waits its `<state>` records; the live swarms' reservations against
  every running container; each login slot busy or free. `swarm pause
  --global` and `swarm resume --global` act on every `<state>`, live or
  stale. Decision 192's direction (a swarm shared by projects) is
  superseded; its field placement is kept as hygiene. Sections 1 (Four
  levels), 2 (`<state>/lock`) and 11 (The platform view, `daisy swarm
  status`, `daisy swarm list`, `daisy swarm pause` and `daisy swarm
  resume`). Decision
  [194](swarm/decisions/0194-the-platform-divided-by-max-members.md),
  As built.
- 2026-12-15: the contract separated from its build history. docs/swarm.md
  states what the swarm does, in the present tense: its "As built"
  notes are folded into the sections they amend or, where only history,
  kept under Moved from the contract, below, or left to the decision
  that records them; no section cites a step of a plan. Section 13
  keeps the seams the tests stand on and what the first real run
  established; its record of the build moved to The build's seams,
  below. The decisions name dates and choices in place of plan steps,
  and [docs/swarm/decisions.md](swarm/decisions.md) lists them with
  their status. Where the text disagreed with the code, the text now
  follows the code. No choice changed, so no decision file was added.
- 2026-12-15: section 5's table given a row for every move the code
  makes, so that the one Move every stage write goes through is held to
  it: T32, the merge queue's failed merge check, from the note under
  the table to a row of its own; T17's row naming
  `swarm:review-2-approved`, a merge check failed in the check
  environment; and `lifecycle.Transitions` taking T31's review stages
  to `swarm:proposal-accepted` with no plan, as its row already said.
  The rows describe what the code did; no choice changed, so no
  decision file was added.
- 2026-12-24, the owner's batch stalling the pass (a live swarm's
  report): the recently closed list, step (8)'s pull requests on the
  open issues and `status` read their issues' pull requests at once,
  one listing of each declared repository, through the optional
  `PullsOfer` and `forge.PullsOf`, which falls back to `Pulls(n)` for
  each issue; every other `Pulls(n)` of a pass unchanged. Sections 7.3,
  10 (An optional addition; Gitea) and 11 (A pass, steps 7 and 8;
  `daisy swarm status`). Decision
  [195](swarm/decisions/0195-pull-requests-listed-once-per-read-loop.md),
  amending 173.
- 2026-12-24, a repository declared while `apply` runs (a live swarm's
  report): each pass gives the adapter the repositories `swarm.json`
  declares, through the optional `Declarer`, so a pull request in one
  declared since the start is read and opened without a restart.
  Sections 10 (An optional addition) and 11 (A pass, step 1). Decision
  [195](swarm/decisions/0195-pull-requests-listed-once-per-read-loop.md).
- 2026-12-24, a long pass told (a live swarm's report): the owner's
  batch trigger prints its prompt reads' start and end, with their
  duration and issue count; `<state>/pass` records the running pass's
  start and step, and `status` shows ` — pass busy since <time>:
  <step>` once the pass is older than `interval`. Sections 2 (the
  state files) and 11 (A pass; `daisy swarm apply`, Stdout and Writes;
  `daisy swarm status`). Decision
  [195](swarm/decisions/0195-pull-requests-listed-once-per-read-loop.md).
- 2026-12-24, context measured per run (the maintainer's direction of
  2026-12-14, input per merge doubled: its reporting half, records
  only): a run's `result` records the bytes of its `system.md` and
  `prompt.md` and of each top-level block of the two (`context …`
  lines, written at the launch), and for `codex` its tool calls
  (`calls <n>`, at the end); `swarm metrics --backfill` appends them to
  older runs from their kept files; the scorecard gains By role (input
  a run and per merge, median sizes, median calls, by role and model)
  and `status`'s Throughput a `context` line, each role's newest
  measured run; a run whose launch failed, no member run, is read as
  unmeasured and backfilled with none. No size is held to a limit.
  Sections 2 (`<run>/result`), 7.6 (The input's size) and 11
  (Throughput, `daisy swarm metrics`, The scorecard). Decision
  [196](swarm/decisions/0196-context-measured-per-run.md), As built.
- 2026-12-24, a closed thread read when it changed: the batch prompts'
  closed list reads a closed issue's thread (`Issue(n)`) only when its
  `Updated` or `CommentCount` as `Issues` lists it, or `trusted`,
  changed since the `apply` process last read it; `forge.Issue` gains
  both fields. Sections 7.3, 10 and 11 (A pass, step 7). Decision
  [197](swarm/decisions/0197-a-closed-thread-read-when-it-changed.md).
- 2026-12-24, a dead `apply` told from a busy one: `status` shows ` —
  apply not running (its last pass, since <time>, stopped at <step>)`
  in place of ` — pass busy` when `<state>/pass` is left and no
  `apply` holds the lock, read as `--global` reads it (with a lock
  file, only from the host's process namespace). Sections 2 and
  11 (`daisy swarm status`). Decision
  [197](swarm/decisions/0197-a-closed-thread-read-when-it-changed.md).
- 2026-12-24: xAI's `resource-exhausted` (`The model is currently at
  capacity …`) is a capacity fault naming no reset, no longer
  `failed: exit 1`. Section 9. Decision
  [170](swarm/decisions/0170-capacity.md), As built.
- 2026-12-24, wording only: the reviewers' `# Output` says that a claim
  outside the slice takes a `[checked]` line of its own and that a line
  naming several claims accounts for none, as the check reads it.
  Section 7.4. Decision
  [172](swarm/decisions/0172-an-approval-accounts-for-its-slice.md), As
  built.
- 2026-12-24, wording only: the owner's and the QA's `# Output` name
  the title's limit where they name the `## <title>` line, one line of
  at most 200 characters with the detail in the body, a longer title
  starting no job (7.5). Section 7.4. No decision: the limit and the
  failure's path are unchanged.
- 2026-12-24, the Task through the instructions channel (the measured
  baseline: the `codex` worker re-read its `system.md` about five times
  a run): `codex` is given `system.md`'s text as `developer_instructions`
  (a TOML string) in its managed config file,
  `/etc/codex/managed_config.toml` (which a repository's
  `.codex/config.toml` cannot override),
  `grok` in a rules file, `/job/.grok/rules/system.md`, each written as
  `<run>/instructions/<name>` and mounted read-only, never as a word of
  the argv (which a member listing its processes would read, and its
  `pkill -f` match); each prompt line names `prompt.md` alone; `claude`
  unchanged. A text the CLI would not read as written (not UTF-8; for
  `grok` a NUL or front matter) falls back to the old line, the result
  recording `delivery file`; `system.md` is still written and the record
  reads it. Sections 2 (`<run>/argv`, `<run>/instructions`,
  `<run>/result`), 7.2 (the mounts), 7.3 (The prompt files), 9 (the
  adapter table, `Command`, how each CLI receives the files) and the
  tests' opt-in checks. Decision
  [198](swarm/decisions/0198-the-task-through-the-instructions-channel.md),
  amending section 9's reason for naming both files.
- 2026-12-24, the worker's own check (a live swarm's report: every
  slice ran the whole check at least twice, the worker's run read by no
  gate, the machine's load at 40 to 76 on 16 cores): an optional
  `repos[].worker_check`, one argv as `check` is, which the worker's
  check sentence names in place of `check`; the gates sentence still
  names `check`, and Daisy's check, the merge check and the check of
  `base` run it unchanged. Absent, the worker's `system.md` is byte for
  byte as before. Sections 3 (`repos[].worker_check`, `repos[].check`,
  the error table), 7.4, 7.9 (The declaration), 7.11 (rule 9) and 11
  (the wizard keeps the file's). Decision [199](swarm/decisions/0199-the-workers-own-check.md).
- 2026-12-24, the slice is the run's plan (the measured baseline: the
  job's workspace was 28–32% of the `codex` worker's call context): the
  worker's and the reviewers' slice sentence says their `slice.md` is
  this run's plan and that `builder.md` and `plan.md` are read only by
  section, where the slice or the Task names one, with the commands that
  list and read a section; the architect's builder sentence asks each
  slice's section to quote the Test Plan claims it meets with their
  numbers and to name by its `## ` heading any other section of the plan
  it relies on. No limit or check. Section 7.4 (the slice sentence, the
  builder sentence). With no builder plan the slice
  is called the run's step and the plan's other sections that bear on it
  are read; for an amended plan the sentence sends the member to every
  amendment, which holds over the slice. Decision
  [200](swarm/decisions/0200-the-slice-is-the-runs-plan.md), amending
  [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- 2026-12-24, `claude`'s usage from `modelUsage` (a live report: a
  `claude` run's tokens about a tenth of what its reported cost paid
  for): the adapter adds every model's `modelUsage` counts, which hold
  the whole session, where `usage` holds its last query's alone (a run
  resumed by a background task's notification, a subagent's model, a
  compaction); `usage` read when there is no `modelUsage`; `num_turns`
  still the last query's. Sections 2 (`<run>/result`'s `cost` line)
  and 9 (the adapter table, the input). `daisy swarm metrics --reprice`
  corrects the rows already written. Decision [201](swarm/decisions/0201-claudes-usage-from-modelusage.md).
- 2026-12-24, throughput measured from the records (the roadmap's
  throughput part, its measuring half, records only): the scorecard
  gains Throughput, the window's members from the runs' `started`,
  `exited` and check lines against `max_members` as declared now, the
  time no member ran by its first cause (owner held, held proposals,
  blocked, capacity, other), a recorded pause dropped, lead time in
  four segments by quartile, owner runs per proposal and the owner's
  holds; `status`'s Throughput a `last 24 h` line, the members used
  and the largest cause, and `--json` its `idle_24h`. Nothing new is
  recorded; no figure is held to a threshold. Section 11 (`daisy swarm
  status`, The scorecard). Decision
  [202](swarm/decisions/0202-throughput-measured-from-the-records.md).
- 2026-12-24, slice size beside rounds (the roadmap's slice sizing, its
  measuring half, records only): a merged slice's line names its merge
  commit's lines added and removed against its first parent, By
  configuration each configuration's median over the window's merged
  slices its runs were on, and a Rounds by slice size section reads
  the window's slices in four groups by size, each with its mean
  review rounds and those merged in one round. No size is proposed as
  a limit. Section 11 (The scorecard). Decision
  [202](swarm/decisions/0202-throughput-measured-from-the-records.md).
- 2026-12-24, `resume` releases one hold (the 12-16 case: a resume for
  the owner's hold cleared a capacity mark before its reset): `--owner`,
  `--qa`, `--capacity` and `--main` each remove their one file of
  `<state>`, the pause and the others kept; the bare `resume` unchanged;
  `--global` takes them. Sections 2 (the holds' rows) and 11 (`pause`
  and `resume`). Decision
  [203](swarm/decisions/0203-the-swarm-tells-its-silent-stops.md).
- 2026-12-24, the swarm tells its silent stops (the maintainer's
  direction of 2026-12-14, a live swarm's request of 2026-12-24):
  `daisy swarm health [--global]` reads `<state>` and the declaration,
  with no forge call, and exits 1 on a condition that needs no
  threshold and never clears by itself (no apply holding the lock, read
  in the host's namespace; a run not collected by a pass past its
  collection; an owner hold with no `waits`, a QA hold; a role with no
  model left; a fault's pause); `status` and `connect` show `Health:`;
  `status --global` from a sandbox reads a lock it cannot tell as
  unknown, not stale. Section 11 (`daisy swarm health`, `status`,
  `connect`, The platform view). Decision
  [203](swarm/decisions/0203-the-swarm-tells-its-silent-stops.md),
  amending [194](swarm/decisions/0194-the-platform-divided-by-max-members.md)
  and [197](swarm/decisions/0197-a-closed-thread-read-when-it-changed.md).
- 2026-12-24, stray member containers (the maintainer's request of
  2026-12-15): `apply` warns of a running container of a declared
  member image, any tag, that carries no `daisy.swarm` label, at its
  first pass and when the set changes; `health` reports it, tripping
  nothing until the maintainer rules. A container whose image was
  rebuilt since it started is found by the name `docker inspect` reads,
  so `ReadOnly` lets `inspect` through beside `ps`. Section 11 (A pass,
  step 2; Stderr; `daisy swarm health`). Decision
  [203](swarm/decisions/0203-the-swarm-tells-its-silent-stops.md).
- 2026-12-24, plans and review by class in the scorecard (the roadmap's
  plan and review parts, their measuring half, records only): a Plans
  section reads the window's worker stops by cause, the plan stops by
  first word (`QUESTION:`, `BLOCKED:`) with the wait from each stop (the
  stopped run's end) to its issue's next run by that run's role, and the
  architect's first plans' tokens; a By class section the window's
  merged slices by their issue's class, with their mean review rounds,
  those reaching `max_rounds`, each reviewer's request-changes and the
  review input per merge. Nothing new is recorded; no figure is held to
  a limit. Section 11 (The scorecard). Decision
  [204](swarm/decisions/0204-plans-and-review-by-class-in-the-scorecard.md).
- 2026-12-24, the review work's deferred defects swept (no new rule): an
  adversary's request for changes the architect overruled reads as the
  approval it stands as in a review's `review_effect` and the
  scorecard's approval that stood (section 7.6, section 11); `swarm
  merge` files the last slice's follow-up before the close, a failure
  leaving the issue approved for `merge again`, the merge step unchanged
  pending the maintainer's ruling (section 5, section 12); a
  collection retried after its `CreatePull` writes the `created
  pull` line (section 2); the architect's `# Output` names `OVERRULED:`,
  the round limit's first note reads `The architect judges the last
  round's blocking findings, then overrules them or revises the plan.`
  (a note in the old words still hands the issue on), section 5's
  diagram draws T33 (sections 5, 7.4); decisions 15, 63, 144, 158, 159
  and 168 read their built amendments as history. Decision
  [204](swarm/decisions/0204-plans-and-review-by-class-in-the-scorecard.md).
- 2026-12-24, ledger readings in the scorecard (the roadmap's rules
  ledger, its reading half, records only): By role adds the median
  bytes of the swarm's own text each role's measured runs read (the
  persona, the prompt parts, the repositories' notes, from the runs'
  `context` lines), and a Surface section reads the verbs recorded and
  those that record an intervention with none in the window, the roles
  declared against those built, and the swarm's labels the window's
  issues carry against the eighteen. No figure is held to a threshold
  or warns. Section 11 (The scorecard). Decision
  [205](swarm/decisions/0205-ledger-readings-in-the-scorecard.md).
- 2026-12-24, a collection past an unreadable `result` (a kept defect,
  no new rule): a run whose `result` cannot be read is the pass's error
  as before, and the runs after it are collected in the same pass where
  they had waited behind it. Section 11 (A pass). No decision.
- 2026-12-24, the blocking notes name the way to resume (a kept defect,
  no new rule): a run's failure note, its `BLOCKED:` note, a question
  passed to the maintainer and the pass's blocks (a cut plan, a file
  Daisy cannot use, a merge check that cannot run) end `Comment on
  <thread> to resume, or run `daisy swarm unblock <n> <comment>`.`
  (`Answer … <answer>` for a block or a question), `<thread>` the
  pull request in the review stages and the issue otherwise, where
  they said to remove `swarm:blocked`; a reviewer's `BLOCKED:` note names
  its pull request alone, `unblock`'s comment not reaching a reviewer. A note that offers a relabel
  (the cut plan, the merge check that cannot run) and the blocked gate's
  Decide line name `unblock` first and the comment only with no relabel,
  which may move the block to a stage that reads another thread; the
  Decide line names no comment for a flag set by hand. Sections 5 (the gate note), 6 (The
  question), 7.6, 7.7, 7.8 (Rollout) and 7.9. No decision: the ways a
  block is lifted are decision
  [132](swarm/decisions/0132-the-maintainers-word.md)'s, unchanged.
- 2026-12-24: `claude`'s sibling refusals of the credit, `<model>
  requires usage credits.`, the monthly `spend limit` and a team's
  pooled `group budget` (Claude Code 2.1.358's strings), are capacity
  faults naming no reset, no longer `failed: exit 1`. Sections 7.7 and 9.
  Decision [170](swarm/decisions/0170-capacity.md), As built.

## Moved from the contract, 2026-12-15

On 2026-12-15 docs/swarm.md was separated from its build history: its
"As built" notes, its references to the steps of the plans that built
the swarm and its dates of change left the contract, which now says only
what the swarm does. What those passages recorded that no decision
already holds is kept here, grouped by the section it came from, each
line dated by the change it describes. The rest is in the decisions the
contract cites.

### The header

- 2026-11-04: in the hand run of the five roles, `<owner>` and `<login>` coincided, in a user's namespace on Gitea, which revision 4 no longer allows (section 3, `forge.repo`).
- 2026-11-06: the maintainer reads the sections each code step's hand-back cites, in place of a reading of the whole document before the first code step.
- 2026-12-15: a row marked *to confirm* with a build step named the step that would check it against the real tool; with the steps gone from the contract, the mark reads *to confirm*.

### Section 2

- 2026-11-20: `<run>/io/branches.md` is written before the launch of a worker's, a reviewer's or the architect's run, and the run's folder `<run>/job/` gains its `memory` mount point for the job's workspace; section 2; decision [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- 2026-11-20 to 2026-11-21: a reviewer's run records its test services lines (`services adversary …`, `services sympathetic …`) in `<run>/result`, and a classified check failure records `check rerun: <reason>` and keeps its first output as `<run>/check-1.out` (`deps-1.out`); section 2; decisions [160](swarm/decisions/0160-one-declared-check-environment.md), [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md).
- 2026-11-21: a worker's `<run>/result` gains its `unpushed <sha>` line when it starts from kept commits not yet on the slice's branch; section 2; decision [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md).
- 2026-11-21 to 2026-11-26: `<state>/capacity`, `<run>/io/stdout` and `<run>/io/stderr` (copied to `<run>/stdout`, `<run>/stderr`), `<run>/step/`, `<run>/io/deadline` and the result's `deadline`/`warned` lines are written; `notified` takes a `<state>/capacity` line; sections 2, 7.10; decision [170](swarm/decisions/0170-capacity.md).
- 2026-11-25: an owner's batch run whose prompt holds follow-ups records `follow-ups #<f> …` in `<run>/result`; section 2; decision [174](swarm/decisions/0174-the-follow-up-title.md).
- 2026-11-26 to 2026-11-27: the merge check `<n>-merge-<k>` and the main check `0-main-<k>` runs, `<state>/main-unchecked` and the owner's `io/main/<name>-<short sha>.log` are written; `notified` takes `ci differs <name>` from 2026-11-20; sections 2, 12.1.
- 2026-12-03: the job's workspace gains `amendments/<a>.md`; sections 1, 2; decision [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md).

- 2026-11-07: the first real run (the build's seams, its last row) was the planned check, on a real run, of where the swarm writes (section 2).

### Section 3

- 2026-11-20: `repos[].services` refuses `.`, the repository's root; section 3.
- 2026-11-21: `repos[].services` must be one line without a NUL and without a space at either end, and the test services file is protected by default; section 3; decision [166](swarm/decisions/0166-the-services-file-protected-and-the-credential-last.md).
- 2026-11-20 to 2026-11-21: the test services file's YAML subset reads `ulimits`, block scalars and mappings as list items, and the file is given to a reviewer's run; section 3; decision [160](swarm/decisions/0160-one-declared-check-environment.md).
- 2026-12-06: the credential variables of a `keys` `slots` provider's CLI are refused in `repos[].env` and `x-daisy-env`, as a secret's are; section 3; decision [193](swarm/decisions/0193-a-declared-variable-over-an-env-credential-refuses-the-file.md).

### Section 4

- 2026-11-22: the default architect prompt's third bullet names each test's probe and its fourth the slice's unsupported setups (7.11, rules 3 and 4); section 4; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-11-27: the default architect prompt's documentation bullet names the documents in the slice's item under `## Steps` and in the Test Plan claims it meets, where it named "each slice's acceptance claims", since the architect's Task text puts the claims in the plan-wide `## Test Plan` (7.4); section 4.
- 2026-11-22: the default worker prompt's first bullet applies the plan's probes and names Daisy's gates, and its fifth answers a finding that does not block (7.11, rules 1, 3 and 9); section 4; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-11-29: at the maintainer's request, the default worker prompt's first bullet asks for the tests the change touches while the worker builds and says that Daisy runs the declared check on the pushed head after the run (7.6, step 4), so a last full run is optional, where it said "Run the repository's own checks before you finish."; section 4.
- 2026-11-22: the default adversary prompt's first bullet runs only what the check cannot show, the third checks the plan's probes and leaves a probe of its own non-blocking, the fourth reads "realistic" from the trust boundaries, and the last points to the Task's list and ends the review once its scope is checked (7.11, rules 1 to 5, and the token rules the maintainer ruled in on 2026-11-22); `swarm init`'s repository-notes seed gains `## Trust boundaries`; section 4; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-12-06: by the maintainer's rulings, the default adversary prompt's first bullet says Daisy ran the whole check only where `# Check` gives its result, the fourth reads an untrusted input as realistic only when it gives an attacker something or corrupts data or behaviour, and the bullet that had a failing check request changes is gone (Daisy's check already gates the head, and a failing check blocks only when a test the plan names fails); section 4; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-11-22: the default sympathetic prompt's fourth bullet reads the tests against the plan's probes and leaves running them to the adversary, and its sixth points to the Task's list (7.11, rules 1 to 5); section 4; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-11-23: by the maintainer's ruling, the sympathetic prompt's Task-list bullet holds a slice that changes only documentation to the statements it added or changed; section 4; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-12-06: the sympathetic prompt's bullet that had a failing check request changes is gone, as the adversary's is, so the Task's list is its fifth bullet; section 4; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).

### Section 5

- 2026-11-17: the pull request carries its issue's stage label, copied by each pass of `apply`, at the maintainer's instruction; section 5.
- 2026-11-22: `swarm:follow-up`, the seventh flag and eighteenth label, added; before it there were six flags and seventeen labels; sections 5, 7.11; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-11-22: `swarm unblock` posts each `Blocked by #<m>` again while its #m is open, so a blocker's hold stands whether it was placed before the unblock or after it; section 5.
- 2026-11-26: integration control's rules 1, 2 and 5 built: the hold on an open dependency or a `Blocked by #<m>` (several holding at once), the overlap hold on a worker's first build, the triage and plan gates' `- Depends:` and `- Touches:` bullets, and the owner's `Depends:` line in place of holding its batch; on 2026-11-26 and 2026-11-27 rule 3, the merge queue and its T32; on 2026-11-27 rule 4, the red main (no worker on a red `base` but the fix's, the red `base` releasing `owner-held`) and the merge gate's `- Merge check:` bullet; sections 5, 6, 12.1; decision [169](swarm/decisions/0169-integration-control.md).
- 2026-11-21: capacity's fallback built: notify tells each `<state>/capacity` line, the capacity note is posted, and rule 4 asks for a credential whose model `<state>/capacity` does not name; on 2026-11-26 the slot lists and the token budgets (7.10, rules 3 and 4) joined rule 4; sections 5, 6; decision [170](swarm/decisions/0170-capacity.md).
- 2026-11-26: T33 added, the architect's `OVERRULED:` at the round limit's first time; sections 5, 7.11; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-12-03: the amendment specified and built the same day (T34, T35, T17's and T29's widening); before T35, an amendment posted on an approved head was left to the merge step's refusal (T16) and the maintainer's relabel; sections 5, 6; decision [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md).

### Section 6

- 2026-11-22: the reviewers' Task text names a fixed list of what blocks in a round (7.11, rule 1), and from round 2 only an open earlier finding, a fault the revision introduced or a claim the head fails blocks (7.11, rule 5); sections 6, 7.11; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-12-03: the amendment built a part at a time on one day: the plan-changing answer collected as an amendment and offered by the architect's Task text; its reads (`# Job`'s count, `# Questions`, the owner's `AMENDMENT:` off its stage); the pending request's launch and its absence from `# Direction` and `# Questions`; the request's amendment collected and posted on the issue and the open pull request; the post reopening the head and the builder plan's re-issue; `daisy swarm amend` and `/swarm amend`; then the reopening counting no round, holding the merge of a head it reopened, and finally sending an approved head back to review (T35) in its place; sections 5, 6, 11; decision [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md).

### Sections 7.1 to 7.3

- 2026-11-04: the first manual run of the five roles confirmed `--user` for a uid the image's passwd holds (uid 1000, the image's `node`; `HOME` `/home/member`; both CLIs ran and workers committed); a uid the passwd lacks was left to confirm, and the smoke before the first real run settled it; sections 7.2, 13.
- 2026-11-04: the first manual run of the five roles confirmed an `env` credential piped on stdin, never on an argv, for every `claude` run (`CLAUDE_CODE_OAUTH_TOKEN`); it audited neither `docker inspect` nor `ps` during a run, so whether Docker keeps the value only for the container's life was left to confirm; section 7.2.
- 2026-11-04: the first manual run's round-1 reviewers, whose clones had no local `<base>` branch, diffed against the parent commit; since then each clone gets a local `<base>` before any container sees it; section 7.1.
- 2026-11-04: the first product image was built by hand over a base that predated the entrypoint, and was to be rebuilt over revision 3's base before the build's smoke test (2026-11-09); section 7.2.
- 2026-11-10: git's own `upload-pack` was tested serving a reference's fetch by commit under protocol version 2; whether each forge does over SSH and HTTPS stays to confirm; section 7.1.
- 2026-11-14: adding `deps` left the check's argv, for a repository without `deps`, byte for byte as before; section 7.2; decision [122](swarm/decisions/0122-a-dependency-step-and-the-swarms-cache.md).
- 2026-11-15: adding test services left the check's argv, for a head without the services file, byte for byte as before; section 7.2; decision [134](swarm/decisions/0134-a-products-test-services-beside-its-check.md).
- 2026-11-20: `# Job` took the place of the prompt's `# Plan` section, and the copies of cut texts to `/job/io/outputs/` that decision 148 made were retired, every member text now read from the job's workspace `texts/`; section 7.3; decisions [148](swarm/decisions/0148-a-text-cut-on-the-forge-reaches-the-member-whole.md) and [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md).
- 2026-11-27: the comment quoted under a closed issue in the batch prompt excludes command comments; before, a command could be quoted; section 7.3.
- 2026-11-22: before the detached launch, a member ran under `docker run --rm` attached, its command `sh -c '"$@"; s=$?; echo "$s" >/job/io/exit; exit "$s"' sh`, the streams not written to `/job/io/stdout` and `/job/io/stderr`; section 7.2; decision [170](swarm/decisions/0170-capacity.md).

### Section 7.4

- 2026-11-21: before the delta review, a reviewer's text in round r > 1 kept the round-1 row text and the round added `This is round <r>. First say, for each blocking finding of your review of <previous head>, whether it is resolved, or answered with a reason you accept; raise new blocking findings only on code changed since <previous head> in the files the pull request changes ("git diff --name-only -z <base>...HEAD | xargs -0 -r git diff <previous head>..HEAD --"): what a merge of <base> brought in is not this pull request's change.`; sections 7.4; decision [168](swarm/decisions/0168-a-delta-review.md).
- 2026-11-22: the convergence sentence replaced the delta review row's last sentence, `Raise a new blocking finding only on code changed since <previous head>; a finding on code unchanged since then is non-blocking.`; sections 7.4, 7.11; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).
- 2026-11-21: before the output contract moved to `# Output`, the reviewers' rows ended with the verdict sentence `The first line of your output must be exactly "VERDICT: approve" or "VERDICT: request-changes"; then the review, each finding a line beginning "[blocking]" or "[non-blocking]" with its file and line. Request changes only when a finding is blocking; approve otherwise.`, and the question rows asked for `ANSWER:` and `QUESTION:` "as the first line" in their text, at the end of a system prompt of some 28,000 characters; section 7.4; decision [167](swarm/decisions/0167-the-system-prompt-stable-blocks-first.md).

### Section 7.5

- 2026-11-19: the swarm's baseline of that day counted its one round-limit block (a review that does not converge) apart from the nine cause words; sections 7.5.

### Section 7.6

- 2026-11-17: the first check preparation of the manual run of the five roles showed that a clone copies only `refs/heads/*`, so the check's clone fetches the run's ref by name; sections 7.6.
- 2026-11-19: a `swarm-run` metrics row's `when` became the run's end, as a backfill dates it; before, it was the collection's time; sections 7.6.
- 2026-11-21: a reviewer's `review_effect` counts the next posted review of its role on the same pull request whatever its round; before, only a review in the next round counted; sections 7.6.

### Section 7.7

- 2026-11-17: the manual run of the five roles met no provider authentication or quota error, so the fields and messages `Report.Fault` reads for that row were left to confirm; sections 7.7.
- 2026-11-20: once the members' paths moved into the run's folder, no mount point is in a clone, so a product's tree can no longer refuse one at the clone; sections 7.7.

### Section 7.8

- 2026-11-19: the job's workspace specified (decision 158), with its run's folder and its builder plan as revised later that day (decision 159); its build went in steps that each kept the thread path working, each run given its thread so far (7.3), until the last switched the members over, so that no member read from two memories half built; sections 7.8; decision [158](swarm/decisions/0158-the-jobs-workspace-is-the-memory.md).
- 2026-11-19: built first: `texts/`; `plan.md`, `builder.md` and each slice's `slice.md` with the builder plan (the architect's texts that ask for a plan ask for it, 7.4, and its collection reads, checks and writes it); each slice's `kept`, `rounds/` and `checks/` (the secret check reading a failed check's whole output), each written at collection and at first read by nothing; and the Rollout's replay, its `built` marker, the block of a plan taken cut and `swarm merge`'s refusal; sections 7.8.
- 2026-11-20: built next: the block of a job whose file Daisy cannot use; the run's folder, with the persona prompts' defaults and the `swarm` skill moved to it; the mount at `/job/memory` and `branches.md`; the start, each worker run's clone started as The start says, `slices/<s>/kept` read at its launch; Daisy's own reads, `plan.md` and `texts/` read past a text's first lines, with the plan built in memory for `status` and `swarm merge`; the prompt's pointers (`# Job`, `# Repository`'s workspace line, the accepted plan's pointer in `# Thread`, the worker's reports and the latest round's reviews left to the workspace, `# Direction` from the plan's newest basis, the Task texts' slice sentence); and the prompt's reads, every member text a prompt shows (a review's `[blocking]` lines and their count among them) read from `texts/`, decision 148's copies in `/job/io/outputs/` and its Task sentence retired; sections 7.8; decisions [148](swarm/decisions/0148-a-text-cut-on-the-forge-reaches-the-member-whole.md), [149](swarm/decisions/0149-daisy-reads-a-text-it-cut-whole.md).
- 2026-11-20: before the run's folder, a member's paths were under `/work`: the run's io `/work/.swarm`, the notes `/work/.notes`, the resources `/work/.resources`, and a clone `/work` or `/work/<name>`; Daisy's own texts, the Task texts, the prompt's lines and the provider's argv moved to `/job` with the mounts, and the persona prompts' defaults and the `swarm` skill just after; sections 7.8; decision [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- undated: a worker's `make check test` was broken by the resources mounted in its clone, a case for mounting nothing in a checkout; sections 7.8; decision [159](swarm/decisions/0159-one-folder-per-run-and-the-builder-plan.md).
- 2026-11-21: the check's and the dependency step's clone moved from `/work`, with nothing beside it, to `/job/work/<name>`, the path a member's checkout has (until then they kept `/work` after the members moved to `/job` on 2026-11-20); nothing else of their argv changed; sections 7.8, 7.9.
- 2026-11-21: a classified check failure run again writes the rerun's output alone to `checks/<sha>.log`, and none for a run that failed *check environment*; sections 7.8, 7.9.
- 2026-11-22: a follow-up's non-blocking findings are read from `texts/`; sections 7.8, 7.11.
- 2026-11-23: the Test Plan's claims an approval accounts for are read from `plan.md`; sections 7.5, 7.8.
- 2026-11-26 to 2026-11-27: `checks/<sha>.log` is also written for a merge check that failed and for a main check that failed (in the breaking job's workspace when it is open); sections 7.8, 12.1.
- 2026-12-03: `amendments/` built, the plan-changing answer's amendment first and then the pending request's; `plan.md` applies them; `# Job`'s Plan line gained `[, <a> amendments]` and the builder plan's run became the run that last re-issued it; the builder-plan slot read for the architect's run on a pending request, its slices cut from `plan.md` before its first amendment; sections 6, 7.8; decision [191](swarm/decisions/0191-a-plans-correction-is-a-numbered-amendment.md).
- undated: a read of a failed CI job's log in `checks/<sha>.log` was left to a later build of the forge seam (section 10), the forge not serving the log to the member; sections 7.8, 10.

### Section 7.9

- 2026-11-20: the check environment built in parts: `repos[].env` for the worker's run, the dependency step and the check; `repos[].dockerfile`, declared, kept by `init` and protected by default; the test services file's `ulimits` and its YAML's literal and folded block scalars (a workflow's `run: |` among them); a mapping as a list item in the YAML subset (a workflow's `steps`, `services` and `strategy.matrix.include`); the test services and `repos[].env` beside a reviewer; the comparison with CI as a function of what it reads, then its lines told by `apply`, `status`, notify and `init`; the classification as a function of what it reads, and the head's Go facts read from the mirror; sections 7.9; decisions [160](swarm/decisions/0160-one-declared-check-environment.md), [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md), [162](swarm/decisions/0162-ci-builds-the-declared-image.md).
- 2026-11-21: the classification called by the collection, with the one rerun and the environment failure; a kept start pushed without new commits (the result's `unpushed <sha>` line; a run launched earlier records none); the check's and the dependency step's clone at `/job/work/<name>`; and the test services file protected by default, no declared variable over a member's credential, the refused paths' NUL, `.git` and edge spaces, and the dependency step's failure classified by a signature whatever the head; sections 7.9; decisions [161](swarm/decisions/0161-a-check-failure-classified-before-anyone-sees-it.md), [166](swarm/decisions/0166-the-services-file-protected-and-the-credential-last.md).
- 2026-11-21: CI's two runtime facts confirmed on the Gitea runner by the reference form's first run: with `force_pull` on, a step's `docker build` from a base only the host holds succeeds, and a job container's `$HOSTNAME` is its short id, through which the check reaches the job's services; sections 7.9; decision [162](swarm/decisions/0162-ci-builds-the-declared-image.md).
- 2026-11-26 to 2026-11-27: the merge check and the main check run in the declared check environment, on the same paths, with the classification and its one rerun; sections 7.9, 12.1.

### Section 7.10

- 2026-12-06: the capacity note for a run back on the persona whose issue's newest run ran on an entry the role's chain no longer names (the persona's model changed with no fallback naming the old one) reads `... runs on <provider> <model> (<effort>); its last run here ran on ...`; before, it said `again`, naming a model the role had not run on there; sections 7.10; decision [170](swarm/decisions/0170-capacity.md).

### Section 8

- 2026-11-06: a smoke test found that on Gitea a team member with Write may not create the organization's labels (its create answered `403`), so `init`'s `EnsureLabels` names the missing labels for an owner to make once; sections 8.

### Section 9

- 2026-11-08: a smoke test was set to confirm `grok`'s `--reasoning-effort` for the persona's model, the result's fields and that the reviewer writes `out.md`; the first `xai` run instead refused `--add-dir` before any work, and those three stay to confirm; sections 9; decision [87](swarm/decisions/0087-grok-sees-only-its-working-folder.md).

### Section 10

- 2026-11-06: the forge seam's first build: the `gitea` adapter and `forge.Fake` gained what `swarm init` calls (`Login`, `EnsureLabels`), then every other method but the milestones and `Approve`, with the label id map and `forge.NewFake`, `AddLabels` and the Fake's other helpers; the `429`/`5xx` retries over `Ops.After` came with the runner's seam the same day; `Board` and the GitHub adapter were left for a run that needs them; sections 10; decisions [53](swarm/decisions/0053-the-forge-seam-as-first-built.md), [60](swarm/decisions/0060-the-forge-seam-completed-and-status.md), [61](swarm/decisions/0061-the-provider-and-runner-seams-and-apply-as-first-built.md).
- 2026-11-06: the pairs of `EnsureLabels`, `Login`, `Issues` and `Pulls`, then of the other issue, comment, label, pull request, review and merge calls, were recorded from Gitea's Swagger 29.0.0+dev; an instance smoke the same day saw the `labels` filter answer `200` (not that it filters), a Write member's organization-label create answered `403`, and the swarm account's formal approval of its own pull request refused with `422`; sections 10, 8, 13.
- 2026-11-07: the milestones (`Milestones`, `EnsureMilestone`, `SetMilestone`) joined the adapter and the Fake, recorded from the Swagger of 29.0.0+dev-160, and `Approve` with `As(account)` and `Events(at)` on the Fake; the label rename's pair (`orgEditLabel`) was recorded the same day; the question whether `issueAddLabel`/`issueRemoveLabel` relabel a closed issue dates from this day's build; sections 10; decision [66](swarm/decisions/0066-forge-milestones-mirror-the-briefs.md).
- 2026-11-09: the Fake's `Merge` began checking mergeability before the head, in Gitea's handler's order, and an empty-bodied refusal (`405`, `404`) began reading the status text for its error; sections 10.
- 2026-11-09: the GitHub pairs' confirmation against GitHub's REST reference, once scheduled for this day's build, waits for the GitHub adapter's build; the GitHub adapter had been among the swarm's first build's non-goals; sections 10.
- 2026-11-10: the repository calls (`Repository`, `CreateRepository`, `AddCollaborator`) joined the adapter and the Fake, with `SetSSHURL`, `AddRepository`, `RefuseRepository` and `Held`, recorded from the Swagger of 29.0.0+dev-160; sections 10, 11; decision [109](swarm/decisions/0109-init-creates-and-seeds-the-swarm-repository.md).
- 2026-11-14: `Status` and `RequiresChecks` joined the adapter and the Fake, and `EditIssue` with `Pull.URL`, their pairs recorded from the Swagger of 29.0.0+dev-160 read that day; sections 10, 12; decisions [121](swarm/decisions/0121-a-merge-reads-the-heads-checks-first.md), [126](swarm/decisions/0126-the-pull-requests-on-the-issue.md).
- 2026-11-16: the Fake gained `Clone(o)`, for the lifecycle's explorer; sections 10, 13; decision [146](swarm/decisions/0146-the-lifecycle-is-explored.md).
- 2026-11-17: `Attach` joined the adapter and the Fake (with `RefuseAttachments` and `Attachments`), its pair recorded from the Swagger of 29.0.0+dev-160-g55186ca39b; the same day the swarm ran comment-type reviews on Gitea and read every verdict from the body; sections 10; decision [147](swarm/decisions/0147-screenshots-reach-the-pull-request-and-the-reviewers.md).
- 2026-11-22: `Issues(state, "")`, an empty label, began listing every issue in the state, for the scorecard's read of the maintainer's `Defect in:` issues (Gitea adapter and Fake); sections 10, 7.11.
- 2026-11-25: `EditTitle` joined the adapter and the Fake, with the Fake's `retitled` event; sections 10, 7.11; decision [174](swarm/decisions/0174-the-follow-up-title.md).
- 2026-11-27: `RequiresChecks` began returning the required contexts (Gitea's `status_check_contexts`, only when `enable_status_check` is on), read for every head the merge step or `swarm merge` is about to merge once no context has failed or is pending; before, it answered only whether checks were required, read only when no check had reported on the head; sections 10, 12.1.
- 2026-11-27: the acceptance cases `tests/cases/93-swarm-init-fake-forge.sh` and `tests/cases/94-swarm-status-fake-forge.sh`, with `fixture_fake_forge`, began driving the binary over the fake forge's file; sections 10; decision [177](swarm/decisions/0177-the-fake-forges-file.md).

### Section 11

- 2026-11-06: `init`, `status` and `apply --once` built; section 11.
- 2026-11-07: `apply`'s loop with pause and resume, `status`'s correction counts, the maintainer's six verbs (`triage`, `accept`, `approve`, `merge`, `unblock`, `close`), `swarm block` and the issue's `pause` and `resume` built; section 11.
- 2026-11-08: `swarm class` built; section 11.
- 2026-11-12: `prompt build` built; section 11, daisy swarm prompt build; decision [117](swarm/decisions/0117-swarm-prompt-build-reseeds-the-prompts-from-the-defaults.md).
- 2026-11-14: `swarm metrics` built; section 11, daisy swarm metrics.
- 2026-11-15: `swarm list`, `swarm journal`, `swarm restart` and `swarm replan` built; section 11.
- 2026-11-16: `swarm connect` built; section 11.
- 2026-11-19: `swarm intervene` built; section 11, The interventions' record.
- 2026-12-03: `swarm amend` built; section 11.
- 2026-11-06: `init --defaults` run twice was first shown idempotent on its Fakes and on the instance, where the fourth run reported `Unchanged`, five `Kept` and `8 present (0 created)` (before the terminal labels and the stage renames); the repository-creating `init` of 2026-11-10 was shown idempotent on its Fakes; section 11, init.
- 2026-11-10: `init` in a clone first fetched every mirror after the files; the same day the declared repositories' mirrors moved before the files, the swarm repository's after them, and `repos/<name>.md` was seeded; section 11, init; decision [106](swarm/decisions/0106-product-repositories-by-forge-name-as-built.md).
- 2026-11-10: `init` takes `--api <url>` and reads `$GITEA_API_URL` or `$GITHUB_API_URL` for question 3's default; section 11, init.
- 2026-11-12: `init` writes `<state>/home`; a swarm set up before then has none until the maintainer writes it; section 11, init.
- 2026-11-15: `swarm:question` added to the labels `apply` ensures at its start; section 11, apply.
- 2026-11-22: `swarm:follow-up` added to the labels `apply` ensures at its start; the owner's batch prompt and step (8) read the follow-ups; section 11, apply.
- 2026-11-22: before the detached launch, a stop's SIGTERM reached `apply` alone while its members' `docker run` clients ran on, the loop launching nothing more and draining (collecting its running members and checks as they exited, exit 0), a second signal exiting at once with 130, and the unit's `TimeoutStopSec` bounding that drain, a member launched just before the stop outlasting it by `docker stop`'s 30 seconds' grace; the restart waited for a pass with no member running, printing `Restart pending (<why>): waiting for a pass with no member running` and `Restart (<why>): no member running; re-executing <daisy> swarm apply`; a run another `apply` started lost its cost and a provider's fault; sections 7.10, 11; decision [170](swarm/decisions/0170-capacity.md).
- 2026-11-06: `status` under `ReadOnly` lets through `GET` and `HEAD` requests and `docker ps`; on 2026-11-10 git's reading commands on a mirror (`ls-tree`, `cat-file`, `hash-object` without `-w`); on 2026-11-14 `for-each-ref`; section 11, status; decision [31](swarm/decisions/0031-status-runs-under-a-widened-readonly.md).
- 2026-11-26: `status` shows `Held:`'s dependencies and overlaps, and the `Capacity:` block; on 2026-11-26 each `by_label` entry; on 2026-11-27 the `Queue <name>:` lines and `main red` and `main unchecked` in Waiting for you; section 11, status.
- 2026-11-19: the backfill supersedes an earlier review's row whose effect a backfilled review decides (an unknown effect superseding nothing), and the reprice moves a row's `<c> cached input` note into `tokens_cached`; section 11, daisy swarm metrics.
- 2026-11-21: the reprice fills `config_hash` from a run's kept `system.md`; section 11, The reprice.
- 2026-11-19: `swarm metrics --scorecard` built; on 2026-11-21 its By configuration lines, with the config hash; on 2026-11-23 the escapes, the follow-up items and the blocking findings by kind (The balance); section 11, The scorecard.

- 2026-11-09: a reconciler note on an issue moved during its run stopped blocking it (before, it blocked like any other note); sections 7.6, 11 (The maintainer's verbs, `unblock`).
- 2026-11-20: `unblock`'s comment and the maintainer's word that lifts a block may carry the line `Start: base`; `swarm unblock <n> --start base` writes it for the maintainer (the maintainer's ruling of 2026-11-20); `swarm merge` counts the slices from the job's `plan.md` and, since 2026-11-19, refuses a job whose plan is cut on the forge with its `out.md` gone; sections 7.8, 11.
- 2026-11-20: `swarm intervene` takes `--issue <n>`, the issue the act was on, not looked up on the forge; section 11 (daisy swarm intervene); decision [155](swarm/decisions/0155-interventions-recorded.md).
- 2026-11-21: the bare `swarm resume` removes `<state>/capacity`, printing `Capacity released: every model is tried again at the next pass`; sections 7.10, 11 (pause and resume); decision [170](swarm/decisions/0170-capacity.md).
- 2026-11-22: `unblock` posts `Blocked by #<m>` again after its comment when the comment would end an open hold, each of the two posted once however often the verb is run; the verbs' stdout names the thread a comment is on (`commented on the issue` or `on pull <name>#<m>`); section 11 (The maintainer's verbs).
- 2026-11-27: the bare `swarm resume` removes `<state>/main-unchecked`, printing `Main checks released: each unchecked base is checked again at the next pass`; sections 11 (pause and resume), 12.1; decision [169](swarm/decisions/0169-integration-control.md).
- 2026-11-22: before the detached launch, `swarm restart` printed `Restart requested (<state>/restart): the running apply re-executes itself at its first pass with no member running`; section 11; decision [170](swarm/decisions/0170-capacity.md).

### Section 12

- undated: the forge's `422` refusing the swarm's approval of its own pull request was first met in an early smoke run, which is why every swarm review expects the comment-type fallback; sections 10, 12.
- 2026-11-14: every note about a pull request links it in its first line (`[<owner>/<name>#<m>](<url>)`); a direction posted before then names `<owner>/<name>#<m>` unlinked, and both forms tell the second time; section 12 (The direction, The pull request is linked).
- 2026-11-22: when the merge step, `swarm merge` or a pass's listing finds a swarm pull request merged that the issue's pulls block does not yet show merged, it files the follow-up of the reviews' non-blocking findings first; sections 7.11, 12; decision [171](swarm/decisions/0171-review-by-risk-with-an-end.md).

## The build's seams (formerly section 13), 2026-11-02 to 2026-11-10

Until 2026-12-15 section 13 of docs/swarm.md held, beside the seams the
tests stand on, the record of the build that tested at them, kept
here. The first table was written when the swarm was specified, on
2026-11-02: it planned the build in four parts (`init` and `status`,
the first launch, the lifecycle, and the real run), each row naming
what its seam pins; the build (2026-11-06 to 2026-11-10) took its own
order, `swarm init` first, and amended a row where it added a case, a
date inside a row being the day the case was added. The real run's row
is history: it ran on 2026-11-07, and what it established is section
13's Established by the first real run. Some rows record what was
planned and not built: the `github` adapter's pairs, the board, and the
budget's pause. Then come what the hand run of the five roles left
unestablished, each build change's note of the tests that pin it and
what it left to its smoke, and the seams of revision 6 (2026-11-10).

Each part tested at these seams first, against the Fakes, and only then
wrote the code. `ops.Fake` stands in for the network (`HTTPFn`),
processes, the clock and the prompt; `forge.Fake` and `runner.Fake`
stand in for the forge and Docker. What the parts built against:
**the stage labels**, with the flags and the terminals beside them
(section 5; fewer stages and flags before 2026-11-07 and 2026-11-08);
**the transitions** of section 5's table, of which T1–T2, T3–T4, T5–T6
and T13–T14 are gated pairs, T11's target follows G2, T14–T16 are the
merge step's, T20–T21 the launch's and T23–T24 step 8's, for a routine
job, T25 and T26 the merge step's or `swarm merge`'s, and T27 the
collection of the architect the rulings launch (from 2026-11-14);
**the trigger rule's table** of section 6 (its rows: `proposal-posted`,
`proposal-accepted`, `plan-0-posted` and `plan-1-accepted` read the
issue thread, the two review stages and `review-3-changes-requested`
the current pull request's, and `plan-2-in-progress` and
`review-2-approved` run nobody), with rule 1's holds and the batch
trigger's two pacing conditions; and **the `Adapter` methods** (section
10), all built but `Board`, which joins the interface when the board
is built.

| Planned for | Seam | Tested against | What it pins |
|---|---|---|---|
| `init` and `status` | `declare`: `swarm.json` validation | real temp workspaces | every row of section 3's error table, one case each, the message byte for byte (`gates`, `budget`, `repos` and each repository's `check` and `protected`, `trusted` and `forge.board` included, and from 2026-11-06 a model not named, `co_author` and `forge.commit_email`; from 2026-11-26 the retired `co_author` in place of its value's check) |
| `init` and `status` | `declare`: the wizard | a scripted `Ops.Prompt` | `--defaults` takes every default (two repositories under `<ws>` give two `repos` entries, each with the default image; without `--defaults`, question 27 is asked once per repository); each override is honoured; a refused answer asks again; EOF cancels and writes nothing; `trusted` written as question 33's logins then `Login()`'s, question 33's default without the swarm's login, and an answer naming it asked again; no `-` for a model; no co-author asked (from 2026-11-26; before it, its default following the model, `-` its none); question 34's default the account's email |
| `init` and `status` | `forge`: `gitea` and `github` | `ops.Fake` `HTTPFn` with one recorded request and response per method | (the first build, on 2026-11-06, built `gitea`'s `EnsureLabels`, `Login`, `Issues` and `Pulls` with these tests, and a second that day the rest, the label id map with its repository-label shadowing among them, since `CreateIssue` and `Relabel` are its only readers; the retries wait for `Ops.After`) section 10's tables for every method (`Board`'s with the board): method, endpoint, body; pagination; `Review`'s formal event and its comment-type fallback on a `422`; `Board`'s project and column lookup, a missing column created, the move by the issue's `id` and the add when it is not on the board, GitHub's refusal; `EnsureLabels` idempotent, on the organization's labels (Gitea) or each repository's (GitHub), a refused organization create (`403`) failing with the missing names byte for byte and creating nothing more, and a `404` on the organization's labels failing as not an organization; `Pulls` one list per declared repository, each `Refs` form, `merge_commit_sha`; `Relabel` on a pull request, with `remove` `""`, never touching another label, and taking a repository label that shadows an organization label of its name (the id map, `CreateIssue`'s too); `Pulls`' filter on branch and `Refs`, and its labels; `Merge`'s refusal as `ErrNotMergeable`; error text without the token; from 2026-11-07, `Milestones` in every state over pages with the forge's counts, `EnsureMilestone` finding the first of a title, a closed one included, and creating only a missing one, `SetMilestone`'s body and its `201` without the change failing, and an issue's `milestone.id` read; from the maintainer's verbs (2026-11-07), `Approve`'s formal event on `commit_id` with no fallback, a `422` its error |
| `init` and `status` | `init`'s readiness warnings | real temp workspaces | each of the four warnings (the first two per repository), and none when all is present; the exit code unchanged |
| `init` and `status` | `init` end to end | `forge.Fake`, a scripted `Ops.Prompt`, real temp workspaces | the files written, the eighteen labels ensured (fifteen from 2026-11-07, the old stage names renamed in place, sixteen from 2026-11-08, seventeen from 2026-11-15, eighteen from 2026-11-22), the unit file printed; a second run writing no file and creating no label; after `RefuseLabels()`, exit 1 naming the missing labels with the files written, and a re-run finding them once created; the token unset or a read failing writing nothing |
| `init` and `status` | `status` | `ops.ReadOnly` over a Fake | it runs read-only (decision [31](swarm/decisions/0031-status-runs-under-a-widened-readonly.md)) and prints section 11's lines; zero issues per label, the gates and the declared personas after `init`; "Waiting for you" per section 5; Throughput over a scripted `runs/`; and from 2026-11-07, over a `forge.Fake` and `runs/` seeded with the first real run's shape (the real run's row), the stage times, each issue's correction counts, each `active` brief's milestones with their open and closed issues and the newest batch run's `Met:`, and "Waiting for you" moving from `merge` to `next slice` or `close` as the maintainer merges; from the milestones (2026-11-07), the brief's counts read from its forge milestones, an issue the maintainer put in one counted and a swarm issue in none not, and a milestone not yet on the forge named; from 2026-11-09, the report written whole or not at all, `pull closed`, the class beside the items after `plan` only, two `active` briefs of one file name, a note on an issue moved during the run counted as no block, and `auto` kept from `<state>/auto` for an issue gone from the forge's window |
| `init` and `status` | smoke | the Gitea instance, a scratch repository of an organization without the labels | `init --defaults` creates the organization's labels (eight until 2026-11-07, eleven with the flag and the terminals that day, fifteen with the label vocabulary after them, which renames the old stage names, sixteen from 2026-11-08, seventeen from 2026-11-15, eighteen from 2026-11-22), or, when the swarm's account may not, fails naming them, which is recorded, and after the maintainer creates them a re-run finds them all; a second run creates none |
| the first launch | `provider` | table test | section 9's argv for each adapter (both prompt files, `codex`'s `--cd <W>` and `grok`'s `--cwd <W>`: `/work`, or `/work/<first name>` for the owner and the architect of a provider not confined; `claude`'s `--settings` turning its attribution off; `grok`'s `--trust`; one `--add-dir` per directory of `D` for `claude` and `codex`, none for `grok` whatever it is given; from 2026-11-09, over `apply` with the architect on `xai`, no `--add-dir`, `--cwd /work` and `--workdir /work`, every absolute path its argv, `system.md` and `prompt.md` name and every mount but `/credential` under it, and the prompt naming `/work/<first name>` as the repository; an opt-in check, `TestRealGrokTakesTheArgv`, skipped unless `DAISY_TEST_GROK_HOME` names a scratch copy of a logged-in grok home, runs the real `grok` on the argv with a resource under its `--cwd`); `Report` over a recorded output per CLI (`grok`'s, until a run records one, the shapes of its headless guide), a fault included |
| the first launch | the clone | real git in temp directories | 7.1 step 3: no remote, a local `<base>`, the identity `<role> (Daisy swarm) <commit_email>`, `/.swarm/` excluded (from 2026-11-09, `git add -A` staging nothing under `.swarm/`, `.notes/` or `.resources/`), and the `commit-msg` hook stamping `Co-Authored-By: <co-author>` (the launched model's, from 2026-11-26) on a commit made in the clone, once when the message already carries it |
| the first launch | `runner.Docker` | `ops.Fake` `Exec`/`Start` and the `After` hook (decision [35](swarm/decisions/0035-a-timer-in-ops.md)) | section 7.2's two argvs (mounts, the run's repository's image, `--workdir` `/work` or `/work/<first name>` for the owner and the architect of a provider not confined, label, name, user, `no-new-privileges`, the env-file or the slot's mount, label and home variable (`CODEX_HOME`, `GROK_HOME`) for the member only, `--network none` for the check, stop-timeout), an `env` value on stdin only, `docker stop` at the wall clock |
| the first launch | the prompt files | `forge.Fake`, a temp `<run>` | each section of 7.3 per role from the Fake's entries (the `Clone` lines: `/work`, or `/work/<name>` per repository for the owner and the architect), verbatim but for shifted headings; `Opened by owner, run <k>`; `None.` for each empty section; headings shifted; the Task texts' `protected` (the architect's per repository, `<name>: <patterns>`) and `Not established:` sentences, the architect's Daisy-plan headings with `## Research` first and its repository prefix for slices, the architect's open-slice sentence in `plan-0-posted` and in `proposal-accepted` with the pull request's thread and `# Check` in its prompt while the current pull request is open, on a second revision too, and the `proposal-accepted` text with that sentence in `plan-0-posted` when there is no plan, the adversary's named-test sentence, the worker's `in <owner>/<name>` and its pin sentence for `<s>` > 1; the batch prompt's `# Briefs` from a temp resources tree holding an `active` brief, a `done` one left out, and a file without a `Status:` line left out, in path order (never `None.`: the batch trigger holds while no brief is `active`, section 6); a read-back that differs, or an empty heading field, is *prompt refused* and launches nothing |
| the first launch | the slots | a temp `$DAISY_LOCAL`, `ops.Fake` `Exec` | the lowest free slot taken; a held lock, a container labelled `daisy.credential` in the pass's snapshot, or one seen only by the re-read under the lock, makes the next slot be tried; none free launches nothing; every entry but `auth.json` removed; an `auth.json` that is a link is *slot refused* and its target untouched; a slot without a login *slot refused* with its provider's login line (`TestTakeSlotRefusesAnXAISlotWithoutALogin`); the lock released when `docker run` returns |
| the first launch | the role rule | table over (label, newest counted entry's marker and author, running set) | launch or not, per section 6's table, the marker regex, the author check (a marked entry by a maintainer's login is not the swarm's) and an untrusted newest entry included |
| the first launch | `reconcile`, `proposal-accepted → plan-0-posted` | `forge.Fake`, `runner.Fake` | the architect runs once; its output is a marked comment; T5; a second pass launches nothing; `Say` from a trusted login runs it again, from another login does not |
| the first launch | smoke | a real container from a product image rebuilt over this revision's base (section 7.2), run by the maintainer with `daisy swarm apply --once` | one comment on the real issue, the label moved, `docker ps` empty, both prompt files under `runs/`, a `cost` line in `result`; a commit made in the run's clone during the run carrying the role's identity and its `Co-Authored-By` trailer; and one `Review` by the swarm's account on a scratch pull request it opened, the accepted event or the refusal's status recorded |
| the lifecycle | `reconcile`, the lifecycle | `forge.Fake`, `runner.Fake` | T1, T3, T5, T7–T13, T17, T18, T20–T22: an issue from `proposal-posted` to `review-2-approved` with two approvals through all five roles in two rounds, on `swarm/<n>-1` with `Refs #<n>`, at `plan-2-in-progress` during each worker run and at `review-1-in-progress` from each launch of a reviewer on `review-0-ready` to the pair's end; merged by the test as the maintainer and relabelled `plan-1-accepted`, the next slice on `swarm/<n>-2`; severity (a `request-changes` without a blocking finding is *bad verdict*); `max_rounds` then T11 to `plan-0-posted` with the first note, the architect's revision, T7 by the test, the rounds counted again from the revised plan, a retried collection of the first-time run not taken for a second time, and the limit a second time on the same pull request blocked at `review-1-in-progress` with the second note; every work-failure row of 7.7 then T22 and T17, the stage the run was launched on in the note and `swarm:blocked` beside it, and a failed worker's commits kept; protected paths; the check's clone fetching the run's ref, then run and posted; the pull request's label copied from the issue's by the next pass, the maintainer's other labels kept; the batch trigger, its two pacing conditions, `owner-held` and the hold while no brief is `active`; the batch over two `active` briefs creating issues whose bodies open with the `Brief:` line as the canned output wrote them, a `Met:` line left in `out.md` and not a proposal |
| the lifecycle | `reconcile`, the milestones (2026-11-07) | `forge.Fake`, `runner.Fake` | two `active` briefs with three milestones (a fenced `## ` line none of them) and a `done` brief: after a pass whose batch proposes three jobs, the forge holds three milestones titled `<slug>: <milestone>`, each proposal in the one its `Brief:` line names, and the swarm issues from before them, open and closed, in theirs; a `done` brief's issue, an issue without a `Brief:` line and a closed issue naming a missing milestone or brief left, an open one naming either a warning; a second pass writing nothing and leaving an issue the maintainer moved; a paused pass mirroring; after `RefuseMilestones()`, the warnings, exit 0 and nothing paused |
| the lifecycle | `reconcile`, the gates off | `forge.Fake`, `runner.Fake` | T2, T4, T6, T14–T16: with every gate off and a `budget`, an issue goes from the batch to closed over two slices with nothing from the maintainer; T11 to `proposal-accepted` with the plan gate off, the architect's `proposal-accepted` text carrying the open-slice sentence, then T6 and the worker continuing the pull request; a refused merge is T16; the worker's merge of `base`; from 2026-11-08, T25 and the unsettled merge (section 12); from 2026-11-09, the mirror's reading of a refusal and T25's second time |
| the lifecycle | `reconcile`, two repositories | `forge.Fake` with two repositories, `runner.Fake` | a plan of two slices, the first in the second declared repository and the second, moving the first's pin, in the first: each built in its repository's mirror, clone, image, check and `protected`, and its pull request opened there on `swarm/<n>-<s>`, the one outside `forge.repo` carrying `Refs <owner>/<repo>#<n>`; `Pulls(n)` finds both; slice 2 starts after slice 1 is merged and its `# Earlier pull requests` names slice 1's repository and merge commit; the owner's and the architect's clones at `/work/<name>` in the first repository's image; a plan naming an undeclared repository, a slice line naming none, or a plan without slice lines, is *bad slices* then T17, as is a worker's slice whose repository was removed from `repos` after the plan, while with one repository declared an unnamed slice and a plan without slice lines are in it; the stage labels from one `EnsureLabels` carried in both repositories |
| the lifecycle | the secret check | `forge.Fake`, `runner.Fake`, a temp mirror | an `env` value, or a slot's long string read at the launch or the return, in `out.md`, in an architect's builder plan, in any object the push would send (a blob with a path, a merge, a commit header) or in the posted check tail, or outside it in a failed check's output: *secret in output*, nothing posted or pushed, the note naming where and never the value |
| the lifecycle | swarm faults and the budget | `forge.Fake`, `runner.Fake` | a fault writes nothing to the forge; two in a row write `paused` with the reason; the budget reached writes `paused`; `resume` while still over pauses again (not built: the budget is validated, not enforced, section 3, and `TestSwarmApplyGatesOff` pins that a budget reached writes no `paused`) |
| the lifecycle | the board | `forge.Fake` with `forge.board` | each open issue's card in its stage's column after a pass, moved when the label moves; after `FailBoard()`, the warning on stderr each pass, the lifecycle unchanged, no `paused`, `--once` exit 0 |
| the lifecycle | the maintainer's verbs (2026-11-07) | `forge.Fake` under two accounts (`As`) with its timeline (`Events`), an `ops.Fake` refusing every process but git's; the cli and the `gitea` adapter over an in-memory forge | each verb's writes by the maintainer's login and none marked: `triage` (T3), `accept` (T7), `approve` at the head, `merge` then T13, `merge` of the last slice then the close, a merge made by hand then T13, from 2026-11-08 `merge` of a pull request not mergeable then T25, `close` with a comment and without, `unblock` to the stage the newest note that blocked the issue names, its comment first; every verb refusing and writing nothing with the token unset, the swarm's token (before the forge is opened) and a token of the swarm's account; each verb's own refusals (another stage, closed, two labels or none, no pull request, closed unmerged, no approved head, the merge or the approval refused, no note, a marked comment, no issue number); no member launched; `apply` (with no comment command to run) and `status` never asking for `DAISY_MAINTAINER_TOKEN` and opening the forge under the swarm's token alone; through the cli and `gitea`, every request of `triage` under the maintainer's token; from 2026-11-09, `.env.sh` kept for the names asked alone, the gated flag kept where the labels a verb leaves are gated and cleared on `accept`, `merge`'s T13 and the merge step's T15 of a flagged issue, a flag removal refused after the write, a comment posted once by a verb run again, a blank comment, `class <n> architecture` flagging an unflagged architecture job, `block`'s warning, and `unblock` refused at the round limit at `review-0-ready` |
| the lifecycle | the comment commands (2026-11-14) | `forge.Fake` under two accounts with its timeline and `EditComment`, `runner.Fake`, `<state>/env` with both tokens | an untrusted login's `/swarm accept` running nothing; the maintainer's on `plan-0-posted` relabelled by the maintainer's account, answered once, journalled, the worker launched in the same pass, and a second pass running nothing; a refused `merge` answered with the refusal, no member launched and not run again; an edited comment, two commands in one, `prompt build`, `/swarm` alone, an argument too many and the token missing each answered once with nothing written, the answer naming `<state>`; the answer edited away and the pause lifted by hand, pausing nothing again and the answer posted once more from `<state>/commands/<id>`; the swarm's own comment (a worker's `BLOCKED:` carrying a command line, and one unmarked) running nothing; `merge` on the pull request's thread merging and closing the job, `approve` there answered with the answer left out of the reviewers' prompts, and `pause` holding the issue before its worker launches; `commandLines`, `Marked` and `NewestCounted` over commands and answers, `BlockedBy` past a command |
| the lifecycle | the maintainer's word (2026-11-14) | `forge.Fake`, `runner.Fake` | a worker's `BLOCKED:`: the reconciler's note, the gate note and an untrusted login's comment waking no one, then the maintainer's comment on the issue clearing `swarm:blocked` and the worker running in the same pass with it under `# Direction`; a reviewer's failure at `review-0-ready`, the other's approval standing: the maintainer's comment on the issue lifting nothing, one on the pull request lifting the block and running both reviewers, the pair completed by the two new reviews (T10), not by the standing approval, and the worker's earlier round reading `reviewed again after the maintainer's comment`; a reviewer's question passed to the maintainer (T30) at `review-0-ready`, the maintainer's comment on the issue lifting it and only the asker running; `Lifting` over the note alone, a comment before it, a flag set by hand, a gate note after the note, and the swarm's, an untrusted login's, a command, a class statement and a `Blocked by #<m>`; `Triggered` in review over the maintainer's comment, before and after the reviews, and the swarm's notes, a command and a `Blocked by #<m>` |
| the lifecycle | the connect's reads (2026-11-15) | `forge.Fake`, `runner.Fake`, a scratch home, the swarm repository's push refused by a hook | `<state>/clone` written by `apply`; `swarm list` from outside any clone and from inside one, `swarm journal` over a pushed line and a queued one, `swarm status` and `metrics --swarm --since` changing no file of `<state>`, the clone or the home; `--mark` refused for a run the journal lacks, then moving the mark, so the next `journal` shows the line collected after it alone; a line both pushed and queued shown once; a lost mark showing the newest day; `swarm list` with no state, an unrecorded clone, a moved one and a paused swarm |
| the lifecycle | the test services (2026-11-15) | `forge.Fake`, `runner.Fake` (its networks refusing a container on one not up and a removal while a container started on it runs, as Docker's do), `ops.Fake` for the docker argvs | the example product `app`'s file on `main`: the worker launched on its own network with `x-daisy-env`, its services up and then down before its fetch; the check on the head's internal network in place of `none`, with the variables, its two services up before it and the services and network gone after it failed, and after it timed out; no file: no network, no service, the worker and the check launched byte for byte as before; a file outside the subset at `repos[].services`'s path: the worker launched without it, with the warning, and no check, the refusal posted as the check's result and in the reviewers' `# Check`; an image not on the host at the worker's launch and at the check: a fault, nothing posted, T22, the network removed; a check whose `apply` died with its services up: the old ones removed, new ones started, then removed; `ParseServices` over the request's file in flow and in block style, and each refusal; the network's and a service's `docker` argvs and `Up`'s and `Down`'s commands; from 2026-11-20, the file on the head alone: each reviewer of the pair, in both rounds of a changes-requested review, on its own network beside the head's services with `env` then `x-daisy-env`, each set down at its collection, and down after an abandoned second reviewer, a launch refused and services that cannot start; a refused file warned of for each reviewer as for the worker; with `env` alone, the reviewers given it on Docker's default network; with neither, the reviewers' argv byte for byte as before |
| the lifecycle | the hold released by its issues (2026-11-15) | `forge.Fake`, `runner.Fake` | a batch run's `BLOCKED: waiting on #1, #2, #3: …` with #2 closed: `owner-held` recording `0-owner-1 waits #1 #3`, the stdout line and `status`'s `State:` line naming them; #1 closed, still held; #3 closed, released at the next pass with its stdout and journal lines and the batch run in that pass; released while the maintainer's pause stands, the pause kept and the batch run only after `resume`; a `BLOCKED:` naming only a closed issue, an issue that does not exist, or an open one in passing, and *proposed nothing*, each holding with no second line and not released once the issue closes; `WaitingOn` over the form and its near misses |
| the lifecycle | `pause`, `resume`, the lock | temp `<state>`, `forge.Fake`, `runner.Fake` | `pause` mid-lifecycle stops launches and `resume` continues; `apply` runs `EnsureLabels` after taking the lock, creating a deleted label again, and after `RefuseLabels()` and a deleted label exiting 1 before any pass; two concurrent `apply --once` launch each role once, the second exiting with the holder's name |
| the lifecycle | `reconcile`, the lifecycle explored (2026-11-16; decision [146](swarm/decisions/0146-the-lifecycle-is-explored.md)) | `forge.Fake` and its `Clone`, `runner.Fake`, an in-memory file system; `apply`'s pass but the launch's preparation and the worker's collection, which reach git | every sequence of up to five events (a pass; a member's end, a reviewer's verdict or `BLOCKED:`, the worker's push; the maintainer's pause, resume, unblock, block and accept; a CI status; a merge refused, a mergeability unknown, checks required, a relabel refused) over #1 approved and #2 ready for review, the merge gate off, each state expanded once: each open issue carries exactly one stage, no pull request merges with a check failed or pending on its head, nothing launches on an issue blocked, paused or held by its `Blocked by #<m>`, and every label Daisy writes is a row of section 5's table, which the test holds to the table's text; the shortest sequence that breaks one is the failure (`TestExploreLifecycle`, `TestSectionFiveTable`; `-explore.depth` explores deeper) |
| the lifecycle | `reconcile`, the screenshots (2026-11-17; decision [147](swarm/decisions/0147-screenshots-reach-the-pull-request-and-the-reviewers.md)) | `forge.Fake` (`Attachments`, `RefuseAttachments`), `runner.Fake` writing a worker's `/work/.swarm/artifacts/`; the `gitea` adapter's recorded pairs | a worker run's screenshot attached to its pull request and recorded, each reviewer's prompt ending in `# Artifacts` with its path and URL, the file copied to the reviewer's `/work/.swarm/artifacts/` and the reviewer's Task sentence; every worker's Task sentence; without screenshots no `artifact` line, no attachment and no `# Artifacts`; a link to a host file, a link out of the directory, the directory itself a link, a subdirectory, a name beginning `.` or `-` or holding a space, another extension and a content not of its extension's type each skipped, warned of and recorded once; a file the forge refuses recorded `not attached`, the run posted and the reviewers given it; a secret in a screenshot *secret in output*, nothing pushed; `Attach`'s `201`, `413`, `422` and a `500` after its retries (`TestSwarmWorkerArtifactsReachThePullAndTheReviewers`, `TestSwarmWorkerWithoutArtifacts`, `TestSwarmWorkerArtifactsUntrusted`, `TestSwarmWorkerArtifactsDirectoryLink`, `TestSwarmWorkerArtifactRefused`, `TestSwarmApplyWorkFailures`, `TestGiteaAttach`) |
| the lifecycle | `reconcile`, a text cut on the forge (2026-11-17; decision [148](swarm/decisions/0148-a-text-cut-on-the-forge-reaches-the-member-whole.md); since 2026-11-20, read from the job's workspace) | `forge.Fake`, `runner.Fake` writing outputs over 60 000 bytes; a scratch `<state>` | a plan, a worker's description and a review each over the limit, posted cut with the note naming the run; the worker and each reviewer pointed at the plan whole in `/job/memory/plan.md`, the reviewers at the description in `texts/`, the worker answering the review given its `[blocking]` lines whole and its round's file, the round-2 reviewers the review's `[blocking]` lines read whole, no prompt holding a cut note and no io a copy; a cut text a prompt shows read whole from `texts/`, or from its run's out.md with no file there; a note a swarm text quotes, one naming another run, one in a trusted login's comment and one of a run not readable left as posted; a run whose out.md is a link, missing, of another issue or failed for a secret never given; a text there that cannot be read blocking the launch (`TestSwarmCutTextReachesTheMemberWhole`, `TestSwarmUncutTextIsNotCopied`, `TestRenderTextsFromTheWorkspace`, `TestRenderCutNoteForms`, `TestOutputs`, `TestReadTextUnusable`, `TestUnreadableTextBlocksTheLaunch`) |
| the lifecycle | `reconcile`, Daisy's own reads of a cut text (2026-11-17; decision [149](swarm/decisions/0149-daisy-reads-a-text-it-cut-whole.md)) | `forge.Fake`, `runner.Fake` writing a plan over 60 000 bytes with its `## Steps` past the cut and a review with a finding past it; a scratch `<state>` | the plan gate's note counting two slices; the worker given slice 1 of 2 in its Task text and under `# Job`; the merge step merging slice 1 and handing the issue back, not closing it, and the worker given slice 2 of 2; with the run's out.md deleted after its collection, the same, the plan read from the job's `plan.md` (7.8, Daisy's own reads, since 2026-11-20); the merge gate's note's slice count and the non-blocking finding past the cut, `status` waiting on the next slice, each with every run's out.md deleted (`plan.md`, `texts/`); `swarm merge` handing the issue back, closing it when the note names another run, and refusing, nothing merged, when the out.md cannot be read, and, the workspace built, reading `plan.md` with the out.md gone and refusing when `plan.md` cannot be read; an earlier round's blocking count and the previous round's `[blocking]` lines read whole; a note naming another run or issue, a link, a missing out.md, a run failed for a secret, a reconciler's note, a comment not the swarm's and no state read as posted, an unreadable out.md an error (`TestSwarmCutPlanIsReadWhole`, `TestSwarmCutTextsTheMaintainerIsToldOf`, `TestSwarmMergeVerbReadsTheCutPlanWhole`, `TestRenderCutReviewFindingsWhole`, `TestOutputs`) |
| the lifecycle | `reconcile`, a long text posted whole (2026-11-17; decision [150](swarm/decisions/0150-a-long-text-is-posted-whole.md)) | `forge.Fake` (`Attachments`, `RefuseAttachments`), a Fake whose comment fails once, `runner.Fake` writing outputs over 60 000 bytes; a scratch `<state>` | a 70 KB plan posted cut, its comment ending in the link to the plan whole, attached to the issue as `1-architect-1.md`, attached once and posted once across a collection retried after a failed comment; with the forge refusing files, a plan over two comments' length cut and followed by two continuations, each within the limit, which with the post hold the plan whole, each posted once across a collection retried between them, the refusal recorded and not tried again; no second plan counted, no architect woken, and the worker's prompt showing the plan once with no continuation; the plan gate's note over the limit cut before `Decide:` and the mention, attached as `1-gate-<time>.md` or continued, one gate note, the issue waiting once, and a revised plan's note attached as a second file; with every upload failing as a `5xx` does, the plan and the gate note continued at the first pass, the run collected and the note posted on its first gating; a merge step's note naming 1 500 failed checks cut on the pull request before its last sentence, attached as `1-merge-<time>.md` or continued there, posted once across a merge step retried after a refused relabel; the rulings note over the limit cut before its last sentence and attached; a proposal over the limit opening its issue cut, continued on it once across a retried collection, and shown whole in the architect's prompt; a worker's description and a review over the limit continued on the pull request, the pair's verdict T10 alone; a text within the limit with no file, no continuation and no line; the post and its continuations rejoining the text at line breaks, inside a wide line before a character, and over bytes that are no text; the note's forms; the cut read in every form, the earlier included, and in no other (`TestSwarmLongTextIsAttachedWhole`, `TestSwarmLongTextContinuedWhenRefused`, `TestSwarmLongGateNote`, `TestSwarmGateNoteFilePerGating`, `TestGateNotePostedWhenAttachFails`, `TestLongMergeNoteAttached`, `TestLongRulingsNote`, `TestLongProposalBodyContinued`, `TestSwarmShortTextIsPostedAsBefore`, `TestSwarmCutTextReachesTheMemberWhole`, `TestLongPosted`, `TestLongNote`, `TestCutRun`, `TestRenderCutNoteForms`) |
| the lifecycle | `reconcile`, the QA (2026-11-17; decision [151](swarm/decisions/0151-a-qa-run-after-merges.md)) | `forge.Fake`, `runner.Fake`, the upstreams' commits and tags as the maintainer's merges and releases make them, a scratch `<state>`; `declare` over real temp clones | with `qa.merges` 2, no launch after one commit on `main`, one after a second, in the first repository's image at `/work/app` over every repository's clone, its `system.md` holding its Task text and the page map in app's repository notes, its prompt the open and recently closed issues and no `# Briefs`; its two failures created as `proposal-posted` issues marked `role=qa`, the one whose first line is `Class: routine` without `swarm:class-architecture`; no second launch until two more commits, then `NO FAILURE:` creating nothing; with `qa.tag` `v*`, a launch after `v1.0` alone, none after a commit and the tag `nightly-1`, one after `v1.1`, its failure `proposal-accepted` with the triage gate off; `BLOCKED:`, *proposed nothing* and a failure each writing `qa-held`, which `status` names and `--json` carries and which holds the QA through two merges until `resume` (`QA released`), the resumed QA running at once since no exploration completed, the owner's hold untouched; a fault holding nothing; the owner's batch and the QA due in one pass taking turns; no QA run undeclared, and its persona in `status` once declared; `prompt build` writing the QA's prompt once declared, `init` not before; `status`'s `Met:` read from the owner's runs alone; each row of section 3's QA errors byte for byte, its prompt required once declared, `Format`'s lines and their round trip; the QA's class line first and no other (`TestSwarmQAAfterMerges`, `TestSwarmQAAfterATag`, `TestSwarmQAHeld`, `TestSwarmQAUndeclared`, `TestSwarmQAAfterTheOwner`, `TestSwarmPromptBuildWritesTheQAPrompt`, `TestSwarmStatusMetFromBatchRunsOnly`, `TestSwarmStatusJSON`, `TestValidateTheQA`, `TestFormatQA`, `TestProposalClass`, `TestClassOf`) |
| the real run | the real run | a real product workspace declaring two repositories of one organization (the product, then a library it depends on), the issue in the product's, and the Gitea instance, every gate on | one real issue through the lifecycle over two slices, the first in the library and the second in the product moving the product's pin to the first's merge commit, each pull request merged by the maintainer, then the issue closed by the maintainer; the library's pull request carrying `Refs <owner>/<repo>#<n>`, and whether Gitea shows it as a cross-reference recorded; the second slice's check with the moved pin under `--network none` recorded as passed or failed for want of the upstream (decision [51](swarm/decisions/0051-dependency-order-and-pins.md)); every comment the swarm posted carries the marker and is authored by the swarm's account, and the maintainer's approval is a formal review; `status`'s Throughput is the cost recorded |

**Not established by the hand run** of the five roles (recorded
2026-11-04), so not to be claimed until the part named (a row of the
first table) confirmed it: an API key for either
provider (`OPENAI_API_KEY` or `CODEX_API_KEY`, `ANTHROPIC_API_KEY`); a
host uid the image's passwd lacks; a credential refresh, and two slots
refreshing in parallel; whether `codex exec` starts its daemon; a
slot's login landing in `auth.json` under `cli_auth_credentials_store`;
`docker inspect` during a run; `--effort` and `codex`'s `--model`;
whether `codex` writes a commit trailer of its own, and accepts
`--add-dir` beside its sandbox bypass; a provider fault's signal, and whether a bot account's formal review is
accepted (all the first launch's); an image digest (the next base build); the
forge's pagination, every adapter pair, the project endpoints, the
organization's labels and the token's scopes (`init` and `status`; the
first build, on 2026-11-06, recorded `init`'s pairs from Gitea's
Swagger, and its smoke on the instance confirms them); a job across two
repositories, with a pin moved to a merged commit, and Gitea's rendering
of `Refs <owner>/<repo>#<n>` as a cross-reference (the real run); and the
reconciler itself, since no transition was made by `apply` (the first launch, the lifecycle and the real run).

**2026-11-06, the provider and runner seams.** The rows for `provider`,
`runner.Docker`, the prompt files, the slots, the role rule and `ready →
planning` are Go tests (`internal/swarm/provider`, `internal/swarm/runner`,
`internal/swarm/reconcile`, `internal/swarm/cmd/swarm_apply_test.go`); a
read-back that differs is not reached by a test (the file system is not
faked), the empty heading field is. The runner interface holds `Start`
(a `Spec`, the wall clock) and `Running`; the stop is `Docker`'s own at
the wall clock, and the orphan stop came with the lifecycle (2026-11-07).

**2026-11-07, the lifecycle.** The lifecycle rows but the board's
and the budget's are Go tests over both Fakes and real git in temp
directories (`internal/swarm/cmd/swarm_lifecycle_test.go`,
`swarm_gates_test.go`, `swarm_failures_test.go`, `swarm_repos_test.go`):
the lifecycle with every gate on, the round limit with the plan gate on
and off, every gate off, the refused merge, the label copy, each
work-failure row of 7.7 then T17 and T18, the trailer, the secret check
(in `out.md`, a blob, a commit message and the check's tail; its merge
and commit-header cases tested since 2026-11-09, its
slot-at-launch case not yet),
the faults, the batch trigger, two repositories and *bad slices*, the
abandoned and orphan runs, `pause` and `resume`, the labels at the start,
two `apply --once` at once, and the loop with one signal and with two.
The runner interface gains `Stop` (the orphan's stop and the wall
clock's); `runner.Fake`'s scripted run gains `Work`, what the member does
in its clone (a worker's commits, made through the clone's own hook),
and a check is scripted under the role `check`; `forge.Fake` is safe for
concurrent use, as two `apply` share it. A test that needs a pull
request's head wraps the Fake so that it follows the branch the push
moved in the test's upstream, the Fake holding no git. `Ops` gains
`Signals` (SIGINT and SIGTERM), which the loop reads; a Fake without one
never signals.

**2026-11-07, the maintainer's verbs.** The maintainer's verbs' row
is Go tests: `internal/swarm/forge` (`TestGiteaApprove`,
`TestFakeAsAnotherAccount`), `internal/swarm/reconcile`
(`TestBlockedBy`, the label vocabulary's successor of the verbs' own test), `internal/swarm/cmd` (`TestSwarmMaintainerVerbs`,
`TestSwarmMaintainerCloseUnblockMerged`,
`TestSwarmMaintainerRefusesTheSwarmsToken`,
`TestSwarmMaintainerRefusals`,
`TestSwarmApplyAndStatusNeverReadTheMaintainersToken`) and `cmd/daisy`
(`TestSwarmTriageThroughGitea`). Not established: `Approve`'s pair on
the instance (section 10's *not established*) and each verb on the real
swarm, which its smoke runs.

**2026-11-07, the milestones.** The milestones' rows are Go
tests: `internal/swarm/forge` (`TestGiteaMilestones`,
`TestGiteaEnsureMilestone`, `TestGiteaSetMilestone`, the milestone in
`TestGiteaIssues` and `TestGiteaIssue`, `TestFakeMilestones`),
`internal/swarm/brief` (`TestMilestonesAndTitles`) and
`internal/swarm/cmd` (`TestSwarmApplyMilestones`,
`TestSwarmApplyMilestonesRefused`, and the status tests' brief lines).
Not established: the pairs on the instance (section 10's *not established*).

**2026-11-07, the flag and the terminals.** The flag and the terminals
(section 5) are Go tests on the Fakes: `internal/swarm/reconcile`
(`TestGated`: each gated stage exactly when its gate is on, `blocked`
always, every other stage and the three labels that are no stage never;
`TestBatchLinesNameTheStage`), `internal/swarm/forge` (`TestGiteaRelabel`
with `add` `""`, `TestFakeRelabel`, the eleven in
`TestGiteaEnsureLabels`), and `internal/swarm/cmd`
(`TestSwarmApplyGatedFlag`: an issue at each stage under each gate on
and off, the flag alone and two stages cleared, a stage moved by hand
cleared at the next pass, and `status`'s Waiting line equal to the set
of open issues carrying the flag after every pass;
`TestSwarmFlagAndTerminalsAreNoStage`; `TestSwarmMaintainerFlagAndTerminals`:
the verbs' removal, `close` to `swarm:rejected` and the last slice's
`merge` to `swarm:done`, with no stage and no flag;
`TestSwarmBatchReadsTheTerminals`; T15's `swarm:done` in
`TestSwarmApplyGatesOff`; and the flag asserted at each transition of
`TestSwarmApplyLifecycle` and the failure and gate tests). Not
established: the relabel of a closed issue on the instance (section
10's *not established*), and the first pass on the real swarm, which its
smoke runs.

**2026-11-07, the label vocabulary.** The rename, the in-progress
stages and the flags (section 5) are Go tests on the Fakes:
`internal/swarm/forge` (`TestGiteaEnsureLabels`: the eleven of the flag and
the terminals under their old names renamed by `PATCH` by id, then the four new
created; an old name beside its new one left; a refused rename naming
every rename and create still to make; `TestFakeEnsureLabelsRenamesTheOldNames`:
the Fake renaming in place, every open and closed issue and pull request
reading the new name, a second run making nothing, a refused one
changing nothing), `internal/swarm/reconcile` (`TestGated` with
`swarm:blocked` at every stage under every gate; `TestBlockedBy`: the
newest maintainer comment, the swarm's and an untrusted login's passed
over, a later maintainer comment lifting the hold), `internal/swarm/cmd`
(`TestSwarmApplyEnsuresTheLabels`: the migration through `apply`;
`TestSwarmApplyLifecycle` and `TestSwarmApplyWorkFailures` through the
in-progress stages and back; `TestSwarmInProgressTakenBack`: a worker's
fault, an abandoned worker run, its refused restore retried, a first
reviewer's stale run, and a launch whose in-progress write was refused;
`TestSwarmCollectsARunRecordedUnderTheOldNames`; `TestSwarmApplyHolds`:
a paused issue launching and merging nothing until resumed, a blocking
comment holding the job until #m closes, a later comment lifting it;
`TestSwarmMaintainerHolds` and the refusals for `pause <n>`, `resume
<n>` and `block`; `TestSwarmStatusStages` for the Held line;
`TestSwarmStatusThroughput` over runs recorded under the old names and
the new), and `cmd/daisy` (`TestSwarmInitThroughGitea`: the migration
through the cli and the gitea adapter over an in-memory forge). Not
established: the rename on the instance under the swarm's token, which
the first build's smoke (2026-11-06) makes an owner's right (section 10), and the first pass
on the real swarm, which its smoke runs.

**2026-11-08, the gate note.** The gate note and the answer
without a commit (sections 5 and 6) are Go tests on the Fakes:
`internal/swarm/reconcile` (`TestSwarmsReadsTheMarkerAndTheAuthor` with
the gate note's marker; `TestNewestCounted`: a gate note by the swarm's
login never counted, the same line by a maintainer counted;
`TestAtTheRoundLimit`: a gate note after the round limit's second note,
neither hiding it nor counted as a block; `TestLaunchInReview`: reviews
of the head before the worker's `NO CHANGE:` answer no longer count, a
maintainer's copy of the words and a worker's comment not beginning so
changing nothing; `TestRoundsCountTheAnswers`;
`TestRenderAdversaryNoChange`: both Task texts), and `internal/swarm/cmd`
(`TestSwarmApplyGateNotes`: one note at each of the four gates, byte for
byte, an issue on another milestone and one naming another, none from a
second pass, no role woken, the Waiting line equal to the flagged set,
and a new note on a re-gating; `TestSwarmApplyGatedFlag` and
`TestSwarmApplyReadyToPlanning`: the note beside each flag added, and
none in the architect's prompt; `TestSwarmApplyNoChange`: the answer
collected as posted, T12, round 2 on the same head through to T9, and
the run without the line, or on `plan-1-accepted`, the failure *no
commits*). Not established: the first gating event and the first
`NO CHANGE:` run on the real swarm, which its smoke watches for.

**2026-11-08, the compacted review prompt.** The compacted pull-request
thread (7.3) is Go tests in `internal/swarm/reconcile` over a Fake
thread of six rounds, each round with three blocking findings, each
review with a non-blocking one and about 1.8kB of reasoning, as each report:
`TestRenderReviewCompact` (round 7's review prompt: five round lines, the previous round's findings alone, the
newest report and the maintainer's comment and line comment in full,
none of the earlier reports or bodies; prompt.md under a quarter of the
thread's text), `TestRenderReviewStopsGrowing` (rounds 5, 6 and 7
within two round lines of each other while the thread grows by four
reviews and two reports), `TestRenderWorkerRevisionCompact`,
`TestRenderArchitectKeepsEveryFinding` and `TestRenderRoundLinesAnswer`
(a `NO CHANGE:` round's line, and the other reviewer's review of the
same head before the answer shown as the previous round's). Not
established: the real swarm's input tokens on a multi-round review,
which its smoke reads.

**2026-11-08, the loop.** The loop, the collection
from disk and the pair in one pass are Go tests:
`internal/swarm/reconcile` `TestLaunch` (a check holding the worker)
and `TestLaunchInReview` (both reviewers returned together at either
review stage, each held by its own run, a worker's run holding both;
since 2026-11-21 the adversary alone, the sympathetic reviewer once the
adversary's review of the head approves), and
`internal/swarm/cmd` `TestSwarmApplyLoopCollectsALaterPass` (a member
held over two intervals while the next pass launches another issue's
run and a later one collects that; the held run collected by the first
pass after it ends, one comment and one relabel, nothing left for the
drain; a probe making the loop's passes wait for their members fails
it), `TestSwarmApplyCollectsARunAnotherApplyStarted` (`ended`, posted
and relabelled once, nothing launched), `TestSwarmApplyAbandonedAndOrphans`
(no `out.md`: still abandoned), `TestSwarmApplyLifecycle` (each round
one pass: both reviewers launched in it, review-1-in-progress written
once, the second's `label swarm:review-1-in-progress`; since
2026-11-21 the adversary's pass and the sympathetic reviewer's are two),
`TestSwarmApplyHolds` (a busy slot splits the pair: the sympathetic
reviewer alone writes review-1-in-progress, and the adversary follows
once the hold is lifted; since 2026-11-21 a busy adversary's slot
launches no one, the sympathetic reviewer waiting for the adversary's
approval), `TestSwarmPassDecidesAnIssueOnce` (the
adversary's launch refused is not tried again in the pass whose
sympathetic launch moved the issue; since 2026-11-21 the pass whose
relabel by the maintainer moved it, the sympathetic reviewer not
launched) and
`TestSwarmInitDefaults` (the service). Not established: the real
swarm's gap between a push and its first review, which its smoke reads.

**2026-11-08, the research wiki.** The research wiki (sections
3, 7.1–7.4 and 7.6) is Go tests on the Fakes, the wiki an upstream bare
repository on the branch `master` reached through the mapped
`<wiki-url>`, real git on the host: `internal/swarm/declare`
(`TestFormatWiki`: written after `resources` only when `true`, absent
read as `false`, `null` refused; `TestWizardWiki`: question 35's
default, a refused answer asked again, `--defaults` keeping the file's),
`internal/swarm/reconcile` (`TestWikiURL` over section 10's three
`origin` forms; `TestReadNotes`: the header by a brief's rule, a fenced
or late `Subject:`, a link, a subdirectory and another page no note;
`TestRenderResearchNotes`: the index line for a declared repository's
pin with its count, a pin not in the mirror, no pin and an external
source, the age, the section after `# Repository` for the architect and
the batch, the Task's sentences, the worker's read-only line and no
section, nothing without `wiki`; `TestAge`; `TestCloneAndTheCommitMsgHook`
with `/.notes/` excluded, the name since decision [79](swarm/decisions/0079-the-research-wiki.md)'s rename, as below) and `internal/swarm/cmd`
(`TestSwarmApplyResearchWiki`, the claim: an architect's note
pushed after its run by `architect (Daisy swarm) <commit_email>` with the
marker and the co-author in the message, on the commit the run was
given; the run's copy without `.git`, a hook and a link the member
planted reaching neither the host nor the wiki; the copy mounted
read-write with `--add-dir /work/.notes`; a second architect on another
issue given the note with `1 commit on app's main since the pin` and
told to read it, its run `notes unchanged`; a worker's copy read-only,
its prompt with the line and no section, and its mount point not on its
branch; `TestSwarmApplyResearchWikiMerges`: the maintainer's edit of
another page during the run kept under the run's commit, an edit of the
same page a conflict pushed to the `swarm/notes-<n>-<role>-<k>` branch with the
warning, a secret in a note not pushed and the copy kept, and a wiki
that cannot be cloned ending the pass with what to do). Not
established: a Gitea wiki under the swarm's token (its clone and push
over the product's SSH remote) and the cost of the next architect run on
a source with a note, which its smoke reads.

**2026-11-08, the job classes.** The job classes (sections 5,
6, 7.4, 7.5 and 11) are Go tests on the Fakes: `internal/swarm/reconcile`
(`TestProposalClass`: the line right after the opening `Brief:` line and
no other; `TestClassOf`: the flag over every statement, the newest
statement of the owner's line and the trusted maintainers' comments, a
maintainer's body, an architect's entry, the swarm's and an untrusted
login's comments and a comment that only mentions a class none, and no
statement architecture; `TestGated`: a routine job never gated at the
triage and plan gates and gated at the merge gate; `TestNewestCounted`:
an auto note and a class statement not counted; `TestBlockedBy`: a
class statement after `Blocked by #<m>` keeping the hold;
`TestAutoPasses`) and `internal/swarm/cmd` (`TestSwarmApplyRoutineJob`,
the claim: a batch of a routine, an architecture and an
unclassed proposal, the latter two flagged and gated with their gate
notes, the routine one passed at triage and, after its plan, at the plan
gate with the two auto notes and no maintainer action, then held at the
merge gate with its class in the gate note; the architecture one,
triaged, gated again at the plan gate; `status`'s classes and `auto`
line; the batch's Task text; `TestSwarmApplyRoutineWaitsForItsRole`: at
T11 the plan gate passed only after the architect's revision, a
maintainer's comment answered first, and neither a paused job nor a
paused swarm passed; `TestSwarmApplyMaintainerFiledClass`: a
maintainer's issue gated until `Class: routine`, which wakes no role;
`TestSwarmBatchCountsRoutineProposals`: the pacing; `TestSwarmMaintainerClass`:
the verb both ways, `already`, a maintainer's issue made routine by the
statement alone, a bad class and an untrusted login refused; and the
lifecycle tests' unclassed proposals, now flagged, held at all three
gates). Not established: the forge's sixteenth label on the real swarm,
which the swarm's account cannot create, and the gap between a routine
proposal and its first review there, which its smoke reads.

**2026-11-08, conflicts.** Conflicts handled by the
swarm (sections 5, 7.4, 10, 11 and 12) are Go tests on the Fakes:
`internal/swarm/forge` (`TestGiteaPulls` and `TestGiteaPullsMergeable`:
the recorded `repoListPullRequests` pair's `mergeable`, `true`, `false`,
`null` and absent; `TestFakePullsReviewsAndMerge`: `Merge` refused for a
pull request not `MergeableYes` and one marked by `RefuseMerge`, which
`Pulls` still reports mergeable), `internal/swarm/reconcile`
(`TestRenderWorkerMergesBase`: the merge sentence in every worker Task
text, a slice, the fast lane and an answer to the reviews, the merge
gate on and off) and `internal/swarm/cmd`
(`TestSwarmApplyNotMergeableBackToTheWorker`, the claim: an
approved pull request made unmergeable by a commit landing on `main`
that conflicts with it goes back to the worker with the direction and
no block, the worker merges `main` and resolves in its clone, the merge
is pushed, the pair reviews the new head in round 2, and the merge step
merges it, the maintainer writing nothing;
`TestSwarmApplyNotMergeableRetried`: the direction posted once across a
refused relabel; `TestSwarmApplyConflictBlocked`: `BLOCKED: main
conflicts in main.go` on the pull request and the issue blocked;
`TestSwarmMergeStepUnsettled`: an unknown mergeability, and a reading
taken after the step merged into the same repository in the pass, tried
again at the next pass; `TestSwarmMaintainerMergeNotMergeable`: the
verb's T25 by the maintainer; `TestSwarmMaintainerRefusals`: an unknown
mergeability and a refusal of a mergeable pull request refused). Not
established: Gitea's `mergeable` while its checker recomputes, which
its source reads as `false`, and the next worker run's merge of `base`
on the real swarm, which its smoke reads.

**2026-11-09, the swarm's own repository.** The swarm's own issues
repository and `notes` (sections 2, 3, 4, 7.1–7.4, 7.6 and 11; decision
[83](swarm/decisions/0083-the-swarms-own-repository-issues-briefs-and-notes-in-owner.md)) are Go tests on the Fakes, the repository an upstream bare
repository on `main` reached through the mapped `<notes-url>`, real git
on the host: `internal/swarm/declare` (`TestOwnIssuesRepository`: the
issues repository none of `repos`, its clone's `briefs/` a resource that
validates, `Declares` not finding it, `notes` written after `wiki`'s
place and read back; `TestValidateNamesTheField`'s two rows, `wiki`
beside `notes` and `notes` for a declared repository;
`TestWizardOwnIssuesRepository`: question 4's follow-up asked only for
an issues repository none of question 1's, its default by the clone or
the file, its clone's `briefs/` added to question 32's default, and
question 35 asking for the notes or the wiki by its answer;
`TestWizardWiki`: the wiki's question clearing `notes`),
`internal/swarm/reconcile` (`TestRepoURL`; `TestExportNotes`: the run's
copy the clone's `notes/` alone, empty when it is absent or a link, the
link not followed; `TestRenderResearchNotes`: `/work/.notes` and the
`# Repository` line naming `notes/ in <owner>/<repo>`) and
`internal/swarm/cmd` (`TestSwarmApplyOwnIssuesRepository`, the claim: the owner's batch reads the brief from the clone's `briefs/`,
proposes on the swarm's own repository and its milestone is mirrored
there; the batch's note and then the architect's land in that
repository's `notes/` on `main` by each role's identity with the
marker, its `README.md`, `briefs/` and the `README.md` in `notes/`
untouched; the architect's plan a comment on the issue there and its
index naming the batch's note but not that `README.md`; the worker's pull request in
`app` ending `Refs <owner>/swarm-x#1`; no mirror of the issues
repository, the host's clone `<state>/notes`, and the maintainer's clone
in the workspace unwritten; `TestSwarmApplyResearchWiki` and
`TestSwarmApplyResearchWikiMerges` as the research wiki built them, at
`/work/.notes`; `TestSwarmApplyOwnNotesNotADirectory`: a `notes` link
on `main` neither followed nor replaced, the run's note kept with the
warning, and the run collected). Not established: the swarm's key cloning and pushing
the real repository over the product's SSH remote, and the first pass
after the move, which its smoke reads.

**2026-11-09, the collection's kept lines.** The collection's kept lines
(sections 2, 7.2, 7.5, 7.6 and 7.7; decision [86](swarm/decisions/0086-the-collections-kept-lines.md)) are Go tests on
the Fakes and real git in temp directories, `internal/swarm/cmd`:
`TestSwarmAbandonedWorkerKeepsItsCommits` (an abandoned worker run's
commits fetched into the mirror as its ref, `kept` in its result, and
its clone removed though it holds a mode-000 directory);
`TestSwarmAbandonedWorkerWithoutItsBranch` (a clone with no branch:
nothing kept, the warning, the run collected);
`TestSwarmCollectionRemovesAnUnreadableDirectory` (the same at a
collected run, the pass exiting 0); `TestSwarmOrphanEndedByTheExitMark`
(a run another `apply` started: abandoned with `out.md` whole or partial
and no `<run>/io/exit`, or an `exit` not a number; ended with it, an empty
`out.md` then *no output*, `exit 3` *failed* and `exit 127` a fault; a
run launched before the mark ended by its `out.md`);
`TestSwarmWorkerPostHoldsToTheLimitWithItsCheckBlock` and
`TestSwarmApplyLifecycle`'s pull request body (one blank line before the
block, and text and block within 60 000 bytes);
`TestSwarmSecondReviewerSkipsAMoveToReviewReady` (the pair's second
reviewer's T9 skipped with the warning when the issue was moved to
review-0-ready during its run); `TestSwarmCheckRestartedAfterItsApplyDied`
(a check with no end line and no container started again and the run
collected from it); and `TestSwarmApplyWorkFailures`'s rows *secret on
a merged branch* (in a commit only a merge brings in, not in the head's
tree) and *secret in a commit header* (the author). The member argv's
first four words are the `sh -c` line in `TestSwarmApplyReadyToPlanning`.
Not established: the `sh -c` line in the real image, a member run
writing `<run>/io/exit` and a `docker stop` of one taking the 30 seconds, which
the maintainer's smoke reads.

**2026-11-09, the launch and the notes.** The launch's and the notes'
kept lines (sections 7.1, 7.2, 7.3, 7.6 and 7.7; decision [88](swarm/decisions/0088-the-launch-and-the-notes.md))
are Go tests on the Fakes and real git in temp directories:
`TestSwarmApplyResourceCheckedAtTheLaunch` (a resource made a link
outside the workspace after the pass's validation: no mount of it, the
pair's second reviewer's launch *resource refused*, the issue home);
`TestSwarmSecondReviewerGoesHome` (the pair's second reviewer, the first
having approved, takes the issue from review-1-in-progress to
review-0-ready on its fault, its launch refused, its clone failing, and
its stale, discarded and abandoned ends);
`TestSwarmApplyContinuedPullRepositoryRemoved` (a worker continuing a
pull request whose repository left `repos`: the launch's guard, *bad
slices*); `TestSwarmApplyResearchWikiMerges` (the host's clone clean
after `notes kept`, and made again when deleted during the run);
`TestSwarmApplyOwnNotesNotADirectoryNothingWritten` (`notes unchanged`
for a run that wrote nothing under a `notes` that is a file);
`TestSwarmApplyOwnNotesBecomeALink` (a `notes/` made a link during the
run is never written through: the run's commit on its own branch); and
in `internal/swarm/reconcile`, `TestReadNotes` (a page whose name holds a
control character is no note).

**2026-11-09, the pass and the gates.** The pass's and the gates'
kept lines (sections 2, 5, 6, 7.7, 10, 11 and 12; decision [89](swarm/decisions/0089-the-pass-and-the-gates.md))
are Go tests on the Fakes: `TestSwarmApplyHolds` (`blocked by no
issue`: a `Blocked by #<m>` the forge does not hold launches, warned, in
the pass and in `status`); `TestSwarmApplyMergeRefusedNoHead` (T16's
note naming no head); `TestSwarmFaultPauseOrder` (the end line's
nanoseconds; a whole second ordered before its fractions; two faults
ended after this process's own pause nothing);
`TestSwarmApplyLoopTwoSignalsInAPass`,
`TestSwarmApplyLoopSecondSignalAfterAPass`,
`TestSwarmApplyLoopLeavesNoWatcher` and
`TestSwarmApplyLoopSignalSkipsTheMergeStep` (the loop's signals);
`TestSwarmApplyLifecycle` (the pull request's label the issue's at the
pass's end); `TestSwarmApplyGateNoteOnEachGating` (a revised plan and a
stage moved with the flag on each noted, a blocked issue not) and
`TestSwarmApplyBlockedGateNote` (the quoted line cut; a block lifted
since its note; an issue moved with its flag cleared while still
blocked, flagged again with the note that blocked it).

**2026-11-09, rounds, briefs and the forge.** The rounds', the briefs'
and the forge's kept lines (sections 5, 6, 7.3, 7.4, 7.5, 10 and 11;
decision [90](swarm/decisions/0090-rounds-briefs-and-the-forge.md)) are Go tests: `TestRoundDiffLeavesOutABaseMerge`
(the round r > 1 diff run as the Task text writes it, with real git,
after a merge of `base`), `TestRenderAdversaryRoundTwo`,
`TestRenderAdversaryNoChange` (the worker's text naming the direction),
`TestRenderReviewCompact`, `TestRenderWorkerRevisionCompact` and
`TestRenderRoundLinesAnswer` (round lines named by their head);
`TestSwarmApplyDescriptionIsNoAnswer` (the reviewers' turn reading the
answers from the comments); `fence.TestLine`, `TestShift`,
`TestSlicesInsideAFenceWithAnInfoLine` and `TestMilestonesAndTitles`
(one fence reading, CommonMark's close); `TestFakeRelabel` and
`TestFakePullsReviewsAndMerge` (the Fake's `remove == add` and its
refusal order); `TestGiteaLabelIDsOncePerPass`, `TestGiteaMerge` and
`TestGiteaReview` (the Swagger's empty bodies);
`TestSwarmApplyLoopMilestonesReadClosedOnce` (the milestone step's
closed lists, and `NewPass` at each pass).

**2026-11-09, the maintainer's verbs and status.** The maintainer's verbs' and
`status`'s kept lines (sections 2, 5, 7.6 and 11; decision [91](swarm/decisions/0091-the-maintainers-verbs-and-status.md))
are Go tests on the Fakes: `TestSwarmStatusWritesNothingOnAFailure`,
`TestSwarmStatusPullClosedUnmerged`, `TestSwarmStatusBriefsShareAName`
and `TestSwarmStatusAutoKeepsOldJobs` (`status`);
`TestSwarmApplyNoteOnAMovedIssueBlocksNothing` and
`TestSwarmApplyRoundLimit` (`moved during the run`: the notes that
blocked nothing); `TestReadSecretsKeepsTheNamesAsked`;
`TestSwarmMaintainerBlankComment`, `TestSwarmMaintainerRunAgainPostsOnce`,
`TestSwarmMaintainerMergeBackRunAgain`,
`TestSwarmMaintainerKeepsTheFlagWhereGated`,
`TestSwarmApplyGateNoteAfterABlockLifted`,
`TestSwarmMaintainerFlagRemovalRefused`,
`TestSwarmMaintainerStep29Refusals`, `TestSwarmMaintainerClass` and
`TestSwarmFlagClearedOnEveryTransition` (the verbs).

**2026-11-09, the configuration.** The configuration's kept
lines (sections 3 and 11; decision [92](swarm/decisions/0092-the-configuration.md)) are Go tests in
`internal/swarm/declare`: `TestWizardOwnIssuesRepository` (question 1's
default leaving out a `swarm-<name>` clone; the follow-up's default on
the file's `notes` only for the file's own `forge.repo`; question 35's
wiki `yes` refused for an undeclared issues repository, asked again,
and under `--defaults` the error) and `TestValidateNamesTheField` (the
`wiki` row).

**2026-11-09, the collection and the merge step.** The collection's and the
merge step's kept lines (sections 2, 5, 7.6, 7.7, 10, 11 and 12;
decision [93](swarm/decisions/0093-the-collection-and-the-merge-step.md)) are Go tests on the Fakes with real git for the
mirror: `TestSwarmApplyFetchFailsTwice` (a clone whose branch cannot be
fetched: the first failure the pass's error and the issue held, the
second the failure *fetch failed*, after a clean exit, a fault or a
timeout, the note naming git's error with `<state>` for the state
directory or withholding a message that quotes a secret, and the run
collected); `TestConflicts` (`Git.Conflicts`: clean, the conflicting
paths, and a head the mirror does not hold an error);
`TestSwarmMergeStepRecomputing` (a `false` whose head merges on the
mirror waits, then merges); `TestSwarmApplyNotMergeableBackToTheWorker`
and `TestSwarmApplyNotMergeableRetried` (the direction naming the
file); `TestSwarmMergeStepMirrorCannotTell` (the forge's report
standing); `TestSentBack`, `TestSwarmMergeStepSentBackTwice` and
`TestSwarmMaintainerMergeSentBackTwice` (T25's second time: the issue
blocked by the merge step, the verb refusing).

**2026-11-09, whose pull requests count.** Whose pull requests count and
when the owner proposes (sections 1, 5, 6, 7.3, 7.4, 10 and 11;
decision [94](swarm/decisions/0094-whose-pull-requests-count-and-when-the-owner-proposes.md)) are Go tests on the Fakes: `TestGiteaPulls` and
`TestFakePullAuthor` (`Pulls` keeping a pull request opened by one of
`openers` in any case, a maintainer's among them, and dropping another
login's); `TestSwarmMaintainerCurrentPullOpeners` (an untrusted login's
later-slice pull request never the current one, so `approve` and
`merge` act on the swarm's; a trusted maintainer's own current);
`TestSwarmApplyBatchTrigger`'s `no active brief` (a `draft` brief only:
no batch run, no `owner-held`, `status`'s `State:` line naming the
hold, and the batch running once the brief is `active`) and
`TestSwarmStatusAfterInit` (the hold named after `init`).

**2026-11-09, the prompts.** The prompts' kept lines
(sections 4, 7.3 and 7.4; decision [95](swarm/decisions/0095-the-prompts.md)) are Go tests in
`internal/swarm/reconcile` and `internal/swarm/declare`:
`TestRenderIssueThreadCompact` (three plans and the maintainer's
answers: the newest plan and the owner's newest entry whole, each
earlier plan its heading alone, every comment not the swarm's whole;
the owner's prompt alike), `TestRenderIssueThreadStopsGrowing` (the
fifth to the seventh plan within two superseded headings and two
answers of each other), `TestRenderIssueThreadKeepsPlan` (the accepted
plan whole under a newer `BLOCKED:`), `TestRenderArchitectQuotes` and
`TestRenderArchitectReady` (the quoting sentence in the writing and the
revising text with two repositories, absent with one), and
`TestDefaultPromptsAreSectionFours` (the default architect persona's
new line, until decision [113](swarm/decisions/0113-documentation-is-a-duty-of-the-roles-and-the-default-persona.md) removed it). Not established: an architect on
the real swarm quoting what the worker copies, which the next
multi-repository plan shows.

**2026-11-09, the configuration and the unit.** The configuration's and the
unit's kept lines (sections 3 and 11; decision [96](swarm/decisions/0096-the-configuration-and-the-unit.md)) are Go tests:
`TestWizardDefaults` (a new entry's `protected` naming `.claude/` and
`.grok/`), `TestWizardOwnIssuesRepository` (under `--defaults`, question
4 answering the `swarm-<name>` clone's repository, its `briefs/` in the
resources and question 35 asking for `notes`; a `swarm-` clone on
another host passed over), `TestFormatIsSectionThreesExample` (section
3's example against the defaults) and `TestSwarmInitDefaults` (the
printed unit's `TimeoutStopSec=45min`). Not established: a restart of
the installed unit waiting out a running member, which only systemd
shows.

`runner.Fake` implements the runner interface the first launch defines (start a
run, list the running set, stop one): it records each launch's spec,
writes the canned `out.md` (and, for the worker, commits in the clone;
for the owner and the architect, notes in the copy at `/work/.notes`) that the
test scripted for (issue, role, run), reports the canned exit and
standard output, and runs a check as a scripted exit and output.

**Seams for revision 6** (2026-11-10, when the swarm repository became
the swarm's root). Each change tested here first, on the Fakes, every
test with real git in temp directories for the clone and the mirrors;
the first five tested both layouts wherever they touched the lookup,
and the last removed the old one's fixture, each kept test running
once, on the clone.

| Built | Seam | Tested against | What it pins |
|---|---|---|---|
| 2026-11-10: finding the swarm and its secrets | finding the swarm | real temp folders: a bare clone of a swarm repository with no `.daisy/` anywhere, a workspace in the old layout, both | every verb run from the clone and from a folder inside it; the old layout found from its workspace; a clone found before the old layout; the old layout's configuration folder, which holds `swarm.json` and no `.git`, never taken for a root; the not-found message of section 3 |
| 2026-11-10: finding the swarm and its secrets | the secrets | a temp `<state>`, `ops.Fake` | `<state>/env` read and never run, the environment's fallback, a file of mode `0640` or `0604` refused with section 3's message, the old layout's `.env.sh`, a `.env.sh` in the clone warned; `check-secrets` learning the swarm's variables, with its row in docs/cli.md |
| 2026-11-10: finding the swarm and its secrets | the unit | `ops.Fake` | `%f` and `<instance>` the swarm's root; docker and `id` run there |
| 2026-11-10: product repositories by forge name | the mirrors' remotes | upstream bare repositories, keyed by URL | `<url>` made from the clone's `origin`; `remote.origin.url` and `core.sshCommand` recorded in each mirror, changed and unset with the configuration, and read by the fetch and the push; with no clone of any product repository on the machine, a pass fetches, a worker pushes and the notes publish (the claim) |
| 2026-11-10: product repositories by forge name | `declare`: `repos[].repo`, `ssh_command`, the clone's `origin` | real temp clones | each new row of section 3's error table byte for byte; the example of section 3 written by `Format` again, its test pointed back at section 3 |
| 2026-11-10: product repositories by forge name | the wizard | a scripted `Ops.Prompt` | question 1 as forge names, its defaults and each `ssh_command` from the clones under the working folder; question 4 refusing a declared repository |
| 2026-11-10: members read pushed content | the resources and the briefs | `forge.Fake`, `runner.Fake`, the mirrors | an edit to a brief in the clone, not pushed, reaching no prompt and no mount, and pushed, reaching the next pass's (the claim); `<name>:<path>`; a reference at a tag and at a commit, fetched once; the `resource` lines; *resource refused* for a path not at the commit and for a pin not fetched; one mount, `/work/.resources`; a `Brief:` line in the old layout's path matching its brief |
| 2026-11-10: the notes about each product, and drift | `repos/<name>.md` and Drift | `forge.Fake`, `runner.Fake`, the mirrors | a worker in the second declared repository given its `repos/<name>.md` and not the first's, the owner and the architect every one, a file absent adding nothing; `init`'s seed; the drift lines on `status` each time and on `apply` once per change, cleared after a commit and a push (the claim) |
| 2026-11-10: `init` creates the swarm repository | `init` | `forge.Fake` with the three calls (`Repository`, `CreateRepository`, `AddCollaborator`), `gitea` over recorded pairs, an upstream bare repository | `init --defaults` from a folder holding no swarm repository's clone: the repository created with the maintainer's token, the access given, the clone made, the tree seeded, committed and pushed, `<state>/env` written `0600` once, the mirrors made, the labels made with the swarm's token, each write's line naming its token, then `apply --once` running a pass (the claim); an existing repository adopted; a second run writing nothing; each refusal |
| 2026-11-10: `init` creates the swarm repository | smoke | the Gitea instance, a scratch `swarm-<name>` repository created and then deleted | the three calls and the labels, run by the orchestrator with the maintainer's say-so on the maintainer's token, or by the maintainer |
| 2026-11-10: the old layout retired | the old layout retired | real temp folders, `forge.Fake`, `runner.Fake`, the mirrors, the cli over an in-memory Gitea | the old layout's `<ws>/swarm/swarm.json` found by no verb (`init` taking the workspace as its folder) and reported by no `check-secrets`; `repos[].path` and `wiki` refused by the parse as unknown fields; an issue's `Brief:` and a batch's `Met:` line naming a brief by the old workspace path matching no brief; every kept test of the old fixture, the research notes' among them, run on the clone (the claim: `git grep swarm/swarm.json internal/` empty, and the suite passing) |
