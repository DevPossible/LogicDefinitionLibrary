package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type feedOverrides struct {
	SpecVersion string          `json:"specVersion"`
	Format      string          `json:"format"`
	Feeds       map[string]feed `json:"feeds"`
}

// The override file lives outside the project. LDL_FEEDS selects another
// file, which is how CI points a feed name at a different location.
func overridesFile() (string, error) {
	if file := os.Getenv("LDL_FEEDS"); file != "" {
		return filepath.Abs(file)
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ldl", "feeds.ldl"), nil
}

func readOverrides() (string, feedOverrides, error) {
	o := feedOverrides{SpecVersion: specUnkeyed, Format: feedsFormat, Feeds: map[string]feed{}}
	file, err := overridesFile()
	if err != nil {
		return "", o, err
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return file, o, nil
	}
	if err != nil {
		return file, o, err
	}
	if err := decode(data, &o); err != nil {
		return file, o, fmt.Errorf("%s: %w", file, err)
	}
	for label, f := range o.Feeds {
		if err := f.validate(label); err != nil {
			return file, o, fmt.Errorf("%s: %w", file, err)
		}
		// Relative override paths follow the override file, not the project.
		o.Feeds[label] = f.anchored(filepath.Dir(file))
	}
	return file, o, nil
}

type namedFeed struct {
	name     string
	feed     feed
	override string // the override file, when one replaced the project entry
}

// Resolve a feed name against overrides first, then the project manifest.
func (p *projectFile) feed(label string) (namedFeed, error) {
	file, o, err := readOverrides()
	if err != nil {
		return namedFeed{}, err
	}
	if f, ok := o.Feeds[label]; ok {
		return namedFeed{label, f, file}, nil
	}
	f, ok := p.m.Feeds[label]
	if !ok {
		return namedFeed{}, fmt.Errorf("unknown feed %q; add it with ldl project feed add", label)
	}
	return namedFeed{label, f.anchored(p.dir), ""}, nil
}

var scpLike = regexp.MustCompile(`^[A-Za-z0-9._@-]{2,}:`)

// Resolve a relative folder or local repository against base. A relative
// git path must never resolve against the cache or share another's mirror.
func (f feed) anchored(base string) feed {
	switch {
	case f.Git == "":
		if !filepath.IsAbs(f.Path) && !strings.HasPrefix(f.Path, `\\`) {
			f.Path = filepath.Join(base, filepath.FromSlash(f.Path))
		}
	case !filepath.IsAbs(f.Git) && !strings.Contains(f.Git, "://") && !scpLike.MatchString(f.Git):
		f.Git = filepath.Join(base, filepath.FromSlash(f.Git))
	}
	return f
}

// A view lists and reads the files of one feed location at one revision.
// Names are slash-separated and relative to the location.
type view interface {
	list() ([]string, error)
	read(name string) ([]byte, error)
	local(name string) string // absolute path for a path feed, otherwise ""
	// The folder above the root and the root's name in it, for finding
	// the release index of a feed that points inside a release folder.
	parent() (view, string, bool)
}

type pathView struct {
	dir  string
	file string // set when the feed is a single file
}

func openPath(location string) (pathView, error) {
	abs, err := filepath.Abs(location)
	if err != nil {
		return pathView{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return pathView{}, err
	}
	if info.IsDir() {
		return pathView{dir: abs}, nil
	}
	if !info.Mode().IsRegular() {
		return pathView{}, fmt.Errorf("expected a folder or file at %s", location)
	}
	return pathView{dir: filepath.Dir(abs), file: filepath.Base(abs)}, nil
}

func skipped(name string) bool {
	return strings.HasPrefix(name, ".") || name == "node_modules"
}

func (v pathView) list() ([]string, error) {
	if v.file != "" {
		return []string{v.file}, nil
	}
	var names []string
	err := filepath.WalkDir(v.dir, func(file string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if file == v.dir {
			return nil
		}
		if skipped(e.Name()) {
			if e.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !e.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(v.dir, file)
		if err != nil {
			return err
		}
		names = append(names, filepath.ToSlash(rel))
		return nil
	})
	slices.Sort(names)
	return names, err
}

func (v pathView) read(name string) ([]byte, error) {
	if !validMember(name) {
		return nil, fmt.Errorf("unsafe feed path %q", name)
	}
	root, err := os.OpenRoot(v.dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(filepath.FromSlash(name))
}

func (v pathView) local(name string) string { return filepath.Join(v.dir, filepath.FromSlash(name)) }

func (v pathView) parent() (view, string, bool) {
	up := filepath.Dir(v.dir)
	if up == v.dir {
		return nil, "", false
	}
	return pathView{dir: up}, filepath.Base(v.dir), true
}

// A git view reads one commit. Root is a folder in the repository ("" for
// the top). Only is set when the feed names a single file in that folder.
type gitView struct {
	cache, commit, root, only string
}

// Run git without prompts and only over ordinary transports.
func runGit(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=file:git:http:https:ssh")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("git %s: %s", args[0], msg)
	}
	return out, nil
}

func cacheRoot() (string, error) {
	if dir := os.Getenv("LDL_CACHE"); dir != "" {
		return filepath.Abs(dir)
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ldl"), nil
}

// Keep one bare mirror per repository. Fetch forces tags so that a moved
// tag is visible and can be compared with the commit in a reference.
func gitMirror(url string) (string, error) {
	root, err := cacheRoot()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "git", digest([]byte(url))[:24])
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
			return "", err
		}
		tmp, err := os.MkdirTemp(filepath.Dir(dir), ".clone-*")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(tmp)
		if _, err := runGit(tmp, "clone", "--quiet", "--bare", "--", url, "repo"); err != nil {
			return "", err
		}
		if err := os.Rename(filepath.Join(tmp, "repo"), dir); err != nil {
			return "", err
		}
		return dir, nil
	} else if err != nil {
		return "", err
	}
	_, err = runGit(dir, "fetch", "--quiet", "--prune", "--force", "--", url, "+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*")
	return dir, err
}

func gitCommit(cache, ref string) (string, error) {
	if !validRef(ref) {
		return "", fmt.Errorf("invalid ref %q", ref)
	}
	out, err := runGit(cache, "rev-parse", "--verify", "--quiet", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("unknown ref %q", ref)
	}
	return strings.TrimSpace(string(out)), nil
}

type taggedVersion struct {
	tag, version string
}

// Release tags are vX.Y.Z or X.Y.Z, optionally after a prefix ending in /.
func tagVersion(tag string) (prefix, version string, ok bool) {
	i := strings.LastIndexByte(tag, '/') + 1
	v := strings.TrimPrefix(tag[i:], "v")
	return tag[:i], v, semver.MatchString(v)
}

func gitTags(cache, prefix string) ([]taggedVersion, error) {
	out, err := runGit(cache, "tag", "--list")
	if err != nil {
		return nil, err
	}
	var tags []taggedVersion
	for _, tag := range strings.Fields(string(out)) {
		if p, v, ok := tagVersion(tag); ok && p == prefix {
			tags = append(tags, taggedVersion{tag, v})
		}
	}
	slices.SortFunc(tags, func(a, b taggedVersion) int { return compareVersions(a.version, b.version) })
	return tags, nil
}

func openGit(f feed, ref string) (gitView, string, error) {
	cache, err := gitMirror(f.Git)
	if err != nil {
		return gitView{}, "", err
	}
	if ref == "" {
		ref = f.Ref
	}
	if ref == "" {
		tags, err := gitTags(cache, "")
		if err != nil {
			return gitView{}, "", err
		}
		if len(tags) == 0 {
			return gitView{}, "", fmt.Errorf("%s has no vX.Y.Z tags; choose one with --ref", f.Git)
		}
		ref = tags[len(tags)-1].tag
	}
	commit, err := gitCommit(cache, ref)
	if err != nil {
		return gitView{}, "", err
	}
	v := gitView{cache: cache, commit: commit, root: f.Path}
	if f.Path != "" {
		out, err := runGit(cache, "cat-file", "-t", commit+":"+f.Path)
		if err != nil {
			return gitView{}, "", fmt.Errorf("%s not found at %s", f.Path, ref)
		}
		if strings.TrimSpace(string(out)) == "blob" {
			v.root, v.only = path.Dir(f.Path), path.Base(f.Path)
			if v.root == "." {
				v.root = ""
			}
		}
	}
	return v, ref, nil
}

func (v gitView) list() ([]string, error) {
	if v.only != "" {
		return []string{v.only}, nil
	}
	args := []string{"ls-tree", "-r", "-z", "--full-tree", "--format=%(objectmode) %(path)", v.commit}
	if v.root != "" {
		args = append(args, "--", v.root)
	}
	out, err := runGit(v.cache, args...)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, row := range strings.Split(string(out), "\x00") {
		mode, file, ok := strings.Cut(row, " ")
		if !ok || mode != "100644" && mode != "100755" {
			continue
		}
		if v.root != "" {
			file = strings.TrimPrefix(file, v.root+"/")
		}
		if hidden := slices.ContainsFunc(strings.Split(file, "/"), skipped); !hidden {
			names = append(names, file)
		}
	}
	slices.Sort(names)
	return names, nil
}

func (v gitView) read(name string) ([]byte, error) {
	if !validMember(name) {
		return nil, fmt.Errorf("unsafe feed path %q", name)
	}
	full := name
	if v.root != "" {
		full = v.root + "/" + name
	}
	data, err := runGit(v.cache, "cat-file", "blob", v.commit+":"+full)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, fs.ErrNotExist)
	}
	return data, nil
}

