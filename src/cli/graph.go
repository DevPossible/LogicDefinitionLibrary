package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

type source struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
}
type request struct {
	Format  string   `json:"format"`
	Target  string   `json:"target"`
	Roots   []string `json:"roots"`
	Sources []source `json:"sources"`
}
type dependency struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	As      string `json:"as"`
}
type example struct {
	ID     string            `json:"id"`
	Rule   string            `json:"rule"`
	Args   []json.RawMessage `json:"args"`
	Result json.RawMessage   `json:"result,omitempty"`
	Error  json.RawMessage   `json:"error,omitempty"`
}
type library struct {
	Format       string            `json:"format"`
	ID           string            `json:"id"`
	Version      string            `json:"version"`
	License      string            `json:"license"`
	Dependencies []dependency      `json:"dependencies"`
	Requires     []json.RawMessage `json:"requires"`
	Access       []json.RawMessage `json:"access"`
	Calls        []string          `json:"calls"`
	Operation    string            `json:"operation"`
	Rules        map[string]string `json:"rules"`
	Cases        []example         `json:"cases"`
}
type node struct {
	Key   string   `json:"key"`
	Needs []string `json:"needs"`
	Cases []string `json:"cases"`
	doc   library
}
type graph struct {
	Format         string   `json:"format"`
	ManifestSHA256 string   `json:"manifestSha256"`
	Target         string   `json:"target"`
	Roots          []string `json:"roots"`
	Sources        []source `json:"sources"`
	Nodes          []node   `json:"nodes"`
}

