package reconcile

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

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
// line.
func readResult(t *testing.T, r Run) string {
	t.Helper()
	lines, err := r.Result(ops.Real().FS())
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	put := func(k string, v any) { fmt.Fprintf(&b, "%s: %v\n", k, v) }
	get := func(key string) string { l, _ := Has(lines, key); return l }
	put("end", Ended(lines))
	for _, k := range []string{"collected", "recorded", "question", "amendment", "stale", "kept", "passed", "red", "green", "held", "routed", "warned", "notes", "notes kept", "deadline", "unpushed ccc333"} {
		_, ok := Has(lines, k)
		put("has "+k, ok)
	}
	for _, k := range []string{"outcome", "fault", "failed", "start", "start app", "start lib", "started", "round", "credential", "persona", "fetched", "pushed", "created pull", "propose", "follow-ups", "notes-base", "tree", "already", "amended", "services check refused", "created 1"} {
		put(k, get(k))
	}
	put("label", forge.Current(strings.TrimPrefix(get("label"), "label ")))
	put("branch", runBranch(lines)+" in "+branchRepo(lines))
	u, ok := readCost(get("cost"))
	put("cost", fmt.Sprintf("%+v %v unreported-zero=%v", u, ok, unreportedZero(lines, u.usd)))
	at, ok := endTime(lines)
	put("end time", fmt.Sprintf("%s %v", at.Format("2006-01-02T15:04:05.999999999Z"), ok))
	dl, ok := lineTime(lines, "deadline")
	put("deadline time", fmt.Sprintf("%s %v", dl.Format("2006-01-02T15:04:05Z"), ok))
	m, ok := mergeOf(lines)
	put("merge", fmt.Sprintf("%+v %v", m, ok))
	mn, ok := mainOf(lines)
	put("main", fmt.Sprintf("%+v %v", mn, ok))
	step, sat := pending(lines)
	put("pending", step+" "+sat)
	sdl, ok := stepDeadline(lines, "check")
	put("check deadline", fmt.Sprintf("%s %v", sdl.Format("2006-01-02T15:04:05Z"), ok))
	after, alone := sinceRerun(lines)
	put("since rerun", fmt.Sprintf("%d %v", len(after), alone))
	put("deps failed", depsFailed(lines))
	put("fetch failures", fetchFailures(lines))
	put("in flight", inFlight(lines))
	put("warned", hasWarned(lines))
	put("services refused", servicesRefused(lines))
	put("flagged blocked", slices.Contains(lines, "flagged "+forge.Blocked))
	return b.String()
}
