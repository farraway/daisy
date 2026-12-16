package reconcile

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
)

// Job is a job as one pass reads it (section 1: a job is one issue):
// the issue with its comments, its pull requests by slice and the
// current one's thread, what the pass reads for it from <state> and the
// mirrors, and the accepted plan from its workspace, under the
// declaration. A pass reads it once; every run it launches on the issue
// is a Launch sharing it. A batch run, the owner's or the QA's, is on no
// issue: its Job is issue 0's, the declaration alone.
type Job struct {
	Cfg        declare.Config
	Host       string // <forge-host>
	SwarmLogin string
	N          int
	Label      string    // the issue's stage, which a run is launched on; a launch's in-progress write moves it (Swarm.inProgress)
	Time       time.Time // when the pass read the job, which its runs' prompts are stamped with

	Issue     forge.Issue  // with its comments
	Pulls     []forge.Pull // Pulls(n), by slice
	Known     []string     // the repositories the swarm holds a mirror of (SliceRepos)
	Pull      *PullThread  // the current pull request's thread, when it is open
	Check     string       // the # Check section's text for the current head
	Artifacts []Artifact   // the screenshots of the worker run that pushed the current head, which a reviewer's prompt lists (section 7.3)
	Red       *RedMain     // the job's merge broke its repository's red base, which its worker is told (section 12.1, The red main)
	Outputs   runOutputs   // <state>, where the job's workspace and its runs are read
	planText  string       // the accepted plan as readPlan read it from the job's workspace (runOutputs.JobPlan)
	planned   bool         // readPlan found a plan

	Rulings  []string // on plan-1-accepted between slices: the rulings changed since the plan, each `<name>:<path>`, which run the architect (section 6)
	Replan   *Entry   // on plan-1-accepted between slices: the maintainer's re-plan request since the plan (section 6, The re-plan)
	Question bool     // the issue carries swarm:question: its run, the architect's or the owner's, answers it (section 6)
	Requests []Entry  // the pending amendment requests, which the architect's run checks (section 6, The amendment)
}

// current is the issue's current pull request (the largest slice) and
// whether it is open.
func (j *Job) current() (forge.Pull, bool) {
	p, _ := forge.CurrentPull(j.Pulls)
	return p, p.Open
}

func sliceOf(p forge.Pull, n int) int {
	s, _ := strconv.Atoi(strings.TrimPrefix(p.Head, fmt.Sprintf("swarm/%d-", n)))
	return s
}

// Plan is the accepted plan (section 7.3): the newest counted issue
// comment marked role=architect whose text begins none of BLOCKED:,
// QUESTION:, ANSWER:, AMENDMENT: (onThePlan) and STANDS: (a
// confirmation that the plan stands, section 7.5).
func (j *Job) Plan() (Entry, Mark, bool) {
	return j.newestArchitect(func(text string) bool { return !strings.HasPrefix(text, stands) })
}

// PlanText is the accepted plan's text as Daisy reads its slices, their
// repositories and their count (section 7.8, Daisy's own reads): the
// job's plan.md, as readPlan read it; ok is false for no plan.
func (j *Job) PlanText() (string, bool) {
	return j.planText, j.planned
}

// readPlan reads the accepted plan from the job's workspace through
// Outputs (JobPlan), for PlanText; a file of the job's that cannot be
// read is the error, its own (unusableError).
func (j *Job) readPlan() error {
	var err error
	j.planText, j.planned, _, err = j.Outputs.JobPlan(j.Issue, j.SwarmLogin)
	return err
}

// newestArchitect is the newest of the architect's issue comments that
// are its word on the plan (onThePlan) and that keep takes.
func (j *Job) newestArchitect(keep func(text string) bool) (Entry, Mark, bool) {
	var e Entry
	var m Mark
	found := false
	for _, c := range j.Issue.Comments {
		ce := commentEntry(c)
		text := swarmText(c.Body)
		if mk, ok := Swarms(ce, j.SwarmLogin); ok && mk.Role == declare.ArchitectRole && onThePlan(text) && keep(text) {
			if !found || !c.Created.Before(e.Created) {
				e, m, found = ce, mk, true
			}
		}
	}
	return e, m, found
}

