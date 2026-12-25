package reconcile

import (
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/state"
)

// Throughput: where the swarm's time went (section 11, The scorecard,
// Throughput; decision 202). A figure read from the records, never a
// rule: the members running at each moment, from the run records'
// `started`/`exited` and check lines; the time no member ran, each
// moment under the first of IdleCauses that holds then; the lead time of
// each issue's first merged slice in four segments; the owner's runs per
// proposal and its holds. Nothing new is recorded for it.

// IdleCauses is the causes of a moment no member runs, in their
// precedence: such a moment is the first's that holds then, and
// "other" when none does (decision 202). A paused moment is dropped
// from every figure but Paused (Throughput.Paused): it is no time the
// swarm could run.
//
//   - owner held: the owner's batch held, from a batch run's collection
//     whose outcome was failed or blocked to the next owner run's start or
//     the swarm's resume;
//   - held proposals: a proposal the swarm created whose body declares a
//     `Depends:` on another issue, from its opening to its first architect
//     run, its closing or the closing of the last issue it declares;
//   - blocked: an issue waiting after a run's blocked outcome, from that
//     run's collection to the issue's next run (or its closing);
//   - capacity: a role waiting after a run's capacity fault (section
//     7.10), from its collection to that role's next run.
var IdleCauses = []string{"owner held", "held proposals", "blocked", "capacity", "other"}

// Span is a stretch of time, From included, To not.
type Span struct{ From, To time.Time }

// Throughput is a window's throughput: its length and the part of it
// paused (dropped from the rest), in minutes; the member-minutes run in
// the unpaused part, by kind (a role, or "check" for a check's container,
// a worker's or a merge or main check's); max_members as swarm.json
// declares it now; the unpaused minutes no member ran (Zero) and with
// max_members or more running (AtMax); the zero-member minutes by cause
// (IdleCauses); the owner's runs started in the window, the proposals
// they created (`creating` lines) and its holds (count, minutes in the
// window); and the lead-time segments of the window's first slices.
type Throughput struct {
	Minutes, Paused float64
	MemberMinutes   float64
	ByKind          map[string]float64
	MaxMembers      int
	Zero, AtMax     float64
	Idle            map[string]float64
	OwnerRuns       int
	Proposals       int
	Holds           int
	HeldMinutes     float64
	Lead            [4][]float64 // hours: opened → architect, architect → planned, planned → first worker, first worker → merged
	LeadSkipped     int          // first slices left out: no architect or no worker run on record
}

// LeadSegments names Throughput.Lead's segments, in order.
var LeadSegments = []string{"opened → architect", "architect → planned", "planned → first worker", "first worker → merged"}

// Unpaused is the window's minutes less the paused ones.
func (t Throughput) Unpaused() float64 { return t.Minutes - t.Paused }

// MeanMembers is the members running on average over the unpaused
// minutes, 0 for none.
func (t Throughput) MeanMembers() float64 {
	if t.Unpaused() <= 0 {
		return 0
	}
	return t.MemberMinutes / t.Unpaused()
}

// Used is the member-minutes over max_members × the unpaused minutes, 0
// for none.
func (t Throughput) Used() float64 {
	if t.Unpaused() <= 0 || t.MaxMembers <= 0 {
		return 0
	}
	return t.MemberMinutes / (float64(t.MaxMembers) * t.Unpaused())
}

// LargestIdle is the cause with the most zero-member minutes, "" when no
// minute was idle; ties go to the cause first in IdleCauses.
func (t Throughput) LargestIdle() string {
	best, at := "", 0.0
	for _, c := range IdleCauses {
		if m := t.Idle[c]; m > at {
			best, at = c, m
		}
	}
	return best
}

// timedRun is a run as the timeline reads its record: its issue, its
// word (a role, or merge or main for a check), its container's span (zero
// for what it lacks), whether that is still running (no end, the run not
// collected), its check's spans (a rerun's beside the first's; no end for
// one still running), its last outcome, whether it ended in a capacity
// fault and the proposals it created.
type timedRun struct {
	n          int
	word       string
	start, end time.Time
	checks     []Span
	open       bool
	outcome    string
	capacity   bool
	proposed   int
	launched   bool
}

