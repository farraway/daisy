package cmd

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/runner"
	"daisy/internal/testenv"
)

// planned is a new issue #1 with an accepted one-slice plan at planned.
func (a *applyWS) planned(plan string) {
	a.t.Helper()
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:proposal-accepted"})
	a.runner.Script(1, "architect", runner.Canned{Out: plan})
	a.pass()
	a.forge.SetLabel(issue1, "swarm:plan-1-accepted")
}

// A product repository that tracks a file named as a mount point once was
// in a clone (.swarm, .notes with notes on, .resources with a resource)
// no longer refuses the launch: no mount point is in a clone (sections
// 7.1, 7.7 and 7.8, The run's folder), so the worker launches and finds
// the file as its tree holds it.
func TestSwarmApplyProductFileNamedAsAMountPoint(t *testing.T) {
	t.Parallel()
	for _, point := range []string{".swarm", ".notes", ".resources"} {
		t.Run(point, func(t *testing.T) {
			a := newApplyWS(t) // docs/ its one resource
			if point == ".notes" {
				a.edit(func(c *declare.Config) { c.Notes = true })
				a.publish("notes on")
				a.fetchMirror()
			}
			dir := t.TempDir()
			gitIn(t, "", "clone", "-q", a.upstream("app"), dir)
			os.WriteFile(filepath.Join(dir, point), []byte("the product's own\n"), 0o644)
			gitIn(t, dir, "add", "-A")
			gitIn(t, dir, "-c", "user.name=T", "-c", "user.email=t@example.net", "commit", "-q", "-m", "a file "+point)
			gitIn(t, dir, "push", "-q", "origin", "HEAD:main")
			a.planned(oneSlice)
			var seen string
			a.runner.Script(1, "worker", runner.Canned{Out: "Done.\n", Work: in("app", func(work string) error {
				b, err := os.ReadFile(filepath.Join(work, point))
				seen = string(b)
				return err
			})})
			a.pass()
			if r := a.result("1-worker-1"); strings.Contains(r, "launch-failed") || !strings.Contains(r, "\nstarted ") || seen != "the product's own\n" {
				t.Errorf("the file %q, result:\n%s", seen, r)
			}
		})
	}
}

