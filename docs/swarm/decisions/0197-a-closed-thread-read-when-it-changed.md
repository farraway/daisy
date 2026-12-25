# 0197. A closed thread read when it changed

The follow-up to decision
[195](0195-pull-requests-listed-once-per-read-loop.md), from the same
live swarm's reports of 2026-12-24. Built on 2026-12-24:
`docs/swarm.md` sections 7.3 (`# Recently closed`), 10 (`Issue`'s
`Updated` and `CommentCount`; An issue's update time; the `Issues` rows
of Gitea and GitHub) and 11 (A pass, step 7); with it, `status`'s
dead `apply` told from a busy one (sections 2, `<state>/pass`, and 11,
`daisy swarm status`), below.

**Why.** After decision 195 the owner's batch still read, at each
launch, every closed issue on its closed list with `Issue(n)`: the
issue and all its comments, two requests, for one line of the prompt,
the newest word of a `trusted` login. With 500 closed issues on the
list, as on the live swarm, that is about 1,000 requests a launch,
nearly all of them for issues closed weeks ago and unchanged since. The
QA's batch reads the same list's recent part the same way.

**The rule.** A closed issue's thread is read again only when the
issue changed since the `apply` process last read it. What the closed
list takes from the thread, the newest comment by a `trusted` login
that is neither the swarm's nor a command, is kept for the process's
life with what it was read under: the issue's `Updated` and
`CommentCount` as `Issues` listed it, and `trusted`. When the listing
gives the same three, the kept word is used and `Issue(n)` is not
called; otherwise the thread is read and the word kept anew. An issue
listed with no `Updated` (an adapter that reports none) is read every
time. The merged count is not kept: it comes from decision 195's one
`PullsOf`, which costs the same however many issues it serves.

The key is the listing's, read before the thread: a comment added
between the two is read with the thread and changes the next listing,
so it costs one read more, never a stale word. `CommentCount` beside
`Updated` covers what the time alone misses: Gitea dates to the
second, so a comment added within the second of the last reading
changes the count, and a deleted comment, which leaves `updated_at`
as it was, lowers it.

**What it does not see.** Gitea moves neither `updated_at` nor
`comments` when a comment is edited. An edit of the newest trusted
comment on a closed issue therefore shows in the prompt only when the
issue next changes or `apply` restarts; until then the prompt holds
the comment as it was first read. The forge's repository-wide comment
listing (`/issues/comments?since=<time>`) dates edits and would close
the gap with one request a launch; it is a forge call of its own,
not built here.

**In memory, not on disk.** The kept words live in the `apply`
process. A new process reads each closed issue once at its first owner
launch: about 1,000 requests for 500 issues, at the live swarm's
measured rate (about 0.13 s a request on its largest listings, less
for an issue's) between one and two minutes, once per restart. A state
file would save that minute at the cost of one more file whose
staleness the forge cannot vouch for across a restart (a comment edited
or deleted while no process watched); a restart is rare and already
re-reads the swarm.

**Alternatives.** Keeping the whole `Closed` record, merged count
included, keyed by `Updated`: merging a pull request does not move the
issue's `updated_at`, so the count would go stale, and the pull
requests are already read once. A cache on the adapter for every
`Issue(n)`: open issues change within a pass through the swarm's
writes and the maintainer's, which a key read before those writes
would miss.

**As built (2026-12-24).** `forge.Issue` gains `Updated` and
`CommentCount` (Gitea's `updated_at` and `comments`); `forge.Fake`
dates each item at every write to it, a comment edited excepted, with
the latest time it has read from its clock, so a test's clock is read
no more often than before, and its file keeps that time.
`Swarm.closedSeen` and `closedLast` in reconcile, used by
`recentlyClosed`. Tests: `TestSwarmBatchReadsClosedThreadsOnlyWhenChanged`
(one `apply` process, two owner launches over six closed issues: the
second reads only the thread of the one the maintainer commented on
between them, and its prompt shows the new comment) and
`TestIssuesUpdated` (Gitea's two fields parsed; the Fake's time moves
at each write and not at a comment edited). `TestSwarmRetitledRetitlesTheFollowUp`
compares a whole issue before and after its retitle, and now expects
its `Updated` moved.

**A dead apply told from a busy one.** Decision 195's `<state>/pass`
is left behind by an `apply` killed mid-pass, and `status` then showed
` — pass busy since <time>: <step>` for a pass nobody runs. `status`
now reads whether an `apply` holds the swarm's lock, as `status
--global` reads it (the lock file's pid holding the file open, decision
[194](0194-the-platform-divided-by-max-members.md)): with the record
there and the lock stale, the State line says ` — apply not running
(its last pass, since <time>, stopped at <step>)` in place of the busy
note, whatever the record's age; a lock held, or one whose holder
cannot be told, leaves the busy note as it was. No new threshold: the
lock is the existing fact for "an `apply` runs". With a lock file, the
line is said only from the host's process namespace (process 2 is the
kernel's `kthreadd`): a sandbox or container of its own, where a
maintainer's session may run `status`, does not show a live `apply`'s
pid, and would read it as dead; there the busy note stays. `--global`
keeps its documented reading (`docs/swarm.md` section 11, Live and
stale).

**As built: the dead apply (2026-12-24).** `reconcile.PassRecord`
(which `PassBusy` now reads through); `notRunning` in `swarm status`,
over `applyHolds`; `StatusState.ApplyNotRunning`, `apply_not_running`.
Tests: `TestSwarmStatusApplyNotRunning` (no lock file: the line, never
"pass busy", and in `--json`), `TestSwarmStatusApplyHolderGone` (a lock
naming a process gone: the line in the host's namespace only),
`TestSwarmStatusPassHolderUnknown` (no `<proc>/self/fd`: the busy note
kept). `TestSwarmStatusPassBusy` now holds the lock, as the `apply`
running the pass does; `TestSwarmStatusJSON`,
`TestSwarmStatusJSONThroughGitea` and `TestSwarmConnectThroughGitea`
pin `state`'s keys and now hold `apply_not_running`.
