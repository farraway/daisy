package reconcile

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"daisy/internal/gitx"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/mirror"
	"daisy/internal/swarm/state"
)

// Each verb here is the maintainer's on issue n (MaintainerVerbs): what
// it printed, and its refusal.

// Triage is `daisy swarm triage <n>`: G1, T3 (proposal-posted →
// proposal-accepted).
func (m Maintainer) Triage(n int) (string, error) {
	return m.gate(n, "T3", lifecycle.ProposalPosted, lifecycle.ProposalAccepted)
}

// Accept is `daisy swarm accept <n>`: G2, T7 (plan-0-posted →
// plan-1-accepted).
func (m Maintainer) Accept(n int) (string, error) {
	return m.gate(n, "T7", lifecycle.PlanPosted, lifecycle.PlanAccepted)
}

// gate is a gate's relabel, row t, from the one stage it decides:
// triage's and accept's.
func (m Maintainer) gate(n int, t, from, to string) (string, error) {
	return m.on(n, func(v *maintainer) error {
		if _, err := v.issue(from); err != nil {
			return err
		}
		return v.relabel(t, from, to)
	})
}

// Class is `daisy swarm class <n> routine|architecture`, the job's class
// (section 5): architecture sets swarm:class-architecture, routine
// clears it, and either then posts `Class: <class>`, which ClassOf reads
// as the newest statement and no member answers. An issue of that class
// already is left as it is; a routine statement by a login not in
// trusted, which ClassOf would not read, is refused before any write.
func (m Maintainer) Class(n int, class string) (string, error) {
	if class != Routine && class != Architecture {
		return "", UsageError("not a class: " + class + "; swarm class takes routine or architecture")
	}
	return m.on(n, func(v *maintainer) error {
		is, err := v.issue("")
		if err != nil {
			return err
		}
		if ClassOf(is, v.swarm, v.cfg.Trusted) == class {
			// An architecture job by default (no statement, or the
			// maintainer's issue) carries no flag: set it, so the forge
			// shows the class.
			if class == Architecture && !slices.Contains(v.labels, lifecycle.ClassArchitecture) {
				return v.flag(lifecycle.ClassArchitecture)
			}
			fmt.Fprintf(v.out, "#%d already %s\n", n, class)
			return nil
		}
		if class == Architecture {
			if err := v.flag(lifecycle.ClassArchitecture); err != nil {
				return err
			}
			return v.say("Class: " + class)
		}
		if !v.trusted() {
			return fmt.Errorf("Error: swarm: %s is not in trusted, so Daisy would not read your class statement; add the login to trusted in swarm.json (docs/swarm.md section 3); nothing changed", v.login)
		}
		if err := v.unflag(lifecycle.ClassArchitecture); err != nil {
			return err
		}
		return v.say("Class: " + class)
	})
}

// Close is `daisy swarm close <n> [comment...]`, T19: the comment
// posted when given, the issue closed and rejected, and each of its open
// pull requests named, to be closed on the forge.
func (m Maintainer) Close(n int, comment string) (string, error) {
	text, err := checkComment(comment)
	if err != nil {
		return "", err
	}
	return m.on(n, func(v *maintainer) error {
		is, err := v.issue("")
		if err != nil {
			return err
		}
		pulls, _, _, err := v.current()
		if err != nil {
			return err
		}
		if text != "" {
			if err := v.say(text); err != nil {
				return err
			}
		}
		stage, _ := StageOf(is)
		if err := v.close(stage, lifecycle.Rejected, ""); err != nil {
			return err
		}
		for _, p := range pulls {
			if p.Open {
				fmt.Fprintf(v.out, "#%d pull %s#%d left open (%s): close it on the forge\n", n, p.Repo, p.Number, p.URL)
			}
		}
		return nil
	})
}

