// Package yamlsub reads the YAML subset Daisy reads by hand (AGENTS.md,
// the standard library alone): block mappings and lists, plain, quoted
// and block scalars, and flow collections on one line; a whole file it
// does not read in full is refused, by line. Its readers are a test
// services file and a CI workflow (internal/swarm/declare).
package yamlsub

import (
	"fmt"
	"strconv"
	"strings"
)

// Kind is what a node is: a scalar (its text; null for an absent value,
// ~ or null), a mapping (its keys in the file's order) or a list.
type Kind int

const (
	Scalar Kind = iota
	Map
	List
)

// Node is a node of the document, by its Kind.
type Node struct {
	Kind  Kind
	Value string           // a scalar's text
	Null  bool             // a scalar that is no value: absent, ~ or null
	Keys  []string         // a mapping's keys, in the file's order
	Items map[string]*Node // a mapping's values by key
	List  []*Node          // a list's items
}

// yLine is a line that holds YAML outside a block scalar: its number,
// its indentation, its text without its comment, and why it is refused,
// as the parser reads it (a block scalar's line is text). A list item
// whose mapping or list begins on its dash's line is read again as that
// block's first line, its indentation where the block begins.
type yLine struct {
	n, indent int
	text      string
	err       error
}

func lineErr(n int, format string, args ...any) error {
	return fmt.Errorf("line %d: %s", n, fmt.Sprintf(format, args...))
}

// Read is data's one document, nil when it holds none.
func Read(data []byte) (*Node, error) {
	raw := strings.Split(string(data), "\n")
	eol := raw[len(raw)-1] == "" // the last line ends with a line break
	if eol {
		raw = raw[:len(raw)-1]
	}
	var lines []yLine
	for i, r := range raw {
		r = strings.TrimSuffix(r, "\r")
		raw[i] = r
		body := strings.TrimLeft(r, " ")
		kept, tab := uncomment(body)
		text := strings.TrimRight(kept, " \t")
		if text == "" && !strings.HasPrefix(body, "\t") {
			continue // blank, or a comment
		}
		l := yLine{n: i + 1, indent: len(r) - len(body), text: text}
		switch {
		case strings.HasPrefix(body, "\t"):
			l.err = lineErr(l.n, "a tab in the indentation")
		case text == "---" && len(r) == len(body):
			if len(lines) == 0 {
				continue
			}
			l.err = lineErr(l.n, "a second document")
		case strings.HasPrefix(text, "%"):
			l.err = lineErr(l.n, "a directive (%%) is not read")
		case tab:
			// PyYAML's: a tab outside a quoted value is no separator.
			l.err = lineErr(l.n, "a tab outside a quoted value")
		}
		lines = append(lines, l)
	}
	if len(lines) == 0 {
		return nil, nil
	}
	p := &yParser{raw: raw, eol: eol, lines: lines}
	root, err := p.block(lines[0].indent)
	if err != nil {
		return nil, err
	}
	if p.i < len(lines) {
		if err := lines[p.i].err; err != nil {
			return nil, err
		}
		return nil, lineErr(lines[p.i].n, "unexpected indentation")
	}
	return root, nil
}

// uncomment is a line without its comment, from a # at its start or
// after a blank outside a quoted value, and whether a tab is outside a
// quoted value before it. A quote begins a quoted value only where a
// value or a key begins (the line's start, after a dash, a ? or a colon
// before a blank, and in a flow collection after [, { or a comma); in
// plain text it is text, as YAML reads it.
func uncomment(s string) (string, bool) {
	tab, start, depth := false, true, 0
	blank := func(i int) bool { return i >= len(s) || s[i] == ' ' || s[i] == '\t' }
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t'):
			return s[:i], tab
		case c == ' ':
		case c == '\t':
			tab = true
		case start && (c == '"' || c == '\''):
			if i = closing(s, i); i == len(s) {
				return s, tab // not closed: the parser refuses it
			}
			start = false
		case c == ':' && (blank(i+1) || depth > 0 && strings.IndexByte(",[]{}", s[i+1]) >= 0),
			start && (c == '-' || c == '?') && blank(i+1):
			start = true
		case (start || depth > 0) && (c == '[' || c == '{'):
			start, depth = true, depth+1
		case depth > 0 && c == ',':
			start = true
		case depth > 0 && (c == ']' || c == '}'):
			start, depth = false, depth-1
		default:
			start = false
		}
	}
	return s, tab
}

