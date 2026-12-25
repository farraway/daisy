package reconcile

import (
	"cmp"
	"daisy/internal/swarm/declare"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"daisy/internal/gitx"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
)

// gateNote posts the gate note on issue n, the flag step having just
// given it swarm:gated (section 5): which gate holds it and why, what the
// maintainer examines, drawn from the issue as it is now, and the
// decision's verbs. open is the open swarm issues as the flag step listed
// them, for the triage gate's overlap. A note longer than the limit is
// posted by section 7.5's rule, its decision and mention never cut: its
// whole text attached as <n>-gate-<time>.md (noteFile), or, the forge
// refusing it or the upload failing, its rest in continuations after it; the file goes with the note when flags
// tries it again (regated), and a continuation refused after the note is
// posted is not tried again.
func (s *Swarm) gateNote(n int, open []forge.Issue) error {
	is, err := s.Forge.Issue(n)
	if err != nil {
		return err
	}
	text, decision, err := s.gateText(is, open)
	if err != nil {
		return err
	}
	at := s.issueRef(n)
	l := long{text: text, tail: decision, file: s.noteFile(n, "gate"), what: "the gate note"}
	return s.postNote(n, at, nil, gateMarker+"\n", l, nil, fmt.Sprintf("#%d gate note posted", n))
}

// gateText is the gate note after its marker line: `**reconciler:** gated
// at <stage>: <why>.`, a blank line and the bullets (the job's class
// first); then its decision, a blank line and the decision's verbs, then,
// but at the blocked gate, whose blocking note mentioned the maintainer,
// the maintainer's mention.
func (s *Swarm) gateText(is forge.Issue, open []forge.Issue) (text, decision string, err error) {
	n := is.Number
	stage, _ := StageOf(is)
	verb := func(v string) string { return fmt.Sprintf("`daisy swarm %s %d`", v, n) }
	routine := fmt.Sprintf("`daisy swarm class %d routine`", n)
	class := ClassOf(is, s.SwarmLogin, s.Cfg.Trusted)
	var why, decide string
	var items []string
	mention := s.mention()
	switch {
	case slices.Contains(is.Labels, lifecycle.Blocked):
		why, mention = blockedWhy, "" // the note that blocked it mentioned the maintainer
		pulls, err := s.pulls(n)
		if err != nil {
			return "", "", err
		}
		cur, ok := forge.CurrentPull(pulls)
		open := ok && cur.Open
		if open {
			why += "; its pull request is " + pullLink(s.owner(), cur)
		}
		items = s.blockedItems(is)
		// The thread whose maintainer's comment lifts the block (section
		// 6, The maintainer's word), as lift reads it: none in a review
		// stage with no open pull request, but at a question.
		where := answeredOn(stage)
		if question := AtAQuestion(is, s.SwarmLogin); onPull(stage) {
			switch {
			case open && question:
				where = "this issue or its pull request"
			case question:
				where = "this issue"
			case !open:
				where = ""
			}
		}
		if _, noted := blockingNote(is, s.SwarmLogin); !noted {
			where = "" // the flag set by hand, which no comment lifts
		}
		// unblock comes first: a relabel the note names may move the
		// block to a stage whose role reads another thread.
		then := fmt.Sprintf("`daisy swarm unblock %d <comment>`", n)
		if where != "" {
			then += ", or, with no relabel, a comment on " + where + ", which resumes it"
		}
		decide = fmt.Sprintf("make the relabel the note names, if it names one, then %s; or %s", then, verb("close"))
	case stage == lifecycle.ProposalPosted:
		why = "the triage gate holds a proposal until the maintainer triages it"
		var err error
		if items, err = s.triageItems(is, open); err != nil {
			return "", "", err
		}
		decide = verb("triage") + ", " + verb("close") + ", " + routine + ", after which Daisy passes this gate and the plan's, or a comment here, which the owner answers"
	case stage == lifecycle.PlanPosted:
		why = "the plan gate holds the plan until the maintainer accepts it"
		var err error
		if items, err = s.planItems(is); err != nil {
			return "", "", err
		}
		decide = verb("accept") + ", " + routine + ", after which Daisy accepts it, or a comment here, from which the architect revises the plan"
	default: // review-2-approved under the merge gate
		var err error
		if why, items, err = s.mergeItems(is); err != nil {
			return "", "", err
		}
		decide = verb("merge") + ", " + verb("approve") + " first when the forge wants an approving review, or a comment"
	}
	items = append([]string{"- Class: " + class + "."}, items...)
	return fmt.Sprintf("**reconciler:** gated at %s: %s.\n\n%s", strings.TrimPrefix(stage, "swarm:"), why, strings.Join(items, "\n")), "\n\nDecide: " + decide + "." + mention, nil
}