// Approve is `daisy swarm approve <n>`: a formal approving review of the
// issue's current open pull request at its head (section 12).
func (m Maintainer) Approve(n int) (string, error) {
	return m.on(n, func(v *maintainer) error {
		if _, err := v.issue(""); err != nil {
			return err
		}
		_, cur, ok, err := v.current()
		if err != nil {
			return err
		}
		if !ok || !cur.Open || cur.HeadSHA == "" {
			return fmt.Errorf("Error: swarm: #%d has no open swarm pull request; nothing approved", n)
		}
		if err := v.f.Approve(forge.Ref{Repo: cur.Repo, N: cur.Number}, cur.HeadSHA); err != nil {
			return fmt.Errorf("Error: swarm: approving pull %s#%d: %v", cur.Repo, cur.Number, err)
		}
		fmt.Fprintf(v.out, "#%d approved pull %s#%d at %s\n", n, cur.Repo, cur.Number, gitx.Short(cur.HeadSHA))
		return nil
	})
}

// Merge is `daisy swarm merge <n>`, G3 (section 12): the current pull
// request of an approved issue merged at the head both the swarm's
// newest reviews approve, with `do: merge` as the merge step does, or
// found merged; then, as the merge step does with the gate off, the
// issue relabelled planned when the accepted plan declares a slice after
// it (T13) and closed when it was the last. A merge the forge refuses of
// a pull request it reports not mergeable goes back to the worker, as
// the merge step sends it (T25), unless that head was sent back once
// already (sentBack), which the verb refuses as the merge step blocks
// it; any other refused merge changes nothing: the maintainer is there
// to read why. The head's checks are read first: one failed sends the
// issue back to the worker as the merge step does (T26); one pending, or
// none reported while base requires them, is refused, nothing changed:
// the maintainer runs merge again later.
func (m Maintainer) Merge(n int) (string, error) {
	return m.on(n, func(v *maintainer) error {
		is, err := v.issue(lifecycle.ReviewApproved)
		if err != nil {
			return err
		}
		_, cur, ok, err := v.current()
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("Error: swarm: #%d has no swarm pull request; nothing merged", n)
		}
		outputs := runOutputs{FS: m.O.FS(), State: v.cfg.Forge.State(m.Local)}
		// The plan read from the job's workspace, or built in memory for a
		// job without one (docs/swarm.md section 7.8, Daisy's own reads); one
		// whose plan the replay would take cut from its post would count its
		// slices short (section 7.8, Rollout): refused before any write.
		s, S, run, err := pullSlice(is, cur, v.swarm, outputs)
		if err != nil {
			return fmt.Errorf("Error: swarm: %v; nothing merged", err)
		} else if run != "" {
			return fmt.Errorf("Error: swarm: #%d: the plan of %s is cut on the forge and runs/%s/io/out.md is gone, so its slices cannot be counted (docs/swarm.md section 7.8, Rollout); nothing changed", n, run, run)
		}
		switch {
		case cur.Merged:
			fmt.Fprintf(v.out, "#%d pull %s#%d already merged (slice %d of %d)\n", n, cur.Repo, cur.Number, s, S)
		case !cur.Open:
			return fmt.Errorf("Error: swarm: #%d: pull %s#%d is closed unmerged; nothing merged", n, cur.Repo, cur.Number)
		default:
			if sentBack, err := v.merge(cur, outputs.State, s, S); err != nil || sentBack {
				return err
			}
		}
		fu := &followUpsFiler{Outputs: outputs}
		if s < S {
			err = v.relabel("T13", lifecycle.ReviewApproved, lifecycle.PlanAccepted)
		} else if err = fileMerged(v.f, owner(v.cfg), n, openers(v.swarm, v.cfg.Trusted), v.swarm, fu, v.out); err != nil {
			// Filed before the close: no pass reads a closed issue, so a
			// follow-up not filed then would be lost (section 7.11, rule 6).
			return fmt.Errorf("Error: swarm: #%d: pull %s#%d is merged, but its follow-up could not be filed: %v; the issue stays at %s so that nothing is lost: run merge again", n, cur.Repo, cur.Number, err, lifecycle.ReviewApproved)
		} else {
			err = v.close(lifecycle.ReviewApproved, lifecycle.Done, " (last slice merged)")
		}
		if err != nil {
			return err
		}
		v.listPulls(fu)
		return nil
	})
}

