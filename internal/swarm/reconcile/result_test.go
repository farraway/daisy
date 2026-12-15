package reconcile

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/forge"
)

var updateResults = flag.Bool("update-results", false, "rewrite testdata/results from the records below")

// resultRecords are representative results (section 2), each as the
// groups of lines its writers append, in order: a member's run of each
// kind, a merge check, a main check, and the records of older Daisy
// builds the readers still take (compat.go and forge.Renamed). The golden
// test pins the file's bytes they make and what each is read as.
var resultRecords = []struct {
	name   string
	groups [][]string
}{
	{"worker-posted", [][]string{
		{"label swarm:plan-accepted", "start aaa111", "branch swarm/7-1 in app"},
		{"services worker refused: no compose file"},
		{"started 2026-12-01T10:00:00Z", "deadline 2026-12-01T11:00:00Z"},
		{"credential claude slot 2", "persona claude opus high"},
		{"relabelled swarm:plan-accepted swarm:in-progress"},
		{"warned 2026-12-01T10:48:00Z"},
		{"exited 0 2026-12-01T10:50:00.123456789Z"},
		{"cost 1.25 tokens 120000/3400 turns 31 cached 90000"},
		{"fetched bbb222"},
		{"deps started 2026-12-01T10:51:00Z", "deps deadline 2026-12-01T11:01:00Z"},
		{"deps exited 0 2026-12-01T10:52:00Z"},
		{"services check up db cache"},
		{"check started 2026-12-01T10:52:00Z", "check deadline 2026-12-01T11:02:00Z"},
		{"check exited 0 2026-12-01T10:55:00Z"},
		{"services check down"},
		{"pushed bbb222"},
		{"artifact shot.png attached https://forge.example.net/attachments/1"},
		{"artifact wide.png not attached: too large"},
		{`artifact "x y.png" skipped: not a name the collection reads`},
		{"created pull 12"},
		{"relabelled swarm:in-progress swarm:review-0-ready"},
		{"recorded"},
		{"outcome posted", "collected"},
	}},
	{"worker-rerun", [][]string{
		{"label swarm:changes-requested", "start ccc333", "branch swarm/7-2 in app", "unpushed ccc333"},
		{"started 2026-12-02T09:00:00Z", "deadline 2026-12-02T10:00:00Z"},
		{"credential codex env OPENAI_API_KEY", "persona codex gpt-5 medium"},
		{"exited 0 2026-12-02T09:30:00.5Z"},
		{"cost - tokens 5000/700 turns 4"},
		{"fetch failed: cannot read <state>/runs/7-worker-2/job/work/app"},
		{"fetched ddd444"},
		{"deps started 2026-12-02T09:31:00Z"},
		{"deps exited 0 2026-12-02T09:32:00Z"},
		{"check started 2026-12-02T09:32:00Z"},
		{"check exited 2 2026-12-02T09:40:00Z"},
		{"check rerun: environment: no space left on device"},
		{"check started 2026-12-02T09:41:00Z", "check deadline 2026-12-02T09:51:00Z"},
		{"check timeout 2026-12-02T09:51:00Z"},
		{"failed: check environment: no space left on device"},
		{"kept refs/swarm-runs/7-worker-2"},
		{"recorded"},
		{"outcome failed", "collected"},
	}},
	{"reviewer-stale", [][]string{
		{"label swarm:review-1-ready", "start eee555", "round 2"},
		{"started 2026-12-03T08:00:00Z", "deadline 2026-12-03T08:30:00Z"},
		{"credential grok env XAI_API_KEY", "persona grok grok-4.7 high"},
		{"exited 0 2026-12-03T08:20:00Z"},
		{"stale fff666"},
		{"recorded"},
		{"outcome stale", "collected"},
	}},
	{"owner-question", [][]string{
		{"start app 111aaa", "start lib 222bbb", "notes-base 333ccc", "resource lib 222bbb"},
		{"label swarm:proposal-posted", "question", "follow-ups #3 #4"},
		{"started 2026-12-04T07:00:00Z", "deadline 2026-12-04T07:20:00Z"},
		{"credential claude slot 1", "persona claude sonnet low"},
		{"exited 1 2026-12-04T07:10:00Z"},
		{"failed: exit 1"},
		{"notes unchanged"},
		{"flagged swarm:question"},
		{"recorded"},
		{"outcome question", "collected"},
	}},
	{"qa-batch", [][]string{
		{"start app 444ddd", "propose 2"},
		{"started 2026-12-05T06:00:00Z", "deadline 2026-12-05T06:40:00Z"},
		{"credential claude slot 1", "persona claude opus high"},
		{"timeout 2026-12-05T06:40:00Z"},
		{"fault: provider: overloaded\nretry later"},
		{"creating 1"},
		{"created 1 #21"},
		{"recorded"},
		{"outcome fault", "collected"},
	}},
	{"merge-check", [][]string{
		{"merge app 555eee into 666fff at 777aaa", "tree 888bbb"},
		{"check started 2026-12-06T05:00:00Z", "check deadline 2026-12-06T05:10:00Z"},
		{"check exited 0 2026-12-06T05:05:00Z"},
		{"passed"},
		{"collected"},
	}},
	{"main-check", [][]string{
		{"main app 999ccc tree aaa000"},
		{"check started 2026-12-07T04:00:00Z"},
		{"check exited 1 2026-12-07T04:05:00Z"},
		{"red"},
		{"failed: main check: exit 1"},
		{"collected"},
	}},
	{"launch-failed", [][]string{
		{"label swarm:plan-accepted", "start bbb000", "branch swarm/8-1 in app"},
		{"launch-failed 2026-12-08T03:00:00.000000001Z", "fault: launch: docker: not found"},
		{"outcome fault", "collected"},
	}},
	{"abandoned", [][]string{
		{"label swarm:review-0-ready", "start ccc000", "round 1"},
		{"started 2026-12-09T02:00:00Z"},
		{"abandoned 2026-12-09T03:00:00Z"},
		{"outcome abandoned", "collected"},
	}},
	// Before the stages' rename (forge.Renamed), the persona line, the
	// deadline line and the end line's fraction: an attached run of an
	// older build, its unreported cost written 0.
	{"old-format", [][]string{
		{"label swarm:planning", "start ddd000"},
		{"started 2026-11-01T01:00:00Z"},
		{"exited 0 2026-11-01T01:30:00Z"},
		{"cost 0 tokens 800/90 turns 3"},
		{"posted comment"},
		{"relabelled swarm:in-review swarm:approved"},
		{"attached 1-worker-1.md https://forge.example.net/attachments/2", "continued 1-worker-1.md 1 of 2"},
		{"recorded"},
		{"outcome posted", "collected"},
	}},
	{"in-flight", [][]string{
		{"label swarm:plan-accepted", "start eee000", "branch swarm/9-1 in app"},
		{"started 2026-12-10T01:00:00Z", "deadline 2026-12-10T02:00:00Z"},
		{"exited 0 2026-12-10T01:40:00Z"},
		{"fetched fff000"},
		{"deps started 2026-12-10T01:41:00Z", "deps deadline 2026-12-10T01:51:00Z"},
	}},
}

