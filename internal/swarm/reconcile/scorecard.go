package reconcile

import (
	"errors"
	"fmt"
	iofs "io/fs"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"daisy/internal/metrics"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/mirror"
)

// The scorecard (section 11, swarm metrics --scorecard; decision 0156):
// one row per merged slice, read from the metrics CSV of the home
// <state>/home names, the merges in the mirrors (ReadMerges) and each
// merged issue's opening on the forge, and a summary over a window. It
// writes nothing.

// Scorecard is the swarm's scorecard: the CSV it read, the mirrors' last
// fetch, the window (Since, zero for every record; Until, zero for none;
// Start, Since or else the swarm's first record or merge not after
// Until; End, Until or now, whichever is earlier), a row per slice
// merged in the window, in the order of the merges, and the window's
// summary, and the window's runs by configuration (R3-12) and by role
// (decision 196).
type Scorecard struct {
	File                     string
	Fetched                  time.Time
	Since, Until, Start, End time.Time
	Slices                   []SliceScore
	Summary                  ScoreSummary
	Configs                  []ConfigScore
	Roles                    []RoleScore
	Throughput               Throughput   // the window's (decision 202)
	Plans                    PlanScore    // the window's (decision 204)
	Classes                  []ClassScore // the window's merged slices by class, Classes' order (decision 204)
	MaxRounds                int          // max_rounds as swarm.json declares it now
	Surface                  Surface      // the window's (decision 205)
}

// RoleScore is the window's runs of one role (Model ""), or of one model
// in it, as their rows and results record them (section 11, The
// scorecard, By role): the runs; Input, the tokens_in of the WithUsage
// runs that report usage; each measured run's system.md and prompt.md
// bytes (its result's context lines, Result.Context); each counted
// run's tool calls (its calls line); and a role's runs by model, in the
// order of their first run. Text is each measured run's bytes of the
// swarm's own text, a slice per SwarmTextBlocks block (decision 205).
type RoleScore struct {
	Role, Model      string
	Runs             int
	Input, WithUsage int
	System, Prompt   []int
	Calls            []int
	Text             [][]int
	Models           []RoleScore
}

// add counts a run of the role's, or of the model's, its row r and its
// result res (none when its folder is gone); a run whose launch failed
// is unmeasured and uncounted, whatever its lines: no member ran.
func (rs *RoleScore) add(r metrics.Row, res Result) {
	rs.Runs++
	if r.TokensIn != "" {
		rs.Input += atoi(r.TokensIn)
		rs.WithUsage++
	}
	if res.LaunchFailed() {
		return
	}
	if _, bytes, ok := res.Context(); ok {
		rs.System = append(rs.System, bytes["system"])
		rs.Prompt = append(rs.Prompt, bytes["prompt"])
		rs.addText(bytes)
	}
	if n, ok := res.Calls(); ok {
		rs.Calls = append(rs.Calls, n)
	}
}

// MedianInt is the median of xs, the mean of the middle two for an even
// count (rounded down); 0 for none.
func MedianInt(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	xs = slices.Clone(xs)
	slices.Sort(xs)
	m := xs[len(xs)/2]
	if len(xs)%2 == 0 {
		m = (xs[len(xs)/2-1] + m) / 2
	}
	return m
}

// Usage is a set of records' usage: the input not read from a cache
// (tokens_in less tokens_cached, all of it for a row with no
// tokens_cached), the cached and the output tokens, over the rows that
// report usage, NoUsage those that do not; the estimate at list price
// (cost_estimated), Unpriced the rows with none, counted as $0.
type Usage struct {
	Uncached, Cached, Output int
	NoUsage                  int
	Cost                     float64
	Unpriced                 int
}

// ConfigScore is one role's runs under one configuration, its provider,
// model, effort and config hash as their rows record them (R3-12, the
// config hash since R3-12b; "" for rows without one): the
// runs, their usage, the stops (as a slice's are counted), and for a
// reviewer, the review_effect summed over the runs that record one,
// Known of them.
type ConfigScore struct {
	Role, Provider, Model, Effort, ConfigHash string
	Runs                                      int
	Usage
	Stops         int
	Effect, Known int
	Balance
	// The window's merged slices with a run of this configuration's, and
	// the lines added and removed of those measured (SliceScore.Lines;
	// decision 202).
	Merged         int
	Added, Removed []int
}

