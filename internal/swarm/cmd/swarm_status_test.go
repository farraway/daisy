package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/reconcile"
	"daisy/internal/swarm/state"
	"daisy/internal/verb"
)

// statusWS is a swarm initialised with --defaults, its $DAISY_LOCAL a
// temp directory and `docker ps` scripted.
type statusWS struct {
	*swarmWS
	now       time.Time // status's clock when set, else the Fake forge's
	flags     []string  // status's own flags
	docker    string    // docker ps's stdout
	dockerErr bool
}

func newStatusWS(t *testing.T) *statusWS {
	s := &statusWS{swarmWS: newSwarmWS(t)}
	if err := s.run("--defaults"); err != nil {
		t.Fatal(err)
	}
	// The swarm's token from <state>/env alone from here on, as the tests
	// of status and apply read it; the maintainer's stays in the
	// environment for init's next runs.
	s.secrets("export GITEA_TOKEN=\"tok-123\"\n")
	delete(s.vars, "GITEA_TOKEN")
	s.cloned()
	return s
}

// config is swarm.json as it stands.
func (s *statusWS) config() declare.Config {
	s.t.Helper()
	c, _, err := declare.Load(ops.Real().FS(), s.place.Root)
	if err != nil {
		s.t.Fatal(err)
	}
	return c
}

// edit rewrites swarm.json with edit applied.
func (s *statusWS) edit(edit func(c *declare.Config)) {
	s.t.Helper()
	c, _, err := declare.Load(ops.Real().FS(), s.place.Root)
	if err != nil {
		s.t.Fatal(err)
	}
	edit(&c)
	s.write("swarm.json", string(declare.Format(c)))
}

// iss is the issues repository's name, the swarm repository's.
func (s *statusWS) iss() string { return "swarm-app" }

// ref is issue n in the issues repository.
func (s *statusWS) ref(n int) forge.Ref { return forge.Ref{Repo: s.iss(), N: n} }

func (s *statusWS) state(rel string) string {
	return filepath.Join(s.local, "swarm", "forge.example.net", "acme", "swarm-app", rel)
}

// status is `swarm status` under ReadOnly, as the cli runs it, over the
// Fake forge.
func (s *statusWS) status(f forge.Adapter) error { return s.readOnly(swarmStatus, f) }

// readOnly runs a verb that reads the forge, status or connect, under
// ReadOnly, as the cli runs it, over the forge f, with s.flags.
func (s *statusWS) readOnly(run func(*Context, opener) error, f forge.Adapter) error {
	s.stdout.Reset()
	s.stderr.Reset()
	o := &ops.Fake{
		GetenvFn: func(k string) string { s.asked = append(s.asked, k); return s.vars[k] },
		NowFn: func() time.Time {
			if !s.now.IsZero() {
				return s.now
			}
			return fixedClock().Now()
		},
		ExecFn: func(dir, name string, args ...string) ([]byte, []byte, error) {
			if name != "docker" {
				return ops.Real().Exec(dir, name, args...)
			}
			if strings.Join(args, " ") != `ps --filter label=daisy.swarm --format {{.Names}} {{.Label "daisy.swarm"}} {{.Label "daisy.credential"}}` {
				s.t.Errorf("docker %q", args)
			}
			if s.dockerErr {
				return nil, []byte("Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?\n"), errors.New("exit status 1")
			}
			return []byte(s.docker), nil, nil
		},
		PromptFn: func(io.Reader, io.Writer, string) (string, error) { s.t.Error("status prompted"); return "", io.EOF },
	}
	c := &Context{Ops: o, Stdin: strings.NewReader(""), Stdout: &s.stdout, Stderr: &s.stderr, Flags: s.flags}
	return verb.ReadOnly(func(c *Context) error {
		return s.at(c, false, func(c *Context) error {
			return run(c, func(_ ops.Ops, _ declare.Forge, _ []string, token string) (forge.Adapter, error) {
				s.tokens = append(s.tokens, token)
				return f, nil
			})
		})
	})(c)
}

const statusPersonas = `Personas:
  owner        anthropic  claude-opus-5-5 high
  architect    anthropic  claude-fable-5-1 high
  worker       anthropic  claude-sonnet-5-5 medium
  adversary    openai     gpt-6.1-sol high
  sympathetic  anthropic  claude-opus-5-5 high
`

// statusIdle is the Capacity block of a swarm with no queue (section
// 7.10, rule 3).
const statusIdle = `Capacity:
  owner        queue 0, running 0
  architect    queue 0, running 0
  worker       queue 0, running 0
  adversary    queue 0, running 0
  sympathetic  queue 0, running 0
  Bottleneck: none
`

// After init: zero issues per stage, the gates, the personas, nothing
// running, no runs, no brief, so the owner's batch held (section 6).
func TestSwarmStatusAfterInit(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	want := `Swarm: acme/swarm-app on forge.example.net (gitea), repositories app, lib
State: ` + s.state("") + ` — owner batch held: no brief is active
Health: no apply
Gates: triage on, plan on, merge on
  proposal-posted            0
  proposal-accepted          0
  plan-0-posted              0
  plan-1-accepted            0
  plan-2-in-progress         0
  review-0-ready             0
  review-1-in-progress       0
  review-2-approved          0
  review-3-changes-requested 0
Running: none
` + statusPersonas + statusIdle + `Throughput:
  runs         0 (0 posted, 0 blocked, 0 questions, 0 failed, 0 faults, 0 other)
  cost         $0.00 today, $0.00 in all (0 runs without a cost); estimated $0.00 in all at list price (0 runs without an estimate)
  budget       none
  approved     0 pull requests; at the round limit 0, blocked there 0
  reverted     0 of 0 merged pull requests (no mirror fetched)
  auto         0 gates passed for routine jobs (triage 0, plan 0)
  stage time   none
Briefs: none active
Waiting for you: nothing
Held: nothing
`
	if s.stdout.String() != want || s.stderr.Len() != 0 {
		t.Errorf("stdout:\n%s\nwant:\n%s\nstderr: %s", s.stdout.String(), want, s.stderr.String())
	}
}

const (
	archMark   = "<!-- daisy-swarm role=architect run=1 -->\n**architect:**\n\n## Research\n"
	reconciler = "<!-- daisy-swarm role=reconciler run=1 -->\n**reconciler:**\n\nfailed"
)

