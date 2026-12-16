# 0190. A pattern without `/` overlaps on its last element

From the maintainer's request of 2026-11-30, and the maintainer's
ruling the same day that a last element is apart from a directory.
Specified ahead of its build, in three steps the same day. Built in `docs/swarm.md` section
12.1, rule 2 and The overlap (rule 2). Amends decisions
[169](0169-integration-control.md) (rule 2) and
[189](0189-an-overlap-in-docs-holds-nothing.md).

**Why.** Rule 2 read a `Touches:` pattern without `/` as meeting every
other pattern, and a file at the repository's root has no `/`: on a
live swarm (2026-11-30) one job whose `Touches:` line named a link
checker's directory and the root `Makefile` held three jobs under
other directories (a web interface's, a server handler's, a root test
file's), one of them held four more, and one held another for its root
file alone, `README.md` against a different root file. A pattern that
names one file, or one kind of file, says what the slice may share
with another: its last element.

**The rule**, quoted in the same words by `docs/swarm.md` section 12.1:

2. **Touches.** A worker's first build of a slice is not launched while
   the slice overlaps an open slice of another issue in the same
   repository, unless either slice's item in its plan names the other's
   issue on a `Safe with:` line. Two slices overlap when a `Touches:`
   pattern of one matches a path the other's branch changes, or when a
   pattern of each may match one path, the repository's top-level
   `docs/` aside: a pattern under it and a path under it are left out
   of the test, so an overlap confined to it holds nothing. A pattern
   without `/` may match only a path whose last element it matches,
   and one naming a file at the root of `base` only that file.

**The reading.** A pattern is of one of four kinds: a directory (it
ends `/`), a whole path (it holds `/` elsewhere, read by `path.Match`),
a last element (no `/`, matching a path at any depth by its last
element, as a `protected` pattern does), or a root file (a last element
without `*`, `?` or `[` that names a file at the root of `base` in the
repository's mirror). A pair of patterns meets as follows:

- two directories or whole paths: their literal prefixes (each up to
  its first `*`, `?` or `[`) are one a prefix of the other, as before;
- a last element and a directory: never, a directory naming no last
  element (the ruling); the directory's branch files still meet the
  last element by the branch-file test;
- a last element and a whole path: the last element against the whole
  path's last element, as two last elements;
- two last elements: equal, or one a glob that matches the other
  (`path.Match`), or, both globs, their literal prefixes nest and their
  literal tails (after the last `*`, `?` or `[…]`) nest, one a suffix
  of the other: `*.md` and `*.go` are apart, `*_test.go` and `*.go`
  meet;
- a root file and another: only itself, or a last element that matches
  it; never a directory or a whole path, which hold `/`.

Against a branch file, a root file matches only that path; the other
kinds match as before. The test still errs towards holding where it
compares globs: two whose last elements may collide hold, though no
path matches both.

**Alternatives.** Reading every pattern without `/` as a root path
would release more, but it breaks the `protected` reading the Task
texts ask the members to write (`*.md` for every page), and section 3's
`protected` keeps "at any depth". Asking the members to write a root
file as `./<file>` would need no read of the mirror, but every live
plan writes `Makefile`, and a convention a member forgets holds as
much as before. A last element against a directory could hold as
before (a directory may hold a file of any name); the ruling of
2026-11-30 set it apart, the directory's branch files still meeting it
once the slice has pushed.

**Open question.** A pattern without `/` naming a directory at the root
(`src`) is read as a root file, since `git cat-file -e` finds a tree as
it finds a file; it then meets only the path `src`, as it met only paths
whose last element is `src` before.

**As built (2026-11-30, the last element).** `patternsMeet`, with `elementsMeet` and `tail`,
in `internal/swarm/reconcile/depends.go`: a last element against a
directory, a whole path or another last element. Test: `TestOverlap`.

**As built (2026-11-30, the root files).** `Touch.Roots`, the patterns read as root files,
which `Overlap` matches against a branch file only as that path
(`Touch.hits`) and meets with no pattern holding `/`. Test:
`TestOverlap`.

**As built (2026-11-30, the mirror's read).** `touchRead.rooted`, called by `overlapping` in
`internal/swarm/reconcile/depends.go` on both slices of each pair (the
pass and `status` alike), reads a root file through `Git.HasFile` on
`base` in the repository's mirror. Test:
`TestSwarmOverlapRootFilesHoldNothing` (with `TestSwarmWorkerHeldByAnOverlap`
and `TestSwarmOverlapInDocsHoldsNothing` unchanged).
