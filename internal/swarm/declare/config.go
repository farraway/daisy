// Package declare is `swarm.json` (docs/swarm.md section 3): its
// types, the strict parse, the layout `swarm init` writes, validation with
// errors naming their field, the wizard that asks for it, and the default
// persona prompts (section 4).
package declare

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	iofs "io/fs"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"daisy/internal/ops"
)

// RepoNames is the declared repositories' names, in order.
func (c Config) RepoNames() []string {
	var names []string
	for _, r := range c.Repos {
		names = append(names, r.Name)
	}
	return names
}

// DeclaredRoles is the personas c declares: the five, and the QA
// with its trigger.
func (c Config) DeclaredRoles() []Role {
	if c.QA != nil {
		return AllRoles
	}
	return Roles
}

// MaintainerTokenEnv is the variable holding the maintainer's own token,
// which only the maintainer's verbs read (section 8, rule 5; section 11).
const MaintainerTokenEnv = "DAISY_MAINTAINER_TOKEN"

// Config is swarm.json. Its field order is section 3's, which is the
// order Format writes; a field without omitempty is required.
type Config struct {
	Forge       Forge            `json:"forge"`
	Repos       []Repo           `json:"repos"`
	Base        string           `json:"base"`
	MaxMembers  int              `json:"max_members"`
	MaxRounds   int              `json:"max_rounds"`
	Timeout     string           `json:"timeout"`
	Interval    string           `json:"interval"`
	Owner       Owner            `json:"owner"`
	QA          *QA              `json:"qa,omitempty"`
	Resources   []Resource       `json:"resources"`
	References  []Reference      `json:"references,omitempty"`
	Notes       bool             `json:"notes,omitempty"`
	Trusted     []string         `json:"trusted"`
	Notify      []string         `json:"notify,omitempty"`
	Gates       Gates            `json:"gates"`
	Budget      *Budget          `json:"budget,omitempty"`
	Keys        map[string]Key   `json:"keys"`
	Personas    map[Role]Persona `json:"personas"`
	PromptParts []PromptPart     `json:"prompt_parts,omitempty"`
}

// Secret is one of the swarm's variables (section 3, Secret values):
// its name and what it holds, as a refusal names it; Slot when it is a
// variable a keys provider on slots reads its credential from, refused
// as any secret's but holding no value of the swarm's.
type Secret struct {
	Name, Of string
	Slot     bool
}

// Secrets are the swarm's variables: forge.token_env's, each keys env's
// and, for a keys provider on slots, each variable its CLI reads its
// credential from (provider.Providers' Env), in the
// providers' name order, then DAISY_MAINTAINER_TOKEN, each once, the
// first naming it kept. repos[].env and a test services file's
// x-daisy-env refuse each (OverSecret).
func (c Config) Secrets() []Secret {
	out := []Secret{{c.Forge.TokenEnv, "the swarm's token forge.token_env", false}}
	add := func(name, of string, slot bool) {
		if !slices.ContainsFunc(out, func(s Secret) bool { return s.Name == name }) {
			out = append(out, Secret{name, of, slot})
		}
	}
	for _, p := range slices.Sorted(maps.Keys(c.Keys)) {
		if e := c.Keys[p].Env; e != nil {
			add(*e, "the credential keys."+p+".env", false)
		}
		if c.Keys[p].Slots != nil {
			for _, v := range providers[p].Env {
				add(v, p+"'s CLI's credential (keys."+p+".slots)", true)
			}
		}
	}
	add(MaintainerTokenEnv, "the maintainer's token", false)
	return out
}

// ValueNames are the names of the Secrets whose values the swarm holds,
// in their order: `<state>/env`'s lines and check-secrets' rows.
func (c Config) ValueNames() []string {
	var names []string
	for _, s := range c.Secrets() {
		if !s.Slot {
			names = append(names, s.Name)
		}
	}
	return names
}

// SecretNames are Secrets' names, in their order.
func (c Config) SecretNames() []string {
	var names []string
	for _, s := range c.Secrets() {
		names = append(names, s.Name)
	}
	return names
}

// SwarmLogin is the swarm's own login as swarm.json names it: trusted's
// last, which `init` writes after the maintainer's logins (section 3); ""
// when trusted is empty, which validation refuses.
func (c Config) SwarmLogin() string {
	if len(c.Trusted) == 0 {
		return ""
	}
	return c.Trusted[len(c.Trusted)-1]
}

