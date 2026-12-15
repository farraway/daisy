package classify

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"daisy/internal/ops"
	"daisy/internal/swarm/mirror"
	"daisy/internal/swarm/state"
)

// appFacts is a head with a root module, two modules below the root
// (one under the root module's path, one under its own), a vendored
// dependency and a directory whose imports were not read.
func appFacts() GoFacts {
	return GoFacts{
		Modules: []GoModule{{"", "example.com/app"}, {"lib", "example.com/lib"}, {"tools", "example.com/app/tools"}},
		Packages: map[string]GoPackage{
			"api":                     {Imports: []string{"example.com/app/store", "net/http"}},
			"cli":                     {Imports: []string{"example.com/app/api"}},
			"legacy":                  {Unread: true},
			"lib":                     {},
			"report":                  {Imports: []string{"example.com/lib"}},
			"store":                   {Imports: []string{"fmt"}, TestImports: []string{"example.com/app/testutil", "testing"}},
			"testutil":                {},
			"tools/gen":               {},
			"vendor/github.com/dep/x": {},
			"web":                     {Imports: []string{"github.com/dep/x"}},
		},
	}
}

func fail(pkg string) string { return "FAIL\t" + pkg + "\t0.012s\n" }

const (
	appStore    = "example.com/app/store"
	appAPI      = "example.com/app/api"
	appWeb      = "example.com/app/web"
	appTestutil = "example.com/app/testutil"
)

