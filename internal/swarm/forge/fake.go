package forge

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/lifecycle"
)

// Fake is an in-memory forge (section 10, "forge.Fake"): the issues
// repository and the declared repositories it is built with, their issues,
// pull requests, comments, reviews and line comments; the issues
// repository's milestones; one label set for all of them, as Gitea's
// organization labels are; numbers from one
// counter per repository, shared by its issues and pull requests; times
// from the Ops clock; and the account its token is. It applies the real
// adapters' semantics, and its helpers stand in for what other logins and
// git do on the forge. A helper given a number the Fake does not hold
// panics: that is the test's mistake. Tests assert on its state, never on
// which methods were called. It is safe for concurrent use, as two
// `apply` processes share one forge. As gives the same forge under
// another account's token, as the maintainer's token reaches it.
type Fake struct {
	*fakeState
	account Account // the token's: every write this Fake makes is its
}

// fakeState is the forge every view of one Fake shares.
type fakeState struct {
	mu          sync.Mutex
	o           ops.Ops
	owner, repo string   // forge.repo
	names       []string // the declared repositories
	labels      []string
	refuse      bool
	refuseFiles bool
	items       map[Ref]*item
	next        map[string]int
	reviewID    int64
	commentID   int64
	milestones  []fakeMilestone
	refuseMs    bool
	repository  *HeldRepository // forge.repo on the forge, nil while it holds none
	sshURL      string          // forge.repo's ssh_url
	seen        time.Time       // the latest time the Fake has read from its clock (now)
	refuseRepo  bool
	statuses    map[[2]string][]Check  // by {repository, commit}: each context's latest, in the order first reported
	requires    map[[2]string]bool     // by {repository, branch}: its protection requires checks
	contexts    map[[2]string][]string // by {repository, branch}: the contexts its protection requires
	tokens      map[string]Account     // each token the forge takes and its account (AddToken), for OpenFile
}

// HeldRepository is forge.repo as the Fake holds it: private, the account
// that created it ("" when AddRepository made it), and each collaborator's
// permission with the account that gave it, `write by <login>`.
type HeldRepository struct {
	Private       bool
	CreatedBy     string
	Collaborators map[string]string
}

// fakeMilestone is a milestone of the issues repository: its id is its
// place in the list, from 1.
type fakeMilestone struct{ title string }

// item is an issue, or a pull request when pull is set.
type item struct {
	title, body, author string
	created, closed     time.Time
	updated             time.Time // its last change, as Gitea dates one (touch)
	open                bool
	labels              []string
	milestone           int64
	comments            []Comment
	events              []Event
	files               []Attachment
	pull                *pullState
}

// Attachment is a file the Fake holds attached to an issue or a pull
// request (Attach): its name, the URL it is served at and its bytes.
type Attachment struct {
	Name, URL string
	Data      []byte
}

// Event is a write the Fake keeps on an issue's or a pull request's
// timeline, as the forge does: the account whose token made it, and what
// it did (`labeled <label>`, `unlabeled <label>`, `closed`, `merged`,
// `edited`, a body replaced, as the forge keeps its history).
// Comments and reviews carry their own author.
type Event struct{ Actor, What string }

type pullState struct {
	head, headSHA, base, mergeSHA string
	merged, refused               bool
	mergeable                     Mergeable
	reviews                       []Review
	lines                         []ReviewComment
}

var _ Adapter = (*Fake)(nil)

// fakeHost is the forge's host in the pages the Fake reports.
const fakeHost = "forge.example.net"

// NewFake is the forge of the issues repository repo (`<owner>/<repo>`)
// and the declared repositories names, whose token is account's; o's
// clock dates every entry.
func NewFake(o ops.Ops, repo string, names []string, account Account) *Fake {
	owner, r, _ := strings.Cut(repo, "/")
	return &Fake{&fakeState{o: o, owner: owner, repo: r, names: slices.Clone(names), items: map[Ref]*item{}, next: map[string]int{}}, account}
}

var _ Declarer = (*Fake)(nil)

