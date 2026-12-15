package declare

import (
	"daisy/internal/yamlsub"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// ServicesFile is the product's test services file at its repository's
// root, read when repos[].services names none (section 3).
const ServicesFile = "compose.test.yaml"

// ServicesPath is the repository's test services file: its services
// field, else ServicesFile.
func (r Repo) ServicesPath() string {
	if r.Services != nil {
		return *r.Services
	}
	return ServicesFile
}

// TestServices is a product's test services file as Daisy runs it
// (section 3, repos[].services): its services in name order, and
// x-daisy-env's variables, `<name>=<value>` in name order, given to the
// check and the worker beside them.
type TestServices struct {
	Services []TestService
	Env      []string
}

// TestService is one service of the subset: its name (its address on
// the private network), its image, the paths mounted as tmpfs, its
// limits (`<name>=<soft>:<hard>`, by name), its environment
// (`<name>=<value>`, in the file's order for a list, by name for a
// mapping) and its command, none when absent.
type TestService struct {
	Name, Image                  string
	Tmpfs, Ulimits, Env, Command []string
}

// serviceKeys is the subset of a Compose service Daisy runs.
var serviceKeys = []string{"image", "tmpfs", "ulimits", "environment", "command"}

var (
	serviceShape = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)
	ulimitShape  = regexp.MustCompile(`^[a-z]+$`)
	digits       = regexp.MustCompile(`^[0-9]+$`)
)

// ParseServices reads a test services file (section 3): YAML of the
// subset Daisy reads (block mappings and lists, a mapping or a list as a
// list item, one-line flow collections, plain and quoted scalars,
// literal and folded block scalars, comments), a mapping of exactly
// services, one or more, each of the keys serviceKeys, and optional
// x-daisy-env. Anything else is refused, never run in part.
func ParseServices(data []byte) (TestServices, error) {
	root, err := yamlsub.Read(data)
	if err != nil {
		return TestServices{}, err
	}
	if root == nil {
		return TestServices{}, errors.New("services: missing")
	}
	if root.Kind != yamlsub.Map {
		return TestServices{}, errors.New("not a mapping of services and x-daisy-env")
	}
	for _, k := range root.Keys {
		if k != "services" && k != "x-daisy-env" {
			return TestServices{}, fmt.Errorf("%s: not read by Daisy (a file holds services and x-daisy-env)", k)
		}
	}
	var out TestServices
	svcs, ok := root.Items["services"]
	switch {
	case !ok:
		return out, errors.New("services: missing")
	case svcs.Kind != yamlsub.Map:
		return out, errors.New("services: not a mapping")
	case len(svcs.Keys) == 0:
		return out, errors.New("services: none (at least one is required)")
	}
	for _, name := range slices.Sorted(slices.Values(svcs.Keys)) {
		sv, err := service("services."+name, name, svcs.Items[name])
		if err != nil {
			return TestServices{}, err
		}
		out.Services = append(out.Services, sv)
	}
	if env, ok := root.Items["x-daisy-env"]; ok {
		if out.Env, err = envOf("x-daisy-env", env); err != nil {
			return TestServices{}, err
		}
	}
	return out, nil
}

// OverSecret refuses x-daisy-env naming a secret's variable, secrets
// Config.Secrets (section 3; decision 193): the swarm's tokens are never
// given to a container, and Docker ranks every --env above an env
// credential's --env-file, so the declaration would override it; the
// first by name, nil when none.
func (ts TestServices) OverSecret(secrets []Secret) error {
	for _, e := range ts.Env {
		name, _, _ := strings.Cut(e, "=")
		if i := slices.IndexFunc(secrets, func(s Secret) bool { return s.Name == name }); i >= 0 {
			return fmt.Errorf("x-daisy-env.%s: the variable of %s; a secret's variable is never declared", name, secrets[i].Of)
		}
	}
	return nil
}

// service is one service's entry, at the dotted path at.
func service(at, name string, n *yamlsub.Node) (TestService, error) {
	sv := TestService{Name: name}
	if !serviceShape.MatchString(name) {
		return sv, fmt.Errorf("%s: %q is not a service name", at, name)
	}
	if n.Kind != yamlsub.Map {
		return sv, fmt.Errorf("%s: not a mapping", at)
	}
	for _, k := range n.Keys {
		if !slices.Contains(serviceKeys, k) {
			return sv, fmt.Errorf("%s.%s: not in the subset Daisy runs (%s)", at, k, strings.Join(serviceKeys, ", "))
		}
	}
	image, ok := n.Items["image"]
	switch {
	case !ok:
		return sv, fmt.Errorf("%s.image: missing", at)
	case image.Kind != yamlsub.Scalar:
		return sv, fmt.Errorf("%s.image: not a value", at)
	case image.Value == "":
		return sv, fmt.Errorf("%s.image: empty", at)
	case strings.HasPrefix(image.Value, "-"):
		// docker run would read it as an option (--network=host).
		return sv, fmt.Errorf("%s.image: %q is not an image name", at, image.Value)
	}
	sv.Image = image.Value
	if t, ok := n.Items["tmpfs"]; ok {
		paths, err := scalars(at+".tmpfs", t, true)
		if err != nil {
			return sv, err
		}
		for i, p := range paths {
			if !strings.HasPrefix(p, "/") {
				return sv, fmt.Errorf("%s.tmpfs[%d]: %q is not an absolute path", at, i, p)
			}
		}
		sv.Tmpfs = paths
	}
	if u, ok := n.Items["ulimits"]; ok {
		var err error
		if sv.Ulimits, err = ulimitsOf(at+".ulimits", u); err != nil {
			return sv, err
		}
	}
	if e, ok := n.Items["environment"]; ok {
		var err error
		if sv.Env, err = envOf(at+".environment", e); err != nil {
			return sv, err
		}
	}
	if c, ok := n.Items["command"]; ok {
		if c.Kind == yamlsub.Scalar && !c.Null {
			var q []string
			for _, w := range strings.Fields(c.Value) {
				q = append(q, strconv.Quote(w))
			}
			return sv, fmt.Errorf("%s.command: a string; write it as a list, [%s]", at, strings.Join(q, ", "))
		}
		var err error
		if sv.Command, err = scalars(at+".command", c, false); err != nil {
			return sv, err
		}
	}
	return sv, nil
}

