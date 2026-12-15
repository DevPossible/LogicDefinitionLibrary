package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type releaseMember struct {
	Path         string   `json:"path"`
	SHA256       string   `json:"sha256"`
	ID           string   `json:"id,omitempty"`
	Version      string   `json:"version,omitempty"`
	Dependencies []string `json:"dependencies,omitempty"`
}

// A release index lists every file in a release folder. Its membership
// digest uses the same ordered path and digest pairs as a bundle.
type releaseIndex struct {
	SpecVersion string          `json:"specVersion"`
	Format      string          `json:"format"`
	ID          string          `json:"id"`
	Version     string          `json:"version"`
	SHA256      string          `json:"sha256"`
	Members     []releaseMember `json:"members"`
}

func (r releaseIndex) checksum() string {
	var list [][2]string
	for _, m := range r.Members {
		list = append(list, [2]string{m.Path, m.SHA256})
	}
	return digest(encode(list))
}

func (r releaseIndex) validate() error {
	seen := map[string]bool{}
	for i, m := range r.Members {
		folded := strings.ToLower(m.Path)
		if !validMember(m.Path) || seen[folded] || m.Path == "release.ldl" {
			return fmt.Errorf("unsafe or duplicate member %q", m.Path)
		}
		if i > 0 && r.Members[i-1].Path >= m.Path {
			return fmt.Errorf("members must be sorted by path")
		}
		seen[folded] = true
		if (m.ID == "") != (m.Version == "") {
			return fmt.Errorf("member %s needs both id and version or neither", m.Path)
		}
	}
	if r.SHA256 != r.checksum() {
		return fmt.Errorf("membership digest mismatch")
	}
	return nil
}

func (r releaseIndex) member(name string) (releaseMember, bool) {
	for _, m := range r.Members {
		if m.Path == name {
			return m, true
		}
	}
	return releaseMember{}, false
}

// Build an index from the files in a folder. Hidden entries are excluded.
func buildIndex(dir, id, version string) (releaseIndex, error) {
	r := releaseIndex{SpecVersion: specUnkeyed, Format: releaseFormat, ID: id, Version: version}
	v := pathView{dir: dir}
	names, err := v.list()
	if err != nil {
		return r, err
	}
	for _, name := range names {
		if name == "release.ldl" {
			continue
		}
		if !validMember(name) {
			return r, fmt.Errorf("unsupported file name %q", name)
		}
		data, err := v.read(name)
		if err != nil {
			return r, err
		}
		m := releaseMember{Path: name, SHA256: digest(data)}
		if isDocument(name) {
			e, err := describeDocument(name, data)
			if err != nil {
				return r, fmt.Errorf("%s: %w", name, err)
			}
			m.ID, m.Version, m.Dependencies = e.ID, e.Version, e.Dependencies
		}
		r.Members = append(r.Members, m)
	}
	if len(r.Members) == 0 {
		return r, fmt.Errorf("no files in %s", dir)
	}
	r.SHA256 = r.checksum()
	return r, nil
}

func readIndex(dir string) (releaseIndex, []byte, error) {
	var r releaseIndex
	data, err := os.ReadFile(filepath.Join(dir, "release.ldl"))
	if err != nil {
		return r, nil, err
	}
	err = decode(data, &r)
	return r, data, err
}

// Bump levels, from no change to a breaking change.
const (
	bumpNone = iota
	bumpPatch
	bumpMinor
	bumpMajor
)

var bumpNames = []string{"none", "patch", "minor", "major"}

func parseBump(s string) (int, error) {
	if i := slices.Index(bumpNames, s); i > 0 {
		return i, nil
	}
	return 0, fmt.Errorf("expected major, minor or patch")
}

// The bump a version change declares. Before 1.0.0 a minor increase may
// break callers, as in Cargo, so it satisfies a required major bump.
func declaredBump(from, to string) int {
	if compareVersions(to, from) <= 0 {
		return -1
	}
	a, b := strings.Split(from, "."), strings.Split(to, ".")
	switch {
	case a[0] != b[0]:
		return bumpMajor
	case a[1] != b[1] && a[0] == "0":
		return bumpMajor
	case a[1] != b[1]:
		return bumpMinor
	}
	return bumpPatch
}

type docChange struct {
	Bump    string   `json:"bump"`
	Changes []string `json:"changes,omitempty"`
	Review  []string `json:"review,omitempty"`
	level   int
}

func (c *docChange) note(level int, text string) {
	c.level = max(c.level, level)
	c.Changes = append(c.Changes, text)
}

func sameJSON(a, b json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(a), bytes.TrimSpace(b))
}