// Declare adds the repositories of names it lacks, after those it
// holds, as the gitea adapter's Declare does.
func (f *Fake) Declare(names []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.names = declare(f.names, names)
}

// As is this forge under the token of account: its reads are the same
// forge's, and its writes are authored by account.
func (f *Fake) As(account Account) *Fake { return &Fake{f.fakeState, account} }

// Clone is a copy of this forge under the same token, its clock o: what
// either is given from now on, the other does not hold, so a test that
// explores what may happen next forks the forge at each state.
func (f *Fake) Clone(o ops.Ops) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := fakeState{o: o, owner: f.owner, repo: f.repo, names: slices.Clone(f.names), labels: slices.Clone(f.labels), refuse: f.refuse, refuseFiles: f.refuseFiles,
		items: make(map[Ref]*item, len(f.items)), next: maps.Clone(f.next), reviewID: f.reviewID, commentID: f.commentID,
		milestones: slices.Clone(f.milestones), refuseMs: f.refuseMs, sshURL: f.sshURL, seen: f.seen, refuseRepo: f.refuseRepo,
		statuses: make(map[[2]string][]Check, len(f.statuses)), requires: maps.Clone(f.requires), contexts: maps.Clone(f.contexts), tokens: maps.Clone(f.tokens)}
	for at, it := range f.items {
		cp := *it
		cp.labels, cp.comments, cp.events, cp.files = slices.Clone(it.labels), slices.Clone(it.comments), slices.Clone(it.events), slices.Clone(it.files)
		if it.pull != nil {
			pull := *it.pull
			pull.reviews, pull.lines = slices.Clone(it.pull.reviews), slices.Clone(it.pull.lines)
			cp.pull = &pull
		}
		c.items[at] = &cp
	}
	if f.repository != nil {
		held := *f.repository
		held.Collaborators = maps.Clone(f.repository.Collaborators)
		c.repository = &held
	}
	for k, v := range f.statuses {
		c.statuses[k] = slices.Clone(v)
	}
	return &Fake{&c, f.account}
}

// AddToken makes the forge take token as account's, as OpenFile opens it
// under a token.
func (f *Fake) AddToken(token string, account Account) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.tokens == nil {
		f.tokens = map[string]Account{}
	}
	f.tokens[token] = account
}

// Events is the timeline of the issue or pull request at, oldest first.
func (f *Fake) Events(at Ref) []Event {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(must(f.find(at)).events)
}

// record keeps a write on its timeline, made by this Fake's account,
// and dates it as the item's last change (touch).
func (f *Fake) record(it *item, what string) {
	it.events = append(it.events, Event{f.account.Login, what})
	f.touch(it)
}

// touch dates it's last change at the forge's latest time (now), as
// Gitea moves an issue's updated_at: at a comment added, a label, a
// milestone, a text or title replaced, a push, a review, a close or a
// merge; never at a comment edited (EditComment), which Gitea dates on
// the comment alone. A write that reads no time of its own takes the
// latest the Fake has read, so that the clock a test gives is read no
// more often than before.
func (f *Fake) touch(it *item) {
	if f.seen.After(it.updated) {
		it.updated = f.seen
	}
}

// now is the clock's time, kept as the latest the Fake has read (touch);
// the caller holds f.mu.
func (f *Fake) now() time.Time {
	t := f.o.Now()
	if t.After(f.seen) {
		f.seen = t
	}
	return t
}

// RefuseLabels makes every later label rename and create be refused:
// EnsureLabels fails as Gitea's refused write does, making nothing more.
func (f *Fake) RefuseLabels() { f.mu.Lock(); defer f.mu.Unlock(); f.refuse = true }

// AddLabels creates labels as an owner of the organization does by hand,
// refused or not.
func (f *Fake) AddLabels(names ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.addLabels(names...)
}

func (f *Fake) addLabels(names ...string) {
	for _, n := range names {
		if !slices.Contains(f.labels, n) {
			f.labels = append(f.labels, n)
		}
	}
}

// Labels is the label set, in creation order.
func (f *Fake) Labels() []string { f.mu.Lock(); defer f.mu.Unlock(); return slices.Clone(f.labels) }

