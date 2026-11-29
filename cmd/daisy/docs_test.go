package main_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"daisy/internal/cli"
	"daisy/internal/skill"
)

// docFiles are the documents whose commands and paths must exist: what an
// agent or a reader follows. Paths are relative to the module root, where
// TestMain runs the tests.
func docFiles(t *testing.T) []string {
	t.Helper()
	files := []string{"README.md", "AGENTS.md"}
	for _, g := range []string{"docs/*.md", "docs/swarm/decisions/*.md", "prompts/*.md"} {
		m, err := filepath.Glob(g)
		if err != nil || len(m) == 0 {
			t.Fatalf("glob %s: %v %v", g, m, err)
		}
		files = append(files, m...)
	}
	return files
}

// codeSpan is one piece of code in a document: a backtick span, or a line
// of a fenced block.
type codeSpan struct {
	line                     int
	text, rowPrefix, section string // rowPrefix: the line up to the span; section: the last `## ` heading
	fenced                   bool
}

// listItem is a line that starts a list item.
var listItem = regexp.MustCompile(`^ *([-*+]|\d+\.) `)

var spanRe = regexp.MustCompile("(`+)(.+?)`+")

func codeSpans(t *testing.T, file string) []codeSpan {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var spans []codeSpan
	fence, section := false, ""
	var para []string // the current paragraph's lines; a span may wrap
	start := 0        // its first line's index
	flush := func() {
		text := strings.Join(para, "\n")
		for i := 0; i < len(text); {
			if text[i] != '`' {
				i++
				continue
			}
			n := 1
			for i+n < len(text) && text[i+n] == '`' {
				n++
			}
			// The closing run is the next run of exactly n backticks.
			end := -1
			for j := i + n; j < len(text); {
				if text[j] != '`' {
					j++
					continue
				}
				k := j
				for k < len(text) && text[k] == '`' {
					k++
				}
				if k-j == n {
					end = j
					break
				}
				j = k
			}
			if end < 0 {
				i += n // no closer: literal backticks
				continue
			}
			line := start + strings.Count(text[:i], "\n")
			lineStart := strings.LastIndex(text[:i], "\n") + 1
			code := strings.ReplaceAll(text[i+n:end], "\n", " ")
			spans = append(spans, codeSpan{line + 1, code, text[lineStart:i], section, false})
			i = end + n
		}
		para = nil
	}
	for i, l := range strings.Split(string(b), "\n") {
		if !fence && strings.HasPrefix(l, "## ") {
			section = strings.TrimPrefix(l, "## ")
		}
		if strings.HasPrefix(strings.TrimLeft(l, " "), "```") {
			flush()
			fence = !fence
			continue
		}
		if fence {
			spans = append(spans, codeSpan{i + 1, l, "", section, true})
			continue
		}
		// A blank line, a heading or a table row ends a paragraph; a row
		// is a paragraph of its own.
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "|") {
			flush()
			if strings.HasPrefix(l, "|") {
				para, start = []string{l}, i
				flush()
			}
			continue
		}
		if listItem.MatchString(l) { // a list item starts a paragraph of its own
			flush()
		}
		if len(para) == 0 {
			start = i
		}
		para = append(para, l)
	}
	flush()
	return spans
}