// Every work-failure row of section 7.7 a worker or a reviewer can meet,
// then T17: the in-progress stage the launch wrote taken back to the
// launch's (plan-1-accepted, review-0-ready), swarm:blocked beside it, the
// stage in the note, and a failed worker's commits kept in the mirror;
// then T18, the flag removed, runs the role again.
func TestSwarmApplyWorkFailures(t *testing.T) {
	testenv.SkipAsRoot(t)
	t.Parallel()
	secret := "oauth-token-0123456789abcdef0123456789"
	for _, tc := range []struct {
		name   string
		review bool // the failure is the adversary's, #1 in review
		canned runner.Canned
		check  runner.Canned
		deps   runner.Canned
		setup  func(a *applyWS)
		reason string
		kept   bool
	}{
		{name: "timeout", canned: runner.Canned{Out: "half\n", TimedOut: true, Code: 137, Work: in("app", commit(map[string]string{"main.go": "half\n"}, "Half"))}, reason: "timeout after 45m", kept: true},
		{name: "non-zero exit", canned: runner.Canned{Out: "x\n", Code: 2}, reason: "exit 2"},
		{name: "no output", canned: runner.Canned{Work: in("app", commit(map[string]string{"main.go": "v1\n"}, "v1"))}, reason: "no output", kept: true},
		{name: "no commits", canned: runner.Canned{Out: "Nothing to do.\n"}, reason: "no commits"},
		{name: "protected path", canned: runner.Canned{Out: "Done.\n", Work: in("app", commit(map[string]string{"main.go": "v1\n", ".gitea/workflows/ci.yml": "on: push\n", "docs/AGENTS.md": "x\n"}, "v1"))},
			reason: "protected path changed: .gitea/workflows/ci.yml, docs/AGENTS.md", kept: true},
		{name: "a clone reaching outside itself", canned: runner.Canned{Out: "Done.\n", Work: func(work string) error {
			work = filepath.Join(work, "app") // the checkout, under /job/work
			if err := commit(map[string]string{"main.go": "v1\n"}, "v1")(work); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(work, ".git", "objects", "info", "alternates"), []byte("/elsewhere/objects\n"), 0o644)
		}}, reason: "the clone reaches outside itself: it holds .git/objects/info/alternates"},
		{name: "a clone with a link named by a secret", canned: runner.Canned{Out: "Done.\n", Work: func(work string) error {
			work = filepath.Join(work, "app") // the checkout, under /job/work
			if err := commit(map[string]string{"main.go": "v1\n"}, "v1")(work); err != nil {
				return err
			}
			return os.Symlink("x", filepath.Join(work, ".git", "refs", secret))
		}}, reason: "the clone reaches outside itself: .git holds a link"},
		{name: "a clone with an unreadable directory", canned: runner.Canned{Out: "Done.\n", Work: func(work string) error {
			work = filepath.Join(work, "app") // the checkout, under /job/work
			if err := commit(map[string]string{"main.go": "v1\n"}, "v1")(work); err != nil {
				return err
			}
			os.Mkdir(filepath.Join(work, ".git", "closed"), 0o755)
			return os.Chmod(filepath.Join(work, ".git", "closed"), 0)
		}}, reason: "the clone reaches outside itself: a directory in .git cannot be read"},
		{name: "a protected path with a newline", canned: runner.Canned{Out: "Done.\n", Work: in("app", commit(map[string]string{"main.go": "v1\n", ".gitea/x\ncost 4242.5": "x\n"}, "v1"))},
			reason: `protected path changed: .gitea/x\ncost 4242.5`, kept: true},
		{name: "secret in a blob", canned: runner.Canned{Out: "Done.\n", Work: in("app", commit(map[string]string{"sub/key.txt": secret + "\n"}, "v1"))}, reason: "secret in output: commits", kept: true},
		{name: "secret in a protected path's name", canned: runner.Canned{Out: "Done.\n", Work: in("app", commit(map[string]string{".gitea/workflows/" + secret + ".yml": "on: push\n"}, "v1"))}, reason: "secret in output: commits", kept: true},
		{name: "secret in a commit message", canned: runner.Canned{Out: "Done.\n", Work: in("app", commit(map[string]string{"main.go": "v1\n"}, "token "+secret))}, reason: "secret in output: commits", kept: true},
		{name: "secret in a commit header", canned: runner.Canned{Out: "Done.\n", Work: in("app", commit(map[string]string{"main.go": "v1\n"}, "v1", "--author="+secret+" <a@example.net>"))}, reason: "secret in output: commits", kept: true},
		{name: "secret on a merged branch", canned: runner.Canned{Out: "Done.\n", Work: func(work string) error {
			work = filepath.Join(work, "app") // the checkout, under /job/work
			// The secret is in a commit the merge brings in, not in the head's tree.
			if _, errb, err := ops.Real().Exec(work, "git", "checkout", "-q", "-b", "side"); err != nil {
				return &execErr{[]string{"checkout"}, string(errb)}
			}
			if err := commit(map[string]string{"key.txt": secret + "\n"}, "side")(work); err != nil {
				return err
			}
			if _, errb, err := ops.Real().Exec(work, "git", "checkout", "-q", "-"); err != nil {
				return &execErr{[]string{"checkout"}, string(errb)}
			}
			if err := commit(map[string]string{"main.go": "v1\n"}, "v1")(work); err != nil {
				return err
			}
			if _, errb, err := ops.Real().Exec(work, "git", "merge", "-q", "-s", "ours", "--no-edit", "side"); err != nil {
				return &execErr{[]string{"merge"}, string(errb)}
			}
			return nil
		}}, reason: "secret in output: commits", kept: true},
		{name: "secret in a screenshot", canned: screenshot(artifacts(map[string]string{"home.png": png + secret})), reason: "secret in output: artifacts/home.png", kept: true},
		{name: "secret in the check's tail", canned: work("v1"), check: runner.Canned{Stdout: "env: " + secret + "\n"}, reason: "secret in output: check.out", kept: true},
		{name: "secret in the dependency step's tail", canned: work("v1"), deps: runner.Canned{Code: 1, Stderr: "env: " + secret + "\n"}, setup: func(a *applyWS) { a.withDeps(goDeps) },
			reason: "secret in output: deps.out", kept: true},
		{name: "push rejected", canned: work("v1"), setup: func(a *applyWS) {
			// a branch of the name the forge holds already, unrelated
			src := a.t.TempDir()
			for _, args := range [][]string{{"init", "-q", "-b", "x", src}, {"-C", src, "-c", "user.name=T", "-c", "user.email=t@example.net", "commit", "-q", "--allow-empty", "-m", "other"},
				{"-C", src, "push", "-q", a.upstream("app"), "x:refs/heads/swarm/1-1"}} {
				if _, errb, err := ops.Real().Exec("", "git", args...); err != nil {
					a.t.Fatalf("git %v: %v %s", args, err, errb)
				}
			}
		}, reason: "push rejected", kept: true},
		{name: "bad verdict: changes without a blocking finding", review: true, canned: runner.Canned{Out: "VERDICT: request-changes\n\n[non-blocking] main.go:1 style.\n"}, reason: "bad verdict"},
		{name: "bad verdict: approval with a blocking finding", review: true, canned: runner.Canned{Out: "VERDICT: approve\n\n[blocking] main.go:1 wrong.\n"}, reason: "bad verdict"},
		{name: "bad verdict: no verdict line", review: true, canned: runner.Canned{Out: "Looks fine.\n"}, reason: "bad verdict"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApplyWS(t)
			role, label := "worker", "swarm:plan-1-accepted"
			if tc.review {
				a.inReview(oneSlice)
				role, label = "adversary", "swarm:review-0-ready"
				a.runner.Script(1, "sympathetic", runner.Canned{Out: approve}) // launched beside it, and approving
			} else {
				a.planned(oneSlice)
			}
			if tc.setup != nil {
				tc.setup(a)
			}
			a.runner.Script(1, role, tc.canned)
			a.runner.Script(1, "check", tc.check)
			a.runner.Script(1, "deps", tc.deps)
			a.pass()
			k := map[string]string{"worker": "1", "adversary": "1"}[role]
			note := mark("reconciler", 1) + role + " run " + k + " failed: " + tc.reason + " (at " + label + "). " + map[string]string{"worker": "Comment on this issue to resume, or run `daisy swarm unblock 1 <comment>`.", "adversary": "Comment on its pull request to resume, or run `daisy swarm unblock 1 <comment>`."}[role]
			if strings.HasPrefix(tc.reason, "timeout after ") { // its output posted with it (section 7.10, rule 5)
				note = strings.Replace(note, "). Comment", ").\n\nIts output when it was stopped:\n\n"+strings.TrimSpace(tc.canned.Out)+"\n\nComment", 1)
			}
			if tc.kept {
				note += " Its commits are kept in the swarm's mirror as refs/swarm-runs/1-worker-1."
			}
			note += "\n\ncc @jane"
			b := a.bodies(1)
			r := a.result("1-" + role + "-1")
			progress := map[string]string{"worker": "swarm:plan-2-in-progress", "adversary": "swarm:review-1-in-progress"}[role]
			if !strings.Contains(r, "\nrelabelled "+label+" "+progress+"\n") || !strings.Contains(r, "\nrelabelled "+progress+" "+label+"\n") ||
				!strings.Contains(r, "\nflagged swarm:blocked\n") {
				t.Errorf("the in-progress stage and back:\n%s", r)
			}
			if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{label, "swarm:blocked", lifecycle.Gated}) || b[len(b)-1] != note {
				t.Fatalf("T17: %v %q\n%s", got, b, a.result("1-"+role+"-1"))
			}
			if !strings.Contains(r, "failed: "+tc.reason+"\n") || !strings.HasSuffix(r, "outcome failed\ncollected\n") {
				t.Errorf("result:\n%s", r)
			}
			mirror := a.state("git/app")
			_, _, err := ops.Real().Exec(mirror, "git", "rev-parse", "--verify", "--quiet", "refs/swarm-runs/1-worker-1")
			if tc.kept != (err == nil) || tc.kept != strings.Contains(r, "kept refs/swarm-runs/1-worker-1\n") {
				t.Errorf("kept %v, ref present %v:\n%s", tc.kept, err == nil, r)
			}
			if !tc.review {
				if ps := a.pulls(1); len(ps) != 0 {
					t.Errorf("a pull request was opened: %+v", ps)
				}
				if out, _, _ := ops.Real().Exec(a.upstream("app"), "git", "log", "--all", "--format=%B"); strings.Contains(string(out), secret) {
					t.Error("the secret was pushed")
				}
			}
			if strings.Contains(strings.Join(b, "\n"), secret) {
				t.Error("the secret was posted")
			}

			a.forge.Relabel(issue1, lifecycle.Blocked, "") // T18
			a.runner.Script(1, role, runner.Canned{Out: "BLOCKED: what now?\n"})
			a.pass()
			if _, err := os.Stat(a.state("runs/1-" + role + "-2/result")); err != nil {
				t.Errorf("T18 did not run the %s again", role)
			}
		})
	}
}