// blockedWhy is the blocked gate's why in its note.
const blockedWhy = "it is blocked, and only the maintainer unblocks it"

// issueRef is a reference to an issue of forge.repo in a text: `#<m>`
// not inside a word or a path (`<owner>/<repo>#<m>` is another's).
var issueRef = regexp.MustCompile(`(?:^|[^\w/#])#([1-9][0-9]*)\b`)

// triageItems: the brief and milestone the Brief: line names, the other
// open issues on that milestone, and the issues the proposal names with
// where each stands.
func (s *Swarm) triageItems(is forge.Issue, open []forge.Issue) ([]string, error) {
	var items []string
	openIssue := func(m int) (forge.Issue, bool) {
		i := slices.IndexFunc(open, func(o forge.Issue) bool { return o.Number == m })
		if i < 0 {
			return forge.Issue{}, false
		}
		return open[i], true
	}
	if path, milestone := BriefOf(is, s.SwarmLogin); path == "" {
		items = append(items, "- Brief: none named; the body opens with no `Brief:` line.")
	} else {
		items = append(items, fmt.Sprintf("- Brief: %s, milestone %s.", path, milestone))
		var same []string
		for _, o := range open {
			if p, m := BriefOf(o, s.SwarmLogin); o.Number != is.Number && p == path && m == milestone {
				same = append(same, fmt.Sprintf("#%d %s", o.Number, o.Title))
			}
		}
		items = append(items, "- Open issues on the same milestone: "+listOrNone(same, "; ")+".")
	}
	e := bodyEntry(is)
	body := e.Body
	if m, ok := Swarms(e, s.SwarmLogin); ok {
		body, _ = s.outputs().proposal(m, swarmText(body))
	}
	var named []string
	seen := map[int]bool{is.Number: true}
	for _, m := range issueRef.FindAllStringSubmatch(body, -1) {
		num, _ := strconv.Atoi(m[1])
		if seen[num] {
			continue
		}
		seen[num] = true
		where := "no open swarm issue"
		if o, ok := openIssue(num); ok {
			where = "open"
			if st, ok := StageOf(o); ok {
				where += ", " + strings.TrimPrefix(st, "swarm:")
			}
		}
		named = append(named, fmt.Sprintf("#%d (%s)", num, where))
	}
	items = append(items, "- Issues it names, its dependencies among them: "+listOrNone(named, ", ")+".")
	decl, err := s.declarationItems(is, "", false)
	return append(items, decl...), err
}

// declarationItems is the triage and plan gates' bullets of section
// 12.1's declarations (What `status` shows): `- Depends:` naming each of
// the issue's dependencies (rule 1, a declaration's and the maintainer's
// `Blocked by` alike) with where it stands, open with its stage, closed,
// or no issue the forge holds; and `- Touches:`, the patterns of the
// plan's slices, each once in their order (a slice with no line of its
// own standing on the proposal's), or of the proposal with no plan;
// `none declared` for either with none.
func (s *Swarm) declarationItems(is forge.Issue, plan string, planned bool) ([]string, error) {
	j := &Job{SwarmLogin: s.SwarmLogin, N: is.Number, Issue: is, planText: plan, planned: planned}
	var deps []string
	for _, m := range j.dependencies(s.Cfg.Trusted).All() {
		where := "closed"
		d, err := s.Forge.Issue(m)
		switch {
		case errors.Is(err, forge.ErrNotFound):
			where = "no issue"
		case err != nil:
			return nil, err
		case d.Open:
			where = "open"
			if st, ok := StageOf(d); ok {
				where += ", " + strings.TrimPrefix(st, "swarm:")
			}
		}
		deps = append(deps, fmt.Sprintf("#%d (%s)", m, where))
	}
	var patterns []string
	if planned {
		for sl := 1; sl <= max(1, len(sliceLines(plan))); sl++ {
			for _, p := range SliceTouch(is, plan, true, sl, s.SwarmLogin).Patterns {
				if !slices.Contains(patterns, p) {
					patterns = append(patterns, p)
				}
			}
		}
	} else {
		patterns = ProposalTouches(is, s.SwarmLogin)
	}
	none := func(items []string) string {
		if len(items) == 0 {
			return "none declared"
		}
		return strings.Join(items, ", ")
	}
	return []string{"- Depends: " + none(deps) + ".", "- Touches: " + none(patterns) + "."}, nil
}

// itemMark is a Markdown list item's or heading's mark.
var itemMark = regexp.MustCompile(`^(?:[-*+]|[0-9]+[.)]|#{1,6})[ \t]+`)

