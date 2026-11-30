# 0189. An overlap in docs/ holds nothing

From Step T9 of the plan implementing the 2026-11-19 swarm roadmap (the
maintainer's request of 2026-11-29, "Overlap is coarse", and the
maintainer's ruling the same day, "ignore docs/ overlaps"). Built in
`docs/swarm.md` section 12.1, rule 2 and The overlap (rule 2). Amends
decision [169](0169-integration-control.md) (rule 2).

**Why.** One broad job held six planned jobs for about eight hours on a
live swarm (2026-11-29), among them a link checker whose only overlap
with it was pages under `docs/`. Two slices that change only
documentation do not break each other's build; where they meet in one
file, the later is a merge conflict the worker resolves as it does for
any moved `base` (T25).

**The rule**, quoted in the same words by `docs/swarm.md` section 12.1:

2. **Touches.** A worker's first build of a slice is not launched while
   the slice overlaps an open slice of another issue in the same
   repository, unless either slice's item in its plan names the other's
   issue on a `Safe with:` line. Two slices overlap when a `Touches:`
   pattern of one matches a path the other's branch changes, or when a
   pattern of each may match one path, the repository's top-level
   `docs/` aside: a pattern under it and a path under it are left out
   of the test, so an overlap confined to it holds nothing.

**The reading.** The simplest one: before the test, each slice's
patterns whose literal prefix (the pattern up to its first `*`, `?` or
`[`, a leading `./` aside) begins `docs/` are dropped, and so are its
branch files under `docs/`; the test then runs as before on what is
left. A pattern without `/` (`*.md`) matches at any depth and is kept:
it no longer meets a `docs/` pattern or a branch file under `docs/`,
but it still meets `README.md`, another pattern without `/`, or a
pattern elsewhere whose prefix it may match. A pattern such as `d*/`
or `docs*/`, whose literal prefix does not begin `docs/`, is kept.

**Alternatives.** File-level overlap (the request's other option)
would release more than `docs/`, but `Touches:` is a planning estimate
and a branch's files exist only once the slice has pushed: holding on
patterns and releasing on files would hold the first build all the same.
A repository-declared list of paths that hold nothing generalises the
rule, which the ruling did not ask for.

**Open question.** Whether to test each pair of patterns over the paths
they may share instead of dropping patterns: two `*.md` patterns, each
meant for pages under `docs/`, still hold each other under this reading,
since a pattern without `/` may match `README.md` as well; the per-path
reading would hold only when they may share a path outside `docs/`,
which the prefix test cannot tell for patterns without `/`.

**As built (Step T9).** `outsideDocs`, called by `Overlap` in
`internal/swarm/reconcile/depends.go`, drops both before the test. Test:
`TestSwarmOverlapInDocsHoldsNothing` (its last two cases, and
`TestSwarmWorkerHeldByAnOverlap`, overlaps outside `docs/` that hold).

**Amended by decision [190](0190-a-pattern-without-a-slash-overlaps-on-its-last-element.md)**
(Step O1 of the plan implementing the 2026-11-19 swarm roadmap): a
pattern without `/` meets another only on a last element both may
match, never a directory's, and one naming a file at the root of
`base` is that one path, so two `*.md` patterns still hold each other
while `*.md` and `*.go` no longer do (`docs/swarm.md` section 12.1,
rule 2 as decision 190 quotes it).
