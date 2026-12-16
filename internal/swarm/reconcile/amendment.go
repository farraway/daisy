package reconcile

import (
	"daisy/internal/swarm/declare"
	"errors"
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"daisy/internal/swarm/forge"
)

// amendment begins an amendment (section 6, The amendment): the
// architect's checked correction of the accepted plan, which Daisy
// collects into the job's workspace (section 7.8).
const amendment = "AMENDMENT:"

// amendmentHeading is the heading plan.md holds each of its amendments
// under (amend).
var amendmentHeading = regexp.MustCompile(`(?m)^## Amendment [1-9][0-9]*: `)

// amendedLine is the collection's step that numbers its amendment and
// times its heading, recorded before the files are written, so that a
// collection retried writes the same amendment again, not a next one.
var amendedLine = regexp.MustCompile(`^amended ([1-9][0-9]*) at (\S+)$`)

// amend collects text, the run's amendment, into issue n's workspace
// (section 7.8): amendments/<a>.md, a counted from 1 over the job's
// life, then plan.md rewritten with it last under
// `## Amendment <a>: <role> run <k>, <time>`. A job with no plan.md has
// no plan to apply it to: its file alone is written.
func (c *collection) amend(text string) error {
	s, n := c.s, c.r.N
	a, at := 0, ""
	if l, ok := c.res.Amended(); ok {
		if m := amendedLine.FindStringSubmatch(l); m != nil {
			a, _ = strconv.Atoi(m[1])
			at = m[2]
		}
	}
	if a == 0 {
		var err error
		if a, err = s.nextAmendment(n); err != nil {
			return err
		}
		at = stamp(s.O.Now())
		if err := c.step(fmt.Sprintf("amended %d at %s", a, at)); err != nil {
			return err
		}
	}
	if err := s.writeWorkspace(n, filepath.Join("amendments", strconv.Itoa(a)+".md"), []byte(text)); err != nil {
		return err
	}
	plan, err := s.O.FS().ReadFile(s.state().Job(n, "plan.md"))
	if err = workspaceUnusable(n, "plan.md", 0, err); errors.Is(err, iofs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	heading := fmt.Sprintf("## Amendment %d: %s run %d, %s", a, c.r.Role, c.r.K, at)
	if strings.Contains(string(plan), "\n## Amendment "+strconv.Itoa(a)+": ") {
		return nil
	}
	return s.writeWorkspace(n, "plan.md", []byte(strings.TrimRight(string(plan), "\n")+"\n\n"+heading+"\n\n"+text))
}

// reissue replaces issue n's builder plan with builder, re-issued with
// an amendment (section 7.8, The builder plan kept consolidated), and
// cuts every slice of the accepted plan, plan.md before its first
// amendment, again (writeBuilder). A job with no plan.md has no slices
// to cut: nothing is written.
func (s *Swarm) reissue(n int, builder []byte) error {
	plan, err := s.O.FS().ReadFile(s.state().Job(n, "plan.md"))
	if err = workspaceUnusable(n, "plan.md", 0, err); errors.Is(err, iofs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	accepted := string(plan)
	if at := amendmentHeading.FindStringIndex(accepted); at != nil {
		accepted = strings.TrimRight(accepted[:at[0]], "\n") + "\n"
	}
	return s.writeBuilder(n, accepted, builder)
}

// nextAmendment is the number of issue n's next amendment: one more than
// the largest of its amendments/<a>.md, 1 for none.
func (s *Swarm) nextAmendment(n int) (int, error) {
	entries, err := s.O.FS().ReadDir(s.state().Job(n, "amendments"))
	if err != nil && !errors.Is(err, iofs.ErrNotExist) {
		return 0, workspaceUnusable(n, "amendments", 0, err)
	}
	last := 0
	for _, e := range entries {
		if a, err := strconv.Atoi(strings.TrimSuffix(e.Name(), ".md")); err == nil && strings.HasSuffix(e.Name(), ".md") {
			last = max(last, a)
		}
	}
	return last + 1, nil
}

// amendmentText is the architect's amendment as Daisy posts it: marked
// AMENDMENT: when its text does not begin so.
func amendmentText(out string) string {
	if !strings.HasPrefix(out, amendment) {
		return amendment + " " + out
	}
	return out
}

// amended collects the architect's run on a pending amendment request
// (section 7.5's R5(c) paragraph): its amendment, text, written to the
// job's workspace (amend), with builder, the builder plan it re-issued,
// if any (reissue), then posted on the issue and, while it is open, on
// the current pull request of pulls, whose head it reopens
// (Reopenings): an approved head goes back to review (T35), the stage
// kept at every other.
func (c *collection) amended(text string, builder []byte, pulls []forge.Pull) error {
	if err := c.amend(text); err != nil {
		return err
	}
	if builder != nil {
		if err := c.s.reissue(c.r.N, builder); err != nil {
			return err
		}
	}
	if err := c.comment(c.r.Role, text); err != nil {
		return err
	}
	if cur := len(pulls) - 1; cur >= 0 && pulls[cur].Open {
		ref := forge.Ref{Repo: pulls[cur].Repo, N: pulls[cur].Number}
		existing, err := c.s.Forge.PullComments(ref)
		if err != nil {
			return err
		}
		if err := c.say(ref, existing, c.r.Role, text); err != nil {
			return err
		}
		if c.label == forge.ReviewApproved {
			if err := c.relabel(forge.ReviewReady); err != nil {
				return err
			}
		}
	}
	return c.end("posted")
}

// amends: role's text, on a question run, is an answer that changes the
// plan, the architect's alone (section 6, The amendment).
func amends(role declare.Role, text string) bool {
	return role == declare.ArchitectRole && strings.HasPrefix(text, amendment)
}

// isAmendmentRequest: text, a maintainer's comment, is an amendment
// request (section 6, The amendment): `Amendment:` first, leading
// whitespace aside.
func isAmendmentRequest(text string) bool {
	return strings.HasPrefix(strings.TrimLeft(text, " \t\r\n"), "Amendment:")
}

// requests is the pending amendment requests on j's issue, oldest first:
// the maintainer's (maintainerWord) after the architect's newest text on
// the issue thread.
func (j *Job) requests() []Entry {
	var out []Entry
	for _, e := range IssueThread(j.Issue)[1:] {
		if m, ok := Swarms(e, j.SwarmLogin); ok && m.Role == declare.ArchitectRole && m.Kind == "" {
			out = nil
		} else if maintainerWord(e, j.SwarmLogin, j.Cfg.Trusted) && isAmendmentRequest(e.Body) {
			out = append(out, e)
		}
	}
	return out
}

// AmendmentText is the amendment request `swarm amend` posts (section
// 6, The amendment): `Amendment: <correction>`.
func AmendmentText(correction string) string { return "Amendment: " + correction }

// Amendable: issue is at a stage where a pending amendment request runs
// the architect (amendable), so `swarm amend` posts one there.
func Amendable(is forge.Issue, swarmLogin string) bool {
	stage, _ := StageOf(is)
	return (&Job{SwarmLogin: swarmLogin, Issue: is, Label: stage}).amendable()
}

// amendable: a pending request on j's issue runs the architect at its
// stage: plan-1-accepted with an accepted plan, or a review stage.
func (j *Job) amendable() bool {
	switch j.Label {
	case forge.PlanAccepted:
		_, _, planned := j.Plan()
		return planned
	case forge.ReviewReady, forge.ReviewInProgress, forge.ReviewApproved, forge.ChangesRequested:
		return true
	}
	return false
}