// merge merges cur, open, at the head both the swarm's reviews approve,
// slice s of S, or sends it back to the worker, sentBack, when its
// checks failed or the forge reports it not mergeable.
func (m *maintainer) merge(cur forge.Pull, state state.Dir, s, S int) (sentBack bool, err error) {
	ref := forge.Ref{Repo: cur.Repo, N: cur.Number}
	reviews, err := m.f.Reviews(ref)
	if err != nil {
		return false, fmt.Errorf("Error: swarm: %v", err)
	}
	comments, err := m.f.PullComments(ref)
	if err != nil {
		return false, fmt.Errorf("Error: swarm: %v", err)
	}
	head, _ := ApprovedHead(reviews, comments, m.swarm)
	if head == "" {
		return false, fmt.Errorf("Error: swarm: #%d: no head of pull %s#%d is approved by both the swarm's reviews; nothing merged", m.n, cur.Repo, cur.Number)
	}
	if err := m.mergeChecked(cur, head, state); err != nil {
		return false, err
	}
	checks, err := headChecks(m.f, cur.Repo, m.cfg.Base, head)
	if err != nil {
		return false, fmt.Errorf("Error: swarm: %v", err)
	}
	switch {
	case len(checks.Failed) > 0:
		fmt.Fprintf(m.out, "#%d checks failed at %s: back to the worker\n", m.n, gitx.Short(head))
		if err := m.sayOnPull(cur, checksFailed(owner(m.cfg), m.n, cur, head, checks.Failed)); err != nil {
			return false, err
		}
		return true, m.relabel("T26", lifecycle.ReviewApproved, lifecycle.ChangesRequested)
	case checks.wait():
		return false, fmt.Errorf("Error: swarm: #%d: merge of pull %s#%d waits: %s; run merge again when they have passed; nothing changed", m.n, cur.Repo, cur.Number, checks.why(head, m.cfg.Base))
	}
	err = m.f.Merge(ref, head)
	if errors.Is(err, forge.ErrNotMergeable) {
		msg := strings.TrimPrefix(err.Error(), forge.ErrNotMergeable.Error()+": ")
		switch cur.Mergeable {
		case forge.MergeableNo:
			return true, m.backToWorker(cur, head)
		case forge.MergeableUnknown:
			return false, fmt.Errorf("Error: swarm: #%d: merge of pull %s#%d at %s refused: %s; the forge has not yet computed whether it merges, so run merge again shortly; nothing changed", m.n, cur.Repo, cur.Number, gitx.Short(head), msg)
		}
		return false, fmt.Errorf("Error: swarm: #%d: merge of pull %s#%d at %s refused: %s; nothing changed", m.n, cur.Repo, cur.Number, gitx.Short(head), msg)
	}
	if err != nil {
		return false, fmt.Errorf("Error: swarm: %v", err)
	}
	fmt.Fprintf(m.out, "#%d merged pull %s#%d (slice %d of %d)\n", m.n, cur.Repo, cur.Number, s, S)
	return false, nil
}

// mergeChecked refuses, nothing changed, a head of a repository with a
// check that has no passed merge check on base as its mirror's last
// fetch left it (docs/swarm.md section 12.1, rule 3): the maintainer's
// merge is a person's act, made again once the queue has checked it.
func (m *maintainer) mergeChecked(cur forge.Pull, head string, state state.Dir) error {
	if i := slices.IndexFunc(m.cfg.Repos, func(r declare.Repo) bool { return r.Name == cur.Repo }); i < 0 || len(m.cfg.Repos[i].Check) == 0 {
		return nil
	}
	g := mirror.Git{O: m.O, State: state}
	base := g.Head(g.Mirror(cur.Repo), "refs/heads/"+m.cfg.Base)
	st, err := mergeChecked(m.O.FS(), state, m.n, head, base)
	switch {
	case err != nil:
		return fmt.Errorf("Error: swarm: %v", err)
	case st == "passed":
		return nil
	case st != "running":
		st = "queued"
	}
	return fmt.Errorf("Error: swarm: #%d: merge of pull %s#%d waits: its merge check on %s at %s has not passed (%s); run merge again when it has; nothing changed", m.n, cur.Repo, cur.Number, m.cfg.Base, gitx.Short(base), st)
}

