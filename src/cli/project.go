package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	projectFormat = "ldl-consumer-draft/2"
	releaseFormat = "ldl-release/1"
	feedsFormat   = "ldl-feeds-draft/1"
	legacyFormat  = "ldl-consumer-draft/1"
)

// A feed names a location. A path feed is a local folder, UNC folder or
// single file. A git feed is a repository, optionally narrowed to a path.
type feed struct {
	Path string `json:"path,omitempty"`
	Git  string `json:"git,omitempty"`
	Ref  string `json:"ref,omitempty"`
}

// A reference pins one exact document. Source, ref, commit and release
// record where the bytes came from so that update checks can return there.
type reference struct {
	ID            string `json:"id,omitempty"`
	Version       string `json:"version,omitempty"`
	Path          string `json:"path"`
	SHA256        string `json:"sha256"`
	Feed          string `json:"feed,omitempty"`
	Source        string `json:"source,omitempty"`
	Ref           string `json:"ref,omitempty"`
	Commit        string `json:"commit,omitempty"`
	Release       string `json:"release,omitempty"`
	ReleaseSHA256 string `json:"releaseSha256,omitempty"`
	// Copied marks a file the CLI created. Only those are ever replaced
	// or deleted; files pinned in place always belong to the user.
	Copied bool `json:"copied,omitempty"`
}

type projectManifest struct {
	SpecVersion string          `json:"specVersion"`
	Keys        entityKeys      `json:"entityKeys,omitempty"`
	Format      string          `json:"format"`
	Target      string          `json:"target,omitempty"`
	Roots       []string        `json:"roots,omitempty"`
	Feeds       map[string]feed `json:"feeds,omitempty"`
	References  []reference     `json:"references"`
}

type projectFile struct {
	file, dir string
	text      []byte // nil for a manifest that does not exist yet
	legacy    bool
	m         projectManifest
}

func (r reference) key() string {
	if r.ID != "" {
		return r.ID + "@" + r.Version
	}
	return r.Path
}

func (r reference) label() string {
	if r.ID != "" {
		return r.ID + "@" + r.Version
	}
	return r.Path
}

func (f feed) validate(label string) error {
	if !name.MatchString(label) {
		return fmt.Errorf("invalid feed name %q", label)
	}
	if f.Git == "" {
		if f.Path == "" || f.Ref != "" {
			return fmt.Errorf("feed %s needs a path, or git with an optional ref and path", label)
		}
		return nil
	}
	if strings.HasPrefix(f.Git, "-") || strings.Contains(f.Git, "::") || strings.ContainsAny(f.Git, "\r\n") {
		return fmt.Errorf("feed %s has an unsupported git location", label)
	}
	if f.Ref != "" && !validRef(f.Ref) {
		return fmt.Errorf("feed %s has an invalid ref %q", label, f.Ref)
	}
	if f.Path != "" && !validMember(f.Path) {
		return fmt.Errorf("feed %s needs a relative repository path", label)
	}
	return nil
}

func validRef(ref string) bool {
	return ref != "" && !strings.HasPrefix(ref, "-") && !strings.ContainsAny(ref, " \t\r\n~^:?*[\\") && !strings.Contains(ref, "..")
}

func (f feed) describe() string {
	if f.Git == "" {
		return f.Path
	}
	s := "git+" + f.Git
	if f.Path != "" {
		s += " (" + f.Path + ")"
	}
	return s
}

// Parse a command-line location: a path, or git+URL.
func parseLocation(location, ref, subpath string) (feed, error) {
	if location == "" {
		return feed{}, fmt.Errorf("expected a location")
	}
	if url, ok := strings.CutPrefix(location, "git+"); ok {
		return feed{Git: url, Ref: ref, Path: subpath}, nil
	}
	if ref != "" || subpath != "" {
		return feed{}, fmt.Errorf("--ref and --subpath need a git+URL location")
	}
	return feed{Path: location}, nil
}

func (r reference) checkPath() error {
	if !fs.ValidPath(r.Path) || strings.ContainsAny(r.Path, "\\:") {
		return fmt.Errorf("unsafe reference path %q", r.Path)
	}
	if (r.ID == "") != (r.Version == "") {
		return fmt.Errorf("reference %s needs both id and version or neither", r.Path)
	}
	if r.Source != "" && r.Feed == "" || r.Feed != "" && r.Source == "" {
		return fmt.Errorf("reference %s needs both feed and source or neither", r.Path)
	}
	if (r.Release == "") != (r.ReleaseSHA256 == "") {
		return fmt.Errorf("reference %s needs both release and releaseSha256 or neither", r.Path)
	}
	return nil
}

func (m projectManifest) validate() error {
	if m.Format != projectFormat {
		return fmt.Errorf("expected %s", projectFormat)
	}
	if (m.Target == "") != (len(m.Roots) == 0) {
		return fmt.Errorf("give both target and roots, or neither")
	}
	if m.Target != "" && !name.MatchString(m.Target) {
		return fmt.Errorf("invalid target %q", m.Target)
	}
	for label, f := range m.Feeds {
		if err := f.validate(label); err != nil {
			return err
		}
	}
	paths, ids := map[string]bool{}, map[string]string{}
	for _, r := range m.References {
		if err := r.checkPath(); err != nil {
			return err
		}
		folded := strings.ToLower(r.Path)
		if paths[folded] {
			return fmt.Errorf("duplicate reference path %s", r.Path)
		}
		paths[folded] = true
		if r.ID != "" {
			if prev, ok := ids[r.ID]; ok {
				return fmt.Errorf("conflicting pins for %s at %s and %s", r.ID, prev, r.Path)
			}
			ids[r.ID] = r.Path
		}
		if r.Feed != "" && m.Feeds[r.Feed] == (feed{}) {
			return fmt.Errorf("reference %s uses undeclared feed %s", r.Path, r.Feed)
		}
	}
	return nil
}