// The trailer (section 7.6): a commit the member made without its hook is
// reported on stderr and as `unstamped <sha>`, and pushed as it is.
func TestSwarmApplyReportsAnUnstampedCommit(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.planned(oneSlice)
	a.runner.Script(1, "worker", runner.Canned{Out: "Done.\n", Work: in("app", commit(map[string]string{"main.go": "v1\n"}, "Unhooked", "--no-verify"))})
	a.pass()
	ps := a.pulls(1)
	if len(ps) != 1 {
		t.Fatalf("the run did not post: %s", a.result("1-worker-1"))
	}
	sha := ps[0].HeadSHA
	if !strings.Contains(a.stderr.String(), "⚠ #1 worker run 1: commit "+sha[:7]+" has no Co-Authored-By: claude-sonnet-5-5 <noreply@anthropic.com>\n") ||
		!strings.Contains(a.result("1-worker-1"), "\nunstamped "+sha+"\n") || !strings.Contains(a.result("1-worker-1"), "\npushed "+sha+"\n") {
		t.Errorf("stderr %q\n%s", a.stderr.String(), a.result("1-worker-1"))
	}
}

// A secret read from the slot when docker run returned (a refresh during
// the run) is refused in a reviewer's out.md: nothing posted.
func TestSwarmApplySecretFromTheSlotAtReturn(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.inReview(oneSlice)
	refreshed := "refreshed-access-token-0123456789abcdefghij"
	slot := filepath.Join(a.local, "swarm", "credentials", "openai", "1")
	a.runner.Script(1, "adversary", runner.Canned{Out: "VERDICT: approve\n[checked] claim 1: main.go says v1 on this head.\n\nI saw " + refreshed + "\n", Work: func(string) error {
		return os.WriteFile(filepath.Join(slot, "auth.json"), []byte(`{"tokens":{"access_token":"`+refreshed+`"}}`), 0o600)
	}})
	a.pass()
	rs, _ := a.forge.Reviews(prRef(1))
	if len(rs) != 0 || !strings.Contains(a.result("1-adversary-1"), "failed: secret in output: out.md\n") {
		t.Errorf("reviews %+v\n%s", rs, a.result("1-adversary-1"))
	}
}

// Swarm faults (section 7.7): nothing on the forge, the role relaunched;
// two in a row write paused with the second's reason; resume clears it.
// A slot without a login is its run's fault, met at the launch that needs
// the slot, so a pass on other providers is unaffected.
func TestSwarmApplyFaults(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	slot := filepath.Join(a.local, "swarm", "credentials", "openai", "1")
	os.Remove(filepath.Join(slot, "auth.json"))
	a.inReview(oneSlice) // the architect and the worker are anthropic's
	// The sympathetic reviewer's review of the head, on the head as the
	// Fake reads it: the adversary alone runs.
	a.pulls(1)
	a.forge.Review(prRef(1), forge.Approve, mark("sympathetic", 1)+approve)
	before := a.bodies(1)
	a.pass()
	r := a.result("1-adversary-1")
	want := "fault: slot openai/1: no login; run 'CODEX_HOME=" + slot + " codex login -c cli_auth_credentials_store=file'\nrecorded\noutcome fault\ncollected\n"
	if !strings.HasSuffix(r, want) || len(a.runner.Launches()) != 3 || !reflect.DeepEqual(a.bodies(1), before) {
		t.Fatalf("slot without login:\n%s", r)
	}
	if _, err := os.Stat(a.state("paused")); err == nil {
		t.Fatal("one fault paused the swarm")
	}
	a.pass()
	paused, err := os.ReadFile(a.state("paused"))
	if err != nil || !strings.HasSuffix(string(paused), ": swarm fault: slot openai/1: no login; run 'CODEX_HOME="+slot+" codex login -c cli_auth_credentials_store=file'\n") {
		t.Fatalf("paused: %q %v", paused, err)
	}
	if !reflect.DeepEqual(a.bodies(1), before) || !reflect.DeepEqual(labels(a.issue(1)), []string{"swarm:review-0-ready"}) {
		t.Errorf("a fault reached the forge: %q", a.bodies(1))
	}
	a.pass()
	if !strings.Contains(a.stdout.String(), "Paused since ") || strings.Contains(a.stdout.String(), "launched\n") {
		t.Errorf("paused pass:\n%s", a.stdout.String())
	}
	os.WriteFile(filepath.Join(slot, "auth.json"), []byte(`{"tokens":{"access_token":"x"}}`), 0o600)
	a.resume()
	a.runner.Script(1, "adversary", runner.Canned{Out: approve})
	a.pass()
	if _, err := os.Stat(a.state("paused")); err == nil || !strings.Contains(a.stdout.String(), "#1 adversary run 3: posted review (approve)\n") {
		t.Errorf("after resume:\n%s", a.stdout.String())
	}
}

// A slot refused (section 7.10, rule 2; section 7.7) is recorded with
// what the launch had prepared: the label lines, then the run's start
// lines, then launch-failed and the fault, and collected at once.
func TestSwarmApplySlotRefusedKeepsItsStartLines(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	os.Remove(filepath.Join(a.local, "swarm", "credentials", "openai", "1", "auth.json"))
	a.inReview(oneSlice) // the adversary is openai's
	a.pulls(1)
	a.forge.Review(prRef(1), forge.Approve, mark("sympathetic", 1)+approve)
	a.pass()
	inOrder(t, a.result("1-adversary-1"), "label swarm:review-0-ready\n", "\nstart ", "\nlaunch-failed ", "\nfault: slot openai/1: no login", "\noutcome fault\ncollected\n")
}