// WorkerSlice is the slice the worker builds and its repository (section
// 5): the open current pull request's, else the next slice, in the
// repository the accepted plan names for it (the first repository's with
// no plan); bad is the slices that are not each in one declared
// repository.
func (j *Job) WorkerSlice() (s int, repo string, bad []int) {
	names := j.Cfg.RepoNames()
	if cur, open := j.current(); open {
		s = sliceOf(cur, j.N)
		if plan, ok := j.PlanText(); ok {
			if repos, _ := SliceRepos(plan, names, j.Known); s <= len(repos) && repos[s-1] != cur.Repo {
				return s, cur.Repo, []int{s}
			}
		}
		return s, cur.Repo, nil
	} else if last, ok := forge.CurrentPull(j.Pulls); ok {
		s = sliceOf(last, j.N) + 1
	} else {
		s = 1
	}
	plan, ok := j.PlanText()
	if !ok {
		return s, names[0], nil
	}
	repos, bad := SliceRepos(plan, names, j.Known)
	if len(bad) > 0 {
		return s, "", bad
	}
	if s > len(repos) {
		return s, "", []int{s}
	}
	return s, repos[s-1], nil
}

// declared: name is one of the declared repositories (repos).
func (j *Job) declared(name string) bool {
	return slices.ContainsFunc(j.Cfg.Repos, func(r declare.Repo) bool { return r.Name == name })
}

func (j *Job) repo(name string) declare.Repo {
	for _, r := range j.Cfg.Repos {
		if r.Name == name {
			return r
		}
	}
	return declare.Repo{Name: name}
}

func (j *Job) trusted(login string) bool {
	return slices.ContainsFunc(j.Cfg.Trusted, func(l string) bool { return strings.EqualFold(l, login) })
}

// roleThread is the thread the stage's role reads (section 6, rule 3's
// table), j.Pull read: in the review stages the current pull request p's
// comments alone, where its reopenings are (Reopenings), as the
// collection and the rounds read them; in review-3-changes-requested
// p's whole thread (pullEntries); at any other stage the issue thread.
func (j *Job) roleThread(p forge.Pull) []Entry {
	switch {
	case reviewing(j.Label):
		return pullComments(j.Pull.Comments)
	case onPull(j.Label):
		return j.pullEntries(p)
	}
	return IssueThread(j.Issue)
}

// pullEntries is the pull request's thread as entries (section 6): its
// body, by the login that opened it, then its comments, reviews and line
// comments.
func (j *Job) pullEntries(p forge.Pull) []Entry {
	out := []Entry{pullEntry(p)}
	if j.Pull == nil {
		return out
	}
	for _, c := range j.Pull.Comments {
		out = append(out, commentEntry(c))
	}
	for _, r := range j.Pull.Reviews {
		out = append(out, reviewEntry(r))
	}
	for _, l := range j.Pull.Lines {
		out = append(out, lineEntry(l))
	}
	return out
}

// newestReport is the worker's newest report on the pull request and its
// mark: the newest of its entries that are the swarm's and marked
// role=worker, its body (the description) or a comment (a revision's
// report, an answer without a commit, a BLOCKED:); ok is false, the time
// zero, when there is none.
func (j *Job) newestReport(p forge.Pull) (at time.Time, m Mark, ok bool) {
	entries := []Entry{pullEntry(p)}
	if j.Pull != nil {
		entries = append(entries, pullComments(j.Pull.Comments)...)
	}
	for _, e := range entries {
		if mk, swarm := Swarms(e, j.SwarmLogin); swarm && mk.Role == declare.WorkerRole && !e.Created.Before(at) {
			at, m, ok = e.Created, mk, true
		}
	}
	return at, m, ok
}

// commented: the issue has a counted comment (section 6).
func (j *Job) commented() bool {
	for _, c := range j.Issue.Comments {
		if counted(commentEntry(c), j.SwarmLogin, j.Cfg.Trusted) {
			return true
		}
	}
	return false
}