// Every `daisy <command>` (or `bin/daisy <command>`) in the docs is a row of
// the cli table, and every dash word of the phrase is a flag the
// table gives it (`--help`/`-h`, or `--healthcheck` for a command with a
// hook, only alone), so a renamed or removed command
// or flag cannot survive in prose. The removed names a document records on
// purpose are docs/cli.md's history: its Legacy rows and the Legacy column
// of its Renames table.
func TestDocsNameOnlyTableCommands(t *testing.T) {
	rowRe := regexp.MustCompile("^\\| [^|]+ \\| `daisy ([^`]*)`")
	wordRe := regexp.MustCompile(`^[a-z][a-z-]*$`)
	usage := map[string]string{} // command name -> usage line
	first := map[string]bool{}
	for _, l := range strings.Split(cli.Reference(), "\n") {
		m := rowRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		u := strings.ReplaceAll(m[1], `\|`, "|")
		var name []string
		for _, w := range strings.Fields(u) {
			if !wordRe.MatchString(w) {
				break
			}
			name = append(name, w)
		}
		usage[strings.Join(name, " ")] = u
		first[name[0]] = true
	}
	if len(usage) < 25 {
		t.Fatalf("read %d commands from the table", len(usage))
	}
	// A program path ending bin/daisy counts where it starts the span
	// (`<root>/bin/daisy install`, `~/bin/daisy …`); elsewhere a bare daisy,
	// not an agent's own invocation (`/daisy …` in Claude Code, `$daisy …`
	// in Codex).
	useRe := regexp.MustCompile(`(?:^ *[^ ]*bin/|(?:^|[^/$\w.-]))daisy((?: +[^ ]+)+)`)
	for _, f := range docFiles(t) {
		for _, s := range codeSpans(t, f) {
			if f == "docs/cli.md" && (strings.HasPrefix(s.rowPrefix, "| Legacy |") ||
				s.section == "Renames" && strings.Count(s.rowPrefix, "|") == 1) {
				continue // history: a Legacy row, or a Renames row's Legacy cell
			}
			if f == "docs/cli.md" && s.section == "Command tree" && s.fenced {
				continue // the help text itself: TestCliMdTreeIsHelp
			}
			var uses [][]string // each command of a `a && b; c` line on its own
			for _, part := range regexp.MustCompile(` *(&&|\|\||;) *`).Split(s.text, -1) {
				uses = append(uses, useRe.FindAllStringSubmatch(part, -1)...)
			}
			for _, m := range uses {
				var w []string // the words up to the first that ends the phrase
				for _, tok := range strings.Fields(m[1]) {
					clean := strings.TrimLeft(tok, "`'\"(")
					end := strings.TrimRight(clean, "`'\".,;:)")
					if end != "" {
						w = append(w, end)
					}
					if end != clean {
						break
					}
				}
				if len(w) == 0 {
					continue
				}
				if !regexp.MustCompile(`^[A-Za-z]`).MatchString(w[0]) && !strings.HasPrefix(w[0], "-") {
					continue // `daisy <command>`, `daisy "…"`: not a name
				}
				if strings.HasPrefix(w[0], "-") {
					w = append([]string{""}, w...) // `daisy --help`: the bare program
				}
				// The longest table name the words start with.
				name := ""
				for n := range usage {
					nw := strings.Fields(n)
					if len(nw) <= len(w) && len(nw) > len(strings.Fields(name)) && slices.Equal(nw, w[:len(nw)]) {
						name = n
					}
				}
				if w[0] != "" && name == "" {
					if first[w[0]] && len(w) > 1 && !wordRe.MatchString(w[1]) && !strings.HasPrefix(w[1], "-") {
						continue // `daisy plan …`, `daisy home <verb>`: a group named, no verb
					}
					if first[w[0]] && len(w) == 1 {
						continue
					}
					t.Errorf("%s:%d: `daisy %s` is not a command of the cli table", f, s.line, strings.Join(w, " "))
					continue
				}
				allowed, health, _ := cli.Flags(name)
				if name == "help" { // help answers its flag itself; its usage shows it
					allowed = append(allowed, "--markdown")
				}
				rest := w[len(strings.Fields(name)):]
				if w[0] == "" {
					rest = w[1:] // the bare program takes only --help, -h and --version
				}
				if len(rest) == 1 && (rest[0] == "--help" || rest[0] == "-h" || rest[0] == "--healthcheck" && health || w[0] == "" && rest[0] == "--version") {
					continue
				}
				var words []string // `--todo|--done` is two
				for _, tok := range rest {
					words = append(words, strings.Split(strings.ReplaceAll(tok, `\|`, "|"), "|")...)
				}
				for _, tok := range words {
					// Every dash word of the phrase, values and brackets
					// between them included (`--workflow <n> --rules`).
					tok = strings.TrimLeft(tok, "[(")
					if !strings.HasPrefix(tok, "-") {
						continue
					}
					flag := regexp.MustCompile(`=.*$`).ReplaceAllString(strings.TrimRight(tok, "])|"), "")
					if flag != "" && flag != "-" && !slices.Contains(allowed, flag) {
						t.Errorf("%s:%d: `daisy %s` takes no %s here", f, s.line, strings.TrimSpace(name), flag)
					}
				}
			}
		}
	}
}

