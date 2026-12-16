package reconcile

import (
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/lifecycle"
)

var updateResults = flag.Bool("update-results", false, "rewrite testdata/results from the records below")

// resultRecords are representative results (section 2), each as the
// groups of entries its writers append, in order, made by the keys as the
// writers make them: a member's run of each
// kind, a merge check, a main check, and the records of older Daisy
// builds the readers still take (compat.go and lifecycle.Renamed). The golden
// test pins the file's bytes they make and what each is read as.
var resultRecords = []struct {
	name   string
	groups [][]entry
}{
	{"worker-posted", [][]entry{
		{keyLabel.line("swarm:plan-accepted"), keyStart.line("aaa111"), branchLine("swarm/7-1", "app")},
		{servicesKey("worker", "refused").line("no compose file")},
		{keyStarted.line("2026-12-01T10:00:00Z"), keyDeadline.line("2026-12-01T11:00:00Z")},
		{credentialLine("claude", "slot", "2"), keyPersona.line("claude", "opus", "high")},
		{keyRelabelled.line("swarm:plan-accepted", "swarm:in-progress")},
		{keyWarned.line("2026-12-01T10:48:00Z")},
		{keyExited.line("0", "2026-12-01T10:50:00.123456789Z")},
		{costLine("1.25", 120000, 3400, 31, "90000")},
		{keyFetched.line("bbb222")},
		{stepKey("deps", "started").line("2026-12-01T10:51:00Z"), stepKey("deps", "deadline").line("2026-12-01T11:01:00Z")},
		{stepKey("deps", "exited").line("0").at("2026-12-01T10:52:00Z")},
		{servicesKey("check", "up").line("db cache")},
		{stepKey("check", "started").line("2026-12-01T10:52:00Z"), stepKey("check", "deadline").line("2026-12-01T11:02:00Z")},
		{stepKey("check", "exited").line("0").at("2026-12-01T10:55:00Z")},
		{servicesKey("check", "down").line()},
		{keyPushed.line("bbb222")},
		{artifactKey("shot.png", "attached").line("https://forge.example.net/attachments/1")},
		{artifactKey("wide.png", "not attached").line("too large")},
		{artifactKey(strconv.Quote("x y.png"), "skipped").line("not a name the collection reads")},
		{keyCreatedPR.line("12")},
		{keyRelabelled.line("swarm:in-progress", "swarm:review-0-ready")},
		{keyRecorded.line()},
		{keyOutcome.line("posted"), keyCollected.line()},
	}},
	{"worker-rerun", [][]entry{
		{keyLabel.line("swarm:changes-requested"), keyStart.line("ccc333"), branchLine("swarm/7-2", "app"), keyUnpushed.line("ccc333")},
		{keyStarted.line("2026-12-02T09:00:00Z"), keyDeadline.line("2026-12-02T10:00:00Z")},
		{credentialLine("codex", "env", "OPENAI_API_KEY"), keyPersona.line("codex", "gpt-5", "medium")},
		{keyExited.line("0", "2026-12-02T09:30:00.5Z")},
		{costLine("-", 5000, 700, 4, "")},
		{keyFetchFailed.line("cannot read <state>/runs/7-worker-2/job/work/app")},
		{keyFetched.line("ddd444")},
		{stepKey("deps", "started").line("2026-12-02T09:31:00Z")},
		{stepKey("deps", "exited").line("0").at("2026-12-02T09:32:00Z")},
		{stepKey("check", "started").line("2026-12-02T09:32:00Z")},
		{stepKey("check", "exited").line("2").at("2026-12-02T09:40:00Z")},
		{keyRerun.line("environment: no space left on device")},
		{stepKey("check", "started").line("2026-12-02T09:41:00Z"), stepKey("check", "deadline").line("2026-12-02T09:51:00Z")},
		{stepKey("check", "timeout").line().at("2026-12-02T09:51:00Z")},
		{keyFailed.line("check environment: no space left on device")},
		{keyKept.line("refs/swarm-runs/7-worker-2")},
		{keyRecorded.line()},
		{keyOutcome.line("failed"), keyCollected.line()},
	}},
	{"reviewer-stale", [][]entry{
		{keyLabel.line("swarm:review-1-ready"), keyStart.line("eee555"), keyRound.line("2")},
		{keyStarted.line("2026-12-03T08:00:00Z"), keyDeadline.line("2026-12-03T08:30:00Z")},
		{credentialLine("grok", "env", "XAI_API_KEY"), keyPersona.line("grok", "grok-4.7", "high")},
		{keyExited.line("0", "2026-12-03T08:20:00Z")},
		{keyStale.line("fff666")},
		{keyRecorded.line()},
		{keyOutcome.line("stale"), keyCollected.line()},
	}},
	{"owner-question", [][]entry{
		{keyStart.line("app", "111aaa"), keyStart.line("lib", "222bbb"), keyNotesBase.line("333ccc"), keyResource.line("lib", "222bbb")},
		{keyLabel.line("swarm:proposal-posted"), keyQuestion.line(), keyFollowUps.line("#3 #4")},
		{keyStarted.line("2026-12-04T07:00:00Z"), keyDeadline.line("2026-12-04T07:20:00Z")},
		{credentialLine("claude", "slot", "1"), keyPersona.line("claude", "sonnet", "low")},
		{keyExited.line("1", "2026-12-04T07:10:00Z")},
		{keyFailed.line("exit 1")},
		{notesUnchanged},
		{keyFlagged.line("swarm:question")},
		{keyRecorded.line()},
		{keyOutcome.line("question"), keyCollected.line()},
	}},
	{"qa-batch", [][]entry{
		{keyStart.line("app", "444ddd"), keyPropose.line("2")},
		{keyStarted.line("2026-12-05T06:00:00Z"), keyDeadline.line("2026-12-05T06:40:00Z")},
		{credentialLine("claude", "slot", "1"), keyPersona.line("claude", "opus", "high")},
		{keyTimeout.line("2026-12-05T06:40:00Z")},
		{keyFault.line("provider: overloaded\nretry later")},
		{keyCreating.line("1")},
		{createdLine(1, 21)},
		{keyRecorded.line()},
		{keyOutcome.line("fault"), keyCollected.line()},
	}},
	{"merge-check", [][]entry{
		{mergeLine{"app", "555eee", "666fff", "777aaa"}.entry(), keyTree.line("888bbb")},
		{stepKey("check", "started").line("2026-12-06T05:00:00Z"), stepKey("check", "deadline").line("2026-12-06T05:10:00Z")},
		{stepKey("check", "exited").line("0").at("2026-12-06T05:05:00Z")},
		{keyPassed.line()},
		{keyCollected.line()},
	}},
	{"main-check", [][]entry{
		{mainLine{"app", "999ccc", "aaa000"}.entry()},
		{stepKey("check", "started").line("2026-12-07T04:00:00Z")},
		{stepKey("check", "exited").line("1").at("2026-12-07T04:05:00Z")},
		{keyRed.line()},
		{keyFailed.line("main check: exit 1")},
		{keyCollected.line()},
	}},
	{"launch-failed", [][]entry{
		{keyLabel.line("swarm:plan-accepted"), keyStart.line("bbb000"), branchLine("swarm/8-1", "app")},
		{keyLaunchFailed.line("2026-12-08T03:00:00.000000001Z"), keyFault.line("launch: docker: not found")},
		{keyOutcome.line("fault"), keyCollected.line()},
	}},
	{"abandoned", [][]entry{
		{keyLabel.line("swarm:review-0-ready"), keyStart.line("ccc000"), keyRound.line("1")},
		{keyStarted.line("2026-12-09T02:00:00Z")},
		{keyAbandoned.line("2026-12-09T03:00:00Z")},
		{keyOutcome.line("abandoned"), keyCollected.line()},
	}},
	// Before the stages' rename (lifecycle.Renamed), the persona line, the
	// deadline line and the end line's fraction: an attached run of an
	// older build, its unreported cost written 0.
	{"old-format", [][]entry{
		{keyLabel.line("swarm:planning"), keyStart.line("ddd000")},
		{keyStarted.line("2026-11-01T01:00:00Z")},
		{keyExited.line("0", "2026-11-01T01:30:00Z")},
		{costLine("0", 800, 90, 3, "")},
		{keyPosted.line("comment")},
		{keyRelabelled.line("swarm:in-review", "swarm:approved")},
		{keyAttached.line("1-worker-1.md", "https://forge.example.net/attachments/2"), continuedLine("1-worker-1.md", 1, 2)},
		{keyRecorded.line()},
		{keyOutcome.line("posted"), keyCollected.line()},
	}},
	{"in-flight", [][]entry{
		{keyLabel.line("swarm:plan-accepted"), keyStart.line("eee000"), branchLine("swarm/9-1", "app")},
		{keyStarted.line("2026-12-10T01:00:00Z"), keyDeadline.line("2026-12-10T02:00:00Z")},
		{keyExited.line("0", "2026-12-10T01:40:00Z")},
		{keyFetched.line("fff000")},
		{stepKey("deps", "started").line("2026-12-10T01:41:00Z"), stepKey("deps", "deadline").line("2026-12-10T01:51:00Z")},
	}},
}

