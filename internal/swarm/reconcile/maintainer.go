package reconcile

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
)

// The maintainer's verbs (docs/swarm.md section 11): triage, accept,
// class, approve, merge, unblock, block, pause and resume on an issue,
// replan, amend and close, each run by the terminal (`daisy swarm <verb>
// <n>`) and by a comment command (section 6, The comment commands), and
// intervene. Each returns what it printed, its refusal beside it: the
// terminal prints the one and the other, a comment's answer quotes them.

// Opener opens the forge f declares, its declared repositories names,
// under token; tests pass one returning a forge.Fake.
type Opener func(o ops.Ops, f declare.Forge, names []string, token string) (forge.Adapter, error)

// Maintainer is where the maintainer's verbs run: the swarm found at
// Place, whose swarm.json each verb reads and validates anew; $DAISY_ROOT,
// $DAISY_CONFIG and $DAISY_LOCAL; the forge Open opens under the
// maintainer's token; and Err, the warnings' stream.
type Maintainer struct {
	O                   ops.Ops
	Place               declare.Place
	Root, Config, Local string
	Open                Opener
	Err                 io.Writer
}

// UsageError is a verb's words refused as usage: the terminal prints the
// verb's usage with it, a comment's answer opens it `Error: swarm: `.
type UsageError string

func (u UsageError) Error() string { return string(u) }

// Words is a verb's words as given: Args, <n> and the words after it,
// and Leading, the value flags read before <n>, in order (the cli's; a
// comment gives none).
type Words struct {
	Args    []string
	Leading []FlagValue
}

// FlagValue is a value flag as given: `--cause environment`.
type FlagValue struct{ Flag, Value string }

// value is the value of the last of Leading named flag, and whether one
// was given.
func (w Words) value(flag string) (string, bool) {
	v, ok := "", false
	for _, f := range w.Leading {
		if f.Flag == flag {
			v, ok = f.Value, true
		}
	}
	return v, ok
}

// MaintainerVerb is one of the maintainer's verbs on an issue: its name,
// its words after `<n> [--type <type>]` as its usage writes them (each
// also takes --type <type>, Typed), the value flags it reads after <n>
// (--type aside), whether it takes k words after <n> (--type and its
// word aside, a flag of its own read leading counted with its value),
// and the verb, reading its words.
type MaintainerVerb struct {
	Name, Args string
	Flags      []string
	Takes      func(k int) bool
	do         func(m Maintainer, w Words) (string, error)
}

// Do runs v on w, its --type read by no one (Typed reads it).
func (v MaintainerVerb) Do(m Maintainer, w Words) (string, error) { return v.do(m, w) }

func none(k int) bool { return k == 0 }