// Balance is a reviewer configuration's side of the balance (section
// 7.11, rule 7): the merged heads its runs approved, their approval
// standing, and those slices' escapes; the follow-up items its runs
// raised, and those proved real.
type Balance struct {
	Approved, Escaped  int
	Raised, RaisedReal int
}

// SliceScore is one merged slice's row: its merge; From, when its time
// starts (the issue's opening on the forge for the issue's first merged
// slice, FromOpening, else the issue's previous merge); its records'
// figures (a record is the slice's when it is of the issue and dated
// after the previous merge and not after this one; the record of the
// `merge` verb's intervention, made once the merge is, is the slice's
// whose merge is the last not after it): the runs by role; their usage;
// the highest review round; the stops by cause (runs whose outcome is
// blocked or question, or whose cause is set; "none" for a stop with no
// cause); the interventions by type.
type SliceScore struct {
	Merge
	From        time.Time
	FromOpening bool
	Runs        map[string]int
	Usage
	Rounds        int
	Stops         map[string]int
	Interventions map[string]int
	Escapes       Escapes
	FollowUp      int            // its follow-up's issue, 0 for none
	Items         []FollowUpItem // the follow-up's items, in its order
	Approvers     []string       // the reviewer runs whose approval of its head stood
	Lines         *metrics.Lines // its merge commit's lines against base's first parent, nil when unmeasured (decision 202)
	// Its issue's class as ClassOf reads it when the scorecard runs; its
	// reviewer runs' posted reviews, those requesting changes (their
	// out.md's verdict) and their tokens_in, by role (decision 204). Read
	// for the slices merged in the window.
	Class                          string
	Reviews, Requests, ReviewInput map[string]int
}

// Size is the slice's lines added and removed, code, tests and prose
// (binary files aside); ok false when unmeasured.
func (sc SliceScore) Size() (added, removed int, ok bool) {
	if sc.Lines == nil {
		return 0, 0, false
	}
	l := sc.Lines
	return l.CodeAdded + l.TestsAdded + l.ProseAdded, l.CodeRemoved + l.TestsRemoved + l.ProseRemoved, true
}

// FollowUpItem is an item of a merged slice's follow-up (section 7.11,
// Follow-ups): the run that raised it, `<n>-<role>-<k>`, and whether it
// proved real, a `Follow-up: #<f> <i>` line naming it in the body of an
// issue with a merged slice (The balance).
type FollowUpItem struct {
	Run  string
	Real bool
}

// ProvedReal is how many of the slice's follow-up items proved real.
func (sc SliceScore) ProvedReal() int {
	n := 0
	for _, it := range sc.Items {
		if it.Real {
			n++
		}
	}
	return n
}

// Escapes is a merged slice's escapes (section 7.11, The balance), each
// made up to --until: its merge reverted; the issues of forge.repo, open
// or closed, whose body holds a line `Defect in: <name>#<m>` for its pull
// request (Filed); the commits on base's first-parent line in a mirror
// that are no swarm merge and whose message holds that line (ByHand).
type Escapes struct {
	Reverted      bool
	Filed, ByHand int
}

// Count is how many escapes e holds.
func (e Escapes) Count() int {
	n := e.Filed + e.ByHand
	if e.Reverted {
		n++
	}
	return n
}

// ScoreSummary is the window's figures: the slices merged in it, and of
// the swarm's records dated in it (every issue's, the batch's included,
// merged or not), the runs, their input (tokens_in, the cache's
// included), the worker runs and those that stopped (outcome blocked or
// question), and the interventions; and the escapes and follow-up items
// of the slices merged in it, summed (section 7.11, The balance).
type ScoreSummary struct {
	Merges, Runs, Input     int
	WorkerRuns, WorkerStops int
	Interventions           int
	Escapes                 EscapeTotals
	Items, ProvedReal       int
	Blocking                map[string]int // the window's posted reviews' blocking findings, by kind
}

// EscapeTotals is the escapes of the window's merged slices (section
// 7.11, The balance): the slices reverted, the issues filed and the hand
// fixes, each counted per slice it names.
type EscapeTotals struct {
	Reverted, Filed, ByHand int
}