// Section 7.9, The classification: a failure whose output names a
// failing package the change touches (by its directory, below it or
// above it, by its imports, its test files' included, or by lying
// outside the root module) is never classified, whatever signature the
// output holds; nor is a Go head's output that names no failing
// package (go test -json, gotestsum, a prefixer's lines, a dependency
// step: the head holds a go.mod, a go.work or a .go file); any other is
// classified when it is in untouched packages (the step having ended by
// itself) or holds a signature.
func TestClassify(t *testing.T) {
	rootPkg := appFacts()
	rootPkg.Packages[""] = GoPackage{}
	work := appFacts()
	work.Workspaces = []string{""}
	workBelow := appFacts()
	workBelow.Workspaces = []string{"web"}
	noRoot := appFacts()
	noRoot.Modules = noRoot.Modules[1:]
	unreadBelow := appFacts()
	unreadBelow.Modules[2].Path = ""
	unreadLib := appFacts()
	unreadLib.Modules[1].Path = ""
	unreadLibSub := appFacts()
	unreadLibSub.Modules[1].Path = ""
	unreadLibSub.Packages["lib/sub"] = GoPackage{Imports: []string{"example.com/app/store"}}
	unreadLibSub.Packages["report"] = GoPackage{Imports: []string{"example.com/lib/sub"}}
	shadow := appFacts()
	shadow.Modules = append(shadow.Modules, GoModule{"other", "example.com/app/extra"})
	shadow.Packages["extra"] = GoPackage{}
	shadow.Packages["other"] = GoPackage{}
	sub := appFacts()
	sub.Submodules = []string{"ext/sub", "third_party/foo"}
	sub.Packages["api"] = GoPackage{Imports: []string{"example.com/app/ext/sub/pkg"}}
	sub.Packages["report"] = GoPackage{Imports: []string{"example.com/foo/x"}}
	vendors := appFacts()
	vendors.Workspaces = []string{"ws"}
	vendors.Packages["tools/vendor/github.com/dep/y"] = GoPackage{}
	vendors.Packages["ws/vendor/github.com/dep/w"] = GoPackage{}
	vendors.Packages["api"] = GoPackage{Imports: []string{"github.com/dep/y"}}
	vendors.Packages["report"] = GoPackage{Imports: []string{"github.com/dep/w"}}
	libSub := appFacts()
	libSub.Packages["lib/sub"] = GoPackage{}
	libSub.Packages["api"] = GoPackage{Imports: []string{"example.com/lib/sub"}}
	unreadAt := appFacts()
	unreadAt.Modules[2].Path = ""
	unreadAt.Packages["tools"] = GoPackage{}
	replaced := appFacts()
	replaced.Replaces = []GoModule{{"tools", "example.com/x"}}
	replaced.Packages["api"] = GoPackage{Imports: []string{"example.com/x/gen"}}
	linked := appFacts()
	linked.Links = map[string]string{"alias": "store", "far": "alias"}
	linked.Packages["web"] = GoPackage{Imports: []string{"example.com/app/alias"}}
	linked.Packages["api"] = GoPackage{Imports: []string{"example.com/app/far/sub"}}
	linked.Packages["store/sub"] = GoPackage{}
	unreadRoot := appFacts()
	unreadRoot.Modules[0].Path = ""
	deleted := appFacts()
	deleted.Packages["api"] = GoPackage{Imports: []string{"example.com/app/old", "example.com/app/old/sub"}}
	storeGo := []string{"store/store.go"}
	refused := "    store_test.go:12: dial tcp 127.0.0.1:27017: connect: connection refused\n"
	for _, tc := range []struct {
		name     string
		out      string
		changed  []string
		facts    GoFacts
		timedOut bool
		want     Classification
	}{
		{"a touched package's connection refused", "--- FAIL: TestFind (5.00s)\n" + refused + "FAIL\n" + fail(appStore), storeGo, appFacts(), false, Classification{}},
		{"a timeout naming a touched FAIL", fail(appStore) + "--- FAIL: TestSlow\n    slow_test.go:3: read tcp: i/o timeout\n", storeGo, appFacts(), true, Classification{}},
		{"an untouched package", fail(appWeb), storeGo, appFacts(), false, Classification{Untouched: []string{appWeb}}},
		{"untouched packages and a signature", fail(appWeb) + "too many open files\n" + fail(appTestutil), storeGo, appFacts(), false, Classification{Untouched: []string{appWeb, appTestutil}, Signature: "too many open files"}},
		{"a package failing twice, named once", fail(appWeb) + fail(appWeb), storeGo, appFacts(), false, Classification{Untouched: []string{appWeb}}},
		{"one touched among untouched, with a signature", fail(appWeb) + refused + fail(appAPI), storeGo, appFacts(), false, Classification{}},
		{"touched by its directory", fail(appStore), storeGo, appFacts(), false, Classification{}},
		{"touched by an import", fail(appAPI), storeGo, appFacts(), false, Classification{}},
		{"touched through two imports", fail("example.com/app/cli") + refused, storeGo, appFacts(), false, Classification{}},
		{"touched by a test file's import", fail(appStore) + refused, []string{"testutil/util.go"}, appFacts(), false, Classification{}},
		{"a test file's import does not pass to an importer", fail(appAPI), []string{"testutil/util.go"}, appFacts(), false, Classification{Untouched: []string{appAPI}}},
		{"touched below its directory", fail(appStore), []string{"store/testdata/a.json"}, appFacts(), false, Classification{}},
		{"touched above its directory", fail(appWeb), []string{"go.sum"}, appFacts(), false, Classification{}},
		{"the root package touched by every change", fail("example.com/app") + refused, []string{"web/web.go"}, rootPkg, false, Classification{}},
		{"a sibling directory does not touch", fail(appWeb), []string{"webs/a.go", "we/b.go"}, appFacts(), false, Classification{Untouched: []string{appWeb}}},
		{"outside the root module", fail("example.com/other/pkg") + refused, storeGo, appFacts(), false, Classification{}},
		{"a module below the root, under the root's path", fail("example.com/app/tools/gen") + refused, storeGo, appFacts(), false, Classification{}},
		{"a module below the root, under its own path", fail("example.com/lib") + refused, storeGo, appFacts(), false, Classification{}},
		{"a module below the root, its path not read", fail("example.com/app/tools/gen") + refused, storeGo, unreadBelow, false, Classification{}},
		{"importing a package the change deletes", "api/api.go:3:8: no required module provides package example.com/app/old\n" + "FAIL\texample.com/app/api [setup failed]\n", []string{"old/old.go"}, deleted, false, Classification{}},
		{"importing a package below a directory the change deletes", "FAIL\texample.com/app/api [setup failed]\n", []string{"old/sub/x.go"}, deleted, false, Classification{}},
		{"importing a package the change moves away", "FAIL\texample.com/app/api [setup failed]\n", []string{"old/old.go", "new/old.go"}, deleted, false, Classification{}},
		{"a deletion elsewhere does not touch", "FAIL\texample.com/app/web\t0.1s\n", []string{"old/old.go"}, deleted, false, Classification{Untouched: []string{appWeb}}},
		{"a module below the root, its path not read, imported", fail("example.com/app/report"), []string{"lib/lib.go"}, unreadLib, false, Classification{}},
		{"a module below the root, its path not read, touched below by an import", fail("example.com/app/report"), storeGo, unreadLibSub, false, Classification{}},
		{"a module below the root, its path not read, a package without imports", fail(appTestutil), []string{"lib/lib.go"}, unreadLib, false, Classification{Untouched: []string{appTestutil}}},
		{"a module below the root, its path not read, untouched", fail(appWeb), storeGo, unreadLib, false, Classification{Untouched: []string{appWeb}}},
		{"a module below the root under a root package's path", fail("example.com/app/extra") + refused, storeGo, shadow, false, Classification{}},
		{"imported from a module below the root", fail("example.com/app/report"), []string{"lib/lib.go"}, appFacts(), false, Classification{}},
		{"imported from vendor", fail(appWeb), []string{"vendor/github.com/dep/x/x.go"}, appFacts(), false, Classification{}},
		{"a directory the head lacks is not touched from above", fail(appWeb), []string{"lib/lib.go"}, appFacts(), false, Classification{Untouched: []string{appWeb}}},
		{"imported from a module's vendor directory", fail(appAPI), []string{"tools/vendor/github.com/dep/y/y.go"}, vendors, false, Classification{}},
		{"imported from a go.work's vendor directory", fail("example.com/app/report"), []string{"ws/vendor/github.com/dep/w/w.go"}, vendors, false, Classification{}},
		{"a submodule the change moves, imported below it", fail(appAPI) + refused, []string{"ext/sub"}, sub, false, Classification{}},
		{"a submodule the change moves, imported by another path", fail("example.com/app/report") + refused, []string{"third_party/foo"}, sub, false, Classification{}},
		{"a package in a submodule", fail("example.com/app/ext/sub/pkg") + refused, storeGo, sub, false, Classification{}},
		{"a submodule the change leaves", fail(appAPI), storeGo, sub, false, Classification{Untouched: []string{appAPI}}},
		{"a submodule the change leaves, an importer elsewhere", fail(appWeb), storeGo, sub, false, Classification{Untouched: []string{appWeb}}},
		{"imported from a package of a module below the root", fail(appAPI), []string{"lib/sub/x.go"}, libSub, false, Classification{}},
		{"an untouched package's build failed", "FAIL\texample.com/app/web [build failed]\n", storeGo, appFacts(), false, Classification{Untouched: []string{appWeb}}},
		{"the root package, nothing changed", fail("example.com/app"), nil, rootPkg, false, Classification{Untouched: []string{"example.com/app"}}},
		{"a module below the root at its own directory, its path not read", fail("example.com/app/tools") + refused, storeGo, unreadAt, false, Classification{}},
		{"imported through a replace", fail(appAPI), []string{"tools/gen/gen.go"}, replaced, false, Classification{}},
		{"a replace the change leaves", fail(appAPI), storeGo, replaced, false, Classification{Untouched: []string{appAPI}}},
		{"imported through a link to a directory", fail(appWeb), storeGo, linked, false, Classification{}},
		{"imported through a link to a link", fail(appAPI), []string{"store/sub/x.go"}, linked, false, Classification{}},
		{"a link the change leaves", fail(appWeb), []string{"testutil/u.go"}, linked, false, Classification{Untouched: []string{appWeb}}},
		{"a go.work at the root", fail(appWeb) + refused, storeGo, work, false, Classification{}},
		{"a go.work above the package", fail(appWeb) + refused, storeGo, workBelow, false, Classification{}},
		{"a go.work elsewhere", fail(appTestutil), storeGo, workBelow, false, Classification{Untouched: []string{appTestutil}}},
		{"no root module", fail(appWeb) + refused, storeGo, noRoot, false, Classification{}},
		{"the root module's path not read", fail(appWeb) + refused, storeGo, unreadRoot, false, Classification{}},
		{"a package not at the head", fail("example.com/app/gone") + refused, storeGo, appFacts(), false, Classification{}},
		{"a package whose imports were not read", fail("example.com/app/legacy") + refused, storeGo, appFacts(), false, Classification{}},
		{"another language's output naming no package, a signature", "store/store.go\nwrite tcp 10.0.0.2:5432: i/o timeout\n", storeGo, GoFacts{}, false, Classification{Signature: "i/o timeout"}},
		{"Go's output naming no failing package, a signature", "store/store.go\nwrite tcp 10.0.0.2:5432: i/o timeout\n", storeGo, appFacts(), false, Classification{}},
		{"go test -json names no failing package", `{"Action":"output","Package":"example.com/app/store","Output":"    store_test.go:12: dial tcp: connection refused\n"}` + "\n" + `{"Action":"output","Package":"example.com/app/store","Output":"FAIL\texample.com/app/store\t0.012s\n"}` + "\n" + `{"Action":"fail","Package":"example.com/app/store","Elapsed":0.012}` + "\n", storeGo, appFacts(), false, Classification{}},
		{"gotestsum names no failing package", "=== FAIL: store TestFind (0.00s)\n    store_test.go:12: dial tcp: connection refused\n\nDONE 3 tests, 1 failure in 0.512s\n", storeGo, appFacts(), false, Classification{}},
		{"a prefixed FAIL line names no failing package", "app-1  | --- FAIL: TestFind (5.00s)\napp-1  | " + refused + "app-1  | FAIL\texample.com/app/store\t0.012s\n", storeGo, appFacts(), false, Classification{}},
		{"a Go head's dependency step names no failing package", "go: example.com/dep@v1.0.0: Get \"https://proxy.golang.org/example.com/dep/@v/v1.0.0.zip\": dial tcp 10.0.0.9:443: i/o timeout\n", storeGo, appFacts(), false, Classification{}},
		{"a head of go.mod alone is Go's", "write tcp 10.0.0.2:5432: i/o timeout\n", storeGo, GoFacts{Modules: []GoModule{{"", "example.com/app"}}}, false, Classification{}},
		{"a head of a go.work alone is Go's", "write tcp 10.0.0.2:5432: i/o timeout\n", storeGo, GoFacts{Workspaces: []string{""}}, false, Classification{}},
		{"a head of a .go file alone is Go's", "write tcp 10.0.0.2:5432: i/o timeout\n", storeGo, GoFacts{Packages: map[string]GoPackage{"": {}}}, false, Classification{}},
		{"a signature in a passing test's own output", "=== RUN   TestDial\n    dial_test.go:9: want connection refused\n--- PASS: TestDial (0.00s)\nok  \texample.com/app/web\t0.1s\n" + fail(appTestutil), storeGo, appFacts(), false, Classification{Untouched: []string{appTestutil}, Signature: "connection refused"}},
		{"no failing package, no signature", "store/store.go: not formatted\n", storeGo, appFacts(), false, Classification{}},
		{"a timeout in untouched packages alone", fail(appWeb), storeGo, appFacts(), true, Classification{}},
		{"a timeout in untouched packages, a signature", fail(appWeb) + refused, storeGo, appFacts(), true, Classification{Signature: "connection refused"}},
		{"a timeout naming no package, a signature, another language's", "=== RUN TestMongo\nserver selection error: context deadline exceeded\n", storeGo, GoFacts{}, true, Classification{Signature: "server selection error"}},
		{"a timeout naming no package, a signature, Go's", "=== RUN TestMongo\nserver selection error: context deadline exceeded\n", storeGo, appFacts(), true, Classification{}},
		{"another language's FAIL line is no package", fail(appStore) + refused, storeGo, GoFacts{}, false, Classification{Signature: "connection refused"}},
		{"another language without a signature", "FAIL\tsrc/a.test.js\n", storeGo, GoFacts{}, false, Classification{}},
		{"the earliest signature", "Too many open files\nnetwork not found\n", storeGo, GoFacts{}, false, Classification{Signature: "too many open files"}},
		{"a FAIL line ending CRLF", "FAIL\texample.com/app/web\r\nFAIL\r\n", storeGo, appFacts(), false, Classification{Untouched: []string{appWeb}}},
		{"a FAIL line with no line end", refused + strings.TrimSuffix(fail(appStore), "\n"), storeGo, appFacts(), false, Classification{}},
	} {
		if got := Classify([]byte(tc.out), tc.changed, tc.facts, tc.timedOut); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
		if tc.want.Classified() && !MayClassify([]byte(tc.out)) {
			t.Errorf("%s: MayClassify false for an output Classify classifies", tc.name)
		}
	}
	for _, out := range []string{"", "store/store.go: not formatted\n", "--- FAIL: TestFind (0.00s)\nFAIL\n", "    FAIL\texample.com/app/store\n", "FAIL example.com/app/store\n", "connection refuse\n"} {
		if MayClassify([]byte(out)) {
			t.Errorf("MayClassify(%q): true for an output with no FAIL<tab> line and no signature", out)
		}
	}
}

