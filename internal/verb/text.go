package verb

import (
	"fmt"
	"io"
)

// Plural is n and the noun for it: one for 1, many otherwise.
func Plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Partial is a sum over the k of n rows that have the value, in format:
// `—` for none, the sum and (k/n) for some, as `daisy metrics` prints it.
func Partial[T any](sum *T, format string, k, n int) string {
	switch {
	case sum == nil:
		return "—"
	case k < n:
		return fmt.Sprintf(format+" (%d/%d)", *sum, k, n)
	}
	return fmt.Sprintf(format, *sum)
}

// Secret is check-secrets' line for one variable: the first eight
// characters of v, or that it is not configured.
func Secret(out io.Writer, label, v string) {
	if v == "" {
		fmt.Fprintf(out, "⚠️  %s: Not configured\n", label)
		return
	}
	fmt.Fprintf(out, "✅ %s: %s...\n", label, string([]rune(v)[:min(8, len([]rune(v)))]))
}
