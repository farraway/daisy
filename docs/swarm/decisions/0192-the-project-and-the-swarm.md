# 0192. The project and the swarm

From Step SP0 (the maintainer's ruling of 2026-12-03). Recorded as
direction: **not built, and no contract changed; the split follows
R10**, the roadmap's last item. Until then `docs/swarm.md` holds as it
stands, and section 1 points here.

**Superseded by decision [194](0194-the-platform-divided-by-max-members.md)**
(Step SP1 of the plan implementing the 2026-11-19 swarm roadmap, on the
maintainer's ruling of 2026-12-06): a swarm's boundary is the platform,
not the project; one swarm serves one project, and each swarm's
`max_members` is its reservation of the machine. The direction below,
one swarm shared by several projects and the split after R10, is
withdrawn, and with it the first unclean seam (cross-project capacity).
The field placement below is kept as hygiene: new work carries no
assumption that a swarm is shared, and keeps the project's parts and the
swarm's apart where it touches them.

**Why.** A swarm is bound to one product (section 1, Four levels), and
each swarm caps only itself: `max_members` counts the containers of
this swarm, and a credential's pacing (`keys.<provider>.tokens`)
counts the runs of the swarm that reads it. Two swarms on one host
contend blindly for its CPU and for each credential they share; a
swarm shared by both would schedule them as one. The split fits the
direction that anyone can set up a swarm quickly, on any forge, host
and agent: a swarm set up once serves each project added to it.

**The ruling** (the maintainer's, 2026-12-03). The issues, the docs,
the notes, the prompts and the rules are a **project**, not a swarm.
The **swarm** is the reconciler, run on the maintainer's side, and the
containerized members, which could be shared across several projects.

**The principle.** The swarm owns what is scarce: the credentials, the
slots and the machine. The project owns what is particular: its
backlog, its rules, its prompts and its repositories.

**Meanwhile.** New work does not deepen the coupling: a new key in
`<state>`, a new record or a new name carries the project, not the
issue number alone.

**The fields.** Each field of section 3's `swarm.json` table, placed.

The project's:

- `forge.repo`: the repository that holds the project's issues (its
  backlog), its briefs and, with `notes`, its notes. Section 3 calls
  it the swarm repository; under this ruling it is the project's.
- `forge.board`: the view of the project's issues.
- `repos` and each field of an entry, `repos[].name`, `repos[].repo`,
  `repos[].check`, `repos[].deps`, `repos[].services`, `repos[].env`,
  `repos[].dockerfile`, `repos[].protected` and `repos[].rulings`: the
  project's repositories, their checks and environment, and its rules.
  `repos[].image` too: a product image built `FROM` the member image
  is the project's environment; the member image it builds from is the
  swarm's (below).
- `base`, `max_rounds` and `owner.max_open_proposals`: how the
  project's work flows.
- `qa`, `qa.merges` and `qa.tag`: when the project is explored.
- `resources`, `references`, `notes` and `prompt_parts`: what the
  project's members read.
- `trusted`: the maintainer's logins are the project's. The swarm's
  own login, which `init` appends, is the swarm's account's, so the
  list splits by entry.
- `gates.triage`, `gates.plan` and `gates.merge`: the maintainer's
  decisions on the project's work.
- `budget`: what the project may spend.
- `notify`: how the project's maintainer hears of what waits.
- (each persona), its prompt `prompts/<role>.md`: the project's prompt
  for the role.

The swarm's:

- `forge.kind`, `forge.api`, `forge.token_env` and `forge.commit_email`:
  the swarm's forge account, where it is, its token and its address.
- `repos[].ssh_command`: a credential, the identity the host's git
  reaches a repository with; the project names the repository, the
  swarm the key that reaches it.
- `keys` and `keys.<provider>.tokens`: the credentials and their
  pacing.
- `max_members`, `timeout` and `interval`: the machine, its slots, a
  run's wall clock (its check's, its dependency step's and a `notify`
  command's with it) and the reconciler's cadence.
- `personas.<role>.provider`, `personas.<role>.model`,
  `personas.<role>.effort`, `personas.<role>.fallback` and
  `personas.<role>.slots`: the model a role runs and the credential
  slots it may take. `personas.<role>.co_author` is retired (decision
  [176](0176-the-co-author-is-the-models.md)) and has no side.
- Outside the table: the member images (the base `daisy-member:1`),
  the reconciler and `<state>`.

**The unclean seams**, where today's contract mixes the two:

1. **Cross-project capacity.** With one swarm serving several
   projects, `max_members` and each credential's pacing are shared,
   and when the slots are short something must choose whose job
   launches next. That needs a priority rule between projects, which is
   the maintainer's to make; this decision makes none.
2. **The state keyed by issue number alone.** `<state>/jobs/<n>`, the
   runs under `<state>/runs/`, the journal, the metrics rows and the
   interventions name a job by its issue number, which two projects
   share. The split keys them by project too; meanwhile a new key
   carries the project.
3. **`personas`.** It mixes the project's prompts, one per role, with
   the swarm's model choice, and `personas.<role>.by_label` joins them:
   the project's labels choose the swarm's models.