// A failing package is read from a line `FAIL<tab><import path>`, with
// or without a time or a bracketed note, and from no other line: a
// touched package's line read holds back the untouched one and the
// signature beside it.
func TestClassifyFailLines(t *testing.T) {
	for _, tc := range []struct {
		line string
		read bool
	}{
		{"FAIL\texample.com/app/store\t0.012s", true},
		{"FAIL\texample.com/app/store [build failed]", true},
		{"FAIL\texample.com/app/store [setup failed]", true},
		{"FAIL\texample.com/app/store", true},
		{"FAIL\texample.com/app/store\t0.012s\r", true},
		{"FAIL\texample.com/app/store\r", true},
		{"FAIL", false},
		{"FAIL\t", false},
		{"--- FAIL: TestFind (0.00s)", false},
		{"    FAIL\texample.com/app/store\t0.012s", false},
		{"FAIL example.com/app/store", false},
		{"fail\texample.com/app/store", false},
		{"xFAIL\texample.com/app/store", false},
		{"ok  \texample.com/app/store\t0.012s", false},
	} {
		got := Classify([]byte("connection refused\n"+fail(appWeb)+tc.line+"\n"), []string{"store/store.go"}, appFacts(), false)
		want := Classification{Untouched: []string{appWeb}, Signature: "connection refused"}
		if tc.read {
			want = Classification{}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %+v, want %+v", tc.line, got, want)
		}
	}
}

