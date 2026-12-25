# 0203. The swarm tells its silent stops: health, stray containers, one hold released

From the maintainer's direction of 2026-12-14 (the watch: a swarm idle
and unreported for 2.3 days) and a live swarm's request of 2026-12-24
(a forge-free health check). Built on 2026-12-24, before the
maintainer's rulings on the thresholds: the parts that need no number.
This first part: `docs/swarm.md` sections 2 (the holds' rows) and 11
(`resume`'s flags).

**`resume` releases one hold** (the 12-16 case: a `resume` for the
owner's hold also cleared a Fable capacity mark before its reset).
`--owner`, `--qa`, `--capacity` and `--main` each remove their one
file (`owner-held`, `qa-held`, `capacity`, `main-unchecked`), and may
be given together; the pause and the other files stay. A flag whose file
is not there says so. The bare `resume` is unchanged, and `--global`
takes the flags. With an issue they are usage: an issue's resume clears
its `swarm:paused` alone.

