package declare

import (
	"reflect"
	"testing"
)

// gridappServices is the request's file (F29), in flow style, with the
// variables its tests read.
const gridappServices = `# The services gridapp's contract tests run against (ADR 0015).
services:
  mongo: { image: "mongo:7", tmpfs: [/data/db] }
  redis: { image: "redis:7" }
x-daisy-env:
  GRIDAPP_TEST_MONGO_URI: mongodb://mongo:27017
  GRIDAPP_TEST_REDIS_URI: "redis://redis:6379"
`

var gridappWant = TestServices{
	Services: []TestService{
		{Name: "mongo", Image: "mongo:7", Tmpfs: []string{"/data/db"}},
		{Name: "redis", Image: "redis:7"},
	},
	Env: []string{"GRIDAPP_TEST_MONGO_URI=mongodb://mongo:27017", "GRIDAPP_TEST_REDIS_URI=redis://redis:6379"},
}

// gridappDraft is section 7.9's draft of gridapp's compose.test.yaml
// (gridapp's adoption), as written there.
const gridappDraft = `services:
  mongo:
    image: mongo:7
    tmpfs: [/data/db]
    ulimits:
      nofile: 64000
  redis:
    image: redis:7
x-daisy-env:
  APP_TEST_MONGO_URI: mongodb://mongo:27017
  APP_TEST_REDIS_URI: redis://redis:6379
`

// The subset Daisy runs (section 3, repos[].services): the request's file
// in flow style, section 7.9's draft with its ulimits, and the same in
// block style with every key of the subset, each read to the same
// services, in name order.
func TestParseServices(t *testing.T) {
	got, err := ParseServices([]byte(gridappServices))
	if err != nil || !reflect.DeepEqual(got, gridappWant) {
		t.Errorf("flow:\n got %+v %v\nwant %+v", got, err, gridappWant)
	}
	draft := TestServices{
		Services: []TestService{
			{Name: "mongo", Image: "mongo:7", Tmpfs: []string{"/data/db"}, Ulimits: []string{"nofile=64000:64000"}},
			{Name: "redis", Image: "redis:7"},
		},
		Env: []string{"APP_TEST_MONGO_URI=mongodb://mongo:27017", "APP_TEST_REDIS_URI=redis://redis:6379"},
	}
	got, err = ParseServices([]byte(gridappDraft))
	if err != nil || !reflect.DeepEqual(got, draft) {
		t.Errorf("section 7.9's draft:\n got %+v %v\nwant %+v", got, err, draft)
	}
	block := `---
x-daisy-env:
  B_URI: 'it''s: #1'   # a comment
  A_URI: x
services:
  redis:
    image: redis:7
    command: ["redis-server", "--save", ""]
    environment:
    - REDIS_ARGS=--appendonly no
    ulimits:
      nproc: {soft: 10, hard: 20}
      core: 0
      memlock: {soft: 9223372036854775807, hard: 9223372036854775807}
  mongo:
    image: "mongo:7"
    tmpfs: /data/db
    environment:
      MONGO_INITDB_DATABASE: test
      "N": "1\t2"
    command:
      - mongod
      - --quiet
`
	want := TestServices{
		Services: []TestService{
			{Name: "mongo", Image: "mongo:7", Tmpfs: []string{"/data/db"}, Env: []string{"MONGO_INITDB_DATABASE=test", "N=1\t2"}, Command: []string{"mongod", "--quiet"}},
			{Name: "redis", Image: "redis:7", Ulimits: []string{"core=0:0", "memlock=9223372036854775807:9223372036854775807", "nproc=10:20"}, Env: []string{"REDIS_ARGS=--appendonly no"}, Command: []string{"redis-server", "--save", ""}},
		},
		Env: []string{"A_URI=x", "B_URI=it's: #1"},
	}
	got, err = ParseServices([]byte(block))
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("block:\n got %+v %v\nwant %+v", got, err, want)
	}
}