// EnsureLabels renames and creates as Gitea's adapter does: a renamed
// label keeps its issues, which carry the new name from then on.
func (f *Fake) EnsureLabels(names []string) (int, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	holds := func(n string) bool { return slices.Contains(f.labels, n) }
	rename := renames(names, holds)
	missing := absent(names, holds, rename)
	if len(rename)+len(missing) > 0 && f.refuse {
		return 0, 0, refusedLabels(f.owner, rename, missing)
	}
	for _, r := range rename {
		f.labels[slices.Index(f.labels, r[0])] = r[1]
		for _, it := range f.items {
			if i := slices.Index(it.labels, r[0]); i >= 0 {
				it.labels[i] = r[1]
			}
		}
	}
	f.addLabels(missing...)
	return len(missing), len(rename), nil
}

func (f *Fake) Login() (Account, error) { return f.account, nil }

// find is the item at, as the forge answers a number it does not hold.
func (f *Fake) find(at Ref) (*item, error) {
	if it, ok := f.items[at]; ok {
		return it, nil
	}
	return nil, notFound(fmt.Sprintf("forge: %s/%s#%d: 404 not found", f.owner, at.Repo, at.N))
}

// notFound is the Fake's 404, which is ErrNotFound as Gitea's is.
type notFound string

func (e notFound) Error() string      { return string(e) }
func (notFound) Is(target error) bool { return target == ErrNotFound }

func (f *Fake) findPull(pr Ref) (*item, error) {
	it, err := f.find(pr)
	if err == nil && it.pull == nil {
		err = fmt.Errorf("forge: %s/%s#%d: 404 not a pull request", f.owner, pr.Repo, pr.N)
	}
	return it, err
}

// must is a helper's item: a number the Fake does not hold is the test's
// mistake.
func must(it *item, err error) *item {
	if err != nil {
		panic("forge.Fake: " + err.Error())
	}
	return it
}

func (f *Fake) add(repo string, it *item) int {
	f.next[repo]++
	n := f.next[repo]
	f.items[Ref{repo, n}] = it
	return n
}

func (it *item) issue(n int) Issue {
	return Issue{Number: n, Title: it.title, Body: it.body, Author: it.author, Created: it.created, Closed: it.closed, Updated: it.updated, CommentCount: len(it.comments), Open: it.open, Labels: slices.Clone(it.labels), Milestone: it.milestone, Pull: it.pull != nil}
}

// Issues: forge.repo's issues in state carrying label, by number; pull
// requests excluded.
func (f *Fake) Issues(state State, label string) ([]Issue, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []Issue
	for at, it := range f.items {
		if at.Repo == f.repo && it.pull == nil && it.open == (state == Open) && (label == "" || slices.Contains(it.labels, label)) {
			out = append(out, it.issue(at.N))
		}
	}
	slices.SortFunc(out, func(a, b Issue) int { return a.Number - b.Number })
	return out, nil
}

func (f *Fake) Issue(n int) (Issue, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.find(Ref{f.repo, n})
	if err != nil {
		return Issue{}, err
	}
	is := it.issue(n)
	is.Comments = slices.Clone(it.comments)
	return is, nil
}

// known: every label exists, as Gitea's id lookup requires.
func (f *Fake) known(method, repo string, labels ...string) error {
	for _, l := range labels {
		if !slices.Contains(f.labels, l) {
			return noLabel(method, f.owner, repo, l)
		}
	}
	return nil
}

func (f *Fake) CreateIssue(title, body string, labels []string) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.known("CreateIssue", f.repo, labels...); err != nil {
		return 0, err
	}
	var ls []string
	for _, l := range labels {
		if !slices.Contains(ls, l) {
			ls = append(ls, l)
		}
	}
	now := f.now()
	return f.add(f.repo, &item{title: title, body: body, author: f.account.Login, created: now, updated: now, open: true, labels: ls}), nil
}

// EditIssue replaces issue n's body; its creation time stays.
func (f *Fake) EditIssue(n int, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.find(Ref{f.repo, n})
	if err != nil {
		return err
	}
	it.body = body
	f.record(it, "edited")
	return nil
}