// listPulls is the issue's pull requests listed in its body after the
// verb's merge (listPulls), as a pass lists them, the merged one's
// follow-up filed first (docs/swarm.md section 7.11, Follow-ups), under
// the maintainer's token, with fu, which filed it already before a close
// (fileMerged), since no pass reads the issue the verb closes; a failure
// is a warning, the merge being made.
func (m *maintainer) listPulls(fu *followUpsFiler) {
	if err := listPulls(m.f, owner(m.cfg), m.is, openers(m.swarm, m.cfg.Trusted), m.swarm, fu, m.out); err != nil {
		fmt.Fprintf(m.Err, "⚠ #%d: pull requests: %v\n", m.n, err)
	}
}

// backToWorker is T25 by the maintainer: the direction to merge base
// (mergeDirection) posted on the pull request, whose thread the worker reads,
// then the issue relabelled review-3-changes-requested.
func (m *maintainer) backToWorker(p forge.Pull, head string) error {
	ref := forge.Ref{Repo: p.Repo, N: p.Number}
	existing, err := m.f.PullComments(ref)
	if err != nil {
		return fmt.Errorf("Error: swarm: %v", err)
	}
	if sentBack(existing, owner(m.cfg), p, head, m.swarm, m.cfg.Trusted) {
		return fmt.Errorf("Error: swarm: #%d: pull %s#%d was sent back to merge %s at %s once already, was approved again at that head, and the forge still reports it not mergeable; merge %s into %s, or relabel the issue; nothing changed",
			m.n, p.Repo, p.Number, m.cfg.Base, gitx.Short(head), m.cfg.Base, p.Head)
	}
	fmt.Fprintf(m.out, "#%d not mergeable: back to the worker\n", m.n)
	if err := m.sayOn(ref, existing, mergeDirection(owner(m.cfg), m.cfg.Base, m.n, p, head, nil)); err != nil {
		return err
	}
	return m.relabel("T25", lifecycle.ReviewApproved, lifecycle.ChangesRequested)
}

// Unblock is `daisy swarm unblock <n> [--cause <word>] [--start base]
// <comment...>`, G4, T18: the maintainer's comment posted, then
// swarm:blocked cleared from the issue, whose stage the block kept, so
// the role that stage runs reads the comment when it runs. With cause,
// the metrics row of the run whose stop set the block is superseded with
// that cause first (section 7.5, The stop's cause), so a run again after
// a refused forge write finds it written. With base the comment opens
// with the line `Start: base` and a blank line, so the slice's next
// worker run starts where it would with no kept run (section 7.8, The
// start): on its first line, no fence the comment opens can hold it.
func (m Maintainer) Unblock(n int, cause string, base bool, comment string) (string, error) {
	text, err := checkComment(comment)
	if err != nil {
		return "", err
	}
	if text == "" {
		return "", UsageError("swarm unblock takes a comment after <n>, saying what changed")
	}
	if base {
		text = startBase + "\n\n" + text
	}
	return m.on(n, func(v *maintainer) error {
		is, err := v.issue("")
		if err != nil {
			return err
		}
		if !slices.Contains(is.Labels, lifecycle.Blocked) {
			return fmt.Errorf("Error: swarm: #%d is not blocked; nothing changed", n)
		}
		// The round limit's second time leaves the issue at
		// review-1-in-progress, or at review-0-ready when T21's write was
		// refused: either way no role runs.
		stage, _ := StageOf(is)
		if (stage == lifecycle.ReviewInProgress || stage == lifecycle.ReviewReady) && atTheRoundLimit(is, v.swarm) {
			return fmt.Errorf("Error: swarm: #%d: blocked at the review round limit, where the pair has completed on the head and %s runs no one; relabel it on the forge first, %s for one more fix round or %s to re-plan, then unblock it; nothing changed", n, stage, lifecycle.ChangesRequested, lifecycle.PlanPosted)
		}
		if cause != "" {
			if err := v.retag(cause); err != nil {
				return err
			}
		}
		if !v.trusted() {
			fmt.Fprintf(m.Err, "⚠ %s is not in trusted: no member reads your comment (docs/swarm.md section 6)\n", v.login)
		}
		// The comment goes where the stage's role reads: the worker in
		// review-3-changes-requested reads the current pull request's thread,
		// whose newest entry may be its own BLOCKED: (section 6, rule 3).
		if stage == lifecycle.ChangesRequested {
			_, cur, ok, err := v.current()
			if err != nil {
				return err
			}
			if ok && cur.Open {
				if err := v.sayOnPull(cur, text); err != nil {
					return err
				}
				return v.lift()
			}
		}
		if err := v.sayAndRehold(is, text); err != nil {
			return err
		}
		return v.lift()
	})
}

