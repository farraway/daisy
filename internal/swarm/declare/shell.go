package declare

import (
	"regexp"
	"strings"
)

var safeWord = regexp.MustCompile(`^[A-Za-z0-9_./:=@%+,-]+$`)

// ShellLine is argv as one shell line, each word that is not plainly safe
// in single quotes.
func ShellLine(argv []string) string {
	q := make([]string, len(argv))
	for i, a := range argv {
		if safeWord.MatchString(a) {
			q[i] = a
		} else {
			q[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(q, " ")
}