// Classify a change between two versions of one document. Cases and
// signatures decide the bump. Wording changes need a human review.
func compareDocuments(old, new []byte) (c docChange) {
	defer func() { c.Bump = bumpNames[c.level] }()
	if bytes.Equal(old, new) {
		return c
	}
	var a, b library
	if decode(old, &a) != nil || decode(new, &b) != nil {
		c.note(bumpPatch, "content changed")
		c.Review = append(c.Review, "this profile has no automatic comparison; review the change")
		return c
	}
	if a.Operation != b.Operation {
		c.note(bumpMajor, fmt.Sprintf("signature changed from %q to %q", a.Operation, b.Operation))
	}
	for _, id := range sortedKeys(a.Rules) {
		if text, ok := b.Rules[id]; !ok {
			c.note(bumpMajor, "rule "+id+" removed")
		} else if text != a.Rules[id] {
			c.level = max(c.level, bumpPatch)
			c.Review = append(c.Review, "rule "+id+" wording changed")
		}
	}
	for _, id := range sortedKeys(b.Rules) {
		if _, ok := a.Rules[id]; !ok {
			c.note(bumpMinor, "rule "+id+" added")
		}
	}
	cases := map[string]example{}
	for _, x := range b.Cases {
		cases[x.ID] = x
	}
	for _, x := range a.Cases {
		y, ok := cases[x.ID]
		switch {
		case !ok:
			c.note(bumpMajor, "case "+x.ID+" removed")
		case !sameJSON(encode(x.Args), encode(y.Args)):
			c.note(bumpMajor, "case "+x.ID+" arguments changed")
		case !sameJSON(x.Result, y.Result) || !sameJSON(x.Error, y.Error):
			c.note(bumpMajor, "case "+x.ID+" expected outcome changed")
		}
		delete(cases, x.ID)
	}
	for _, x := range b.Cases {
		if _, ok := cases[x.ID]; ok {
			c.note(bumpMinor, "case "+x.ID+" added")
		}
	}
	deps := map[string]string{}
	for _, d := range a.Dependencies {
		deps[d.ID] = d.Version
	}
	for _, d := range b.Dependencies {
		prev, ok := deps[d.ID]
		switch {
		case !ok:
			c.note(bumpMinor, "dependency "+d.ID+"@"+d.Version+" added")
		case prev != d.Version:
			level := declaredBump(prev, d.Version)
			if level < 0 {
				level = declaredBump(d.Version, prev) // a downgrade reverses that bump
			}
			c.note(max(level, bumpPatch), fmt.Sprintf("dependency %s changed from %s to %s", d.ID, prev, d.Version))
		}
		delete(deps, d.ID)
	}
	for _, id := range sortedKeys(deps) {
		c.note(bumpMinor, "dependency "+id+" removed")
	}
	// New resource needs require new consumer grants.
	if !sameJSON(encode(a.Requires), encode(b.Requires)) || !sameJSON(encode(a.Access), encode(b.Access)) {
		c.note(bumpMajor, "required resources or access changed")
	}
	if !slices.Equal(a.Calls, b.Calls) {
		c.level = max(c.level, bumpPatch)
		c.Review = append(c.Review, fmt.Sprintf("calls changed from %v to %v", a.Calls, b.Calls))
	}
	if c.level == bumpNone {
		c.note(bumpPatch, "comments or metadata changed")
	} else if len(c.Changes) == 0 {
		c.Changes = append(c.Changes, "review the listed changes")
	}
	return c
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

type memberCheck struct {
	Path     string `json:"path"`
	ID       string `json:"id,omitempty"`
	From     string `json:"from,omitempty"`
	To       string `json:"to,omitempty"`
	Required string `json:"required"`
	Declared string `json:"declared,omitempty"`
	docChange
	Problem string `json:"problem,omitempty"`
}

type releaseReport struct {
	Release  string        `json:"release"`
	Previous string        `json:"previous,omitempty"`
	Required string        `json:"required"`
	Declared string        `json:"declared,omitempty"`
	Members  []memberCheck `json:"members,omitempty"`
	Problems []string      `json:"problems,omitempty"`
}

// Compare a release with its predecessor. Members match by document
// identity when they have one, otherwise by path.
func compareReleases(cur, prev releaseIndex, curRead, prevRead func(string) ([]byte, error)) (releaseReport, error) {
	rep := releaseReport{Release: cur.ID + "@" + cur.Version, Previous: prev.ID + "@" + prev.Version}
	if cur.ID != prev.ID {
		return rep, fmt.Errorf("release %s does not follow %s", cur.ID, prev.ID)
	}
	key := func(m releaseMember) string {
		if m.ID != "" {
			return m.ID
		}
		return m.Path
	}
	before := map[string]releaseMember{}
	for _, m := range prev.Members {
		before[key(m)] = m
	}
	level := bumpNone
	for _, m := range cur.Members {
		check := memberCheck{Path: m.Path, ID: m.ID, To: m.Version}
		old, ok := before[key(m)]
		delete(before, key(m))
		switch {
		case !ok:
			check.docChange = docChange{level: bumpMinor, Changes: []string{"member added"}}
		case old.SHA256 == m.SHA256:
			if old.Version != m.Version {
				check.Problem = "unchanged bytes under a new version"
			}
		default:
			a, err := prevRead(old.Path)
			if err != nil {
				return rep, err
			}
			b, err := curRead(m.Path)
			if err != nil {
				return rep, err
			}
			check.From = old.Version
			check.docChange = compareDocuments(a, b)
			if m.ID != "" {
				declared := declaredBump(old.Version, m.Version)
				if declared < 0 {
					check.Problem = fmt.Sprintf("changed bytes need a version above %s", old.Version)
				} else if declared < check.level {
					check.Problem = fmt.Sprintf("needs a %s bump", bumpNames[check.level])
				}
				if declared >= 0 {
					check.Declared = bumpNames[declared]
				}
			}
		}
		check.Bump, check.Required = bumpNames[check.level], bumpNames[check.level]
		level = max(level, check.level)
		if check.Problem != "" {
			rep.Problems = append(rep.Problems, m.Path+": "+check.Problem)
		}
		if check.level > bumpNone || check.Problem != "" {
			rep.Members = append(rep.Members, check)
		}
	}
	for _, k := range sortedKeys(before) {
		m := before[k]
		rep.Members = append(rep.Members, memberCheck{Path: m.Path, ID: m.ID, From: m.Version, Required: "major", docChange: docChange{Bump: "major", Changes: []string{"member removed"}, level: bumpMajor}})
		level = bumpMajor
	}
	rep.Required = bumpNames[level]
	declared := declaredBump(prev.Version, cur.Version)
	switch {
	case declared < 0:
		rep.Problems = append(rep.Problems, fmt.Sprintf("release version must be above %s", prev.Version))
	case declared < level:
		rep.Problems = append(rep.Problems, fmt.Sprintf("release needs a %s bump from %s", bumpNames[level], prev.Version))
	}
	if declared >= 0 {
		rep.Declared = bumpNames[declared]
	}
	return rep, nil
}

const releaseUsage = `usage:
  ldl release index FOLDER [--id OWNER/NAME --version X.Y.Z] [--apply]
  ldl release check FOLDER [--previous FOLDER | --previous git+URL --ref REF [--subpath PATH]]
  ldl release publish FOLDER --to FOLDER [--apply]`

func releaseCommand(out io.Writer, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("%s", releaseUsage)
	}
	f := flag.NewFlagSet("release", flag.ContinueOnError)
	id := f.String("id", "", "release identity")
	version := f.String("version", "", "release version")
	previous := f.String("previous", "", "previous release location")
	ref := f.String("ref", "", "git ref of the previous release")
	subpath := f.String("subpath", "", "folder of the previous release in its repository")
	to := f.String("to", "", "path feed to publish into")
	apply := f.Bool("apply", false, "write the change")
	inputs, err := parseInputs(f, args[1:])
	if err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, releaseUsage)
		return err
	}
	if err != nil {
		return err
	}
	if len(inputs) != 1 {
		return fmt.Errorf("%s", releaseUsage)
	}
	dir, err := filepath.Abs(inputs[0])
	if err != nil {
		return err
	}
	set := map[string]bool{}
	f.Visit(func(x *flag.Flag) { set[x.Name] = true })
	allowed := map[string][]string{"index": {"id", "version", "apply"}, "check": {"previous", "ref", "subpath"}, "publish": {"to", "apply"}}
	options, ok := allowed[args[0]]
	if !ok {
		return fmt.Errorf("%s", releaseUsage)
	}
	for k := range set {
		if !slices.Contains(options, k) {
			return fmt.Errorf("--%s does not apply to release %s", k, args[0])
		}
	}
	switch args[0] {
	case "index":
		return releaseIndexCommand(out, dir, *id, *version, *apply)
	case "check":
		return releaseCheckCommand(out, dir, *previous, *ref, *subpath)
	}
	return releasePublish(out, dir, *to, *apply)
}