// Count is how many escapes t holds.
func (t EscapeTotals) Count() int { return t.Reverted + t.Filed + t.ByHand }

// Days is the window's length in days.
func (c Scorecard) Days() float64 { return c.End.Sub(c.Start).Hours() / 24 }

// scoreRecord is a row of the swarm's in the CSV as the scorecard reads
// it: the row, its time and its issue.
type scoreRecord struct {
	metrics.Row
	when time.Time
	n    int
}

// Scorecard reads the scorecard of the records and merges at or after
// since (every one when it is zero), its slices' openings through
// s.Forge. The records and merges after until (none when it is zero)
// are left out altogether, of the slices' rows as of the summary.
func (s *Swarm) Scorecard(since, until time.Time) (Scorecard, error) {
	c := Scorecard{Since: since, Until: until, Start: since, End: s.O.Now().UTC(), Summary: ScoreSummary{Blocking: map[string]int{}}, Plans: newPlanScore(), MaxRounds: s.Cfg.MaxRounds}
	after := func(t time.Time) bool { return !until.IsZero() && t.After(until) }
	if !until.IsZero() && until.Before(c.End) {
		c.End = until
	}
	file, b, err := s.metricsCSV()
	c.File = file
	if err != nil {
		return c, err
	}
	latest, err := metrics.Latest(b)
	if err != nil {
		return c, fmt.Errorf("cannot read %s: %v", file, err)
	}
	var recs []scoreRecord
	for _, r := range latest {
		if r.Source != s.Cfg.Forge.Repo || r.Kind != metrics.SwarmRun && r.Kind != metrics.Intervention {
			continue
		}
		when, err := time.Parse(time.RFC3339, r.When)
		if err != nil {
			return c, fmt.Errorf("%s: %s's when is not an RFC 3339 time (got: %s)", file, r.Unit, r.When)
		}
		if after(when) {
			continue
		}
		n, err := strconv.Atoi(strings.SplitN(r.Unit, "-", 2)[0])
		if err != nil {
			return c, fmt.Errorf("%s: %s names no issue", file, r.Unit)
		}
		recs = append(recs, scoreRecord{r, when.UTC(), n})
	}
	slices.SortFunc(recs, func(a, b scoreRecord) int { return a.when.Compare(b.when) })
	merges, fetched, _, err := ReadMerges(s.O, s.state(), s.Cfg.Base, until)
	if err != nil {
		return c, err
	}
	c.Fetched = fetched
	merges = slices.DeleteFunc(merges, func(m Merge) bool { return after(m.At) })
	if c.Start.IsZero() {
		if len(recs) > 0 {
			c.Start = recs[0].when
		}
		if len(merges) > 0 && (c.Start.IsZero() || merges[0].At.Before(c.Start)) {
			c.Start = merges[0].At
		}
	}

	byIssue := map[int][]int{} // an issue's merges, by their index, in time order
	for i, m := range merges {
		byIssue[m.N] = append(byIssue[m.N], i)
	}
	rows := make([]SliceScore, len(merges))
	for i, m := range merges {
		rows[i] = SliceScore{Merge: m, Runs: map[string]int{}, Stops: map[string]int{}, Interventions: map[string]int{}, Escapes: Escapes{Reverted: m.Reverted},
			Reviews: map[string]int{}, Requests: map[string]int{}, ReviewInput: map[string]int{}}
	}
	var issues []forge.Issue // forge.repo's, open and closed, opened up to until
	for _, state := range []forge.State{forge.Open, forge.Closed} {
		is, err := s.Forge.Issues(state, "")
		if err != nil {
			return c, fmt.Errorf("cannot read the issues: %v", err)
		}
		issues = append(issues, slices.DeleteFunc(is, func(i forge.Issue) bool { return after(i.Created) })...)
	}
	slices.SortFunc(issues, func(a, b forge.Issue) int { return a.Number - b.Number })
	if err := s.escapes(rows, issues, after); err != nil {
		return c, err
	}
	owner, _, _ := strings.Cut(s.Cfg.Forge.Repo, "/")
	followUps(rows, issues, owner)
	roles := map[string]int{}           // a role's index in c.Roles
	configs := map[string]int{}         // a configuration's index in c.Configs
	ofRun := map[string]int{}           // a window's run's configuration, by its index
	merged := map[int]map[int]bool{}    // a configuration's merged slices, by their indexes in merges
	reviews := map[slotOf]scoreRecord{} // a slice's newest posted review of a role
	planned := map[int]bool{}           // the issues whose first plan is read
	var stops []planStop                // the window's worker stops with cause plan
	for _, r := range recs {
		if i, ok := sliceOfRecord(r, merges, byIssue[r.n]); ok {
			rows[i].add(r)
			if r.Kind == metrics.SwarmRun && declare.Role(r.Role).Reviews() && r.Outcome == "posted" {
				k := slotOf{i, declare.Role(r.Role)}
				if last, ok := reviews[k]; !ok || runNumber(last.Unit) < runNumber(r.Unit) {
					reviews[k] = r
				}
			}
			if r.Kind == metrics.SwarmRun && declare.Role(r.Role).Reviews() && !merges[i].At.Before(since) {
				if err := s.addReview(&rows[i], r); err != nil {
					return c, err
				}
			}
		}
		first := r.Kind == metrics.SwarmRun && r.n > 0 && declare.Role(r.Role) == declare.ArchitectRole && r.Outcome == "posted" && !planned[r.n]
		if first {
			planned[r.n] = true
		}
		if r.when.Before(since) {
			continue
		}
		if first {
			c.Plans.firstPlan(r)
		}
		if r.Kind == metrics.SwarmRun {
			if st, ok := c.Plans.add(r); ok {
				stops = append(stops, st)
			}
		}
		switch r.Kind {
		case metrics.Intervention:
			c.Summary.Interventions++
		case metrics.SwarmRun:
			key := strings.Join([]string{r.Role, r.Provider, r.Model, r.Effort, r.ConfigHash}, "\x00")
			i, ok := configs[key]
			if !ok {
				i = len(c.Configs)
				configs[key] = i
				c.Configs = append(c.Configs, ConfigScore{Role: r.Role, Provider: r.Provider, Model: r.Model, Effort: r.Effort, ConfigHash: r.ConfigHash})
			}
			c.Configs[i].add(r)
			ofRun[r.Unit] = i
			if j, ok := sliceOfRecord(r, merges, byIssue[r.n]); ok && !merges[j].At.Before(since) {
				if merged[i] == nil {
					merged[i] = map[int]bool{}
				}
				merged[i][j] = true
			}
			if err := s.byRole(&c, roles, r); err != nil {
				return c, err
			}
			if err := s.countBlocking(r, c.Summary.Blocking); err != nil {
				return c, err
			}
			c.Summary.Runs++
			c.Summary.Input += atoi(r.TokensIn)
			if declare.Role(r.Role) == declare.WorkerRole {
				c.Summary.WorkerRuns++
				if r.Outcome == "blocked" || r.Outcome == "question" {
					c.Summary.WorkerStops++
				}
			}
		}
	}
	if err := s.approvers(rows, reviews); err != nil {
		return c, err
	}
	for _, row := range rows {
		for _, run := range row.Approvers {
			if i, ok := ofRun[run]; ok {
				c.Configs[i].Approved++
				c.Configs[i].Escaped += row.Escapes.Count()
			}
		}
		for _, it := range row.Items {
			if i, ok := ofRun[it.Run]; ok {
				c.Configs[i].Raised++
				if it.Real {
					c.Configs[i].RaisedReal++
				}
			}
		}
	}
	// The window's merged slices measured (decision 202), each
	// configuration's sizes from those its runs were on.
	g := mirror.Git{O: s.O, State: s.state()}
	for i, m := range merges {
		if m.At.Before(since) || m.SHA == "" {
			continue
		}
		if l, err := metrics.Measure(s.O, g.Mirror(m.Repo), m.SHA+"^1.."+m.SHA); err == nil {
			rows[i].Lines = &l
		}
	}
	for i := range c.Configs {
		for _, j := range slices.Sorted(maps.Keys(merged[i])) {
			c.Configs[i].Merged++
			if a, r, ok := rows[j].Size(); ok {
				c.Configs[i].Added = append(c.Configs[i].Added, a)
				c.Configs[i].Removed = append(c.Configs[i].Removed, r)
			}
		}
	}
	// The roles in their order, the QA's last and any other after it;
	// each role's configurations in the order of their first run.
	order := func(role declare.Role) int {
		if i := slices.Index(declare.AllRoles, role); i >= 0 {
			return i
		}
		return len(declare.AllRoles)
	}
	slices.SortStableFunc(c.Configs, func(a, b ConfigScore) int { return order(declare.Role(a.Role)) - order(declare.Role(b.Role)) })
	slices.SortStableFunc(c.Roles, func(a, b RoleScore) int { return order(declare.Role(a.Role)) - order(declare.Role(b.Role)) })
	read := map[int]forge.Issue{} // a merged issue, with its comments
	login := s.SwarmLogin
	for i, m := range merges {
		if m.At.Before(since) {
			continue
		}
		row := rows[i]
		is, ok := read[m.N]
		if !ok {
			var err error
			if is, err = s.Forge.Issue(m.N); err != nil {
				return c, fmt.Errorf("cannot read #%d's opening: %v", m.N, err)
			}
			read[m.N] = is
			if login == "" {
				acct, err := s.Forge.Login()
				if err != nil {
					return c, fmt.Errorf("cannot read the swarm's login: %v", err)
				}
				login = acct.Login
			}
		}
		row.Class = ClassOf(is, login, s.Cfg.Trusted)
		if j := slices.Index(byIssue[m.N], i); j > 0 {
			row.From = merges[byIssue[m.N][j-1]].At
		} else {
			row.From, row.FromOpening = is.Created.UTC(), true
		}
		c.Slices = append(c.Slices, row)
		c.Summary.Merges++
		if row.Escapes.Reverted {
			c.Summary.Escapes.Reverted++
		}
		c.Summary.Escapes.Filed += row.Escapes.Filed
		c.Summary.Escapes.ByHand += row.Escapes.ByHand
		c.Summary.Items += len(row.Items)
		c.Summary.ProvedReal += row.ProvedReal()
	}
	if !c.Start.IsZero() {
		tl, err := s.timeline(c, recs, issues)
		if err != nil {
			return c, err
		}
		c.Throughput = tl.measure()
		var firsts []SliceScore
		for _, row := range c.Slices {
			if row.FromOpening {
				firsts = append(firsts, row)
			}
		}
		tl.leadTimes(&c.Throughput, firsts)
		c.Plans.waits(stops, tl.runs, c.End)
	}
	c.Classes = ByClass(c.Slices, s.Cfg.MaxRounds)
	c.Surface = s.surface(recs, issues, since)
	return c, nil
}

