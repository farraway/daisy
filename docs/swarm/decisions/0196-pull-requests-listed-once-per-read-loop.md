# 0196. Pull requests listed once per read loop

From a live swarm's report of 2026-12-24: its apply loop stopped for
20 to 30 minutes at a time, with nothing on its output, each time the
owner's batch was due. Built on 2026-12-24: `docs/swarm.md` sections
7.3 (`# Recently closed`), 10 (An optional addition; Gitea) and 11
(apply, A pass, steps 7 and 8; `daisy swarm status`, Reads). Amends
decision [173](0173-a-trigger-that-cannot-launch-reads-nothing.md),
whose "Left as it was" this takes up.

**Why.** The batch prompt's closed list (section 7.3) counts each
closed issue's merged pull requests by `Pulls(n)`, one call per issue.
The `gitea` adapter has no query for an issue's pull requests: each
`Pulls(n)` lists every pull request, open and closed, of every declared
repository and filters them in memory. Since revision 5 the list holds,
after the 20 recent issues, every older closed issue of an active brief
(decision [17](0017-recently-closed-issues-in-the-batch-prompt.md) as
revision 5 widened it), so it grows with every job. Measured on the
live swarm on 2026-12-24: 500 issues on the list, five declared
repositories, one of about 790 pull requests (16 pages at 50), so
`Pulls(n)` cost 24 requests and about 3.3 s; 500 of them took about 27
minutes, inside the pass, which collected, launched and merged nothing
meanwhile. Decision 173 measured the same cost at 206 issues and moved
it off the passes that cannot launch; the pass that launches the owner
still paid it.

**The rule.** A loop over issues that writes no pull request between
its read and its use reads their pull requests at once: one listing of
each declared repository, filtered for each issue as `Pulls(n)`
filters, the result for each issue exactly what `Pulls(n)` returns.
Three loops are such: the recently closed list (the owner's prompt and
the QA's), step (8)'s pull requests on the open issues, read after the
copy of step (5)'s labels (the listing then writes issue bodies and
follow-up issues only), and `status`, which writes nothing. Every other
`Pulls(n)` of a pass stays a read of its own, made after the writes
before it: a collection's `CreatePull` must be seen by step (8), a merge
changes `Merged` and the forge's mergeability of the others, and a
comment command runs under the maintainer's token through another
adapter, after which section 11 reads `Pulls(n)` again.

The batch read is an optional addition to the forge seam, `PullsOfer`
(`PullsOf(ns, openers)`), read through `forge.PullsOf`, which falls
back to `Pulls(n)` for each issue when the adapter lacks it; the
contract every adapter must implement does not grow.

**Alternatives.** Adding `PullsOf` to `Adapter` itself was the smaller
diff; it makes every adapter, the GitHub one still to be built among
them, implement a method whose fallback is a loop any caller can run.
A pull request cache for the whole pass would remove more reads, but
later steps must see the pass's own writes, and the maintainer's
commands write through a second adapter: the cache would need
invalidating at every pull request write of both, and a miss is a
wrong decision, not a slow one. Building the owner's prompt off the
pass, so that collection and launches go on meanwhile, changes a
reconciler that is one goroutine by design (decisions
[78](0078-the-pass-does-not-wait-the-pair-in-one-pass.md) and 89); it
is left until the cost that remains has been measured. Keeping each
closed issue's record (merged count, last word) between passes, keyed
by the issue's update time, would remove the `Issue(n)` read per closed
issue that remains; it needs the update time from the forge and is a
step of its own.

**Left as it was.** The closed list itself: every older closed issue of
an active brief is still on it (decision 17 as revision 5 widened it),
and still costs one `Issue(n)` each, with its comments. Whether to
bound it, to the milestones not yet met or otherwise, is the
maintainer's question, not answered here.

**As built (2026-12-24).** `forge.PullsOfer` and `forge.PullsOf`
(the fallback asks each issue once); the gitea adapter's `Pulls` split
into `allPulls`, one listing per declared repository, and `pullsFor`,
the filter, so that `Pulls(n)` and `PullsOf` share it; `pullsFor`
passes over unparsed a pull request whose body lacks `#<n>`, which
every `Refs` line for `n` contains (case folding leaves `#` and digits
as they are). In reconcile: `pullsOf` on the swarm, used by
`recentlyClosed`, by `listPullsOf` (step 8, after `copyMoved`; a failed
read is each issue's `⚠ #<n>: pull requests:` warning, as before) and
by `status`'s `readIssues`. Requests for the owner's batch with 500
closed issues and five repositories as measured: about 12,000 for the
pull requests (500 × 24) down to 24; the 500 `Issue(n)` reads (about
1,000 requests) remain. Tests: `TestSwarmBatchReadsPullsOncePerBatch`
(a pass with 25 closed issues reads pull requests as often as one with
2, and the prompt counts each one's merged pull request),
`TestSwarmPassListsPullsOncePerPass` (step 8 reads them once over 8 open
issues as over 2), `TestSwarmStatusReadsPullsOnce`,
`TestSwarmBatchPullsOfFallbackSamePrompt` (the prompt through an
adapter without `PullsOf` is byte for byte the one through it),
`TestGiteaPullsOfListsOnce` (one listing of each repository for four
issues, each answer `Pulls(n)`'s) and `TestPullsOfFallsBackToPulls`.
Decision 173's test now finds the closed issue's pull requests in the
pass's `PullsOf [2]` read, in place of `Pulls 2`.