// stagedStatus is a swarm with issues at every stage, paused and held
// ones, a running set and two active briefs.
func stagedStatus(t *testing.T) *statusWS {
	s := newStatusWS(t)
	s.edit(func(c *declare.Config) {
		c.Trusted = []string{"jane", "swarm-bot"}
		c.Resources = declare.Paths("docs/")
	})
	s.write("docs/briefs/roadmap.md", "# Roadmap\n\nStatus: active\n\n## M0\n")
	s.write("docs/briefs/old.md", "# Old\n\nStatus: done\n\n## M0\n")
	s.write("docs/briefs/next.md", "Status: active\n## M1\n")
	s.publish("briefs")
	s.fetchMirror() // status reads the briefs as the last pass left the mirror
	f := s.forge
	issue := func(label string) int {
		n, err := f.CreateIssue("t", "", []string{label})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	issue("swarm:proposal-posted")            // 1
	issue("swarm:proposal-posted")            // 2
	p3 := s.ref(issue("swarm:plan-0-posted")) // 3: the plan
	f.Comment(p3, archMark)
	f.Say(p3, "mallory", "untrusted, passed over")
	p4 := s.ref(issue("swarm:plan-0-posted")) // 4: the maintainer answered; still at the gate
	f.Comment(p4, archMark)
	f.Say(p4, "Jane", "revise step 2")
	p5 := s.ref(issue("swarm:plan-0-posted")) // 5: no plan yet; still at the gate
	f.Say(p5, "jane", archMark)
	issue("swarm:review-2-approved")           // 6
	b := s.ref(issue("swarm:plan-1-accepted")) // 7: blocked at its stage
	f.Relabel(b, "", lifecycle.Blocked)
	f.Comment(b, reconciler)
	issue("swarm:review-0-ready")    // 8
	f.PullInIssues("swarm/8-1", "s") // 9: a pull request is no issue
	f.Relabel(s.ref(9), "", "swarm:review-0-ready")
	closed := issue("swarm:proposal-accepted") // 10
	f.CloseIssue(closed)
	f.Relabel(s.ref(issue("swarm:plan-1-accepted")), "", lifecycle.Paused)   // 11
	f.Say(s.ref(issue("swarm:proposal-accepted")), "jane", "Blocked by #3")  // 12: #3 open
	f.Say(s.ref(issue("swarm:proposal-accepted")), "jane", "Blocked by #10") // 13: #10 closed
	inMilestone(t, f, "roadmap: M0")                                         // next.md's M1 has none on the forge yet

	os.MkdirAll(s.state(""), 0o755)
	os.WriteFile(s.state("paused"), []byte("paused 2026-11-06T10:00:00Z: swarm fault: docker: no such image\n"), 0o644)
	os.WriteFile(s.state("owner-held"), []byte("held 2026-11-06T09:00:00Z: proposed nothing\n"), 0o644)
	s.docker = "daisy-acme-app-8-adversary-1 acme/swarm-app#8/adversary \n" +
		"daisy-acme-app-0-owner-2 acme/swarm-app#0/owner anthropic/1\n" +
		"daisy-other-x-2-worker-1 other/x#2/worker openai/1\n" +
		"daisy-acme-app-12-check acme/swarm-app#12/check \n"
	return s
}

// The stages, the paused and held notes, the running set, the active
// briefs; every plan-0-posted issue waits under the plan gate, whoever
// spoke last in its thread (the flag's predicate, section 5); a blocked
// issue waits at its own stage; a paused one and one whose newest
// maintainer comment names an open blocker are held.
func TestSwarmStatusStages(t *testing.T) {
	t.Parallel()
	s := stagedStatus(t)
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	want := `Swarm: acme/swarm-app on forge.example.net (gitea), repositories app, lib
State: ` + s.state("") + ` — paused since 2026-11-06T10:00:00Z: swarm fault: docker: no such image — owner batch held: proposed nothing
Health: no apply, owner held, fault pause
Gates: triage on, plan on, merge on
  proposal-posted            2  #1 #2
  proposal-accepted          2  #12 #13
  plan-0-posted              3  #3 #4 #5
  plan-1-accepted            2  #7 #11
  plan-2-in-progress         0
  review-0-ready             1  #8
  review-1-in-progress       0
  review-2-approved          1  #6
  review-3-changes-requested 0
Running: #0 owner, #8 adversary, #12 check
` + statusPersonas
	briefs := "Briefs:\n  docs/briefs/next.md: 1 of 1 milestones not on the forge\n  docs/briefs/roadmap.md: 1 of 1 milestones with no issue\n" +
		"Waiting for you: triage #1 #2; plan #3 #4 #5; merge #6 (architecture); blocked #7 (architecture)\n" +
		"Held: paused #11; #12 blocked by #3\n"
	if out := s.stdout.String(); !strings.HasPrefix(out, want) || !strings.HasSuffix(out, briefs) {
		t.Errorf("stdout:\n%s\nwant:\n%s…\n%s", out, want, briefs)
	}

	// The gates off: nothing waits for triage, a plan or a merge.
	s.edit(func(c *declare.Config) {
		c.Gates = declare.Gates{}
		c.Budget = &declare.Budget{PerDay: 10, Total: 100}
	})
	s.dockerErr = true
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"Gates: triage off, plan off, merge off\n", "Waiting for you: blocked #7 (architecture); no check app lib\n",
		"Running: unknown (docker: Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?)\n",
		"  budget       $10.00 per day, $100.00 in all (declared, not enforced)\n"} {
		if !strings.Contains(s.stdout.String(), line) {
			t.Errorf("gates off: no %q in\n%s", line, s.stdout.String())
		}
	}

	// A worker run's check time counts its dependency step: from deps
	// started to check exited (section 11, Throughput).
	s.runResult("7-worker-1", ran("planned", "10:00:00", "9m", "deps started 2026-11-06T10:01:00Z\ndeps exited 0 2026-11-06T10:05:00Z\n"+checked("10:05:00", "2m")+"outcome posted\ncollected\n"), "")
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	if out := s.stdout.String(); !strings.Contains(out, ", check 6m0s (1)\n") {
		t.Errorf("the check's time from deps started:\n%s", out)
	}
}