// sayAndRehold posts unblock's text on issue n, then each `Blocked by
// #<b>` again (rehold), each once however often the verb is run: the
// thread it finds ending with the text, the holds are read as they stood
// before it, and ending with the text and the holds again, all are
// posted already.
func (m *maintainer) sayAndRehold(is forge.Issue, text string) error {
	cs := is.Comments
	mine := func(i int, body string) bool {
		return i >= 0 && cs[i].Body == body && strings.EqualFold(cs[i].Author, m.login)
	}
	if bs := BlockedBy(is, m.swarm, m.cfg.Trusted); len(bs) > 0 && mine(len(cs)-len(bs)-1, text) {
		reheld := true
		for i, b := range bs {
			reheld = reheld && mine(len(cs)-len(bs)+i, fmt.Sprintf("Blocked by #%d", b))
		}
		if reheld {
			return m.sayOn(m.at, cs[:len(cs)-len(bs)], text)
		}
	}
	if err := m.say(text); err != nil {
		return err
	}
	if mine(len(cs)-1, text) {
		is.Comments = cs[:len(cs)-1]
	}
	return m.rehold(is)
}

// rehold posts each `Blocked by #<b>` again on issue n after unblock's
// comment there when, as is was read before it, the maintainer's newest
// comments held n by an open #b (section 6, rule 1; section 12.1, rule
// 1): the comment would otherwise end those holds, which `block` placed
// after the unblock keeps.
func (m *maintainer) rehold(is forge.Issue) error {
	for _, b := range BlockedBy(is, m.swarm, m.cfg.Trusted) {
		held, err := blockerHolds(m.f, m.n, b, m.Err)
		if err != nil {
			return fmt.Errorf("Error: swarm: %v", err)
		}
		if !held {
			continue
		}
		if err := m.f.Comment(m.at, fmt.Sprintf("Blocked by #%d", b)); err != nil {
			return fmt.Errorf("Error: swarm: %v", err)
		}
		fmt.Fprintf(m.out, "#%d held by #%d: Blocked by #%d posted again\n", m.n, b, b)
	}
	return nil
}

// retag supersedes the metrics row of the run whose stop set the block
// with cause (Swarm.retag), a refusal before any write.
func (m *maintainer) retag(cause string) error {
	s := m.swarmOf(m.cfg, m.out)
	t, err := s.retag(m.n, cause)
	if err != nil {
		return fmt.Errorf("Error: swarm: #%d: --cause: %v; nothing changed", m.n, err)
	}
	if t.From.Cause == cause {
		fmt.Fprintf(m.out, "#%d %s cause already %s\n", m.n, t.To.Unit, cause)
		return nil
	}
	if _, err := s.writeRetag(t); err != nil {
		return fmt.Errorf("Error: swarm: #%d: --cause: %v; nothing changed", m.n, err)
	}
	from := t.From.Cause
	if from == "" {
		from = "—"
	}
	fmt.Fprintf(m.out, "#%d %s cause %s → %s\n", m.n, t.To.Unit, from, cause)
	return nil
}

// lift clears swarm:blocked, then swarm:gated unless the stage the block
// kept is gated (regate).
func (m *maintainer) lift() error {
	if err := m.unflag(lifecycle.Blocked); err != nil {
		return err
	}
	m.labels = slices.DeleteFunc(m.labels, func(l string) bool { return l == lifecycle.Blocked })
	m.regate()
	return nil
}

