package reconcile

import (
	"strings"
	"unicode"

	"daisy/internal/swarm/fence"
)

// contextLines is the sizes of a run's input as its result records them
// (section 7.6, The input's size): `context system <bytes>` and
// `context prompt <bytes>`, the files' sizes, then `context <block>
// <bytes>` for each top-level block of the two (tally), in the order
// each name first appears, system.md's first. The launch writes them
// from Render's text, with the run's first lines, and `swarm metrics
// --backfill` from a run's kept io/system.md and io/prompt.md (measure),
// by this one tally.
func contextLines(system, prompt string) []entry {
	lines := []entry{contextLine("system", len(system)), contextLine("prompt", len(prompt))}
	var names []string
	bytes := map[string]int{}
	for _, text := range []string{system, prompt} {
		ns, bs := tally(text)
		for _, n := range ns {
			if _, seen := bytes[n]; !seen {
				names = append(names, n)
			}
			bytes[n] += bs[n]
		}
	}
	for _, n := range names {
		lines = append(lines, contextLine(n, bytes[n]))
	}
	return lines
}

// tally is a rendered file's bytes by its top-level blocks, in the order
// of their names' first appearance: a block runs from a `# ` heading
// outside a fenced block (Render shifts every heading of a member's or
// a repository's text below `# `, and closes a fence it leaves open) to
// the next, its name blockName of the heading; the lines before the
// first heading and the run's marker line (`<!-- daisy-swarm `) are
// `head`. A name met twice (two prompt parts, two repositories' notes)
// sums its blocks, so the blocks' bytes add up to the file's.
func tally(text string) (names []string, bytes map[string]int) {
	bytes = map[string]int{}
	var fences fence.Scan
	cur := "head"
	for _, line := range strings.SplitAfter(text, "\n") {
		if line == "" {
			continue
		}
		l := strings.TrimSuffix(line, "\n")
		name := cur
		if !fences.Line(l) {
			switch {
			case strings.HasPrefix(l, "# "):
				cur = blockName(l)
				name = cur
			case strings.HasPrefix(l, "<!-- daisy-swarm "):
				name = "head"
			}
		}
		if _, seen := bytes[name]; !seen {
			names = append(names, name)
		}
		bytes[name] += len(line)
	}
	return names, bytes
}

// blockName is a top-level heading's block name: its leading words that
// are letters and hyphens alone, starting with a letter, lower-cased and
// joined by `-`, up to the first word that is not or the first ending in
// `:` (`# Prompt part: <path>` is `prompt-part`, `# Issue #<n>: <title>`
// `issue`, `# Follow-ups` `follow-ups`); `untitled` for a heading with
// none.
func blockName(heading string) string {
	var words []string
	for _, w := range strings.Fields(strings.TrimPrefix(heading, "# ")) {
		word, last := strings.CutSuffix(w, ":")
		if !unicode.IsLetter([]rune(word + "-")[0]) || strings.IndexFunc(word, func(r rune) bool { return !unicode.IsLetter(r) && r != '-' }) >= 0 {
			break
		}
		words = append(words, strings.ToLower(word))
		if last {
			break
		}
	}
	if len(words) == 0 {
		return "untitled"
	}
	return strings.Join(words, "-")
}
