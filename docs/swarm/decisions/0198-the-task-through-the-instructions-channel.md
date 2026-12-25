# 0198. The Task through the instructions channel

From the measured baseline of 2026-12-24 (decision
[196](0196-context-measured-per-run.md)'s records and the hand
measurement before them): the worker on `codex` read its `system.md`
about five times a run, mostly whole again or in pages, early in the
run. `codex` had no flag Daisy used for the persona and Task, so the
Task reached it as a tool's output (`cat /job/io/system.md`), which the
CLI may cut short, and every re-read is carried in every later call's
context. Built on 2026-12-24: `docs/swarm.md` sections 2 (`<run>/argv`,
`<run>/instructions`, `<run>/result`), 7.2 (the mounts), 7.3 (The
prompt files) and 9 (the adapter table, the seam's `Command`, the
paragraph on how each CLI receives the files).

**The problem.** Section 9 said `codex` has no system-prompt flag and
`grok`'s take text, not a file, so both files were named in the one
prompt line. Both CLIs do have a channel that adds text to their own
instructions. The Task read once, whole, ahead of the prompt is what
`claude`'s `--append-system-prompt-file` already gives its members.
The first build passed the text as a word (`-c developer_instructions=`,
`--rules=`); its review found that a word is what a member reads when it
lists its processes (`ps`, `pgrep -af`, `/proc/<pid>/cmdline`, several
copies: the `sh` the container runs, the CLI, a shim's child), which a
worker polling its gate does 9 to 12 times a run, adding the Task to its
input instead of saving it, and what its `pkill -f <phrase>` matches, a
phrase of the Task killing the member's own CLI. So no word carries the
text (revised the same day).

**The choices.**

1. **`codex`: `developer_instructions` in
   `/etc/codex/managed_config.toml`.**
   A config key of codex 0.166.0 (its `--strict-config` accepts it,
   refuses an unknown key, and refuses a value not a string), sent as a
   developer message beside codex's own base prompt, set in its managed
   config file, the config layer above every other, which the launch
   mounts per run (`<run>/instructions` at `/etc/codex`, read-only; an
   image's own `/etc/codex` is hidden, and `daisy-member:1` has none).
   Not the system `/etc/codex/config.toml`, the lowest layer: `codex
   exec` marks the folder it starts in trusted, and the repository's
   `.codex/config.toml` there overrides it, so that a repository, or a
   worker's branch before its review, could replace the Task (the second
   review, checked on the installed codex the same way: a project
   `developer_instructions` replaced the system file's and not the
   managed file's). Marking the folder untrusted with `-c` was rejected:
   it drops the repository's `AGENTS.md` too.
   Alternatives: `-c developer_instructions=<text>`, a word (the
   problem); `--profile`, which reads `$CODEX_HOME/<name>.config.toml`,
   and `CODEX_HOME`'s own files, the login slot every run of the
   credential shares, where a per-run file does not belong;
   `model_instructions_file`, which takes a file but replaces codex's
   base prompt, the tool-use instructions the model was trained with
   (R7's Question 1, recommended against). Checked on 2026-12-24
   against the installed codex without a login or network, the file
   bound at `/etc/codex` in a private mount namespace
   (`bwrap`): the session record it writes before its first request
   holds a `developer` message equal byte for byte to the text Daisy
   wrote, holding newlines, a carriage return, both quotes, backslashes,
   `$`, `${…}`, backticks, `$(…)`, a tab, a bell, DEL, U+2028, `'''`,
   `"""`, a non-ASCII letter and a leading `--`; codex's base
   instructions kept.
2. **The value is a TOML basic string:** quoted, `\` and `"` escaped,
   each control character `\n`, `\t`, `\r` or `\uXXXX` (DEL too), every
   other character as it is. Each of those escapes is also Go's, so the
   test reads the value back with `strconv.Unquote`; Python's `tomllib`
   reads it back identically (the build's evidence).
3. **`grok`: a rules file, `<W>/.grok/rules/system.md`.** grok 1.0.70
   loads each `*.md` in its working folder's `.grok/rules` (the folder
   is no repository: `/job`, grok being Confined) as an always-applied
   workspace rule, whole, in the first user message, before the prompt
   (`<always_applied_workspace_rule>`), its trailing white space
   trimmed; the launch mounts `<run>/instructions` there read-only.
   Checked on 2026-12-24 without a login, the installed grok pointed at
   a local server that recorded its requests: a 176 KB rule arrived
   whole; the text Daisy wrote arrived equal but for its trailing
   newline. Alternatives: `--rules=<text>`, a word (the problem; it
   lands in the system message, `<human_rules>`); the rule in the
   first user message is what is left without a word, and it is as much
   a fixed prefix of every request. grok reads a rule's YAML front
   matter and drops it.
4. **The prompt line names `prompt.md` alone.** "Read <P>: it is the
   material the task in your developer instructions is about" for
   `codex`, "… in your workspace rules …" for `grok`, as `claude`'s says
   "… system prompt …". `claude` is unchanged.
5. **No word carries the text.** The argv is as short as before the
   change; `<run>/argv` records it as it is, and holds `--mount` lines
   for `<run>/instructions`. The tests check that no word of the
   argv, nor a line of `<run>/argv`, holds any line of `system.md`.
6. **A text the CLI would not read as written, the old line.** One not
   UTF-8 (TOML's strings and grok's rules are UTF-8), and for `grok`
   one holding a NUL or beginning with `---` (front matter; Render's
   begins `# Persona`). It is not given so: the prompt line names
   `system.md` as before and the result records `delivery file`
   (section 2), which tells such a run apart (the scorecard does not
   read the line). No size is chosen: no argv limit applies to a file.
   Alternative: failing the run (the maintainer may prefer it; R7's
   Question 1 asks).
7. **The file stays the record.** `system.md` is written and read back
   as before; the run's record hashes the file (`prompt_hash`,
   `config_hash`), whatever the delivery, and decision 196's `context`
   sizes are the file's. `<run>/instructions/<name>` is the file as the
   CLI was given it (codex's `managed_config.toml`, grok's copy of `system.md`),
   kept with the run.

**What it changes for a live swarm.** After a restart onto this build,
every `codex` and `grok` member's prompt line differs and its Task is in
its instructions file, and neither recorded hash shows it: both are read
from `system.md`, which the delivery does not change (`config_hash` as
before; `prompt_hash` is each run's own, its header naming the run).
The reading is therefore by window, before and after the restart (a
row's `root_sha` naming the root): the worker's `system.md` re-reads
(expected near none), its calls per run and its input per run.

**Not run here.** The opt-in tests `TestRealCodexTakesInstructions` and
`TestRealGrokTakesRules` (`internal/swarm/provider`) run the real CLIs
on the argv and the file, with `system.md` never written, and pass only
when the reply holds a sentinel that the instructions alone carry
(codex's `/etc/codex` bound by `bwrap`). They need a logged-in scratch
copy of a CLI home (`DAISY_TEST_CODEX_HOME`, `DAISY_TEST_GROK_HOME`) and
the network; they were not run at the build. Nor was a member image's
codex or grok checked; the image's CLI versions are the plan's.

**Status.** In force. Amends section 9's adapter table and its paragraph
on how each CLI receives the files (the sentence that `codex` has no
system-prompt flag and `grok`'s take text, so both files are named in
the one prompt), the seam's `Command`, and section 7.2's mounts.