// pathPlaceholders are the repository-shaped paths a document names that
// are not tracked files, by document, each with its reason.
var pathPlaceholders = map[string]string{
	"README.md bin/daisy":                                            "make build writes it (gitignored)",
	"AGENTS.md bin/daisy":                                            "make build writes it (gitignored)",
	"docs/cli.md bin/daisy":                                          "make build writes it (gitignored)",
	"docs/home-management.md bin/daisy":                              "make build writes it (gitignored)",
	"docs/cli.md identities/pelicanmoor":                             "case 77/79 fixture identity",
	"docs/cli.md home/stray/note.txt":                                "case 73 fixture",
	"docs/cli.md prompts/daisy":                                      "a feedback target name, not a file",
	"docs/cli.md feedback/.last-optimized":                           "the home file optimize apply writes",
	"docs/cli.md feedback/.overrides":                                "the home file a full override records the root's hash in, created on first use",
	"docs/cli.md y/N/e":                                              "the bash optimize prompt's answers",
	"AGENTS.md os/exec":                                              "a Go standard package",
	"docs/swarm.md docs/adr":                                         "a product repository's ADR directory, the default rulings",
	"docs/swarm-changelog.md docs/adr":                               "a product repository's ADR directory, the default rulings",
	"docs/swarm/decisions/0128-a-ruling-re-opens-a-plan.md docs/adr": "a product repository's ADR directory, the default rulings",
	"docs/swarm.md swarm/check":                                      "the commit status context a worker run's passed check posts",
	"docs/swarm-changelog.md swarm/check":                            "the commit status context a worker run's passed check posts",
	"docs/swarm/decisions/0187-the-worker-check-as-a-commit-status.md swarm/check": "the commit status context a worker run's passed check posts",
}

// Every repository-relative path a document names, in backticks or as a
// link target, is a tracked file or directory: under the root, beside the
// document, or in a home (templates/home). Absolute, home-anchored and
// placeholder paths (`~/…`, `$DAISY_ROOT/…`, `<home>/…`, `{name}`), paths
// starting with a dot (workspace paths: `.daisy/…`, `.claude/…`) and names
// without a directory are not checked. Outside a git checkout (a tarball
// of the root) there is no tracked set, and the test is skipped.
func TestDocsNameExistingPaths(t *testing.T) {
	git := exec.Command("git", "ls-files", "-z")
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			git.Env = append(git.Env, kv)
		}
	}
	git.Env = append(git.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null")
	if _, err := os.Stat(".git"); err != nil {
		t.Skip("not a git checkout: no tracked set to check against")
	}
	out, err := git.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	tracked := map[string]bool{}
	for _, f := range strings.Split(string(out), "\x00") {
		for ; f != "." && f != "" && f != "/"; f = filepath.Dir(f) {
			tracked[f] = true
		}
	}
	if !tracked["cmd/daisy/main.go"] {
		t.Fatalf("read %d tracked paths", len(tracked))
	}
	pathRe := regexp.MustCompile(`^(?:\./)?[\w-][\w./-]*/[\w./-]*$`)
	linkRe := regexp.MustCompile(`\]\(([^)#\s]+)(?:#[^)]*)?\)`)
	used := map[string]bool{}
	for _, f := range docFiles(t) {
		var names []codeSpan
		for _, s := range codeSpans(t, f) {
			if !s.fenced {
				names = append(names, s)
			}
		}
		b, _ := os.ReadFile(f)
		fence := false
		for i, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimLeft(l, " "), "```") {
				fence = !fence
			}
			for _, m := range linkRe.FindAllStringSubmatch(spanRe.ReplaceAllString(l, "``"), -1) { // a link inside code is code
				if !fence && !strings.Contains(m[1], ":") {
					names = append(names, codeSpan{line: i + 1, text: m[1], rowPrefix: "]("})
				}
			}
		}
		for _, s := range names {
			p := strings.TrimSpace(s.text)
			link := s.rowPrefix == "]("
			if !link && (!pathRe.MatchString(p) || !strings.Contains(strings.TrimRight(p, "/"), "/")) {
				continue
			}
			p = strings.TrimRight(strings.TrimPrefix(p, "./"), "/")
			found := false
			for _, base := range []string{"", filepath.Dir(f), "templates/home"} {
				if tracked[filepath.Clean(filepath.Join(base, p))] {
					found = true
				}
			}
			if _, ok := pathPlaceholders[f+" "+p]; ok && !found {
				used[f+" "+p] = true
				continue
			}
			if !found {
				t.Errorf("%s:%d: `%s` is not a tracked path", f, s.line, p)
			}
		}
	}
	for p := range pathPlaceholders {
		if !used[p] {
			t.Errorf("placeholder %q is no longer named, or is now tracked; drop it", p)
		}
	}
}