// `swarm status --json` carries the report's facts as one JSON document,
// keys pinned, issues as numbers and stages as their labels; the lines
// stderr would carry are its warnings, stderr empty. A failure writes no
// document: the error is returned and the held warnings go to stderr.
func TestSwarmStatusJSON(t *testing.T) {
	t.Parallel()
	s := stagedStatus(t)
	inMilestone(t, s.forge, "roadmap: M0", 1)
	os.WriteFile(s.state("owner-held"), []byte("held 2026-11-06T09:00:00Z: waits on the jobs\n0-owner-3 waits #1 #2\n"), 0o644)
	os.WriteFile(s.state("qa-held"), []byte("held 2026-11-06T09:30:00Z: blocked: no browser\n"), 0o644)
	os.WriteFile(s.state("restart"), []byte("restart 2026-11-06T11:00:00Z\n"), 0o644)
	s.runResult("3-architect-1", "label swarm:proposal-accepted\nstarted 2026-11-06T08:00:00Z\nexited 0 2026-11-06T08:10:00Z\ncost 0.50 tokens 10/20 turns 3\noutcome posted\ncollected\n", "")
	s.edit(func(c *declare.Config) { c.Budget = &declare.Budget{PerDay: 10, Total: 100} })
	s.write(".env.sh", "")
	s.flags = []string{"--json"}
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(s.stdout.Bytes(), &doc); err != nil || s.stderr.Len() != 0 {
		t.Fatalf("%v\nstdout:\n%s\nstderr:\n%s", err, s.stdout.String(), s.stderr.String())
	}
	for key, want := range map[string]string{
		"repository":   `"acme/swarm-app"`,
		"forge":        `{"host":"forge.example.net","kind":"gitea"}`,
		"repositories": `["app","lib"]`,
		"state": `{"apply_not_running":null,"health":{"reports":[{"detail":"since 2026-11-06T09:00:00Z: waits on the jobs; released once #1 #2 are closed","name":"owner held"},{"detail":"at 2026-11-06T11:00:00Z","name":"restart requested"}],` +
			`"trips":[{"detail":"no apply holds ` + s.state("lock") + `","name":"no apply"},{"detail":"since 2026-11-06T09:30:00Z: blocked: no browser; only ` + "`swarm resume --qa`" + ` releases it","name":"qa held"},` +
			`{"detail":"paused since 2026-11-06T10:00:00Z: swarm fault: docker: no such image; ` + "`swarm resume`" + ` lifts it","name":"fault pause"}]},"no_active_brief":false,"owner_held":{"reason":"waits on the jobs","since":"2026-11-06T09:00:00Z","waits":[1,2]},"pass_busy":null,"path":"` + s.state("") +
			`","paused":{"reason":"swarm fault: docker: no such image","since":"2026-11-06T10:00:00Z"},"qa_held":{"reason":"blocked: no browser","since":"2026-11-06T09:30:00Z","waits":[]},"restart_requested_at":"2026-11-06T11:00:00Z"}`,
		"gates": `{"merge":true,"plan":true,"triage":true}`,
		"stages": `{"swarm:plan-0-posted":[3,4,5],"swarm:plan-1-accepted":[7,11],"swarm:plan-2-in-progress":[],"swarm:proposal-accepted":[12,13],"swarm:proposal-posted":[1,2],` +
			`"swarm:review-0-ready":[8],"swarm:review-1-in-progress":[],"swarm:review-2-approved":[6],"swarm:review-3-changes-requested":[]}`,
		"waiting": `{"ci_differs":[],"issues":[{"class":"architecture","issue":1,"item":"triage"},{"class":"architecture","issue":2,"item":"triage"},` +
			`{"class":"architecture","issue":3,"item":"plan"},{"class":"architecture","issue":4,"item":"plan"},{"class":"architecture","issue":5,"item":"plan"},` +
			`{"class":"architecture","issue":6,"item":"merge"},{"class":"architecture","issue":7,"item":"blocked"}],"main_red":[],"main_unchecked":[],"no_check":[],"notes":[]}`,
		"held":    `{"blocked_by":[{"by":3,"issue":12}],"overlaps":[],"paused":[11]}`,
		"running": `{"error":null,"members":[{"issue":0,"role":"owner"},{"issue":8,"role":"adversary"},{"issue":12,"role":"check"}]}`,
		"personas": `{"adversary":{"by_label":[],"effort":"high","model":"gpt-6.1-sol","provider":"openai"},"architect":{"by_label":[],"effort":"high","model":"claude-fable-5-1","provider":"anthropic"},` +
			`"owner":{"by_label":[],"effort":"high","model":"claude-opus-5-5","provider":"anthropic"},"sympathetic":{"by_label":[],"effort":"high","model":"claude-opus-5-5","provider":"anthropic"},` +
			`"worker":{"by_label":[],"effort":"medium","model":"claude-sonnet-5-5","provider":"anthropic"}}`,
		"throughput": `{"approved":{"at_round_limit":0,"blocked_at_round_limit":0,"pull_requests":0},"auto":{"plan":0,"triage":0},"budget":{"per_day":10,"total":100},` +
			`"cost":{"all":0.5,"estimated":0,"runs_without_cost":0,"runs_without_estimate":1,"today":0.5},"reverted":{"fetched":null,"merged_pulls":0,"reverted_pulls":0},"runs":{"blocked":0,"failed":0,"faults":0,"other":0,"posted":1,"questions":0,"total":1},` +
			`"stage_time":{"swarm:proposal-accepted":{"median_seconds":600,"runs":1}}}`,
		"corrections": `[{"blocks":0,"issue":3,"plan_revisions":0,"pulls":[]},{"blocks":0,"issue":4,"plan_revisions":0,"pulls":[]},{"blocks":1,"issue":7,"plan_revisions":0,"pulls":[]}]`,
		"briefs": `[{"met_run":null,"milestones":[{"closed":0,"heading":"M1","on_forge":false,"open":0}],"name":"next","path":"docs/briefs/next.md","shares_name_with":null},` +
			`{"met_run":null,"milestones":[{"closed":0,"heading":"M0","on_forge":true,"open":1}],"name":"roadmap","path":"docs/briefs/roadmap.md","shares_name_with":null}]`,
	} {
		var v any
		json.Unmarshal(doc[key], &v)
		if key == "throughput" {
			delete(v.(map[string]any), "idle_24h") // decision 202's, TestStatusIdleLine's
		}
		if got, _ := json.Marshal(v); string(got) != want {
			t.Errorf("%s:\n%s\nwant\n%s", key, got, want)
		}
	}
	var warnings []string
	json.Unmarshal(doc["warnings"], &warnings)
	if len(doc) != 16 || len(warnings) != 2 || warnings[0] != "⚠ "+filepath.Join(s.ws, ".env.sh")+": the swarm reads its secrets from "+s.state("env")+", not the clone; move them there and delete it" ||
		!strings.HasPrefix(warnings[1], "⚠ Drift: swarm.json differs from acme/swarm-app's main at ") {
		t.Errorf("%d keys, warnings %q", len(doc), warnings)
	}

	// The forge failing: no document, the error, the held warnings on stderr.
	err := s.status(failingReads{Fake: s.forge, login: true})
	if errText(err) != "Error: swarm: forge: GET /user: 401 invalid username, password or token" || s.stdout.Len() != 0 ||
		!strings.HasPrefix(s.stderr.String(), "⚠ "+filepath.Join(s.ws, ".env.sh")+": ") {
		t.Errorf("a forge failure: %v\nstdout %q\nstderr %q", err, s.stdout.String(), s.stderr.String())
	}
}