// closing is the index of the quote that closes the one at s[i], or
// len(s) when none does.
func closing(s string, i int) int {
	q := s[i]
	for j := i + 1; j < len(s); j++ {
		switch {
		case q == '"' && s[j] == '\\':
			j++
		case s[j] == q && q == '\'' && j+1 < len(s) && s[j+1] == '\'':
			j++
		case s[j] == q:
			return j
		}
	}
	return len(s)
}

// yParser reads lines from the i-th; a block scalar reads raw, the
// file's lines without their line breaks, eol whether the last has one.
type yParser struct {
	raw   []string
	eol   bool
	lines []yLine
	i     int
}

func isItem(t string) bool { return t == "-" || strings.HasPrefix(t, "- ") }

// block is the mapping or list whose lines start at the parser's line,
// at indent.
func (p *yParser) block(indent int) (*Node, error) {
	if isItem(p.lines[p.i].text) {
		return p.items(indent)
	}
	return p.mapping(indent)
}

func (p *yParser) items(indent int) (*Node, error) {
	node := &Node{Kind: List}
	for p.i < len(p.lines) {
		l := p.lines[p.i]
		if l.indent < indent || l.indent == indent && !isItem(l.text) {
			break
		}
		if l.err != nil {
			return nil, l.err
		}
		if l.indent > indent {
			return nil, lineErr(l.n, "unexpected indentation")
		}
		rest := strings.TrimLeft(strings.TrimPrefix(l.text, "-"), " ")
		var v *Node
		var err error
		switch {
		case rest == "":
			// A dash alone: its item is the block on the lines below it,
			// deeper than the dash.
			p.i++
			if p.i == len(p.lines) || p.lines[p.i].indent <= indent {
				return nil, lineErr(l.n, "an empty list item")
			}
			v, err = p.block(p.lines[p.i].indent)
		case isItem(rest) || isKey(rest):
			// A mapping or a list on the dash's line: read as the block
			// whose first line begins where rest does, its further lines at
			// that indentation.
			p.lines[p.i].indent, p.lines[p.i].text = indent+len(l.text)-len(rest), rest
			v, err = p.block(p.lines[p.i].indent)
		default:
			p.i++
			v, err = p.value(rest, l.n, indent)
		}
		if err != nil {
			return nil, err
		}
		node.List = append(node.List, v)
	}
	return node, nil
}

func (p *yParser) mapping(indent int) (*Node, error) {
	node := &Node{Kind: Map, Items: map[string]*Node{}}
	for p.i < len(p.lines) {
		l := p.lines[p.i]
		if l.indent < indent {
			break
		}
		if l.err != nil {
			return nil, l.err
		}
		if l.indent > indent || isItem(l.text) {
			return nil, lineErr(l.n, "unexpected indentation")
		}
		key, rest, err := splitKey(l.text, l.n)
		if err != nil {
			return nil, err
		}
		if _, dup := node.Items[key]; dup {
			return nil, lineErr(l.n, "%s: a key given twice", key)
		}
		p.i++
		v := &Node{Kind: Scalar, Null: true}
		switch {
		case rest != "":
			v, err = p.value(rest, l.n, indent)
		case p.i < len(p.lines) && p.lines[p.i].indent > indent:
			v, err = p.block(p.lines[p.i].indent)
		case p.i < len(p.lines) && p.lines[p.i].indent == indent && isItem(p.lines[p.i].text):
			v, err = p.items(indent) // a list at its key's indentation
		}
		if err != nil {
			return nil, err
		}
		node.Keys, node.Items[key] = append(node.Keys, key), v
	}
	return node, nil
}

// value is the value rest on line n, after a key or an item's dash at
// indent: a block scalar, read from the lines after it, or a value on
// its line.
func (p *yParser) value(rest string, n, indent int) (*Node, error) {
	if rest[0] == '|' || rest[0] == '>' {
		return p.blockScalar(rest, n, indent)
	}
	return inlineValue(rest, n)
}

