package cli

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// One row of an update check. Status is current, update, changed, moved,
// or missing.
type outdatedRow struct {
	Reference string     `json:"reference"`
	Path      string     `json:"path"`
	Feed      string     `json:"feed"`
	Current   string     `json:"current,omitempty"`
	Latest    string     `json:"latest,omitempty"`
	Ref       string     `json:"ref,omitempty"`
	LatestRef string     `json:"latestRef,omitempty"`
	Status    string     `json:"status"`
	Change    *docChange `json:"change,omitempty"`
	Selected  *bool      `json:"selected,omitempty"`
	Problem   string     `json:"problem,omitempty"`
	index     int
	entry     feedEntry
	opened    openFeed
	scan      feedScan
}

type scanned struct {
	opened openFeed
	scan   feedScan
}

// Open each feed revision once for all references that use it.
type feedCache struct {
	p    *projectFile
	open map[string]scanned
}

func (c *feedCache) get(label, ref string) (scanned, error) {
	key := label + "\x00" + ref
	if s, ok := c.open[key]; ok {
		return s, nil
	}
	nf, err := c.p.feed(label)
	if err != nil {
		return scanned{}, err
	}
	opened, err := nf.open(ref)
	if err != nil {
		return scanned{}, err
	}
	scan, err := scanFeed(opened)
	if err != nil {
		return scanned{}, err
	}
	c.open[key] = scanned{opened, scan}
	return c.open[key], nil
}

// Selected references are reachable from a root; others cannot change
// generated code.
func (p *projectFile) selectedKeys() map[string]bool {
	if len(p.m.Roots) == 0 {
		return nil
	}
	g, err := resolve(p.file, "")
	if err != nil {
		return nil
	}
	keys := map[string]bool{}
	for _, n := range g.Nodes {
		key, _, _ := strings.Cut(n.Key, "#")
		keys[key] = true
	}
	return keys
}