// The five signatures, matched ignoring case anywhere in the whole
// output, and nothing near them (another language's output, which names
// no failing package).
func TestClassifySignatures(t *testing.T) {
	for _, tc := range []struct{ out, want string }{
		{"dial tcp: i/o timeout", "i/o timeout"},
		{"I/O TIMEOUT", "i/o timeout"},
		{"server selection error: context deadline exceeded", "server selection error"},
		{"Server Selection Error", "server selection error"},
		{"connect: connection refused", "connection refused"},
		{"Connection refused", "connection refused"},
		{"Error response from daemon: network not found", "network not found"},
		{"Network Not Found", "network not found"},
		{"accept4: too many open files", "too many open files"},
		{"Too many open files", "too many open files"},
		{"xconnection refusedx", "connection refused"},
		{"i/o  timeout", ""},
		{"io timeout", ""},
		{"i/o time out", ""},
		{"server selection", ""},
		{"server-selection error", ""},
		{"connection refuse", ""},
		{"connection-refused", ""},
		{"connection\nrefused", ""},
		{"network not-found", ""},
		{"network notfound", ""},
		{"networK not found", ""},
		{"too many open file", ""},
		{"too many  open files", ""},
		{"", ""},
	} {
		got := Classify([]byte(tc.out), []string{"store/store.go"}, GoFacts{}, false)
		if got.Signature != tc.want || got.Untouched != nil {
			t.Errorf("%q: %+v, want signature %q", tc.out, got, tc.want)
		}
	}
}