// collected is when the run's record was last written as far as its
// lines date it, the later of its container's and its check's end: the
// collection follows at the next pass (the collection-time
// approximation, decision 202). Zero when neither ended.
func (r timedRun) collected() time.Time {
	at := r.end
	for _, c := range r.checks {
		if c.To.After(at) {
			at = c.To
		}
	}
	return at
}

// readTimedRuns reads every run's record under state, members' and
// checks', for the timeline.
func readTimedRuns(fs ops.FS, st state.Dir) ([]timedRun, error) {
	runs, err := Runs(fs, st)
	if err != nil {
		return nil, err
	}
	var out []timedRun
	for _, r := range runs {
		res, err := r.Result(fs)
		if err != nil {
			return nil, err
		}
		if res == nil {
			continue
		}
		out = append(out, timedRunOf(r, res))
	}
	sortRuns(out)
	return out, nil
}

// sortRuns orders runs by their starts, as the timeline reads them.
func sortRuns(runs []timedRun) {
	slices.SortStableFunc(runs, func(a, b timedRun) int { return a.start.Compare(b.start) })
}

// timedRunOf is run r, its result res, as the timeline reads it.
func timedRunOf(r Run, res Result) timedRun {
	t := timedRun{n: r.N, word: r.Word(), outcome: res.LastOutcome(), proposed: res.Proposed()}
	t.start, t.end = res.Span()
	t.checks = checkSpans(res)
	t.open = !res.Collected() && !t.start.IsZero() && t.end.IsZero() && !res.Ended()
	if reason, ok := res.Fault(); ok && isCapacity(reason) {
		t.capacity = true
	}
	t.launched = !t.start.IsZero()
	return t
}

// checkSpans is each time the run's check ran: before its `check rerun`
// and after it (section 7.9), each to its `check exited` or `check
// timeout`; one with neither has no end while the run is not collected,
// and is left out once it is.
func checkSpans(res Result) []Span {
	var out []Span
	from := 0
	for i := 0; i <= len(res); i++ {
		if i < len(res) && !strings.HasPrefix(res[i], keyRerun.word+": ") {
			continue
		}
		part := res[from:i]
		from = i + 1
		start, end := part.CheckSpan()
		for _, l := range part {
			if f := strings.Fields(l); len(f) == 3 && stepKey("check", "timeout").of(l) {
				end, _ = time.Parse(time.RFC3339, f[2])
			}
		}
		if start.IsZero() || end.IsZero() && res.Collected() {
			continue
		}
		out = append(out, Span{start, end})
	}
	return out
}

// timeline is what Throughput is measured from: the window, max_members,
// the runs (in the order of their starts), the issues as the forge has
// them (open and closed, or what status read), the paused spans and the
// swarm's resumes (issue-0 resume interventions, none for status).
type timeline struct {
	from, to time.Time
	max      int
	runs     []timedRun
	issues   []forge.Issue
	paused   []Span
	resumes  []time.Time
}