// MaintainerVerbs is the maintainer's verbs on an issue, in section 11's
// order: the terminal's, and the comment commands, each run on the issue
// the comment is on, or whose pull request it is on, so no command takes
// <n>; pause and resume hold that issue alone, never the whole swarm,
// whose <state>/paused is the host's. prompt build writes the clone, so
// no comment runs it. The cli's table holds the terminal's usage of each
// (internal/cli's TestMaintainerVerbsAreTheTables holds the two alike).
var MaintainerVerbs = []MaintainerVerb{
	{"triage", "", nil, none, onIssue(Maintainer.Triage)},
	{"accept", "", nil, none, onIssue(Maintainer.Accept)},
	{"class", " routine|architecture", nil, func(k int) bool { return k == 1 }, func(m Maintainer, w Words) (string, error) {
		n, err := issueArg(w)
		if err != nil {
			return "", err
		}
		return m.Class(n, w.Args[1])
	}},
	{"approve", "", nil, none, onIssue(Maintainer.Approve)},
	{"merge", "", nil, none, onIssue(Maintainer.Merge)},
	{"unblock", " [--cause <word>] [--start base] <comment...>", []string{causeFlag, startFlag}, func(k int) bool { return k > 0 }, func(m Maintainer, w Words) (string, error) {
		n, err := issueArg(w)
		if err != nil {
			return "", err
		}
		word, given, args, err := valueFlags(w, causeFlag, startFlag)
		if err != nil {
			return "", err
		}
		if given[startFlag] && word[startFlag] != "base" {
			return "", UsageError(fmt.Sprintf("%s, not %q", takesFlag(startFlag), word[startFlag]))
		}
		return m.Unblock(n, word[causeFlag], given[startFlag], strings.Join(args[1:], " "))
	}},
	{"block", " --by <m>", []string{byFlag}, func(k int) bool { return k == 2 }, func(m Maintainer, w Words) (string, error) {
		n, err := issueArg(w)
		if err != nil {
			return "", err
		}
		// --by after <n>, as the usage writes it, or leading, as the cli
		// reads a value flag.
		by, given := w.value(byFlag)
		switch {
		case given && len(w.Args) == 1:
		case !given && len(w.Args) == 3 && w.Args[1] == byFlag:
			by = w.Args[2]
		default:
			return "", UsageError("swarm block takes <n> --by <m>")
		}
		b, err := ParseIssue(by)
		if err != nil {
			return "", err
		}
		return m.Block(n, b)
	}},
	{"pause", "", nil, none, onIssue(Maintainer.Pause)},
	{"resume", "", nil, none, onIssue(Maintainer.Resume)},
	{"replan", " [direction...]", nil, func(int) bool { return true }, withText(Maintainer.Replan)},
	{"amend", " [--cause <word>] <text...>", []string{causeFlag}, func(k int) bool { return k > 0 }, func(m Maintainer, w Words) (string, error) {
		n, err := issueArg(w)
		if err != nil {
			return "", err
		}
		word, _, args, err := valueFlags(w, causeFlag)
		if err != nil {
			return "", err
		}
		return m.Amend(n, word[causeFlag], strings.Join(args[1:], " "))
	}},
	{"close", " [comment...]", nil, func(int) bool { return true }, withText(Maintainer.Close)},
}

// onIssue is a verb taking <n> alone.
func onIssue(verb func(Maintainer, int) (string, error)) func(Maintainer, Words) (string, error) {
	return func(m Maintainer, w Words) (string, error) {
		n, err := issueArg(w)
		if err != nil {
			return "", err
		}
		return verb(m, n)
	}
}

// withText is a verb taking <n> and the words after it as one text.
func withText(verb func(Maintainer, int, string) (string, error)) func(Maintainer, Words) (string, error) {
	return func(m Maintainer, w Words) (string, error) {
		n, err := issueArg(w)
		if err != nil {
			return "", err
		}
		return verb(m, n, strings.Join(w.Args[1:], " "))
	}
}

// Verb is the verb of MaintainerVerbs named name; false when none is.
func Verb(name string) (MaintainerVerb, bool) {
	i := slices.IndexFunc(MaintainerVerbs, func(v MaintainerVerb) bool { return v.Name == name })
	if i < 0 {
		return MaintainerVerb{}, false
	}
	return MaintainerVerbs[i], true
}

// The flags of the maintainer's verbs: --type names the type of the
// intervention a verb makes (section 11, The interventions' record);
// unblock's and amend's --cause the released stop's cause, unblock's
// --start the start of the slice's next worker run; block's --by the
// issue that holds it; intervene's --issue the issue an intervention no
// verb makes was on.
const (
	typeFlag  = "--type"
	causeFlag = "--cause"
	startFlag = "--start"
	byFlag    = "--by"
	issueFlag = "--issue"
)

// Run is the verb of MaintainerVerbs named name on w, with its --type
// (Typed).
func (m Maintainer) Run(name string, w Words) (string, error) {
	v, ok := Verb(name)
	if !ok {
		return "", fmt.Errorf("Error: swarm: %s is no maintainer's verb", name)
	}
	return m.Typed(v, w, func(w Words) (string, error) { return v.do(m, w) })
}