// blockScalar is the literal (|) or folded (>) block scalar whose header
// head ends line n, after a key or a dash at parent: the lines after it
// that are blank or indented past parent, at the first such line's
// indentation, as YAML reads them, chomped as head says (- strips the
// final line breaks, + keeps them, neither keeps one). The parser moves
// past them.
func (p *yParser) blockScalar(head string, n, parent int) (*Node, error) {
	if len(head) > 2 || len(head) == 2 && head[1] != '-' && head[1] != '+' {
		return nil, lineErr(n, "%q: a block scalar header Daisy does not read (| or >, either alone or with - or +)", head)
	}
	folded, chomp := head[0] == '>', head[len(head)-1]
	spaces := func(r string) int { return len(r) - len(strings.TrimLeft(r, " ")) }
	// The lines: from the first after the header, each "" when blank (no
	// more than indent spaces), else its text past indent; the first
	// that is neither ends it.
	var text []string
	k, indent, blank := n, 0, 0
	for ; k < len(p.raw); k++ {
		r := p.raw[k]
		s := spaces(r)
		if s == len(r) {
			text, blank = append(text, ""), max(blank, s)
			continue
		}
		if s <= parent && r[s] == '\t' {
			return nil, lineErr(k+1, "a tab in the indentation")
		}
		if s > parent {
			// libyaml's, so Compose's: a leading blank line deeper than
			// the first sets the indentation, and that line ends the block.
			indent = max(s, blank)
		}
		break
	}
	for ; k < len(p.raw) && indent > 0; k++ {
		r := p.raw[k]
		s := spaces(r)
		switch {
		case s == len(r) && s <= indent:
			text = append(text, "")
			continue
		case s < indent && r[s] == '\t':
			return nil, lineErr(k+1, "a tab in the indentation")
		case s < indent:
		default:
			text = append(text, r[indent:])
			continue
		}
		break
	}
	for p.i < len(p.lines) && p.lines[p.i].n <= k {
		p.i++
	}
	// Join them: a line's break kept, each blank line a break of its own;
	// with > between two lines that begin with no blank, the break is
	// folded: a space, or none before blank lines.
	plain := func(t string) bool { return t[0] != ' ' && t[0] != '\t' }
	var b strings.Builder
	breaks, ended, prev := 0, false, ""
	for j, t := range text {
		broken := n+j < len(p.raw)-1 || p.eol // its line ends with a break
		if t == "" {
			if broken {
				breaks++
			}
			continue
		}
		switch {
		case prev == "":
		case !folded || !plain(prev) || !plain(t):
			b.WriteByte('\n')
		case breaks == 0:
			b.WriteByte(' ')
		}
		b.WriteString(strings.Repeat("\n", breaks))
		b.WriteString(t)
		breaks, ended, prev = 0, broken, t
	}
	if chomp != '-' && ended {
		b.WriteByte('\n')
	}
	if chomp == '+' {
		b.WriteString(strings.Repeat("\n", breaks))
	}
	return &Node{Kind: Scalar, Value: b.String()}, nil
}

// isKey is whether t, a list item's text after its dash, begins a
// mapping: a key, plain or quoted, then a colon ending t or before a
// space. A flow collection, a block scalar's header, an anchor, an alias
// or a tag begins a value.
func isKey(t string) bool {
	if t[0] == '"' || t[0] == '\'' {
		_, end, err := quoted(t, 0, 0)
		if err != nil {
			return false
		}
		after := strings.TrimLeft(t[end:], " ")
		return after == ":" || strings.HasPrefix(after, ": ")
	}
	if strings.IndexByte("[{|>&*!", t[0]) >= 0 {
		return false
	}
	return strings.Contains(t, ": ") || strings.HasSuffix(t, ":")
}

// splitKey is a block mapping line's key and the value after it, "" when
// none.
func splitKey(text string, n int) (key, rest string, err error) {
	if text[0] == '"' || text[0] == '\'' {
		k, end, err := quoted(text, 0, n)
		if err != nil {
			return "", "", err
		}
		after := strings.TrimLeft(text[end:], " ")
		if after != ":" && !strings.HasPrefix(after, ": ") {
			return "", "", lineErr(n, "not a key: value")
		}
		return k, strings.TrimLeft(after[1:], " "), nil
	}
	key, rest, ok := strings.Cut(text, ": ")
	if !ok && strings.HasSuffix(text, ":") {
		key, ok = text[:len(text)-1], true
	}
	if key = strings.TrimRight(key, " "); !ok || key == "" {
		return "", "", lineErr(n, "not a key: value")
	}
	if err := plainKey(key, n); err != nil {
		return "", "", err
	}
	return key, strings.TrimLeft(rest, " "), nil
}

