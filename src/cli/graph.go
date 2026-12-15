package cli

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type source struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
}
type request struct {
	Keys        entityKeys `json:"entityKeys,omitempty"`
	SpecVersion string     `json:"specVersion"`
	Format      string     `json:"format"`
	Target      string     `json:"target"`
	Roots       []string   `json:"roots"`
	Sources     []source   `json:"sources"`
}
type dependency struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	As      string `json:"as"`
}
type example struct {
	ID     string            `json:"id"`
	Rule   string            `json:"rule,omitempty"`
	Source string            `json:"source,omitempty"`
	Args   []json.RawMessage `json:"args"`
	Result json.RawMessage   `json:"result,omitempty"`
	Error  json.RawMessage   `json:"error,omitempty"`
}
type library struct {
	SpecVersion  string            `json:"specVersion"`
	Keys         entityKeys        `json:"entityKeys,omitempty"`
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
	SpecVersion    string   `json:"specVersion"`
	Format         string   `json:"format"`
	ManifestSHA256 string   `json:"manifestSha256"`
	Target         string   `json:"target"`
	Roots          []string `json:"roots"`
	Sources        []source `json:"sources"`
	Nodes          []node   `json:"nodes"`
	References     int      `json:"-"`
}

// Read only the declared profile of a document that already parsed as TON.
func documentFormat(data []byte) (string, error) {
	raw, err := readTON(data)
	if err != nil {
		return "", err
	}
	return manifestFormat(raw)
}

var (
	name      = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_-]*$")
	identity  = regexp.MustCompile("^[a-z][a-z0-9_-]*/[a-z][a-z0-9_-]*$")
	semver    = regexp.MustCompile("^(0|[1-9][0-9]*)[.](0|[1-9][0-9]*)[.](0|[1-9][0-9]*)$")
	signature = regexp.MustCompile(`^([a-zA-Z_][a-zA-Z_0-9]*)[(]([^()]*)[)] -> [^\r\n]+$`)
)

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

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
		rule, err := l.caseRule(c)
		if err != nil {
			return "", err
		}
		if !name.MatchString(c.ID) || seen[c.ID] {
			return "", fmt.Errorf("invalid or duplicate case %q", c.ID)
		}
		if c.Args == nil || len(c.Args) != arity || (c.Result == nil) == (c.Error == nil) {
			return "", fmt.Errorf("case %s needs %d arguments and exactly one result or error", c.ID, arity)
		}
		var code string
		if c.Error != nil && (json.Unmarshal(c.Error, &code) != nil || !name.MatchString(code)) {
			return "", fmt.Errorf("case %s has an invalid error", c.ID)
		}
		seen[c.ID] = true
		if rule != "" {
			covered[rule] = true
		}
	}
	for rule := range l.Rules {
		if !covered[rule] {
			return "", fmt.Errorf("uncovered rule %s", rule)
		}
	}
	return m[1], nil
}

// A pin authorizes one exact local document under the consumer directory.
type sourceReader interface{ ReadFile(string) ([]byte, error) }

func (s source) read(root sourceReader, used map[string]string) ([]byte, error) {
	if !identity.MatchString(s.ID) || !semver.MatchString(s.Version) || !fs.ValidPath(s.Path) || strings.ContainsAny(s.Path, "\\:") {
		return nil, fmt.Errorf("invalid source %q or unsafe path %q", s.ID, s.Path)
	}
	if prev, ok := used[s.ID]; ok {
		return nil, fmt.Errorf("conflicting pins for %s at %s and %s", s.ID, prev, s.Path)
	}
	used[s.ID] = s.Path
	data, err := root.ReadFile(s.Path)
	if err != nil {
		return nil, err
	}
	if digest(data) != s.SHA256 {
		return nil, fmt.Errorf("SHA-256 mismatch for %s", s.Path)
	}
	return data, nil
}

func resolve(path, bundlePath string) (graph, error) {
	var g graph
	implicit := path == ""
	if implicit {
		path = "project.ldl"
	}
	var root sourceReader
	if bundlePath != "" {
		b, err := readBundle(bundlePath)
		if err != nil {
			return g, err
		}
		if !validMember(path) {
			return g, fmt.Errorf("invalid bundle manifest name")
		}
		b.base = filepath.ToSlash(filepath.Dir(path))
		root = b
	} else {
		dir, err := os.OpenRoot(filepath.Dir(path))
		if err != nil {
			return g, err
		}
		defer dir.Close()
		root = dir
	}
	raw, err := root.ReadFile(filepath.Base(path))
	if implicit && errors.Is(err, fs.ErrNotExist) {
		// Never fall back for explicit paths, invalid content or unreadable files.
		legacy, legacyErr := root.ReadFile("ldl.ton")
		if !errors.Is(legacyErr, fs.ErrNotExist) {
			raw, err = legacy, legacyErr
		}
	}
	if err != nil {
		return g, err
	}
	var r request
	if m, legacy, err := parseProject(raw); err != nil {
		return g, err
	} else if legacy {
		if err := decode(raw, &r); err != nil {
			return g, err
		}
	} else {
		// Check every reference. Only function drafts join the graph.
		r = request{Keys: m.Keys, SpecVersion: m.SpecVersion, Format: m.Format, Target: m.Target, Roots: m.Roots}
		for _, ref := range m.References {
			data, err := root.ReadFile(ref.Path)
			if err != nil {
				return g, err
			}
			if digest(data) != ref.SHA256 {
				return g, fmt.Errorf("SHA-256 mismatch for %s", ref.Path)
			}
			if format, _ := documentFormat(data); format == "ldl-draft/1" && ref.ID != "" {
				r.Sources = append(r.Sources, source{ID: ref.ID, Version: ref.Version, Path: ref.Path, SHA256: ref.SHA256})
			}
		}
		g.References = len(m.References)
		if len(r.Roots) == 0 {
			g.SpecVersion, g.Format, g.ManifestSHA256 = r.SpecVersion, "ldl-lock-draft/1", digest(raw)
			return g, nil
		}
	}
	if !name.MatchString(r.Target) || len(r.Roots) == 0 || len(r.Sources) == 0 {
		return g, fmt.Errorf("expected a target, roots and pinned sources")
	}
	references := g.References
	libs := map[string]library{}
	used := map[string]string{}
	for _, s := range r.Sources {
		data, err := s.read(root, used)
		if err != nil {
			return g, err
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
	g = graph{SpecVersion: r.SpecVersion, Format: "ldl-lock-draft/1", ManifestSHA256: digest(raw), Target: r.Target, Roots: r.Roots, Sources: r.Sources, References: references}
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