// Find the newest candidate for every reference that came from a feed.
// For a path feed --to names a document version. For a git feed it names
// the release tag version and --ref names a tag directly.
func (p *projectFile) candidates(only, to, ref string) ([]outdatedRow, error) {
	cache := &feedCache{p: p, open: map[string]scanned{}}
	selected := p.selectedKeys()
	var rows []outdatedRow
	for i, r := range p.m.References {
		if r.Feed == "" || only != "" && i != p.find(only) {
			continue
		}
		row := outdatedRow{Reference: r.label(), Path: r.Path, Feed: r.Feed, Current: r.Version, Ref: r.Ref, Status: "current", index: i}
		if selected != nil {
			sel := selected[r.key()]
			row.Selected = &sel
		}
		if r.Commit == "" && ref != "" {
			return nil, fmt.Errorf("--ref applies to git feeds only; %s comes from a path feed", r.label())
		}
		target, branch := "", false
		if r.Commit != "" {
			cur, err := cache.get(r.Feed, r.Ref)
			if err != nil {
				return nil, err
			}
			if cur.opened.commit != r.Commit {
				switch {
				case ref != "" || to != "":
					// An explicit target replaces the moved ref.
				case !gitIsTag(cur.opened.view.(gitView).cache, r.Ref):
					// A branch moves on. Its new commit is the candidate.
					target, branch = r.Ref, true
				default:
					row.Status, row.Problem = "moved", fmt.Sprintf("%s now resolves to %s, not the pinned %s", r.Ref, cur.opened.commit[:12], r.Commit[:12])
					rows = append(rows, row)
					continue
				}
			}
			if !branch {
				if target, err = p.newerTag(cur.opened, r.Ref, to, ref); err != nil {
					return nil, err
				}
				if target == "" {
					rows = append(rows, row)
					continue
				}
			}
		}
		s, err := cache.get(r.Feed, target)
		if err != nil {
			return nil, err
		}
		row.opened, row.scan, row.LatestRef = s.opened, s.scan, s.opened.ref
		// On a moved branch an unchanged document stays current at its commit.
		best, ok := s.scan.newest(r, to, target != "")
		if !ok {
			if _, still := s.scan.lookup(r.key()); !still && r.ID != "" || r.ID == "" && !s.scan.files[r.Source] {
				row.Status, row.Problem = "missing", "the feed no longer serves this document"
			}
			rows = append(rows, row)
			continue
		}
		old, err := os.ReadFile(filepath.Join(p.dir, filepath.FromSlash(r.Path)))
		if err != nil {
			return nil, err
		}
		change := compareDocuments(old, best.data)
		row.entry, row.Latest, row.Change = best, best.Version, &change
		row.Status = "update"
		if r.ID == "" {
			row.Status = "changed"
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// The newest release tag after ref with the same prefix, or the tag that
// --to or --ref names.
func (p *projectFile) newerTag(opened openFeed, ref, to, explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	cache := opened.view.(gitView).cache
	prefix, current, ok := tagVersion(ref)
	if !ok && to == "" {
		return "", nil
	}
	tags, err := gitTags(cache, prefix)
	if err != nil {
		return "", err
	}
	for i := len(tags) - 1; i >= 0; i-- {
		t := tags[i]
		if to != "" {
			if t.version == to {
				return t.tag, nil
			}
			continue
		}
		if compareVersions(t.version, current) > 0 {
			return t.tag, nil
		}
		break
	}
	if to != "" {
		return "", fmt.Errorf("no tag %s%s or %sv%s in the feed", prefix, to, prefix, to)
	}
	return "", nil
}

// The newest document that replaces r: the highest version with the same
// identity, or new bytes at the same source path for an unversioned file.
func (s feedScan) newest(r reference, to string, moved bool) (feedEntry, bool) {
	var best feedEntry
	found := false
	for _, e := range s.entries {
		switch {
		case r.ID == "":
			if e.Path == r.Source && (e.SHA256 != r.SHA256) {
				return e, true
			}
		case e.ID != r.ID:
		case to != "" && !moved:
			if e.Version == to && e.Version != r.Version {
				return e, true
			}
		case compareVersions(e.Version, r.Version) > 0 && (!found || compareVersions(e.Version, best.Version) > 0):
			best, found = e, true
		}
	}
	return best, found
}

func referenceOutdated(out io.Writer, o projectOptions) error {
	if err := expectInputs(o, 0, 0, "reference outdated"); err != nil {
		return err
	}
	failOn := 0
	if o.failOn != "" {
		level, err := parseBump(o.failOn)
		if err != nil {
			return err
		}
		failOn = level
	}
	p, err := loadProject(o.manifest, false)
	if err != nil {
		return err
	}
	rows, err := p.candidates("", "", "")
	if err != nil {
		return err
	}
	worst, problems := bumpNone, 0
	for _, r := range rows {
		if r.Change != nil {
			worst = max(worst, r.Change.level)
		}
		if r.Problem != "" {
			problems++
		}
	}
	if o.json {
		if _, err := out.Write(encode(rows)); err != nil {
			return err
		}
	} else {
		for _, r := range rows {
			line := fmt.Sprintf("%-32s %-8s", r.Reference, r.Status)
			if r.Latest != "" || r.LatestRef != "" && r.LatestRef != r.Ref {
				line += " -> " + strings.Trim(r.Latest+" "+r.LatestRef, " ")
			}
			if r.Change != nil {
				line += " (" + r.Change.Bump + ")"
			}
			if r.Selected != nil && r.Change != nil {
				if *r.Selected {
					line += " selected: regenerate"
				} else {
					line += " not selected"
				}
			}
			if r.Problem != "" {
				line += " " + r.Problem
			}
			fmt.Fprintln(out, line)
		}
		if len(rows) == 0 {
			fmt.Fprintln(out, "No references come from a feed.")
		}
	}
	if problems > 0 {
		return fmt.Errorf("%d references no longer match their feed", problems)
	}
	if failOn > 0 && worst >= failOn {
		return fmt.Errorf("updates at or above %s are available", bumpNames[failOn])
	}
	return nil
}

func referenceUpdate(out io.Writer, o projectOptions) error {
	if err := expectInputs(o, 0, 1, "reference update [ID|PATH]"); err != nil {
		return err
	}
	if o.to != "" && !semver.MatchString(o.to) {
		return fmt.Errorf("--to needs X.Y.Z")
	}
	p, err := loadProject(o.manifest, false)
	if err != nil {
		return err
	}
	only := ""
	if len(o.inputs) == 1 {
		only = o.inputs[0]
		if p.find(only) < 0 {
			return fmt.Errorf("no reference %s", only)
		}
	} else if o.to != "" || o.ref != "" {
		return fmt.Errorf("--to and --ref need one reference")
	}
	rows, err := p.candidates(only, o.to, o.ref)
	if err != nil {
		return err
	}
	pl := &plan{Manifest: p.file}
	updated := map[string]string{} // id to new version
	var picked []outdatedRow
	for _, row := range rows {
		switch row.Status {
		case "moved", "missing":
			return fmt.Errorf("%s: %s", row.Reference, row.Problem)
		case "update", "changed":
			picked = append(picked, row)
			if row.entry.ID != "" {
				updated[row.entry.ID] = row.entry.Version
			}
		}
	}
	if err := p.checkDependents(picked, updated); err != nil {
		return err
	}
	checked := map[string]bool{}
	for _, row := range picked {
		old := p.m.References[row.index]
		next := reference{ID: row.entry.ID, Version: row.entry.Version, SHA256: row.entry.SHA256, Feed: old.Feed, Source: row.entry.Path, Ref: row.opened.ref, Commit: row.opened.commit}
		copied := old.Copied
		if copied {
			base := strings.TrimSuffix(old.Path, old.Source)
			if base == old.Path {
				base = path.Join("ldl", old.Feed) + "/"
			}
			next.Path = base + row.entry.Path
		} else if next.Path, copied, err = p.placement(row.opened, row.entry.Path, "ldl"); err != nil {
			return err
		}
		next.Copied = copied
		if err := attachRelease(&next, row.scan, row.opened, checked); err != nil {
			return err
		}
		for _, dep := range row.entry.Dependencies {
			id, version, _ := strings.Cut(dep, "@")
			j := p.find(id)
			switch {
			case updated[id] == version:
			case j >= 0 && p.m.References[j].Version == version:
			case j >= 0:
				return fmt.Errorf("%s needs %s but the project pins %s; update %s too", next.label(), dep, p.m.References[j].label(), id)
			default:
				return fmt.Errorf("%s needs %s, which is not referenced; add it first", next.label(), dep)
			}
		}
		prev := old
		pl.References = append(pl.References, planned{Reference: next, Previous: &prev, Reason: row.Change.Bump + " change", Copy: copied, Change: row.Change, Selected: row.Selected})
		if copied {
			action, expect := "copy", ""
			if next.Path == old.Path {
				action, expect = "replace", old.SHA256
			}
			pl.file(fileChange{Path: next.Path, Action: action, expect: expect, data: row.entry.data})
		}
		if old.Copied && next.Path != old.Path {
			pl.file(fileChange{Path: old.Path, Action: "delete", expect: old.SHA256})
		}
		p.m.References[row.index] = next
	}
	if len(pl.References) == 0 {
		_, err = fmt.Fprintln(out, "Every reference is current.")
		return err
	}
	for i, root := range p.m.Roots {
		key, op, _ := strings.Cut(root, "#")
		id, version, _ := strings.Cut(key, "@")
		if v, ok := updated[id]; ok && v != version {
			p.m.Roots[i] = id + "@" + v + "#" + op
			pl.Roots = append(pl.Roots, root+" -> "+p.m.Roots[i])
		}
	}
	if err := p.applyPlan(out, pl, o); err != nil {
		return err
	}
	if o.apply && len(p.m.Roots) > 0 {
		if _, err := resolve(p.file, ""); err != nil {
			return fmt.Errorf("updated, but the selection no longer resolves: %w", err)
		}
	}
	return nil
}

func gitIsTag(cache, ref string) bool {
	_, err := runGit(cache, "rev-parse", "--verify", "--quiet", "--end-of-options", "refs/tags/"+ref)
	return err == nil
}

// Refuse an update that leaves another reference pinned to a version
// that is no longer present. Roots are rewritten with the update.
func (p *projectFile) checkDependents(picked []outdatedRow, updated map[string]string) error {
	next := map[int]feedEntry{}
	for _, row := range picked {
		next[row.index] = row.entry
	}
	for _, row := range picked {
		old := p.m.References[row.index]
		if old.ID == "" || updated[old.ID] == old.Version {
			continue
		}
		for j, r := range p.m.References {
			deps := []string(nil)
			if e, ok := next[j]; ok {
				deps = e.Dependencies
			} else {
				data, err := os.ReadFile(filepath.Join(p.dir, filepath.FromSlash(r.Path)))
				if err != nil {
					continue
				}
				e, err := describeDocument(r.Path, data)
				if err != nil {
					continue
				}
				deps = e.Dependencies
			}
			if slices.Contains(deps, old.key()) {
				return fmt.Errorf("%s still needs %s; update both in one command or update %s first", r.label(), old.label(), r.label())
			}
		}
	}
	return nil
}

type verifyRow struct {
	Reference string `json:"reference"`
	Path      string `json:"path"`
	Status    string `json:"status"`
	Problem   string `json:"problem,omitempty"`
}

// Check pins against local bytes, then against the feeds they came from.
func referenceVerify(out io.Writer, o projectOptions) error {
	if err := expectInputs(o, 0, 0, "reference verify"); err != nil {
		return err
	}
	p, err := loadProject(o.manifest, false)
	if err != nil {
		return err
	}
	cache := &feedCache{p: p, open: map[string]scanned{}}
	var rows []verifyRow
	failed := 0
	for _, r := range p.m.References {
		row := verifyRow{Reference: r.label(), Path: r.Path, Status: "ok"}
		problem := func() string {
			data, err := os.ReadFile(filepath.Join(p.dir, filepath.FromSlash(r.Path)))
			if err != nil {
				return err.Error()
			}
			if digest(data) != r.SHA256 {
				return "the local file does not match its pin"
			}
			if r.Feed == "" {
				return ""
			}
			if r.Commit != "" {
				now, err := cache.get(r.Feed, r.Ref)
				if err != nil {
					return err.Error()
				}
				// A release tag must not move. A branch may; its pinned commit still must serve the bytes.
				if now.opened.commit != r.Commit && gitIsTag(now.opened.view.(gitView).cache, r.Ref) {
					return fmt.Sprintf("%s moved from %s to %s", r.Ref, r.Commit[:12], now.opened.commit[:12])
				}
			}
			s, err := cache.get(r.Feed, r.Commit)
			if err != nil {
				return err.Error()
			}
			served, err := s.opened.read(r.Source)
			if err != nil {
				return "the feed no longer serves " + r.Source
			}
			if digest(served) != r.SHA256 {
				return "the feed now serves different bytes for " + r.Source
			}
			if r.Release != "" {
				dir, _, ok := s.scan.release(r.Source)
				if !ok || digest(s.scan.rawIndex[dir]) != r.ReleaseSHA256 {
					return "the release index for " + r.Release + " changed"
				}
				if err := s.scan.verifyRelease(s.opened, dir); err != nil {
					return err.Error()
				}
			}
			return ""
		}()
		if problem != "" {
			row.Status, row.Problem = "failed", problem
			failed++
		}
		rows = append(rows, row)
	}
	if o.json {
		if _, err := out.Write(encode(rows)); err != nil {
			return err
		}
	} else {
		for _, r := range rows {
			fmt.Fprintf(out, "%-32s %s %s\n", r.Reference, r.Status, r.Problem)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d references failed verification", failed, len(rows))
	}
	if !o.json {
		_, err = fmt.Fprintf(out, "verify OK: %d references\n", len(rows))
	}
	return err
}