// The result file's bytes and how they read are pinned: each record's
// entries, made by the keys and appended in its groups, make the bytes of its
// testdata/results/<name>, and those bytes read back as its lines and as
// the values in <name>.read. A change to the format fails here first.
func TestResultFileFormat(t *testing.T) {
	fs := ops.Real().FS()
	for _, rec := range resultRecords {
		t.Run(rec.name, func(t *testing.T) {
			r := Run{Dir: t.TempDir()}
			var want []string
			for _, g := range rec.groups {
				if err := r.Append(fs, g...); err != nil {
					t.Fatal(err)
				}
				for _, l := range g {
					want = append(want, oneLine.Replace(string(l)))
				}
			}
			got, err := os.ReadFile(filepath.Join(r.Dir, "result"))
			if err != nil {
				t.Fatal(err)
			}
			golden := filepath.Join("testdata", "results", rec.name)
			read := readResult(t, r)
			if *updateResults {
				os.MkdirAll(filepath.Dir(golden), 0o755)
				os.WriteFile(golden, got, 0o644)
				os.WriteFile(golden+".read", []byte(read), 0o644)
			}
			pinned, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(pinned) {
				t.Errorf("written:\n%s\npinned (%s):\n%s", got, golden, pinned)
			}
			lines, err := r.Result(fs)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal([]string(lines), want) {
				t.Errorf("read back %q, want %q", lines, want)
			}
			pinnedRead, err := os.ReadFile(golden + ".read")
			if err != nil {
				t.Fatal(err)
			}
			if read != string(pinnedRead) {
				t.Errorf("read as:\n%s\npinned (%s.read):\n%s", read, golden, pinnedRead)
			}
		})
	}
}