func (v gitView) local(string) string { return "" }

func (v gitView) parent() (view, string, bool) {
	if v.root == "" {
		return nil, "", false
	}
	up := path.Dir(v.root)
	if up == "." {
		up = ""
	}
	return gitView{cache: v.cache, commit: v.commit, root: up}, path.Base(v.root), true
}

// An opened feed at one revision. Ref and commit are empty for path feeds.
type openFeed struct {
	namedFeed
	view
	ref, commit string
}

func (n namedFeed) open(ref string) (openFeed, error) {
	if n.feed.Git == "" {
		if ref != "" {
			return openFeed{}, fmt.Errorf("--ref applies to git feeds only")
		}
		v, err := openPath(n.feed.Path)
		return openFeed{namedFeed: n, view: v}, err
	}
	v, ref, err := openGit(n.feed, ref)
	return openFeed{namedFeed: n, view: v, ref: ref, commit: v.commit}, err
}

// One LDL document found in a feed.
type feedEntry struct {
	Path         string   `json:"path"`
	SHA256       string   `json:"sha256"`
	ID           string   `json:"id,omitempty"`
	Version      string   `json:"version,omitempty"`
	Format       string   `json:"format"`
	Dependencies []string `json:"dependencies,omitempty"`
	data         []byte
}

func (e feedEntry) key() string {
	if e.ID != "" {
		return e.ID + "@" + e.Version
	}
	return e.Path
}