// Everything outside the subset is refused, by line where the YAML is
// not read and by key where the file names what Daisy does not run
// (section 3): a refused file is never run in part.
func TestParseServicesRefused(t *testing.T) {
	for _, tc := range []struct{ file, want string }{
		{"services:\n  mongo:\n    image: mongo:7\n    ports: ['27017:27017']\n", "services.mongo.ports: not in the subset Daisy runs (image, tmpfs, ulimits, environment, command)"},
		{"services:\n  mongo: {image: mongo:7, healthcheck: {test: [CMD, true]}}\n", "services.mongo.healthcheck: not in the subset Daisy runs (image, tmpfs, ulimits, environment, command)"},
		{"version: '3'\nservices:\n  mongo: {image: mongo:7}\n", "version: not read by Daisy (a file holds services and x-daisy-env)"},
		{"x-daisy-env: {A: b}\n", "services: missing"},
		{"services: {}\n", "services: none (at least one is required)"},
		{"services:\n  mongo: {tmpfs: [/data/db]}\n", "services.mongo.image: missing"},
		{"services:\n  mongo: {image: ''}\n", "services.mongo.image: empty"},
		{"services:\n  a:\n    image: \"--network=host\"\n    command: [alpine, sh]\n", `services.a.image: "--network=host" is not an image name`},
		{"services:\n  mongo: {image: mongo:7, command: mongod --quiet}\n", "services.mongo.command: a string; write it as a list, [\"mongod\", \"--quiet\"]"},
		{"services:\n  mongo: {image: mongo:7, ulimits: [nofile=1]}\n", "services.mongo.ulimits: not a mapping"},
		{"services:\n  mongo:\n    image: mongo:7\n    ulimits:\n", "services.mongo.ulimits: not a mapping"},
		{"services:\n  mongo: {image: mongo:7, ulimits: {NOFILE: 1}}\n", `services.mongo.ulimits.NOFILE: "NOFILE" is not a limit's name`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile1: 1}}\n", `services.mongo.ulimits.nofile1: "nofile1" is not a limit's name`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {no_file: 1}}\n", `services.mongo.ulimits.no_file: "no_file" is not a limit's name`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {'': 1}}\n", `services.mongo.ulimits.: "" is not a limit's name`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: ''}}\n", `services.mongo.ulimits.nofile: "" is not a whole number, 0 or more`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: -1}}\n", `services.mongo.ulimits.nofile: "-1" is not a whole number, 0 or more`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: 64k}}\n", `services.mongo.ulimits.nofile: "64k" is not a whole number, 0 or more`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: 064000}}\n", `services.mongo.ulimits.nofile: "064000" begins with 0, which Compose reads as octal; write it without`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: +1}}\n", `services.mongo.ulimits.nofile: "+1" is not a whole number, 0 or more`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: 9223372036854775808}}\n", `services.mongo.ulimits.nofile: "9223372036854775808" is above 9223372036854775807`},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: }}\n", "services.mongo.ulimits.nofile: no value"},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: [1, 2]}}\n", "services.mongo.ulimits.nofile: not a number nor a mapping of soft and hard"},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: {soft: 2, hard: 1}}}\n", "services.mongo.ulimits.nofile: soft 2 is above hard 1"},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: {soft: 1}}}\n", "services.mongo.ulimits.nofile.hard: missing"},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: {hard: 1}}}\n", "services.mongo.ulimits.nofile.soft: missing"},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: {soft: 1, hard: 1, max: 1}}}\n", "services.mongo.ulimits.nofile.max: not soft or hard"},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: {soft: x, hard: 1}}}\n", `services.mongo.ulimits.nofile.soft: "x" is not a whole number, 0 or more`},
		{"services:\n  mongo:\n    image: mongo:7\n    ulimits:\n      nofile: 1\n      nofile: 2\n", "line 6: nofile: a key given twice"},
		{"services:\n  mongo: {image: mongo:7, ulimits: {nofile: {soft: [1], hard: 1}}}\n", "services.mongo.ulimits.nofile.soft: not a number"},
		{"services:\n  mongo: {image: mongo:7, tmpfs: [data/db]}\n", `services.mongo.tmpfs[0]: "data/db" is not an absolute path`},
		{"services:\n  mongo: {image: mongo:7, environment: [A]}\n", `services.mongo.environment[0]: "A" is not <name>=<value>`},
		{"services:\n  mongo: {image: mongo:7, environment: {A:}}\n", "services.mongo.environment.A: no value"},
		{"services:\n  mongo:\n    image: mongo:7\n    environment:\n      A:\n", "services.mongo.environment.A: no value"},
		{"services:\n  -mongo: {image: mongo:7}\n", `services.-mongo: "-mongo" is not a service name`},
		{"services:\n  mongo: {image: mongo:7}\nx-daisy-env:\n  GO-FLAGS: x\n", `x-daisy-env.GO-FLAGS: "GO-FLAGS" is not a variable name`},
		{"services:\n  mongo: {image: mongo:7}\nx-daisy-env: [A=b]\n", "x-daisy-env: not a mapping"},
		{"services:\n  mongo: mongo:7\n", "services.mongo: not a mapping"},
		{"services:\n  mongo: &m {image: mongo:7}\n", "line 2: an anchor, alias or tag (&, *, !) is not read"},
		{"services:\n  mongo:\n    image: !!str mongo:7\n", "line 3: an anchor, alias or tag (&, *, !) is not read"},
		{"services:\n  mongo:\n    image: mongo:7\n    command: |\n      mongod --quiet\n", `services.mongo.command: a string; write it as a list, ["mongod", "--quiet"]`},
		{"services:\n\tmongo: {image: mongo:7}\n", "line 2: a tab in the indentation"},
		{"services:\n  mongo: {image: mongo:7}\n  mongo: {image: mongo:6}\n", "line 3: mongo: a key given twice"},
		{"services:\n  mongo: {image: mongo:7\n", "line 2: a flow collection not closed on its line"},
		{"services:\n  mongo: {\n", "line 2: a flow collection not closed on its line"},
		{"services:\n  mongo: {image: mongo:7, \n", "line 2: a flow collection not closed on its line"},
		{"services:\n  mongo: {image: \"mongo:7}\n", "line 2: a quoted value not closed on its line"},
		{"services:\n  mongo: {image: mongo:7}\n---\nservices: {}\n", "line 3: a second document"},
		{"services:\n  mongo:\n    - image: mongo:7\n", "services.mongo: not a mapping"},
		{"services:\n- mongo: {image: mongo:7}\n", "services: not a mapping"},
		{"- services: {mongo: {image: mongo:7}}\n", "not a mapping of services and x-daisy-env"},
		{"services:\n  mongo:\n    image:\n    - name: mongo:7\n", "services.mongo.image: not a value"},
		{"services:\n  mongo:\n    image: mongo:7\n    tmpfs:\n    - path: /data/db\n", "services.mongo.tmpfs[0]: not a value"},
		{"services:\n  mongo:\n    image: mongo:7\n    ulimits:\n    - nofile: 1\n", "services.mongo.ulimits: not a mapping"},
		{"services:\n  mongo:\n    image: mongo:7\n    environment:\n    - A: b\n", "services.mongo.environment[0]: not a value"},
		{"services:\n  mongo:\n    image: mongo:7\n    command:\n    - mongod: --quiet\n", "services.mongo.command[0]: not a value"},
		{"services:\n  mongo: {image: mongo:7}\nx-daisy-env:\n- A: b\n", "x-daisy-env: not a mapping"},
		{"services:\n  mongo:\n    image: mongo:7\n      tmpfs: x\n", "line 4: unexpected indentation"},
		{"services:\n  mongo:\n    image: a: b\n", "line 3: a plain value holding \": \"; quote it"},
		{"services\n", "line 1: not a key: value"},
	} {
		_, err := ParseServices([]byte(tc.file))
		if err == nil || err.Error() != tc.want {
			t.Errorf("%q:\n got %v\nwant %s", tc.file, err, tc.want)
		}
	}
}