// docs/cli.md's command tree is `daisy help`, byte for byte.
func TestCliMdTreeIsHelp(t *testing.T) {
	b, err := os.ReadFile("docs/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	_, tree, ok := strings.Cut(string(b), "\n```\nUsage: daisy <command>")
	tree, _, ok2 := strings.Cut(tree, "```\n")
	m := newMachine(t)
	code, out, _ := m.run(t, m.ws, "help")
	if !ok || !ok2 || code != 0 || "Usage: daisy <command>"+tree != out {
		t.Errorf("docs/cli.md's Command tree is not `daisy help` (exit %d); replace it with:\n%s", code, out)
	}
}

// Each docs/cli.md entry of a table command starts its Ops row with the
// wrapper the whole command runs under: ReadOnly exactly when the Command
// Reference, from the table, marks the command (read-only). A command
// that narrows itself under a flag (`swarm journal` without --mark) is
// Real there, its row saying when it is ReadOnly.
func TestCliMdOpsIsTheMarker(t *testing.T) {
	rowRe := regexp.MustCompile("^\\| [^|]+ \\| `daisy ([^`]*)` \\| (.*) \\|$")
	wordRe := regexp.MustCompile(`^[a-z][a-z-]*$`)
	marked := map[string]bool{}
	for _, l := range strings.Split(cli.Reference(), "\n") {
		m := rowRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		var name []string
		for _, w := range strings.Fields(m[1]) {
			if !wordRe.MatchString(w) {
				break
			}
			name = append(name, w)
		}
		marked[strings.Join(name, " ")] = strings.HasSuffix(m[2], " (read-only)")
	}
	b, err := os.ReadFile("docs/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	entry, checked, readOnly := "", 0, 0
	for _, l := range strings.Split(string(b), "\n") {
		if name, ok := strings.CutPrefix(l, "### daisy "); ok {
			entry = name
		}
		v, ok := strings.CutPrefix(l, "| Ops | ")
		ro, isCmd := marked[entry]
		if !ok || !isCmd {
			continue
		}
		kind := strings.Trim(strings.Fields(v)[0], "`;,")
		if (kind == "ReadOnly") != ro {
			t.Errorf("docs/cli.md, daisy %s: Ops %q, but the table's marker says read-only %v", entry, kind, ro)
		}
		checked++
		if ro {
			readOnly++
		}
	}
	if checked < 40 || readOnly < 10 {
		t.Errorf("checked %d entries' Ops rows, %d ReadOnly", checked, readOnly)
	}
}

// docs/prompts-vs-skills.md's loader table quotes each agent's loader:
// every code span in a row's third column, Its words, is text of the
// template the row names, so a loader reworded without the table fails.
func TestLoaderTableQuotesTheTemplates(t *testing.T) {
	const doc = "docs/prompts-vs-skills.md"
	rows := map[int][]codeSpan{}
	for _, s := range codeSpans(t, doc) {
		if s.section == "Where the generated file loads" && strings.HasPrefix(s.rowPrefix, "|") {
			rows[s.line] = append(rows[s.line], s)
		}
	}
	quoted := map[string]int{}
	for line, spans := range rows {
		var tmpl string
		for _, s := range spans {
			if strings.HasPrefix(s.text, "templates/") {
				tmpl = s.text
			}
		}
		agent := strings.TrimSpace(strings.Split(spans[0].rowPrefix, "|")[1])
		for _, s := range spans {
			if strings.Count(s.rowPrefix, "|") != 3 {
				continue
			}
			b, err := os.ReadFile(tmpl)
			if err != nil {
				t.Fatalf("%s:%d: the row quoting %q names no template it can read: %v", doc, line, s.text, err)
			}
			if !strings.Contains(string(b), strings.TrimSpace(s.text)) {
				t.Errorf("%s:%d: %q is not in %s", doc, line, s.text, tmpl)
			}
			quoted[agent]++
		}
	}
	for _, a := range []string{"Claude Code", "Codex", "Cursor"} {
		if quoted[a] == 0 {
			t.Errorf("%s: no row quotes %s's loader (quoted: %v)", doc, a, quoted)
		}
	}
}

// Every skill the root ships, and the daisy skill init writes for Codex
// from templates/agents-skill.md, has a description of 1 to 1,024
// characters, the Agent Skills specification's bound
// (https://agentskills.io/specification), counted as its validator
// counts, in Unicode code points, not bytes. The description is one
// line, as skill.Field reads it: a YAML block scalar (`>` or `|`) would
// be measured as its indicator alone, and a plain scalar continued on an
// indented line as its first line alone.
func TestSkillDescriptionsFitTheCap(t *testing.T) {
	files, err := filepath.Glob("skills/*/SKILL.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob skills/*/SKILL.md: %v %v", files, err)
	}
	for _, f := range append(files, "templates/agents-skill.md") {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		d, ok := skill.Field(b, "description")
		_, next, _ := strings.Cut(string(b), "\ndescription:")
		_, next, _ = strings.Cut(next, "\n")
		switch n := utf8.RuneCountInString(d); {
		case !ok || n == 0:
			t.Errorf("%s: no description", f)
		case strings.HasPrefix(d, ">") || strings.HasPrefix(d, "|"):
			t.Errorf("%s: the description is a block scalar (%q); write it on the description: line", f, d)
		case strings.HasPrefix(next, " ") || strings.HasPrefix(next, "\t"):
			t.Errorf("%s: the description continues on an indented line (%q); write it whole on the description: line", f, strings.SplitN(next, "\n", 2)[0])
		case n > 1024:
			t.Errorf("%s: the description is %d characters, over the 1,024 the Agent Skills specification allows; move detail into the body", f, n)
		}
	}
}

// specCitation is one form a Go file cites the swarm's spec by: each
// number its pattern captures, or with whole the capture itself, must be
// a key of valid. The spec is docs/swarm.md, whose numbered headings are
// its sections, and docs/swarm/decisions/, one file per decision named
// `NNNN-<slug>.md`, numbered as they were when they were docs/swarm.md's
// last section, a list of items.
type specCitation struct {
	form  string
	re    *regexp.Regexp // group 1: the numbers of a list or a range, or a name
	whole bool
	valid map[string]bool
}

var citedNumber = regexp.MustCompile(`\d+(?:\.\d+)*`)

// specCitations reads docs/swarm.md's numbered headings (`## 7. Members`,
// `### 7.3 The prompt files`) and the names of the decision files.
func specCitations(t *testing.T) []specCitation {
	t.Helper()
	b, err := os.ReadFile("docs/swarm.md")
	if err != nil {
		t.Fatal(err)
	}
	headingRe := regexp.MustCompile(`^##+ (\d+(?:\.\d+)*)\.? `)
	sections := map[string]bool{}
	fence := false
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.TrimLeft(l, " "), "```") {
			fence = !fence
		}
		if fence {
			continue
		}
		if m := headingRe.FindStringSubmatch(l); m != nil {
			sections[m[1]] = true
		}
	}
	files, err := os.ReadDir("docs/swarm/decisions")
	if err != nil {
		t.Fatal(err)
	}
	fileRe := regexp.MustCompile(`^(\d{4})-[a-z0-9-]+\.md$`)
	items, names := map[string]bool{}, map[string]bool{}
	for _, f := range files {
		m := fileRe.FindStringSubmatch(f.Name())
		if m == nil {
			t.Errorf("docs/swarm/decisions/%s is not a decision file's name, NNNN-<slug>.md", f.Name())
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if items[strconv.Itoa(n)] {
			t.Errorf("docs/swarm/decisions: two files for decision %s", m[1])
		}
		items[strconv.Itoa(n)], names[f.Name()] = true, true
	}
	if len(sections) < 20 || len(items) < 100 {
		t.Fatalf("read %d numbered headings of docs/swarm.md and %d decision files", len(sections), len(items))
	}
	// A list (`sections 3, 7.2 and 7.6`) or a range (`sections 5–7`,
	// `sections 5 to 7`): each number is checked, a range's two ends.
	list := `(\d+(?:\.\d+)*(?:(?:\s*[–-]\s*|(?:,\s*|\s+)(?:(?:and|or|to|through)\s+)?)\d+(?:\.\d+)*)*)`
	return []specCitation{
		{"section", regexp.MustCompile(`(?i)(?:\bsections?\s+|§§?\s*)` + list), false, sections},
		{"decision (item)", regexp.MustCompile(`(?i)\bitems?\s+` + list), false, items},
		// The file's name, its sentence's stop or comma not part of it.
		{"decision file", regexp.MustCompile(`docs/swarm/decisions/([\w.-]*[\w-])`), true, names},
	}
}

