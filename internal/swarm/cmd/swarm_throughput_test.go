package cmd

import (
	"encoding/json"
	"os"
	osexec "os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"daisy/internal/metrics"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/lifecycle"
)

// csvRow is a metrics CSV row of acme/swarm-app's, its cells by column
// name, the rest empty.
func csvRow(cells map[string]string) string {
	row := make([]string, len(metrics.Header))
	for i, h := range metrics.Header {
		row[i] = cells[h]
	}
	row[1], row[2] = cmpOr(cells["kind"], "swarm-run"), "acme/swarm-app"
	return strings.Join(row, ",") + "\n"
}

// cmpOr is v, or else when v is "".
func cmpOr(v, or string) string {
	if v == "" {
		return or
	}
	return v
}

// runRow is a swarm run's row: when, its run, role, outcome and review
// rounds ("" for none), its issue's note.
func runRow(when, unit, role, outcome, rounds string) string {
	n, _, _ := strings.Cut(unit, "-")
	return csvRow(map[string]string{"when": when, "step_or_run": unit, "role": role, "outcome": outcome, "review_rounds": rounds, "notes": "#" + n})
}

// swarmIntervention is an issue-0 intervention's row of the verb given.
func swarmIntervention(when string, k int, verb string) string {
	return csvRow(map[string]string{"when": when, "kind": "intervention", "step_or_run": "0-intervention-" + strconv.Itoa(k), "role": "maintainer", "outcome": verb, "cause": "I8"})
}

// appendCSV adds rows to the metrics CSV of the home <state>/home names.
func (a *applyWS) appendCSV(rows string) {
	a.t.Helper()
	csvMu.Lock()
	file := csvFiles[a]
	csvMu.Unlock()
	f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		a.t.Fatal(err)
	}
	defer f.Close()
	f.WriteString(rows)
}

func itoa(n int) string { return strconv.Itoa(n) }

// sizeClause is a scorecard row's size clause (decision 202): a slice
// row's `; lines <a>/<r>` or `; lines unmeasured`, a configuration's
// `; lines median <a>/<r> over <k> merged slices[ (<u> unmeasured)]` or
// `; lines unmeasured over <k> merged slices`.
var sizeClause = regexp.MustCompile(`; lines (?:[0-9]+/[0-9]+|unmeasured|median [0-9]+/[0-9]+ over [0-9]+ merged slices(?: \([0-9]+ unmeasured\))?|unmeasured over [0-9]+ merged slices)`)

// without202 is a scorecard's output less what decision 202 added, for
// the tests written before it: the size clauses (sizeClause) and the
// Rounds by slice size and Throughput sections, each header and its
// indented lines, after what decision 205 added (without205); the rest
// exactly as printed.
func without202(stdout string) string {
	var kept []string
	skipping := false
	for _, l := range strings.SplitAfter(sizeClause.ReplaceAllString(without205(stdout), ""), "\n") {
		switch {
		case strings.HasPrefix(l, "Rounds by slice size, "), strings.HasPrefix(l, "Throughput, "):
			skipping = true
			continue
		case skipping && strings.HasPrefix(l, "  "):
			continue
		}
		skipping = false
		kept = append(kept, l)
	}
	return strings.Join(kept, "")
}

// without204 is a scorecard's output less the Plans and By class
// sections decision 204 added, each header and its indented lines, for
// the tests written before it; the rest exactly as printed.
func without204(stdout string) string {
	var kept []string
	skipping := false
	for _, l := range strings.SplitAfter(stdout, "\n") {
		switch {
		case strings.HasPrefix(l, "Plans, "), strings.HasPrefix(l, "By class, "):
			skipping = true
			continue
		case skipping && strings.HasPrefix(l, "  "):
			continue
		}
		skipping = false
		kept = append(kept, l)
	}
	return strings.Join(kept, "")
}