// `swarm status --waiting` prints the Waiting for you line alone, the
// line the whole report ends near, Held and the rest left out; with --json
// the document {waiting, warnings}, waiting as the whole report's.
func TestSwarmStatusWaiting(t *testing.T) {
	t.Parallel()
	s := stagedStatus(t)
	s.flags = []string{"--waiting"}
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	if out := s.stdout.String(); out != "Waiting for you: triage #1 #2; plan #3 #4 #5; merge #6 (architecture); blocked #7 (architecture)\n" || s.stderr.Len() != 0 {
		t.Errorf("--waiting:\n%s\nstderr: %s", out, s.stderr.String())
	}
	s.flags = []string{"--json"}
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	var whole map[string]json.RawMessage
	json.Unmarshal(s.stdout.Bytes(), &whole)
	s.flags = []string{"--waiting", "--json"}
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(s.stdout.Bytes(), &doc); err != nil || len(doc) != 2 || string(doc["waiting"]) != string(whole["waiting"]) ||
		string(doc["warnings"]) != "[]" || len(whole["waiting"]) == 0 || s.stderr.Len() != 0 {
		t.Errorf("--waiting --json: %v\n%s\nthe whole report's waiting: %s", err, s.stdout.String(), whole["waiting"])
	}
}

// Throughput, from runs/ only. Since 2026-11-19: a run ending in a
// question is counted under questions, not other; the cost line adds
// the runs' estimate at list price, from each run's persona and cost
// lines, the runs with no persona line or no cached count counted
// without one.
func TestSwarmStatusThroughput(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	today, yesterday := "started 2026-11-06T08:00:00Z\n", "started 2026-11-05T23:59:59Z\n"
	for name, result := range map[string]string{
		"3-architect-1":   today + "persona anthropic claude-fable-5-1 high\nexited 0 2026-11-06T08:10:00Z\ncost 0.50 tokens 10/20 turns 3 cached 0\nposted comment\nrelabelled swarm:proposal-accepted swarm:plan-0-posted\noutcome posted\ncollected\n",
		"12-worker-1":     today + "outcome question\ncollected\n",
		"13-worker-1":     today + "persona openai gpt-6.1-sol medium\ncost - tokens 3476833/12969 turns 1 cached 3390208\noutcome posted\ncollected\n",
		"3-adversary-1":   yesterday + "cost 1.25 tokens 1/2 turns 1\nrelabelled swarm:review-0-ready swarm:review-2-approved\noutcome posted\ncollected\n",
		"3-sympathetic-2": today + "relabelled swarm:review-0-ready swarm:plan-0-posted\noutcome posted\ncollected\n",
		"4-adversary-3":   today + "cost 0.25 tokens 1/2 turns 1\nrelabelled swarm:review-0-ready swarm:blocked\noutcome posted\ncollected\n",
		"4-worker-1":      today + "cost 2 tokens 1/2 turns 1\nfailed: push rejected\noutcome failed\ncollected\n",
		"5-worker-1":      today + "fault: provider\noutcome fault\ncollected\n",
		"0-owner-1":       today + "outcome blocked\ncollected\n",
		"6-architect-1":   today,
		"7-sympathetic-1": today + "relabelled swarm:review-0-ready swarm:proposal-accepted\noutcome failed\ncollected\n",
		// Recorded before decision 74's rename: the old names, read as the
		// new.
		"9-sympathetic-1": today + "relabelled swarm:in-review swarm:approved\noutcome posted\ncollected\n",
		"9-adversary-2":   today + "relabelled swarm:in-review swarm:planning\noutcome posted\ncollected\n",
		// From review-1-in-progress; the round limit's second time a flag.
		"10-adversary-1":   today + "relabelled swarm:review-1-in-progress swarm:review-2-approved\noutcome posted\ncollected\n",
		"10-sympathetic-2": today + "flagged swarm:blocked\noutcome posted\ncollected\n",
		"11-worker-1":      today + "relabelled swarm:plan-2-in-progress swarm:review-0-ready\noutcome posted\ncollected\n",
		"11-sympathetic-1": today + "relabelled swarm:review-1-in-progress swarm:review-0-ready\nflagged swarm:blocked\noutcome failed\ncollected\n",
		// A merge check and a main check are no member's run (section 12.1):
		// the throughput counts neither.
		"1-merge-1": "merge app aaaa into bbbb at cccc\npassed\ncollected\n",
		"0-main-1":  "main app bbbb tree dddd\nfailed: main check: exit 2\ncollected\n",
	} {
		os.MkdirAll(s.state("runs/"+name), 0o755)
		os.WriteFile(s.state("runs/"+name+"/result"), []byte(result), 0o644)
	}
	os.MkdirAll(s.state("runs/8-worker-1"), 0o755) // being prepared: no result yet
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	want := `Throughput:
  runs         17 (10 posted, 1 blocked, 1 questions, 3 failed, 1 faults, 1 other)
  cost         $2.75 today, $4.00 in all (13 runs without a cost); estimated $0.64 in all at list price (15 runs without an estimate)
  budget       none
  approved     3 pull requests; at the round limit 4, blocked there 2
  reverted     0 of 0 merged pull requests (no mirror fetched)
`
	if !strings.Contains(s.stdout.String(), want) {
		t.Errorf("stdout:\n%s\nwant:\n%s", s.stdout.String(), want)
	}
}

func TestSwarmStatusRefusals(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	s.secrets("")
	if err := s.status(s.forge); strings.ReplaceAll(errText(err), s.state("env"), "<state>/env") != "Error: swarm: $GITEA_TOKEN is not set (in <state>/env or the environment)" {
		t.Errorf("token unset: %v", err)
	}
	s = newStatusWS(t)
	if err := s.status(failingReads{Fake: s.forge, login: true}); errText(err) != "Error: swarm: forge: GET /user: 401 invalid username, password or token" {
		t.Errorf("a forge failure: %v", err)
	}
	if err := s.status(failingReads{Fake: s.forge, issues: true}); errText(err) != "Error: swarm: forge: GET /repos/acme/swarm-app/issues?…: 404 Not Found" {
		t.Errorf("a forge failure: %v", err)
	}
	s.edit(func(c *declare.Config) { c.MaxRounds = 0 })
	if err := s.status(s.forge); errText(err) != "Error: swarm.json: max_rounds: 0 is not between 1 and 10" {
		t.Errorf("invalid swarm.json: %v", err)
	}
	os.Remove(filepath.Join(s.ws, "swarm.json"))
	if err := s.status(s.forge); strings.ReplaceAll(errText(err), s.cwd, "<cwd>") != "Error: swarm.json: not found in <cwd> or a folder above it; cd into the swarm repository's clone, or run 'daisy swarm init'" {
		t.Errorf("no swarm.json: %v", err)
	}
}