// specParagraphs reads, for each numbered section of docs/swarm.md, the
// names its paragraphs go by, its subsections' among them: each heading's
// text (a numbered one's after its number), each bold or italic span (one
// that wraps read across its paragraph's lines) and
// a tag in parentheses inside one (`**The owner's batch trigger (G0).**`),
// and each table row's first cell, alone and after its header's (`Step
// 27`, the row `| 27 |` under `| Step |`).
func specParagraphs(t *testing.T) map[string][]string {
	t.Helper()
	b, err := os.ReadFile("docs/swarm.md")
	if err != nil {
		t.Fatal(err)
	}
	numbered := regexp.MustCompile(`^(#+) (\d+(?:\.\d+)*)\.? (.*)$`)
	heading := regexp.MustCompile(`^(#+) (.*)$`)
	emphasis := regexp.MustCompile(`\*\*([^*]+)\*\*|(?:^|[^*\w])\*([^*\s][^*]*)\*`)
	tag := regexp.MustCompile(`\(([^()]+)\)`)
	type open struct {
		level int
		n     string
	}
	var in []open
	names := map[string][]string{}
	add := func(name string) {
		name = strings.Trim(strings.Join(strings.Fields(name), " "), "`")
		for _, o := range in {
			names[o.n] = append(names[o.n], name)
		}
	}
	var para []string // the lines of the paragraph being read
	spans := func(text string) {
		for _, m := range emphasis.FindAllStringSubmatch(text, -1) {
			span := m[1] + m[2]
			add(span)
			for _, tm := range tag.FindAllStringSubmatch(span, -1) {
				add(tm[1])
			}
		}
	}
	flush := func() { spans(strings.Join(para, " ")); para = nil }
	fence, header, prev := false, "", ""
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.TrimLeft(l, " "), "```") {
			flush()
			fence = !fence
		}
		if fence {
			continue
		}
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "|") {
			flush()
		}
		if m := numbered.FindStringSubmatch(l); m != nil {
			for len(in) > 0 && in[len(in)-1].level >= len(m[1]) {
				in = in[:len(in)-1]
			}
			in = append(in, open{len(m[1]), m[2]})
			add(m[3])
		} else if m := heading.FindStringSubmatch(l); m != nil {
			for len(in) > 0 && in[len(in)-1].level >= len(m[1]) {
				in = in[:len(in)-1]
			}
			add(m[2])
		}
		if cells := strings.Split(l, "|"); strings.HasPrefix(l, "| ") && len(cells) > 2 {
			cell := strings.Trim(strings.TrimSpace(cells[1]), "*`")
			if !strings.HasPrefix(prev, "|") {
				header = cell
			}
			add(cell)
			add(header + " " + cell)
			spans(l)
		} else if strings.TrimSpace(l) != "" && !strings.HasPrefix(l, "#") {
			para = append(para, l)
		}
		prev = l
	}
	flush()
	return names
}

