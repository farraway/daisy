package reconcile

import (
	"daisy/internal/ops"
	"daisy/internal/swarm/state"
)

// StateWaits is what holds a swarm as a whole in its <state> alone, read
// with no forge and no clone (`daisy swarm status --global`, docs/swarm.md
// section 11): the State line's notes but the brief's (a restart asked
// for, the owner's batch and the QA held), the models unavailable on a
// credential (<state>/capacity) and the bases a main check could not check
// (<state>/main-unchecked), each as `status` reads it.
type StateWaits struct {
	State         StatusState
	Unavailable   []string
	MainUnchecked []string
}

// ReadStateWaits reads state's StateWaits; a capacity or main-unchecked
// file it cannot read is the error.
func ReadStateWaits(fs ops.FS, state state.Dir) (StateWaits, error) {
	w := StateWaits{State: readStateNotes(fs, state, false)}
	capacity, err := ReadCapacity(fs, state)
	if err != nil {
		return w, err
	}
	for _, u := range capacity {
		w.Unavailable = append(w.Unavailable, u.String())
	}
	w.MainUnchecked, err = readUnchecked(fs, state)
	return w, err
}