// FuzzParseServices: whatever a product's file holds (it reaches every
// apply that reads its commit), the reader ends without a panic, and a
// file refused gives no service, so none is run in part (section 3).
func FuzzParseServices(f *testing.F) {
	for _, s := range []string{gridappServices, gridappDraft, "run: |+\n\n\t\n  x", "l:\n- >-\n  b\n  c\n", "a: >\n  b\n\n    c\n", "0: {", "a: {b: 1, ", "- a: 1\n  b: |\n    x\n- c\n", "-\n  a: 1\n- - b\n  - c: d\n", "s:\n- a:\n  - b\n  c: 1\n", "- [,]\n"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if got, err := ParseServices([]byte(s)); err != nil && !reflect.DeepEqual(got, TestServices{}) {
			t.Fatalf("%q: refused (%v), yet gives %+v", s, err, got)
		}
	})
}

// x-daisy-env refuses exactly the secrets' variables (section 3, Secret
// values): forge.token_env's, each keys env's and, for a keys provider
// on slots, each variable its CLI reads its credential from, in the
// providers' name order, then DAISY_MAINTAINER_TOKEN, each once, naming
// the first that names it; names are case-sensitive and a value holding
// `=` is not a name. The slots' variables hold no value of the swarm's,
// so ValueNames leaves them out.
func TestOverSecret(t *testing.T) {
	cfg := Config{
		Forge: Forge{TokenEnv: "GITEA_TOKEN"},
		Keys: map[string]Key{
			"anthropic": {Env: ptr("CLAUDE_CODE_OAUTH_TOKEN")},
			"openai":    {Slots: ptr(2)},
			"xai":       {Env: ptr("GITEA_TOKEN")},
		},
	}
	want := []Secret{
		{"GITEA_TOKEN", "the swarm's token forge.token_env", false},
		{"CLAUDE_CODE_OAUTH_TOKEN", "the credential keys.anthropic.env", false},
		{"OPENAI_API_KEY", "openai's CLI's credential (keys.openai.slots)", true},
		{"CODEX_API_KEY", "openai's CLI's credential (keys.openai.slots)", true},
		{MaintainerTokenEnv, "the maintainer's token", false},
	}
	if got := cfg.Secrets(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Secrets:\n got %v\nwant %v", got, want)
	}
	if got, want := cfg.ValueNames(), []string{"GITEA_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN", MaintainerTokenEnv}; !reflect.DeepEqual(got, want) {
		t.Errorf("ValueNames: got %v, want %v", got, want)
	}
	for env, msg := range map[string]string{
		"CLAUDE_CODE_OAUTH_TOKEN=x": "x-daisy-env.CLAUDE_CODE_OAUTH_TOKEN: the variable of the credential keys.anthropic.env; a secret's variable is never declared",
		"GITEA_TOKEN=a=b":           "x-daisy-env.GITEA_TOKEN: the variable of the swarm's token forge.token_env; a secret's variable is never declared",
		MaintainerTokenEnv + "=x":   "x-daisy-env." + MaintainerTokenEnv + ": the variable of the maintainer's token; a secret's variable is never declared",
		"CODEX_HOME=GITEA_TOKEN":    "",
		"gitea_token=x":             "",
		"X_GITEA_TOKEN=x":           "",
		"OPENAI_API_KEY=x":          "x-daisy-env.OPENAI_API_KEY: the variable of openai's CLI's credential (keys.openai.slots); a secret's variable is never declared",
		"CODEX_API_KEY=x":           "x-daisy-env.CODEX_API_KEY: the variable of openai's CLI's credential (keys.openai.slots); a secret's variable is never declared",
		"XAI_API_KEY=x":             "",
	} {
		err := TestServices{Env: []string{"APP_URI=x", env}}.OverSecret(cfg.Secrets())
		switch {
		case msg == "" && err != nil:
			t.Errorf("%s refused: %v", env, err)
		case msg != "" && (err == nil || err.Error() != msg):
			t.Errorf("%s: got %v, want %q", env, err, msg)
		}
	}
}