// `check rerun`'s reason (section 7.9): the untouched packages, the
// signature, or both separated by "; ".
func TestClassificationReason(t *testing.T) {
	for _, tc := range []struct {
		c    Classification
		want string
	}{
		{Classification{Untouched: []string{appWeb, appTestutil}}, "untouched packages example.com/app/web, example.com/app/testutil"},
		{Classification{Signature: "i/o timeout"}, `signature "i/o timeout"`},
		{Classification{Untouched: []string{appWeb}, Signature: "i/o timeout"}, `untouched packages example.com/app/web; signature "i/o timeout"`},
		{Classification{}, ""},
	} {
		if got := tc.c.Reason(); got != tc.want {
			t.Errorf("%+v: %q, want %q", tc.c, got, tc.want)
		}
	}
}

// fakeTree is an ops.Fake whose git answers `ls-tree -r -t -z <commit>
// -- .` and `cat-file blob <object>` in the mirror m from files, each
// path's mode and content (a mode 040000 a tree, 160000 a submodule).
func fakeTree(m, commit string, files map[string][2]string) *ops.Fake {
	return &ops.Fake{ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
		switch {
		case dir != m || name != "git":
		case reflect.DeepEqual(args, []string{"ls-tree", "-r", "-t", "-z", commit, "--", "."}):
			var b strings.Builder
			for p, f := range files {
				typ := map[string]string{"040000": "tree", "160000": "commit"}[f[0]]
				if typ == "" {
					typ = "blob"
				}
				b.WriteString(f[0] + " " + typ + " obj:" + p + "\t" + p + "\x00")
			}
			return []byte(b.String()), nil, nil
		case len(args) == 3 && args[0] == "cat-file" && args[1] == "blob" && strings.HasPrefix(args[2], "obj:"):
			if f, ok := files[strings.TrimPrefix(args[2], "obj:")]; ok {
				return []byte(f[1]), nil, nil
			}
		}
		return nil, []byte("fatal: no such thing"), errors.New("exit status 128")
	}}
}