// scalars is a list of values, or with one a single value.
func scalars(at string, n *yamlsub.Node, one bool) ([]string, error) {
	if one && n.Kind == yamlsub.Scalar && !n.Null {
		return []string{n.Value}, nil
	}
	if n.Kind != yamlsub.List {
		return nil, fmt.Errorf("%s: not a list", at)
	}
	var out []string
	for i, it := range n.List {
		if it.Kind != yamlsub.Scalar || it.Null {
			return nil, fmt.Errorf("%s[%d]: not a value", at, i)
		}
		out = append(out, it.Value)
	}
	return out, nil
}

// ulimitsOf is limits as Compose's ulimits writes them, a mapping of a
// limit's name to one number (its soft and hard limit) or to exactly
// soft and hard, as docker run's --ulimit takes them:
// `<name>=<soft>:<hard>`, by name.
func ulimitsOf(at string, n *yamlsub.Node) ([]string, error) {
	if n.Kind != yamlsub.Map {
		return nil, fmt.Errorf("%s: not a mapping", at)
	}
	var out []string
	for _, k := range slices.Sorted(slices.Values(n.Keys)) {
		v, kat := n.Items[k], at+"."+k
		if !ulimitShape.MatchString(k) {
			return nil, fmt.Errorf("%s: %q is not a limit's name", kat, k)
		}
		var soft, hard int64
		switch v.Kind {
		case yamlsub.Scalar:
			var err error
			if soft, err = limitOf(kat, v); err != nil {
				return nil, err
			}
			hard = soft
		case yamlsub.Map:
			for _, l := range v.Keys {
				if l != "soft" && l != "hard" {
					return nil, fmt.Errorf("%s.%s: not soft or hard", kat, l)
				}
			}
			for _, l := range []struct {
				name string
				to   *int64
			}{{"soft", &soft}, {"hard", &hard}} {
				lv, ok := v.Items[l.name]
				if !ok {
					return nil, fmt.Errorf("%s.%s: missing", kat, l.name)
				}
				var err error
				if *l.to, err = limitOf(kat+"."+l.name, lv); err != nil {
					return nil, err
				}
			}
			if soft > hard {
				// docker run refuses it, so the file is refused here.
				return nil, fmt.Errorf("%s: soft %d is above hard %d", kat, soft, hard)
			}
		default:
			return nil, fmt.Errorf("%s: not a number nor a mapping of soft and hard", kat)
		}
		out = append(out, fmt.Sprintf("%s=%d:%d", k, soft, hard))
	}
	return out, nil
}

// limitOf is a limit's number: digits, as docker run reads them, with no
// leading 0, which Compose's YAML reads as octal.
func limitOf(at string, v *yamlsub.Node) (int64, error) {
	switch {
	case v.Kind != yamlsub.Scalar:
		return 0, fmt.Errorf("%s: not a number", at)
	case v.Null:
		return 0, fmt.Errorf("%s: no value", at)
	case !digits.MatchString(v.Value):
		return 0, fmt.Errorf("%s: %q is not a whole number, 0 or more", at, v.Value)
	case len(v.Value) > 1 && v.Value[0] == '0':
		return 0, fmt.Errorf("%s: %q begins with 0, which Compose reads as octal; write it without", at, v.Value)
	}
	l, err := strconv.ParseInt(v.Value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: %q is above %d", at, v.Value, int64(math.MaxInt64))
	}
	return l, nil
}

// envOf is variables as Compose's environment writes them: a mapping of
// name to value, by name, or a list of `<name>=<value>`, in order; each
// name a variable name and each given a value.
func envOf(at string, n *yamlsub.Node) ([]string, error) {
	var out []string
	switch n.Kind {
	case yamlsub.Map:
		for _, k := range slices.Sorted(slices.Values(n.Keys)) {
			v := n.Items[k]
			switch {
			case !varShape.MatchString(k):
				return nil, fmt.Errorf("%s.%s: %q is not a variable name", at, k, k)
			case v.Kind != yamlsub.Scalar:
				return nil, fmt.Errorf("%s.%s: not a value", at, k)
			case v.Null:
				return nil, fmt.Errorf("%s.%s: no value", at, k)
			}
			out = append(out, k+"="+v.Value)
		}
	case yamlsub.List:
		if at == "x-daisy-env" {
			return nil, fmt.Errorf("%s: not a mapping", at)
		}
		for i, it := range n.List {
			if it.Kind != yamlsub.Scalar {
				return nil, fmt.Errorf("%s[%d]: not a value", at, i)
			}
			k, _, ok := strings.Cut(it.Value, "=")
			if !ok || !varShape.MatchString(k) {
				return nil, fmt.Errorf("%s[%d]: %q is not <name>=<value>", at, i, it.Value)
			}
			out = append(out, it.Value)
		}
	default:
		return nil, fmt.Errorf("%s: not a mapping", at)
	}
	return out, nil
}