// EditTitle replaces issue n's title, kept on its timeline as the forges
// keep a title's change.
func (f *Fake) EditTitle(n int, title string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.find(Ref{f.repo, n})
	if err != nil {
		return err
	}
	it.title = title
	f.record(it, "retitled")
	return nil
}

func (f *Fake) Comment(at Ref, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.find(at)
	if err != nil {
		return err
	}
	f.say(it, f.account.Login, body)
	return nil
}

// say adds login's comment on it, numbered as the forge numbers its
// comments, never edited.
func (f *Fake) say(it *item, login, body string) {
	f.commentID++
	now := f.now()
	it.comments = append(it.comments, Comment{Author: login, Body: body, Created: now, Updated: now, ID: f.commentID})
	f.touch(it)
}

// EditComment replaces the body of the comment numbered id on the issue
// or pull request at, as its author or a writer of the repository edits
// it on the forge: its Updated moves to now; the item's own update time
// stays, as Gitea's does (touch).
func (f *Fake) EditComment(at Ref, id int64, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it := must(f.find(at))
	i := slices.IndexFunc(it.comments, func(c Comment) bool { return c.ID == id })
	it.comments[i].Body, it.comments[i].Updated = body, f.now()
}

// Say is a comment by login on an issue or a pull request.
func (f *Fake) Say(at Ref, login, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.say(must(f.find(at)), login, body)
}

// SayOnLine is a line comment by login on the pull request's current head.
func (f *Fake) SayOnLine(pr Ref, login, path string, line int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it := must(f.findPull(pr))
	it.pull.lines = append(it.pull.lines, ReviewComment{Author: login, Body: body, Path: path, Commit: it.pull.headSHA, Line: line, Created: f.now()})
	f.touch(it)
}

// Relabel adds add, then removes remove ("" on either side changes
// nothing there); both must exist in the label set, and no other label is
// touched. A remove equal to add leaves the issue without it, as Gitea's
// add then DELETE does.
func (f *Fake) Relabel(at Ref, remove, add string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.find(at)
	if err != nil {
		return err
	}
	var check []string
	for _, l := range []string{add, remove} {
		if l != "" {
			check = append(check, l)
		}
	}
	if err := f.known("Relabel", at.Repo, check...); err != nil {
		return err
	}
	if add != "" && !slices.Contains(it.labels, add) {
		it.labels = append(it.labels, add)
		f.record(it, "labeled "+add)
	}
	if remove != "" && slices.Contains(it.labels, remove) {
		it.labels = slices.DeleteFunc(it.labels, func(l string) bool { return l == remove })
		f.record(it, "unlabeled "+remove)
	}
	return nil
}

// SetLabel is the maintainer moving a stage by hand: every stage label
// at carries (lifecycle.IsStage) replaced by label, which the label set must hold;
// the others, the flag and the terminals among them, kept.
func (f *Fake) SetLabel(at Ref, label string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it := must(f.find(at))
	if err := f.known("SetLabel", at.Repo, label); err != nil {
		panic("forge.Fake: " + err.Error())
	}
	it.labels = slices.DeleteFunc(it.labels, lifecycle.IsStage)
	it.labels = append(it.labels, label)
	f.touch(it)
}

func (f *Fake) CloseIssue(n int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.find(Ref{f.repo, n})
	if err != nil {
		return err
	}
	if it.open {
		it.open, it.closed = false, f.now()
		f.record(it, "closed")
	}
	return nil
}

// ClosePull closes the pull request pr unmerged, as its opener or the
// maintainer does on the forge.
func (f *Fake) ClosePull(pr Ref) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it := must(f.findPull(pr))
	if it.open {
		it.open, it.closed = false, f.now()
		f.record(it, "closed")
	}
}

// PullInIssues opens a pull request in the issues repository, forge.repo,
// as a maintainer opens one there (the swarm opens none: it builds in the
// declared repositories); its number is the issues' next.
func (f *Fake) PullInIssues(head, title string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.now()
	return f.add(f.repo, &item{title: title, author: f.account.Login, created: now, updated: now, open: true, pull: &pullState{head: head, base: "main", mergeable: MergeableYes}})
}

