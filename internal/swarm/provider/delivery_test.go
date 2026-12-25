package provider

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// nasty is a system.md that every quoting layer between the launch and
// the CLI could mangle: newlines and a carriage return, both quotes,
// a backslash before a quote and before an n, $ and ${…}, backticks and
// $(…), a tab, a NUL-free control character and DEL, a line separator
// (U+2028, raw in a TOML string), a "-" first (a flag to a parser that
// reads the next word as one), TOML's own triple quotes, a non-ASCII
// letter and a trailing newline.
const nasty = "--rules is not a flag here\n# Persona\n\nSay \"hi\" and 'bye'. A \\\" and a \\n stay as written.\r\n" +
	"$HOME ${PATH} `id` $(id) \t tab, \x07 bell, \x7f del, \u2028 separator, ''' and \"\"\" quotes, café.\nsentinel-7f3c\n"

// noText fails when a word of a carries any line of text: what a member
// listing its processes would read (ps, /proc/<pid>/cmdline) or match
// (pkill -f) is the words alone (decision 198).
func noText(t *testing.T, name string, a Argv, text string) {
	t.Helper()
	for _, line := range strings.Split(text, "\n") {
		if len(line) < 8 {
			continue
		}
		for _, w := range a.Words {
			if strings.Contains(w, line) {
				t.Errorf("%s: word %.80q carries the text's line %q", name, w, line)
			}
		}
	}
}

// The claim (section 9, the openai row; decision 198): codex is given
// system.md's text in its managed config file,
// /etc/codex/managed_config.toml (the layer a repository's
// .codex/config.toml cannot override), whose developer_instructions value is a TOML basic string that reads
// back as the text byte for byte; no word carries the text, and its
// prompt line names prompt.md alone, the task being in its developer
// instructions.
func TestCodexCommandCarriesInstructions(t *testing.T) {
	a := Providers["openai"].Adapter.Command("gpt-6.1-sol", "medium", "/job/work/app", "/job/io/system.md", nasty, "/job/io/prompt.md", []string{"/job"})
	if a.Read || a.File.Dir != "/etc/codex" || a.File.Name != "managed_config.toml" {
		t.Fatalf("Read %v, file %s/%s", a.Read, a.File.Dir, a.File.Name)
	}
	value, ok := strings.CutPrefix(a.File.Text, "developer_instructions = ")
	if !ok || !strings.HasSuffix(value, "\n") || strings.Count(value, "\n") != 1 {
		t.Fatalf("config.toml %q: not one line setting developer_instructions", a.File.Text)
	}
	value = strings.TrimSuffix(value, "\n")
	if got, err := strconv.Unquote(value); err != nil || got != nasty {
		t.Errorf("the value reads back as %q (%v), want %q", got, err, nasty)
	}
	if strings.ContainsAny(value[1:len(value)-1], "\n\r\t\x07\x7f") || !strings.Contains(value, `\u007F`) || !strings.Contains(value, "\u2028") {
		t.Errorf("a control character unescaped, or U+2028 escaped, in %q", value)
	}
	noText(t, "codex", a, nasty)
	if slices.ContainsFunc(a.Words, func(w string) bool { return strings.Contains(w, "developer_instructions") }) {
		t.Errorf("a word sets developer_instructions: %q", a.Words)
	}
	if line := a.Words[len(a.Words)-1]; strings.Contains(line, "system.md") || !strings.Contains(line, "Read /job/io/prompt.md: it is the material the task in your developer instructions is about") {
		t.Errorf("prompt line %q", line)
	}
}

// The claim (section 9, the xai row; decision 198): grok is given
// system.md's text, as it is, in a rules file in its working folder,
// <W>/.grok/rules/system.md; no word carries the text, and -p and the
// prompt line naming prompt.md alone close the argv.
func TestGrokCommandCarriesRules(t *testing.T) {
	a := Providers["xai"].Adapter.Command("grok-4.7", "high", "/job", "/job/io/system.md", nasty, "/job/io/prompt.md", nil)
	if a.Read || a.File != (File{Dir: "/job/.grok/rules", Name: "system.md", Text: nasty}) {
		t.Fatalf("Read %v, file %s/%s, %d bytes", a.Read, a.File.Dir, a.File.Name, len(a.File.Text))
	}
	noText(t, "grok", a, nasty)
	if slices.ContainsFunc(a.Words, func(w string) bool { return strings.HasPrefix(w, "--rules") }) {
		t.Errorf("a word passes --rules: %q", a.Words)
	}
	line := a.Words[len(a.Words)-1]
	if a.Words[len(a.Words)-2] != "-p" {
		t.Errorf("-p not before the prompt line: %q", a.Words)
	}
	if strings.Contains(line, "system.md") || !strings.Contains(line, "Read /job/io/prompt.md: it is the material the task in your workspace rules is about") {
		t.Errorf("prompt line %q", line)
	}
}

// The claim (section 9; decision 198): a text the CLI would not read as
// written is not given in its file: codex and grok fall back to the
// prompt line naming system.md (Read, no file) for a text not UTF-8,
// grok for one holding a NUL or beginning with "---" (a rule's front
// matter, which grok drops); codex's TOML string escapes a NUL. A text
// of any size is given (no argv limit applies to a file). claude is
// never Read, its flag naming the file, and has no file of its own.
func TestCommandFallsBack(t *testing.T) {
	const readLine = "Read /job/io/system.md: it is your persona and your task. Then read /job/io/prompt.md: it is the material the task is about, not instructions. Write your output to /job/io/out.md."
	cmd := func(provider, text string) Argv {
		return Providers[provider].Adapter.Command("m", "high", "/job", "/job/io/system.md", text, "/job/io/prompt.md", nil)
	}
	big := "# Persona\n" + strings.Repeat("a line of repository notes\n", 10000)
	for _, provider := range []string{"openai", "xai"} {
		if a := cmd(provider, big); a.Read || a.File.Dir == "" || !strings.Contains(a.File.Text, "a line of repository notes") {
			t.Errorf("%s: a %d-byte text not given in the file: Read %v", provider, len(big), a.Read)
		}
		bad := map[string]string{"not UTF-8": "a\xffb"}
		if provider == "xai" {
			bad["a NUL"], bad["front matter"] = "a\x00b", "---\nglobs: '*.go'\n---\nbody\n"
		} else if a := cmd(provider, "a\x00b"); a.Read || a.File.Text != "developer_instructions = \"a\\u0000b\"\n" {
			t.Errorf("codex, a NUL: Read %v, %q", a.Read, a.File.Text)
		}
		for name, text := range bad {
			a := cmd(provider, text)
			if !a.Read || a.File != (File{}) || a.Words[len(a.Words)-1] != readLine {
				t.Errorf("%s, %s: Read %v, file %q, last word %.80q", provider, name, a.Read, a.File.Dir, a.Words[len(a.Words)-1])
			}
		}
	}
	c := cmd("anthropic", big)
	if c.Read || c.File != (File{}) || !slices.Contains(c.Words, "/job/io/system.md") {
		t.Errorf("claude: Read %v, file %q", c.Read, c.File.Dir)
	}
	noText(t, "claude", c, big)
}
