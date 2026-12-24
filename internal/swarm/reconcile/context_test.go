package reconcile

import (
	"slices"
	"testing"
)

// The claim (section 7.6, The input's size; decision 196): a rendered file's
// blocks are its top-level headings outside a fence, named by their
// leading words, with the text before the first heading and the run's
// marker line as `head`; a name met twice sums its blocks; the blocks
// add up to the file. contextLines writes the files' sizes first, then
// each block in the order its name first appears, and Result reads the
// lines back, Calls its calls line.
func TestTallyBlocks(t *testing.T) {
	system := "# Persona\n\nP.\n\n~~~\n# fenced\n~~~\n\n# Prompt part: prompts/a.md\n\nA.\n\n# Repository notes: app\n\nN.\n\n# Prompt part: prompts/b.md\n\nB.\n\n<!-- daisy-swarm system: h -->\n\n# Task\n\nT.\n"
	prompt := "<!-- daisy-swarm prompt: h -->\n\n# Issue #3: Title\n\nI.\n\n# Earlier pull requests\n\nNone.\n"
	names, bytes := tally(system)
	if want := []string{"persona", "prompt-part", "repository-notes", "head", "task"}; !slices.Equal(names, want) {
		t.Errorf("names %v, want %v", names, want)
	}
	want := map[string]int{
		"persona":          len("# Persona\n\nP.\n\n~~~\n# fenced\n~~~\n\n"),
		"prompt-part":      len("# Prompt part: prompts/a.md\n\nA.\n\n") + len("# Prompt part: prompts/b.md\n\nB.\n\n\n"),
		"repository-notes": len("# Repository notes: app\n\nN.\n\n"),
		"head":             len("<!-- daisy-swarm system: h -->\n"),
		"task":             len("# Task\n\nT.\n"),
	}
	sum := 0
	for _, n := range names {
		sum += bytes[n]
		if bytes[n] != want[n] {
			t.Errorf("%s: %d bytes, want %d", n, bytes[n], want[n])
		}
	}
	if sum != len(system) {
		t.Errorf("the blocks add up to %d, the file to %d", sum, len(system))
	}
	for heading, name := range map[string]string{"# Issue #3: Title": "issue", "# Pull request lib#1: x": "pull-request",
		"# Open swarm issues": "open-swarm-issues", "# Follow-ups": "follow-ups", "# -x": "untitled", "# 2 things": "untitled", "#": "untitled"} {
		if got := blockName(heading); got != name {
			t.Errorf("blockName(%q) = %q, want %q", heading, got, name)
		}
	}
	res := resultOf(contextLines(system, prompt)...)
	order, sizes, ok := res.Context()
	if !ok || sizes["system"] != len(system) || sizes["prompt"] != len(prompt) ||
		!slices.Equal(order, []string{"system", "prompt", "persona", "prompt-part", "repository-notes", "head", "task", "issue", "earlier-pull-requests"}) {
		t.Errorf("Context = %v %v %v", order, sizes, ok)
	}
	if sizes["head"] != len("<!-- daisy-swarm system: h -->\n")+len("<!-- daisy-swarm prompt: h -->\n\n") {
		t.Errorf("head %d", sizes["head"])
	}
	if _, ok := res.Calls(); ok || res.Counted() {
		t.Error("calls read from a result with no calls line")
	}
	if n, ok := append(res, string(callsLine(7))).Calls(); n != 7 || !ok {
		t.Errorf("Calls = %d, %v", n, ok)
	}
	if (Result{"context prompt 5", "context system x"}).Measured() {
		t.Error("measured with no readable context system line")
	}
}