// The Throughput's reverted line: the swarm pull requests merged on
// base in app's mirror, by a merge commit whose second parent a worker
// run pushed, and the one a revert on base names, as the mirror's last
// fetch left them; a merge of a head no run pushed is not one.
func TestSwarmStatusReverts(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	work := t.TempDir()
	gitIn(t, work, "init", "-q", "-b", "main")
	gitIn(t, work, "commit", "-q", "--allow-empty", "-m", "first")
	merged := map[string]string{} // a branch's merge commit
	for i, b := range []string{"swarm/1-1", "swarm/2-1", "feature"} {
		gitIn(t, work, "checkout", "-q", "-b", b, "main")
		os.WriteFile(filepath.Join(work, fmt.Sprint(i)), []byte(b), 0o644)
		gitIn(t, work, "add", "-A")
		gitIn(t, work, "commit", "-q", "-m", b)
		if b != "feature" {
			s.runResult(fmt.Sprintf("%d-worker-1", i+1), "branch "+b+" in app\npushed "+gitIn(t, work, "rev-parse", "HEAD")+"\noutcome posted\ncollected\n", "")
		}
		gitIn(t, work, "checkout", "-q", "main")
		gitIn(t, work, "merge", "-q", "--no-ff", "-m", "Merge "+b, b)
		merged[b] = gitIn(t, work, "rev-parse", "HEAD")
	}
	gitIn(t, work, "revert", "--no-edit", "-m", "1", merged["swarm/2-1"])
	gitIn(t, work, "revert", "--no-edit", "-m", "1", merged["feature"])
	mirror := s.state("git/app")
	os.MkdirAll(mirror, 0o755)
	gitIn(t, mirror, "init", "-q", "--bare")
	gitIn(t, mirror, "fetch", "-q", work, "+refs/heads/*:refs/heads/*")
	at := time.Date(2026, 11, 6, 7, 0, 0, 0, time.UTC)
	os.Chtimes(filepath.Join(mirror, "FETCH_HEAD"), at, at)
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	if want := "\n  reverted     1 of 2 merged pull requests (as of the mirrors' last fetch, 2026-11-06T07:00:00Z)\n"; !strings.Contains(s.stdout.String(), want) {
		t.Errorf("stdout:\n%s\nwant within:\n%s", s.stdout.String(), want)
	}
	s.flags = []string{"--json"}
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Throughput struct{ Reverted any }
	}
	json.Unmarshal(s.stdout.Bytes(), &doc)
	if got, _ := json.Marshal(doc.Throughput.Reverted); string(got) != `{"fetched":"2026-11-06T07:00:00Z","merged_pulls":2,"reverted_pulls":1}` {
		t.Errorf("throughput.reverted = %s", got)
	}
	// The mirror read but recording no fetch: the counts stand, the time
	// is unknown, not "no mirror fetched".
	os.Remove(filepath.Join(mirror, "FETCH_HEAD"))
	s.flags = nil
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	if want := "\n  reverted     1 of 2 merged pull requests (fetch time unknown)\n"; !strings.Contains(s.stdout.String(), want) {
		t.Errorf("stdout with no FETCH_HEAD:\n%s\nwant within:\n%s", s.stdout.String(), want)
	}
}

// runResult writes a run's result, and its out.md when out is not "".
func (s *statusWS) runResult(name, result, out string) {
	s.t.Helper()
	os.MkdirAll(s.state("runs/"+name+"/io"), 0o755)
	if err := os.WriteFile(s.state("runs/"+name+"/result"), []byte(result), 0o644); err != nil {
		s.t.Fatal(err)
	}
	if out != "" {
		os.WriteFile(s.state("runs/"+name+"/io/out.md"), []byte(out), 0o644)
	}
}

// ran is a run's result lines: its label (none for the batch), its start
// at the time of day start and its end length later, then rest.
func ran(label, start, length, rest string) string {
	from, end := span(start, length)
	head := ""
	if label != "" {
		head = "label swarm:" + label + "\n"
	}
	return head + "started " + from + "\nexited 0 " + end + "\n" + rest
}

// checked is a worker run's check lines, from start for length.
func checked(start, length string) string {
	from, end := span(start, length)
	return "check started " + from + "\ncheck exited 0 " + end + "\n"
}

func span(start, length string) (string, string) {
	from, _ := time.Parse(time.RFC3339, "2026-11-06T"+start+"Z")
	d, _ := time.ParseDuration(length)
	return from.Format(time.RFC3339), from.Add(d).Format(time.RFC3339)
}