// CreatePull opens a pull request in the declared repository repo; its
// head commit is "" until Push moves it, and it is mergeable until
// SetMergeable says otherwise, since the Fake holds no git. Like the
// forge, it refuses a second open pull request from head to base.
func (f *Fake) CreatePull(repo, head, base, title, body string) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !slices.Contains(f.names, repo) {
		return 0, fmt.Errorf("forge: CreatePull: %s is not a declared repository (%s)", repo, strings.Join(f.names, ", "))
	}
	for at, it := range f.items {
		if at.Repo == repo && it.pull != nil && it.open && it.pull.head == head && it.pull.base == base {
			return 0, fmt.Errorf("forge: POST /repos/%s/%s/pulls: 409 pull request already exists for these targets", f.owner, repo)
		}
	}
	now := f.now()
	it := &item{title: title, body: body, author: f.account.Login, created: now, updated: now, open: true, pull: &pullState{head: head, base: base, mergeable: MergeableYes}}
	return f.add(repo, it), nil
}

// Attach holds data as a file named name attached to the issue or pull
// request at, served at a URL on the forge's host; once RefuseAttachments
// is called, it refuses each file as the forge refuses one beyond its
// limits (413), ErrNotAttached.
func (f *Fake) Attach(at Ref, name string, data []byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.find(at)
	if err != nil {
		return "", err
	}
	if f.refuseFiles {
		return "", fmt.Errorf("%w: forge: POST /repos/%s/%s/issues/%d/assets: 413 file size exceeds the limit", ErrNotAttached, f.owner, at.Repo, at.N)
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("%s#%d %d %s", at.Repo, at.N, len(it.files), name)))
	a := Attachment{Name: name, URL: "https://" + fakeHost + "/attachments/" + hex.EncodeToString(sum[:8]), Data: slices.Clone(data)}
	it.files = append(it.files, a)
	return a.URL, nil
}

// RefuseAttachments makes every later Attach be refused.
func (f *Fake) RefuseAttachments() { f.mu.Lock(); defer f.mu.Unlock(); f.refuseFiles = true }

// Attachments is the files attached to the issue or pull request at,
// oldest first.
func (f *Fake) Attachments(at Ref) []Attachment {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(must(f.find(at)).files)
}

// Push moves a pull request's head to sha.
func (f *Fake) Push(pr Ref, sha string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it := must(f.findPull(pr))
	it.pull.headSHA = sha
	f.touch(it)
}

// SetMergeable is the forge computing pr's mergeability as m, as it
// does after a push to the pull request or to its base: a pull request
// not MergeableYes is reported so by Pulls and refused by Merge.
func (f *Fake) SetMergeable(pr Ref, m Mergeable) {
	f.mu.Lock()
	defer f.mu.Unlock()
	must(f.findPull(pr)).pull.mergeable = m
}

// RefuseMerge makes every later Merge of pr be refused while the forge
// still reports it mergeable, as a branch protection rule the swarm's
// own reviews do not satisfy refuses it.
func (f *Fake) RefuseMerge(pr Ref) {
	f.mu.Lock()
	defer f.mu.Unlock()
	must(f.findPull(pr)).pull.refused = true
}

// SetStatus is a check reporting state for context on commit sha in the
// declared repository repo, as a CI posts a commit status: the context's
// latest, replacing its earlier one.
func (f *Fake) SetStatus(repo, sha, context, state string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.statuses == nil {
		f.statuses = map[[2]string][]Check{}
	}
	key := [2]string{repo, sha}
	if i := slices.IndexFunc(f.statuses[key], func(c Check) bool { return c.Context == context }); i >= 0 {
		f.statuses[key][i].State = state
		return
	}
	f.statuses[key] = append(f.statuses[key], Check{context, state})
}

// RequireChecks protects branch of the declared repository repo with
// required status checks, as its administrator does on the forge, the
// contexts named (globs) required by name: Merge then refuses a pull
// request into it whose head has a check not success, or none, or no
// success for a context named.
func (f *Fake) RequireChecks(repo, branch string, contexts ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.requires == nil {
		f.requires, f.contexts = map[[2]string]bool{}, map[[2]string][]string{}
	}
	f.requires[[2]string{repo, branch}] = true
	f.contexts[[2]string{repo, branch}] = contexts
}