// addReview counts the reviewer run r in its slice's reviews (decision
// 204): its tokens_in, and when posted, the review, and its request for
// changes when its out.md's verdict is one (a run whose out.md is gone
// requested none).
func (s *Swarm) addReview(row *SliceScore, r scoreRecord) error {
	row.ReviewInput[r.Role] += atoi(r.TokensIn)
	if r.Outcome != "posted" {
		return nil
	}
	row.Reviews[r.Role]++
	out, err := Run{Dir: s.state().Run(r.Unit)}.Output(s.O.FS())
	if errors.Is(err, iofs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if verdictOf(string(out)) == "request-changes" {
		row.Requests[r.Role]++
	}
	return nil
}

// pauseGrace is how long after a pause a launch begun before it may
// still start its container.
const pauseGrace = 5 * time.Minute

// timeline is the scorecard's window as Throughput reads it (decision
// 202): every run's record under <state>/runs; the pauses, each from an
// issue-0 pause intervention to the next issue-0 resume, the next member
// launched or the window's end, and <state>/paused's from its time; the resumes; the issues read.
func (s *Swarm) timeline(c Scorecard, recs []scoreRecord, issues []forge.Issue) (timeline, error) {
	runs, err := readTimedRuns(s.O.FS(), s.state())
	if err != nil {
		return timeline{}, err
	}
	tl := timeline{from: c.Start, to: c.End, max: s.Cfg.MaxMembers, runs: runs, issues: issues}
	var open time.Time
	// closePause ends the open pause at until, or at the first member
	// launched in it: a paused swarm launches none, so it was resumed by
	// then, by a resume made without --type. A launch already past the
	// pause's check when it was made may start pauseGrace after it.
	closePause := func(until time.Time) {
		for _, m := range runs {
			if m.launched && m.start.After(open.Add(pauseGrace)) && m.start.Before(until) {
				until = m.start
				break
			}
		}
		tl.paused = append(tl.paused, Span{open, until})
		open = time.Time{}
	}
	for _, r := range recs {
		if r.Kind != metrics.Intervention || r.n != 0 {
			continue
		}
		switch r.Outcome {
		case "pause":
			if !open.IsZero() && slices.ContainsFunc(runs, func(m timedRun) bool {
				return m.launched && m.start.After(open.Add(pauseGrace)) && m.start.Before(r.when)
			}) {
				closePause(r.when) // resumed untyped since, and paused again
			}
			if open.IsZero() {
				open = r.when
			}
		case "resume":
			tl.resumes = append(tl.resumes, r.when)
			if !open.IsZero() {
				closePause(r.when)
			}
		}
	}
	if !open.IsZero() {
		closePause(c.End)
	}
	if b, err := s.O.FS().ReadFile(s.state().Paused()); err == nil {
		if at, err := time.Parse(time.RFC3339, PausedSince(b).Since); err == nil {
			tl.paused = append(tl.paused, Span{at.UTC(), c.End})
		}
	}
	return tl, nil
}

// byRole counts the window's run r in c.Roles, under its role and its
// model there (roles its role's index), its result read from its run's
// folder (a run whose folder is gone counts as unmeasured).
func (s *Swarm) byRole(c *Scorecard, roles map[string]int, r scoreRecord) error {
	res, err := Run{Dir: s.state().Run(r.Unit)}.Result(s.O.FS())
	if err != nil {
		return err
	}
	i, ok := roles[r.Role]
	if !ok {
		i = len(c.Roles)
		roles[r.Role] = i
		c.Roles = append(c.Roles, RoleScore{Role: r.Role})
	}
	rs := &c.Roles[i]
	rs.add(r.Row, res)
	j := slices.IndexFunc(rs.Models, func(m RoleScore) bool { return m.Model == r.Model })
	if j < 0 {
		j = len(rs.Models)
		rs.Models = append(rs.Models, RoleScore{Role: r.Role, Model: r.Model})
	}
	rs.Models[j].add(r.Row, res)
	return nil
}

// defectIn is a line naming a merged swarm pull request a defect is in
// (section 7.11, The balance).
var defectIn = regexp.MustCompile(`^Defect in: ([^\s#]+)#([0-9]+)$`)

// defects is the pull requests text's `Defect in: <name>#<m>` lines
// name, each once, as `<name>#<m>`.
func defects(text string) map[string]bool {
	named := map[string]bool{}
	for _, l := range strings.Split(text, "\n") {
		if m := defectIn.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			named[fmt.Sprintf("%s#%d", m[1], atoi(m[2]))] = true
		}
	}
	return named
}