func manifestFormat(raw []byte) (string, error) {
	var head struct {
		Format string `json:"format"`
	}
	err := json.Unmarshal(raw, &head)
	return head.Format, err
}

// Convert pins from the first consumer format without changing their meaning.
func fromLegacy(r request) projectManifest {
	m := projectManifest{SpecVersion: r.SpecVersion, Keys: r.Keys, Format: projectFormat, Target: r.Target, Roots: r.Roots}
	for _, s := range r.Sources {
		m.References = append(m.References, reference{ID: s.ID, Version: s.Version, Path: s.Path, SHA256: s.SHA256})
	}
	return m
}

func parseProject(data []byte) (projectManifest, bool, error) {
	var m projectManifest
	raw, err := readTON(data)
	if err != nil {
		return m, false, err
	}
	format, err := manifestFormat(raw)
	if err != nil {
		return m, false, err
	}
	switch format {
	case legacyFormat:
		var r request
		if err := decode(data, &r); err != nil {
			return m, false, err
		}
		return fromLegacy(r), true, nil
	case projectFormat:
		if err := decode(data, &m); err != nil {
			return m, false, err
		}
		return m, false, m.validate()
	}
	return m, false, fmt.Errorf("expected %s or %s, found %q", projectFormat, legacyFormat, format)
}

func loadProject(file string, create bool) (*projectFile, error) {
	if file == "" {
		file = "project.ldl"
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	p := &projectFile{file: abs, dir: filepath.Dir(abs)}
	data, err := os.ReadFile(abs)
	if errors.Is(err, fs.ErrNotExist) && create {
		p.m = projectManifest{SpecVersion: specUnkeyed, Format: projectFormat}
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	p.text = data
	p.m, p.legacy, err = parseProject(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return p, nil
}

// Indent a JSON value so that it lines up as a top-level TON field.
func tonValue(v any) string {
	data, err := json.MarshalIndent(v, "  ", "  ")
	if err != nil {
		panic(err)
	}
	return string(data)
}

// Render the manifest text. Splice only the fields the command owns so
// comments and author checks elsewhere in the file stay intact.
func (p *projectFile) render() ([]byte, error) {
	m := p.m
	if len(m.Keys) > 0 {
		return nil, fmt.Errorf("edit a keyed manifest with ldl update instead")
	}
	refs := m.References
	if refs == nil {
		refs = []reference{}
	}
	if p.text == nil {
		var b strings.Builder
		b.WriteString("// Pinned references. Manage them with ldl project reference.\n{\n")
		fmt.Fprintf(&b, "  specVersion = %q,\n  format = %q,\n", specUnkeyed, projectFormat)
		if m.Target != "" {
			fmt.Fprintf(&b, "  target = %s,\n  roots = %s,\n", literal(m.Target), tonValue(m.Roots))
		}
		if len(m.Feeds) > 0 {
			fmt.Fprintf(&b, "  feeds = %s,\n", tonValue(m.Feeds))
		}
		fmt.Fprintf(&b, "  references = %s\n}\n", tonValue(refs))
		return []byte(b.String()), nil
	}
	s := string(p.text)
	var err error
	if p.legacy {
		// The pins moved from sources to references. Keep author checks
		// after the root object pointing at the same records.
		obj, err := locateObject(s)
		if err != nil {
			return nil, err
		}
		s = s[:obj.close+1] + strings.ReplaceAll(s[obj.close+1:], "/sources/", "/references/")
		if s, err = spliceField(s, "format", literal(projectFormat), "", ""); err != nil {
			return nil, err
		}
		if s, err = spliceField(s, "sources", "", "", ""); err != nil {
			return nil, err
		}
	}
	if len(m.Roots) > 0 {
		if s, err = spliceField(s, "roots", tonValue(m.Roots), "", ""); err != nil {
			return nil, err
		}
	}
	feeds := ""
	if len(m.Feeds) > 0 {
		feeds = tonValue(m.Feeds)
	}
	if s, err = spliceField(s, "feeds", feeds, "", ""); err != nil {
		return nil, err
	}
	if s, err = spliceField(s, "references", tonValue(refs), "", ""); err != nil {
		return nil, err
	}
	return []byte(s), nil
}

// Replace the manifest only if nobody changed it since it was read.
func (p *projectFile) save() error {
	data, err := p.render()
	if err != nil {
		return err
	}
	if _, _, err := parseProject(data); err != nil {
		return fmt.Errorf("candidate manifest: %w", err)
	}
	current, err := os.ReadFile(p.file)
	if p.text == nil && !errors.Is(err, fs.ErrNotExist) || p.text != nil && (err != nil || !bytes.Equal(current, p.text)) {
		return fmt.Errorf("%s changed while the command ran; review it and retry", p.file)
	}
	if p.text == nil {
		return createOutput(p.file, data)
	}
	tmp, err := os.CreateTemp(p.dir, ".ldl-manifest-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p.file)
}

func (p *projectFile) find(query string) int {
	for i, r := range p.m.References {
		if r.ID == query || r.key() == query || r.Path == query || filepath.ToSlash(query) == r.Path {
			return i
		}
	}
	return -1
}