var (
	name      = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_-]*$")
	identity  = regexp.MustCompile("^[a-z][a-z0-9_-]*/[a-z][a-z0-9_-]*$")
	semver    = regexp.MustCompile("^(0|[1-9][0-9]*)[.](0|[1-9][0-9]*)[.](0|[1-9][0-9]*)$")
	signature = regexp.MustCompile(`^([a-zA-Z_][a-zA-Z_0-9]*)[(]([^()]*)[)] -> [^\r\n]+$`)
)

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// Reject ambiguous keys before decoding. Go's struct decoder otherwise folds case
// and lets later object members silently replace a reviewed value.
func scan(d *json.Decoder, depth int) error {
	if depth > 64 {
		return fmt.Errorf("JSON nesting exceeds 64")
	}
	tok, err := d.Token()
	if err != nil {
		return err
	}
	if tok != json.Delim('{') && tok != json.Delim('[') {
		return nil
	}
	seen := map[string]bool{}
	for d.More() {
		if tok == json.Delim('{') {
			k, err := d.Token()
			if err != nil {
				return err
			}
			key := strings.ToLower(k.(string))
			if seen[key] {
				return fmt.Errorf("duplicate key %q", k)
			}
			seen[key] = true
		}
		if err := scan(d, depth+1); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}

func decode(data []byte, out any) error {
	if !utf8.Valid(data) {
		return fmt.Errorf("expected UTF-8 JSON")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := scan(d, 0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("unexpected trailing data")
	}
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(out)
}

func (l library) validate() (string, error) {
	m := signature.FindStringSubmatch(l.Operation)
	if l.Format != "ldl-draft/1" || m == nil || strings.TrimSpace(l.License) == "" {
		return "", fmt.Errorf("expected ldl-draft/1, license and one operation signature")
	}
	if l.Requires == nil || l.Access == nil || len(l.Requires)+len(l.Access) > 0 {
		return "", fmt.Errorf("only pure operations with explicit empty requires and access are supported")
	}
	if l.Dependencies == nil || l.Calls == nil || len(l.Cases) == 0 {
		return "", fmt.Errorf("expected dependencies, calls and at least one case")
	}
	arity := 0
	if m[2] != "" {
		params := map[string]bool{}
		for _, p := range strings.Split(m[2], ",") {
			p = strings.TrimSpace(p)
			if !name.MatchString(p) || params[p] {
				return "", fmt.Errorf("invalid parameter %q", p)
			}
			params[p] = true
			arity++
		}
	}
	seen, covered := map[string]bool{}, map[string]bool{}
	for _, c := range l.Cases {
		if !name.MatchString(c.ID) || seen[c.ID] || !name.MatchString(c.Rule) || strings.TrimSpace(l.Rules[c.Rule]) == "" {
			return "", fmt.Errorf("invalid or duplicate case %q or unknown rule %q", c.ID, c.Rule)
		}
		if c.Args == nil || len(c.Args) != arity || (c.Result == nil) == (c.Error == nil) {
			return "", fmt.Errorf("case %s needs %d arguments and exactly one result or error", c.ID, arity)
		}
		var code string
		if c.Error != nil && (json.Unmarshal(c.Error, &code) != nil || !name.MatchString(code)) {
			return "", fmt.Errorf("case %s has an invalid error", c.ID)
		}
		seen[c.ID] = true
		covered[c.Rule] = true
	}
	for rule := range l.Rules {
		if !covered[rule] {
			return "", fmt.Errorf("uncovered rule %s", rule)
		}
	}
	return m[1], nil
}

func resolve(path string) (graph, error) {
	var g graph
	raw, err := os.ReadFile(path)
	if err != nil {
		return g, err
	}
	var r request
	if err := decode(raw, &r); err != nil {
		return g, err
	}
	if r.Format != "ldl-consumer-draft/1" || !name.MatchString(r.Target) || len(r.Roots) == 0 || len(r.Sources) == 0 {
		return g, fmt.Errorf("expected ldl-consumer-draft/1, target, roots and pinned sources")
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return g, err
	}
	defer root.Close()
	libs := map[string]library{}
	used := map[string]string{}
	for _, s := range r.Sources {
		if !identity.MatchString(s.ID) || !semver.MatchString(s.Version) || !fs.ValidPath(s.Path) || strings.ContainsAny(s.Path, "\\:") {
			return g, fmt.Errorf("invalid source %q or unsafe path %q", s.ID, s.Path)
		}
		if prev, ok := used[s.ID]; ok {
			return g, fmt.Errorf("conflicting pins for %s at %s and %s", s.ID, prev, s.Path)
		}
		used[s.ID] = s.Path
		file, err := root.Open(s.Path)
		if err != nil {
			return g, err
		}
		data, err := io.ReadAll(file)
		file.Close()
		if err != nil {
			return g, err
		}
		if digest(data) != s.SHA256 {
			return g, fmt.Errorf("SHA-256 mismatch for %s", s.Path)
		}
		var l library
		if err := decode(data, &l); err != nil {
			return g, fmt.Errorf("%s: %w", s.Path, err)
		}
		if l.ID != s.ID || l.Version != s.Version {
			return g, fmt.Errorf("identity mismatch for %s", s.Path)
		}
		op, err := l.validate()
		if err != nil {
			return g, fmt.Errorf("%s: %w", s.ID, err)
		}
		libs[s.ID+"@"+s.Version+"#"+op] = l
	}
	sort.Strings(r.Roots)
	sort.Slice(r.Sources, func(i, j int) bool { return r.Sources[i].ID < r.Sources[j].ID })
	g = graph{Format: "ldl-lock-draft/1", ManifestSHA256: digest(raw), Target: r.Target, Roots: r.Roots, Sources: r.Sources}
	visited, active := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(key string) error {
		if visited[key] {
			return nil
		}
		if active[key] {
			return fmt.Errorf("cycle at %s", key)
		}
		active[key] = true
		l, ok := libs[key]
		if !ok {
			return fmt.Errorf("missing pinned operation %s", key)
		}
		aliases := map[string]string{}
		for _, dep := range l.Dependencies {
			if !name.MatchString(dep.As) || aliases[dep.As] != "" || !identity.MatchString(dep.ID) || !semver.MatchString(dep.Version) {
				return fmt.Errorf("%s: invalid dependency %q", key, dep.As)
			}
			aliases[dep.As] = dep.ID + "@" + dep.Version
		}
		n := node{Key: key, Needs: []string{}, doc: l}
		for _, call := range l.Calls {
			a, op, _ := strings.Cut(call, ".")
			if aliases[a] == "" || !name.MatchString(op) {
				return fmt.Errorf("%s: invalid call %s", key, call)
			}
			n.Needs = append(n.Needs, aliases[a]+"#"+op)
			delete(aliases, a)
		}
		if len(aliases) > 0 {
			return fmt.Errorf("%s: unreferenced dependency", key)
		}
		sort.Strings(n.Needs)
		for _, dep := range n.Needs {
			if err := visit(dep); err != nil {
				return fmt.Errorf("%s -> %w", key, err)
			}
		}
		for _, c := range l.Cases {
			n.Cases = append(n.Cases, l.ID+"@"+l.Version+"/"+c.ID)
		}
		g.Nodes = append(g.Nodes, n)
		visited[key] = true
		return nil
	}
	for i, k := range r.Roots {
		if i > 0 && r.Roots[i-1] == k {
			return g, fmt.Errorf("duplicate root %s", k)
		}
		if err := visit(k); err != nil {
			return g, err
		}
	}
	return g, nil
}