// Replan is `daisy swarm replan <n> [direction...]`: the maintainer's
// re-plan request posted on the issue (replanText), a counted entry the
// architect answers (section 6, rule 3, The re-plan), and the job moved
// to the stage where the architect reads it: proposal-accepted and
// plan-0-posted are kept (the architect plans, or revises, from the
// newest comment); plan-1-accepted with a plan is kept, the request
// running the architect in the worker's place (merged slices kept, the
// remaining revised or STANDS:); plan-1-accepted with no plan goes to
// proposal-accepted; a review stage whose current pull request is no
// longer open goes to plan-1-accepted, or proposal-accepted with no
// plan. Nothing in flight is interrupted: a proposal not triaged, a
// worker's run, a run on the issue not yet collected, an open pull
// request (but at the two stages where the architect reads it, after the
// round limit) and a question waiting for its answer are refused,
// nothing changed.
func (m Maintainer) Replan(n int, direction string) (string, error) {
	direction, err := checkComment(direction)
	if err != nil {
		return "", err
	}
	text := replanText(direction)
	return m.on(n, func(v *maintainer) error {
		is, err := v.issue("")
		if err != nil {
			return err
		}
		if !v.trusted() {
			return fmt.Errorf("Error: swarm: %s is not in trusted, so no member would read your direction; add the login to trusted in swarm.json (docs/swarm.md section 3); nothing changed", v.login)
		}
		stage, _ := StageOf(is)
		switch {
		case slices.Contains(is.Labels, lifecycle.Question):
			return fmt.Errorf("Error: swarm: #%d waits for the answer to a member's question (%s); replan once it is answered; nothing changed", n, lifecycle.Question)
		case stage == lifecycle.ProposalPosted:
			return fmt.Errorf("Error: swarm: #%d is %s, with no plan to re-plan: triage it (swarm triage %d), and the architect plans it; nothing changed", n, stage, n)
		case stage == lifecycle.PlanInProgress:
			return fmt.Errorf("Error: swarm: #%d: a worker runs on it (%s); replan once its run is collected; nothing changed", n, stage)
		}
		if err := v.notInFlight("replan"); err != nil {
			return err
		}
		_, cur, ok, err := v.current()
		if err != nil {
			return err
		}
		architect := stage == lifecycle.ProposalAccepted || stage == lifecycle.PlanPosted
		if ok && cur.Open && !architect {
			return fmt.Errorf("Error: swarm: #%d: pull request %s/%s#%d (%s) is open (%s); close or merge it first, then replan; nothing changed", n, owner(v.cfg), cur.Repo, cur.Number, cur.URL, stage)
		}
		to := ""
		switch planned := isPlanned(is, v.swarm); {
		case architect:
		case !planned:
			to = lifecycle.ProposalAccepted
		case stage != lifecycle.PlanAccepted:
			to = lifecycle.PlanAccepted
		}
		if err := v.say(text); err != nil {
			return err
		}
		if to == "" {
			return nil
		}
		return v.relabel("T31", stage, to)
	})
}

// notInFlight refuses, nothing changed, an issue with a run not yet
// collected: verb waits for it.
func (m *maintainer) notInFlight(verb string) error {
	runs, err := inFlight(m.O.FS(), m.cfg.Forge.State(m.Local), m.n)
	if err != nil {
		return fmt.Errorf("Error: swarm: %v", err)
	}
	if len(runs) > 0 {
		return fmt.Errorf("Error: swarm: #%d: %s run %d is not yet collected; %s once it is; nothing changed", m.n, runs[0].Role, runs[0].K, verb)
	}
	return nil
}

