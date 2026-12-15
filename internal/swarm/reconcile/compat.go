package reconcile

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"daisy/internal/metrics"
	"daisy/internal/ops"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/provider"
)

// The readers of old records: what a run, a note or a metrics row
// written by an older Daisy holds that the current one no longer writes,
// each read here so that the main paths read the current format, each
// with the date its format ended. None can be retired while a <state> or
// a forge thread on a live machine still holds a record of that format.
// The stages' old label names are forge's (forge.Current); a run's
// persona read from its argv is provider's (provider.Persona).

// beforeExitMark: the run was launched before the exit mark (its argv
// holding neither exitScript nor attachedExitScript), so that Finished
// reads its end from out.md alone.
func (r Run) beforeExitMark(fs ops.FS) bool {
	argv, _ := fs.ReadFile(filepath.Join(r.Dir, "argv"))
	return !bytes.Contains(argv, []byte(exitScript)) && !bytes.Contains(argv, []byte(attachedExitScript))
}

// beforeRunFolder: the run was launched before the run's folder (section
// 7.8), with no <run>/job, its worker's clone at <run>/work itself.
func (r Run) beforeRunFolder(fs ops.FS) bool {
	_, err := fs.Lstat(filepath.Join(r.Dir, "job"))
	return err != nil
}

// argvPersona is the persona a run launched before its result named one
// (before 2026-11-12) was launched with, read from its argv
// (provider.Persona); ok false when none is read.
func (r Run) argvPersona(fs ops.FS) (name, model, effort string, ok bool) {
	argv, err := fs.ReadFile(filepath.Join(r.Dir, "argv"))
	if err != nil {
		return "", "", "", false
	}
	return provider.Persona(strings.Split(string(argv), "\n"))
}

// unreportedZero: the cost usd, on the result lines of a run launched
// before the persona line, is the 0 that run wrote for a cost its CLI did
// not report (codex's always), where a run now writes `-`.
func unreportedZero(lines []string, usd string) bool {
	_, persona := Has(lines, "persona")
	return !persona && usd == "0"
}

// cachedNote is the notes' part a row recorded before 2026-11-16 held
// its cached input in, `<c> cached input`, which tokens_cached now holds.
var cachedNote = regexp.MustCompile(`^[0-9]+ cached input$`)

// withoutCachedNote is the row's notes without that part once its
// tokens_cached is set.
func withoutCachedNote(r metrics.Row) string {
	if r.TokensCached == "" {
		return r.Notes
	}
	parts := strings.Split(r.Notes, ", ")
	return strings.Join(slices.DeleteFunc(parts, cachedNote.MatchString), ", ")
}

// unlinkedPull is the form a reconciler note named a pull request in
// before 2026-11-14, `<repo>#<n>`, before it linked it.
func unlinkedPull(p forge.Pull) string { return fmt.Sprintf("%s#%d", p.Repo, p.Number) }

// unlinkedDirection is how a direction on p at head began before
// 2026-11-14, its pull request not linked (directionHead).
func unlinkedDirection(owner string, p forge.Pull, head string) string {
	p.URL = ""
	return directionHead(owner, p, head)
}

// roundLimitAgainBefore is the words the round limit's note used each
// time after the first before 2026-11-13, where roundLimitAgain is now.
const roundLimitAgainBefore = "requested changes a second time"