// Typed is verb v run on w by run with its --type <type>: the type read
// leading, as the cli reads a value flag, or among the value flags right
// after <n> (typeAfter; v.Flags the verb's own), checked, the words left
// after <n> checked against what v takes (v.Takes, which counts a
// leading flag of v's own with its value), and the record's CSV checked
// usable, before run runs; once run returns with its writes made, the
// intervention is recorded, on issue <n> or, for the whole swarm's
// pause, resume and restart, which the terminal runs, on none. Without
// --type it is run as it is. run is given w without --type.
func (m Maintainer) Typed(v MaintainerVerb, w Words, run func(Words) (string, error)) (string, error) {
	typ, lead := w.value(typeFlag)
	args := w.Args
	if len(args) > 0 {
		after, given, rest, err := typeAfter(args[1:], v.Flags)
		if err != nil {
			return "", err
		}
		if given && lead {
			return "", UsageError("--type is given twice")
		}
		if given {
			typ, lead = after, true
		}
		args = append([]string{args[0]}, rest...)
		words := len(rest)
		for _, f := range v.Flags {
			if _, ok := w.value(f); ok {
				words += 2 // a flag of the verb's, leading, and its value
			}
		}
		if v.Takes == nil || !v.Takes(words) {
			return "", UsageError(fmt.Sprintf("swarm %s takes <n> [--type <type>]%s", v.Name, v.Args))
		}
	}
	if !lead {
		return run(w)
	}
	if err := checkType(typ); err != nil {
		return "", err
	}
	n := 0
	if len(args) > 0 {
		var err error
		if n, err = ParseIssue(args[0]); err != nil {
			return "", err
		}
	}
	s, err := m.recorder()
	if err != nil {
		return "", err
	}
	untyped := Words{Args: args, Leading: slices.DeleteFunc(slices.Clone(w.Leading), func(f FlagValue) bool { return f.Flag == typeFlag })}
	out, err := run(untyped)
	if err != nil {
		return out, err
	}
	line, err := record(s, intervention{Type: typ, Verb: v.Name, N: n})
	return out + line, err
}

// typeAfter reads --type <type> from the run of value flags that leads
// args (the words after <n>), the verb's own flags passed over with their
// values: the type, whether it was given, and args without it. --type
// with no word after it, or given twice, is usage.
func typeAfter(args, flags []string) (typ string, given bool, rest []string, err error) {
	i := 0
	for i < len(args) && (args[i] == typeFlag || slices.Contains(flags, args[i])) {
		if args[i] != typeFlag {
			rest = append(rest, args[i:min(i+2, len(args))]...)
			i += 2
			continue
		}
		if i+1 == len(args) {
			return "", false, nil, UsageError("--type takes a type, one of " + interventionTypes())
		}
		if given {
			return "", false, nil, UsageError("--type is given twice")
		}
		typ, given = args[i+1], true
		i += 2
	}
	return typ, given, append(rest, args[min(i, len(args)):]...), nil
}

// checkType refuses a type outside the catalogue's, as usage.
func checkType(typ string) error {
	if !isInterventionType(typ) {
		return UsageError(fmt.Sprintf("--type takes one of %s, not %q", interventionTypes(), typ))
	}
	return nil
}

// recorder is the swarm an intervention is recorded in, its record's
// metrics CSV checked usable, before any write.
func (m Maintainer) recorder() (*Swarm, error) {
	cfg, _, err := declare.Load(m.O.FS(), m.Place.Root)
	if err == nil {
		err = declare.ValidateForge(cfg.Forge)
	}
	if err != nil {
		return nil, fmt.Errorf("Error: %v", err)
	}
	s := m.swarmOf(cfg, io.Discard)
	if _, err := s.interventionCSV(); err != nil {
		return nil, fmt.Errorf("Error: swarm: --type: %v; nothing changed", err)
	}
	return s, nil
}

// swarmOf is the swarm of cfg at m's place, for a verb's record and its
// retag, its lines to out.
func (m Maintainer) swarmOf(cfg declare.Config, out io.Writer) *Swarm {
	return &Swarm{O: m.O, Place: m.Place, WS: m.Place.Root, Root: m.Root, Config: m.Config, Local: m.Local, Cfg: cfg, Out: out, Err: m.Err}
}