// planItems: the accepted plan's slice count and titles, its builder
// plan, not posted, by its file on the swarm's host, `<state>` standing
// for the state directory so that no host path is posted, and its size,
// or none; its Open Questions as written and its Risks' first lines (each
// line of the section that is not indented: an item's, a heading's or a
// paragraph's), the plan read from the job's workspace, plan.md, and the
// builder plan with it (runOutputs.jobPlan).
func (s *Swarm) planItems(is forge.Issue) ([]string, error) {
	p, err := s.outputs().jobPlan(is, s.SwarmLogin)
	if err != nil {
		return nil, fmt.Errorf("#%d: %w", is.Number, err)
	}
	text, ok := p.text, p.ok
	if !ok {
		return []string{"- Plan: none; the thread holds no plan of the architect's."}, nil
	}
	items, err := s.declarationItems(is, text, true)
	if err != nil {
		return nil, err
	}
	if lines := sliceLines(text); len(lines) == 0 {
		items = append(items, "- Slices: 1; the plan numbers none under `## Steps`.")
	} else {
		items = append(items, fmt.Sprintf("- Slices: %d.", len(lines)))
		for _, l := range lines {
			items = append(items, "  "+cut(l))
		}
	}
	if p.builder == "" {
		items = append(items, "- Builder plan: none; each slice's worker is given its step alone.")
	} else {
		items = append(items, fmt.Sprintf("- Builder plan: `<state>/%s` on the swarm's host, %s; not posted.", p.builder, plural(int(p.size), "byte")))
	}
	var questions []string
	for _, l := range section(text, "Open Questions") {
		questions = append(questions, l.text)
	}
	if q := strings.Trim(strings.Join(questions, "\n"), "\n"); q == "" {
		items = append(items, "- Open questions: none in the plan.")
	} else {
		items = append(items, "- Open questions, as the plan has them:", Indent(q, "  "))
	}
	var risks []string
	for _, l := range section(text, "Risks") {
		if t := strings.TrimRight(l.text, " \t"); !l.fenced && t != "" && t == strings.TrimLeft(t, " \t") {
			risks = append(risks, "  - "+cut(itemMark.ReplaceAllString(t, "")))
		}
	}
	if len(risks) == 0 {
		return append(items, "- Risks: none in the plan."), nil
	}
	return append(append(items, "- Risks:"), risks...), nil
}

// mergeItems is the merge gate's why, naming the current pull request,
// linked, at the head both reviews approve (merged already, or closed
// unmerged), and its bullets: that pull request, its slice of the plan's,
// its review rounds, and the non-blocking findings of the reviews that
// approved its head.
func (s *Swarm) mergeItems(is forge.Issue) (string, []string, error) {
	why := func(subject string) string {
		return "both reviews approve" + subject + ", and the merge gate leaves the merge to the maintainer"
	}
	pulls, err := s.pulls(is.Number)
	if err != nil {
		return "", nil, err
	}
	cur, ok := forge.CurrentPull(pulls)
	if !ok {
		return why(""), []string{"- Pull request: none."}, nil
	}
	ref := forge.Ref{Repo: cur.Repo, N: cur.Number}
	reviews, err := s.Forge.Reviews(ref)
	if err != nil {
		return "", nil, err
	}
	comments, err := s.Forge.PullComments(ref)
	if err != nil {
		return "", nil, err
	}
	state := "open, head " + gitx.Short(cur.HeadSHA)
	if cur.Merged {
		state = "merged already"
	}
	head, _ := ApprovedHead(reviews, comments, s.SwarmLogin)
	subject := " " + pullLink(s.owner(), cur) + " at " + gitx.Short(cmp.Or(head, cur.HeadSHA))
	switch {
	case cur.Merged:
		subject = " " + pullLink(s.owner(), cur) + ", merged already"
	case !cur.Open:
		subject = " " + pullLink(s.owner(), cur) + ", closed unmerged"
	}
	// The plan and the reviews read from the job's workspace (readPlan,
	// text), each file it needs alone.
	j := &Job{SwarmLogin: s.SwarmLogin, N: is.Number, Issue: is, Outputs: s.outputs(), Pulls: pulls, Pull: &PullThread{Comments: comments, Reviews: reviews}}
	if err := j.readPlan(); err != nil {
		return "", nil, fmt.Errorf("#%d: %w", is.Number, err)
	}
	S := 1
	if plan, ok := j.PlanText(); ok {
		S = max(1, len(Slices(plan)))
	}
	items := []string{
		fmt.Sprintf("- Pull request %s/%s#%d, %s (%s).", s.owner(), cur.Repo, cur.Number, cur.Title, state),
		fmt.Sprintf("- Slice %d of %d.", sliceOf(cur, is.Number), S),
		fmt.Sprintf("- Review rounds: %d.", Rounds(reviews, roundReopenings(pullComments(comments), s.SwarmLogin, s.Cfg.Trusted), s.SwarmLogin, time.Time{}, "")),
	}
	// The merge check of the approved head on base as the mirror holds
	// it (section 12.1, What `status` shows): queued when none has started.
	if r, ok := s.repo(cur.Repo); ok && len(r.Check) > 0 && cur.Open {
		if base := s.mergeBase(cur.Repo); base != "" {
			got, err := mergeChecked(s.O.FS(), s.state(), is.Number, cmp.Or(head, cur.HeadSHA), base)
			if err != nil {
				return "", nil, err
			}
			items = append(items, fmt.Sprintf("- Merge check: %s on %s at %s.", cmp.Or(got, "queued"), s.Cfg.Base, gitx.Short(base)))
		}
	}
	var findings []string
	for _, role := range []declare.Role{declare.AdversaryRole, declare.SympatheticRole} {
		var last forge.Review
		var mark Mark
		for _, r := range reviews {
			if m, ok := Swarms(reviewEntry(r), s.SwarmLogin); ok && m.Role == role && r.Commit == head && !r.Submitted.Before(last.Submitted) {
				last, mark = r, m
			}
		}
		if mark.Role == "" {
			continue
		}
		text, err := j.text(mark, swarmText(last.Body))
		if err != nil {
			return "", nil, fmt.Errorf("#%d: %w", is.Number, err)
		}
		for _, l := range strings.Split(text, "\n") {
			if l = strings.TrimRight(l, "\r "); strings.HasPrefix(l, "[non-blocking]") {
				findings = append(findings, "  - "+string(role)+": "+cut(l))
			}
		}
	}
	if len(findings) == 0 {
		return why(subject), append(items, "- Non-blocking findings in the approving reviews: none."), nil
	}
	return why(subject), append(append(items, "- Non-blocking findings in the approving reviews:"), findings...), nil
}