func releaseIndexCommand(out io.Writer, dir, id, version string, apply bool) error {
	existing, _, err := readIndex(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if id == "" {
		id = existing.ID
	}
	if version == "" {
		version = existing.Version
	}
	if !identity.MatchString(id) || !semver.MatchString(version) {
		return fmt.Errorf("give --id owner/name and --version X.Y.Z for a new release")
	}
	r, err := buildIndex(dir, id, version)
	if err != nil {
		return err
	}
	data := encode(r)
	if _, err := readTON(data); err != nil {
		return err
	}
	if !apply {
		if _, err := out.Write(data); err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, "Preview only. Re-run with --apply to write release.ldl.")
		return err
	}
	file := filepath.Join(dir, "release.ldl")
	tmp, err := os.CreateTemp(dir, ".ldl-release-*")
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
	if err := os.Rename(tmp.Name(), file); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Wrote %s for %s@%s with %d members, sha256 %s\n", displayPath(file), id, version, len(r.Members), digest(data))
	return err
}

// The index must describe exactly the files in the folder.
func currentIndex(dir string) (releaseIndex, []byte, error) {
	r, data, err := readIndex(dir)
	if err != nil {
		return r, nil, fmt.Errorf("read release index: %w", err)
	}
	fresh, err := buildIndex(dir, r.ID, r.Version)
	if err != nil {
		return r, nil, err
	}
	if fresh.SHA256 != r.SHA256 || !bytes.Equal(encode(fresh.Members), encode(r.Members)) {
		return r, nil, fmt.Errorf("release.ldl does not match the folder; run ldl release index %s --apply", dir)
	}
	return r, data, nil
}

