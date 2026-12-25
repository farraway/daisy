package reconcile

import (
	"slices"
	"time"

	"daisy/internal/swarm/declare"
)

// Plans and review by class (section 11, The scorecard, Plans and By
// class; decision 204): where plans and reviews cost, read from the
// records. A figure, never a rule: nothing new is recorded for it, and no
// figure is held to a limit.

// StopWords is the first words of a member's stop, by its outcome
// (section 7.4, the worker's # Output): `QUESTION:` routes to the
// architect, `BLOCKED:` to the maintainer.
var StopWords = map[string]string{"question": "QUESTION:", "blocked": "BLOCKED:"}

// PlanScore is the window's Plans: of the worker runs dated in it, those
// that stopped (outcome blocked or question, the summary's worker stops)
// by their cause ("none" for none); the stops with cause plan by their
// first word (StopWords), each with the hours from its end (its
// record's time) to its issue's next run's start, by that run's word (a
// role, or a check's kind), and those whose issue has no run started
// after it within the window; and each issue's first posted architect
// run (its first plan) dated in it, the tokens in and out of those that
// report usage.
type PlanScore struct {
	WorkerRuns, Stops int
	ByCause           map[string]int
	ByWord            map[string]int
	Waits             map[string]map[string][]float64
	Unanswered        map[string]int
	FirstPlans        int
	FirstIn, FirstOut []int
}

// newPlanScore is an empty PlanScore.
func newPlanScore() PlanScore {
	return PlanScore{ByCause: map[string]int{}, ByWord: map[string]int{}, Waits: map[string]map[string][]float64{}, Unanswered: map[string]int{}}
}

// planStop is a worker stop with cause plan as Plans reads it: its
// issue, its record's time (the run's end) and its first word.
type planStop struct {
	n    int
	at   time.Time
	word string
}

// add counts the window's record r in p; a worker stop with cause plan is
// returned for its wait (ok), which needs the runs' starts.
func (p *PlanScore) add(r scoreRecord) (planStop, bool) {
	if declare.Role(r.Role) != declare.WorkerRole {
		return planStop{}, false
	}
	p.WorkerRuns++
	word, ok := StopWords[r.Outcome]
	if !ok {
		return planStop{}, false
	}
	p.Stops++
	cause := r.Cause
	if cause == "" {
		cause = "none"
	}
	p.ByCause[cause]++
	if cause != "plan" {
		return planStop{}, false
	}
	p.ByWord[word]++
	return planStop{r.n, r.when, word}, true
}

// firstPlan counts r, an issue's first posted architect run, when it is
// dated in the window.
func (p *PlanScore) firstPlan(r scoreRecord) {
	p.FirstPlans++
	if r.TokensIn != "" {
		p.FirstIn = append(p.FirstIn, atoi(r.TokensIn))
		p.FirstOut = append(p.FirstOut, atoi(r.TokensOut))
	}
}

// waits fills each plan stop's wait from runs (in the order of their
// starts): the first launched run of its issue started after the stop (the
// stopped run's end) and not after end.
func (p *PlanScore) waits(stops []planStop, runs []timedRun, end time.Time) {
	for _, st := range stops {
		i := slices.IndexFunc(runs, func(r timedRun) bool {
			return r.launched && r.n == st.n && r.start.After(st.at) && !r.start.After(end)
		})
		if i < 0 {
			p.Unanswered[st.word]++
			continue
		}
		if p.Waits[st.word] == nil {
			p.Waits[st.word] = map[string][]float64{}
		}
		p.Waits[st.word][runs[i].word] = append(p.Waits[st.word][runs[i].word], runs[i].start.Sub(st.at).Hours())
	}
}

// Classes is the job classes in the order By class prints them.
var Classes = []string{Routine, Architecture}

// ClassScore is one job class's merged slices in the window (By class):
// the slices, those with a review round; their review rounds summed, and
// those reaching max_rounds; each reviewer role's posted reviews of them
// and those that requested changes; and each reviewer role's tokens_in
// on them.
type ClassScore struct {
	Class             string
	Merged, Reviewed  int
	Rounds, AtLimit   int
	Reviews, Requests map[string]int
	ReviewInput       map[string]int
}

// ByClass is the window's merged slices by their class (Classes), the
// limit maxRounds (none when it is 0).
func ByClass(rows []SliceScore, maxRounds int) []ClassScore {
	var out []ClassScore
	for _, class := range Classes {
		cs := ClassScore{Class: class, Reviews: map[string]int{}, Requests: map[string]int{}, ReviewInput: map[string]int{}}
		for _, r := range rows {
			if r.Class != class {
				continue
			}
			cs.Merged++
			if r.Rounds > 0 {
				cs.Reviewed++
				cs.Rounds += r.Rounds
				if maxRounds > 0 && r.Rounds >= maxRounds {
					cs.AtLimit++
				}
			}
			for role, k := range r.Reviews {
				cs.Reviews[role] += k
			}
			for role, k := range r.Requests {
				cs.Requests[role] += k
			}
			for role, k := range r.ReviewInput {
				cs.ReviewInput[role] += k
			}
		}
		out = append(out, cs)
	}
	return out
}