// readResult is everything the readers take from r's result, one value a
// line, each read through Result and written as the line it was read
// from where the value is a line's.
func readResult(t *testing.T, r Run) string {
	t.Helper()
	res, err := r.Result(ops.Real().FS())
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	put := func(k string, v any) { fmt.Fprintf(&b, "%s: %v\n", k, v) }
	// as is the line the value v of key word was read from.
	as := func(word, sep, v string, ok bool) string {
		switch {
		case !ok:
			return ""
		case v == "":
			return word
		}
		return word + sep + v
	}
	words := func(word string, f ...string) string {
		if f[len(f)-1] == "false" {
			return ""
		}
		return strings.Join(append([]string{word}, f[:len(f)-1]...), " ")
	}
	put("end", res.End())
	for _, h := range []struct {
		k  string
		ok bool
	}{
		{"collected", res.Collected()}, {"recorded", res.Recorded()}, {"question", res.Question()}, {"amendment", res.Amendment()},
		{"stale", res.Stale()}, {"kept", res.Kept()}, {"passed", res.Passed()}, {"red", res.Red()}, {"green", res.Green()},
		{"held", res.Held()}, {"routed", res.Routed()}, {"warned", res.Warned()}, {"notes", res.NotesDone()},
		{"notes kept", res.NotesKept()}, {"deadline", res.Detached()}, {"unpushed ccc333", res.Unpushed() == "ccc333"},
	} {
		put("has "+h.k, h.ok)
	}
	outcome := res.Outcome()
	put("outcome", as("outcome", " ", outcome, outcome != ""))
	fault, ok := res.Fault()
	put("fault", as("fault", ": ", fault, ok))
	failed, ok := res.Failed()
	put("failed", as("failed", ": ", failed, ok))
	put("start", as("start", " ", res.Start(), res.Start() != ""))
	for _, name := range []string{"app", "lib"} {
		sha, ok := res.StartIn(name)
		put("start "+name, as("start "+name, " ", sha, ok))
	}
	started, ok := res.Started()
	put("started", as("started", " ", started, ok))
	put("round", as("round", " ", res.Round(), res.Round() != ""))
	prov, kind, name, ok := res.Credential()
	put("credential", words("credential", prov, kind, name, fmt.Sprint(ok)))
	prov, model, effort, ok := res.Persona()
	put("persona", words("persona", prov, model, effort, fmt.Sprint(ok)))
	put("fetched", as("fetched", " ", res.Fetched(), res.Fetched() != ""))
	put("pushed", as("pushed", " ", res.Pushed(), res.Pushed() != ""))
	m, ok := res.CreatedPull()
	put("created pull", as("created pull", " ", fmt.Sprint(m), ok))
	propose := ""
	if res.Propose() != 0 {
		propose = fmt.Sprint("propose ", res.Propose())
	}
	put("propose", propose)
	put("follow-ups", words("follow-ups", append(res.FollowUps(), fmt.Sprint(len(res.FollowUps()) > 0))...))
	base, ok := res.NotesBase()
	put("notes-base", as("notes-base", " ", base, ok))
	put("tree", as("tree", " ", res.Tree(), res.Tree() != ""))
	already, ok := res.Already()
	put("already", as("already", " ", already, ok))
	amended := ""
	if a, at, ok := res.Amended(); ok {
		amended = string(amendedLine(a, at))
	}
	put("amended", amended)
	refused := res.ServicesRefused()
	put("services check refused", as("services check refused", ": ", refused, refused != ""))
	created, ok := res.Created(1)
	put("created 1", as("created 1", " #", fmt.Sprint(created), ok))
	put("label", res.Label())
	put("branch", res.Branch()+" in "+res.Repo())
	u, ok := res.Cost()
	put("cost", fmt.Sprintf("%+v %v unreported-zero=%v", u, ok, res.unreportedZero(u.usd)))
	at, ok := res.EndTime()
	put("end time", fmt.Sprintf("%s %v", at.Format("2006-01-02T15:04:05.999999999Z"), ok))
	dl, ok := res.Deadline()
	put("deadline time", fmt.Sprintf("%s %v", dl.Format("2006-01-02T15:04:05Z"), ok))
	mg, ok := res.Merge()
	put("merge", fmt.Sprintf("%+v %v", mg, ok))
	mn, ok := res.Main()
	put("main", fmt.Sprintf("%+v %v", mn, ok))
	step, sat := pending(res)
	put("pending", step+" "+sat)
	since, _ := res.SinceRerun()
	sdl, ok := since.StepDeadline("check")
	put("check deadline", fmt.Sprintf("%s %v", sdl.Format("2006-01-02T15:04:05Z"), ok))
	after, alone := res.SinceRerun()
	put("since rerun", fmt.Sprintf("%d %v", len(after), alone))
	put("deps failed", res.DepsFailed())
	put("fetch failures", res.FetchFailures())
	put("in flight", res.InFlight())
	put("warned", res.Warned())
	put("services refused", refused)
	put("flagged blocked", res.Flagged(lifecycle.Blocked))
	// Read since the type: status's times and moves (section 11), the
	// collection's records of its test services, screenshots and
	// attachments.
	from, to := res.Span()
	put("span", from.Format(time.RFC3339)+" "+to.Format(time.RFC3339))
	from, to = res.CheckSpan()
	put("check span", from.Format(time.RFC3339)+" "+to.Format(time.RFC3339))
	usd, ok := res.LastCostUSD()
	put("cost usd", fmt.Sprint(usd, " ", ok))
	put("relabels", res.Relabels())
	put("services up", fmt.Sprint(res.ServicesUp("worker"), res.ServicesUp("check")))
	names, urls := res.RecordedArtifacts()
	put("artifacts", fmt.Sprint(names, urls, res.Artifact("shot.png")))
	url, known := res.Attached("1-worker-1.md")
	put("attached", fmt.Sprint(url, " ", known))
	return b.String()
}