// collectedRun writes a run another apply recorded and collected, ended
// by the end line end, in a fault when reason is not "".
func (a *applyWS) collectedRun(name, end, reason string) {
	a.t.Helper()
	lines := "label swarm:proposal-accepted\nstarted 2026-11-06T14:00:00Z\n" + end + "\n"
	outcome := "posted"
	if reason != "" {
		lines, outcome = lines+"fault: "+reason+"\n", "fault"
	}
	dir := a.state(filepath.Join("runs", name))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "result"), []byte(lines+"outcome "+outcome+"\ncollected\n"), 0o644); err != nil {
		a.t.Fatal(err)
	}
}

// The two faults in a row (section 7.7) are the two runs that ended last
// by their end lines' times, which carry the nanoseconds (an older line's
// whole second read as such, not after its fractions as text), and the
// newer was collected in a fault by this process: a fault this process
// collects that ended before two others did pauses nothing.
func TestSwarmFaultPauseOrder(t *testing.T) {
	t.Parallel()
	noLogin := func(a *applyWS) {
		os.Remove(filepath.Join(a.local, "swarm", "credentials", "openai", "1", "auth.json"))
		a.edit(func(c *declare.Config) {
			c.Personas["architect"] = declare.Persona{Provider: "openai", Model: "gpt-6.1-sol", Effort: "high"}
		})
		a.forge.CreateIssue("One", "x", []string{"swarm:proposal-accepted"}) // #1: its architect's slot has no login, a fault
	}
	t.Run("the end line's nanoseconds", func(t *testing.T) {
		a := newApplyWS(t)
		a.now = a.now.Add(250 * time.Millisecond)
		a.forge.CreateIssue("One", "x", []string{"swarm:proposal-accepted"})
		a.runner.Script(1, "architect", runner.Canned{Out: oneSlice})
		if err := a.apply(a.git(), "--once"); err != nil {
			t.Fatal(err)
		}
		if r := a.result("1-architect-1"); !strings.Contains(r, "\nexited 0 2026-11-06T15:00:00.25Z\n") {
			t.Errorf("end line:\n%s", r)
		}
	})
	t.Run("a whole second before its fractions", func(t *testing.T) {
		a := newApplyWS(t)
		a.collectedRun("8-architect-1", "exited 0 2026-11-06T14:59:59Z", "")
		a.collectedRun("9-architect-1", "launch-failed 2026-11-06T14:59:59.5Z", "clone: gone")
		noLogin(a)
		a.pass()
		if b, err := os.ReadFile(a.state("paused")); err != nil || !strings.Contains(string(b), ": swarm fault: slot openai/1: no login") {
			t.Errorf("not paused after #9's fault then #1's: %q %v", b, err)
		}
	})
	t.Run("the newer is another's", func(t *testing.T) {
		a := newApplyWS(t)
		a.collectedRun("8-architect-1", "launch-failed 2026-11-06T15:30:00Z", "clone: gone")
		a.collectedRun("9-architect-1", "launch-failed 2026-11-06T15:30:01Z", "clone: gone")
		os.WriteFile(a.state("paused"), []byte("paused 2026-11-06T15:30:01Z: swarm fault: clone: gone\n"), 0o644)
		a.resume()
		noLogin(a)
		a.pass()
		if _, err := os.Stat(a.state("paused")); err == nil || !strings.Contains(a.result("1-architect-1"), "outcome fault\n") {
			t.Errorf("paused again by #8's and #9's faults:\n%s", a.result("1-architect-1"))
		}
	})
}

// Two faults in a row within one pass pause the swarm at once: the pass
// launches nothing after them.
func TestSwarmApplyFaultsInOnePass(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.edit(func(c *declare.Config) {
		c.Personas["architect"] = declare.Persona{Provider: "openai", Model: "gpt-6.1-sol", Effort: "high"}
	})
	os.Remove(filepath.Join(a.local, "swarm", "credentials", "openai", "1", "auth.json"))
	for _, title := range []string{"One", "Two"} {
		a.forge.CreateIssue(title, "x", []string{"swarm:proposal-accepted"})
	}
	a.forge.CreateIssue("Three", "x", []string{"swarm:plan-1-accepted"})
	a.runner.Script(3, "worker", work("v1"))
	a.pass()
	if _, err := os.Stat(a.state("paused")); err != nil || len(a.runner.Launches()) != 0 {
		t.Errorf("paused %v, launched %d\n%s", err == nil, len(a.runner.Launches()), a.stdout.String())
	}
}

