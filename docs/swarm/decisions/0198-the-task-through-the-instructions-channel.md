# 0198. The Task through the instructions channel

From the measured baseline of 2026-12-24 (decision
[196](0196-context-measured-per-run.md)'s records and the hand
measurement before them): the worker on `codex` read its `system.md`
about five times a run, mostly whole again or in pages, early in the
run. `codex` had no flag Daisy used for the persona and Task, so the
Task reached it as a tool's output (`cat /job/io/system.md`), which the
CLI may cut short, and every re-read is carried in every later call's
context. Built on 2026-12-24: `docs/swarm.md` sections 2 (`<run>/argv`,
`<run>/result`), 7.3 (The prompt files) and 9 (the adapter table, the
seam's `Command`, the paragraph on how each CLI receives the files).

**The problem.** Section 9 said `codex` has no system-prompt flag and
`grok`'s take text, not a file, so both files were named in the one
prompt line. Both CLIs do have a channel that takes text and adds it to
their own instructions; the reason not to use it was only that it takes
text. The Task read once, whole, in the model's instructions is what
`claude`'s `--append-system-prompt-file` already gives its members.

**The choices.**

1. **`codex`: `-c developer_instructions=<text>`.** A config key of
   codex 0.166.0 (its `--strict-config` accepts it, refuses an unknown
   key, and refuses a value not a string), sent as a developer message
   beside codex's own base prompt. Alternative: `model_instructions_file`,
   which takes a file but replaces codex's base prompt, the tool-use
   instructions the model was trained with; the maintainer's question
   (R7's Question 1), recommended against. Checked on 2026-12-24
   against the installed codex without a login or network: the session
   record it writes before its first request holds a `developer`
   message equal byte for byte to a test text holding newlines, a
   carriage return, both quotes, backslashes, `$`, `${…}`, backticks,
   `$(…)`, a tab, a bell, `'''`, `"""`, a non-ASCII letter and a
   leading `--`.
2. **The value is a TOML string.** codex reads `-c`'s value as TOML,
   and only when that fails as the raw string (its `--help`), so a raw
   text that happened to parse as TOML would change type, and the
   fallback is not documented as byte-exact. Daisy writes the text as a
   TOML basic string: quoted, `\` and `"` escaped, each control
   character `\n`, `\t`, `\r` or `\uXXXX`, every other character as it
   is. Each of those escapes is also Go's, so the test reads the word
   back with `strconv.Unquote`; Python's `tomllib` reads it back
   identically (the build's evidence).
3. **`grok`: `--rules=<text>`.** "Extra rules to append to the system
   prompt" (grok 1.0.70's `--help`); `--system-prompt-override`
   replaces the harness and is not used. One word with `=`, so that a
   text beginning with `-` is no flag: grok's parser refuses
   `--rules -x` and takes `--rules=-x` (checked against the installed
   grok).
4. **The prompt line names `prompt.md` alone.** "Read <P>: it is the
   material the task in your developer instructions is about" for
   `codex`, "… in your system prompt …" for `grok`, as `claude`'s says.
   `claude` is unchanged.
5. **The argv is words from end to end.** `apply` starts `docker run`
   without a shell, docker passes the words to the container, and the
   image's `sh` runs `"$@"` (section 7.2), so the text arrives as
   written; the tests pass a hostile text through `sh -c '"$@"'`.
6. **Over the platform's limit, the old line.** Linux passes no argv
   word over `MAX_ARG_STRLEN` (32 pages, 131072 bytes with its NUL), and
   none holding a NUL; the CLIs read the text as UTF-8. A word that
   cannot be passed is not passed: the prompt line names `system.md` as
   before and the result records `delivery file` (section 2), which
   tells such a run apart (the scorecard does not read the line). The limit is the platform's, not
   a budget of Daisy's: no size is chosen here. Alternative: failing the
   run (the maintainer may prefer it; R7's Question 1 asks). The largest
   `system.md` measured was 62 KB, the architect's.
7. **The file stays the record.** `system.md` is written and read back
   as before; the run's record hashes the file (`prompt_hash`,
   `config_hash`), whatever the delivery, and decision 196's `context`
   sizes are the file's. `<run>/argv`, one argument a line, records the
   carried word as `<flag>=<the text of /job/io/system.md>`, so the
   record holds no second copy of the text and no word spans lines.

**What it changes for a live swarm.** After a restart onto this build,
every `codex` and `grok` member's argv differs, and neither recorded
hash shows it: both are read from `system.md`, which the delivery does
not change (`config_hash` as before; `prompt_hash` is each run's own,
its header naming the run). The reading is therefore by window, before
and after the restart (a row's `root_sha` naming the root): the
worker's `system.md` re-reads (expected near none), its calls per run
and its input per run.

**Not run here.** The opt-in tests `TestRealCodexTakesInstructions` and
`TestRealGrokTakesRules` (`internal/swarm/provider`) run the real CLIs
on the argv, with `system.md` never written, and pass only when the
reply holds a sentinel that the instructions alone carry. They need a
logged-in scratch copy of a CLI home (`DAISY_TEST_CODEX_HOME`,
`DAISY_TEST_GROK_HOME`) and the network; they were not run at the build.

**Status.** In force. Amends section 9's adapter table and its paragraph
on how each CLI receives the files (the sentence that `codex` has no
system-prompt flag and `grok`'s take text, so both files are named in
the one prompt), and the seam's `Command`.