// A result's keys are made in result.go alone, and so is each line it
// is written with, so that the file's vocabulary and its lines' forms
// read in one place: outside result.go, a key literal, a conversion to
// entry, or a string constant used as an entry (the untyped "pushed "
// Append would take) fails here. The package's files are type-checked
// for it, its tests left out.
func TestResultKeysMadeInResultGo(t *testing.T) {
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("daisy/internal/swarm/reconcile", fset, files, info)
	if err != nil {
		t.Fatal(err)
	}
	entryType := pkg.Scope().Lookup("entry").Type()
	for _, f := range files {
		if filepath.Base(fset.Position(f.Pos()).Filename) == "result.go" {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				if id, ok := n.Type.(*ast.Ident); ok && id.Name == "key" {
					t.Errorf("%s: a result key made outside result.go", fset.Position(n.Pos()))
				}
			case *ast.CallExpr:
				if id, ok := n.Fun.(*ast.Ident); ok && info.Uses[id] != nil && info.Uses[id].Type() == entryType {
					if _, ok := info.Uses[id].(*types.TypeName); ok {
						t.Errorf("%s: a result line converted outside result.go", fset.Position(n.Pos()))
					}
				}
			case ast.Expr:
				if tv, ok := info.Types[n]; ok && tv.Type == entryType && tv.Value != nil && constant.StringVal(tv.Value) != "" {
					t.Errorf("%s: a result line spelt outside result.go: %s", fset.Position(n.Pos()), tv.Value)
				}
			}
			return true
		})
	}
}