// The batch trigger (section 6, G0): held while no brief under resources
// is active, a brief of another status not counting, with nothing written
// and status naming the hold; with the triage gate on it waits for
// no proposed issue; off, it tops the proposed and ready issues up to
// owner.max_open_proposals; a batch that writes BLOCKED:, proposes
// nothing or fails holds the batch, and a fault does not.
func TestSwarmApplyBatchTrigger(t *testing.T) {
	t.Parallel()
	t.Run("no active brief", func(t *testing.T) {
		a := newApplyWS(t)
		os.Remove(a.state("owner-held"))
		a.write("docs/briefs/a.md", "# Drift\n\nStatus: draft\n\n## M1\n")
		a.publish("a draft brief")
		a.runner.Script(0, "owner", runner.Canned{Out: "## One\nA.\n"})
		a.pass()
		if n := len(a.runner.Launches()); n != 0 {
			t.Fatalf("the batch ran with no active brief: %d launches", n)
		}
		if _, err := os.Stat(a.state("owner-held")); err == nil {
			t.Error("the hold wrote owner-held")
		}
		if err := a.status(a.forge); err != nil || !strings.Contains(a.stdout.String(), "\nState: "+a.state("")+" — owner batch held: no brief is active\n") {
			t.Errorf("status: %v\n%s", err, a.stdout.String())
		}
		a.write("docs/briefs/a.md", "# Drift\n\nStatus: active\n\n## M1\n")
		a.publish("the brief active")
		a.pass()
		if _, err := os.Stat(a.state("runs/0-owner-1")); err != nil {
			t.Errorf("the batch did not run once a brief was active: %v", err)
		}
	})
	t.Run("pacing, triage off", func(t *testing.T) {
		a := newApplyWS(t)
		a.edit(func(c *declare.Config) {
			c.Gates.Triage = false
			c.Owner.MaxOpenProposals = 3
			c.Budget = &declare.Budget{PerDay: 10, Total: 100}
		})
		a.forge.CreateIssue("Old", "x", []string{"swarm:proposal-accepted"})
		a.runner.Others = []runner.Running{{Name: "daisy-swarm.acme.swarm-app.1.architect.9", Swarm: "acme/swarm-app#1/architect"}} // #1 stays ready
		a.release()
		a.runner.Script(0, "owner", runner.Canned{Out: "## One\nA.\n## Two\nB.\n## Three\nC.\n"})
		a.pass()
		if sys := a.file("0-owner-1", "io/system.md"); !strings.Contains(sys, "Propose up to 2 new jobs for acme/swarm-app, most important first, toward the first milestone") {
			t.Errorf("batch Task:\n%s", sys)
		}
		ready, _ := a.forge.Issues(forge.Open, "swarm:proposal-accepted")
		if len(ready) != 3 || ready[2].Title != "Two" {
			t.Errorf("ready: %+v", ready)
		}
		a.pass()
		if _, err := os.Stat(a.state("runs/0-owner-2")); err == nil {
			t.Error("the batch ran with three ready")
		}
	})
	for _, tc := range []struct {
		name, held string
		canned     runner.Canned
	}{
		{"blocked", "blocked: nothing left in the brief", runner.Canned{Out: "Met: docs/briefs/a.md\nBLOCKED: nothing left in the brief\n"}},
		{"blocked with no question", "blocked: ", runner.Canned{Out: "BLOCKED:\n"}},
		{"proposed nothing", "proposed nothing", runner.Canned{Out: "Met: docs/briefs/a.md\n"}},
		{"failed", "exit 1", runner.Canned{Out: "## x\n", Code: 1}},
		{"fault", "", runner.Canned{Code: 125}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApplyWS(t)
			a.release()
			a.runner.Script(0, "owner", tc.canned)
			a.pass()
			held, err := os.ReadFile(a.state("owner-held"))
			if tc.held == "" {
				if err == nil {
					t.Errorf("a fault held the batch: %s", held)
				}
				return
			}
			if string(held) != "held 2026-11-06T15:01:00Z: "+tc.held+"\n" {
				t.Errorf("owner-held: %q", held)
			}
			if is, _ := a.forge.Issues(forge.Open, "swarm:proposal-posted"); len(is) != 0 {
				t.Errorf("created %+v", is)
			}
			a.pass()
			if _, err := os.Stat(a.state("runs/0-owner-2")); err == nil {
				t.Error("a held batch ran")
			}
			a.resume()
			if !strings.Contains(a.stdout.String(), "Owner batch released\n") {
				t.Errorf("resume: %s", a.stdout.String())
			}
		})
	}
}

// The owner's hold releases itself (section 6, G0): a batch that writes
// BLOCKED: waiting on the open issues it names records them in
// owner-held, and the first pass at which every one is closed removes the
// hold, with a journal line, and runs the batch, no resume needed; a
// named issue already closed, or none, is not waited on.
func TestSwarmApplyBatchReleasedByItsIssues(t *testing.T) {
	t.Parallel()
	t.Run("released at the pass its issues are closed", func(t *testing.T) {
		a := newApplyWS(t)
		a.forge.CreateIssue("Library", "x", nil)
		a.forge.CreateIssue("Upload", "x", nil)
		a.forge.CreateIssue("Editor", "x", nil)
		a.forge.CloseIssue(2)
		a.release()
		reason := "blocked: waiting on #1, #2, #3: M2 needs the library and the editor"
		a.runner.Script(0, "owner", runner.Canned{Out: "BLOCKED: waiting on #1, #2, #3: M2 needs the library and the editor\n"})
		a.pass()
		if sys := a.file("0-owner-1", "io/system.md"); !strings.Contains(sys, `when what is left waits on open issues, write it "BLOCKED: waiting on #<n>, #<m>: <why>"`) {
			t.Errorf("batch Task:\n%s", sys)
		}
		held, _ := os.ReadFile(a.state("owner-held"))
		if string(held) != "held 2026-11-06T15:01:00Z: "+reason+"\n0-owner-1 waits #1 #3\n" {
			t.Fatalf("owner-held: %q\n%s", held, a.stdout.String())
		}
		if line := "owner run 1: " + reason + "; batch held until #1 #3 are closed (" + a.state("owner-held") + ")\n"; !strings.Contains(a.stdout.String(), line) {
			t.Errorf("stdout lacks %q:\n%s", line, a.stdout.String())
		}
		if err := a.status(a.forge); err != nil || !strings.Contains(a.stdout.String(), "\nState: "+a.state("")+" — owner batch held: "+reason+" (released once #1 #3 are closed)\n") {
			t.Errorf("status: %v\n%s", err, a.stdout.String())
		}
		a.forge.CloseIssue(1)
		a.pass()
		if _, err := os.Stat(a.state("runs/0-owner-2")); err == nil || !fileExists(a.state("owner-held")) {
			t.Fatalf("released with #3 open:\n%s", a.stdout.String())
		}
		a.forge.CloseIssue(3)
		a.runner.Script(0, "owner", runner.Canned{Out: "## Next\nA.\n"})
		a.pass()
		if fileExists(a.state("owner-held")) || !strings.Contains(a.stdout.String(), "Owner batch released: #1 #3 closed\n") {
			t.Fatalf("not released:\n%s", a.stdout.String())
		}
		if is, _ := a.forge.Issues(forge.Open, "swarm:proposal-posted"); len(is) != 1 || is[0].Title != "Next" {
			t.Errorf("the batch did not run once released: %+v\n%s", is, a.stdout.String())
		}
		if journal := gitIn(t, a.upstreams[swarmURL], "show", "main:journal/2026-11-06.md"); !strings.Contains(journal, " 0-release-1: owner batch released: #1 #3 closed\n") {
			t.Errorf("journal:\n%s", journal)
		}

	})
	t.Run("the maintainer's pause", func(t *testing.T) {
		a := newApplyWS(t)
		a.forge.CreateIssue("Library", "x", nil)
		a.release()
		a.runner.Script(0, "owner", runner.Canned{Out: "BLOCKED: waiting on #1: the library\n"})
		a.pass()
		if err := a.verb(SwarmPause); err != nil {
			t.Fatal(err)
		}
		a.forge.CloseIssue(1)
		a.pass()
		if !fileExists(a.state("paused")) || fileExists(a.state("runs/0-owner-2")) {
			t.Fatalf("the pause was lifted:\n%s", a.stdout.String())
		}
		a.resume()
		a.runner.Script(0, "owner", runner.Canned{Out: "## Next\nA.\n"})
		a.pass()
		if !fileExists(a.state("runs/0-owner-2")) {
			t.Errorf("the batch did not run once resumed:\n%s", a.stdout.String())
		}
	})
	for _, tc := range []struct{ name, out string }{
		{"only a closed issue", "BLOCKED: waiting on #2: the upload\n"},
		{"no such issue", "BLOCKED: waiting on #9: the upload\n"},
		{"named in passing", "BLOCKED: M2 waits on #1 and the upload\n"},
		{"proposed nothing", "Met: docs/briefs/a.md\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApplyWS(t)
			a.forge.CreateIssue("Library", "x", nil)
			a.forge.CreateIssue("Upload", "x", nil)
			a.forge.CloseIssue(2)
			a.release()
			a.runner.Script(0, "owner", runner.Canned{Out: tc.out})
			a.pass()
			held, _ := os.ReadFile(a.state("owner-held"))
			if strings.Count(string(held), "\n") != 1 {
				t.Fatalf("owner-held: %q", held)
			}
			a.forge.CloseIssue(1)
			a.pass()
			if !fileExists(a.state("owner-held")) || fileExists(a.state("runs/0-owner-2")) {
				t.Errorf("a hold with no issue to wait on was released:\n%s", a.stdout.String())
			}
		})
	}
}