// causeSpans is the spans each of IdleCauses but "other" holds over.
func (tl timeline) causeSpans() map[string][]Span {
	out := map[string][]Span{}
	end := tl.to
	byIssue := map[int][]timedRun{}
	byWord := map[string][]timedRun{}
	var owner []timedRun
	for _, r := range tl.runs {
		if !r.launched {
			continue
		}
		byIssue[r.n] = append(byIssue[r.n], r)
		byWord[r.word] = append(byWord[r.word], r)
		if r.n == 0 && r.word == string(declare.OwnerRole) {
			owner = append(owner, r)
		}
	}
	next := func(rs []timedRun, after time.Time) (time.Time, bool) {
		for _, r := range rs {
			if r.start.After(after) {
				return r.start, true
			}
		}
		return time.Time{}, false
	}
	closed := map[int]time.Time{}
	for _, is := range tl.issues {
		if !is.Closed.IsZero() {
			closed[is.Number] = is.Closed
		}
	}
	upTo := func(from time.Time, ends ...time.Time) Span {
		to := end
		for _, e := range ends {
			if !e.IsZero() && e.After(from) && e.Before(to) {
				to = e
			}
		}
		return Span{from, to}
	}
	for _, r := range owner {
		if r.outcome != "failed" && r.outcome != "blocked" || r.collected().IsZero() {
			continue
		}
		c := r.collected()
		n, _ := next(owner, c)
		var resume time.Time
		for _, t := range tl.resumes {
			if t.After(c) {
				resume = t
				break
			}
		}
		out["owner held"] = append(out["owner held"], upTo(c, n, resume))
	}
	for _, is := range tl.issues {
		m, ok := marked(withoutPulls(is.Body))
		if !ok || !m.Role.Proposes() {
			continue
		}
		deps, ok := declaredIn(swarmText(withoutPulls(is.Body)))
		deps = slices.DeleteFunc(deps, func(d int) bool { return d == is.Number })
		if !ok || len(deps) == 0 {
			continue
		}
		// freed is when the last declared issue closed, zero while one is
		// open (or was not read).
		var freed time.Time
		for _, d := range deps {
			at, ok := closed[d]
			if !ok {
				freed = time.Time{}
				break
			}
			if at.After(freed) {
				freed = at
			}
		}
		if !freed.IsZero() && !freed.After(is.Created) {
			continue
		}
		var first time.Time
		for _, r := range byIssue[is.Number] {
			if r.word == string(declare.ArchitectRole) {
				first = r.start
				break
			}
		}
		out["held proposals"] = append(out["held proposals"], upTo(is.Created, first, closed[is.Number], freed))
	}
	for _, r := range tl.runs {
		c := r.collected()
		if c.IsZero() {
			continue
		}
		if r.n > 0 && r.outcome == "blocked" {
			n, _ := next(byIssue[r.n], c)
			out["blocked"] = append(out["blocked"], upTo(c, n, closed[r.n]))
		}
		if r.capacity {
			n, _ := next(byWord[r.word], c)
			out["capacity"] = append(out["capacity"], upTo(c, n))
		}
	}
	return out
}

// edge is a span's edge in the sweep: when, its track (0 the members,
// 1 the pause, then the causes in IdleCauses' order, then a kind's
// members), and +1 or -1.
type edge struct {
	at    time.Time
	track int
	d     int
}

