# 0203. The swarm tells its silent stops: health, stray containers, one hold released

From the maintainer's direction of 2026-12-14 (the watch: a swarm idle
and unreported for 2.3 days) and a live swarm's request of 2026-12-24
(a forge-free health check). Built on 2026-12-24, before the
maintainer's rulings on the thresholds: the parts that need no number.
`docs/swarm.md` sections 2 (the holds' rows) and 11 (`daisy swarm
health`, `status`'s Health line, `connect`, The platform view, A pass
step 2 and Stderr, `resume`'s flags).

**Why.** Every silent stop of December was found by a person: eleven
stops (one of them fifteen gaps of 20 to 30 minutes), a median of about
an hour before anyone wrote one down, and tails of 75 hours (an owner
hold, the maintainer's agent logged out) and six days (a hand-run
container of a member image at full load). Nothing in the swarm said
so: `notify` exists (decision
[136](0136-notify-not-poll.md)) but its items
leave out an owner hold, a stalled or dead pass, an uncollected run
and a repeating error, and neither live swarm declares it. The watch
read `status`, grepped the journal and ran `systemctl is-active` every
two hours; half its December entries were "no change".

**`daisy swarm health [--global] [--json]`** reads `<state>`, the
declaration, `docker ps` and `docker inspect`, and nothing else: no forge call, no
secret, no model, so it costs nothing to run every few minutes. It
exits 1 when a condition *trips*, 0 otherwise, 2 on usage. A condition
trips when it needs no threshold and does not clear by itself (a *no
model* mark that names a reset time is the one that does):

- *no apply*: no process holds `<state>/lock`, read as `status --global`
  reads it (decision
  [194](0194-the-platform-divided-by-max-members.md)) and with the
  host-namespace guard of decision
  [197](0197-a-closed-thread-read-when-it-changed.md). From a process
  namespace not the host's (a sandbox's, a container's) a lock whose
  holder is not found cannot be told from a live one: health reports
  that it cannot tell and trips nothing.
- *run not collected*: a run whose `<run>/io/exit` is older than the running
  pass's start while that pass is past its collection, and whose record
  has no `collected` and no step still running (a worker run waits for
  its check): a pass that should have collected it and did not.
  Pass-relative, no minutes. Between passes, and while a pass collects,
  nothing is read.
- *owner held* with no `waits` line, and *qa held*: only `swarm resume`
  releases them (an owner hold that waits on issues is released by
  their closing, and is reported).
- *no model*: a role (or a role on a `by_label` entry) whose every entry
  is marked in `<state>/capacity` on every credential it may take. A
  token budget reached or a slot taken is no mark: it clears by itself.
- *fault pause*: the pause `apply` writes at its second swarm fault.

Reported, never tripping: the maintainer's own pause, a restart asked
for, each capacity line, an owner hold that waits on issues, a stray
container (below), and what could not be read (the declaration, docker,
whether an apply runs).

**`status` and `connect`** print `Health: ok` or `Health: <the tripped
conditions' names>` under the State line, and `--json` carries it as
`state.health`. They read it without docker, so a stray container,
reported only, changes nothing there.

**The platform view no longer calls a live swarm stale from a sandbox.**
On 2026-12-25 `status --global` run from an agent's sandbox read both
live swarms as `stale (no apply holds its lock)` while one's pass
record said it was at step (5): the guard decision 197 gave
single-swarm `status` was not on `--global`'s path. It is now: such a
swarm reads `unknown whether an apply runs (this process namespace is
not the host's …)`.

**Stray member containers** (the maintainer's request of 2026-12-15:
"swarm apply should warn each pass about a running container from one
of the swarm's member images that no run of its own matches"). `apply`
reads `docker ps` once at step 2 for the running containers whose image
is a declared `repos[].image`, any tag, and warns of each that carries
no `daisy.swarm` label, `⚠ container <id> (<image>, up <age>) runs a
member image and no run of <owner>/<repo>`, at the process's first pass
and again when the set of containers changes (not as their ages do), as
the `no check` warning. A labelled
container is its swarm's, whichever swarm (two swarms may share an
image); the platform view already counts a labelled one no listed swarm
owns. `health` lists the same containers, reported only until the
maintainer rules whether they trip. A warning, never a stop: Daisy
stops no container it did not start.
A container started before its image was rebuilt under the same tag,
as the six-day one may be, is shown by `docker ps` with the image's id,
not its name, so for each such container `docker inspect` reads the
name it was started with; `ReadOnly` lets `inspect` through beside
`ps` for this.

**`resume` releases one hold** (the 12-16 case: a `resume` for the
owner's hold also cleared a Fable capacity mark before its reset).
`--owner`, `--qa`, `--capacity` and `--main` each remove their one
file (`owner-held`, `qa-held`, `capacity`, `main-unchecked`), and may
be given together; the pause and the other files stay. A flag whose file
is not there says so. The bare `resume` is unchanged, and `--global`
takes the flags. With an issue they are usage: an issue's resume clears
its `swarm:paused` alone.

**Replayed against December's stops** (the plan's R9-0 table, each
stop's `<state>` rebuilt from its record and read by `ReadHealth`, the
swarm's `swarm.json` as it stood then). Three owner holds with no
`waits` (S4, the 2.3 days; S6; S11) trip `owner held`, and S2's Fable
line trips `no model` for the owner and the architect, whose chains
were Fable alone that day. S5's container is listed, reported only.
S10's hold does not trip: its `BLOCKED:` named seven open issues, so it
waits on them and is reported (its release when the brief changes is
another step's). The four uncollected runs the table names (S1, S3, S7,
S8) do not trip: each exited *during* the pass that stalled, and the
next pass collected it, so no pass ever ended its collection with the
run uncollected. What those four share is the stalled pass, which
needs the threshold the maintainer is asked for; S9's repeating error
needs the count. So the facts built here catch four of the eleven
stops at once, and report two more; the ages would catch the rest.

**Not built here** (each waits on a ruling): a stalled pass, no pass
ended and a repeating error (a threshold and a count); telling the
conditions through `notify`, a health timer and a pass watchdog (a
channel and a cadence); stray containers tripping; the watch prompts
rewritten.