// escapes counts each merged slice's escapes filed and fixed by hand
// (Escapes): of issues, those whose body names its pull request on a
// `Defect in:` line; of the commits on base's first-parent line in each
// declared repository's mirror, not after until (after), those no swarm
// merge whose message names it.
func (s *Swarm) escapes(rows []SliceScore, issues []forge.Issue, after func(time.Time) bool) error {
	named := map[string]*SliceScore{}
	merged := map[string]bool{}
	for i, r := range rows {
		merged[r.SHA] = true
		if r.Pull > 0 {
			named[fmt.Sprintf("%s#%d", r.Repo, r.Pull)] = &rows[i]
		}
	}
	for _, is := range issues {
		for k := range defects(is.Body) {
			if r := named[k]; r != nil {
				r.Escapes.Filed++
			}
		}
	}
	g := mirror.Git{O: s.O, State: s.state()}
	ref := "refs/heads/" + s.Cfg.Base
	for _, repo := range s.Cfg.Repos {
		m := g.Mirror(repo.Name)
		if g.Head(m, ref) == "" {
			continue
		}
		out, err := g.Run(m, "log", "--first-parent", "--format=%x00%H %ct%n%B", ref, "--")
		if err != nil {
			return err
		}
		for _, entry := range strings.Split(out, "\x00")[1:] {
			head, body, _ := strings.Cut(entry, "\n")
			sha, at, _ := strings.Cut(head, " ")
			if merged[sha] || after(time.Unix(int64(atoi(at)), 0)) {
				continue
			}
			for k := range defects(body) {
				if r := named[k]; r != nil {
					r.Escapes.ByHand++
				}
			}
		}
	}
	return nil
}