func (f *Fake) Status(repo, sha string) ([]Check, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.statuses[[2]string{repo, sha}]), nil
}

// PostStatus is SetStatus by the swarm; a repository not declared is
// not found, as Gitea's 404. The description is not kept: Status does
// not read it.
func (f *Fake) PostStatus(repo, sha string, c Check, _ string) error {
	f.mu.Lock()
	declared, owner := slices.Contains(f.names, repo), f.owner
	f.mu.Unlock()
	if !declared {
		return notFound(fmt.Sprintf("forge: POST /repos/%s/%s/statuses/%s: 404 Not Found", owner, repo, sha))
	}
	f.SetStatus(repo, sha, c.Context, c.State)
	return nil
}

// RequiresChecks: a repository not declared is not found, as Gitea's
// 404 for a repository it does not hold.
func (f *Fake) RequiresChecks(repo, branch string) (bool, []string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !slices.Contains(f.names, repo) {
		return false, nil, notFound(fmt.Sprintf("forge: GET /repos/%s/%s/branches/%s: 404 Not Found", f.owner, repo, branch))
	}
	key := [2]string{repo, branch}
	return f.requires[key], slices.Clone(f.contexts[key]), nil
}

// checksPass: the checks on pull request it's head let its merge
// through: its base requires none, or the head has one at least and
// every one is success.
func (f *Fake) checksPass(repo string, it *item) bool {
	if !f.requires[[2]string{repo, it.pull.base}] {
		return true
	}
	checks := f.statuses[[2]string{repo, it.pull.headSHA}]
	for _, want := range f.contexts[[2]string{repo, it.pull.base}] {
		if !slices.ContainsFunc(checks, func(c Check) bool { return ContextMatch(want, c.Context) }) {
			return false
		}
	}
	return len(checks) > 0 && !slices.ContainsFunc(checks, func(c Check) bool { return c.State != "success" })
}

// Pulls: the swarm's pull requests for issue n in every declared
// repository opened by one of openers (section 10's filter), by slice,
// each at its page on fakeHost.
func (f *Fake) Pulls(n int, openers []string) ([]Pull, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	type bySlice struct {
		s int
		p Pull
	}
	var found []bySlice
	for _, name := range f.names {
		for m := 1; m <= f.next[name]; m++ {
			it := f.items[Ref{name, m}]
			if it == nil || it.pull == nil {
				continue
			}
			s, ok := swarmPull(it.pull.head, it.title, it.body, it.author, f.owner, f.repo, name, n, openers)
			if !ok {
				continue
			}
			url := fmt.Sprintf("https://%s/%s/%s/pulls/%d", fakeHost, f.owner, name, m)
			found = append(found, bySlice{s, Pull{Repo: name, Number: m, URL: url, Title: it.title, Body: it.body, Head: it.pull.head, HeadSHA: it.pull.headSHA,
				Base: it.pull.base, MergeSHA: it.pull.mergeSHA, Open: it.open, Merged: it.pull.merged, Mergeable: it.pull.mergeable, Labels: slices.Clone(it.labels), Author: it.author, Created: it.created}})
		}
	}
	slices.SortStableFunc(found, func(a, b bySlice) int { return a.s - b.s })
	out := make([]Pull, len(found))
	for i, f := range found {
		out[i] = f.p
	}
	return out, nil
}

func (f *Fake) PullComments(pr Ref) ([]Comment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.findPull(pr)
	if err != nil {
		return nil, err
	}
	return slices.Clone(it.comments), nil
}

func (f *Fake) Reviews(pr Ref) ([]Review, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.findPull(pr)
	if err != nil {
		return nil, err
	}
	return slices.Clone(it.pull.reviews), nil
}

func (f *Fake) ReviewComments(pr Ref) ([]ReviewComment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.findPull(pr)
	if err != nil {
		return nil, err
	}
	return slices.Clone(it.pull.lines), nil
}