func describeDocument(name string, data []byte) (feedEntry, error) {
	raw, err := readTON(data)
	if err != nil {
		return feedEntry{}, err
	}
	var doc struct {
		Format       string `json:"format"`
		ID           any    `json:"id"`
		Version      any    `json:"version"`
		Dependencies []struct {
			ID      string `json:"id"`
			Version string `json:"version"`
		} `json:"dependencies"`
	}
	_ = json.Unmarshal(raw, &doc) // Profiles differ; keep only the fields that match.
	e := feedEntry{Path: name, SHA256: digest(data), Format: doc.Format, data: data}
	id, _ := doc.ID.(string)
	version, _ := doc.Version.(string)
	if identity.MatchString(id) && semver.MatchString(version) {
		e.ID, e.Version = id, version
		for _, d := range doc.Dependencies {
			e.Dependencies = append(e.Dependencies, d.ID+"@"+d.Version)
		}
	}
	return e, nil
}

type feedScan struct {
	entries  []feedEntry
	indexes  map[string]releaseIndex // folder ("" for the root) to its index
	rawIndex map[string][]byte
	invalid  int
	files    map[string]bool
}

func isDocument(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return (ext == ".ldl" || ext == ".ton") && path.Base(name) != "release.ldl"
}

// Look above the feed root for the index of an enclosing release. Keep
// only the members this feed serves, with paths relative to its root.
func (s *feedScan) enclosingRelease(v view, names []string) error {
	if _, ok := s.indexes[""]; ok {
		return nil
	}
	prefix := ""
	current := v
	for depth := 0; depth <= 6; depth++ {
		if depth > 0 {
			up, base, ok := current.parent()
			if !ok {
				return nil
			}
			current, prefix = up, path.Join(base, prefix)
		}
		data, err := current.read("release.ldl")
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		var r releaseIndex
		if decode(data, &r) != nil {
			return nil
		}
		rebased := r
		rebased.Members = nil
		for _, m := range r.Members {
			if rel, ok := strings.CutPrefix(m.Path, prefix+"/"); ok || prefix == "" {
				if prefix == "" {
					rel = m.Path
				}
				if slices.Contains(names, rel) {
					m.Path = rel
					rebased.Members = append(rebased.Members, m)
				}
			}
		}
		if len(rebased.Members) > 0 {
			s.indexes[""], s.rawIndex[""] = rebased, data
		}
		return nil
	}
	return nil
}