// followUpNames is a proposal's line naming the items of a follow-up its
// job fixes (section 7.5): the follow-up's number and the items'.
var followUpNames = regexp.MustCompile(`^Follow-up: #([0-9]+) (.+)$`)

// followUpItem is an item of a follow-up as the reconciler numbers it
// (section 7.11, Follow-ups): its number, the role and the run's number
// that raised it.
var followUpItem = regexp.MustCompile(`^([0-9]+)\. ([a-z]+) run ([0-9]+), round [0-9]+: `)

// followUps fills each merged slice's follow-up from issues, in the order
// of their numbers: the first carrying swarm:follow-up that the
// reconciler filed for its pull request (followUpOf), its items each
// proved real when a `Follow-up:` line of an issue with a merged slice
// names it.
func followUps(rows []SliceScore, issues []forge.Issue, owner string) {
	merged := map[int]bool{}
	for _, r := range rows {
		merged[r.N] = true
	}
	fixed := map[[2]int]bool{} // a follow-up's number and an item's
	for _, is := range issues {
		if !merged[is.Number] {
			continue
		}
		for _, l := range strings.Split(is.Body, "\n") {
			if m := followUpNames.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
				for _, i := range strings.Split(m[2], ",") {
					fixed[[2]int{atoi(m[1]), atoi(strings.TrimSpace(i))}] = true
				}
			}
		}
	}
	for i := range rows {
		r := &rows[i]
		if r.Pull == 0 {
			continue
		}
		for _, is := range issues {
			if !slices.Contains(is.Labels, lifecycle.FollowUp) || !followUpOf(is.Body, owner, forge.Pull{Repo: r.Repo, Number: r.Pull}) {
				continue
			}
			r.FollowUp = is.Number
			for _, l := range strings.Split(followUpItems(is.Body), "\n") {
				if m := followUpItem.FindStringSubmatch(l); m != nil {
					r.Items = append(r.Items, FollowUpItem{Run: fmt.Sprintf("%d-%s-%s", r.N, m[2], m[3]), Real: fixed[[2]int{is.Number, atoi(m[1])}]})
				}
			}
			break
		}
	}
}