// Review stores a comment-type review on the pull request's current head:
// the fallback, since the Fake opens every pull request as its own login.
func (f *Fake) Review(pr Ref, _ Verdict, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.findPull(pr)
	if err != nil {
		return err
	}
	f.reviewID++
	it.pull.reviews = append(it.pull.reviews, Review{ID: f.reviewID, Author: f.account.Login, Body: body, State: Commented, Commit: it.pull.headSHA, Submitted: f.now()})
	f.touch(it)
	return nil
}

// ReviewAs is a review by login with verdict on the pull request's
// current head, as the maintainer submits one.
func (f *Fake) ReviewAs(pr Ref, login string, verdict Verdict, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	it := must(f.findPull(pr))
	f.reviewID++
	it.pull.reviews = append(it.pull.reviews, Review{ID: f.reviewID, Author: login, Body: body, State: verdict, Commit: it.pull.headSHA, Submitted: f.now()})
	f.touch(it)
}

// Approve is a formal approving review of pr at the commit head by this
// Fake's account; like the forge, it refuses an approval of the account's
// own pull request (422) and never falls back to a comment-type review.
func (f *Fake) Approve(pr Ref, head string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.findPull(pr)
	if err != nil {
		return err
	}
	if strings.EqualFold(it.author, f.account.Login) {
		return fmt.Errorf("forge: POST /repos/%s/%s/pulls/%d/reviews: 422 approve your own pull is not allowed", f.owner, pr.Repo, pr.N)
	}
	f.reviewID++
	it.pull.reviews = append(it.pull.reviews, Review{ID: f.reviewID, Author: f.account.Login, State: Approve, Commit: head, Submitted: f.now()})
	f.touch(it)
	return nil
}

// Merge merges an open pull request whose head is head and which is
// mergeable (SetMergeable), recording a merge commit; it closes no issue.
// One closed unmerged is not found (404), as Gitea's handler answers its
// ErrIsClosed. It refuses in Gitea's order, mergeability before the head:
// one merged or not mergeable with 405 "Please try again later", whether
// it conflicts or the forge is still computing, one whose base requires
// checks (RequireChecks) while its head has none or one not success with
// 405, one refused (RefuseMerge) with 405, then a head that is not the
// current one with 409.
func (f *Fake) Merge(pr Ref, head string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.findPull(pr)
	if err != nil {
		return err
	}
	switch {
	case !it.open && !it.pull.merged:
		return notFound(fmt.Sprintf("forge: POST /repos/%s/%s/pulls/%d/merge: 404 Not Found", f.owner, pr.Repo, pr.N))
	case !it.open || it.pull.mergeable != MergeableYes:
		return fmt.Errorf("%w: 405 Please try again later", ErrNotMergeable)
	case !f.checksPass(pr.Repo, it):
		return fmt.Errorf("%w: 405 Not all required status checks successful", ErrNotMergeable)
	case it.pull.refused:
		return fmt.Errorf("%w: 405 not allowed to merge", ErrNotMergeable)
	case it.pull.headSHA != head:
		return fmt.Errorf("%w: 409 head out of date", ErrNotMergeable)
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("merge %s#%d %s", pr.Repo, pr.N, head)))
	it.pull.mergeSHA, it.pull.merged = hex.EncodeToString(sum[:]), true
	it.open, it.closed = false, f.now()
	f.record(it, "merged")
	return nil
}

// RefuseMilestones makes every later milestone create, and every later
// SetMilestone, be refused as the forge refuses an account without write
// access to the issues (403).
func (f *Fake) RefuseMilestones() { f.mu.Lock(); defer f.mu.Unlock(); f.refuseMs = true }

// Milestones: the issues repository's milestones, in creation order, each
// with its open and closed items counted, a pull request among them as
// Gitea counts one.
func (f *Fake) Milestones() ([]Milestone, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]Milestone, len(f.milestones))
	for i, m := range f.milestones {
		out[i] = Milestone{ID: int64(i + 1), Title: m.title}
	}
	for at, it := range f.items {
		if at.Repo != f.repo || it.milestone == 0 {
			continue
		}
		if m := &out[it.milestone-1]; it.open {
			m.Open++
		} else {
			m.Closed++
		}
	}
	return out, nil
}