// The result file's bytes and how they read are pinned: each record's
// lines, appended in its groups, make the bytes of its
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
					want = append(want, oneLine.Replace(l))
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
	amended, _ := res.Amended()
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
	put("flagged blocked", res.Flagged(forge.Blocked))
	// Read since the type: status's times and moves (section 11), the
	// collection's records of its test services, screenshots and
	// attachments.
	from, to := res.Span()
	put("span", from.Format(time.RFC3339)+" "+to.Format(time.RFC3339))
	from, to = res.CheckSpan()
	put("check span", from.Format(time.RFC3339)+" "+to.Format(time.RFC3339))
	usd, ok := res.CostUSD()
	put("cost usd", fmt.Sprint(usd, " ", ok))
	put("relabels", res.Relabels())
	put("services up", fmt.Sprint(res.ServicesUp("worker"), res.ServicesUp("check")))
	names, urls := res.RecordedArtifacts()
	put("artifacts", fmt.Sprint(names, urls, res.Artifact("shot.png")))
	url, known := res.Attached("1-worker-1.md")
	put("attached", fmt.Sprint(url, " ", known))
	return b.String()
}

// A result's keys are made in result.go alone, so that the file's
// vocabulary reads in one place: a key literal elsewhere fails here.
func TestResultKeysMadeInResultGo(t *testing.T) {
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if name == "result.go" {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok {
				if id, ok := lit.Type.(*ast.Ident); ok && id.Name == "key" {
					t.Errorf("%s: a result key made outside result.go", fset.Position(lit.Pos()))
				}
			}
			return true
		})
	}
}
