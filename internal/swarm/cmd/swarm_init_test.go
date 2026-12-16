package cmd

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"daisy/internal/ops"
	"daisy/internal/swarm/declare"
	"daisy/internal/swarm/forge"
	"daisy/internal/swarm/lifecycle"
	"daisy/internal/swarm/runner"
)

// The claim (section 11, init; docs/swarm-changelog.md, The build's
// seams, revision 6's `init` row): `init
// --defaults` in a folder holding the products' clones and no swarm
// repository's clone creates acme/swarm-app with the maintainer's
// token, private, gives the swarm's account write access, clones it
// beside the products', seeds the tree, commits it as the maintainer and
// pushes it, writes <state>/env 0600, makes the mirrors (the swarm
// repository's holding the push) and the labels with the swarm's token,
// each write's line naming its token; a second run, from the clone,
// writes nothing; then `apply --once` runs a pass that reads what init
// pushed. A variable unset at init is written commented out, so the
// environment supplies it at apply.
func TestSwarmInitCreatesTheSwarmRepository(t *testing.T) {
	t.Parallel()
	s := newSwarmWS(t)
	if _, err := os.Stat(s.ws); err == nil {
		t.Fatal("a clone before init")
	}
	if err := s.run("--defaults", "--co-author", "Claude <noreply@example.net>"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	up := s.upstreams[swarmURL]
	env := filepath.Join(s.local, "swarm", "forge.example.net", "acme", "swarm-app", "env")
	seeded := []string{"repos/app.md", "repos/lib.md", "README.md", "briefs/README.md", "notes/README.md", "docs/README.md", ".gitignore"}
	want := "✓ Maintainer jane: acme/swarm-app created\n✓ Maintainer jane: swarm-bot may write to acme/swarm-app\n✓ Cloned acme/swarm-app into " + s.ws +
		"\n✓ Token $GITEA_TOKEN reads acme/swarm-app as swarm-bot\n✓ Wrote swarm.json\n"
	for _, r := range declare.Roles {
		want += "✓ Wrote prompts/" + string(r) + ".md\n"
	}
	for _, f := range seeded {
		want += "✓ Wrote " + f + "\n"
	}
	want += "✓ Committed and pushed " + gitIn(t, up, "rev-parse", "--short=7", "main") + " to acme/swarm-app's main as Jane <jane@example.net>\n✓ Wrote " + env +
		" (mode 0600)\n  No Daisy workspace here: " + filepath.Join(filepath.Dir(env), "home") + " not written; the journal alone records each run\n✓ Mirrors: swarm-app, app, lib fetched\n✓ Token $GITEA_TOKEN: labels 18 present (18 created, 0 renamed)\n" +
		s.units()
	if s.stdout.String() != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", s.stdout.String(), want)
	}
	if !strings.Contains(s.stderr.String(), "⚠ "+env+": $CLAUDE_CODE_OAUTH_TOKEN is not set; its line is commented out: fill it in, or set $CLAUDE_CODE_OAUTH_TOKEN in apply's environment\n") {
		t.Errorf("stderr:\n%s", s.stderr.String())
	}

	// The forge: created by jane, private, swarm-bot a writer by jane's
	// token; the labels made under the swarm's.
	if h, ok := s.forge.Held(); !ok || !reflect.DeepEqual(h, forge.HeldRepository{Private: true, CreatedBy: "jane", Collaborators: map[string]string{"swarm-bot": "write by jane"}}) {
		t.Errorf("the forge holds %+v %v", h, ok)
	}
	if s.opened[4] != "tok-123" || len(s.forge.Labels()) != 18 {
		t.Errorf("labels %q under %q", s.forge.Labels(), s.opened)
	}
	// The clone and the push: one commit by the clone's identity, of
	// exactly the files init wrote, nothing left over.
	if got := gitIn(t, s.ws, "config", "remote.origin.url"); got != swarmURL {
		t.Errorf("the clone's origin: %s", got)
	}
	if got := gitIn(t, up, "log", "--format=%an <%ae> %s|%(trailers:key=Co-Authored-By,valueonly)", "main"); got != "Jane <jane@example.net> swarm: written by init|Claude <noreply@example.net>" {
		t.Errorf("pushed: %s", got)
	}
	files := "swarm.json"
	for _, r := range declare.Roles {
		files += "\nprompts/" + string(r) + ".md"
	}
	files += "\n" + strings.Join(seeded, "\n")
	if got := gitIn(t, up, "ls-tree", "-r", "--name-only", "main"); sortedLines(got) != sortedLines(files) {
		t.Errorf("the pushed tree:\n%s", got)
	}
	if got := gitIn(t, s.ws, "status", "--porcelain"); got != "" || s.read(".gitignore") != ".env.sh\n" {
		t.Errorf("the clone: %q, .gitignore %q", got, s.read(".gitignore"))
	}
	if c, _, err := declare.Load(ops.Real().FS(), s.ws); err != nil || !reflect.DeepEqual(c.Resources, declare.Paths("briefs/", "docs/")) || !reflect.DeepEqual(c.Trusted, []string{"swarm-bot"}) {
		t.Errorf("swarm.json: %v %+v", err, c)
	}
	// <state>/env: mode 0600, the configuration's variables and the
	// maintainer's, from the environment; the unset one commented out.
	if fi, err := os.Stat(env); err != nil || fi.Mode().Perm() != 0o600 ||
		readAbs(env) != "export GITEA_TOKEN='tok-123'\n# CLAUDE_CODE_OAUTH_TOKEN=\nexport DAISY_MAINTAINER_TOKEN='jane-456'\n" {
		t.Errorf("<state>/env: %v %q", err, readAbs(env))
	}
	// The swarm repository's mirror holds the push.
	if got := gitIn(t, filepath.Join(filepath.Dir(env), "git", "swarm-app"), "rev-parse", "HEAD"); got != gitIn(t, up, "rev-parse", "main") {
		t.Errorf("the mirror at %s", got)
	}

	// A second run, from the clone: the repository adopted, nothing
	// written, committed or created.
	s.cwd = s.ws
	if err := s.run("--defaults"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	out := s.stdout.String()
	if !strings.HasPrefix(out, "  Maintainer jane: acme/swarm-app exists\n✓ Maintainer jane: swarm-bot may write to acme/swarm-app\n✓ Token $GITEA_TOKEN reads acme/swarm-app as swarm-bot\n  Unchanged swarm.json\n") ||
		strings.Contains(out, "✓ Wrote") || !strings.Contains(out, "\n  Nothing to commit\n  Kept "+env+" (exists)\n") || !strings.Contains(out, "(0 created, 0 renamed)") ||
		gitIn(t, up, "rev-list", "--count", "main") != "1" {
		t.Errorf("second run:\n%s", out)
	}

	// apply --once on what init left, <state>/env untouched and the
	// architect's token set in apply's environment (a unit's
	// Environment=): the commented line shadows nothing, and the
	// architect, given the environment's value, reads the pushed commit.
	a := &applyWS{statusWS: &statusWS{swarmWS: s}, runner: &runner.Fake{}, now: fixedClock().Now()}
	a.vars["CLAUDE_CODE_OAUTH_TOKEN"] = "oauth-token-0123456789abcdef0123456789"
	os.WriteFile(a.state("owner-held"), []byte("held 2026-11-06T14:00:00Z: test\n"), 0o644)
	a.cloned()
	if err := a.status(a.forge); err != nil || a.stderr.Len() != 0 {
		t.Errorf("status: %v\n%s", err, a.stderr.String())
	}
	a.forge.CreateIssue("Drift check", "Check the drift.", []string{"swarm:proposal-accepted"})
	a.runner.Script(1, "architect", runner.Canned{Out: archPlan, Stdout: claudeResult})
	pushed := gitIn(t, up, "rev-parse", "main")
	a.pass()
	if got := labels(a.issue(1)); !reflect.DeepEqual(got, []string{"swarm:plan-0-posted", lifecycle.Gated}) ||
		!strings.Contains(a.result("1-architect-1"), "\nresource swarm-app "+pushed+"\n") {
		t.Errorf("the pass: %v\n%s\n%s", got, a.result("1-architect-1"), a.stderr.String())
	}
	if len(a.runner.Launched) != 1 || a.runner.Launched[0].EnvValue != "oauth-token-0123456789abcdef0123456789" {
		t.Errorf("the architect's credential: %+v", a.runner.Launched)
	}
}

// A variable of blanks alone at init is unset, as an empty one is: its
// line in <state>/env is commented out, so it shadows nothing apply's
// environment supplies (section 11, init).
func TestSwarmInitEnvTakesBlanksAsUnset(t *testing.T) {
	t.Parallel()
	s := newSwarmWS(t)
	s.vars["CLAUDE_CODE_OAUTH_TOKEN"] = " \t "
	if err := s.run("--defaults"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	env := filepath.Join(s.local, "swarm", "forge.example.net", "acme", "swarm-app", "env")
	if got := readAbs(env); got != "export GITEA_TOKEN='tok-123'\n# CLAUDE_CODE_OAUTH_TOKEN=\nexport DAISY_MAINTAINER_TOKEN='jane-456'\n" ||
		!strings.Contains(s.stderr.String(), "⚠ "+env+": $CLAUDE_CODE_OAUTH_TOKEN is not set; its line is commented out") {
		t.Errorf("<state>/env %q\n%s", got, s.stderr.String())
	}
}

// sortedLines is text's lines in order, to compare two listings.
func sortedLines(text string) string {
	lines := strings.Split(text, "\n")
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

// readAbs is the file at p, "" when it cannot be read.
func readAbs(p string) string {
	b, _ := os.ReadFile(p)
	return string(b)
}

// init adopts a swarm repository the forge holds (section 11, init): its
// clone made from it, a file the maintainer pushed kept, the rest
// committed on top; and a clone of it already in the folder, holding no
// swarm.json, taken as it is.
func TestSwarmInitAdoptsTheSwarmRepository(t *testing.T) {
	t.Parallel()
	s := newSwarmWS(t)
	s.forge.AddRepository()
	up := s.upstreams[swarmURL]
	pushFiles(t, up, map[string]string{"README.md": "# Ours\n"})
	if err := s.run("--defaults"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	out := s.stdout.String()
	if !strings.HasPrefix(out, "  Maintainer jane: acme/swarm-app exists\n✓ Maintainer jane: swarm-bot may write to acme/swarm-app\n✓ Cloned acme/swarm-app into "+s.ws+"\n") ||
		!strings.Contains(out, "\n  Kept README.md (exists)\n") || s.read("README.md") != "# Ours\n" || gitIn(t, up, "rev-list", "--count", "main") != "2" {
		t.Errorf("adopted:\n%s", out)
	}
	if h, _ := s.forge.Held(); h.CreatedBy != "" || h.Collaborators["swarm-bot"] != "write by jane" {
		t.Errorf("the forge holds %+v", h)
	}

	// A clone of it already in the folder, without swarm.json: no clone
	// made, its files committed.
	s = newSwarmWS(t)
	s.forge.AddRepository()
	git(t, "", "clone", "-q", s.upstreams[swarmURL], s.ws)
	git(t, s.ws, "remote", "set-url", "origin", swarmURL)
	if err := s.run("--defaults"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	if out := s.stdout.String(); strings.Contains(out, "Cloned") || !strings.Contains(out, "✓ Committed and pushed ") {
		t.Errorf("an existing clone:\n%s", out)
	}
}

// Each refusal of init in revision 6 (section 11, init, its exit codes),
// each before the write it guards: nothing created or cloned before the
// tokens are checked; nothing after the refused write.
func TestSwarmInitRefusesInAFolder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		set     func(s *swarmWS)
		want    string
		created bool // the forge holds the repository after
		cloned  bool // the clone is made
	}{
		{"the maintainer's token unset", func(s *swarmWS) { delete(s.vars, "DAISY_MAINTAINER_TOKEN") },
			"Error: swarm: $DAISY_MAINTAINER_TOKEN is not set (in <state>/env or the environment)", false, false},
		{"the maintainer's token the swarm's", func(s *swarmWS) { s.vars["DAISY_MAINTAINER_TOKEN"] = "tok-123" },
			"Error: swarm: $DAISY_MAINTAINER_TOKEN holds the swarm's token ($GITEA_TOKEN); the maintainer's writes act with your own (docs/swarm.md section 8)", false, false},
		{"the maintainer's token the swarm's account", func(s *swarmWS) { s.maintainer = forge.Account{Login: "Swarm-Bot"} },
			"Error: swarm: $DAISY_MAINTAINER_TOKEN is Swarm-Bot's token, the swarm's account ($GITEA_TOKEN's); the maintainer's writes act with your own (docs/swarm.md section 8)", false, false},
		{"the read refused", func(s *swarmWS) { s.repoReadFails = true },
			"Error: swarm: $DAISY_MAINTAINER_TOKEN cannot read acme/swarm-app: forge: GET /repos/acme/swarm-app: 403 forbidden", false, false},
		{"the creation refused", func(s *swarmWS) { s.forge.RefuseRepository() },
			"Error: swarm: $DAISY_MAINTAINER_TOKEN cannot create acme/swarm-app: forge: POST /orgs/acme/repos: 403 forbidden", false, false},
		{"the access refused", func(s *swarmWS) { s.forge.AddRepository(); s.forge.RefuseRepository() },
			"Error: swarm: $DAISY_MAINTAINER_TOKEN cannot give swarm-bot write access to acme/swarm-app: forge: PUT /repos/acme/swarm-app/collaborators/swarm-bot: 403 forbidden", true, false},
		{"<dir>/<repo> not a clone of it", func(s *swarmWS) { os.MkdirAll(filepath.Join(s.ws, "notes"), 0o755) },
			"Error: swarm: <ws> exists and is not a clone of acme/swarm-app", false, false},
		{"<dir>/<repo> a clone holding swarm.json", func(s *swarmWS) {
			git(t, "", "clone", "-q", s.upstreams[swarmURL], s.ws)
			git(t, s.ws, "remote", "set-url", "origin", swarmURL)
			os.WriteFile(filepath.Join(s.ws, "swarm.json"), []byte("{}\n"), 0o644)
		}, "Error: swarm: <ws> is the swarm's clone; run 'daisy swarm init' in it, where its swarm.json gives the answers", false, false},
		{"the push refused", func(s *swarmWS) {
			hook := filepath.Join(s.upstreams[swarmURL], "hooks", "pre-receive")
			os.WriteFile(hook, []byte("#!/bin/sh\necho refused >&2\nexit 1\n"), 0o755)
		}, "Error: swarm: push <ws>: git push: remote: refused        \nTo git@forge.example.net:acme/swarm-app.git\n ! [remote rejected] HEAD -> main (pre-receive hook declined)\nerror: failed to push some refs to 'git@forge.example.net:acme/swarm-app.git'; the commit stays in the clone: pull, then push it", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSwarmWS(t)
			tc.set(s)
			err := s.run("--defaults")
			state := filepath.Join(s.local, "swarm", "forge.example.net", "acme", "swarm-app")
			if got := strings.NewReplacer(s.ws, "<ws>", state, "<state>", s.upstreams[swarmURL], swarmURL).Replace(errText(err)); got != tc.want {
				t.Errorf("got  %s\nwant %s", got, tc.want)
			}
			_, created := s.forge.Held()
			_, cerr := os.Stat(filepath.Join(s.ws, ".git"))
			if created != tc.created || (cerr == nil) != (tc.cloned || strings.Contains(tc.name, "clone holding")) {
				t.Errorf("created %v, cloned %v", created, cerr == nil)
			}
			if _, err := os.Stat(filepath.Join(state, "env")); err == nil || len(s.forge.Labels()) != 0 {
				t.Errorf("<state>/env written or labels made: %q", s.forge.Labels())
			}
			if tc.cloned && gitIn(t, s.ws, "log", "--format=%s", "-1") != "swarm: written by init" {
				t.Error("the commit is not in the clone")
			}
		})
	}
}

// A re-run takes up where a failed commit stopped (section 11, init):
// the files the first run wrote and could not commit, kept by the second,
// are committed and pushed by it, and nothing else of the clone.
func TestSwarmInitCommitsWhatAFailedRunLeft(t *testing.T) {
	t.Parallel()
	s := newSwarmWS(t)
	s.forge.AddRepository()
	git(t, "", "clone", "-q", s.upstreams[swarmURL], s.ws)
	git(t, s.ws, "remote", "set-url", "origin", swarmURL)
	hook := filepath.Join(s.ws, ".git", "hooks", "pre-commit")
	os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755)
	if err := s.run("--defaults"); !strings.HasPrefix(errText(err), "Error: swarm: commit in "+s.ws+": git commit: ") {
		t.Fatalf("the failed commit: %v", err)
	}
	os.Remove(hook)
	s.write("mine.txt", "not init's\n")
	s.cwd = s.ws
	if err := s.run("--defaults"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	up := s.upstreams[swarmURL]
	if out := s.stdout.String(); strings.Contains(out, "✓ Wrote swarm.json") || !strings.Contains(out, "✓ Committed and pushed ") ||
		len(strings.Split(gitIn(t, up, "ls-tree", "-r", "--name-only", "main"), "\n")) != 13 || gitIn(t, s.ws, "status", "--porcelain") != "?? mine.txt" {
		t.Errorf("the re-run:\n%s\n%s", out, gitIn(t, up, "ls-tree", "-r", "--name-only", "main"))
	}
}

// The claim (section 11, init's question 3): with the products' SSH
// origins, which carry neither scheme nor port, `init --defaults` opens
// the forge at `--api`'s address, else at $GITEA_API_URL's, else at the
// guess https://<host>/api/v1; swarm.json records it, and <state> is
// under its host and port. Once swarm.json exists its forge.api is the
// default: the variable does not move it, the flag does.
func TestSwarmInitForgeAPI(t *testing.T) {
	t.Parallel()
	const port, other = "http://forge.example.net:3000/api/v1", "http://forge.example.net:3001/api/v1"
	for _, tc := range []struct {
		name  string
		flags []string
		vars  map[string]string
		want  string
	}{
		{"the flag", []string{"--defaults", "--api", port}, nil, port},
		{"the variable", []string{"--defaults"}, map[string]string{"GITEA_API_URL": port}, port},
		{"the flag over the variable", []string{"--api", port, "--defaults"}, map[string]string{"GITEA_API_URL": other}, port},
		{"the guess", []string{"--defaults"}, nil, "https://forge.example.net/api/v1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSwarmWS(t)
			maps.Copy(s.vars, tc.vars)
			if err := s.run(tc.flags...); err != nil {
				t.Fatalf("%v\n%s", err, s.stderr.String())
			}
			host := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(tc.want, "http://"), "https://"), "/api/v1")
			if s.opened[1] != tc.want || !strings.Contains(s.read("swarm.json"), `"api": "`+tc.want+`"`) ||
				!strings.Contains(s.stdout.String(), "✓ Wrote "+filepath.Join(s.local, "swarm", host, "acme", "swarm-app", "env")+" (mode 0600)\n") {
				t.Errorf("opened %q\n%s\n%s", s.opened, s.read("swarm.json"), s.stdout.String())
			}
		})
	}

	// With swarm.json: its forge.api over the variable; the flag over it.
	s := newSwarmWS(t)
	s.vars["GITEA_API_URL"] = port
	if err := s.run("--defaults"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	s.cloned()
	s.vars["GITEA_API_URL"] = other
	if err := s.run("--defaults"); err != nil || s.opened[1] != port || !strings.Contains(s.stdout.String(), "\n  Unchanged swarm.json\n") {
		t.Errorf("the file's: %v %q\n%s", err, s.opened, s.stdout.String())
	}
	if err := s.run("--defaults", "--api", other); err != nil || s.opened[1] != other || !strings.Contains(s.stdout.String(), "\n✓ Wrote swarm.json\n") ||
		!strings.Contains(s.read("swarm.json"), `"api": "`+other+`"`) {
		t.Errorf("the flag's: %v %q\n%s\n%s", err, s.opened, s.stdout.String(), s.stderr.String())
	}
}