// citedParagraph is a section cited with the paragraph it names: `section
// 11, Finding the swarm`, the name running to the first stop, comma,
// colon, parenthesis, quote or backquote.
var citedParagraph = regexp.MustCompile("(?:\\b[Ss]ection\\s+|§\\s*)(\\d+(?:\\.\\d+)*),\\s+([A-Z][^.,;:()\"`]*)")

// paragraphNamed: some name of section n's paragraphs starts with name,
// as a whole word; a row's name may end `'s row` or `'s second row`, and
// `T23 and T24` names two.
func paragraphNamed(names map[string][]string, n, name string) bool {
	name = regexp.MustCompile(`'s (?:\w+ )?rows?$`).ReplaceAllString(strings.Join(strings.Fields(name), " "), "")
	for _, part := range strings.Split(name, " and ") {
		if !slices.ContainsFunc(names[n], func(p string) bool {
			rest, ok := strings.CutPrefix(p, part)
			return ok && (rest == "" || !regexp.MustCompile(`^\w`).MatchString(rest))
		}) {
			return false
		}
	}
	return true
}

// Every section of docs/swarm.md a Go comment or string under cmd/ and
// internal/ cites (`section 7.3`, `sections 7.2 and 9`, `sections 5–7`,
// `§5`) is one of its numbered headings, and every decision it cites, by
// its number (`item 74`, as the items of that list were cited) or by its
// file (`docs/swarm/decisions/0074-the-label-vocabulary.md`), has its
// file, and every paragraph a section is cited with (`section 11, Finding
// the swarm`) is one of that section's (specParagraphs), so a spec that
// moves or renumbers cannot leave the code citing what is no longer there. A product's ADR (`ADR 0027`,
// `docs/adr/0027-roles.md` in the rulings tests) is no form of these.
func TestCodeCitesExistingSpecSections(t *testing.T) {
	forms := specCitations(t)
	paragraphs := specParagraphs(t)
	fset := token.NewFileSet()
	cited, named := 0, 0
	check := func(pos token.Pos, text string) {
		for _, m := range citedParagraph.FindAllStringSubmatchIndex(text, -1) {
			line := fset.Position(pos).Line + strings.Count(text[:m[0]], "\n")
			named++
			if n, name := text[m[2]:m[3]], text[m[4]:m[5]]; !paragraphNamed(paragraphs, n, name) {
				t.Errorf("%s:%d: cites section %s's paragraph %q, which is no heading, bold or italic lead or table row of that section: %q", fset.Position(pos).Filename, line, n, strings.Join(strings.Fields(name), " "), strings.Join(strings.Fields(text[m[0]:m[1]]), " "))
			}
		}
		for _, f := range forms {
			for _, m := range f.re.FindAllStringSubmatchIndex(text, -1) {
				line := fset.Position(pos).Line + strings.Count(text[:m[0]], "\n")
				keys := []string{text[m[2]:m[3]]}
				if !f.whole {
					keys = citedNumber.FindAllString(keys[0], -1)
				}
				for _, n := range keys {
					cited++
					if !f.valid[n] {
						t.Errorf("%s:%d: cites %s %s, which the spec does not have: %q", fset.Position(pos).Filename, line, f.form, n, strings.Join(strings.Fields(text[m[0]:m[1]]), " "))
					}
				}
			}
		}
	}
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			f, err := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			for _, g := range f.Comments {
				// A citation may wrap: a group's lines are read as one text.
				var text []string
				for _, c := range g.List {
					text = append(text, strings.TrimPrefix(strings.TrimPrefix(strings.TrimSuffix(c.Text, "*/"), "/*"), "//"))
				}
				check(g.Pos(), strings.Join(text, "\n"))
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					check(lit.Pos(), lit.Value)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if cited < 700 || named < 200 {
		t.Errorf("read %d citations of the spec, %d of them naming a paragraph; the patterns no longer find them", cited, named)
	}
}