// slotOf is a merged slice, by its index, and a reviewer role.
type slotOf struct {
	i    int
	role declare.Role
}

// approvers fills each merged slice's Approvers from reviews, its newest
// posted review of each reviewer role: the run, when its out.md approves,
// or its request for changes stands as its approval would, overruled at
// the round limit (overruledReviews), and its `start` line is the head merged (a
// run whose files are gone approved nothing).
func (s *Swarm) approvers(rows []SliceScore, reviews map[slotOf]scoreRecord) error {
	fs := s.O.FS()
	runs, err := Runs(fs, s.state())
	if err != nil {
		return err
	}
	issues := map[int]bool{}
	for k := range reviews {
		issues[rows[k.i].N] = true
	}
	over, err := overruledReviews(fs, slices.DeleteFunc(runs, func(o Run) bool { return !issues[o.N] }))
	if err != nil {
		return err
	}
	for k, r := range reviews {
		i := k.i
		run := Run{Dir: s.state().Run(r.Unit), N: r.n, K: runNumber(r.Unit), Role: declare.Role(r.Role)}
		res, err := run.Result(fs)
		if err != nil {
			return err
		}
		out, err := run.Output(fs)
		if err != nil && !errors.Is(err, iofs.ErrNotExist) {
			return err
		}
		if (verdictOf(string(out)) == "approve" || over[r.Unit]) && res.Start() == rows[i].Head {
			rows[i].Approvers = append(rows[i].Approvers, r.Unit)
		}
	}
	for i := range rows {
		slices.Sort(rows[i].Approvers)
	}
	return nil
}