// measure sweeps the window: the members' spans (each its kind's), the
// pause and the causes' spans, clipped to it.
func (tl timeline) measure() Throughput {
	t := Throughput{MaxMembers: tl.max, ByKind: map[string]float64{}, Idle: map[string]float64{}}
	if !tl.to.After(tl.from) {
		return t
	}
	t.Minutes = tl.to.Sub(tl.from).Minutes()
	causes := tl.causeSpans()
	kinds := map[string]int{}
	var kindNames []string
	tracks := 2 + len(IdleCauses)
	var evs []edge
	add := func(sp Span, track int) {
		from, to := sp.From, sp.To
		if from.Before(tl.from) {
			from = tl.from
		}
		if to.After(tl.to) {
			to = tl.to
		}
		if !to.After(from) {
			return
		}
		evs = append(evs, edge{from, track, 1}, edge{to, track, -1})
	}
	kindTrack := func(kind string) int {
		i, ok := kinds[kind]
		if !ok {
			i = tracks + len(kindNames)
			kinds[kind] = i
			kindNames = append(kindNames, kind)
		}
		return i
	}
	for _, r := range tl.runs {
		if r.open {
			r.end = tl.to // still running: it runs to the window's end
		}
		if !r.start.IsZero() && r.end.After(r.start) && r.word != string(MergeCheck) && r.word != string(MainCheck) {
			add(Span{r.start, r.end}, 0)
			add(Span{r.start, r.end}, kindTrack(r.word))
		}
		for _, c := range r.checks {
			if c.To.IsZero() {
				c.To = tl.to // still running
			}
			if c.To.After(c.From) {
				add(c, 0)
				add(c, kindTrack("check"))
			}
		}
	}
	for _, sp := range tl.paused {
		add(sp, 1)
	}
	for i, c := range IdleCauses {
		for _, sp := range causes[c] {
			add(sp, 2+i)
		}
	}
	sort.SliceStable(evs, func(i, j int) bool { return evs[i].at.Before(evs[j].at) })
	count := make([]int, tracks+len(kindNames))
	at := tl.from
	step := func(until time.Time) {
		d := until.Sub(at).Minutes()
		if d <= 0 {
			return
		}
		if count[1] > 0 {
			t.Paused += d
			return
		}
		t.MemberMinutes += float64(count[0]) * d
		for k, i := range kinds {
			if count[i] > 0 {
				t.ByKind[k] += float64(count[i]) * d
			}
		}
		if tl.max > 0 && count[0] >= tl.max {
			t.AtMax += d
		}
		if count[0] > 0 {
			return
		}
		t.Zero += d
		cause := "other"
		for i, c := range IdleCauses[:len(IdleCauses)-1] {
			if count[2+i] > 0 {
				cause = c
				break
			}
		}
		t.Idle[cause] += d
	}
	for _, e := range evs {
		step(e.at)
		at = e.at
		count[e.track] += e.d
	}
	step(tl.to)
	for _, sp := range causes["owner held"] {
		if sp.To.After(tl.from) && sp.From.Before(tl.to) {
			t.Holds++
			from, to := sp.From, sp.To
			if from.Before(tl.from) {
				from = tl.from
			}
			if to.After(tl.to) {
				to = tl.to
			}
			t.HeldMinutes += to.Sub(from).Minutes()
		}
	}
	for _, r := range tl.runs {
		if r.n == 0 && r.word == string(declare.OwnerRole) && r.launched && !r.start.Before(tl.from) && r.start.Before(tl.to) {
			t.OwnerRuns++
			t.Proposals += r.proposed
		}
	}
	return t
}

// leadTimes adds to t the lead-time segments of each first slice (the
// issue's opening and its merge): its first architect run's start, the
// end of its first architect run posted from then (else that first
// run's), its first worker run's start, its merge; a slice whose issue
// has no architect or no worker run on record is skipped.
func (tl timeline) leadTimes(t *Throughput, firsts []SliceScore) {
	byIssue := map[int][]timedRun{}
	for _, r := range tl.runs {
		if r.launched {
			byIssue[r.n] = append(byIssue[r.n], r)
		}
	}
	for _, sl := range firsts {
		var arch, work []timedRun
		for _, r := range byIssue[sl.N] {
			switch r.word {
			case string(declare.ArchitectRole):
				arch = append(arch, r)
			case string(declare.WorkerRole):
				work = append(work, r)
			}
		}
		if len(arch) == 0 || len(work) == 0 {
			t.LeadSkipped++
			continue
		}
		planned := arch[0]
		for _, r := range arch {
			if r.outcome == "posted" {
				planned = r
				break
			}
		}
		points := []time.Time{sl.From, arch[0].start, planned.collected(), work[0].start, sl.At}
		if planned.collected().IsZero() { // no end on record: nothing to time the plan by
			t.LeadSkipped++
			continue
		}
		for i := range 4 {
			t.Lead[i] = append(t.Lead[i], points[i+1].Sub(points[i]).Hours())
		}
	}
}

// Quartiles is xs' first quartile, median and third quartile, by the
// exclusive method (positions p(n+1), interpolated, clamped to the
// ends); ok false for none.
func Quartiles(xs []float64) (q1, q2, q3 float64, ok bool) {
	if len(xs) == 0 {
		return 0, 0, 0, false
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	at := func(p float64) float64 {
		pos := p*float64(len(s)+1) - 1
		if pos <= 0 {
			return s[0]
		}
		if pos >= float64(len(s)-1) {
			return s[len(s)-1]
		}
		i := int(math.Floor(pos))
		return s[i] + (pos-float64(i))*(s[i+1]-s[i])
	}
	return at(0.25), at(0.5), at(0.75), true
}
