# Daisy — the root, for agents

Four words have fixed senses here. The **root** is this repository,
installed at `$DAISY_ROOT`, public as it is. A **home** is one context's
data and configuration, its own git repository, found by name through the
registry `$DAISY_CONFIG/homes` (default `~/.config/daisy/homes`). A
**workspace** is a directory bound to a home by `daisy init`, through its
`.daisy/` directory. An **identity** is the git author a workspace's own
commits carry, defined in a home (`gitconfig`, or `identities/<id>`), and
naming one at `init` chooses the home as well. `docs/home-management.md`
has the rules; `env.Resolve` in `internal/env` is the code.

This file is for work on the root itself: the Go binary, the prompts, the
skills, the templates and the documentation. Cursor and Claude Code apply
it when a file in this directory is edited. The user-facing workflows
(tasks, journal, projects, plans) are `prompts/daisy.md`, loaded through
the generated `AGENTS.md` of each workspace; `README.md` is the account of
what Daisy is for and why it is shaped as it is.

## Layout and the dependency rule

`daisy` is a Go binary (`go 1.27`, standard library only); no bash under
the root runs but the acceptance suite (`tests/`), and no Go file sits at
the root. `cmd/daisy/main.go` is `os.Exit(cli.Run(ops.Real(), …))` and
nothing else; `cmd/daisy` also holds the functional tests, which call the
same `cli.Run` with an `ops.Fake` built around a temp machine. Every
package's tests run under `internal/testenv`, which pins what the git they
start reads: `HOME`, `USER`, no global git config but one a package sets
once for all its tests (`MainWithGitConfig`; `internal/swarm/cmd`'s
holds the maintainer's identity), so that its tests can call
`t.Parallel`, as `internal/swarm/cmd`'s do; a test that changes
process-wide state (`t.Setenv`, the working directory, a package-level
variable) or fails when the wall clock outruns it does not. A lock this
process released stays held by a child it forked meanwhile until the
child's exec; `Lock` (`internal/ops`) waits for that child rather than
refusing the process its own lock, as parallel tests forking git would
otherwise see.

**Standard library only** holds with the two formats read today by
parsers written by hand, the shell subset of `.env.sh`
(`internal/env/shellenv.go`; a workflow step's `run` is split into
words the same way, without expansion, by
`internal/swarm/ci`), and the YAML subset of a test
services file and a workflow
(`internal/yamlsub`, about 670 lines, refusing a whole file it does not
read in full); another non-JSON format is the trigger
to revisit it, since a third such parser would cost more than the
dependency it avoids.

| Package | Holds |
|---|---|
| `internal/ops` | every side effect in one value: `Real`, `ReadOnly` (refuses every write; since the swarm build it lets a forge `GET`/`HEAD`, `docker ps` and `docker inspect` through for the read-only commands), `Fake` |
| `internal/env` | root, registry, workspace, home, identity and projects resolution; `.env.sh` read without being run; the homes a root commit leaves out (`RootExclusions`) |
| `internal/cli` | `Run` and the command table (`internal/cli/table.go`), from which the help, `docs/cli.md`'s tree and the Command Reference below are rendered |
| `internal/verb` | the frame every command runs in: `Context` (built by the cli, the swarm's `Swarms` wired in), `UsageError`, `ErrReported`, `ReadOnly` for a `--healthcheck` hook and the `--json` report (`PrintReport`, `WriteJSON`); the two command packages name its `Context`, `Value` and `UsageError` as their own (type aliases) |
| `internal/commands` | one function per command, the swarm's verbs aside |
| `internal/swarm/cmd` | one function per `daisy swarm` command, the swarm's verbs; `Swarms`, the swarm's half of check-secrets and metrics (`verb.Swarms`) |
| `internal/todo`, `internal/journal`, `internal/gitx`, `internal/prompt`, `internal/skill`, `internal/identity`, `internal/settings`, `internal/workspace`, `internal/plan`, `internal/feedback`, `internal/metrics` | the domain packages behind them; `internal/gitx` makes the one commit every command that changes an existing home ends in (`plan new`, `feedback`, `eval --record`, `metrics add`, `swarm apply`'s metrics rows and a hand-run `rotate` leave their writes to the next commit) |
| `internal/yamlsub` | the YAML subset read by hand (Standard library only, above): a services file's and a workflow's reader |
| `internal/health` | `daisy healthcheck`: the checks, the TTL stamp and the publication scan |
| `internal/swarm/state` | `<state>`, a swarm's runtime state on this machine: `state.Dir`, each file of `docs/swarm.md` section 2 a method, and the pause |
| `internal/swarm/declare` | `swarm.json`, its validation and `init`'s wizard; the secrets file, `<state>/env` |
| `internal/swarm/ci` | the declared check compared with the forge's CI workflows: a warning per difference |
| `internal/swarm/lifecycle` | the state machine of `docs/swarm.md` section 5: the stage labels, the flags, the terminals and the transition table T1–T35, importing nothing of the swarm |
| `internal/swarm/forge` | the forge seam: `Adapter`, `gitea`, `Fake` |
| `internal/swarm/provider` | each agent CLI's argv and what its output reports |
| `internal/swarm/runner` | the containers: `Docker`, the login slots, `Fake` |
| `internal/swarm/mirror` | the host-side git: the mirrors under `<state>/git`, the references, the clones members work in |
| `internal/swarm/classify` | a failed check's classification: the infrastructure's signatures, the packages a change does not touch |
| `internal/swarm/reconcile` | the trigger rule, the prompt files, `apply`'s pass and `status`'s report |
| `internal/swarm/brief` | the briefs: `Status:` lines and milestone headings |

**Dependency rule:** `cli → {commands, swarm/cmd} → verb → {domain
packages} → ops`, `internal/verb` a layer of its own, which no domain
package imports, and neither command package importing the other; the
swarm's domain packages (`internal/swarm/*`) may import the core's, never
the reverse, and the swarm has one way in: no package outside
`internal/swarm` imports one of it but the cli, which imports
`internal/swarm/cmd` alone, wiring its verbs into the table and its half
of the core commands that report on a swarm (check-secrets' variables,
metrics' reverts) into every `Context` as `verb.Swarms`, which those
commands ask (nil: Daisy without the swarm), so `internal/verb` holds
the swarm's place as its own `Place`; nothing above `ops` calls `os`, `os/exec`
or `time.Now` itself: no package but `ops` imports `os`
(`internal/testenv`, which pins a test's environment, and
`cmd/daisy/main.go`, which hands the process's streams to `cli.Run`,
excepted), names anything of `os/exec` but its `ExitError` type, or reads
or waits on the clock through `time`. `TestDependencyRule`
(`cmd/daisy/rules_test.go`) parses every non-test Go file under `cmd/`
and `internal/` and fails on an import against the arrows or a use of
these, naming the file and line. A read-only command
is marked `ReadOnly` in the table and the cli runs it under `ReadOnly`, so
it cannot write by accident; its help prints the mark as `(read-only)`,
never written by hand, and `docs/cli.md` names each command's wrapper. Each command's `--healthcheck` hook is a `Health`
function in the table; `daisy healthcheck` runs them in-process as its
`Component:` lines, and every command that writes the day's tasks or
log (`log`, `done`, `add`, `cancel`, `priority`, `new-day`, `new-week`)
runs the whole check in-process before it writes.

**Errors:** a new error in a domain package is a lower-case Go error
wrapping its cause with `%w` ([Go Code Review Comments, Error
Strings](https://go.dev/wiki/CodeReviewComments#error-strings): it is
combined into other messages); the command that returns it adds the
`Error: ` prefix and the fix (`fmt.Errorf("Error: %w", err)`), since
`cli.invoke` prints a command's error as it stands and prefixes only a
usage error, and the workspace's resolution error when it lacks the
prefix (`TestInvokePrefixesAResolveError`). The existing `Error: ` sites stay as they are.

**Build and gates.** `make build` writes `bin/daisy` (gitignored); `daisy
install` links `~/bin/daisy` to it and does not build. `make install-dev`
is the one command that installs a root as its remote has it, from
anywhere as `make -C "$DAISY_ROOT" install-dev`: a fast-forward pull, the
build with a writable `GOCACHE`, `daisy install --update`, then a failure
unless `~/bin/daisy`'s `daisy version` (the commit Go stamps into a binary
built in a checkout) is the root's HEAD exactly: a tree with changes git
status shows, an untracked file included, fails it too. `daisy test` builds,
runs `go test ./...`, then drives the acceptance suite through the binary
(`make test` is `daisy test`); the suite refuses a `daisy` on `PATH` that
is not this root's `bin/daisy`, so a stale link cannot run another
checkout's code against its cases. `make check` (gofmt, vet, `go mod tidy
-diff`, `go test -race`) runs before every root commit, and so does `daisy
healthcheck --force` against this root (`PATH="$PWD/bin:$PATH"
DAISY_ROOT="$PWD" daisy healthcheck --force` from the root). `go test`
runs a fuzz target's seeds only; `make fuzz` runs each target on
generated inputs for `FUZZTIME` (30s by default). No test runs
through the real environment: a test builds its own machine (temp root,
home, registry, workspace) and pins every variable the program reads; no
step, live run, fixture or probe writes a real home (`prompts/praxis.md`
rules 14–15).

## Publication Hygiene

The root is public: pushing it to its remote publishes it. Every file git
would keep in it, tracked or untracked but not ignored, is published
verbatim; there is no mirror, no copying step and no sanitising pass.
Treat every system file (code, prompts, docs, templates, skills, tests,
dotfiles) as already public. Personal data lives in the homes, each its
own repository, never the root's, which Daisy refuses; untracked files
under a registered home placed inside the root's directory are left out
of root commits and of the scan alike.

**The hygiene scan is the gate.** `daisy healthcheck` scans the
publishable surface — `git ls-files --cached --others --exclude-standard`
in `$DAISY_ROOT`, an untracked file under a registered home inside the
root excepted (`env.RootExclusions`, the list a root commit leaves out); a
file is its content, a symlink its link text (what git publishes), every
path its name, and a file staged differently from the worktree its staged
blob — for identifying terms derived from the machine at run time, never
from a hardcoded list, which would itself leak: every registered home's
name, `$USER`, the git author (`user.name`, `user.email`) configured in
the root's repository and in each usable home's, and literal `$HOME/`
paths. A term
is matched without case, as a whole word at each of its edges that is a
letter, digit or `_` (so `$HOME/` is found inside a longer path). Run
`daisy healthcheck --force` before every root commit: it is the only gate
between the tree and the public remote, and a cached pass reflects the
tree as it was. The scan is a net, not the standard: it cannot catch
personal *content* that contains no known term, and it says nothing about
a file it considers unpublishable. Write system files as if they were
already public.

**A declared term is let through, and every scan says so.** A derived
term that is an ordinary word (a home named `notes`, a `$USER` that is a
common name) fails the scan wherever the word is used. The per-machine
file `$DAISY_CONFIG/hygiene-skip` (default
`~/.config/daisy/hygiene-skip`, beside the registry and outside the
root) lists terms the scan does not look for: one per line, each
trimmed, blank lines and lines starting with `#` aside. A line skips the
term it equals without case, never a part of a term or a longer term
holding it (`notes` does not skip `notes@example.net`). Every scan
`daisy healthcheck` prints (not a cached pass, nor the silent check
the commands that write the day's tasks or log run first) says `⚠ Publication
hygiene: skipping declared term(s) …` with the file's path, names a line
that matches no derived term as unused, and skips nothing when the file
cannot be read or is not a regular file (a FIFO is never opened); a pass
counts the terms it skipped. A list that resolves inside the root fails
the check and skips nothing: a push would publish it. Declaring a term that does identify someone (the OS
username, a real home's name, an email address) switches the gate off
for that term: the scan no longer looks for it in any file. Declare only
a word that system files use as a word.

**`.gitignore` is the publication boundary.** It is the single declaration
of what does not ship, honoured by the scan and by git alike. Every line
in it names its cause, what writes that path under the root: the binary
`make build` writes (`bin/`), OS artifacts, secrets (`.env.sh`, which
`check-secrets` reads in a workspace), and what `daisy init` and `daisy
plan new` write when the root is itself bound as a workspace, to any
home (`.daisy/`, its stage and previous names, `PLAN.md`, `*_PLAN.md`,
`.claude/skills/`, `.claude/commands/daisy.md`,
`.claude/settings.local.json`, `.agents/skills/`, `.cursor/rules/`,
`.cursorignore`): files that sit inside `$DAISY_ROOT` and would otherwise
publish. Those lines name whole directories under the root's own
comment, never a home's skill, and not under `init`'s header: `init` adds
no line a repository's `.gitignore` already ignores, so binding the root
leaves the file as it is and `clean` finds no block there to strip. A
line without a cause goes. Two consequences:

- Keep ignore rules in `.gitignore`. A global `core.excludesFile` or a
  `.git/info/exclude` entry hides a file from the scan on this machine
  only, and a clone elsewhere would commit it: the one divergence that
  turns the check into a false negative.
- Adding a per-machine artifact to `$DAISY_ROOT` means adding it to
  `.gitignore` in the same change. Until then it is public.

**Never write into system files:** real home names, the OS username, real
people's names or emails, employers, forge hosts, the names of the
products a swarm works on, or absolute paths under `$HOME`.

**Use the standard substitutes:**
- `$DAISY_ROOT`-relative paths, `~` or `$HOME`; never `/home/{user}/...`
- Placeholder home names: `work`, `personal`, `example` in docs;
  `testhome` in test fixtures (the scan exempts these four)
- `Jane Doe <jane@example.net>` for identities in examples
- `<forge-host>`, `<owner>/<repo>` and `<ws>` for a forge, a repository
  and a workspace, as `docs/swarm.md` uses them
- `~alias` notation for people

Real names belong only in a home (`gitconfig`, `identities/`, the data),
in `~/.config/daisy/` and in git config: never in the root's own content,
which is everything a root commit takes.

## Data formats

Daisy's data files have exact formats that the binary parses and the
prompts edit. When modifying any of them, preserve the format exactly.

**Todo.txt** (`docs/todotxt.md`, `docs/task-format.md`):
- Active: `(PRIORITY) YYYY-MM-DD Description +Project @context`
- Completed: `x YYYY-MM-DD YYYY-MM-DD Description +Project @context` (no priority)
- Cancelled: `z YYYY-MM-DD YYYY-MM-DD Description +Project @context` (no priority)
- Never change the date format (always `YYYY-MM-DD`); never add or remove
  the priority parentheses on an active task by hand (`daisy priority`
  changes a priority); never keep a priority on a completed or cancelled
  task; never reorder fields; preserve every space.

**Today.md** (`docs/templates.md`):
- Preserve the heading levels (`####`) and the checkbox forms `- [ ]`,
  `- [x]`, `- [z]` (note the spaces); never add or remove blank lines
  between sections.
- Time is `HHMM` (24-hour, no colon); a log entry is `- HHMM message`
  (one dash, the time, one space, the message; no second dash).

**Journal.md** (`docs/logging.md`): append daily entries; abridge only
during the weekly review; it may be modified only to consolidate quiet
days, update `~alias` forms or fix ordering errors; never delete
stakeholder interactions, task progress or retrospective content.

## Command Reference

Generated from the `cli` table: edit the table in `internal/cli/table.go`,
then replace the block below with the output of `daisy help --markdown`.
`daisy healthcheck` warns when the two differ, and `go test` fails.

<!-- BEGIN command reference: generated by `daisy help --markdown`; edit the cli table, not this block -->
| Group | Command | What it does |
|---|---|---|
| Workspace | `daisy init [<identity> [path]]` | Bind a workspace to an identity and its home (bare: re-initialize this one) |
| Workspace | `daisy clean [-f]` | Remove Daisy from this workspace |
| Workspace | `daisy status [--json]` | Home, identity, projects, today's counts, active plan (read-only) |
| Workspace | `daisy files [--json\|<name>]` | Resolved real paths for every home file, or the one path <name> names (plan, today, todo, …) (read-only) |
| Workspace | `daisy list [--json]` | Active prompts and installed skills (read-only) |
| Workspace | `daisy help [<command>\|<skill>\|--markdown]` | This help, detail for one command or skill, or the Command Reference (read-only) |
| Day | `daisy new-day [--quick] [--force]` | Start a new day, unless today has started (--quick: a week if one turned; --force: even so) |
| Day | `daisy new-week [--quick] [--force]` | Start a new week, or the day when this week has started (--quick: as new-day --quick; --force: a week even so) |
| Day | `daisy log <message...>` | Add a log entry to today.md, quick-starting a stale day |
| Day | `daisy add <description> A\|B\|C\|D\|none` | Add a task to todo.txt, and to today.md when (A) or (B) |
| Day | `daisy done <pattern>` | Mark a task complete |
| Day | `daisy cancel <pattern>` | Cancel a task; the next new day deletes it |
| Day | `daisy priority <pattern> A\|B\|C\|D\|none` | Change a task's priority, and its section in today.md |
| Day | `daisy tasks [--all] [--todo\|--done] [--json] [pattern]` | Search tasks (read-only) |
| Day | `daisy projects [--archived] [--json]` | List active or archived projects (read-only) |
| Day | `daisy rotate` | Rotate journal.md into window files |
| Plans | `daisy plan new [--spec] <description> [+project]` | Create a plan (or an unregistered spec draft) |
| Plans | `daisy plan pickup <path>` | Promote a spec draft into a tracked plan |
| Plans | `daisy plan archive` | Archive the active plan |
| Plans | `daisy metrics [--swarm <owner>/<repo>] [--since <time>] [--json]` | Summary of the home's metrics CSV, by kind and model (read-only) |
| Plans | `daisy metrics add --step <s> [--plan <p>] [--range <r> [--repo <dir>]] [<flag> <value>...]` | Record a plan step: a row in the home's metrics CSV and in the plan's ## Metrics table |
| Homes and identities | `daisy home new <name> [path]` | Create a home; prompts for identity and location |
| Homes and identities | `daisy home add <name> <path>` | Register an existing home |
| Homes and identities | `daisy home list` | Registered homes and where they live (read-only) |
| Homes and identities | `daisy home remove <name>` | Unregister a home; its files stay where they are |
| Homes and identities | `daisy identity list` | Identities across registered homes (read-only) |
| Prompts and skills | `daisy prompt build [<home>]` | Rebuild AGENTS.md |
| Prompts and skills | `daisy install [--update]` | ~/bin/daisy and DAISY_ROOT; nothing under ~/.claude |
| Prompts and skills | `daisy feedback [--workflow <n>] <text>` | Record a prompt failure for optimization |
| Prompts and skills | `daisy optimize [--workflow <n>]` | Briefing: pending entries per target, current rules, rewrite flags (read-only) |
| Prompts and skills | `daisy optimize apply --workflow <n> (--rules\|--rewrite) <file> [--yes]` | Apply a proposal: diff, approve, archive, commit |
| Prompts and skills | `daisy eval [--record] [<case> [<result> [<notes>]]]` | List, display, or record an eval case result |
| Swarm | `daisy swarm init [--defaults] [--api <url>]` | Declare the swarm: swarm.json, prompts, labels |
| Swarm | `daisy swarm prompt build [--force] [--dry-run]` | Reseed prompts/ from this Daisy's defaults; an edited prompt is kept |
| Swarm | `daisy swarm apply [--once]` | Reconcile the forge: launch members, post their output, move labels |
| Swarm | `daisy swarm metrics --backfill \| --reprice [--dry-run] \| --scorecard [--since <time>] [--until <time>]` | Write each collected run's missing metrics row (--backfill), supersede a row its output now reads otherwise (--reprice), or print a scorecard row per merged slice (--scorecard) |
| Swarm | `daisy swarm status [--json] [--waiting \| --global]` | Stages, gates, running members, what waits for you (--waiting: that alone; --global: every swarm on this machine, from anywhere) (read-only) |
| Swarm | `daisy swarm health [--json] [--global]` | The swarm's silent stops: no apply, a run not collected, a hold only resume releases, no model left, a fault's pause; exit 1 on one, no forge call (--global: every swarm on this machine, from anywhere) (read-only) |
| Swarm | `daisy swarm list [--json]` | The swarms this machine runs: clone, home, pause; from anywhere (read-only) |
| Swarm | `daisy swarm journal [--json] [--issue <n>] \| --mark <run>` | The journal since the line marked seen (--issue: one issue's lines); --mark moves the mark, its one write |
| Swarm | `daisy swarm connect [--json]` | The connect briefing: journal by issue, waits with gate notes, questions, AUTHORITIES.md, metrics (read-only) |
| Swarm | `daisy swarm pause [<n>] [--type <type>] \| --global` | Launch no new member until resumed (with <n>, as the maintainer, on that issue; --type: record the intervention; --global: every swarm on this machine) |
| Swarm | `daisy swarm resume [<n>] [--owner] [--qa] [--capacity] [--main] [--type <type>] \| --global` | Launch members again and release the owner's held batch (with <n>, that issue; --owner, --qa, --capacity, --main: release that one hold alone; --type: record the intervention; --global: every swarm on this machine) |
| Swarm | `daisy swarm restart [--type <type>]` | Have the running apply re-execute itself, onto the installed build, after its next pass (--type: record the intervention) |
| Swarm | `daisy swarm triage <n> [--type <type>]` | As the maintainer: triage a proposal, proposal-posted to proposal-accepted |
| Swarm | `daisy swarm accept <n> [--type <type>]` | As the maintainer: accept the plan, plan-0-posted to plan-1-accepted |
| Swarm | `daisy swarm class <n> [--type <type>] routine\|architecture` | As the maintainer: set the job's class; Daisy passes a routine job's triage and plan |
| Swarm | `daisy swarm approve <n> [--type <type>]` | As the maintainer: approve the issue's open pull request |
| Swarm | `daisy swarm merge <n> [--type <type>]` | As the maintainer: merge the approved pull request, then next slice or close |
| Swarm | `daisy swarm unblock <n> [--cause <word>] [--start base] [--type <type>] <comment...>` | As the maintainer: comment, then clear swarm:blocked from the issue (--cause: retag the stop's cause; --start base: the slice's next worker run starts as with no kept run) |
| Swarm | `daisy swarm block <n> --by <m> [--type <type>]` | As the maintainer: hold the issue's job until #m is closed |
| Swarm | `daisy swarm replan <n> [--type <type>] [direction...]` | As the maintainer: have the architect re-plan the job, from your direction |
| Swarm | `daisy swarm amend <n> [--cause <word>] [--type <type>] <text...>` | As the maintainer: correct the job's accepted plan by an amendment the architect checks; on a blocked issue, then clear swarm:blocked (--cause: retag the stop's cause) |
| Swarm | `daisy swarm close <n> [--type <type>] [comment...]` | As the maintainer: close the issue, after the comment when given |
| Swarm | `daisy swarm intervene --type <type> [--issue <n>] <note...>` | As the maintainer: record an intervention no verb makes (a hand edit of swarm.json, a hand-published patch; --issue: on that issue) |
| System | `daisy commit [--root] <message>` | Commit the home repo (or the root repo) |
| System | `daisy healthcheck [--force]` | Run the system health check |
| System | `daisy check-secrets` | Check which secrets/tokens are configured (read-only) |
| System | `daisy test [filter]` | Run go test, then the hermetic acceptance suite |
| System | `daisy version` | The commit this binary was built from; also --version (read-only) |
<!-- END command reference -->

`docs/cli.md` is the contract behind each row: arguments, exit codes,
output, the `Ops` wrapper, writes and commits. A Go test
(`cmd/daisy/docs_test.go`) checks that every `daisy …` the documents name
is a row of the table with flags the table gives it, that every
repository path they name exists, that `docs/cli.md`'s tree is `daisy
help` byte for byte, and that every section of `docs/swarm.md` a Go
comment or string cites (`section 7.3`, `§5`) is one of its numbered
headings, and every decision it cites (`item 74`, or its file
`docs/swarm/decisions/0074-the-label-vocabulary.md`) is a file of
`docs/swarm/decisions/`.

Commands do not yet implement: priority floor rules, task preservation
from yesterday, quiet day consolidation, advanced sync validation, JIRA
sync, or log audit during retrospective. The agent does these by following
the prompts. After modifying commands or workflow logic, validate against
[`docs/test-cases.md`](docs/test-cases.md).

## Development Heuristics

**Prototype manually before automating.** When adding a new workflow or
modifying a complex command, do the operation by hand first: no commands,
no automation. The manual run reveals constraints and invariants that are
invisible in the abstract. Only after understanding what a correct manual
execution looks like should you codify it into a command or a prompt rule.
This holds most for multi-file operations (`new-day`, `new-week`) and
sync workflows.

**Read `prompts/praxis.md` before substantive work.** It carries the
rules this root is built by: read before inventing, scope as relatedness,
a claim per step that can fail (`skills/testing/SKILL.md`, with
`docs/testing.md` as its long form), a hostile review of each diff to a
stated gate, no silent failure, no dead code. Under a plan, the batches,
the review gate and its two passes (review and fix, then a check of the
fixes) are `prompts/plan.md` rule 22; a behaviour finding still open
after one more fix and check stops the batch, which hands back with it.

## The swarm, from an agent session

The swarm's code is `internal/swarm/*`, its verbs `internal/swarm/cmd`;
its contract is `docs/swarm.md`, its decisions one file each under
`docs/swarm/decisions/` and its history `docs/swarm-changelog.md`, and
`images/member/Dockerfile` with `images/member/entrypoint.sh` is the
member image. A change to the contract edits the sections it changes and,
in the same commit, adds a decision file and a line in the changelog; a
wording-only change, which makes no choice, adds no decision file
(`docs/swarm.md`, Changing this document). Three rules bind an agent
working near it:

- **`init` and `apply` are the maintainer's, from a terminal.** An agent
  session never runs them: the sandbox has no Docker socket, and the swarm
  must not depend on a chat being open. The `swarm` skill
  (`skills/swarm/SKILL.md`) is the agent's role: read `daisy swarm
  status`, the briefs and the runs; explain; draft; run a maintainer's
  verb only on the maintainer's yes, as the skill's rule 3 says (through
  `/daisy swarm connect`, an authority the swarm repository's
  `AUTHORITIES.md` grants is that yes for a write wholly within it).
- **Two tokens, two code paths.** The swarm's token (`forge.token_env` in
  `swarm.json`) is read by `init`, `apply` and `status`; the maintainer's
  (`DAISY_MAINTAINER_TOKEN`) by the maintainer's verbs (and `pause`
  and `resume` given an issue), which refuse when it
  equals the swarm's or is the swarm's account, by `apply` only to run
  a trusted maintainer's `/swarm <verb>` comment through those same
  verbs (`docs/swarm.md` section 6, The comment commands), and by `init` only to
  create the swarm repository and give the swarm's account access to it.
  Neither value is ever printed, written to a file Daisy makes but the
  swarm's secrets file, `<state>/env` (mode `0600`, outside every
  repository), or passed into a container (a member gets exactly one
  credential, its provider's).
- **Daisy writes nowhere but the places `docs/swarm.md` section 2
  lists:** the swarm repository's clone at `init` (its seeded files,
  their commit and its push) and at `prompt build` (the prompts it
  rewrites, their commit and its push), the state directory under
  `$DAISY_LOCAL/swarm/`, and the forge; and, at each collected run, a
  row in the metrics CSV of the home `<state>/home` names (under
  `$DAISY_LOCAL/metrics.lock`), the one file of a Daisy home it
  writes. Never a workspace, never a declared repository's tree. This
  is the spec's revision 6; decision 112 (2026-11-10) retired the old
  workspace layout, so a swarm runs from its repository's clone alone
  (section 11, Moving a swarm into its repository, describes the old
  files for a maintainer moving a swarm with an older Daisy).

The products a swarm works on, their repositories and the forge's host
are named only in the swarm repository and the workspace that holds its
clone, never in the root (Publication Hygiene).

## Prompts: the build system

`daisy prompt build <home>` generates a home's `AGENTS.md` from its
`include.txt`, resolving each prompt name against the home's `prompts/`
and then the root's `prompts/` (`internal/prompt`). Without a home it
builds the workspace's `.daisy/AGENTS.md` for the bound home, which `daisy
init` also writes. After a root update, the documents send a user to a
bare `daisy init` in the workspace, which re-initializes it with its own
home and identity and so refreshes its skills, rules and settings as
well; `prompt build` is the narrower command.

`include.txt` is prompts-only. Skills (`skills/`) have no manifest:
`daisy init` installs every skill in the merged root and home set, except
a root skill whose name no home skill has and the workspace already uses
for a skill or Cursor rule of its own, which init leaves alone with a
warning (Skills, step 2, below); see
[`docs/prompts-vs-skills.md`](docs/prompts-vs-skills.md) for why these are
different systems.

### Lazy loading

**Full inclusion** (default): the entire prompt is embedded in
`AGENTS.md`.

**Lazy inclusion** (`~` prefix in `include.txt`): only the `## Trigger`
section is embedded, and the model reads the full file on demand when the
trigger condition is met. The build takes everything between `## Trigger`
and the next line starting with `#`; a prompt without a `## Trigger`
section is included in full, with a warning.

Either form reaches the agent only when the workspace's
`.daisy/AGENTS.md` loads, by design: on `/daisy` in Claude Code and
through the `daisy` skill in Codex, neither loading it when a session
starts, and in Cursor when the `alwaysApply` rules `daisy.mdc` and
`daisy-logging.mdc` send the agent to it (Daisy addressed, or a Daisy
action, logging its work included). The per-agent table quoting each loader is in
[`docs/prompts-vs-skills.md`](docs/prompts-vs-skills.md), Where the
generated file loads.

### Home overrides

Homes consume the root. A home file at a root prompt's path
(`<home>/prompts/<name>.md`, or `<home>/skills/<name>/SKILL.md`) overrides
it, in one of two forms (`internal/prompt/override.go`, D49):

- **Layered**: the file is the line `<!-- daisy: upstream body -->` and
  one `## Rules` section holding only the home's rules. The prompt is the
  root's file with those rules appended to its `## Rules` section,
  renumbered after the root's (a root without the section gets one), so
  upstream changes flow through. A home rule may refine a root rule, never
  delete one. `daisy optimize apply --rules` on a root target writes this
  form.
- **Full**: the file holds the whole prompt. `daisy optimize apply
  --rewrite` on a root target writes it and records the root file's hash
  in `<home>/feedback/.overrides`; `daisy healthcheck` warns when the root
  has changed since, and `daisy list` marks it `full, behind`.

One merge rule serves every reader: `prompt build` and `init` write every
layered prompt, merged, to the workspace's `.daisy/prompts/<name>.md`,
list each override at the top of `AGENTS.md`, and point every reference to
an overridden root prompt there (a full override's at the home's file);
`init` installs a layered skill as the root's directory with the merged
`SKILL.md`, in `.claude/skills/<name>/` and its twin
`.agents/skills/<name>/` (Codex's; one list of trees,
`skill.WorkspaceTrees`, beside the generated `.agents/skills/daisy/SKILL.md`,
Codex's way into Daisy); `help` and the `optimize` briefing show the
merged text. A root target is never written by `apply`.

### include.txt

```
# Full inclusion
personal

# Lazy inclusion (trigger only)
~daisy
~retrospective
~git
~plan
```

### Creating a new prompt

1. Create `prompts/{name}.md` with a `## Trigger` section as the first
   heading.
2. Add `~{name}` (lazy) or `{name}` (full) to the home's `include.txt`.
3. Rebuild: `daisy prompt build {home-name}`.

## Skills

Before creating either a prompt or a skill, apply the coupling criterion
in [`docs/prompts-vs-skills.md`](docs/prompts-vs-skills.md): does this
capability need to know the user's situation (projects, journal, tasks,
plan state), or only the artifact in front of it? Situated → prompt;
artifact-only → skill. Where a capability is a hybrid, find the seam at
which situational knowledge stops being needed and split there.

Placement does not decide ownership. A Daisy-authored skill stays
feedback-owned (the craft layer is where it runs, not who refines it), but
homes consume the root: the feedback loop writes only to the home, as an
override (see Home overrides above), and a root prompt or skill changes
only by the developer's own hand through `daisy commit --root`. Only
skills carrying `LICENSE`/`NOTICE.md` track an upstream source and must
stay outside the feedback loop's write path, overridden or not.

### Creating a new skill

1. Create `skills/{name}/SKILL.md` with `name`, `description` and
   `short_description` frontmatter (plus `disable-model-invocation: true`
   if it should only ever be invoked by name). `short_description` is a
   separate, ≤50-character, standalone summary that `daisy list` prints
   by default; `description` is never shortened, since Claude Code
   surfaces it verbatim for model-invocation matching. The description
   is one line of at most 1,024 characters, the Agent Skills
   specification's bound (<https://agentskills.io/specification>, counted
   in characters, not bytes): it says what the skill does and when to use
   it, and an enumeration (the verbs, the files) goes in the body
   (`TestSkillDescriptionsFitTheCap`, over `skills/*/SKILL.md` and
   `templates/agents-skill.md`).
2. No manifest entry is needed. Root skills (`skills/`) and home skills
   (the home's `skills/`) both install to the workspace's `.claude/skills/`
   and its twin `.agents/skills/` (Codex's) via `daisy init`. A root
   skill's name goes first to a home skill of that name (an override when
   it sits at the root skill's path, see Home overrides above; elsewhere
   a full one installs alone and a layered one refuses init), installed
   over whatever the workspace holds there;
   failing that, to a skill or Cursor rule of the workspace's own, and
   init then installs none of the root's, with a warning.
   `daisy install` writes nothing under `~/.claude`: Daisy changes no
   agent's configuration outside a workspace, and only the `daisy`
   command is global. It removes the copies of root skills earlier
   installs left in `~/.claude/skills` (`skill.RootCopies`: a directory
   whose every file is a version of a root skill's, in the working tree
   or the root's history; an edited one, a user's own skill and `synced`
   stay) and its old rules in `~/.claude/settings.json`. `daisy list`
   shows the user's skills and the workspace's, the workspace's winning
   by name.
3. Re-run `daisy init` in any workspace that should pick it up: skills
   are copied, not symlinked, so this is the only way to refresh one, and
   a workspace keeps the copies it has until then.

### Adopting a skill from reference

Reference material staged at `docs/resources/mattpo-skills/{name}/` (or
any future reference source) is not a skill until adopted:

1. Copy the whole directory, `cp -r docs/resources/mattpo-skills/{name}
   skills/{name}`; this carries the source's `NOTICE.md` along.
2. Copy `LICENSE` alongside: `cp docs/resources/mattpo-skills/LICENSE
   skills/{name}/LICENSE`.
3. Fix the copied `NOTICE.md`'s two relative paths, which were written
   for `docs/resources/mattpo-skills/{name}/` and dangle from
   `skills/{name}/`: the license line from `../LICENSE` to `./LICENSE`
   (the original pointed at one shared file one level up; `LICENSE` is
   now a sibling), and a rename's back-reference, where it has one, from
   `../../../prompts-vs-skills.md` to `../../docs/prompts-vs-skills.md`.
   `NOTICE.md` needs no other edits; it is the sole provenance record for
   an adopted skill, with no separate `attribution:` frontmatter.
4. Add `short_description` frontmatter to `SKILL.md` (above).
5. Re-run `daisy init` in each workspace to deliver it.

The reference source itself is never modified or deleted by adoption: copy
*from* it, always.

## Reference Documentation

- [`docs/cli.md`](docs/cli.md) — The `daisy` CLI contract: the command tree as built, each command's arguments, flags, exit codes, asserted stdout/stderr, `Ops` wrapper, writes and commits; the renames table
- [`docs/swarm.md`](docs/swarm.md) — The swarm's contract (the Swarm group's verbs built; the board, the GitHub adapter and the budget specified ahead of their build): `swarm.json`, the brief, the label lifecycle and trigger rule, the marker, the member container and its image, the credential rule, the provider and forge seams, the verbs (the maintainer's among them, with the `swarm` skill as their guide), the merge gate
- [`docs/swarm/decisions/`](docs/swarm/decisions/) — The swarm's decision records, one file per decision (`NNNN-<slug>.md`): each place `docs/swarm.md` chose between readings, filled a gap or took a change, with its alternative
- [`docs/swarm-changelog.md`](docs/swarm-changelog.md) — How `docs/swarm.md` came to say what it says: its revisions and each step's change to it
- [`docs/home-management.md`](docs/home-management.md) — Root and homes as separate repositories, the registry, identities, per-workspace resolution, the health check
- [`docs/prompts-vs-skills.md`](docs/prompts-vs-skills.md) — The situated/craft distinction, the coupling criterion, the ownership axis, worked examples
- [`docs/task-format.md`](docs/task-format.md) — Task format regex, conversion rules, file organization
- [`docs/task-sync.md`](docs/task-sync.md) — Bidirectional sync rules, validation algorithm
- [`docs/templates.md`](docs/templates.md) — Template placeholders and formatting rules
- [`docs/workflows.md`](docs/workflows.md) — All workflow algorithms (new-day, new-week, done, cancel, add, priority, sync, etc.)
- [`docs/logging.md`](docs/logging.md) — Logging design rationale, triggers, abridged archival
- [`docs/projects.md`](docs/projects.md) — Project management architecture and algorithms
- [`docs/praxis.md`](docs/praxis.md) — Implementation quality reference: how we work, anti-patterns, extended guidance
- [`docs/testing.md`](docs/testing.md) — The `testing` skill's long form: vocabulary, the literature, where the method departs, the design at two scales, one step worked
- [`docs/retrospective.md`](docs/retrospective.md) — Retrospective guide and integration workflows
- [`docs/plan.md`](docs/plan.md) — Plan workflow reference
- [`docs/github.md`](docs/github.md) — GitHub operations reference
- [`docs/examples.md`](docs/examples.md) — Complete interaction walkthroughs
- [`docs/todotxt.md`](docs/todotxt.md) — Todo.txt format specification
- [`docs/test-cases.md`](docs/test-cases.md) — Validation test cases
- [`docs/resources/prompt-learning-loop.md`](docs/resources/prompt-learning-loop.md) — Arize talk: feedback loops, rules-section optimization, eval co-evolution
- [`docs/resources/infinite-software-crisis.md`](docs/resources/infinite-software-crisis.md) — Netflix/Nations: simple vs easy, essential vs accidental complexity, three-phase approach
- [`docs/resources/progressive-disclosure.md`](docs/resources/progressive-disclosure.md) — Developers Digest: lazy-load context on demand, tools as files, memory as markdown; validates Daisy's lazy loading
- [`docs/resources/agents-in-complex-codebases.md`](docs/resources/agents-in-complex-codebases.md) — HumanLayer/Horthy: context quality over quantity, RPI calibration, step granularity, intentional compaction on repeated corrections

## See Also

- **`prompts/daisy.md`** — the user-facing workflows, loaded through each workspace's generated `AGENTS.md`
- **`README.md`** — goals, features, design decisions, usage, prompts vs. skills, recommendations
