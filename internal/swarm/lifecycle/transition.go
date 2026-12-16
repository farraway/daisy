package lifecycle

import (
	"slices"
	"strings"
)

// Transition is a move of section 5's table: the stages it leaves (Any
// for any, "" for none), what it writes (a stage, a terminal, Closed, or
// a flag set, Set, or cleared, Clear), the gate it holds under ("G1 on",
// "G2 off" and so on; "" under every setting) and whether Daisy makes it
// (Daisy) or the maintainer does. A row the spec draws as several moves
// (T11's two targets and its second time, T15's close and terminal, T22's
// homes) is one Transition per move.
type Transition struct {
	ID    string
	From  []string
	To    string
	Gate  string
	Daisy bool
}

// Any stands for every stage in a Transition's From, and Closed for the
// issue's close in its To.
const (
	Any    = "*"
	Closed = "closed"
)

// Set and Clear are a Transition's To that sets or clears flag.
func Set(flag string) string   { return "+" + flag }
func Clear(flag string) string { return "-" + flag }

// Gates are the three gates' settings, as the table's rows name them: G1
// triage, G2 plan, G3 merge (sections 1 and 3). declare.Gates converts
// to it.
type Gates struct{ Triage, Plan, Merge bool }

// Transitions is section 5's table, row by row; the maintainer's rows
// launch nothing and are written here so that the table is the spec's
// whole. TestSectionFiveTable holds it to docs/swarm.md.
var Transitions = func() []Transition {
	const (
		pp, pa, p0, p1, p2 = ProposalPosted, ProposalAccepted, PlanPosted, PlanAccepted, PlanInProgress
		r0, r1, r2, r3     = ReviewReady, ReviewInProgress, ReviewApproved, ChangesRequested
	)
	blocked, question := Set(Blocked), Set(Question)
	any := []string{Any}
	return []Transition{
		{"T1", []string{""}, pp, "G1 on", true},
		{"T2", []string{""}, pa, "G1 off", true},
		{"T3", []string{pp}, pa, "G1 on", false},
		{"T4", []string{pp}, pa, "G1 off", true},
		{"T5", []string{pa}, p0, "G2 on", true},
		{"T6", []string{pa}, p1, "G2 off", true},
		{"T7", []string{p0}, p1, "", false},
		{"T8", []string{p2, p1}, r0, "", true},
		{"T9", []string{r1, r0}, r2, "", true},
		{"T10", []string{r1, r0}, r3, "", true},
		{"T11", []string{r1, r0}, p0, "G2 on", true},
		{"T11", []string{r1, r0}, pa, "G2 off", true},
		{"T11", []string{r1, r0}, blocked, "", true},
		{"T12", []string{p2, r3}, r0, "", true},
		{"T13", []string{r2}, p1, "G3 on", false},
		{"T14", []string{r2}, p1, "G3 off", true},
		{"T15", []string{r2}, Closed, "G3 off", true},
		{"T15", []string{r2}, Done, "G3 off", true},
		{"T16", []string{r2}, blocked, "G3 off", true},
		{"T17", any, blocked, "", true},
		{"T17", []string{r2}, blocked, "", true}, // a merge check failed in the check environment, the stage kept
		{"T17", any, Clear(Question), "", true},
		{"T18", any, Clear(Blocked), "", true},
		{"T19", any, Closed, "", false},
		{"T19", any, Done, "", false},
		{"T19", any, Rejected, "", false},
		{"T20", []string{p1, r3}, p2, "", true},
		{"T21", []string{r0}, r1, "", true},
		{"T22", []string{p2}, p1, "", true},
		{"T22", []string{p2}, r3, "", true},
		{"T22", []string{r1}, r0, "", true},
		{"T23", []string{pp}, pa, "G1 on", true},
		{"T24", []string{p0}, p1, "G2 on", true},
		{"T25", []string{r2}, r3, "", true},
		{"T25", []string{r2}, blocked, "", true},
		{"T26", []string{r2}, r3, "", true},
		{"T27", []string{p1}, p0, "G2 on", true},
		{"T28", any, question, "", true},
		{"T29", any, Clear(Question), "", true},
		{"T30", any, Clear(Question), "", true},
		{"T30", any, blocked, "", true},
		{"T31", []string{p1, r0, r1, r2, r3}, pa, "", false},
		{"T31", []string{r0, r1, r2, r3}, p1, "", false},
		{"T32", []string{r2}, r3, "", true},
		{"T33", []string{p0}, r1, "G2 on", true},
		{"T33", []string{pa}, r1, "G2 off", true},
		{"T34", []string{p1, r0, r1, r2, r3}, Clear(Blocked), "", false},
		{"T35", []string{r2}, r0, "", true},
	}
}()

// Holds: t's gate condition holds under g.
func (t Transition) Holds(g Gates) bool {
	if t.Gate == "" {
		return true
	}
	name, state, _ := strings.Cut(t.Gate, " ")
	return map[string]bool{"G1": g.Triage, "G2": g.Plan, "G3": g.Merge}[name] == (state == "on")
}

// Rows is the table's answer to a write of Daisy's: the ids of the rows
// Daisy makes that write move, leaving stage from, under g, each once, in
// the table's order; none when no row does.
func Rows(from, move string, g Gates) []string {
	var rows []string
	for _, t := range Transitions {
		if t.Daisy && t.To == move && t.Holds(g) && (slices.Contains(t.From, Any) || slices.Contains(t.From, from)) && !slices.Contains(rows, t.ID) {
			rows = append(rows, t.ID)
		}
	}
	return rows
}

// Known: id is a row of the table.
func Known(id string) bool {
	return slices.ContainsFunc(Transitions, func(t Transition) bool { return t.ID == id })
}

// Moves: row id of the table moves stage from to move (a stage, a
// terminal, Closed, or a flag's Set or Clear), whoever makes it and under
// whichever gate: what reconcile's Move holds each of its writes to
// before it makes it.
func Moves(id, from, move string) bool {
	return slices.ContainsFunc(Transitions, func(t Transition) bool {
		return t.ID == id && t.To == move && (slices.Contains(t.From, Any) || slices.Contains(t.From, from))
	})
}