type Forge struct {
	Kind        string  `json:"kind"`
	API         string  `json:"api"`
	Repo        string  `json:"repo"`
	TokenEnv    string  `json:"token_env"`
	CommitEmail string  `json:"commit_email"`
	Board       *string `json:"board,omitempty"`
}

// Repo is one declared repository: the forge repository <owner>/<Name>,
// declared by Repo, `<owner>/<name>`, with an optional SSHCommand, an
// optional WorkerCheck, the argv the worker's Task names in place of
// Check, nil when absent (decision 199), an optional dependency step
// run before its check, an optional test
// services file (ServicesPath), protected by default (decision 166),
// optional Env, the variables of its check
// environment (EnvLines), an optional Dockerfile, the path of the file
// that builds Image, protected by default (decision 162), and optional
// Rulings, nil when absent, so that an explicit [] is kept (section 3).
type Repo struct {
	Name        string            `json:"name"`
	Repo        string            `json:"repo,omitempty"`
	SSHCommand  *string           `json:"ssh_command,omitempty"`
	Check       []string          `json:"check"`
	WorkerCheck []string          `json:"worker_check,omitempty"`
	Deps        *Deps             `json:"deps,omitempty"`
	Services    *string           `json:"services,omitempty"`
	Env         map[string]string `json:"env,omitempty"`
	Image       string            `json:"image"`
	Dockerfile  *string           `json:"dockerfile,omitempty"`
	Protected   []string          `json:"protected"`
	Rulings     *[]string         `json:"rulings,omitempty"`
}

// OwnCheck is the argv the worker runs before it finishes, which its
// Task names (section 7.4): WorkerCheck when declared, else Check
// (decision 199). Daisy's own checks run Check alone.
func (r Repo) OwnCheck() []string {
	if len(r.WorkerCheck) > 0 {
		return r.WorkerCheck
	}
	return r.Check
}

// EnvLines is the repository's env as `<name>=<value>` lines in name
// order, one --env each, given before deps.env's and x-daisy-env's
// (sections 7.2 and 7.9); nil when env names none.
func (r Repo) EnvLines() []string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(r.Env)) {
		out = append(out, k+"="+r.Env[k])
	}
	return out
}

// adrDir is the rulings a repository has without a rulings field, when
// its protected list names it (section 3, repos[].rulings).
const adrDir = "docs/adr/"

// RulingPaths is the repository's rulings, path patterns as protected's
// (section 3): its rulings field when present, [] included; absent,
// docs/adr/ when protected names it, else none.
func (r Repo) RulingPaths() []string {
	if r.Rulings != nil {
		return *r.Rulings
	}
	if slices.Contains(r.Protected, adrDir) {
		return []string{adrDir}
	}
	return nil
}

// Deps is a repository's dependency step (section 3, repos[].deps): Run,
// the argv run before each check with the network, writing the swarm's
// cache for the repository mounted at DepsMount; Env, the variables given
// to it and to the check, which reads that cache offline.
type Deps struct {
	Run []string          `json:"run"`
	Env map[string]string `json:"env,omitempty"`
}

// DepsMount is where the dependency step and the check find the cache
// (section 7.2).
const DepsMount = "/deps"

// Reference is an outside repository read at a fixed point, as a
// resource is (section 3, references): its name, its git URL, its pin (a
// full commit or a tag) and the paths mounted from it. A swarm
// repository's clone alone declares it.
type Reference struct {
	Name  string     `json:"name"`
	URL   string     `json:"url"`
	Pin   string     `json:"pin"`
	Paths []Resource `json:"paths"`
}

// Resource is one path the runs read (section 3): a resources entry or
// a reference's path, written as the path alone or as
// {"path": <path>, "note": <one line>}; the note is listed beside the
// path in every run's system.md (section 7.3).
type Resource struct {
	Path string `json:"path"`
	Note string `json:"note,omitempty"`
}

// Paths is each path as a resource without a note.
func Paths(paths ...string) []Resource {
	out := []Resource{}
	for _, p := range paths {
		out = append(out, Resource{Path: p})
	}
	return out
}

// MarshalJSON writes a resource without a note as its path alone, the
// form section 3's example has.
func (r Resource) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	var err error
	if r.Note == "" {
		err = enc.Encode(r.Path)
	} else {
		type object Resource // without this method
		err = enc.Encode(object(r))
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), err
}