func releaseCheckCommand(out io.Writer, dir, previous, ref, subpath string) error {
	cur, data, err := currentIndex(dir)
	if err != nil {
		return err
	}
	if previous == "" {
		_, err = fmt.Fprintf(out, "release check OK: %s@%s, %d members, sha256 %s\n", cur.ID, cur.Version, len(cur.Members), digest(data))
		return err
	}
	loc, err := parseLocation(previous, ref, subpath)
	if err != nil {
		return err
	}
	if loc.Git != "" && ref == "" {
		return fmt.Errorf("give --ref for the previous release")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	opened, err := namedFeed{name: "previous", feed: loc.anchored(cwd)}.open(ref)
	if err != nil {
		return err
	}
	raw, err := opened.read("release.ldl")
	if err != nil {
		return fmt.Errorf("previous release has no release.ldl: %w", err)
	}
	var prev releaseIndex
	if err := decode(raw, &prev); err != nil {
		return fmt.Errorf("previous release.ldl: %w", err)
	}
	curView := pathView{dir: dir}
	rep, err := compareReleases(cur, prev, curView.read, opened.read)
	if err != nil {
		return err
	}
	if _, err := out.Write(encode(rep)); err != nil {
		return err
	}
	if len(rep.Problems) > 0 {
		return fmt.Errorf("release check failed: %s", strings.Join(rep.Problems, "; "))
	}
	return nil
}

// Copy a checked release folder to FEED/owner/name/version. Never replace
// a published version.
func releasePublish(out io.Writer, dir, to string, apply bool) error {
	if to == "" {
		return fmt.Errorf("give --to FOLDER; tag a git repository to publish there")
	}
	if strings.HasPrefix(to, "git+") {
		return fmt.Errorf("publish to git by committing the folder and tagging vX.Y.Z")
	}
	r, _, err := currentIndex(dir)
	if err != nil {
		return err
	}
	base, err := filepath.Abs(to)
	if err != nil {
		return err
	}
	if err := checkDirectory(base); err != nil {
		return err
	}
	dest := filepath.Join(base, filepath.FromSlash(r.ID), r.Version)
	if _, err := os.Lstat(dest); err == nil {
		return fmt.Errorf("%s@%s is already published at %s", r.ID, r.Version, displayPath(dest))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if !apply {
		_, err = fmt.Fprintf(out, "Would publish %s@%s (%d files) to %s\nPreview only. Re-run with --apply.\n", r.ID, r.Version, len(r.Members)+1, displayPath(dest))
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dest), ".ldl-publish-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	src := pathView{dir: dir}
	for _, name := range append([]string{"release.ldl"}, memberPaths(r)...) {
		data, err := src.read(name)
		if err != nil {
			return err
		}
		target := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0644); err != nil {
			return err
		}
	}
	// Recheck the staged copy so a change during the copy cannot publish.
	if _, _, err := currentIndex(tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return fmt.Errorf("publish %s: %w", displayPath(dest), err)
	}
	_, err = fmt.Fprintf(out, "Published %s@%s to %s\n", r.ID, r.Version, displayPath(dest))
	return err
}

func memberPaths(r releaseIndex) []string {
	var names []string
	for _, m := range r.Members {
		names = append(names, m.Path)
	}
	return names
}