// Runs another apply started (section 7.7): one with no container is
// abandoned; one whose container has outlived timeout is stopped, then
// abandoned; one within its time is left running.
func TestSwarmApplyAbandonedAndOrphans(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	for run, started := range map[string]string{"1-architect-1": "2026-11-06T14:59:00Z", "2-architect-1": "2026-11-06T14:00:00Z", "3-architect-1": "2026-11-06T14:59:00Z"} {
		os.MkdirAll(a.state("runs/"+run+"/work"), 0o755)
		os.WriteFile(a.state("runs/"+run+"/result"), []byte("label swarm:proposal-accepted\nstarted "+started+"\ncredential anthropic env CLAUDE_CODE_OAUTH_TOKEN\n"), 0o644)
	}
	a.runner.Others = []runner.Running{{Name: "daisy-swarm.acme.swarm-app.2.architect.1", Swarm: "acme/swarm-app#2/architect"}, {Name: "daisy-swarm.acme.swarm-app.3.architect.1", Swarm: "acme/swarm-app#3/architect"}}
	a.pass()
	if !reflect.DeepEqual(a.runner.Stopped, []string{"daisy-swarm.acme.swarm-app.2.architect.1"}) {
		t.Errorf("stopped %v", a.runner.Stopped)
	}
	for run, abandoned := range map[string]bool{"1-architect-1": true, "2-architect-1": true, "3-architect-1": false} {
		if got := strings.HasSuffix(a.result(run), "outcome abandoned\ncollected\n"); got != abandoned {
			t.Errorf("%s:\n%s", run, a.result(run))
		}
	}
}

// A run another apply started whose container is gone and whose member
// wrote its out.md (section 7.7, ended): collected from it as its own
// pass would have, its comment posted once and its issue moved on, not
// abandoned; the role rule launches nothing more for it.
func TestSwarmApplyCollectsARunAnotherApplyStarted(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:proposal-accepted"})
	run := a.state("runs/1-architect-1")
	os.MkdirAll(filepath.Join(run, "io"), 0o755)
	os.MkdirAll(filepath.Join(run, "work"), 0o755)
	os.WriteFile(filepath.Join(run, "io", "out.md"), []byte(archPlan), 0o644)
	os.WriteFile(filepath.Join(run, "result"), []byte("start app 0123\nlabel swarm:proposal-accepted\nstarted 2026-11-06T14:30:00Z\ncredential anthropic env CLAUDE_CODE_OAUTH_TOKEN\n"), 0o644)
	a.pass()
	a.pass()
	if r := a.result("1-architect-1"); !strings.HasSuffix(r, "\nended 2026-11-06T15:01:00Z\nposted comment\nrelabelled swarm:proposal-accepted swarm:plan-0-posted\nrecorded\noutcome posted\ncollected\n") {
		t.Errorf("result:\n%s", r)
	}
	if b := a.bodies(1); len(b) != 1 || b[0] != mark("architect", 1)+archPlan || !reflect.DeepEqual(labels(a.issue(1)), []string{"swarm:plan-0-posted", lifecycle.Gated}) || len(a.runner.Launches()) != 0 {
		t.Errorf("comments %q, labels %v, launched %d", b, labels(a.issue(1)), len(a.runner.Launches()))
	}
	if _, err := os.Stat(filepath.Join(run, "work")); err == nil {
		t.Error("work/ kept after the collection")
	}
}