type Owner struct {
	MaxOpenProposals int `json:"max_open_proposals"`
}

// QA is the QA trigger (section 3, qa): the number
// of merges on the product's base since its last exploration, a tag
// pattern, or both, each nil when absent.
type QA struct {
	Merges *int    `json:"merges,omitempty"`
	Tag    *string `json:"tag,omitempty"`
}

type Gates struct {
	Triage bool `json:"triage"`
	Plan   bool `json:"plan"`
	Merge  bool `json:"merge"`
}

type Budget struct {
	PerDay float64 `json:"per_day"`
	Total  float64 `json:"total"`
}

// Key is a provider's credential: exactly one of an env variable's name
// and a count of login slots (section 8), and the token budget each
// credential of it is paced to (section 7.10, rule 4).
type Key struct {
	Env    *string `json:"env,omitempty"`
	Slots  *int    `json:"slots,omitempty"`
	Tokens *Tokens `json:"tokens,omitempty"`
}

// Tokens is a credential's token budget, the tokens of its runs started
// in the 24 hours and the 7 days before a launch (section 3,
// keys.<provider>.tokens); one or both.
type Tokens struct {
	PerDay  *int `json:"per_day,omitempty"`
	PerWeek *int `json:"per_week,omitempty"`
}

// Persona is one role's provider, model and effort, the slots of its
// provider it may take
// (section 7.10, rule 3), the entries tried after it in order when
// its model is unavailable (rule 1), and the entries that take its place
// on an issue carrying their label (personas.<role>.by_label).
type Persona struct {
	Provider string    `json:"provider"`
	Model    string    `json:"model"`
	Effort   string    `json:"effort"`
	Slots    []int     `json:"slots,omitempty"`
	Fallback []Entry   `json:"fallback,omitempty"`
	ByLabel  []ByLabel `json:"by_label,omitempty"`
}