// plainKey refuses a plain key the subset does not read as text: a
// merge key, a null (~, null), or one that YAML reads otherwise
// (plainStart).
func plainKey(k string, n int) error {
	if k == "<<" {
		return lineErr(n, "a merge key (<<) is not read")
	}
	if plain(k).Null {
		return lineErr(n, "%s: a null key is not read", k)
	}
	return plainStart(k, n)
}

// plainStart refuses plain text (a key or a value, not quoted) that
// begins with what YAML reads as other than text: an anchor, an alias or
// a tag, a reserved, flow or comment character, a directive's %,
// or a -, ? or : alone or before a space (a list item, a complex key, a
// value).
func plainStart(s string, n int) error {
	switch c := s[0]; {
	case c == '&' || c == '*' || c == '!':
		return lineErr(n, "an anchor, alias or tag (&, *, !) is not read")
	case strings.IndexByte(",[]{}#|>%@`", c) >= 0:
		return lineErr(n, "%q: plain text beginning %q is not read; quote it", s, s[:1])
	case strings.IndexByte("-?:", c) >= 0 && (len(s) == 1 || s[1] == ' '):
		return lineErr(n, "%q: plain text beginning %q is not read; quote it", s, s[:min(len(s), 2)])
	}
	return nil
}

// inlineValue is a value on its line: a one-line flow collection, a quoted
// value or a plain one.
func inlineValue(s string, n int) (*Node, error) {
	switch s[0] {
	case '&', '*', '!':
		return nil, lineErr(n, "an anchor, alias or tag (&, *, !) is not read")
	case '[', '{':
		f := &flow{s: s, n: n}
		v, err := f.value()
		if err != nil {
			return nil, err
		}
		if f.i < len(s) {
			return nil, lineErr(n, "text after a flow collection")
		}
		return v, nil
	case '"', '\'':
		v, end, err := quoted(s, 0, n)
		if err != nil {
			return nil, err
		}
		if end < len(s) {
			return nil, lineErr(n, "text after a quoted value")
		}
		return &Node{Kind: Scalar, Value: v}, nil
	}
	if strings.Contains(s, ": ") || strings.HasSuffix(s, ":") {
		return nil, lineErr(n, "a plain value holding \": \"; quote it")
	}
	if err := plainStart(s, n); err != nil {
		return nil, err
	}
	return plain(s), nil
}

func plain(s string) *Node {
	switch s {
	case "", "~", "null", "Null", "NULL":
		return &Node{Kind: Scalar, Null: true}
	}
	return &Node{Kind: Scalar, Value: s}
}

// quoted is the quoted value starting at s[i] and the index after it.
func quoted(s string, i, n int) (string, int, error) {
	q := s[i]
	if q == '\'' {
		var b strings.Builder
		for j := i + 1; j < len(s); j++ {
			if s[j] != '\'' {
				b.WriteByte(s[j])
				continue
			}
			if j+1 < len(s) && s[j+1] == '\'' {
				b.WriteByte('\'')
				j++
				continue
			}
			return b.String(), j + 1, nil
		}
		return "", 0, lineErr(n, "a quoted value not closed on its line")
	}
	for j := i + 1; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case '"':
			v, err := strconv.Unquote(s[i : j+1])
			if err != nil {
				return "", 0, lineErr(n, "%s: an escape Daisy does not read", s[i:j+1])
			}
			return v, j + 1, nil
		}
	}
	return "", 0, lineErr(n, "a quoted value not closed on its line")
}

// flow reads a one-line flow collection.
type flow struct {
	s    string
	i, n int
}

func (f *flow) space() {
	for f.i < len(f.s) && f.s[f.i] == ' ' {
		f.i++
	}
}

func (f *flow) open() error { return lineErr(f.n, "a flow collection not closed on its line") }