// record records i in s: the line that says so.
func record(s *Swarm, i intervention) (string, error) {
	run, err := s.recordIntervention(i)
	if err != nil {
		return "", fmt.Errorf("Error: swarm: intervention not recorded: %v", err)
	}
	return fmt.Sprintf("Intervention %s recorded: %s\n", run, i.Type), nil
}

// Intervene is `daisy swarm intervene --type <type> [--issue <n>]
// <note...>`, w its words (all of them its note, its flags leading): the
// record of an intervention no verb makes, a hand edit of swarm.json or
// a hand-published patch, on issue <n> or on none; it writes nothing
// else, and reads no forge, so <n> is not checked there.
func (m Maintainer) Intervene(w Words) (string, error) {
	typ, given := w.value(typeFlag)
	if !given {
		return "", UsageError("swarm intervene takes --type <type>, one of " + interventionTypes())
	}
	if err := checkType(typ); err != nil {
		return "", err
	}
	n := 0 // no issue
	if word, given := w.value(issueFlag); given {
		if len(slices.DeleteFunc(slices.Clone(w.Leading), func(f FlagValue) bool { return f.Flag != issueFlag })) > 1 {
			return "", UsageError("--issue is given twice")
		}
		var err error
		if n, err = ParseIssue(word); err != nil {
			return "", err
		}
	}
	note := strings.Join(strings.Fields(strings.Join(w.Args, " ")), " ")
	if note == "" {
		return "", UsageError("swarm intervene takes a note after --type <type>, saying what you did")
	}
	s, err := m.recorder()
	if err != nil {
		return "", err
	}
	return record(s, intervention{Type: typ, Verb: "intervene", Note: note, N: n})
}

// Comment is a comment command's verb (section 6, The comment commands):
// the verb words name run on issue n as `daisy swarm <verb> <n> <words>`
// runs it, a refusal as usage opened `Error: swarm: ` as the cli would
// print it. What it printed and its refusal name the host's paths as
// they stand: the answer names them as the spec does (Swarm.command).
func (m Maintainer) Comment(n int, words []string) (string, error) {
	out, err := m.comment(n, words)
	if u := UsageError(""); errors.As(err, &u) {
		err = errors.New("Error: swarm: " + err.Error())
	}
	return out, err
}

func (m Maintainer) comment(n int, words []string) (string, error) {
	if len(words) == 0 {
		return "", errors.New("Error: swarm: " + commentRuns())
	}
	v, ok := Verb(words[0])
	if !ok {
		return "", fmt.Errorf("Error: swarm: %s is no comment command; %s", words[0], commentRuns())
	}
	usage := fmt.Errorf("Error: swarm: usage: /swarm %s [--type <type>]%s (on the issue or its pull request)", v.Name, v.Args)
	if _, _, rest, err := typeAfter(words[1:], v.Flags); err != nil || !v.Takes(len(rest)) {
		return "", usage
	}
	return m.Run(v.Name, Words{Args: append([]string{strconv.Itoa(n)}, words[1:]...)})
}

