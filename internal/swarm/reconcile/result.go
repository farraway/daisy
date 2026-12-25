package reconcile

import (
	"errors"
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/lifecycle"
)

// Result is a run's result, `<run>/result` (section 2): the lines `swarm
// apply` appends at each event, one a line, read whole. Its vocabulary is
// the keys below, each a line's first word or words. A line is made here
// alone, by its key (key.line, or a constructor below for a line of more
// parts), as an entry, the only thing Append writes; and found by its
// key alone (find), each value read by one method here: so that a line's
// form is in one place, where it is both written and read. The file is
// append-only: each step a collection did is a line, so a collection
// retried reads what it did (Done) and does the rest (section 7.6).
type Result []string

// An entry is a result line as it is written: made here alone, by a key.
type entry string

// A key is a result line's first word or words: the line is the key
// alone, the key and a space, or, a reason's key, the key and ": ". Keys
// are made here alone, so that a key misspelt elsewhere is no key.
type key struct {
	word   string
	reason bool // its value is a reason: `<key>: <reason>`
}

// The keys, in the order of section 2's table.
var (
	keyStart      = key{word: "start"}                    // `start <sha>`, or `start <name> <sha>` per repository
	keyBranch     = key{word: "branch"}                   // a worker's `branch swarm/<n>-<s> in <name>` (branchLine)
	keyUnpushed   = key{word: "unpushed"}                 // `unpushed <sha>`, the kept commit a worker starts from
	keyResource   = key{word: "resource"}                 // `resource <name> <sha>`, a repository the resources were taken from
	keyNotes      = key{word: "notes"}                    // `notes`, then a collection's `notes pushed|unchanged|branch …`
	keyNotesBase  = key{word: "notes-base"}               // `notes-base <sha>`
	keyNotesKept  = key{word: "notes kept", reason: true} // `notes kept: <reason>`
	keyLabel      = key{word: "label"}                    // `label swarm:<stage>`, the stage the run was launched on
	keyQuestion   = key{word: "question"}                 // a run on an issue carrying swarm:question
	keyAmendment  = key{word: "amendment"}                // an architect's run on an amendment
	keyAmended    = key{word: "amended"}                  // `amended <a> at <time>` (amendedLine)
	keyPropose    = key{word: "propose"}                  // a batch run's `propose <p>`
	keyFollowUps  = key{word: "follow-ups"}               // `follow-ups #<f> …`
	keyStarted    = key{word: "started"}                  // `started <time>`
	keyDeadline   = key{word: "deadline"}                 // `deadline <time>`
	keyWarned     = key{word: "warned"}                   // `warned <time>`
	keyUnwarned   = key{word: "warning not written", reason: true}
	keyCredential = key{word: "credential"} // `credential <provider> env <VAR>` or `… slot <j>` (credentialLine)
	keyPersona    = key{word: "persona"}    // `persona <provider> <model> <effort>`
	keyRound      = key{word: "round"}      // a reviewer's `round <r>`
	keyContext    = key{word: "context"}    // `context system|prompt|<block> <bytes>`, the rendered files' sizes (contextLines)
	keyDelivery   = key{word: "delivery"}   // `delivery file`: the CLI's instructions file could not hold system.md's text (deliveryFileLine)
	keyCost       = key{word: "cost"}       // `cost <usd> tokens <in>/<out> turns <t>[ cached <c>]` (costLine)
	keyCalls      = key{word: "calls"}      // `calls <n>`, the member's tool calls as its CLI's output reports them
	// The end lines, each ending with its time (section 2): `ended` a
	// container another apply started, gone, whose member finished
	// (Finished; its streams died with that apply).
	keyExited       = key{word: "exited"} // `exited <code> <time>`
	keyTimeout      = key{word: "timeout"}
	keyLaunchFailed = key{word: "launch-failed"}
	keyAbandoned    = key{word: "abandoned"}
	keyEnded        = key{word: "ended"}
	keyFailed       = key{word: "failed", reason: true} // `failed: <reason>`
	keyFault        = key{word: "fault", reason: true}  // `fault: <reason>`
	// A collection's steps (section 7.6).
	keyFetched     = key{word: "fetched"}                    // `fetched <sha>`
	keyFetchFailed = key{word: "fetch failed", reason: true} // `fetch failed: <reason>`
	keyUnstamped   = key{word: "unstamped"}                  // `unstamped <sha>`
	keyPushed      = key{word: "pushed"}                     // `pushed <sha>`
	keyCreatedPR   = key{word: "created pull"}               // `created pull <m>`
	keyStale       = key{word: "stale"}                      // `stale <sha>`, or a merge check's `stale <time>`
	keyKept        = key{word: "kept"}                       // `kept refs/swarm-runs/<n>-worker-<k>`
	keyRerun       = key{word: "check rerun", reason: true}  // `check rerun: <reason>`
	keyPosted      = key{word: "posted"}                     // `posted comment`, `posted review`
	keyContinued   = key{word: "continued"}                  // `continued <file> <i> of <c>` (continuedLine)
	keyAttached    = key{word: "attached"}                   // `attached <file> <url>`
	keyArtifact    = key{word: "artifact"}                   // `artifact <name> attached <url>` (artifactLine)
	keyRelabelled  = key{word: "relabelled"}                 // `relabelled <from> <to>`
	keyFlagged     = key{word: "flagged"}                    // `flagged <label>`
	keyTriaged     = key{word: "triaged"}                    // `triaged #<f>`
	keyCreating    = key{word: "creating"}                   // `creating <i>`, then `created <i> #<m>` (createdLine)
	keyRecorded    = key{word: "recorded"}
	keyOutcome     = key{word: "outcome"} // `outcome <outcome>`
	keyCollected   = key{word: "collected"}
	// A merge check's and a main check's (section 12.1).
	keyMerge    = key{word: "merge"} // `merge <name> <head> into <base> at <sha>` (mergeLine)
	keyMain     = key{word: "main"}  // `main <name> <sha> tree <tree>` (mainLine)
	keyTree     = key{word: "tree"}  // `tree <tree>`
	keyPassed   = key{word: "passed"}
	keyRed      = key{word: "red"}
	keyGreen    = key{word: "green"} // `green <sha>`
	keyHeld     = key{word: "held"}
	keySentBack = key{word: "sent back"}
	keyAlready  = key{word: "already"} // `already <run>`
	keyRouted   = key{word: "routed"}  // `routed #<n>` or `routed owner`
)