// withoutIdleLine is status's text less Throughput's `last 24 h` line
// (decision 202), for the status tests written before it.
func withoutIdleLine(stdout string) string {
	var kept []string
	for _, l := range strings.SplitAfter(stdout, "\n") {
		if !strings.HasPrefix(l, "  last 24 h ") {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "")
}

// throughputOf is the scorecard's Throughput section, its header aside.
func throughputOf(stdout string) string {
	_, after, ok := strings.Cut(stdout, "\nThroughput, ")
	if !ok {
		return ""
	}
	_, body, _ := strings.Cut(after, "\n")
	return body
}

// throughputWS is an apply workspace with a metrics CSV holding one
// row, so that the scorecard has a record, max_members 2.
func throughputWS(t *testing.T) *applyWS {
	a := newApplyWS(t)
	home := a.metricsHome()
	csvFile := filepath.Join(home, "metrics", "metrics.csv")
	os.MkdirAll(filepath.Dir(csvFile), 0o755)
	os.WriteFile(csvFile, []byte(strings.Join(metrics.Header, ",")+"\n"+runRow("2026-11-06T09:00:00Z", "9-architect-1", "architect", "posted", "")), 0o644)
	a.edit(func(c *declare.Config) { c.MaxMembers = 2 })
	csvMu.Lock()
	csvFiles[a] = csvFile
	csvMu.Unlock()
	return a
}

// csvFiles is each throughput workspace's metrics CSV.
var (
	csvMu    sync.Mutex
	csvFiles = map[*applyWS]string{}
)

// The claim (section 11, The scorecard, Throughput; decision 202): the
// members running at each moment are the runs' containers, `started` to
// `exited`, and the checks', a worker's and a merge check's, overlapping
// as they ran; member-minutes over max_members × the unpaused minutes; a
// pause, from an issue-0 pause intervention to the next resume, dropped
// from every figure but its own; by kind, each role and the check.
func TestScorecardThroughputMemberMinutes(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	// 10:00–10:20: worker 1 runs 10:00–10:10, its check 10:10–10:20;
	// worker 2 runs 10:05–10:15; a merge check 10:12–10:14; an
	// adversary 10:30–10:40 lies in the pause (10:25–10:45), dropped;
	// the window ends at 11:00.
	a.runResult("1-worker-1", "started 2026-11-06T10:00:00Z\nexited 0 2026-11-06T10:10:00Z\ncheck started 2026-11-06T10:10:00Z\ncheck exited 0 2026-11-06T10:20:00Z\noutcome posted\ncollected\n", "")
	a.runResult("2-worker-1", "started 2026-11-06T10:05:00Z\nexited 0 2026-11-06T10:15:00Z\noutcome posted\ncollected\n", "")
	a.runResult("2-merge-1", "check started 2026-11-06T10:12:00Z\ncheck exited 0 2026-11-06T10:14:00Z\npassed\ncollected\n", "")
	a.runResult("1-adversary-1", "started 2026-11-06T10:30:00Z\nexited 0 2026-11-06T10:40:00Z\noutcome posted\ncollected\n", "")
	a.appendCSV(swarmIntervention("2026-11-06T10:25:00Z", 1, "pause") + swarmIntervention("2026-11-06T10:45:00Z", 2, "resume"))
	a.setNow("2026-11-06T12:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}, Value{Flag: "--until", Value: "2026-11-06T11:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	// Unpaused 40 minutes; members 10 + 10 + 10 + 2 = 32 member-minutes;
	// none 10:20–10:25 and 10:45–11:00, 20 minutes; two or more
	// 10:05–10:15, 10 minutes.
	want := "  members: 32 member-minutes of 2 × 40 unpaused minutes (40%), mean 0.80; no member 50% of the time, max_members or more 25%; paused 20 minutes as recorded, dropped (an ended pause that no --type recorded reads as no member)\n" +
		"  member-minutes by kind: worker 62%, check 38%\n"
	if got := throughputOf(a.stdout.String()); !strings.HasPrefix(got, want) {
		t.Errorf("throughput:\n%s\nwant to start:\n%s", got, want)
	}
	if !strings.Contains(a.stdout.String(), "\nThroughput, since 2026-11-06T10:00:00Z until 2026-11-06T11:00:00Z (max_members 2 as swarm.json declares it now):\n") {
		t.Errorf("header:\n%s", a.stdout.String())
	}
}

// The claim (decision 202, the precedence): a minute no member runs is
// the first cause's that holds then, in IdleCauses' order (owner held,
// held proposals, blocked, capacity), else other; a paused minute is
// none's. Each cause's span overlaps the next's, so one minute each is
// the precedence's.
func TestScorecardIdleByCause(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.setNow("2026-11-06T09:30:00Z")
	a.forge.CreateIssue("One", "one", []string{lifecycle.ProposalAccepted})
	a.setNow("2026-11-06T10:00:00Z")
	// #2, the owner's proposal declaring a dependency on #1: held from
	// its opening, 10:00, to its first architect run, 10:03.
	a.forge.CreateIssue("Two", "<!-- daisy-swarm role=owner run=1 -->\n**owner:**\n\nThe job.\n\nDepends: #1\n", []string{lifecycle.ProposalAccepted})
	// #3, a worker that ran into the window and blocked at 10:01, run
	// again at 10:04.
	a.runResult("3-worker-1", "started 2026-11-06T09:59:00Z\nexited 0 2026-11-06T10:01:00Z\noutcome blocked\ncollected\n", "")
	a.runResult("3-worker-2", "started 2026-11-06T10:04:00Z\nexited 0 2026-11-06T10:04:00Z\noutcome posted\ncollected\n", "")
	// The owner's batch failed at 09:55, held to its next run at 10:02.
	a.runResult("0-owner-1", "started 2026-11-06T09:50:00Z\nexited 0 2026-11-06T09:55:00Z\nfailed: title over 200 characters\noutcome failed\ncollected\n", "")
	a.runResult("0-owner-2", "started 2026-11-06T10:02:00Z\nexited 0 2026-11-06T10:02:00Z\ncreating 1\noutcome posted\ncollected\n", "")
	a.runResult("2-architect-1", "started 2026-11-06T10:03:00Z\nexited 0 2026-11-06T10:03:00Z\noutcome posted\ncollected\n", "")
	// #4's adversary out of usage at 09:52, the role's next run at 10:05.
	a.runResult("4-adversary-1", "started 2026-11-06T09:50:00Z\nexited 1 2026-11-06T09:52:00Z\nfault: provider: You're out of usage credits.\noutcome fault\ncollected\n", "")
	a.runResult("4-adversary-2", "started 2026-11-06T10:05:00Z\nexited 0 2026-11-06T10:05:00Z\noutcome posted\ncollected\n", "")
	// Paused 10:05–10:06; other 10:06–10:07.
	a.appendCSV(swarmIntervention("2026-11-06T10:05:00Z", 1, "pause") + swarmIntervention("2026-11-06T10:06:00Z", 2, "resume"))
	a.setNow("2026-11-06T12:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}, Value{Flag: "--until", Value: "2026-11-06T10:07:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	want := "  members: 1 member-minutes of 2 × 6 unpaused minutes (8%), mean 0.17; no member 83% of the time, max_members or more 0%; paused 1 minutes as recorded, dropped (an ended pause that no --type recorded reads as no member)\n" +
		"  member-minutes by kind: worker 100%\n" +
		"  no member, minutes by cause, the first that holds: owner held 1 (20%), held proposals 1 (20%), blocked 1 (20%), capacity 1 (20%), other 1 (20%)\n"
	if got := throughputOf(a.stdout.String()); !strings.HasPrefix(got, want) {
		t.Errorf("throughput:\n%s\nwant to start:\n%s", got, want)
	}
	if want := "  owner: 1 runs, 1 proposals, 1.00 runs per proposal; held 1 times, 0.0 h\n"; !strings.HasSuffix(throughputOf(a.stdout.String()), want) {
		t.Errorf("throughput:\n%s\nwant to end:\n%s", throughputOf(a.stdout.String()), want)
	}
}

// sizedMerges makes app's mirror hold a merge per branch, its file of
// the lines given (added, and removed from main's file `base`, whose 50
// lines the first commit wrote), at the times given, and each worker
// run's branch and pushed lines; the run names and branches are the
// slices'.
func (a *applyWS) sizedMerges(slices []sizedSlice) {
	t := a.t
	work := t.TempDir()
	gitIn(t, work, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(work, "base"), []byte(strings.Repeat("line\n", 50)), 0o644)
	gitIn(t, work, "add", "-A")
	gitIn(t, work, "commit", "-q", "-m", "first")
	for _, sl := range slices {
		gitIn(t, work, "checkout", "-q", "-b", sl.branch, "main")
		os.WriteFile(filepath.Join(work, strings.ReplaceAll(sl.branch, "/", "-")), []byte(strings.Repeat("x\n", sl.added)), 0o644)
		b, _ := os.ReadFile(filepath.Join(work, "base"))
		os.WriteFile(filepath.Join(work, "base"), b[:len(b)-5*sl.removed], 0o644)
		gitIn(t, work, "add", "-A")
		gitIn(t, work, "commit", "-q", "-m", sl.branch)
		head := strings.TrimSpace(gitIn(t, work, "rev-parse", "HEAD"))
		gitIn(t, work, "checkout", "-q", "main")
		cmd := osexec.Command("git", "-c", "user.name=T", "-c", "user.email=t@example.net", "merge", "-q", "--no-ff", "-m", "Merge "+sl.branch, sl.branch)
		cmd.Dir, cmd.Env = work, append(os.Environ(), "GIT_COMMITTER_DATE="+sl.at)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git merge %s: %v %s", sl.branch, err, out)
		}
		a.runResult(sl.run, sl.lines+"branch "+sl.branch+" in app\npushed "+head+"\noutcome posted\ncollected\n", "")
	}
	gitIn(t, a.state("git/app"), "fetch", "-q", work, "+refs/heads/*:refs/heads/*")
}

// sizedSlice is a merge sizedMerges makes: its worker run and its lines
// before the branch's, its branch, the lines it adds and removes, when.
type sizedSlice struct {
	run, lines, branch string
	added, removed     int
	at                 string
}

// The claim (section 11, The scorecard, slice size; decision 202): a
// slice's row names its merge commit's lines added and removed against
// base's first parent, beside its review rounds; a configuration's row,
// the median of those of the merged slices its runs were on and how many.
func TestScorecardSliceSize(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.setNow("2026-11-06T10:00:00Z")
	a.forge.CreateIssue("One", "one", nil)
	a.forge.CreateIssue("Two", "two", nil)
	a.sizedMerges([]sizedSlice{
		{"1-worker-1", "", "swarm/1-1", 12, 3, "2026-11-06T12:00:00Z"},
		{"2-worker-1", "", "swarm/2-1", 40, 0, "2026-11-06T13:00:00Z"},
	})
	a.appendCSV(runRow("2026-11-06T11:00:00Z", "1-worker-1", "worker", "posted", "") +
		runRow("2026-11-06T11:30:00Z", "2-worker-1", "worker", "posted", "") +
		runRow("2026-11-06T11:40:00Z", "1-adversary-1", "adversary", "posted", "1"))
	a.setNow("2026-11-07T00:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	out := a.stdout.String()
	for _, want := range []string{
		"  #1 slice 1 in app, merged 2026-11-06T12:00:00Z, 2h0m0s after the issue's opening: runs 2 (worker 1, adversary 1); tokens 0 uncached, 0 cached, 0 out (2 runs without usage); estimated $0.00 at list price (2 runs without an estimate); review rounds 1; lines 12/3; stops none;",
		"  #2 slice 1 in app, merged 2026-11-06T13:00:00Z, 3h0m0s after the issue's opening: runs 1 (worker 1); tokens 0 uncached, 0 cached, 0 out (1 run without usage); estimated $0.00 at list price (1 run without an estimate); review rounds 0; lines 40/0; stops none;",
		"  worker — — —, config unknown: runs 2; tokens 0 uncached, 0 cached, 0 out (2 runs without usage); estimated $0.00 at list price (2 runs without an estimate); stops 0; lines median 26/1 over 2 merged slices\n",
		"; follow-up items raised 0, 0 proved real; lines median 12/3 over 1 merged slices\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout:\n%s\nwant within:\n%s", out, want)
		}
	}
}

// The claim (decision 202, rounds by size): the window's measured slices
// in their size's order cut in four groups of as near equal a count as
// can be, each with its range, its count, its mean review rounds and
// those merged in one round.
func TestScorecardRoundsBySize(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.setNow("2026-11-06T10:00:00Z")
	var ss []sizedSlice
	var csv strings.Builder
	// Eight slices, sizes 1..8 × 10 lines, the larger with more rounds.
	rounds := []int{1, 1, 1, 2, 1, 2, 3, 4}
	for i := range 8 {
		n := i + 1
		a.forge.CreateIssue("Job", "job", nil)
		run := itoa(n) + "-worker-1"
		ss = append(ss, sizedSlice{run, "", "swarm/" + itoa(n) + "-1", 10 * n, 0, "2026-11-06T1" + itoa(i) + ":30:00Z"})
		csv.WriteString(runRow("2026-11-06T1"+itoa(i)+":10:00Z", run, "worker", "posted", ""))
		csv.WriteString(runRow("2026-11-06T1"+itoa(i)+":20:00Z", itoa(n)+"-adversary-1", "adversary", "posted", itoa(rounds[i])))
	}
	a.sizedMerges(ss)
	a.appendCSV(csv.String())
	a.setNow("2026-11-07T00:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	want := "Rounds by slice size, since 2026-11-06T10:00:00Z (lines added and removed; 8 of 8 merged slices measured):\n" +
		"  quartile 1, 10–20 lines: 2 slices, review rounds 1.00 a slice, 2 merged in one round (100%)\n" +
		"  quartile 2, 30–40 lines: 2 slices, review rounds 1.50 a slice, 1 merged in one round (50%)\n" +
		"  quartile 3, 50–60 lines: 2 slices, review rounds 1.50 a slice, 1 merged in one round (50%)\n" +
		"  quartile 4, 70–80 lines: 2 slices, review rounds 3.50 a slice, 0 merged in one round (0%)\n"
	if !strings.Contains(a.stdout.String(), want) {
		t.Errorf("stdout:\n%s\nwant within:\n%s", a.stdout.String(), want)
	}
}

// The claim (decision 202, lead time): each first slice's time from its
// issue's opening to its merge in four segments, its first architect
// run's start, the end of its first posted architect run, its first
// worker run's start; quartiles over the window's first slices; a slice
// whose issue has no worker run on record is counted apart.
func TestScorecardLeadTimeSegments(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.setNow("2026-11-06T08:00:00Z")
	a.forge.CreateIssue("One", "one", nil)
	a.forge.CreateIssue("Two", "two", nil)
	a.forge.CreateIssue("Three", "three", nil)
	a.forge.CreateIssue("Four", "four", nil)
	// #4: its posted architect run ended under another apply, no end of
	// its own: nothing to time its plan by.
	a.runResult("4-architect-1", "started 2026-11-06T09:00:00Z\nended 2026-11-06T09:20:00Z\noutcome posted\ncollected\n", "")
	// #1: architect 09:00 (blocked 09:10), again 09:30–10:00 posted;
	// worker 10:30; merged 12:00. #2: architect 08:30–08:45; worker
	// 09:00; merged 13:00. #3: merged with no architect run on record.
	a.runResult("1-architect-1", "started 2026-11-06T09:00:00Z\nexited 0 2026-11-06T09:10:00Z\noutcome blocked\ncollected\n", "")
	a.runResult("1-architect-2", "started 2026-11-06T09:30:00Z\nexited 0 2026-11-06T10:00:00Z\noutcome posted\ncollected\n", "")
	a.runResult("2-architect-1", "started 2026-11-06T08:30:00Z\nexited 0 2026-11-06T08:45:00Z\noutcome posted\ncollected\n", "")
	a.sizedMerges([]sizedSlice{
		{"1-worker-1", "started 2026-11-06T10:30:00Z\nexited 0 2026-11-06T10:40:00Z\n", "swarm/1-1", 1, 0, "2026-11-06T12:00:00Z"},
		{"2-worker-1", "started 2026-11-06T09:00:00Z\nexited 0 2026-11-06T09:10:00Z\n", "swarm/2-1", 1, 0, "2026-11-06T13:00:00Z"},
		{"3-worker-1", "", "swarm/3-1", 1, 0, "2026-11-06T14:00:00Z"},
		{"4-worker-1", "started 2026-11-06T09:30:00Z\nexited 0 2026-11-06T09:40:00Z\n", "swarm/4-1", 1, 0, "2026-11-06T15:00:00Z"},
	})
	a.setNow("2026-11-07T00:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T08:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	// opened → architect 1.00, 0.50; architect → planned 1.00, 0.25;
	// planned → first worker 0.50, 0.25; first worker → merged 1.50, 4.00.
	want := "  lead time of 2 first slices (2 more without an architect or worker run, or the plan's end, on record), hours, median (p25–p75): " +
		"opened → architect 0.75 (0.50–1.00); architect → planned 0.62 (0.25–1.00); planned → first worker 0.38 (0.25–0.50); first worker → merged 2.75 (1.50–4.00)\n"
	if !strings.Contains(throughputOf(a.stdout.String()), want) {
		t.Errorf("throughput:\n%s\nwant within:\n%s", throughputOf(a.stdout.String()), want)
	}
}

// The claim (section 11, status, Throughput; decision 202): status's
// Throughput says the members used over the last 24 hours and the cause
// with the most of the time no member ran, in text and in JSON.
func TestStatusIdleLine(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	s.edit(func(c *declare.Config) { c.MaxMembers = 2 })
	// Now is 15:00 (fixedClock): the 24 hours from 15:00 the day before.
	// A worker ran 6 hours from then and blocked; its issue waits since.
	s.runResult("1-worker-1", "started 2026-11-05T15:00:00Z\nexited 0 2026-11-05T21:00:00Z\noutcome blocked\ncollected\n", "")
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	// 360 member-minutes of 2 × 1440; none 18 h, all of it blocked.
	if want := "\n  last 24 h    members 0.25 mean of max_members 2 (12% used); no member 75% of the time, most of it blocked (100%); a pause since resumed is not left out\n"; !strings.Contains(s.stdout.String(), want) {
		t.Errorf("stdout:\n%s\nwant within:\n%s", s.stdout.String(), want)
	}
	s.flags = []string{"--json"}
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Throughput struct {
			Idle json.RawMessage `json:"idle_24h"`
		} `json:"throughput"`
	}
	json.Unmarshal(s.stdout.Bytes(), &doc)
	var v any
	json.Unmarshal(doc.Throughput.Idle, &v)
	got, _ := json.Marshal(v)
	if want := `{"largest_cause":"blocked","largest_cause_share":1,"max_members":2,"mean_members":0.25,"no_member":0.75,"paused_minutes":0,"used":0.125}`; string(got) != want {
		t.Errorf("idle_24h: %s\nwant %s", got, want)
	}
}

// The claim (decision 202): a run still running, no end line and not
// collected, counts to the window's end, its container and a check
// alike; and status reads every closed issue it lists, so a run blocked
// on an issue closed long ago holds nothing.
func TestStatusIdleRunningAndClosed(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	s.edit(func(c *declare.Config) { c.MaxMembers = 2 })
	// #1 blocked, then closed; status reads it 40 days later, past the
	// recent closures it reads in full.
	s.forge.CreateIssue("Old", "old", []string{lifecycle.ProposalAccepted})
	if err := s.forge.CloseIssue(1); err != nil {
		t.Fatal(err)
	}
	s.now = fixedClock().Now().Add(40 * 24 * time.Hour) // 2026-12-16T15:00
	s.runResult("1-worker-1", "started 2026-11-06T14:00:00Z\nexited 0 2026-11-06T14:30:00Z\noutcome blocked\ncollected\n", "")
	s.runResult("30-worker-1", "started 2026-12-16T03:00:00Z\n", "")
	s.runResult("31-worker-1", "started 2026-12-16T02:00:00Z\nexited 0 2026-12-16T03:00:00Z\ncheck started 2026-12-16T03:00:00Z\n", "")
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	// 12 h of the running member, 1 h and 12 h of the check: 1500
	// member-minutes of 2 × 1440; none from 15:00 to 02:00, 11 h, other.
	if want := "\n  last 24 h    members 1.04 mean of max_members 2 (52% used); no member 46% of the time, most of it other (100%); a pause since resumed is not left out\n"; !strings.Contains(s.stdout.String(), want) {
		t.Errorf("stdout:\n%s\nwant within:\n%s", s.stdout.String(), want)
	}
}

// The claim (decision 202): a pause recorded with --type and resumed
// without it ends at the next member launched, past the grace a launch
// already begun has.
func TestScorecardPauseEndedByALaunch(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.runResult("1-worker-1", "started 2026-11-06T10:02:00Z\nexited 0 2026-11-06T10:10:00Z\noutcome posted\ncollected\n", "")
	a.runResult("1-worker-2", "started 2026-11-06T10:30:00Z\nexited 0 2026-11-06T10:40:00Z\noutcome posted\ncollected\n", "")
	a.appendCSV(swarmIntervention("2026-11-06T10:00:00Z", 1, "pause"))
	a.setNow("2026-11-06T12:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}, Value{Flag: "--until", Value: "2026-11-06T11:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	// Paused 10:00–10:30; the run at 10:02, in the grace, resumes nothing.
	if want := "paused 30 minutes as recorded"; !strings.Contains(throughputOf(a.stdout.String()), want) {
		t.Errorf("throughput:\n%s\nwant within: %s", throughputOf(a.stdout.String()), want)
	}
}

// The claim (decision 202): a held proposal is held until the last issue
// its body declares closed, its first architect run or its closing.
func TestScorecardHeldProposalFreed(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	a.setNow("2026-11-06T09:00:00Z")
	a.forge.CreateIssue("One", "one", []string{lifecycle.ProposalAccepted})
	a.setNow("2026-11-06T10:00:00Z")
	a.forge.CreateIssue("Two", "<!-- daisy-swarm role=owner run=1 -->\n**owner:**\n\nThe job.\n\nDepends: #1\n", []string{lifecycle.ProposalAccepted})
	a.setNow("2026-11-06T10:15:00Z")
	if err := a.forge.CloseIssue(1); err != nil {
		t.Fatal(err)
	}
	a.setNow("2026-11-06T12:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}, Value{Flag: "--until", Value: "2026-11-06T11:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	if want := "owner held 0 (0%), held proposals 15 (25%), blocked 0 (0%), capacity 0 (0%), other 45 (75%)\n"; !strings.Contains(throughputOf(a.stdout.String()), want) {
		t.Errorf("throughput:\n%s\nwant within: %s", throughputOf(a.stdout.String()), want)
	}
}

// The claim (decision 202): each time a check ran is a member's: before
// its rerun and the rerun, still running or not, and one that timed out.
func TestScorecardCheckRerunAndTimeout(t *testing.T) {
	t.Parallel()
	a := throughputWS(t)
	// 1-worker-1's check ran 10:00–10:10 and, again, from 10:20, still
	// running: 10 + 40 minutes. 2-worker-1's timed out, 10:00–10:15.
	a.runResult("1-worker-1", "check started 2026-11-06T10:00:00Z\ncheck exited 1 2026-11-06T10:10:00Z\ncheck rerun: untouched packages p\ncheck started 2026-11-06T10:20:00Z\n", "")
	a.runResult("2-worker-1", "check started 2026-11-06T10:00:00Z\ncheck timeout 2026-11-06T10:15:00Z\noutcome blocked\ncollected\n", "")
	a.setNow("2026-11-06T12:00:00Z")
	if err := a.scorecard(Value{Flag: "--since", Value: "2026-11-06T10:00:00Z"}, Value{Flag: "--until", Value: "2026-11-06T11:00:00Z"}); err != nil {
		t.Fatalf("%v\n%s", err, a.stderr.String())
	}
	if want := "  members: 65 member-minutes of 2 × 60 unpaused minutes"; !strings.HasPrefix(throughputOf(a.stdout.String()), want) {
		t.Errorf("throughput:\n%s\nwant to start: %s", throughputOf(a.stdout.String()), want)
	}
}