func (f *flow) value() (*Node, error) {
	f.space()
	if f.i >= len(f.s) {
		return nil, f.open()
	}
	switch c := f.s[f.i]; c {
	case '&', '*', '!':
		return nil, lineErr(f.n, "an anchor, alias or tag (&, *, !) is not read")
	case '"', '\'':
		v, end, err := quoted(f.s, f.i, f.n)
		if err != nil {
			return nil, err
		}
		f.i = end
		return &Node{Kind: Scalar, Value: v}, nil
	case '[':
		f.i++
		node := &Node{Kind: List}
		for {
			f.space()
			if f.i < len(f.s) && f.s[f.i] == ']' {
				f.i++
				return node, nil
			}
			v, err := f.value()
			if err != nil {
				return nil, err
			}
			node.List = append(node.List, v)
			if err := f.next(']'); err != nil {
				return nil, err
			}
		}
	case '{':
		f.i++
		node := &Node{Kind: Map, Items: map[string]*Node{}}
		for {
			f.space()
			if f.i < len(f.s) && f.s[f.i] == '}' {
				f.i++
				return node, nil
			}
			k, err := f.key()
			if err != nil {
				return nil, err
			}
			if _, dup := node.Items[k]; dup {
				return nil, lineErr(f.n, "%s: a key given twice", k)
			}
			v := &Node{Kind: Scalar, Null: true}
			f.space()
			if f.i < len(f.s) && f.s[f.i] != ',' && f.s[f.i] != '}' {
				if v, err = f.value(); err != nil {
					return nil, err
				}
			}
			node.Keys, node.Items[k] = append(node.Keys, k), v
			if err := f.next('}'); err != nil {
				return nil, err
			}
		}
	}
	start := f.i
	for f.i < len(f.s) && !strings.ContainsRune(",]}", rune(f.s[f.i])) {
		f.i++
	}
	s := strings.TrimRight(f.s[start:f.i], " ")
	if s == "" {
		return nil, lineErr(f.n, "an empty entry in a flow collection")
	}
	if err := flowText(s, f.n); err != nil {
		return nil, err
	}
	if strings.Contains(s, ": ") || strings.HasSuffix(s, ":") {
		// A mapping of one pair in a list ([a: b]), or not YAML.
		return nil, lineErr(f.n, "a plain value holding \": \"; quote it")
	}
	return plain(s), nil
}

// flowText refuses plain text in a flow collection, a key or a value,
// that YAML reads otherwise: what plainStart refuses, text beginning with
// a colon (there always a value's), or text holding ?, [, ], { or },
// which end plain text there.
func flowText(s string, n int) error {
	if s[0] == ':' {
		return lineErr(n, "%q: plain text beginning %q is not read; quote it", s, ":")
	}
	if err := plainStart(s, n); err != nil {
		return err
	}
	if strings.ContainsAny(s, "?[]{}") {
		return lineErr(n, "%q: plain text in a flow collection holding ?, [, ], { or }; quote it", s)
	}
	return nil
}

// next steps past the comma after an entry, or stops at close.
func (f *flow) next(close byte) error {
	f.space()
	switch {
	case f.i >= len(f.s):
		return f.open()
	case f.s[f.i] == ',':
		f.i++
	case f.s[f.i] != close:
		return lineErr(f.n, "%q where , or %c was expected", f.s[f.i], close)
	}
	return nil
}

// key is a flow mapping's key and the colon after it.
func (f *flow) key() (string, error) {
	if f.i >= len(f.s) {
		return "", f.open()
	}
	var k string
	if c := f.s[f.i]; c == '"' || c == '\'' {
		v, end, err := quoted(f.s, f.i, f.n)
		if err != nil {
			return "", err
		}
		k, f.i = v, end
		f.space()
	} else {
		// A plain key ends at a colon before a space, a flow indicator or
		// the line's end (a:b is one key).
		start := f.i
		for f.i < len(f.s) && f.s[f.i] != ',' && f.s[f.i] != '}' &&
			(f.s[f.i] != ':' || f.i+1 < len(f.s) && strings.IndexByte(" ,[]{}", f.s[f.i+1]) < 0) {
			f.i++
		}
		k = strings.TrimRight(f.s[start:f.i], " ")
		if k == "" {
			return "", lineErr(f.n, "a flow mapping's key missing")
		}
		if err := plainKey(k, f.n); err != nil {
			return "", err
		}
		if err := flowText(k, f.n); err != nil {
			return "", err
		}
	}
	if f.i >= len(f.s) || f.s[f.i] != ':' {
		if f.i >= len(f.s) {
			return "", f.open()
		}
		return "", lineErr(f.n, "%s: a key without a value", k)
	}
	f.i++
	return k, nil
}
