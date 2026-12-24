# 0196. Context measured per run

From the maintainer's direction of 2026-12-14 (input per merge doubled
between two measured windows: give each role a context budget) and the
roadmap's first part of it, the reporting half: measure before
correcting. Built on 2026-12-24: `docs/swarm.md` sections 2
(`<run>/result`), 7.6 (The input's size) and 11 (Throughput; `daisy
swarm metrics`; The scorecard, By role). Records only: nothing a member
reads changes, and no size is held to a limit.

**The problem.** A run's `cost` line says how many tokens it read, not
why. A hand measurement over the kept run folders found the doubling in
one role's session (a CLI that sends the whole conversation on each of
its tool calls, so input grows with calls times context), not in the
prompt files Daisy renders; but the measurement was a script outside
Daisy, over the run folders by hand, and the next change to what a member reads
needs the same reading before and after, from the swarm's own records.

**The choices.**

1. **Sizes are result lines, written at the launch.** `context system
   <bytes>`, `context prompt <bytes>` and `context <block> <bytes>`
   are written with the run's first lines, from the text Render wrote,
   so a run's sizes are on record before its member starts, whatever
   its end. Alternatives: at the collection (a run whose collection
   fails or is retried has none until a later pass, and the lines would
   sit among the collection's steps); a new metrics CSV column (the
   CSV is the home's, shared with plan steps, and a per-block size is
   no single cell); a separate file per run (a second format to read,
   where `<run>/result` is already read by every reader and is
   append-only).
2. **Blocks are the top-level headings, named by their words.** A block
   runs from a `# ` heading outside a fence to the next; Render shifts
   every member and repository text below `# `, so the top-level
   headings are Daisy's own. Its name is the heading's leading words of
   letters and hyphens, lower-cased, up to the first that is not or ends
   in `:`, so `# Prompt part: <path>` and `# Repository notes: <name>`
   name their kind, not their file, and two of a kind sum into one
   line. The text before the first heading and each file's marker line
   are `head`, so the blocks add up to the two files exactly. The tally
   reads the rendered text, not Render's arguments, so `--backfill` can
   apply the same rule to a kept file and the two never disagree.
   Alternatives: a fixed list of known headings (a heading added later
   would be counted under its neighbour, silently); the full heading
   (a path or an issue title in the name, one line per file and per
   issue, and words with spaces in a line split on spaces).
3. **Calls only where the CLI counts them.** `calls <n>` is written
   when the provider's output reports each tool call: `codex`'s event
   stream, each `item.completed` of a `command_execution` item. An
   agent message, reasoning or a file change is no call: the measured
   cost is the commands the member runs, each a round trip carrying the
   whole conversation. `claude`'s and `grok`'s one JSON result counts
   none, so their runs have no line rather than a guessed one; the
   count sits behind its own optional interface (`provider.Counter`)
   so `Report`, which every adapter fills, is unchanged. Alternative:
   counting every completed item (the hand measurement did, and its
   median is higher; a model message is not a tool call).
4. **Backfill gives old runs the same lines.** `swarm metrics
   --backfill` appends a collected run's `context` lines from its kept
   `<run>/io/system.md` and `<run>/io/prompt.md`, and its `calls` line from
   `<run>/stdout`, when its result lacks them: append-only, idempotent,
   and the only way the measured baseline is read through the
   scorecard itself. A run missing either file is left unmeasured, and
   a run whose launch failed gets none: no member ran. Its lines from
   the launch are kept, and `status` and the scorecard pass it over.
5. **The scorecard reads them by role and model; `status` shows each
   role's newest.** By role gives each role's input per run and per
   merge, the median `system.md` and `prompt.md` bytes and the median
   calls, a line per model under a role of several, so the share of
   input per merge each role carries reads between two windows.
   `status` shows each role's newest measured run's sizes, its line
   left out when no run is measured. Alternatives: a mean (one runaway
   session moves it); a per-block median in the scorecard (the lines
   hold it; the scorecard keeps to the files' totals until a part of
   the input is changed by cause).
6. **No threshold.** No size is compared with anything; whether a byte
   or call budget exists, its numbers and what an overrun does are the
   maintainer's questions, open. A line coloured or flagged past some
   size would be such a rule.

**Status.** In force. Writes `<run>/result` lines (sections 2, 7.6) and,
at `--backfill`, appends them to old runs; reads them in `status` and
the scorecard (section 11).