// blockedItems: the reconciler's note that blocked the issue, by its time
// and first line, cut; none when no such note is on it, or when the
// newest was followed by a comment of the maintainer's (a login in
// trusted other than the swarm's, a command aside: `unblock`'s among
// them) or by a gate
// note of another gate than the blocked one (posted only while the issue
// was not blocked), either telling that its block was lifted since: then
// the flag was set by hand. The blocked gate's own notes tell nothing:
// one follows the note that blocked it, and another may when a verb
// clears the flag from an issue still blocked.
func (s *Swarm) blockedItems(is forge.Issue) []string {
	e, ok := blockingNote(is, s.SwarmLogin)
	if !ok {
		return []string{"- The note that set it: none on the issue; swarm:blocked was set by hand."}
	}
	for _, later := range IssueThread(is) {
		if !later.Created.After(e.Created) {
			continue
		}
		m, swarm := Swarms(later, s.SwarmLogin)
		if swarm && m.Kind == "gate" && !blockedGate(later.Body) || !swarm && s.maintainer(later.Author) && !isCommand(later.Body) {
			return []string{fmt.Sprintf("- The note that set it: none since the block of %s was lifted; swarm:blocked was set by hand.", stamp(e.Created))}
		}
	}
	first, _, _ := strings.Cut(swarmText(e.Body), "\n")
	return []string{fmt.Sprintf("- The note that set it, at %s: %s", stamp(e.Created), cut(strings.TrimRight(first, "\r ")))}
}

// blockedGate: body is a gate note of the blocked gate (gateText).
func blockedGate(body string) bool {
	_, rest, _ := strings.Cut(body, "\n")
	h := gateHead.FindStringIndex(rest)
	return h != nil && strings.HasPrefix(rest[h[1]:], blockedWhy)
}

// mdLink is a Markdown link, `[text](target)`, on one line.
var mdLink = regexp.MustCompile(`\[[^\]\n]*\]\([^)\n]*\)`)

// cut is a line of at most 120 characters, cut with `…` after 119, or
// before a Markdown link that would straddle the 119th, so a link is kept
// whole or left out.
func cut(l string) string {
	r := []rune(l)
	if len(r) <= 120 {
		return l
	}
	end := 119
	for _, m := range mdLink.FindAllStringIndex(l, -1) {
		if from, to := utf8.RuneCountInString(l[:m[0]]), utf8.RuneCountInString(l[:m[1]]); from < end && to > end {
			end = from
			break
		}
	}
	return string(r[:end]) + "…"
}

// Indent is text with each of its lines but the empty ones after by.
func Indent(text, by string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = by + l
		}
	}
	return strings.Join(lines, "\n")
}

func listOrNone(items []string, sep string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, sep)
}