// BlockingKinds is the kinds of blocking finding, in the blocking
// sentence's order (section 7.11, The list, in the Task), then `unnamed`
// for a finding that names none.
var BlockingKinds = []string{"claim", "test", "defect", "introduced", "unclosed", "unnamed"}

// countBlocking counts, in kinds, the blocking findings of r when it is
// a posted review: each `[blocking]` line of its run's out.md by its kind
// (blockingKind; section 7.11; a run whose out.md is gone counts none).
func (s *Swarm) countBlocking(r scoreRecord, kinds map[string]int) error {
	if !declare.Role(r.Role).Reviews() || r.Outcome != "posted" {
		return nil
	}
	out, err := Run{Dir: s.state().Run(r.Unit)}.Output(s.O.FS())
	if errors.Is(err, iofs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, l := range blockingLines(string(out)) {
		kinds[blockingKind(l)]++
	}
	return nil
}

// blockingKind is the kind a `[blocking]` line names (section 7.11): the
// first word after the marker, case and a trailing colon aside, when it
// is one of BlockingKinds but `unnamed`; `unnamed` otherwise.
func blockingKind(line string) string {
	if f := strings.Fields(strings.TrimPrefix(line, "[blocking]")); len(f) > 0 {
		if k := strings.ToLower(strings.TrimSuffix(f[0], ":")); slices.Contains(BlockingKinds[:5], k) {
			return k
		}
	}
	return "unnamed"
}

// runNumber is a run's number, the `<k>` of its `<n>-<role>-<k>`.
func runNumber(unit string) int { return atoi(unit[strings.LastIndex(unit, "-")+1:]) }

// sliceOfRecord is the index in merges of the slice r is a record of,
// among its issue's merges (their indexes, in time order): the first
// merged not before r, but for the `merge` verb's intervention, the last
// merged not after it; ok is false for a record of no merged slice.
func sliceOfRecord(r scoreRecord, merges []Merge, issue []int) (int, bool) {
	if r.Kind == metrics.Intervention && r.Outcome == "merge" {
		for j := len(issue) - 1; j >= 0; j-- {
			if !merges[issue[j]].At.After(r.when) {
				return issue[j], true
			}
		}
		return 0, false
	}
	for _, i := range issue {
		if !merges[i].At.Before(r.when) {
			return i, true
		}
	}
	return 0, false
}

// add counts a record of the slice's.
func (sc *SliceScore) add(r scoreRecord) {
	if r.Kind == metrics.Intervention {
		sc.Interventions[r.Cause]++
		return
	}
	sc.Runs[r.Role]++
	sc.Usage.add(r.Row)
	sc.Rounds = max(sc.Rounds, atoi(r.ReviewRounds))
	if stopped(r.Row) {
		cause := r.Cause
		if cause == "" {
			cause = "none"
		}
		sc.Stops[cause]++
	}
}

// add counts a run of the configuration's.
func (cs *ConfigScore) add(r scoreRecord) {
	cs.Runs++
	cs.Usage.add(r.Row)
	if stopped(r.Row) {
		cs.Stops++
	}
	if e, err := strconv.Atoi(r.ReviewEffect); err == nil {
		cs.Effect += e
		cs.Known++
	}
}

// add counts a run's usage.
func (u *Usage) add(r metrics.Row) {
	if r.TokensIn == "" {
		u.NoUsage++
	} else {
		in, cached := atoi(r.TokensIn), atoi(r.TokensCached)
		u.Uncached += in - cached
		u.Cached += cached
		u.Output += atoi(r.TokensOut)
	}
	if v, err := strconv.ParseFloat(r.CostEstimated, 64); err == nil {
		u.Cost += v
	} else {
		u.Unpriced++
	}
}

// stopped is whether a run's row is a stop: its outcome blocked or
// question (a member's), or its cause set (Daisy's own).
func stopped(r metrics.Row) bool {
	return r.Outcome == "blocked" || r.Outcome == "question" || r.Cause != ""
}

// atoi reads a cell metrics wrote; an empty or unreadable one is 0.
func atoi(s string) int { n, _ := strconv.Atoi(s); return n }