// The facts are read from the head's tree in the mirror: each go.mod's
// module path, each go.work's directory, and each directory's imports
// from every .go file whatever its build tags (Go's parser, imports
// only), its test files' apart; a file whose imports cannot be read
// marks its directory.
func TestGoFacts(t *testing.T) {
	state := state.Dir(t.TempDir())
	g := mirror.Git{State: state}
	m := g.Mirror("app")
	files := map[string][2]string{
		"go.mod":               {"100644", "// the app\nmodule example.com/app // its path\n\ngo 1.27\n\nreplace example.com/x v1.2.0 => ./tools // local\nreplace example.com/far => example.com/fork v1.0.0\nreplace (\n\t\"example.com/y\" => ../outside\n\texample.com/z => ./odd/\r\n)\nreplace(\n\texample.com/self => .\n)\n"},
		"go.work":              {"100644", "go 1.27\n\nuse .\n\nreplace example.com/w => ./web\n"},
		"alias":                {"120000", "store"},
		"up":                   {"120000", "../elsewhere"},
		"abs":                  {"120000", "/srv/x"},
		"web/back":             {"120000", "../tools/./gen"},
		"main.go":              {"100644", "package main\n\nimport \"os\"\n"},
		"README.md":            {"100644", "import \"nothing\"\n"},
		"store":                {"040000", ""},
		"store/store.go":       {"100644", "package store\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n"},
		"store/store_linux.go": {"100755", "//go:build linux\n\npackage store\n\nimport \"golang.org/x/sys/unix\"\nimport \"fmt\"\n"},
		"store/store_test.go":  {"100644", "package store_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/app/store\"\n\tu \"example.com/app/testutil\"\n)\n"},
		"api":                  {"040000", ""},
		"api/api.go":           {"100644", "package api\n\nimport _ \"embed\"\nimport \"example.com/app/store\"\n\nfunc f() { this is not go }\n"},
		"broken":               {"040000", ""},
		"broken/broken.go":     {"100644", "packag broken\n"},
		"link":                 {"040000", ""},
		"link/l.go":            {"120000", "../api/api.go"},
		"web":                  {"040000", ""},
		"web/testdata":         {"040000", ""},
		"web/testdata/x.go":    {"100644", "package x\n\nimport \"net/http\"\n"},
		"tools":                {"040000", ""},
		"tools/go.mod":         {"100644", "module \"example.com/app/tools\"\n\nreplace example.com/app => ..\n"},
		"tools/gen":            {"040000", ""},
		"tools/gen/gen.go":     {"100644", "package gen\n"},
		"odd":                  {"040000", ""},
		"odd/go.mod":           {"100644", "go 1.27\n"},
		"block":                {"040000", ""},
		"block/go.mod":         {"100644", "module (\n\t// the block's\n\t\"example.com/block\" // path\n)\r\n"},
		"linked":               {"040000", ""},
		"linked/go.mod":        {"120000", "../go.mod"},
		"ext":                  {"040000", ""},
		"ext/sub":              {"160000", ""},
	}
	g.O = fakeTree(m, "abc123", files)
	got, err := ReadGoFacts(g, "app", "abc123")
	if err != nil {
		t.Fatal(err)
	}
	want := GoFacts{
		Modules:    []GoModule{{"", "example.com/app"}, {"block", "example.com/block"}, {"linked", ""}, {"odd", ""}, {"tools", "example.com/app/tools"}},
		Workspaces: []string{""},
		Submodules: []string{"ext/sub"},
		Replaces:   []GoModule{{"", "example.com/app"}, {"", "example.com/self"}, {"odd", "example.com/z"}, {"tools", "example.com/x"}, {"web", "example.com/w"}},
		Links:      map[string]string{"alias": "store", "web/back": "tools/gen"},
		Packages: map[string]GoPackage{
			"":             {Imports: []string{"os"}},
			"api":          {Imports: []string{"embed", "example.com/app/store"}},
			"broken":       {Unread: true},
			"link":         {Unread: true},
			"store":        {Imports: []string{"fmt", "golang.org/x/sys/unix", "strings"}, TestImports: []string{"example.com/app/store", "example.com/app/testutil", "testing"}},
			"tools/gen":    {},
			"web/testdata": {Imports: []string{"net/http"}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("facts\n%+v\nwant\n%+v", got, want)
	}
	if _, err := ReadGoFacts(g, "app", "def456"); err == nil || !strings.Contains(err.Error(), "ls-tree") {
		t.Errorf("an unread tree: %v", err)
	}
	delete(files, "main.go")
	files["store/store.go"] = [2]string{"100644", "package store\n"}
	for _, bad := range []string{"obj:store/store.go", "obj:tools/go.mod"} {
		g.O = &ops.Fake{ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
			if args[0] == "cat-file" && args[2] == bad {
				return nil, []byte("fatal: bad object"), errors.New("exit status 128")
			}
			return fakeTree(m, "abc123", files).Exec(dir, name, args...)
		}}
		if _, err := ReadGoFacts(g, "app", "abc123"); err == nil || !strings.Contains(err.Error(), "cat-file blob "+bad) {
			t.Errorf("an unread %s: %v", bad, err)
		}
	}
}
