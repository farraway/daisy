package declare

import (
	"slices"
	"strings"
)

// A Role is a persona of the swarm (section 4): a key of swarm.json's
// personas, the name of its prompt file, and the word a run's name, its
// container and its marks carry.
type Role string

// The six roles (section 4).
const (
	OwnerRole       Role = "owner"
	ArchitectRole   Role = "architect"
	WorkerRole      Role = "worker"
	AdversaryRole   Role = "adversary"
	SympatheticRole Role = "sympathetic"
	// QARole is the sixth, which a swarm declares with the QA trigger
	// alone (section 3, qa).
	QARole Role = "qa"
)

// Roles are the five personas every swarm declares, in the order the
// file and the wizard list them.
var Roles = []Role{OwnerRole, ArchitectRole, WorkerRole, AdversaryRole, SympatheticRole}

// AllRoles is every persona swarm.json may declare, in the order the
// file lists them.
var AllRoles = append(slices.Clone(Roles), QARole)

// RoleNames is the roles' names joined by sep.
func RoleNames(roles []Role, sep string) string {
	names := make([]string, len(roles))
	for i, r := range roles {
		names[i] = string(r)
	}
	return strings.Join(names, sep)
}

// traits is what each role does that Daisy's rules ask of it, by role:
// the rules read the trait, and a new role is a row here plus the
// collection of its output, which differs by role in substance and
// stays code.
var traits = map[Role]struct {
	reviews       bool // reviews a pull request's head (section 6)
	onPull        bool // works on a pull request: its runs are discarded when it closes (section 7.6)
	proposes      bool // proposes issues in batch runs (section 6)
	writesNotes   bool // its copy of the notes is writable, its changes pushed (section 7.2)
	builds        bool // plans or builds the change (section 7.3)
	answers       bool // answers a question passed up to it (section 6, The question)
	readsBranches bool // its runs are given branches.md (section 7.8)
	clonesEvery   bool // works over every declared repository, each cloned at base (section 7.1, step 3)
}{
	OwnerRole:       {proposes: true, answers: true, writesNotes: true, clonesEvery: true},
	ArchitectRole:   {answers: true, writesNotes: true, builds: true, readsBranches: true, clonesEvery: true},
	WorkerRole:      {onPull: true, builds: true, readsBranches: true},
	AdversaryRole:   {reviews: true, onPull: true, readsBranches: true},
	SympatheticRole: {reviews: true, onPull: true, readsBranches: true},
	QARole:          {proposes: true, clonesEvery: true},
}

// Reviews: the role reviews a pull request's head, the adversary or the
// sympathetic reviewer.
func (r Role) Reviews() bool { return traits[r].reviews }

// OnPull: the role works on a pull request, the worker or a reviewer.
func (r Role) OnPull() bool { return traits[r].onPull }

// Proposes: the role proposes issues in batch runs, the owner or the QA.
func (r Role) Proposes() bool { return traits[r].proposes }

// WritesNotes: the role's copy of the notes is writable, and its changes
// are pushed (section 7.2): the owner's and the architect's.
func (r Role) WritesNotes() bool { return traits[r].writesNotes }

// Builds: the role plans or builds the change, the architect and the
// worker: its system.md carries praxis and the testing skill, and its
// Task names the protected paths (section 7.3).
func (r Role) Builds() bool { return traits[r].builds }

// Answers: the role answers a question passed up to it (section 6, The
// question), the architect a member's and the owner the architect's;
// its runs read the issue's thread.
func (r Role) Answers() bool { return traits[r].answers }

// ReadsBranches: the role's runs are given branches.md (section 7.8):
// the worker, the reviewers and the architect.
func (r Role) ReadsBranches() bool { return traits[r].readsBranches }

// ClonesEvery: the role works over every declared repository, each
// cloned at base under /job/work/<name> (section 7.1, step 3): the
// owner, the architect and the QA.
func (r Role) ClonesEvery() bool { return traits[r].clonesEvery }