// endKeys are the keys of a result's end line (section 2).
var endKeys = []key{keyExited, keyTimeout, keyLaunchFailed, keyAbandoned, keyEnded}

// stepKey is the key of a step's line: `<step> started <time>`, `<step>
// deadline <time>`, `<step> exited <code> <time>`, `<step> timeout
// <time>`, `<step>` "deps" or "check".
func stepKey(step, word string) key { return key{word: step + " " + word} }

// servicesKey is the key of a step's test services' line (section 7.6,
// step 4): `services <step> up <names>`, `services <step> down`, and
// `services <step> refused: <reason>`.
func servicesKey(step, word string) key {
	return key{word: "services " + step + " " + word, reason: word == "refused"}
}

// line is the entry of key k with its values: `<key> <v> …`, a reason's
// `<key>: <v> …`; the key alone with none.
func (k key) line(v ...string) entry {
	if len(v) == 0 {
		return entry(k.word)
	}
	sep := " "
	if k.reason {
		sep = ": "
	}
	return entry(k.word + sep + strings.Join(v, " "))
}

// at is the entry with the time t after it, as an end line and a step's
// end line end.
func (e entry) at(t string) entry { return e + " " + entry(t) }

// branchLine is a worker run's or a check's `branch <branch> in <name>`.
func branchLine(branch, name string) entry { return keyBranch.line(branch, "in", name) }

// amendedLine is the collection's step that numbers its amendment and
// stamps its time, `amended <a> at <time>`, so that a retried collection
// writes the same amendment again (section 6, The amendment).
func amendedLine(a int, at string) entry { return keyAmended.line(strconv.Itoa(a), "at", at) }

// credentialLine is the credential the run is launched with, its
// provider and kind, "env" or "slot", and the variable or slot.
func credentialLine(prov, kind, name string) entry { return keyCredential.line(prov, kind, name) }

// costLine is the run's usage as its CLI reported it: usd "-" when not
// reported (section 3), cached "" when not reported.
func costLine(usd string, in, out, turns int, cached string) entry {
	v := []string{usd, "tokens", fmt.Sprintf("%d/%d", in, out), "turns", strconv.Itoa(turns)}
	if cached != "" {
		v = append(v, "cached", cached)
	}
	return keyCost.line(v...)
}

// contextLine is a size the run's input was rendered at, in bytes:
// `context system <bytes>`, `context prompt <bytes>`, or a top-level
// block's, `context <block> <bytes>` (section 2; Tally names them).
func contextLine(name string, bytes int) entry { return keyContext.line(name, strconv.Itoa(bytes)) }