// EnsureMilestone: the first milestone titled title, or a new one.
func (f *Fake) EnsureMilestone(title string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if i := slices.IndexFunc(f.milestones, func(m fakeMilestone) bool { return m.title == title }); i >= 0 {
		return int64(i + 1), nil
	}
	if f.refuseMs {
		return 0, fmt.Errorf("forge: POST /repos/%s/%s/milestones: 403 forbidden", f.owner, f.repo)
	}
	f.milestones = append(f.milestones, fakeMilestone{title})
	return int64(len(f.milestones)), nil
}

// SetMilestone puts issue n in the milestone id, which must exist (0
// takes it out of its milestone).
func (f *Fake) SetMilestone(n int, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	it, err := f.find(Ref{f.repo, n})
	switch {
	case err != nil:
		return err
	case f.refuseMs:
		return fmt.Errorf("forge: PATCH /repos/%s/%s/issues/%d: 403 forbidden", f.owner, f.repo, n)
	case id < 0 || id > int64(len(f.milestones)):
		return fmt.Errorf("forge: PATCH /repos/%s/%s/issues/%d: 422 milestone %d does not exist", f.owner, f.repo, n, id)
	}
	it.milestone = id
	f.touch(it)
	return nil
}

// SetSSHURL is the ssh_url the forge reports for forge.repo once it
// holds it; its default branch is main.
func (f *Fake) SetSSHURL(u string) { f.mu.Lock(); defer f.mu.Unlock(); f.sshURL = u }

// AddRepository makes the forge hold forge.repo, private, as a
// maintainer creates it by hand.
func (f *Fake) AddRepository() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.repository = &HeldRepository{Private: true, Collaborators: map[string]string{}}
}

// RefuseRepository makes every later CreateRepository and AddCollaborator
// be refused, as the forge's 403 to a token without the owner's rights.
func (f *Fake) RefuseRepository() { f.mu.Lock(); defer f.mu.Unlock(); f.refuseRepo = true }

// Held is forge.repo as the forge holds it, ok false while it holds none.
func (f *Fake) Held() (r HeldRepository, ok bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.repository == nil {
		return HeldRepository{}, false
	}
	r = *f.repository
	r.Collaborators = maps.Clone(r.Collaborators)
	return r, true
}

func (f *Fake) held() Repository { return Repository{SSHURL: f.sshURL, DefaultBranch: "main"} }

// Repository is forge.repo as the forge holds it, ErrNotFound when none.
func (f *Fake) Repository() (Repository, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.repository == nil {
		return Repository{}, notFound(fmt.Sprintf("forge: GET /repos/%s/%s: 404 Not Found", f.owner, f.repo))
	}
	return f.held(), nil
}

// CreateRepository creates forge.repo, private, by this Fake's account;
// one the forge holds already is the forge's 409.
func (f *Fake) CreateRepository() (Repository, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	path := "/orgs/" + f.owner + "/repos"
	switch {
	case f.refuseRepo:
		return Repository{}, fmt.Errorf("forge: POST %s: 403 forbidden", path)
	case f.repository != nil:
		return Repository{}, fmt.Errorf("forge: POST %s: 409 The repository with the same name already exists.", path)
	}
	f.repository = &HeldRepository{Private: true, CreatedBy: f.account.Login, Collaborators: map[string]string{}}
	return f.held(), nil
}

// AddCollaborator gives login write access to forge.repo, recording which
// account gave it.
func (f *Fake) AddCollaborator(login string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	path := fmt.Sprintf("/repos/%s/%s/collaborators/%s", f.owner, f.repo, login)
	switch {
	case f.repository == nil:
		return notFound("forge: PUT " + path + ": 404 Not Found")
	case f.refuseRepo:
		return fmt.Errorf("forge: PUT %s: 403 forbidden", path)
	}
	f.repository.Collaborators[login] = "write by " + f.account.Login
	return nil
}