// `init` on a swarm.json still holding co_author, on a persona, a
// fallback entry and a by_label entry, drops it, keeping the rest, and
// writes and commits the file every verb reads again; it asks no
// co-author question (section 3, personas.<role>; section 11, init).
func TestSwarmInitDropsCoAuthor(t *testing.T) {
	t.Parallel()
	s := newSwarmWS(t)
	if err := s.run("--defaults"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	s.cwd = s.ws
	c, _, err := declare.Load(ops.Real().FS(), s.ws)
	if err != nil {
		t.Fatal(err)
	}
	c.MaxMembers = 4
	arch := c.Personas["architect"]
	arch.Fallback = []declare.Entry{{Provider: "anthropic", Model: "claude-opus-5-5", Effort: "high"}}
	arch.ByLabel = []declare.ByLabel{{Label: "hard", Provider: "openai", Model: "gpt-6.1-sol", Effort: "high"}}
	c.Personas["architect"] = arch
	kept := string(declare.Format(c))
	old := kept
	for _, r := range []struct{ from, to string }{
		{`"model": "claude-opus-5-5",   "effort": "high"}`, `"model": "claude-opus-5-5",   "effort": "high", "co_author": "claude-opus-5-5 <noreply@anthropic.com>"}`},
		{`"effort": "high"}], "by_label"`, `"effort": "high", "co_author": "Someone <someone@example.net>"}], "by_label"`},
		{`"model": "gpt-6.1-sol", "effort": "high"}]}`, `"model": "gpt-6.1-sol", "effort": "high", "co_author": ""}]}`},
	} {
		if old = strings.Replace(old, r.from, r.to, 1); !strings.Contains(old, r.to) {
			t.Fatalf("%q not in swarm.json:\n%s", r.from, kept)
		}
	}
	s.write("swarm.json", old)
	if _, _, err := declare.Load(ops.Real().FS(), s.ws); !strings.Contains(errText(err), ".co_author: no longer declared") {
		t.Fatalf("the old file read: %v", err)
	}
	if err := s.run("--defaults"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	if s.read("swarm.json") != kept || !strings.Contains(s.stdout.String(), "\n✓ Dropped co_author from 3 entries: the co-author trailer is now the model's\n✓ Wrote swarm.json\n") || strings.Contains(s.stderr.String(), "co-author") {
		t.Errorf("swarm.json:\n%s\nstdout:\n%s\nstderr:\n%s", s.read("swarm.json"), s.stdout.String(), s.stderr.String())
	}
	if got := gitIn(t, s.upstreams[swarmURL], "show", "main:swarm.json"); got+"\n" != kept {
		t.Errorf("pushed:\n%s", got)
	}
}

// A cancelled `init` (EOF at a question) on a file still holding co_author
// writes nothing and says nothing of dropping it; a file holding it once
// says "1 entry".
func TestSwarmInitDropLineOnlyWhenWritten(t *testing.T) {
	t.Parallel()
	s := newSwarmWS(t)
	if err := s.run("--defaults"); err != nil {
		t.Fatalf("%v\n%s", err, s.stderr.String())
	}
	s.cwd = s.ws
	old := s.read("swarm.json")
	one := strings.Replace(old, `"effort": "high"}`, `"effort": "high", "co_author": "x <y@z>"}`, 1)
	if one == old {
		t.Fatalf("no persona to hold co_author:\n%s", old)
	}
	s.write("swarm.json", one)
	s.stdout.Reset()
	if err := s.run(); err != nil || strings.Contains(s.stdout.String(), "Dropped") || s.read("swarm.json") != one {
		t.Errorf("cancelled: %v\n%s\n%s", err, s.stdout.String(), s.stderr.String())
	}
	s.stdout.Reset()
	if err := s.run("--defaults"); err != nil || !strings.Contains(s.stdout.String(), "\n✓ Dropped co_author from 1 entry: the co-author trailer is now the model's\n✓ Wrote swarm.json\n") {
		t.Errorf("1 entry: %v\n%s\n%s", err, s.stdout.String(), s.stderr.String())
	}
}