// deliveryFileLine: the provider's CLI takes system.md's text in an
// instructions file of its own, but would not read the text as written
// (not UTF-8; for grok a NUL or front matter), so its prompt named
// system.md for the member to read (section 9; decision 198).
func deliveryFileLine() entry { return keyDelivery.line("file") }

// callsLine is the member's tool calls as its CLI's output counts them.
func callsLine(n int) entry { return keyCalls.line(strconv.Itoa(n)) }

// costUsage is a result's cost line read: `cost <usd|-> tokens
// <in>/<out> turns <t>[ cached <c>]` (section 2), cached "" when the
// line has no count.
type costUsage struct{ usd, in, out, turns, cached string }

// readCost is a cost line's usage, `cost <usd> tokens <in>/<out> turns
// <t>`, with ` cached <c>` after it when known; ok false for a line of
// any other form.
func readCost(line string) (costUsage, bool) {
	f := strings.Fields(line)
	if !((len(f) == 6 || len(f) == 8 && f[6] == "cached") && f[0] == keyCost.word && f[2] == "tokens" && f[4] == "turns") {
		return costUsage{}, false
	}
	u := costUsage{usd: f[1], turns: f[5]}
	u.in, u.out, _ = strings.Cut(f[3], "/")
	if len(f) == 8 {
		u.cached = f[7]
	}
	return u, true
}

// createdLine is the issue m a batch run's proposal i created, recorded
// after its body continued, `created <i> #<m>`.
func createdLine(i, m int) entry { return createdKey(i).line("#" + strconv.Itoa(m)) }

func createdKey(i int) key { return key{word: "created " + strconv.Itoa(i)} }

// continuedLine is continuation i of c of the text's file posted.
func continuedLine(file string, i, c int) entry {
	return keyContinued.line(file, strconv.Itoa(i), "of", strconv.Itoa(c))
}

// notAttachedKey is the key of the forge's refusal of the text's whole
// file, `not attached <file>: <reason>`.
func notAttachedKey(file string) key { return key{word: "not attached " + file, reason: true} }

// artifactKey is the key of what the collection did with the artifact
// name: `artifact <name> attached <url>`, `artifact <name> not attached:
// <reason>`, `artifact <name> skipped: <reason>`.
func artifactKey(name, word string) key {
	return key{word: keyArtifact.word + " " + name + " " + word, reason: word != "attached"}
}

// notes is what a notes step's line says (NotesRepo.Publish): "pushed"
// and the commit, "branch" and the branch, "kept" and the reason, or
// "unchanged".
func (e entry) notes() (what, v string) {
	l := string(e)
	if keyNotesKept.of(l) {
		return "kept", keyNotesKept.rest(l)
	}
	what, rest, _ := strings.Cut(keyNotes.rest(l), " ")
	v, _, _ = strings.Cut(rest, " ")
	return what, v
}

// mergeLine is a merge check's first result line, `merge <name> <head>
// into <base sha> at <merge sha>` (section 2).
type mergeLine struct{ name, head, base, sha string }

func (m mergeLine) entry() entry { return keyMerge.line(m.name, m.head, "into", m.base, "at", m.sha) }

func (m mergeLine) String() string { return string(m.entry()) }

// mainLine is a main check's first result line, `main <name> <sha> tree
// <tree>` (section 2).
type mainLine struct{ name, sha, tree string }

func (m mainLine) entry() entry { return keyMain.line(m.name, m.sha, "tree", m.tree) }

func (m mainLine) String() string { return string(m.entry()) }

// resultOf is the result that lines make, as the collection holds its
// steps (collection.step).
func resultOf(lines ...entry) Result {
	res := make(Result, len(lines))
	for i, l := range lines {
		res[i] = string(l)
	}
	return res
}

// find is the result's first line of key k, ok false when it holds none.
func (res Result) find(k key) (string, bool) {
	for _, l := range res {
		if k.of(l) {
			return l, true
		}
	}
	return "", false
}

// of: the line is one of key k's.
func (k key) of(l string) bool {
	return l == k.word || strings.HasPrefix(l, k.word+" ") || strings.HasPrefix(l, k.word+": ")
}

// value is the first line of key k past its key and the space or ": "
// after it, "" for the key alone.
func (res Result) value(k key) (string, bool) {
	l, ok := res.find(k)
	if !ok {
		return "", false
	}
	return k.rest(l), true
}

// rest is line l of key k past its key and the space or ": " after it.
func (k key) rest(l string) string {
	rest := strings.TrimPrefix(l, k.word)
	if v, cut := strings.CutPrefix(rest, ": "); cut {
		return v
	}
	return strings.TrimPrefix(rest, " ")
}