// A worker run whose branch cannot be fetched from its clone (its .git
// left with no HEAD, which git reads as no repository): the first failed
// fetch is the pass's error, recorded and retried, the issue held at its
// in-progress stage; the second in a row is a failure of the work, the
// issue blocked at the run's home with the note naming git's error (the
// state directory written <state>) and the run collected. A run that
// failed or faulted already is blocked the same way, its note naming its
// own failure and then the fetch's.
func TestSwarmApplyFetchFailsTwice(t *testing.T) {
	t.Parallel()
	unreadable := func(work string) error {
		work = filepath.Join(work, "app") // the checkout, under /job/work
		if err := commit(map[string]string{"main.go": "v1\n"}, "v1")(work); err != nil {
			return err
		}
		return os.Remove(filepath.Join(work, ".git", "HEAD"))
	}
	for _, tc := range []struct {
		name   string
		canned runner.Canned
		failed string // the run's own failure, before the fetch's
		reason string // the fetch's, when not git's message
	}{
		{name: "a run that exited 0", canned: runner.Canned{Out: "Done.\n", Work: unreadable}},
		{name: "a run that faulted", canned: runner.Canned{Code: 125, Work: unreadable}},
		{name: "a run that timed out", canned: runner.Canned{Out: "half\n", TimedOut: true, Code: 137, Work: unreadable}, failed: "timeout after 45m"},
		{name: "git quoting the clone's secret", canned: runner.Canned{Out: "Done.\n", Work: func(work string) error {
			work = filepath.Join(work, "app") // the checkout, under /job/work
			if err := commit(map[string]string{"main.go": "v1\n"}, "v1")(work); err != nil {
				return err
			}
			f, err := os.OpenFile(filepath.Join(work, ".git", "packed-refs"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = f.WriteString("oauth-token-0123456789abcdef0123456789 x\n") // git's message quotes the line
			return err
		}}, reason: "git's message withheld: it holds a secret the member was given"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApplyWS(t)
			a.planned(oneSlice)
			a.runner.Script(1, "worker", tc.canned)
			a.tick()
			if err := a.apply(a.git(), "--once"); err == nil || !strings.Contains(err.Error(), "fatal: ") {
				t.Fatalf("the first failed fetch: %v\n%s", err, a.stdout.String())
			}
			r := a.result("1-worker-1")
			if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:plan-2-in-progress"}) || strings.Count(r, "\nfetch failed: ") != 1 || strings.Contains(r, "collected") {
				t.Fatalf("after the first: %v\n%s", got, r)
			}
			a.pass()
			r = a.result("1-worker-1")
			reasons := strings.Split(r, "\nfetch failed: ")
			if len(reasons) != 3 || !strings.HasSuffix(r, "outcome failed\ncollected\n") {
				t.Fatalf("after the second:\n%s", r)
			}
			reason, _, _ := strings.Cut(reasons[2], "\n")
			if tc.reason != "" && reason != tc.reason || tc.reason == "" && !strings.HasPrefix(reason, "git fetch --quiet --no-tags <state>/runs/1-worker-1/work/app ") || strings.Contains(reason, a.state("")) || strings.Contains(r, "oauth-token") {
				t.Errorf("the reason: %q", reason)
			}
			note := mark("reconciler", 1) + "worker run 1 failed: fetch: " + reason + " (at swarm:plan-1-accepted). Comment on this issue to resume, or run `daisy swarm unblock 1 <comment>`."
			if tc.failed != "" {
				note = mark("reconciler", 1) + "worker run 1 failed: " + tc.failed + " (at swarm:plan-1-accepted).\n\nIts output when it was stopped:\n\nhalf\n\nComment on this issue to resume, or run `daisy swarm unblock 1 <comment>`. Its commits could not be fetched from its clone: " + reason + "."
			}
			note += "\n\ncc @jane"
			b := a.bodies(1)
			if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:plan-1-accepted", "swarm:blocked", lifecycle.Gated}) || b[len(b)-1] != note {
				t.Fatalf("T17: %v\n%q\nwant %q\n%s", got, b[len(b)-1], note, r)
			}
			if _, err := os.Stat(a.state("runs/1-worker-1/work")); err == nil {
				t.Error("the clone was not removed")
			}
			a.pass() // collected: nothing fetched again, nothing launched
			if a.result("1-worker-1") != r || len(a.bodies(1)) != len(b) {
				t.Errorf("collected again:\n%s", a.result("1-worker-1"))
			}
		})
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// threeClaims is a plan of one slice whose Test Plan holds three claims,
// one with a Probe: line under it, and a numbered line in a fenced block,
// which is none.
const threeClaims = "## Steps\n\n1. app: change main.go.\n\n## Test Plan\n\n1. main.go says v1.\n   Probe: main.go says v0.\n2. main.go ends in a newline.\n3. the check passes.\n\n```text\n4. not a claim\n```\n\n## Decisions\n\n5. not a claim either.\n"

// Decision 172's second claim (section 7.5): an approval that lacks the
// `[checked]` line of a claim of the plan's Test Plan is a bad verdict,
// the run failed and the issue blocked as any bad verdict (7.7), its reason
// naming the claims missing; no review is posted.
func TestSwarmApprovalWithoutCheckedLinesFails(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, out, missing string }{
		{"the verdict line alone", "VERDICT: approve\n", "1, 2, 3"},
		{"a claim left out", "VERDICT: approve\n[checked] claim 1: main_test.go fails on v0.\n[checked] Claim 3: the check's result, passing.\n[non-blocking] main.go:1 terse.\n", "2"},
		{"a line in the prose, not at a line's start", "VERDICT: approve\n[checked] claim 1: ran it.\n[checked] claim 3: ran it.\nAll fine; [checked] claim 2: ran it.\n", "2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApplyWS(t)
			a.inReview(threeClaims)
			a.runner.Script(1, "adversary", runner.Canned{Out: tc.out})
			a.pass()
			reason := "bad verdict: no [checked] line for claim " + tc.missing
			r := a.result("1-adversary-1")
			if !strings.Contains(r, "\nfailed: "+reason+"\n") || !strings.HasSuffix(r, "outcome failed\ncollected\n") {
				t.Errorf("result:\n%s", r)
			}
			note := mark("reconciler", 1) + "adversary run 1 failed: " + reason + " (at swarm:review-0-ready). Comment on its pull request to resume, or run `daisy swarm unblock 1 <comment>`.\n\ncc @jane"
			b := a.bodies(1)
			if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:review-0-ready", "swarm:blocked", lifecycle.Gated}) || b[len(b)-1] != note {
				t.Errorf("T17: %v %q", got, b[len(b)-1])
			}
			if rs, _ := a.forge.Reviews(forge.Ref{Repo: "app", N: 1}); len(rs) != 0 {
				t.Errorf("a review was posted: %+v", rs)
			}
		})
	}
}