// ByLabel is a model chosen by an issue's label (section 3,
// personas.<role>.by_label): the label, then an entry's fields.
type ByLabel struct {
	Label    string `json:"label"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Effort   string `json:"effort"`
	Slots    []int  `json:"slots,omitempty"`
}

// Entry is b's entry, its label dropped.
func (b ByLabel) Entry() Entry { return Entry{b.Provider, b.Model, b.Effort, b.Slots} }

// Entry is a model a role may run on: the persona's own, or one of its
// fallback entries, each a persona's three fields and its slots (section
// 3, personas.<role>.fallback and personas.<role>.slots).
type Entry struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Effort   string `json:"effort"`
	Slots    []int  `json:"slots,omitempty"`
}

// CoAuthor is the Co-Authored-By trailer value of the commits a run on
// provider's model makes (section 7.6, The trailer): the model and the
// provider's no-reply address, `<model> <noreply@anthropic.com>`,
// `<model> <noreply@openai.com>` or `<model> <noreply@x.ai>`. It is
// derived, never declared: every commit names the model that made it.
func CoAuthor(provider, model string) string {
	return model + " <" + providers[provider].Email + ">"
}

// Is: e names the provider, model and effort of o, the three a run's
// persona line records.
func (e Entry) Is(o Entry) bool {
	return e.Provider == o.Provider && e.Model == o.Model && e.Effort == o.Effort
}

// Entries is the persona's own entry, then its fallback's, in the order
// a launch tries them (section 7.10, The fallback).
func (p Persona) Entries() []Entry {
	return append([]Entry{{p.Provider, p.Model, p.Effort, p.Slots}}, p.Fallback...)
}

// Override is the by_label entry an issue carrying labels runs on, the
// first whose label it carries; ok false when none is (a run with no
// issue passes no label).
func (p Persona) Override(labels []string) (ByLabel, bool) {
	for _, b := range p.ByLabel {
		if slices.Contains(labels, b.Label) {
			return b, true
		}
	}
	return ByLabel{}, false
}

// Chain is the entries a run on an issue carrying labels tries, in
// order (section 7.10, The fallback): the by_label entry they choose
// (Override) in the persona's place at the head, then the persona and
// its fallback but an entry that Is it; Entries when none is chosen.
func (p Persona) Chain(labels []string) []Entry {
	b, ok := p.Override(labels)
	if !ok {
		return p.Entries()
	}
	head := b.Entry()
	return append([]Entry{head}, slices.DeleteFunc(p.Entries(), head.Is)...)
}

// All is every entry a run of the role may have launched on: Entries,
// then each by_label entry's.
func (p Persona) All() []Entry {
	all := p.Entries()
	for _, b := range p.ByLabel {
		all = append(all, b.Entry())
	}
	return all
}

// PromptPart is a prompt_parts entry (section 3): a file in the swarm
// repository's clone, by convention under prompts/parts/, added after
// prompts/<role>.md, as its own section, to the system.md of every run
// of each role it names (section 7.3).
type PromptPart struct {
	Path  string `json:"path"`
	Roles []Role `json:"roles"`
}

// Error is a swarm.json problem: the dotted path of the field and what is
// wrong with it. Its text is the message after `Error: `.
type Error struct{ Field, Problem string }

func (e *Error) Error() string {
	if e.Field == "" {
		return "swarm.json: " + e.Problem
	}
	return "swarm.json: " + e.Field + ": " + e.Problem
}

func fieldErr(field, format string, args ...any) *Error {
	return &Error{field, fmt.Sprintf(format, args...)}
}

// File is swarm.json's path in dir, the swarm repository's clone (Place.Root).
func File(dir string) string { return filepath.Join(dir, "swarm.json") }

// Load reads and parses dir's swarm.json (dir a Place.Root); found is
// false when there is none, err then saying to run init.
func Load(fs ops.FS, dir string) (c Config, found bool, err error) {
	return load(fs, dir, nil)
}

// LoadDropping is Load for `swarm init`, which rewrites the file: a
// retired field is dropped, the rest read as Load reads it; dropped
// counts the objects each retired field was dropped from, by its name.
func LoadDropping(fs ops.FS, dir string) (c Config, dropped map[string]int, found bool, err error) {
	dropped = map[string]int{}
	c, found, err = load(fs, dir, dropped)
	return c, dropped, found, err
}

// load is Load, a retired field dropped and counted in drop when drop is
// not nil.
func load(fs ops.FS, dir string, drop map[string]int) (c Config, found bool, err error) {
	b, err := fs.ReadFile(File(dir))
	if errors.Is(err, iofs.ErrNotExist) {
		return Config{}, false, &Error{"", fmt.Sprintf("not found at %s; run 'daisy swarm init'", File(dir))}
	}
	if err != nil {
		return Config{}, true, &Error{"", err.Error()}
	}
	c, err = parse(b, drop)
	return c, true, err
}

// retired is each field swarm.json held once and holds no longer, with
// what the error naming it says and what `swarm init`'s line dropping it
// says after its count. Parse refuses one; `swarm init` drops it.
var retired = map[string]struct{ Refused, Dropped string }{
	"co_author": {
		Refused: "no longer declared: the Co-Authored-By trailer is the launched model's; run 'daisy swarm init' to drop it, keeping the rest",
		Dropped: "the co-author trailer is now the model's",
	},
}

// DroppedLine is `swarm init`'s line for retired field name dropped from n
// objects: `✓ Dropped <name> from <n> entries: <why>` (1 entry).
func DroppedLine(name string, n int) string {
	entries := "entries"
	if n == 1 {
		entries = "entry"
	}
	return fmt.Sprintf("✓ Dropped %s from %d %s: %s", name, n, entries, retired[name].Dropped)
}

// Parse decodes data strictly: an unknown field, a retired field, a
// required field absent and a value of the wrong type are each an *Error
// naming the field.
func Parse(data []byte) (Config, error) { return parse(data, nil) }

// parse is Parse, a retired field dropped and counted in drop when drop
// is not nil.
func parse(data []byte, drop map[string]int) (Config, error) {
	// Syntax only: a value json.Unmarshal into any cannot hold (1e400)
	// is the field's to report, by decode, with its name.
	var probe any
	if err := json.Unmarshal(data, &probe); err != nil && !json.Valid(data) {
		var syn *json.SyntaxError
		if errors.As(err, &syn) {
			return Config{}, &Error{"", fmt.Sprintf("%s at byte %d", syn.Error(), syn.Offset)}
		}
		return Config{}, &Error{"", strings.TrimPrefix(err.Error(), "json: ")}
	}
	var c Config
	if err := decode("", data, reflect.ValueOf(&c).Elem(), drop); err != nil {
		return Config{}, err
	}
	return c, nil
}

// decode fills v from raw, naming path in any error. A JSON null is
// absent for an optional (pointer) field and the wrong type for any other:
// encoding/json would leave the zero value, a gate silently off. A
// retired field is refused, or skipped and counted when drop is not nil.
func decode(path string, raw json.RawMessage, v reflect.Value, drop map[string]int) error {
	// A resource is its path alone, or an object (section 3).
	if v.Type() == reflect.TypeFor[Resource]() {
		switch bytes.TrimSpace(raw)[0] {
		case '"':
			return decode(path, raw, v.FieldByName("Path"), drop)
		case '{':
		default:
			return fieldErr(path, "not a string or an object")
		}
	}
	if v.Kind() != reflect.Pointer && string(bytes.TrimSpace(raw)) == "null" {
		return fieldErr(path, "null is not %s", kindName(v.Kind()))
	}
	switch v.Kind() {
	case reflect.Pointer:
		if string(bytes.TrimSpace(raw)) == "null" {
			return nil
		}
		v.Set(reflect.New(v.Type().Elem()))
		return decode(path, raw, v.Elem(), drop)
	case reflect.Struct:
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) != nil || obj == nil {
			return fieldErr(path, "not an object")
		}
		t := v.Type()
		var names []string
		for i := range t.NumField() {
			names = append(names, jsonName(t.Field(i)))
		}
		var unknown []string
		for k := range obj {
			if slices.Contains(names, k) {
				continue
			}
			if _, gone := retired[k]; gone && drop != nil {
				drop[k]++
				continue
			}
			unknown = append(unknown, k)
		}
		if len(unknown) > 0 {
			slices.Sort(unknown)
			if r, gone := retired[unknown[0]]; gone {
				return fieldErr(join(path, unknown[0]), "%s", r.Refused)
			}
			return fieldErr(join(path, unknown[0]), "unknown field")
		}
		for i := range t.NumField() {
			f := t.Field(i)
			r, ok := obj[names[i]]
			if !ok {
				if strings.Contains(f.Tag.Get("json"), "omitempty") {
					continue
				}
				return fieldErr(join(path, names[i]), "missing")
			}
			if err := decode(join(path, names[i]), r, v.Field(i), drop); err != nil {
				return err
			}
		}
		return nil
	case reflect.Slice:
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return fieldErr(path, "not an array")
		}
		s := reflect.MakeSlice(v.Type(), len(items), len(items))
		for i, r := range items {
			if err := decode(fmt.Sprintf("%s[%d]", path, i), r, s.Index(i), drop); err != nil {
				return err
			}
		}
		v.Set(s)
		return nil
	case reflect.Map:
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) != nil || obj == nil {
			return fieldErr(path, "not an object")
		}
		m := reflect.MakeMapWithSize(v.Type(), len(obj))
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			e := reflect.New(v.Type().Elem()).Elem()
			if err := decode(join(path, k), obj[k], e, drop); err != nil {
				return err
			}
			m.SetMapIndex(reflect.ValueOf(k).Convert(v.Type().Key()), e) // a key of a string type, Role
		}
		v.Set(m)
		return nil
	}
	if err := json.Unmarshal(raw, v.Addr().Interface()); err != nil {
		return fieldErr(path, "%s", strings.TrimPrefix(err.Error(), "json: "))
	}
	return nil
}

// kindName is a value kind as section 3 names it.
func kindName(k reflect.Kind) string {
	switch k {
	case reflect.Bool:
		return "a boolean"
	case reflect.Slice:
		return "an array"
	case reflect.Struct, reflect.Map:
		return "an object"
	case reflect.String:
		return "a string"
	}
	return "a number"
}

func jsonName(f reflect.StructField) string {
	name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	return name
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// Format is c as `swarm init` writes it (section 3): two-space indented,
// fields in section 3's order, `forge`, `repos` and `personas` expanded
// with each repository and each persona on one line (the personas'
// fields aligned, a fallback after effort on the persona's line), the
// other objects and arrays on one line each, and a trailing newline.
func Format(c Config) []byte {
	var b strings.Builder
	b.WriteString("{\n  \"forge\": {\n")
	forge := []string{
		`"kind": ` + inline(c.Forge.Kind),
		`"api": ` + inline(c.Forge.API),
		`"repo": ` + inline(c.Forge.Repo),
		`"token_env": ` + inline(c.Forge.TokenEnv),
		`"commit_email": ` + inline(c.Forge.CommitEmail),
	}
	if c.Forge.Board != nil {
		forge = append(forge, `"board": `+inline(*c.Forge.Board))
	}
	b.WriteString("    " + strings.Join(forge, ",\n    ") + "\n  },\n  \"repos\": [\n")
	var repos []string
	for _, r := range c.Repos {
		r.Check, r.Protected = nonNil(r.Check), nonNil(r.Protected)
		repos = append(repos, inline(r))
	}
	b.WriteString("    " + strings.Join(repos, ",\n    ") + "\n  ],\n")
	top := []string{
		`"base": ` + inline(c.Base),
		`"max_members": ` + inline(c.MaxMembers),
		`"max_rounds": ` + inline(c.MaxRounds),
		`"timeout": ` + inline(c.Timeout),
		`"interval": ` + inline(c.Interval),
		`"owner": ` + inline(c.Owner),
	}
	if c.QA != nil {
		top = append(top, `"qa": `+inline(*c.QA))
	}
	top = append(top, `"resources": `+inline(nonNil(c.Resources)))
	if len(c.References) > 0 {
		var refs []string
		for _, r := range c.References {
			r.Paths = nonNil(r.Paths)
			refs = append(refs, inline(r))
		}
		top = append(top, "\"references\": [\n    "+strings.Join(refs, ",\n    ")+"\n  ]")
	}
	if c.Notes {
		top = append(top, `"notes": true`)
	}
	top = append(top, `"trusted": `+inline(nonNil(c.Trusted)))
	if len(c.Notify) > 0 {
		top = append(top, `"notify": `+inline(c.Notify))
	}
	top = append(top, `"gates": `+inline(c.Gates))
	if c.Budget != nil {
		top = append(top, `"budget": `+inline(*c.Budget))
	}
	top = append(top, `"keys": `+inline(c.Keys))
	for _, line := range top {
		b.WriteString("  " + line + ",\n")
	}
	b.WriteString("  \"personas\": {\n")
	b.WriteString(personaLines(c.Personas))
	b.WriteString("  }")
	if len(c.PromptParts) > 0 {
		var parts []string
		for _, p := range c.PromptParts {
			p.Roles = nonNil(p.Roles)
			parts = append(parts, inline(p))
		}
		b.WriteString(",\n  \"prompt_parts\": [\n    " + strings.Join(parts, ",\n    ") + "\n  ]")
	}
	b.WriteString("\n}\n")
	return []byte(b.String())
}

// personaLines is one line per role, its key and each field padded so the
// next field starts in the same column on every line.
func personaLines(personas map[Role]Persona) string {
	var roles []Role
	for _, r := range AllRoles {
		if _, ok := personas[r]; ok {
			roles = append(roles, r)
		}
	}
	cells := make([][]string, len(roles))
	width := make([]int, 4)
	for i, r := range roles {
		p := personas[r]
		cells[i] = []string{inline(string(r)) + ":", `"provider": ` + inline(p.Provider) + ",", `"model": ` + inline(p.Model) + ",", `"effort": ` + inline(p.Effort)}
		if len(p.Slots) > 0 {
			cells[i][3] += `, "slots": ` + inline(p.Slots)
		}
		if len(p.Fallback) > 0 {
			cells[i][3] += `, "fallback": ` + inline(p.Fallback)
		}
		if len(p.ByLabel) > 0 {
			cells[i][3] += `, "by_label": ` + inline(p.ByLabel)
		}
		for j, c := range cells[i] {
			width[j] = max(width[j], len([]rune(c)))
		}
	}
	var b strings.Builder
	for i, row := range cells {
		b.WriteString("    ")
		for j, c := range row {
			switch j {
			case 0:
				b.WriteString(pad(c, width[0]) + " {")
			case len(row) - 1:
				b.WriteString(c + "}")
			default:
				b.WriteString(pad(c, width[j]) + " ")
			}
		}
		if i < len(cells)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	return b.String()
}

func pad(s string, w int) string { return s + strings.Repeat(" ", w-len([]rune(s))) }

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// inline is v as one line of JSON with a space after each `:` and `,`
// outside strings, HTML characters unescaped.
func inline(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic(err) // every value Format passes is plain data
	}
	compact := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	var b strings.Builder
	inString, escaped := false, false
	for _, c := range compact {
		b.WriteByte(c)
		switch {
		case escaped:
			escaped = false
		case inString && c == '\\':
			escaped = true
		case c == '"':
			inString = !inString
		case !inString && (c == ':' || c == ','):
			b.WriteByte(' ')
		}
	}
	return b.String()
}