func scanFeed(v view) (feedScan, error) {
	s := feedScan{indexes: map[string]releaseIndex{}, rawIndex: map[string][]byte{}, files: map[string]bool{}}
	names, err := v.list()
	if err != nil {
		return s, err
	}
	for _, name := range names {
		s.files[name] = true
		if path.Base(name) == "release.ldl" {
			data, err := v.read(name)
			if err != nil {
				return s, err
			}
			var r releaseIndex
			if err := decode(data, &r); err != nil {
				return s, fmt.Errorf("%s: %w", name, err)
			}
			dir := path.Dir(name)
			if dir == "." {
				dir = ""
			}
			s.indexes[dir], s.rawIndex[dir] = r, data
			continue
		}
		if !isDocument(name) || !validMember(name) {
			continue
		}
		data, err := v.read(name)
		if err != nil {
			return s, err
		}
		e, err := describeDocument(name, data)
		if err != nil {
			s.invalid++
			continue
		}
		s.entries = append(s.entries, e)
	}
	return s, s.enclosingRelease(v, names)
}

// The release that contains a file is the nearest folder with an index.
func (s feedScan) release(name string) (string, releaseIndex, bool) {
	for dir := path.Dir(name); ; dir = path.Dir(dir) {
		key := dir
		if key == "." {
			key = ""
		}
		if r, ok := s.indexes[key]; ok {
			return key, r, true
		}
		if key == "" {
			return "", releaseIndex{}, false
		}
	}
}

// Check a release index against the files the feed actually serves.
func (s feedScan) verifyRelease(v view, dir string) error {
	r := s.indexes[dir]
	for _, m := range r.Members {
		name := m.Path
		if dir != "" {
			name = dir + "/" + m.Path
		}
		data, err := v.read(name)
		if err != nil {
			return fmt.Errorf("release %s@%s: missing member %s", r.ID, r.Version, m.Path)
		}
		if digest(data) != m.SHA256 {
			return fmt.Errorf("release %s@%s: SHA-256 mismatch for %s", r.ID, r.Version, m.Path)
		}
	}
	return nil
}

func (s feedScan) lookup(key string) (feedEntry, bool) {
	for _, e := range s.entries {
		if e.key() == key {
			return e, true
		}
	}
	return feedEntry{}, false
}

func compareVersions(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range 3 {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			return x - y
		}
	}
	return 0
}