// Decision 172's second claim: an approval holding the `[checked]` line
// of every claim of the Test Plan, the fenced numbered line and the
// later section's none, is collected as before and posted, and the pair's
// two such approvals take the issue to review-2-approved. It guards kept
// behaviour: its probe is a check that asks for a line no claim has.
func TestSwarmApprovalWithCheckedLinesCounts(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.inReview(threeClaims)
	checked := "VERDICT: approve\n[checked] claim 1: main_test.go fails with main.go at v0.\n[checked] claim 2: read main.go's last byte.\n[checked] claim 3: the check's result passes.\n"
	a.runner.Script(1, "adversary", runner.Canned{Out: checked})
	a.runner.Script(1, "sympathetic", runner.Canned{Out: checked + "[non-blocking] main.go:1 terse.\n"})
	a.pass() // the adversary
	a.pass() // the sympathetic reviewer: T9
	rs, _ := a.forge.Reviews(forge.Ref{Repo: "app", N: 1})
	if len(rs) != 2 || !strings.Contains(rs[0].Body, "\n\n"+checked) || !strings.Contains(rs[1].Body, "\n\n"+checked) {
		t.Errorf("reviews: %+v", rs)
	}
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:review-2-approved", lifecycle.Gated}) {
		t.Errorf("labels %v\n%s", got, a.result("1-adversary-1"))
	}
}

// Decision 172's third claim, the maintainer's ruling A2 (section 7.5):
// a review whose `[blocking]` line names no kind of the blocking
// sentence's list (its first word after the marker, case and a trailing
// colon aside) is a bad verdict, its reason quoting the line, the run
// failed and the issue blocked, no review posted; `unclosed` is of the
// list from round 2 only. A review whose lines each name a kind of the
// list is collected as before, `unclosed` among them in round 2.
func TestSwarmBlockingLineWithoutAKindFails(t *testing.T) {
	t.Parallel()
	kinds := "[blocking] claim main.go:1: says v1; reproduced by cat main.go\n[blocking] Defect: main.go:2 panics; reproduced by go run .\n"
	for _, tc := range []struct{ name, line string }{
		{"a kind of its own", "[blocking] authored-address hostname validation main.go:42: a bare address passes; reproduced by go test ./..."},
		{"no kind", "[blocking] main.go:1 says v1; the plan wants v2."},
		{"unclosed in round 1", "[blocking] unclosed main.go:1: still v1; reproduced by cat main.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newApplyWS(t)
			a.inReview(oneSlice)
			a.runner.Script(1, "adversary", runner.Canned{Out: "VERDICT: request-changes\n" + kinds + tc.line + "\n"})
			a.pass()
			reason := "bad verdict: a [blocking] line names no kind of the Task's list: " + tc.line
			r := a.result("1-adversary-1")
			if !strings.Contains(r, "\nfailed: "+reason+"\n") || !strings.HasSuffix(r, "outcome failed\ncollected\n") {
				t.Errorf("result:\n%s", r)
			}
			note := mark("reconciler", 1) + "adversary run 1 failed: " + reason + " (at swarm:review-0-ready). Comment on its pull request to resume, or run `daisy swarm unblock 1 <comment>`.\n\ncc @jane"
			b := a.bodies(1)
			if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:review-0-ready", "swarm:blocked", lifecycle.Gated}) || b[len(b)-1] != note {
				t.Errorf("T17: %v %q", got, b[len(b)-1])
			}
			if rs, _ := a.forge.Reviews(forge.Ref{Repo: "app", N: 1}); len(rs) != 0 {
				t.Errorf("a review was posted: %+v", rs)
			}
		})
	}
	t.Run("kinds of the list", func(t *testing.T) {
		a := newApplyWS(t)
		a.inReview(oneSlice)
		one := "VERDICT: request-changes\n" + kinds + "[blocking] TEST main_test.go:1 is missing; reproduced by go test ./...\n[blocking] introduced: main.go:3 no longer builds; reproduced by go build\n"
		two := "VERDICT: request-changes\n[blocking] unclosed main.go:1: still v1; reproduced by cat main.go\n"
		a.runner.Script(1, "adversary", runner.Canned{Out: one}, runner.Canned{Out: two})
		a.pass() // round 1: the adversary requests changes
		a.runner.Script(1, "worker", work("v2"))
		a.pass() // the worker's revision
		a.pass() // round 2: the adversary
		for _, run := range []string{"1-adversary-1", "1-adversary-2"} {
			if r := a.result(run); strings.Contains(r, "failed") || !strings.Contains(r, "\nposted review\n") {
				t.Errorf("%s:\n%s", run, r)
			}
		}
		if r := a.result("1-adversary-2"); !strings.Contains(r, "\nround 2\n") {
			t.Errorf("the second review is not of round 2:\n%s", r)
		}
	})
}

// A batch whose proposals all fail only the title rule (a `## ` line's
// title over 200 characters, section 7.5) fails with the reason naming
// it and the title's first words, not "proposed nothing": the batch held
// as for any failure, nothing created and nothing run again.
func TestOwnerBatchTitleTooLong(t *testing.T) {
	t.Parallel()
	a := newApplyWS(t)
	a.release()
	long := "Make the grid render each cell's caption with its escaped apostrophe " + strings.Repeat("and every other quoted character ", 5)
	if n := len(strings.TrimSpace(long)); n <= 200 {
		t.Fatalf("the title is %d characters", n)
	}
	a.runner.Script(0, "owner", runner.Canned{Out: "## " + long + "\nBrief: docs/briefs/a.md — M1 The drift\nClass: routine\n\n## " + long + "again\nB.\n"})
	a.pass()
	reason := "title over 200 characters: Make the grid render each cell's caption with…"
	if held, _ := os.ReadFile(a.state("owner-held")); string(held) != "held 2026-11-06T15:01:00Z: "+reason+"\n" {
		t.Errorf("owner-held: %q", held)
	}
	if r := a.result("0-owner-1"); !strings.Contains(r, "failed: "+reason+"\n") || !strings.HasSuffix(r, "outcome failed\ncollected\n") {
		t.Errorf("owner run 1:\n%s", r)
	}
	if !strings.Contains(a.stdout.String(), "owner run 1: "+reason+"; batch held ("+a.state("owner-held")+")\n") {
		t.Errorf("stdout:\n%s", a.stdout.String())
	}
	if is, _ := a.forge.Issues(forge.Open, "swarm:proposal-posted"); len(is) != 0 {
		t.Errorf("created %+v", is)
	}
}