// Amend is `daisy swarm amend <n> [--cause <word>] <text...>`: the
// maintainer's amendment request posted on the issue (amendmentRequest),
// which the architect reads on the issue thread and answers with the
// amendment or BLOCKED: (section 6, The amendment), the stage kept; on a
// blocked issue, then each `Blocked by #<m>` again and the block lifted,
// as unblock does (T34), at the round limit's second note too, where the
// amendment reopens the head for the adversary (the maintainer's ruling
// O7-5); with cause, the stop's metrics row retagged first. Where
// nothing would read it it refuses, nothing changed: no accepted plan
// (proposal-posted, proposal-accepted, plan-0-posted, plan-1-accepted
// with no plan), a worker's run, a run on the issue not yet collected, a
// question waiting for its answer, and a cause on an issue not blocked.
func (m Maintainer) Amend(n int, cause, correction string) (string, error) {
	correction, err := checkComment(correction)
	if err != nil {
		return "", err
	}
	if correction == "" {
		return "", UsageError("swarm amend takes the correction after <n>")
	}
	return m.on(n, func(v *maintainer) error {
		is, err := v.issue("")
		if err != nil {
			return err
		}
		if !v.trusted() {
			return fmt.Errorf("Error: swarm: %s is not in trusted, so no member would read your amendment; add the login to trusted in swarm.json (docs/swarm.md section 3); nothing changed", v.login)
		}
		stage, _ := StageOf(is)
		switch {
		case slices.Contains(is.Labels, lifecycle.Question):
			return fmt.Errorf("Error: swarm: #%d waits for the answer to a member's question (%s); amend once it is answered; nothing changed", n, lifecycle.Question)
		case stage == lifecycle.PlanInProgress:
			return fmt.Errorf("Error: swarm: #%d: a worker runs on it (%s); amend once its run is collected; nothing changed", n, stage)
		case !amendable(is, v.swarm):
			return fmt.Errorf("Error: swarm: #%d is %s, with no accepted plan to amend: comment for the architect, or replan; nothing changed", n, stage)
		}
		if err := v.notInFlight("amend"); err != nil {
			return err
		}
		text := amendmentRequest(correction)
		if !slices.Contains(is.Labels, lifecycle.Blocked) {
			if cause != "" {
				return fmt.Errorf("Error: swarm: #%d is not blocked, so --cause names no stop; amend it without --cause; nothing changed", n)
			}
			return v.say(text)
		}
		if cause != "" {
			if err := v.retag(cause); err != nil {
				return err
			}
		}
		if err := v.sayAndRehold(is, text); err != nil {
			return err
		}
		return v.lift()
	})
}

// Pause is `daisy swarm pause <n>`: the maintainer's hold on issue n,
// swarm:paused set (section 6, rule 1).
func (m Maintainer) Pause(n int) (string, error) { return m.hold(n, true) }

// Resume is `daisy swarm resume <n>`: swarm:paused cleared from issue n.
func (m Maintainer) Resume(n int) (string, error) { return m.hold(n, false) }

func (m Maintainer) hold(n int, pause bool) (string, error) {
	return m.on(n, func(v *maintainer) error {
		if _, err := v.issue(""); err != nil {
			return err
		}
		paused := slices.Contains(v.labels, lifecycle.Paused)
		switch {
		case pause && paused:
			fmt.Fprintf(v.out, "#%d already paused\n", n)
			return nil
		case !pause && !paused:
			fmt.Fprintf(v.out, "#%d not paused\n", n)
			return nil
		case pause:
			return v.flag(lifecycle.Paused)
		}
		return v.unflag(lifecycle.Paused)
	})
}

// Block is `daisy swarm block <n> --by <m>`: #b flagged swarm:blocking,
// then `Blocked by #<b>` commented on #n as the maintainer: the role
// rule launches nothing on #n while that comment is among its newest by
// a maintainer and #b is open (section 6, rule 1; section 12.1, rule 1:
// block run twice holds by both).
func (m Maintainer) Block(n, b int) (string, error) {
	return m.on(n, func(v *maintainer) error {
		if b == n {
			return fmt.Errorf("Error: swarm: #%d cannot block itself; nothing changed", n)
		}
		if _, err := v.issue(""); err != nil {
			return err
		}
		if !v.trusted() {
			fmt.Fprintf(m.Err, "⚠ %s is not in trusted: the role rule does not read your Blocked by #%d, so it holds nothing (docs/swarm.md section 6)\n", v.login, b)
		}
		blocker, err := v.f.Issue(b)
		if err != nil {
			return fmt.Errorf("Error: swarm: %v", err)
		}
		if !blocker.Open || blocker.Pull {
			return fmt.Errorf("Error: swarm: #%d is not an open issue; nothing changed", b)
		}
		if err := setFlag(v.f, forge.Ref{Repo: v.at.Repo, N: b}, blocker.Labels, lifecycle.Blocking, v.out); err != nil {
			return fmt.Errorf("Error: swarm: %v", err)
		}
		return v.say(fmt.Sprintf("Blocked by #%d", b))
	})
}