// commentRuns names the comment commands, as an answer lists them.
func commentRuns() string {
	var names []string
	for _, v := range MaintainerVerbs {
		names = append(names, v.Name)
	}
	return "a comment runs " + strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

// issueArg is the verb's <n>, a positive issue number, else usage: checked
// first, before the comment.
func issueArg(w Words) (int, error) { return ParseIssue(w.Args[0]) }

// ParseIssue is word as an issue number, 1 or more, else usage.
func ParseIssue(word string) (int, error) {
	n, err := strconv.Atoi(word)
	if err != nil || n < 1 || strconv.Itoa(n) != word {
		return 0, UsageError("not an issue number: " + word)
	}
	return n, nil
}

// valueFlags is a verb's value flags among flags, each leading as the cli
// reads a value flag or right after <n>, in any order, as the usage
// writes them: each one's word and whether it is given, and the
// arguments without them. A flag given twice, one without its word, and
// a --cause outside the vocabulary (section 7.5, The stop's cause) are
// usage.
func valueFlags(w Words, flags ...string) (word map[string]string, given map[string]bool, args []string, err error) {
	word, given = map[string]string{}, map[string]bool{}
	for _, f := range flags {
		word[f], given[f] = w.value(f)
	}
	args = w.Args
	for len(args) > 1 && slices.Contains(flags, args[1]) {
		f := args[1]
		if given[f] {
			return nil, nil, nil, UsageError(f + " is given twice")
		}
		if len(args) == 2 {
			return nil, nil, nil, UsageError(takesFlag(f))
		}
		word[f], given[f], args = args[2], true, append([]string{args[0]}, args[3:]...)
	}
	if given[causeFlag] && !isCause(word[causeFlag]) {
		return nil, nil, nil, UsageError(fmt.Sprintf("--cause takes one of %s, not %q", causeWords(), word[causeFlag]))
	}
	return word, given, args, nil
}

// takesFlag is the usage for flag f given without its word.
func takesFlag(f string) string {
	if f == startFlag {
		return "--start takes base"
	}
	return "--cause takes a word, one of " + causeWords()
}

// checkComment is a verb's comment, text, "" when it is blank; one that
// opens with the swarm's marker is refused, since none of the
// maintainer's entries carries it, and so is one holding a command line,
// which would make it a command that no member reads (section 6).
func checkComment(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	if _, marked := marked(text); marked {
		return "", fmt.Errorf("Error: swarm: the comment opens with the swarm's marker, which only the swarm's entries carry; nothing posted")
	}
	if isCommand(text) {
		lines := strings.Split(text, "\n")
		line := lines[slices.IndexFunc(lines, isCommand)]
		return "", fmt.Errorf("Error: swarm: the comment holds a command line (%s), which would make it a command that no member reads; nothing posted", strings.TrimSpace(line))
	}
	return text, nil
}

// maintainer is the forge as one of the maintainer's verbs reaches it:
// under the maintainer's token, with the maintainer's login and the
// swarm's, for issue n, the verb's lines to out.
type maintainer struct {
	Maintainer
	out    *strings.Builder
	cfg    declare.Config
	f      forge.Adapter
	login  string // the maintainer's, as the forge reports the token's
	swarm  string // the swarm's, trusted's last
	n      int
	at     forge.Ref
	is     forge.Issue // issue n with its comments, as issue read it
	labels []string    // issue n's, as issue read them and the verb's writes left them
}

// on runs verb as the maintainer on issue n (asMaintainer): what it
// printed, and its refusal.
func (m Maintainer) on(n int, verb func(v *maintainer) error) (string, error) {
	var out strings.Builder
	v, err := m.asMaintainer(n, &out)
	if err == nil {
		err = verb(v)
	}
	return out.String(), err
}

// asMaintainer is every maintainer's verb's start (section 11), its issue
// number read: swarm.json validated, $DAISY_MAINTAINER_TOKEN set and not
// the swarm's token, then its account read and refused when it is the
// swarm's, all before any write. The swarm's token is read only to be
// compared.
func (m Maintainer) asMaintainer(n int, out *strings.Builder) (*maintainer, error) {
	o := m.O
	cfg, _, err := declare.Load(o.FS(), m.Place.Root)
	if err == nil {
		err = declare.Validate(o, m.Place, cfg, 0)
	}
	if err != nil {
		return nil, fmt.Errorf("Error: %v", err)
	}
	const token = declare.MaintainerTokenEnv
	secrets := cfg.Forge.SecretsFile(m.Local)
	vars, err := declare.ReadSecrets(o, secrets, m.Err, token, cfg.Forge.TokenEnv)
	if err != nil {
		return nil, fmt.Errorf("Error: swarm: %w", err)
	}
	if vars[token] == "" {
		return nil, fmt.Errorf("Error: swarm: $%s is not set (in %s or the environment)", token, secrets)
	}
	if vars[token] == vars[cfg.Forge.TokenEnv] {
		return nil, fmt.Errorf("Error: swarm: $%s holds the swarm's token ($%s); the maintainer's verbs act with your own (docs/swarm.md section 8)", token, cfg.Forge.TokenEnv)
	}
	var names []string
	for _, r := range cfg.Repos {
		names = append(names, r.Name)
	}
	f, err := m.Open(o, cfg.Forge, names, vars[token])
	if err != nil {
		return nil, fmt.Errorf("Error: swarm: %v", err)
	}
	acct, err := f.Login()
	if err != nil {
		return nil, fmt.Errorf("Error: swarm: $%s cannot read its own account: %v", token, err)
	}
	swarm := cfg.SwarmLogin()
	if strings.EqualFold(acct.Login, swarm) {
		return nil, fmt.Errorf("Error: swarm: $%s is %s's token, the swarm's account (trusted's last login); the maintainer's verbs act with your own (docs/swarm.md section 8)", token, acct.Login)
	}
	fmt.Fprintf(out, "Maintainer %s on %s\n", acct.Login, cfg.Forge.Repo)
	return &maintainer{Maintainer: m, out: out, cfg: cfg, f: f, login: acct.Login, swarm: swarm, n: n, at: forge.Ref{Repo: repoName(cfg.Forge.Repo), N: n}}, nil
}

// issue is issue n with its comments, open and carrying exactly one stage
// label (lifecycle.IsStage: the flag and the terminals are none), that label
// being want unless want is "".
func (m *maintainer) issue(want string) (forge.Issue, error) {
	is, err := m.f.Issue(m.n)
	if err != nil {
		return is, fmt.Errorf("Error: swarm: %v", err)
	}
	if is.Pull {
		return is, fmt.Errorf("Error: swarm: #%d is a pull request; the verbs take the issue's number; nothing changed", m.n)
	}
	if !is.Open {
		return is, fmt.Errorf("Error: swarm: #%d is closed; nothing changed", m.n)
	}
	var stage []string
	for _, l := range is.Labels {
		if lifecycle.IsStage(l) {
			stage = append(stage, l)
		}
	}
	switch {
	case len(stage) == 0:
		return is, fmt.Errorf("Error: swarm: #%d carries no stage label; nothing changed", m.n)
	case len(stage) > 1:
		return is, fmt.Errorf("Error: swarm: #%d carries %s; remove all but one on the forge first", m.n, strings.Join(stage, " and "))
	case want != "" && stage[0] != want:
		return is, fmt.Errorf("Error: swarm: #%d is %s, not %s; nothing changed", m.n, stage[0], want)
	}
	m.is, m.labels = is, slices.Clone(is.Labels)
	return is, nil
}

// current is issue n's current pull request (section 5): the swarm's with
// the largest slice; ok is false when the issue has none.
func (m *maintainer) current() (pulls []forge.Pull, cur forge.Pull, ok bool, err error) {
	pulls, err = m.f.Pulls(m.n, openers(m.swarm, m.cfg.Trusted))
	if err != nil {
		return nil, cur, false, fmt.Errorf("Error: swarm: %v", err)
	}
	cur, ok = forge.CurrentPull(pulls)
	return pulls, cur, ok, nil
}

// mover is where the verb's moves are written: under the maintainer's
// token, on its own output, no pass's bookkeeping.
func (m *maintainer) mover() mover {
	return mover{Forge: m.f, Out: m.out, Err: m.Err}
}

// relabel is a verb's transition, row t's move from from to to on the
// labels the verb read (AsRead), then the maintainer's flag set as the
// new labels want it (regate).
func (m *maintainer) relabel(t, from, to string) error {
	if _, err := m.mover().move(m.at, move{T: t, From: []string{from}, To: to}); err != nil {
		return fmt.Errorf("Error: swarm: %v", err)
	}
	m.labels = append(slices.DeleteFunc(m.labels, func(l string) bool { return l == from }), to)
	m.regate()
	return nil
}

// regate clears swarm:gated from issue n after a verb's write unless its
// labels now are gated (isGated, the predicate the pass sets the flag by:
// section 5), so the forge and status agree before the next pass, which
// adds the flag, with its note, where it is missing. A removal the forge
// refuses is a warning: the verb's write is made, and the next pass
// clears the flag.
func (m *maintainer) regate() {
	if isGated(m.labels, m.cfg.Gates, ClassOf(m.is, m.swarm, m.cfg.Trusted)) {
		return
	}
	if err := clearFlag(m.f, m.at, m.labels, lifecycle.Gated, m.out); err != nil {
		fmt.Fprintf(m.Err, "⚠ #%d: %s not cleared (%v); the next pass of apply clears it\n", m.n, lifecycle.Gated, err)
	}
}

// flag sets flag on issue n unless it carries it.
func (m *maintainer) flag(flag string) error {
	if err := setFlag(m.f, m.at, m.labels, flag, m.out); err != nil {
		return fmt.Errorf("Error: swarm: %v", err)
	}
	return nil
}

// unflag clears flag from issue n when it carries it.
func (m *maintainer) unflag(flag string) error {
	if err := clearFlag(m.f, m.at, m.labels, flag, m.out); err != nil {
		return fmt.Errorf("Error: swarm: %v", err)
	}
	return nil
}

// say posts text on issue n (sayOn).
func (m *maintainer) say(text string) error { return m.sayOn(m.at, m.is.Comments, text) }

// sayOn posts text as the maintainer on the thread at, whose comments are
// existing, unless its newest comment is the maintainer's with that text:
// a verb run again after a write that followed its comment failed finds
// the comment posted and goes on (section 11). Either way it says which
// thread, the issue's or the pull request's.
func (m *maintainer) sayOn(at forge.Ref, existing []forge.Comment, text string) error {
	on := " on the issue"
	if at != m.at {
		on = fmt.Sprintf(" on pull %s#%d", at.Repo, at.N)
	}
	if last := len(existing) - 1; last >= 0 && existing[last].Body == text && strings.EqualFold(existing[last].Author, m.login) {
		fmt.Fprintf(m.out, "#%d comment already posted%s\n", m.n, on)
		return nil
	}
	if err := m.f.Comment(at, text); err != nil {
		return fmt.Errorf("Error: swarm: %v", err)
	}
	fmt.Fprintf(m.out, "#%d commented%s\n", m.n, on)
	return nil
}

// sayOnPull posts text on pull request p's thread, as sayOn.
func (m *maintainer) sayOnPull(p forge.Pull, text string) error {
	ref := forge.Ref{Repo: p.Repo, N: p.Number}
	existing, err := m.f.PullComments(ref)
	if err != nil {
		return fmt.Errorf("Error: swarm: %v", err)
	}
	return m.sayOn(ref, existing, text)
}

// close closes issue n and retires its labels (mover.Close): stage
// given terminal, row T19's move, each refusal after the close named for
// what it left undone.
func (m *maintainer) close(stage, terminal, how string) error {
	err := m.mover().Close(m.at, "T19", stage, m.labels, terminal, how)
	var left *unretired
	switch {
	case err == nil:
		return nil
	case !errors.As(err, &left):
		return fmt.Errorf("Error: swarm: %v", err)
	case left.Flag == "":
		return fmt.Errorf("Error: swarm: #%d is closed, but not relabelled %s: %v; relabel it on the forge", m.n, terminal, left.Err)
	}
	return fmt.Errorf("Error: swarm: #%d is closed and relabelled %s, but %s is not cleared: %v; remove it on the forge", m.n, terminal, left.Flag, left.Err)
}

// trusted: the maintainer's login is in trusted, so the role rule reads
// its comments (section 6).
func (m *maintainer) trusted() bool {
	return slices.ContainsFunc(m.cfg.Trusted, func(l string) bool { return strings.EqualFold(l, m.login) })
}
