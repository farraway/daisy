package reconcile

import (
	"path"
	"slices"
	"strings"

	"daisy/internal/swarm/declare"
)

// Protected is the paths that match one of the patterns (section 3,
// repos[].protected): an entry ending `/` every path under that
// directory; one without `/` a path whose last element it matches, at any
// depth; any other the whole path.
func Protected(paths, patterns []string) []string {
	var hit []string
	for _, p := range paths {
		for _, pat := range patterns {
			var ok bool
			switch {
			case strings.HasSuffix(pat, "/"):
				ok = strings.HasPrefix(p, pat)
			case !strings.Contains(pat, "/"):
				ok, _ = path.Match(pat, path.Base(p))
			default:
				ok, _ = path.Match(pat, p)
			}
			if ok {
				hit = append(hit, p)
				break
			}
		}
	}
	return hit
}

// ProtectedIn is the paths a worker's change may not touch in r (section
// 3; 7.6, step 3), in paths' order, each once: those matching one of its
// protected patterns, and its files protected by default, each matched
// as written, whole (defaultProtected).
func ProtectedIn(paths []string, r declare.Repo) []string {
	var hit []string
	for _, p := range paths {
		if slices.Contains(defaultProtected(r), p) || len(Protected([]string{p}, r.Protected)) > 0 {
			hit = append(hit, p)
		}
	}
	return hit
}

// defaultProtected is r's files protected whatever its protected list
// says (section 3): its declared dockerfile (decision 162), then its
// test services file, the one services names or compose.test.yaml, so
// that a worker changes neither what the image builds nor what the runs
// beside it are given.
func defaultProtected(r declare.Repo) []string {
	var out []string
	if r.Dockerfile != nil {
		out = append(out, *r.Dockerfile)
	}
	return append(out, r.ServicesPath())
}
