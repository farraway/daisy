package reconcile

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"daisy/internal/swarm/declare"
)

// A role is named by its constant (declare.Role), never spelt as a
// string where the swarm's code branches on it, so that its traits are
// read where they are declared: a role's name in a string literal of
// this package or the CLI's fails here.
func TestRolesNamedByTheirConstants(t *testing.T) {
	fset := token.NewFileSet()
	for _, dir := range []string{".", "../cmd"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, name, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if s, err := strconv.Unquote(lit.Value); err == nil && slices.Contains(declare.AllRoles, declare.Role(s)) {
						t.Errorf("%s: the role %q spelt as a string", fset.Position(lit.Pos()), s)
					}
				}
				return true
			})
		}
	}
}
