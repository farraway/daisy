# 0194. The platform divided by max_members

From Step SP1 of the plan implementing the 2026-11-19 swarm roadmap, on
the maintainer's ruling of 2026-12-06 (a swarm's boundary is the
platform) and of 2026-12-14 (the flag is `--global`). Built in that
step: `docs/swarm.md` sections 1 (Four levels), 2 (`<state>/lock`) and
11 (The platform view; `daisy swarm status`; `daisy swarm list`; `daisy
swarm pause` and `daisy swarm resume`, With `--global`). Supersedes the
direction of decision
[192](0192-the-project-and-the-swarm.md), keeping its field placement as
hygiene.

**The ruling** (the maintainer's, 2026-12-06). A swarm's boundary is the
platform, the machine it runs on, not the project. One swarm serves one
project. Each swarm's `max_members` is its reservation of the platform's
capacity; the maintainer sets priority by choosing which swarms run and
each one's `max_members`. `max_members` stays in `swarm.json`, so that a
swarm stays portable. There is no scheduler between swarms and no
priority rule between projects. Decision 192's direction, the project
and the swarm separate and one swarm shared by several projects, is
withdrawn, and with it its first unclean seam, cross-project capacity:
no choice between projects is left to make.

**What was already true.** `max_members` counts every container of its
swarm, checks and dependency steps included (section 7.10); a login
slot is busy for every `apply` on the host by its container's
`daisy.credential` label (section 7.2); `swarm.json` is read again at
each pass, so a reservation changes without a restart. Not covered by a
reservation, and recorded, not built: idle capacity is not lent to
another swarm (the maintainer overcommits by hand), a member is not a
core (a check burns CPU, a member mostly waits on its provider), and an
`env` credential's rate limit is shared blindly by the swarms that read
it.

**What the platform needs is a view across its swarms** (section 11,
The platform view). `--global` on `swarm status`, `swarm pause` and
`swarm resume` acts on every `<state>` under `$DAISY_LOCAL/swarm`, from
anywhere, with no clone, no secret and no forge call: per swarm whether
an `apply` runs it, its reservation, its running members, its pause and
the waits its `<state>` records; the platform's reserved against its
running; each login slot busy or free. The choices:

1. **Live is read without taking the lock.** A flock is tested by
   taking it, and `apply` takes its own without waiting, so a status
   run as the service starts could make it refuse (decision
   [133](0133-the-connects-read-helpers.md) left `swarm list` without
   it for that reason). The lock's line names its holder's pid, and
   `apply` holds the locked file open for its life, so the swarm is live
   while that process's `/proc/<pid>/fd` links to the file. Alternatives:
   a shared flock taken for a moment (the refusal above); the pid alone
   (a pid used again reads live); `/proc/locks` (it names a file by
   device and inode, and its device can differ from what `stat` reports
   on a filesystem with subvolumes, so an entry cannot be matched to the
   file reliably). The cost: Linux's `/proc`
   only, `unknown` elsewhere, and a run inside another process namespace
   (a container, a sandbox) does not see the holder and reads stale.
2. **Stale has no threshold.** A `<state>` no `apply` holds now is
   stale, whatever its age: a stopped swarm and a directory left behind
   read the same, each listed with what its files say. An age, or a
   pause older than some span, would be a rule the maintainer has not
   made.
3. **The totals.** Reserved sums the live swarms' reservations alone; a
   live swarm whose reservation cannot be read is counted apart, never
   guessed. Running counts every container on the host carrying
   `daisy.swarm`, a stale swarm's detached members included: they load
   the platform whoever started them. Alternative: running summed over
   the live swarms (a stale swarm's members hidden while they run).
4. **The reservation's source** is the swarm's own `swarm.json`, in the
   clone `<state>/clone` records, checked to be a clone of that swarm
   now; unknown, with why, otherwise. Alternative: `apply` copying
   `max_members` into `<state>` at each pass (a second record of one
   value, stale when the swarm stops and its file is edited).
5. **No forge.** The issues waiting for the maintainer and the roles'
   queues are the forge's, read with each swarm's token; `--global`
   reads no secret and says so in its last line, pointing at `status
   --waiting` in the swarm's clone. So it works offline and with a
   swarm's token expired. `--global` with `--waiting` is usage.
6. **Pause and resume act on every `<state>`, stale too,** so a swarm
   started later stays paused: pausing the platform holds every swarm
   on it. `--global` with `<n>` or `--type` is usage (an issue is one
   swarm's; an intervention is recorded in one swarm's home, read from
   its clone), and a comment command takes no `--global`: a comment
   acts on its own swarm alone.

**Decision 192's placement kept, as hygiene.** Its table of which
fields are the project's and which the swarm's stays a guide for new
work: a new key in `<state>`, a new record or a new name carries no
assumption that a swarm or its state is shared by projects, nor that
an issue number is unique across swarms; `personas` keeps its prompt
part (the role's `prompts/<role>.md`) and its model part (provider,
model, effort, fallback, slots) apart. The platform view adds no state
key: it reads the files `apply` writes. A container's `daisy.swarm`
label names `<owner>/<repo>` without the forge's host, so two swarms of
one `<owner>/<repo>` on two forges count the same containers: recorded,
not changed.