// has: the result holds a line of key k.
func (res Result) has(k key) bool { _, ok := res.find(k); return ok }

// get is the value of k, "" when the result holds none.
func (res Result) get(k key) string { v, _ := res.value(k); return v }

// Done: the result holds the line itself, a step a collection did.
func (res Result) Done(line entry) bool { return slices.Contains(res, string(line)) }

// at is the time the first line of key k ends with.
func (res Result) at(k key) (time.Time, bool) {
	if l, ok := res.find(k); ok {
		f := strings.Fields(l)
		if t, err := time.Parse(time.RFC3339Nano, f[len(f)-1]); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// end is the key of the run's end line, ok false when it has none.
func (res Result) end() (key, bool) {
	for _, l := range res {
		w, _, _ := strings.Cut(l, " ")
		if i := slices.IndexFunc(endKeys, func(k key) bool { return k.word == w }); i >= 0 {
			return endKeys[i], true
		}
	}
	return key{}, false
}

// End is the run's end line's first word, "" when it has none.
func (res Result) End() string { k, _ := res.end(); return k.word }

// Ended: the run has its end line.
func (res Result) Ended() bool { return res.End() != "" }

// LaunchFailed: the run ended before its container started.
func (res Result) LaunchFailed() bool { return res.End() == keyLaunchFailed.word }

// Abandoned: the run's container was gone with no status, or stopped
// past its time by an apply (section 7.7).
func (res Result) Abandoned() bool { return res.End() == keyAbandoned.word }

// EndTime is when the run ended, its end line's time, else its started
// line's.
func (res Result) EndTime() (time.Time, bool) {
	if e, ok := res.end(); ok {
		if t, ok := res.at(e); ok {
			return t, true
		}
	}
	return res.at(keyStarted)
}

// LastEnd is the time of the run's last end line, to its fraction when
// written (endStamp); zero when it has none.
func (res Result) LastEnd() time.Time {
	var at time.Time
	for _, l := range res {
		f := strings.Fields(l)
		if len(f) > 1 && slices.ContainsFunc(endKeys, func(k key) bool { return k.word == f[0] }) {
			at, _ = time.Parse(time.RFC3339, f[len(f)-1])
		}
	}
	return at
}

// Span is when the run's container started and when it exited or timed
// out, as section 11 times a run; zero for either it lacks (a run that
// failed to launch, was abandoned or ended under another apply has no
// end of its own).
func (res Result) Span() (from, to time.Time) {
	for _, l := range res {
		f := strings.Fields(l)
		switch {
		case len(f) >= 2 && f[0] == keyStarted.word:
			from, _ = time.Parse(time.RFC3339, f[1])
		case len(f) == 3 && f[0] == keyExited.word, len(f) == 2 && f[0] == keyTimeout.word:
			to, _ = time.Parse(time.RFC3339, f[len(f)-1])
		}
	}
	return from, to
}

// CheckSpan is when a worker run's check started and when it exited, as
// section 11 times it: from its dependency step's start (section 7.6,
// step 4), or, for a rerun of the check alone, its own.
func (res Result) CheckSpan() (from, to time.Time) {
	var deps time.Time
	for _, l := range res {
		f := strings.Fields(l)
		switch {
		case len(f) == 3 && stepKey("deps", "started").of(l):
			deps, _ = time.Parse(time.RFC3339, f[2])
		case len(f) == 3 && stepKey("check", "started").of(l):
			from, deps = deps, time.Time{}
			if from.IsZero() {
				from, _ = time.Parse(time.RFC3339, f[2])
			}
		case len(f) == 4 && stepKey("check", "exited").of(l):
			to, _ = time.Parse(time.RFC3339, f[3])
		}
	}
	return from, to
}

// Relabels is each move the run's launch and collection made, `from` and
// `to` by the stages' current names (a run recorded before the rename
// names the old, lifecycle.Renamed).
func (res Result) Relabels() [][2]string {
	var moves [][2]string
	for _, l := range res {
		if f := strings.Fields(l); len(f) == 3 && f[0] == keyRelabelled.word {
			moves = append(moves, [2]string{lifecycle.Current(f[1]), lifecycle.Current(f[2])})
		}
	}
	return moves
}

// Collected: the run's collection is done, its last line.
func (res Result) Collected() bool { return res.has(keyCollected) }

// Recorded: the run's record is made (section 7.6, The run's record).
func (res Result) Recorded() bool { return res.has(keyRecorded) }

// Outcome is the run's outcome, "" before its collection wrote it.
func (res Result) Outcome() string { return res.get(keyOutcome) }

// Fault is the reason of the run's fault, ok false when it has none.
func (res Result) Fault() (string, bool) { return res.value(keyFault) }

// Failed is the reason of the run's failure, ok false when it has none.
func (res Result) Failed() (string, bool) { return res.value(keyFailed) }

// InFlight: the run started, or ended, and is not collected.
func (res Result) InFlight() bool { return !res.Collected() && (res.has(keyStarted) || res.Ended()) }

// Label is the stage the run was launched on, by its current name: a run
// recorded before the stages' rename names it by the old name
// (lifecycle.Renamed).
func (res Result) Label() string { return lifecycle.Current(res.get(keyLabel)) }

// Start is the commit the run started from, `<sha>` (`<name> <sha>` for
// a run of every repository); "" when it holds none.
func (res Result) Start() string { return res.get(keyStart) }

// StartIn is the commit of repository name the run started from, for a
// run of every repository.
func (res Result) StartIn(name string) (string, bool) {
	return res.value(key{word: keyStart.word + " " + name})
}

// Started is when the run's container started, as written.
func (res Result) Started() (string, bool) { return res.value(keyStarted) }

// StartedAt is when the run's container started.
func (res Result) StartedAt() (time.Time, bool) { return res.at(keyStarted) }

// Deadline is the run's deadline, ok false for a run launched attached,
// before the line (section 7.10, rule 2).
func (res Result) Deadline() (time.Time, bool) { return res.at(keyDeadline) }

// Detached: the run was launched detached, by a build that writes its
// deadline (section 7.10, rule 2).
func (res Result) Detached() bool { return res.has(keyDeadline) }

// Warned: the run's warning at 80% of its span was written.
func (res Result) Warned() bool { return res.has(keyWarned) }

// Credential is the credential the run was launched with, its provider
// and `env <VAR>` or `slot <j>`; ok false for none or a line of another
// form.
func (res Result) Credential() (prov, kind, name string, ok bool) {
	l, _ := res.find(keyCredential)
	if f := strings.Fields(l); len(f) == 4 {
		return f[1], f[2], f[3], true
	}
	return "", "", "", false
}

// CredentialKey is the credential as <state>/capacity names it,
// `<provider>/<j>` for a slot, `<provider>/env` for an env variable.
func (res Result) CredentialKey() (string, bool) {
	prov, kind, name, ok := res.Credential()
	if kind == "env" {
		return prov + "/env", ok
	}
	return prov + "/" + name, ok
}

// Persona is the persona the run was launched with; ok false for none
// (launched by an older Daisy, argvPersona) or a line of another form.
func (res Result) Persona() (prov, model, effort string, ok bool) {
	l, _ := res.find(keyPersona)
	if f := strings.Fields(l); len(f) == 4 {
		return f[1], f[2], f[3], true
	}
	return "", "", "", false
}

// Round is a reviewer's round, as written; "" for none.
func (res Result) Round() string { return res.get(keyRound) }

// Cost is the run's usage as its cost line reports it (readCost); ok
// false for none or a line of another form.
func (res Result) Cost() (costUsage, bool) {
	l, ok := res.find(keyCost)
	if !ok {
		return costUsage{}, false
	}
	return readCost(l)
}

// Context is the sizes the run's input was rendered at, by name, each
// `context <name> <bytes>` line's (`system` and `prompt` the files',
// each other name a top-level block's), in their order; ok false when
// the result holds no `context system` line (a run launched before
// the lines, and not backfilled, or one whose system.md was not
// written). A line of another form is passed over.
func (res Result) Context() (names []string, bytes map[string]int, ok bool) {
	bytes = map[string]int{}
	for _, l := range res {
		f := strings.Fields(l)
		if len(f) != 3 || f[0] != keyContext.word {
			continue
		}
		n, err := strconv.Atoi(f[2])
		if err != nil {
			continue
		}
		if _, seen := bytes[f[1]]; !seen {
			names = append(names, f[1])
		}
		bytes[f[1]] = n
	}
	_, ok = bytes["system"]
	return names, bytes, ok
}

// Measured: the result holds the sizes of the run's input.
func (res Result) Measured() bool { _, _, ok := res.Context(); return ok }

// Calls is the member's tool calls, its `calls <n>` line's; ok false for
// none (a CLI whose output counts none) or a line of another form.
func (res Result) Calls() (int, bool) {
	v, ok := res.value(keyCalls)
	n, err := strconv.Atoi(v)
	return n, ok && err == nil
}

// Counted: the result holds a calls line.
func (res Result) Counted() bool { return res.has(keyCalls) }

// The status's throughput reads a run's lines as they were first read
// there, each key's last line of its form, a line of another form
// passed over: a run's later outcome, label, persona or cost line
// stands for the earlier. (The methods above read the first line, as
// the collection and the launch do.)

// lastFields is the fields of the result's last line of key k that has n
// of them (n < 0: two or more), nil when it holds none.
func (res Result) lastFields(k key, ok func(n int) bool) []string {
	var got []string
	for _, l := range res {
		if f := strings.Fields(l); len(f) > 0 && f[0] == k.word && ok(len(f)) {
			got = f
		}
	}
	return got
}

// LastOutcome is the outcome of the result's last `outcome <outcome>`
// line, "" when it holds none.
func (res Result) LastOutcome() string {
	if f := res.lastFields(keyOutcome, func(n int) bool { return n == 2 }); f != nil {
		return f[1]
	}
	return ""
}

// LastLabel is the stage of the result's last `label <stage>` line, by
// its current name, "" when it holds none.
func (res Result) LastLabel() string {
	if f := res.lastFields(keyLabel, func(n int) bool { return n == 2 }); f != nil {
		return lifecycle.Current(f[1])
	}
	return ""
}

// LastModel is the model of the result's last persona line of its form,
// "" when it holds none.
func (res Result) LastModel() string {
	if f := res.lastFields(keyPersona, func(n int) bool { return n == 4 }); f != nil {
		return f[2]
	}
	return ""
}

// LastCostUSD is the cost of the last cost line that reports one, ok
// false when none does: a line with `-`, or of another form, leaves the
// one before it.
func (res Result) LastCostUSD() (float64, bool) {
	var usd float64
	var ok bool
	for _, l := range res {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == keyCost.word {
			if v, err := strconv.ParseFloat(f[1], 64); err == nil {
				usd, ok = v, true
			}
		}
	}
	return usd, ok
}

// LastCost is the usage of the result's last cost line (readCost), ok
// false when that line is of another form or there is none.
func (res Result) LastCost() (costUsage, bool) {
	f := res.lastFields(keyCost, func(n int) bool { return n >= 2 })
	return readCost(strings.Join(f, " "))
}

// Branch is a worker run's branch, swarm/<n>-<s>.
func (res Result) Branch() string {
	b, _, _ := strings.Cut(res.get(keyBranch), " in ")
	return b
}

// Repo is the repository of a worker run's branch.
func (res Result) Repo() string {
	l, _ := res.find(keyBranch)
	_, name, _ := strings.Cut(l, " in ")
	return name
}

// Unpushed is the kept commit a worker run started from, not yet on its
// slice's branch (section 7.9).
func (res Result) Unpushed() string { return res.get(keyUnpushed) }

// Fetched is the commit fetched from a worker run's clone, "" before
// the fetch.
func (res Result) Fetched() string { return res.get(keyFetched) }

// FetchFailures is the error of each fetch from a worker's clone that
// failed.
func (res Result) FetchFailures() []string {
	var out []string
	for _, l := range res {
		if keyFetchFailed.of(l) {
			out = append(out, keyFetchFailed.rest(l))
		}
	}
	return out
}

// Pushed is the commit the run pushed, "" when it pushed none.
func (res Result) Pushed() string { return res.get(keyPushed) }

// CreatedPull is the number of the pull request the run created.
func (res Result) CreatedPull() (int, bool) {
	v, ok := res.value(keyCreatedPR)
	m, _ := strconv.Atoi(v)
	return m, ok
}

// StartedFrom: the run's start line is `start <sha>`, whatever sha, "" too.
func (res Result) StartedFrom(sha string) bool {
	l, _ := res.find(keyStart)
	return l == string(keyStart.line(sha))
}

// Stale: the run's pull request moved on during it.
func (res Result) Stale() bool { return res.has(keyStale) }

// Kept: a worker run's commits are kept in the mirror.
func (res Result) Kept() bool { return res.has(keyKept) }

// Question: the run was launched on an issue carrying swarm:question.
func (res Result) Question() bool { return res.has(keyQuestion) }

// Amendment: the run was launched on an amendment.
func (res Result) Amendment() bool { return res.has(keyAmendment) }

// Amended is the amendment the run's collection numbered and the time
// it stamped (amendedLine), ok false when it has not.
func (res Result) Amended() (a int, at string, ok bool) {
	l, _ := res.find(keyAmended)
	m := amendedRe.FindStringSubmatch(l)
	if m == nil {
		return 0, "", false
	}
	a, _ = strconv.Atoi(m[1])
	return a, m[2], true
}

var amendedRe = regexp.MustCompile(`^amended ([1-9][0-9]*) at (\S+)$`)

// Propose is the number of proposals a batch run's pacing allowed.
func (res Result) Propose() int { p, _ := strconv.Atoi(res.get(keyPropose)); return p }

// Proposed is how many proposals a batch run created, its `creating <i>`
// lines (the throughput's owner runs per proposal, decision 202).
func (res Result) Proposed() int {
	k := 0
	for _, l := range res {
		if f := strings.Fields(l); len(f) == 2 && f[0] == keyCreating.word {
			k++
		}
	}
	return k
}

// FollowUps is the issues, `#<f>`, a batch run's prompt holds under its
// `# Follow-ups`.
func (res Result) FollowUps() []string { return strings.Fields(res.get(keyFollowUps)) }

// Created is the number of the issue a batch run's proposal i created,
// recorded after a body continued.
func (res Result) Created(i int) (int, bool) {
	v, ok := res.value(createdKey(i))
	n, err := strconv.Atoi(strings.TrimPrefix(v, "#"))
	return n, ok && err == nil
}

// NotesBase is the commit of the notes' clone the run's copy was made
// from.
func (res Result) NotesBase() (string, bool) { return res.value(keyNotesBase) }

// NotesDone: the run's notes were collected, pushed, unchanged, branched
// or kept.
func (res Result) NotesDone() bool { return res.has(keyNotes) }

// NotesKept: the run's notes were kept, not pushed.
func (res Result) NotesKept() bool { return res.has(keyNotesKept) }

// Merge is a merge check's first line, ok false when it holds none.
func (res Result) Merge() (m mergeLine, ok bool) {
	l, ok := res.find(keyMerge)
	f := strings.Fields(l)
	if !ok || len(f) != 7 || f[3] != "into" || f[5] != "at" {
		return mergeLine{}, false
	}
	return mergeLine{f[1], f[2], f[4], f[6]}, true
}

// Main is a main check's first line, ok false when it holds none.
func (res Result) Main() (m mainLine, ok bool) {
	l, ok := res.find(keyMain)
	f := strings.Fields(l)
	if !ok || len(f) != 5 || f[3] != "tree" {
		return mainLine{}, false
	}
	return mainLine{f[1], f[2], f[4]}, true
}

// Tree is the tree a merge check checked; "" for one recorded before its
// tree line was written.
func (res Result) Tree() string { return res.get(keyTree) }

// Passed: the merge check or main check passed.
func (res Result) Passed() bool { return res.has(keyPassed) }

// Red: the main check made its base red.
func (res Result) Red() bool { return res.has(keyRed) }

// Green: the main check's base was told green again.
func (res Result) Green() bool { return res.has(keyGreen) }

// Held: the merge check's failure was held.
func (res Result) Held() bool { return res.has(keyHeld) }

// SentBack: the held merge check's failure was sent back.
func (res Result) SentBack() bool { return res.has(keySentBack) }

// Already is the run whose check of the same tree the merge check stands
// on, ok false when it ran its own.
func (res Result) Already() (string, bool) { return res.value(keyAlready) }

// Routed: the main check's failure was routed.
func (res Result) Routed() bool { return res.has(keyRouted) }

// Rerun: a classified failure was run again (section 7.9).
func (res Result) Rerun() bool { return res.has(keyRerun) }

// SinceRerun is the lines a run's check is read from (section 7.9):
// those after its `check rerun`, every line when it has none; and
// whether that rerun is the check's alone, its dependency step having
// ended 0 before it, so that the step is not run again.
func (res Result) SinceRerun() (after Result, checkAlone bool) {
	for i, l := range res {
		if strings.HasPrefix(l, keyRerun.word+": ") {
			before := res[:i]
			return res[i+1:], before.DepsFailed() == "" && !before.StepTimedOut("deps")
		}
	}
	return res, false
}

// StepStarted: the step started.
func (res Result) StepStarted(step string) bool { return res.has(stepKey(step, "started")) }

// StepStartedLast is when the step last started, ok false when it has
// not: a step started again is read from its last start.
func (res Result) StepStartedLast(step string) (at string, ok bool) {
	for _, l := range res {
		if t, cut := strings.CutPrefix(l, stepKey(step, "started").word+" "); cut {
			at, ok = t, true
		}
	}
	return at, ok
}

// StepDeadline is the deadline the step last started with, ok false for
// a step launched attached, before the line.
func (res Result) StepDeadline(step string) (time.Time, bool) {
	var at string
	for _, l := range res {
		if t, ok := strings.CutPrefix(l, stepKey(step, "deadline").word+" "); ok {
			at = t
		}
	}
	t, err := time.Parse(time.RFC3339, at)
	return t, err == nil
}

// StepExited is the status the step exited with, ok false when it has
// not exited.
func (res Result) StepExited(step string) (code string, ok bool) {
	v, ok := res.value(stepKey(step, "exited"))
	code, _, _ = strings.Cut(v, " ")
	return code, ok
}

// StepTimedOut: the step timed out.
func (res Result) StepTimedOut(step string) bool { return res.has(stepKey(step, "timeout")) }

// DepsFailed is the exit status of the run's dependency step when it
// exited other than 0, else "".
func (res Result) DepsFailed() string {
	if code, ok := res.StepExited("deps"); ok && code != "0" && code != "" {
		return code
	}
	return ""
}

// ServicesRefused is the reason the check's test services file was not
// run, "" when it was not refused.
func (res Result) ServicesRefused() string { return res.get(servicesKey("check", "refused")) }

// ServicesUp: the step's test services were started more often than
// taken down (section 7.6, step 4).
func (res Result) ServicesUp(step string) bool {
	up, down := 0, 0
	for _, l := range res {
		switch {
		case strings.HasPrefix(l, servicesKey(step, "up").word+" "):
			up++
		case l == servicesKey(step, "down").word:
			down++
		}
	}
	return up > down
}

// Artifact is what the result records of the artifact name (section
// 7.6, The screenshots): its URL when attached, "-" when the forge
// refused it, "" when it records neither.
func (res Result) Artifact(name string) string {
	for _, l := range res {
		if u := artifactLine(l, name); u != "" {
			return u
		}
	}
	return ""
}

// RecordedArtifacts is each artifact the result records attached or
// refused, in its order: its name and its URL, "-" when refused.
func (res Result) RecordedArtifacts() (names, urls []string) {
	for _, l := range res {
		rest, ok := strings.CutPrefix(l, keyArtifact.word+" ")
		name, _, _ := strings.Cut(rest, " ")
		if !ok {
			continue
		}
		if u := artifactLine(l, name); u != "" {
			names, urls = append(names, name), append(urls, u)
		}
	}
	return names, urls
}

// artifactLine is what a result line records of the artifact name: its
// URL when attached, "-" when the forge refused it, "" for any other line.
func artifactLine(line, name string) string {
	if k := artifactKey(name, "attached"); strings.HasPrefix(line, k.word+" ") {
		return k.rest(line)
	}
	if k := artifactKey(name, "not attached"); strings.HasPrefix(line, k.word+": ") {
		return "-"
	}
	return ""
}

// Attached is the URL the text's whole file was attached at, or, known
// with no URL, the forge's refusal of it (section 7.5, The posting
// rule); known false when the result records neither.
func (res Result) Attached(file string) (url string, known bool) {
	for _, l := range res {
		if u, ok := strings.CutPrefix(l, keyAttached.word+" "+file+" "); ok {
			url, known = u, true
		}
		known = known || strings.HasPrefix(l, notAttachedKey(file).word+": ")
	}
	return url, known
}

// Flagged: the run's collection flagged the issue with flag.
func (res Result) Flagged(flag string) bool { return res.Done(keyFlagged.line(flag)) }

// Result is the run's result; none when it has no result yet.
func (r Run) Result(fs ops.FS) (Result, error) {
	b, err := fs.ReadFile(filepath.Join(r.Dir, "result"))
	if errors.Is(err, iofs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, r.unusable("result", err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n"), nil
}

// Append adds lines to the run's result.
func (r Run) Append(fs ops.FS, lines ...entry) error {
	appending.Lock() // a warning's line is appended from its wait's goroutine (section 7.10, rule 5)
	defer appending.Unlock()
	old, err := fs.ReadFile(filepath.Join(r.Dir, "result"))
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return err
	}
	// One line each, whatever a line quotes (a member's path may hold a
	// newline): the file is read line by line.
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(oneLine.Replace(string(l)) + "\n")
	}
	return fs.WriteFile(filepath.Join(r.Dir, "result"), append(old, b.String()...), 0o644)
}

// appending serializes Append's read and write of a result.
var appending sync.Mutex

var oneLine = strings.NewReplacer("\r", `\r`, "\n", `\n`)