// inMilestone is the milestone title on the forge, ensured as apply
// ensures it, with the issues ns put in it.
func inMilestone(t *testing.T, f *forge.Fake, title string, ns ...int) {
	t.Helper()
	id, err := f.EnsureMilestone(title)
	for _, n := range ns {
		if err == nil {
			err = f.SetMilestone(n, id)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
}

const m0 = "Brief: docs/briefs/m0.md — lib measured against upstream 2.0.0\n\nMeasure it.\n"

// Status on the first real run's swarm (docs/swarm.md section 13,
// Established by the first real run): batch 1's five proposals closed
// unanswered; batch 2's two proposals naming the brief; #6 planned
// once, built in two slices in lib, slice 1 reviewed in two rounds with
// one revision, slice 2 in one; the maintainer's only acts the relabels
// and the merges. Each count is the one the forge shows by hand, and
// the Waiting line follows the merges: merge, then next slice, then
// close.
func TestSwarmStatusStep7(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	s.edit(func(c *declare.Config) {
		c.Trusted = []string{"jane", "swarm-bot"}
		c.Resources = declare.Paths("docs/")
	})
	s.write("docs/briefs/m0.md", "# M0\n\nStatus: active\n\n## lib measured against upstream 2.0.0\n\n## lib green against upstream 2.0.0\n\n## Drift checks in CI\n\n## A second port\n")
	s.publish("briefs")
	s.fetchMirror() // status reads the briefs as the last pass left the mirror
	f := s.forge
	for i := 1; i <= 5; i++ { // batch 1, before the brief: closed by the maintainer
		n, _ := f.CreateIssue("a guess", mark("owner", 1)+"A job.\n", []string{"swarm:proposal-posted"})
		f.CloseIssue(n)
	}
	n, _ := f.CreateIssue("lib: pin to v2.0.0", mark("owner", 2)+m0, []string{"swarm:proposal-posted"}) // 6
	f.CreateIssue("lib: CI", mark("owner", 2)+m0, []string{"swarm:proposal-posted"})                    // 7
	is := s.ref(n)
	f.SetLabel(is, "swarm:proposal-accepted")
	f.Comment(is, mark("architect", 1)+"## Research\n\n## Steps\n\n1. lib: the mechanism.\n2. lib: the pin.\n")
	f.Relabel(is, "swarm:proposal-accepted", "swarm:plan-0-posted")
	f.SetLabel(is, "swarm:plan-1-accepted")
	slice := func(s int, heads ...string) forge.Ref {
		m, _ := f.CreatePull("lib", fmt.Sprintf("swarm/%d-%d", n, s), "main", "slice", mark("worker", 1)+"Refs acme/swarm-app#6\n")
		pr := forge.Ref{Repo: "lib", N: m}
		for i, h := range heads {
			f.Push(pr, h)
			if i > 0 {
				f.Comment(pr, mark("worker", 2)+"Left both findings, with reasons.\n")
			}
			adv := approve
			if i < len(heads)-1 {
				adv = requestChanges
			}
			f.Review(pr, forge.RequestChanges, mark("adversary", 1)+adv)
			f.Review(pr, forge.Approve, mark("sympathetic", 1)+approve)
		}
		return pr
	}
	s1 := slice(1, "aaa1", "aaa2")
	f.SetLabel(is, "swarm:review-2-approved")
	want := func(waiting string) {
		t.Helper()
		if err := s.status(f); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(s.stdout.String(), "Waiting for you: "+waiting+"\n") {
			t.Errorf("want Waiting for you: %s in\n%s", waiting, s.stdout.String())
		}
	}
	want("triage #7; merge #6 (architecture)")
	f.Merge(s1, "aaa2")
	want("triage #7; next slice #6 (architecture)")
	f.SetLabel(is, "swarm:plan-1-accepted")
	s2 := slice(2, "bbb1")
	f.SetLabel(is, "swarm:review-2-approved")
	want("triage #7; merge #6 (architecture)")
	f.Merge(s2, "bbb1")
	want("triage #7; close #6 (architecture)")
	f.CloseIssue(n)
	// The milestones apply mirrors from the brief, #6 and #7 in the first.
	inMilestone(t, f, "m0: lib measured against upstream 2.0.0", 6, 7)
	inMilestone(t, f, "m0: lib green against upstream 2.0.0")
	inMilestone(t, f, "m0: Drift checks in CI")
	inMilestone(t, f, "m0: A second port")

	// The first real run's runs, recorded before decision 74's rename
	// under the old stage names, which status reads under the new
	// (lifecycle.Renamed).
	s.runResult("0-owner-1", ran("", "08:26:22", "2m32s", "propose 5\nposted\noutcome posted\ncollected\n"), "## a guess\n")
	s.runResult("0-owner-2", ran("", "09:16:00", "2m57s", "propose 5\noutcome posted\ncollected\n"), "## lib: pin to v2.0.0\n"+m0)
	s.runResult("6-architect-1", ran("ready", "10:06:00", "6m9s", "posted comment\nrelabelled swarm:proposal-accepted swarm:plan-0-posted\noutcome posted\ncollected\n"), "")
	s.runResult("6-worker-1", ran("planned", "10:24:00", "2m43s", checked("10:27:00", "19s")+"relabelled swarm:plan-1-accepted swarm:review-0-ready\noutcome posted\ncollected\n"), "")
	s.runResult("6-adversary-1", ran("in-review", "10:33:00", "2m55s", "outcome posted\ncollected\n"), "")
	s.runResult("6-sympathetic-1", ran("in-review", "10:41:00", "1m44s", "relabelled swarm:review-0-ready swarm:review-3-changes-requested\noutcome posted\ncollected\n"), "")
	s.runResult("6-worker-2", ran("reviewed", "11:06:00", "2m14s", checked("11:09:00", "18s")+"relabelled swarm:review-3-changes-requested swarm:review-0-ready\noutcome posted\ncollected\n"), "")
	s.runResult("6-adversary-2", ran("in-review", "11:14:00", "2m43s", "outcome posted\ncollected\n"), "")
	s.runResult("6-sympathetic-2", ran("in-review", "11:22:00", "1m9s", "relabelled swarm:review-0-ready swarm:review-2-approved\noutcome posted\ncollected\n"), "")
	s.runResult("6-worker-3", ran("planned", "11:41:00", "1m44s", checked("11:43:00", "18s")+"relabelled swarm:plan-1-accepted swarm:review-0-ready\noutcome posted\ncollected\n"), "")
	s.runResult("6-adversary-3", ran("in-review", "11:49:00", "3m37s", "outcome posted\ncollected\n"), "")
	s.runResult("6-sympathetic-3", ran("in-review", "11:58:00", "1m24s", "relabelled swarm:review-0-ready swarm:review-2-approved\noutcome posted\ncollected\n"), "")
	if err := s.status(f); err != nil {
		t.Fatal(err)
	}
	wantTail := `Running: none
` + statusPersonas + statusIdle + `Throughput:
  runs         12 (12 posted, 0 blocked, 0 questions, 0 failed, 0 faults, 0 other)
  cost         $0.00 today, $0.00 in all (12 runs without a cost); estimated $0.00 in all at list price (12 runs without an estimate)
  budget       none
  approved     2 pull requests; at the round limit 0, blocked there 0
  reverted     0 of 0 merged pull requests (no mirror fetched)
  auto         0 gates passed for routine jobs (triage 0, plan 0)
  stage time   batch 2m45s (2), proposal-accepted 6m9s (1), plan-1-accepted 2m14s (2), review-0-ready 2m14s (6), review-3-changes-requested 2m14s (1), check 18s (3)
  #6           plan revisions 0, blocks 0; lib#1 rounds 2, maintainer comments 0; lib#2 rounds 1, maintainer comments 0
Briefs:
  docs/briefs/m0.md: lib measured against upstream 2.0.0 (1 open, 1 closed); 3 of 4 milestones with no issue
Waiting for you: triage #7
Held: nothing
`
	if out := withoutIdleLine(s.stdout.String()); !strings.HasSuffix(out, wantTail) {
		t.Errorf("stdout:\n%s\nwant it to end:\n%s", out, wantTail)
	}
}

// The counts' rules: a plan revision is an architect's plan after its
// first (BLOCKED: and another login's marker are none); a block is a
// reconciler note other than the round limit's first; a maintainer
// comment is a comment, review or line comment by a trusted login that is
// not the swarm's; a pull request an untrusted login opens with the
// issue's Refs line on a slice's branch is none of the issue's (section
// 10, Pulls); an issue with none of a plan, a pull request or a
// block has no line, and a closed one only within the batch's window
// (30 days), while a brief's milestone counts every issue the forge has
// in it, closed at any time or not the swarm's, and none outside it. A
// batch run's Met: line is read from the newest batch run with an output;
// a run's time from its start to its exit or timeout.
func TestSwarmStatusCorrections(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	s.edit(func(c *declare.Config) {
		c.Trusted = []string{"jane", "swarm-bot"}
		c.Resources = declare.Paths("docs/")
	})
	s.write("docs/briefs/m0.md", "Status: active\n\n## lib measured against upstream 2.0.0\n\n## Later\n")
	s.publish("briefs")
	s.fetchMirror() // status reads the briefs as the last pass left the mirror
	f := s.forge
	issue := func(label, body string) forge.Ref {
		n, _ := f.CreateIssue("t", body, []string{label})
		return s.ref(n)
	}
	a := issue("swarm:plan-0-posted", mark("owner", 1)+m0) // 1
	f.Comment(a, mark("architect", 1)+"## Research\n")
	f.Comment(a, mark("architect", 2)+"BLOCKED: which corpus?\n")
	f.Say(a, "jane", mark("architect", 3)+"not the swarm's")
	f.Comment(a, mark("architect", 4)+"## Research\nrevised\n")
	f.Comment(a, mark("reconciler", 1)+"architect run 2 is blocked (was swarm:plan-0-posted). Answer and relabel the issue to resume.")
	f.Comment(a, mark("reconciler", 1)+"Review round 5 of 5 on app#9 requested changes (was swarm:review-0-ready). The architect revises the plan from the reviews.")
	f.Comment(a, mark("reconciler", 2)+"Review round 5 of 5 on app#9 requested changes a second time (was swarm:review-0-ready). Relabel the issue to resume.")
	m, _ := f.CreatePull("lib", "swarm/1-1", "main", "s", mark("worker", 1)+"Refs acme/swarm-app#1\n")
	pr := forge.Ref{Repo: "lib", N: m}
	f.Push(pr, "ccc1")
	f.Say(pr, "jane", "why?")
	f.Say(pr, "mallory", "not trusted")
	f.Comment(pr, mark("worker", 1)+"because\n")
	f.SayOnLine(pr, "Jane", "a.go", 3, "this line")
	f.ReviewAs(pr, "jane", forge.RequestChanges, "no")
	f.ReviewAs(pr, "SWARM-BOT", forge.Commented, "the swarm's own login, unmarked")
	f.As(forge.Account{Login: "mallory"}).CreatePull("lib", "swarm/1-2", "main", "s", mark("worker", 2)+"Refs acme/swarm-app#1\n")
	b := issue("swarm:proposal-posted", "") // 2: a block, no plan
	f.Relabel(b, "", lifecycle.Blocked)
	f.Comment(b, mark("reconciler", 1)+"owner run 1 failed: no output (at swarm:proposal-posted). Remove swarm:blocked to resume.")
	issue("swarm:proposal-posted", mark("owner", 2)+m0) // 3: nothing to count
	old := issue("swarm:proposal-accepted", mark("owner", 2)+"Brief: docs/briefs/m0.md — Later\n")
	f.Comment(old, mark("architect", 1)+"## Research\n")
	f.CloseIssue(old.N)                                                                                   // 4
	f.CreateIssue("t", mark("owner", 2)+m0, []string{"swarm:proposal-posted", "swarm:proposal-accepted"}) // 5: two labels, one issue
	f.AddLabels("bug")
	if n, err := f.CreateIssue("t", "", []string{"bug"}); n != 6 || err != nil { // 6: the maintainer's own, in a milestone by hand
		t.Fatal(n, err)
	}
	issue("swarm:proposal-posted", mark("owner", 2)+m0) // 7: in no milestone yet, so not counted
	inMilestone(t, f, "m0: lib measured against upstream 2.0.0", 1, 3, 5, 6)
	inMilestone(t, f, "m0: Later", 4)

	s.runResult("0-owner-1", ran("", "08:00:00", "1m", "outcome posted\ncollected\n"), "Met: docs/briefs/other.md\n## x\n")
	s.runResult("0-owner-2", ran("", "09:00:00", "3m", "outcome posted\ncollected\n"), "Met: docs/briefs/m0.md\n\n## x\n")
	s.runResult("0-owner-3", ran("", "10:00:00", "2m", "failed: no output\noutcome failed\ncollected\n"), " \n")
	s.runResult("1-architect-4", "label swarm:plan-0-posted\nstarted 2026-11-06T10:00:00Z\ntimeout 2026-11-06T10:45:00Z\noutcome failed\ncollected\n", "")
	s.runResult("1-architect-5", "label swarm:plan-0-posted\nstarted 2026-11-06T11:00:00Z\nabandoned 2026-11-06T12:00:00Z\noutcome abandoned\ncollected\n", "")
	s.runResult("1-worker-1", ran("planned", "11:00:00", "4m", "check started 2026-11-06T11:04:00Z\n"), "")
	if err := s.status(f); err != nil {
		t.Fatal(err)
	}
	wantTail := `  stage time   batch 2m0s (3), plan-0-posted 45m0s (1), plan-1-accepted 4m0s (1)
  #1           plan revisions 1, blocks 2; lib#1 rounds 0, maintainer comments 3
  #2           plan revisions 0, blocks 1
  #4           plan revisions 0, blocks 0
Briefs:
  docs/briefs/m0.md: lib measured against upstream 2.0.0 (4 open, 0 closed); Later (0 open, 1 closed); met (owner run 2)
`
	if out := withoutIdleLine(s.stdout.String()); !strings.Contains(out, wantTail+"Waiting for you: ") {
		t.Errorf("stdout:\n%s\nwant it to end, before Waiting for you and Held:\n%s", out, wantTail)
	}

	s.now = fixedClock().Now().Add(31 * 24 * time.Hour) // #4 closed 31 days ago: out of the window
	if err := s.status(f); err != nil {
		t.Fatal(err)
	}
	if out := s.stdout.String(); strings.Contains(out, "  #4 ") || !strings.Contains(out, "Later (0 open, 1 closed)") {
		t.Errorf("31 days on:\n%s", out)
	}
}

// Met: is read from the owner's newest batch run with an output, never
// from a member's run or the QA's, however new (section 11,
// status).
func TestSwarmStatusMetFromBatchRunsOnly(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	s.edit(func(c *declare.Config) { c.Resources = declare.Paths("docs/") })
	s.write("docs/briefs/m0.md", "Status: active\n\n## First\n")
	s.publish("briefs")
	s.fetchMirror() // status reads the briefs as the last pass left the mirror
	s.runResult("0-owner-2", ran("", "09:00:00", "3m", "outcome posted\ncollected\n"), "Met: docs/briefs/m0.md\n")
	s.runResult("1-architect-3", ran("planning", "10:00:00", "3m", "outcome posted\ncollected\n"), "Met: docs/briefs/other.md\n\n## Research\nplan\n")
	s.runResult("0-qa-3", ran("", "11:00:00", "3m", "outcome posted\ncollected\n"), "NO FAILURE: /login\n")
	if err := s.status(s.forge); err != nil {
		t.Fatal(err)
	}
	if out := s.stdout.String(); !strings.Contains(out, "met (owner run 2)") {
		t.Errorf("stdout:\n%s", out)
	}
}

// status shows the running pass as busy once it is older than interval
// (section 11, status; <state>/pass, section 2): a pass begun more than
// interval ago is ` — pass busy since <time>: <step>` on the State line
// and `pass_busy` in the JSON; one begun within interval is neither.
func TestSwarmStatusPassBusy(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	s.edit(func(c *declare.Config) { c.Interval = "5m" })
	os.MkdirAll(s.state(""), 0o755)
	hold(t, s.state("")) // an apply runs the pass
	// The clock reads 2026-11-06 15:00 UTC.
	os.WriteFile(s.state("pass"), []byte("since 2026-11-06T14:54:59Z: (7) owner batch\n"), 0o644)
	if err := s.status(s.forge); err != nil || !strings.Contains(s.stdout.String(), "\nState: "+s.state("")+" — pass busy since 2026-11-06T14:54:59Z: (7) owner batch — ") {
		t.Errorf("a pass older than interval: %v\n%s", err, s.stdout.String())
	}
	s.flags = []string{"--json"}
	if err := s.status(s.forge); err != nil || !strings.Contains(s.stdout.String(), `"pass_busy": {`) || !strings.Contains(s.stdout.String(), `"since": "2026-11-06T14:54:59Z"`) {
		t.Errorf("--json: %v\n%s", err, s.stdout.String())
	}
	s.flags = nil
	os.WriteFile(s.state("pass"), []byte("since 2026-11-06T14:55:00Z: (7) owner batch\n"), 0o644)
	if err := s.status(s.forge); err != nil || strings.Contains(s.stdout.String(), "pass busy") {
		t.Errorf("a pass within interval: %v\n%s", err, s.stdout.String())
	}
}

// status tells a dead apply from a busy one (section 11, status): with
// <state>/pass left and no apply having run here (no lock file), the
// State line says the apply is not running, with the pass's record,
// whatever its age, and never "pass busy"; --json gives it as
// apply_not_running, pass_busy null.
func TestSwarmStatusApplyNotRunning(t *testing.T) {
	t.Parallel()
	s := newStatusWS(t)
	s.edit(func(c *declare.Config) { c.Interval = "5m" })
	os.MkdirAll(s.state(""), 0o755)
	want := " — apply not running (its last pass, since 2026-11-06T14:00:00Z, stopped at (7) owner batch) — "
	os.WriteFile(s.state("pass"), []byte("since 2026-11-06T14:00:00Z: (7) owner batch\n"), 0o644)
	if err := s.status(s.forge); err != nil || !strings.Contains(s.stdout.String(), "\nState: "+s.state("")+want) || strings.Contains(s.stdout.String(), "pass busy") {
		t.Errorf("no lock file: %v\n%s", err, s.stdout.String())
	}
	s.flags = []string{"--json"}
	if err := s.status(s.forge); err != nil || !strings.Contains(s.stdout.String(), `"apply_not_running": {`) || !strings.Contains(s.stdout.String(), `"pass_busy": null`) {
		t.Errorf("--json: %v\n%s", err, s.stdout.String())
	}
	s.flags = nil
	os.Remove(s.state("pass"))
	if err := s.status(s.forge); err != nil || strings.Contains(s.stdout.String(), "apply not running") {
		t.Errorf("no pass record: %v\n%s", err, s.stdout.String())
	}
}

// A lock naming a process gone says the apply is not running only as
// read from the host's process namespace (kthreadd its process 2): from
// a sandbox's or a container's own, where a live apply's pid is not
// there either, the pass note stays busy (section 11, status).
func TestSwarmStatusApplyHolderGone(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, second string // second is <proc>/2/comm, "" for no process 2
		dead         bool
	}{
		{"the host's namespace", "kthreadd\n", true},
		{"a namespace of its own", "zsh\n", false},
		{"no process 2", "", false},
	} {
		st, proc := state.Dir(t.TempDir()), t.TempDir()
		writeFile(t, st.Pass(), "since 2026-11-06T14:00:00Z: (7) owner batch\n")
		writeFile(t, st.Lock(), "apply since 2026-11-06T13:00:00Z pid 4242\n")
		os.MkdirAll(filepath.Join(proc, "self", "fd"), 0o755)
		if c.second != "" {
			writeFile(t, filepath.Join(proc, "2", "comm"), c.second)
		}
		s := reconcile.StatusState{PassBusy: &reconcile.StatusSince{Since: "2026-11-06T14:00:00Z", Reason: "(7) owner batch"}}
		notRunning(ops.Real().FS(), proc, st, &s)
		if (s.ApplyNotRunning != nil) != c.dead || (s.PassBusy == nil) != c.dead {
			t.Errorf("%s: pass busy %v, apply not running %v", c.name, s.PassBusy, s.ApplyNotRunning)
		}
	}
}

// A lock whose holder cannot be told (no <proc>/self/fd: unknown, as
// --global reads it) leaves status's pass note as it was: busy, not
// "apply not running" (section 11, status).
func TestSwarmStatusPassHolderUnknown(t *testing.T) {
	t.Parallel()
	st := state.Dir(t.TempDir())
	writeFile(t, st.Pass(), "since 2026-11-06T14:00:00Z: (7) owner batch\n")
	writeFile(t, st.Lock(), fmt.Sprintf("apply since 2026-11-06T13:00:00Z pid %d\n", os.Getpid()))
	busy := &reconcile.StatusSince{Since: "2026-11-06T14:00:00Z", Reason: "(7) owner batch"}
	s := reconcile.StatusState{PassBusy: busy}
	notRunning(ops.Real().FS(), t.TempDir(), st, &s)
	if s.PassBusy != busy || s.ApplyNotRunning != nil {
		t.Errorf("holder unknown: pass busy %v, apply not running %v", s.PassBusy, s.ApplyNotRunning)
	}
}
