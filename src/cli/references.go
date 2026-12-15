package cli

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const projectUsage = `usage:
  ldl project feed add NAME (PATH | git+URL [--ref REF] [--subpath PATH]) [--user] [--apply]
  ldl project feed list
  ldl project feed remove NAME [--user] [--apply]
  ldl project reference add FEED [--select PATH ...] [--all | --browse] [--ref REF]
      [--dir DIR] [--release-sha256 HASH] [--no-deps] [--apply]
  ldl project reference add LOCATION --feed NAME [same options]
  ldl project reference list
  ldl project reference remove ID|PATH [--apply]
  ldl project reference outdated [--fail-on major|minor|patch]
  ldl project reference update [ID|PATH] [--to X.Y.Z] [--ref REF] [--apply]
  ldl project reference verify
Every command accepts --manifest FILE (default project.ldl) and --json.
Only reference add, outdated, update and verify read feeds.`

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(s string) error { *m = append(*m, s); return nil }

type projectOptions struct {
	manifest, feedName, ref, subpath, dir, releaseSHA, to, failOn string
	selects                                                       multiFlag
	all, browse, apply, user, noDeps, json                        bool
	inputs                                                        []string
}

func projectCommand(in io.Reader, out io.Writer, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("%s", projectUsage)
	}
	group, action := args[0], args[1]
	var o projectOptions
	f := flag.NewFlagSet("project", flag.ContinueOnError)
	f.StringVar(&o.manifest, "manifest", "project.ldl", "project manifest")
	f.BoolVar(&o.json, "json", false, "print JSON")
	f.BoolVar(&o.apply, "apply", false, "write the change")
	f.StringVar(&o.feedName, "feed", "", "name for a new feed")
	f.StringVar(&o.ref, "ref", "", "git ref")
	f.StringVar(&o.subpath, "subpath", "", "folder or file inside a git repository")
	f.StringVar(&o.dir, "dir", "ldl", "project folder for copied references")
	f.StringVar(&o.releaseSHA, "release-sha256", "", "expected release index digest")
	f.StringVar(&o.to, "to", "", "version to update to")
	f.StringVar(&o.failOn, "fail-on", "", "fail at this bump or above")
	f.Var(&o.selects, "select", "file or folder in the feed")
	f.BoolVar(&o.all, "all", false, "select every document")
	f.BoolVar(&o.browse, "browse", false, "choose documents interactively")
	f.BoolVar(&o.user, "user", false, "change the personal feed overrides")
	f.BoolVar(&o.noDeps, "no-deps", false, "report missing dependencies instead of adding them")
	inputs, err := parseInputs(f, args[2:])
	if err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, projectUsage)
		return err
	}
	if err != nil {
		return err
	}
	o.inputs = inputs
	set := map[string]bool{}
	f.Visit(func(x *flag.Flag) { set[x.Name] = true })
	common := []string{"manifest", "json"}
	allowed := map[string][]string{
		"feed add":           {"ref", "subpath", "user", "apply"},
		"feed list":          {},
		"feed remove":        {"user", "apply"},
		"reference add":      {"feed", "select", "all", "browse", "ref", "subpath", "dir", "release-sha256", "no-deps", "apply"},
		"reference list":     {},
		"reference remove":   {"apply"},
		"reference outdated": {"fail-on"},
		"reference update":   {"to", "ref", "apply"},
		"reference verify":   {},
	}
	command := group + " " + action
	options, ok := allowed[command]
	if !ok {
		return fmt.Errorf("%s", projectUsage)
	}
	for k := range set {
		if !slices.Contains(options, k) && !slices.Contains(common, k) {
			return fmt.Errorf("--%s does not apply to project %s", k, command)
		}
	}
	switch command {
	case "feed add":
		return feedAdd(out, o)
	case "feed list":
		return feedList(out, o)
	case "feed remove":
		return feedRemove(out, o)
	case "reference add":
		return referenceAdd(in, out, o)
	case "reference list":
		return referenceList(out, o)
	case "reference remove":
		return referenceRemove(out, o)
	case "reference outdated":
		return referenceOutdated(out, o)
	case "reference update":
		return referenceUpdate(out, o)
	}
	return referenceVerify(out, o)
}

func expectInputs(o projectOptions, min, max int, usage string) error {
	if len(o.inputs) < min || len(o.inputs) > max {
		return fmt.Errorf("usage: ldl project %s", usage)
	}
	return nil
}

func preview(out io.Writer, apply bool) error {
	if apply {
		return nil
	}
	_, err := fmt.Fprintln(out, "Preview only. Re-run with --apply to write.")
	return err
}

// ---- feeds ----

func writeOverrides(file string, o feedOverrides) error {
	data := encode(o)
	if _, err := readTON(data); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".ldl-feeds-*")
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
	return os.Rename(tmp.Name(), file)
}

func feedAdd(out io.Writer, o projectOptions) error {
	if err := expectInputs(o, 2, 2, "feed add NAME LOCATION"); err != nil {
		return err
	}
	label := o.inputs[0]
	f, err := parseLocation(o.inputs[1], o.ref, o.subpath)
	if err != nil {
		return err
	}
	if err := f.validate(label); err != nil {
		return err
	}
	if o.user {
		file, overrides, err := readOverrides()
		if err != nil {
			return err
		}
		if _, ok := overrides.Feeds[label]; ok {
			return fmt.Errorf("override %s already exists in %s; remove it first", label, file)
		}
		fmt.Fprintf(out, "Override feed %s -> %s in %s\n", label, f.describe(), displayPath(file))
		if !o.apply {
			return preview(out, false)
		}
		overrides.Feeds[label] = f
		return writeOverrides(file, overrides)
	}
	p, err := loadProject(o.manifest, true)
	if err != nil {
		return err
	}
	if _, ok := p.m.Feeds[label]; ok {
		return fmt.Errorf("feed %s already exists; remove it first", label)
	}
	if f.Git == "" && !filepath.IsAbs(f.Path) {
		f.Path = filepath.ToSlash(f.Path)
	}
	fmt.Fprintf(out, "Add feed %s -> %s to %s\n", label, f.describe(), displayPath(p.file))
	if !o.apply {
		return preview(out, false)
	}
	if p.m.Feeds == nil {
		p.m.Feeds = map[string]feed{}
	}
	p.m.Feeds[label] = f
	return p.save()
}

func feedList(out io.Writer, o projectOptions) error {
	if err := expectInputs(o, 0, 0, "feed list"); err != nil {
		return err
	}
	p, err := loadProject(o.manifest, false)
	if err != nil {
		return err
	}
	file, overrides, err := readOverrides()
	if err != nil {
		return err
	}
	type row struct {
		Name     string `json:"name"`
		Location string `json:"location"`
		Ref      string `json:"ref,omitempty"`
		Origin   string `json:"origin"`
		Project  string `json:"project,omitempty"`
	}
	var rows []row
	names := sortedKeys(p.m.Feeds)
	for _, label := range sortedKeys(overrides.Feeds) {
		if !slices.Contains(names, label) {
			names = append(names, label)
		}
	}
	for _, label := range names {
		f, inProject := p.m.Feeds[label]
		r := row{Name: label, Location: f.describe(), Ref: f.Ref, Origin: "project"}
		if v, ok := overrides.Feeds[label]; ok {
			r = row{Name: label, Location: v.describe(), Ref: v.Ref, Origin: file}
			if inProject {
				r.Project = f.describe()
			}
		}
		rows = append(rows, r)
	}
	if o.json {
		_, err = out.Write(encode(rows))
		return err
	}
	if len(rows) == 0 {
		_, err = fmt.Fprintln(out, "No feeds.")
		return err
	}
	for _, r := range rows {
		line := fmt.Sprintf("%-16s %s", r.Name, displayPath(r.Location))
		if r.Ref != "" {
			line += " @ " + r.Ref
		}
		if r.Origin != "project" {
			line += "  (override from " + displayPath(r.Origin) + ")"
		}
		fmt.Fprintln(out, line)
	}
	return nil
}

func feedRemove(out io.Writer, o projectOptions) error {
	if err := expectInputs(o, 1, 1, "feed remove NAME"); err != nil {
		return err
	}
	label := o.inputs[0]
	if o.user {
		file, overrides, err := readOverrides()
		if err != nil {
			return err
		}
		if _, ok := overrides.Feeds[label]; !ok {
			return fmt.Errorf("no override %s in %s", label, file)
		}
		fmt.Fprintf(out, "Remove override %s from %s\n", label, displayPath(file))
		if !o.apply {
			return preview(out, false)
		}
		delete(overrides.Feeds, label)
		return writeOverrides(file, overrides)
	}
	p, err := loadProject(o.manifest, false)
	if err != nil {
		return err
	}
	if _, ok := p.m.Feeds[label]; !ok {
		return fmt.Errorf("unknown feed %s", label)
	}
	for _, r := range p.m.References {
		if r.Feed == label {
			return fmt.Errorf("feed %s is used by %s; remove that reference first", label, r.label())
		}
	}
	fmt.Fprintf(out, "Remove feed %s from %s\n", label, displayPath(p.file))
	if !o.apply {
		return preview(out, false)
	}
	delete(p.m.Feeds, label)
	return p.save()
}

// ---- planning file changes ----

type fileChange struct {
	Path   string `json:"path"`
	Action string `json:"action"` // copy, replace or delete
	expect string // digest of the file being replaced or deleted
	data   []byte
}

type planned struct {
	Reference reference  `json:"reference"`
	Previous  *reference `json:"previous,omitempty"`
	Reason    string     `json:"reason"`
	Copy      bool       `json:"copy"`
	Change    *docChange `json:"change,omitempty"`
	Selected  *bool      `json:"selected,omitempty"`
}

type plan struct {
	Manifest   string       `json:"manifest"`
	Feed       string       `json:"feed,omitempty"`
	Location   string       `json:"location,omitempty"`
	Ref        string       `json:"ref,omitempty"`
	Commit     string       `json:"commit,omitempty"`
	References []planned    `json:"references"`
	Files      []fileChange `json:"files"`
	Roots      []string     `json:"roots,omitempty"`
	Unchanged  []string     `json:"unchanged,omitempty"`
	Warnings   []string     `json:"warnings,omitempty"`
	Applied    bool         `json:"applied"`
}

func (pl *plan) file(change fileChange) {
	for _, existing := range pl.Files {
		if existing.Path == change.Path && existing.Action == change.Action {
			return
		}
	}
	pl.Files = append(pl.Files, change)
}

// Where a document from a feed lands in the project. A file already in
// the project folder is pinned where it is; anything else is copied.
func (p *projectFile) placement(opened openFeed, name, dir string) (string, bool, error) {
	if local := opened.local(name); local != "" {
		if rel, err := filepath.Rel(p.dir, local); err == nil && filepath.IsLocal(rel) {
			return filepath.ToSlash(rel), false, nil
		}
	}
	if !validMember(dir) {
		return "", false, fmt.Errorf("--dir must be a relative folder inside the project")
	}
	return path.Join(dir, opened.name, name), true, nil
}

// Fill in release provenance and check the release before trusting it.
func attachRelease(r *reference, scan feedScan, opened openFeed, checked map[string]bool) error {
	dir, idx, ok := scan.release(r.Source)
	if !ok {
		return nil
	}
	if !checked[dir] {
		if err := scan.verifyRelease(opened, dir); err != nil {
			return err
		}
		checked[dir] = true
	}
	rel := strings.TrimPrefix(r.Source, dir+"/")
	if dir == "" {
		rel = r.Source
	}
	m, ok := idx.member(rel)
	if !ok {
		return fmt.Errorf("%s is not a member of release %s@%s", r.Source, idx.ID, idx.Version)
	}
	if m.SHA256 != r.SHA256 {
		return fmt.Errorf("release %s@%s lists a different SHA-256 for %s", idx.ID, idx.Version, r.Source)
	}
	r.Release, r.ReleaseSHA256 = idx.ID+"@"+idx.Version, digest(scan.rawIndex[dir])
	return nil
}

func (p *projectFile) applyPlan(out io.Writer, pl *plan, o projectOptions) error {
	if !o.apply {
		return printPlan(out, pl, o.json)
	}
	type undo struct {
		file string
		old  []byte
	}
	var undos []undo
	rollback := func() {
		for i := len(undos) - 1; i >= 0; i-- {
			if undos[i].old == nil {
				os.Remove(undos[i].file)
				removeEmptyParents(p.dir, filepath.Dir(undos[i].file))
			} else {
				os.WriteFile(undos[i].file, undos[i].old, 0644)
			}
		}
	}
	// Check every destination before writing anything.
	gone := map[string]bool{}
	for _, c := range pl.Files {
		file := filepath.Join(p.dir, filepath.FromSlash(c.Path))
		if err := checkDirectory(filepath.Dir(file)); err != nil {
			return err
		}
		current, err := os.ReadFile(file)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if c.Action == "delete" {
				gone[c.Path] = true
				continue
			}
			if c.Action != "copy" {
				return fmt.Errorf("%s is missing", c.Path)
			}
		case err != nil:
			return err
		case c.Action == "copy" && !bytes.Equal(current, c.data):
			return fmt.Errorf("%s already exists with different content", c.Path)
		case c.Action != "copy" && digest(current) != c.expect:
			return fmt.Errorf("%s was edited; restore it or remove the reference by hand", c.Path)
		}
	}
	for _, c := range pl.Files {
		if c.Action == "delete" {
			continue
		}
		file := filepath.Join(p.dir, filepath.FromSlash(c.Path))
		current, err := os.ReadFile(file)
		if err == nil && bytes.Equal(current, c.data) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			rollback()
			return err
		}
		if c.Action == "copy" {
			err = createOutput(file, c.data)
		} else {
			err = replaceFile(file, c.data)
		}
		if err != nil {
			rollback()
			return err
		}
		undos = append(undos, undo{file, current})
	}
	if err := p.save(); err != nil {
		rollback()
		return err
	}
	for _, c := range pl.Files {
		if c.Action != "delete" || gone[c.Path] {
			continue
		}
		file := filepath.Join(p.dir, filepath.FromSlash(c.Path))
		if err := os.Remove(file); err != nil {
			pl.Warnings = append(pl.Warnings, "could not delete "+c.Path+": "+err.Error())
			continue
		}
		removeEmptyParents(p.dir, filepath.Dir(file))
	}
	pl.Applied = true
	return printPlan(out, pl, o.json)
}

func replaceFile(file string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(file), ".ldl-reference-*")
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
	return os.Rename(tmp.Name(), file)
}

func removeEmptyParents(stop, dir string) {
	for dir != stop && strings.HasPrefix(dir, stop) {
		if os.Remove(dir) != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}

func printPlan(out io.Writer, pl *plan, asJSON bool) error {
	if asJSON {
		_, err := out.Write(encode(pl))
		return err
	}
	if pl.Location != "" {
		line := fmt.Sprintf("Feed %s: %s", pl.Feed, displayPath(pl.Location))
		if pl.Ref != "" {
			line += fmt.Sprintf(" at %s (%s)", pl.Ref, pl.Commit[:12])
		}
		fmt.Fprintln(out, line)
	}
	for _, r := range pl.References {
		verb := "Pin"
		if r.Copy {
			verb = "Copy and pin"
		}
		line := fmt.Sprintf("%s %s as %s", verb, r.Reference.label(), r.Reference.Path)
		if r.Previous != nil {
			line = fmt.Sprintf("Update %s to %s as %s", r.Previous.label(), r.Reference.label(), r.Reference.Path)
		}
		fmt.Fprintln(out, line+" ("+r.Reason+")")
		if r.Reference.Release != "" {
			fmt.Fprintf(out, "  release %s, index sha256 %s\n", r.Reference.Release, r.Reference.ReleaseSHA256)
		}
		if c := r.Change; c != nil {
			fmt.Fprintf(out, "  %s change\n", c.Bump)
			for _, text := range c.Changes {
				fmt.Fprintln(out, "  - "+text)
			}
			for _, text := range c.Review {
				fmt.Fprintln(out, "  ? "+text)
			}
		}
		if r.Selected != nil {
			if *r.Selected {
				fmt.Fprintln(out, "  selected by a root: regenerate and rerun its tests")
			} else {
				fmt.Fprintln(out, "  not selected by any root: no regeneration needed")
			}
		}
	}
	for _, c := range pl.Files {
		fmt.Fprintf(out, "%s %s\n", c.Action, c.Path)
	}
	for _, root := range pl.Roots {
		fmt.Fprintln(out, "root "+root)
	}
	for _, u := range pl.Unchanged {
		fmt.Fprintln(out, "Already pinned: "+u)
	}
	for _, w := range pl.Warnings {
		fmt.Fprintln(out, "Warning: "+w)
	}
	if pl.Applied {
		_, err := fmt.Fprintf(out, "Updated %s\n", displayPath(pl.Manifest))
		return err
	}
	return preview(out, false)
}

// ---- reference add ----

func referenceAdd(in io.Reader, out io.Writer, o projectOptions) error {
	if err := expectInputs(o, 1, 1, "reference add FEED|LOCATION"); err != nil {
		return err
	}
	if o.all && (o.browse || len(o.selects) > 0) || o.browse && len(o.selects) > 0 {
		return fmt.Errorf("choose one of --select, --all or --browse")
	}
	if o.releaseSHA != "" && !shaPattern(o.releaseSHA) {
		return fmt.Errorf("--release-sha256 needs a lowercase SHA-256")
	}
	p, err := loadProject(o.manifest, true)
	if err != nil {
		return err
	}
	var nf namedFeed
	if o.feedName != "" {
		loc, err := parseLocation(o.inputs[0], "", o.subpath)
		if err != nil {
			return err
		}
		if err := loc.validate(o.feedName); err != nil {
			return err
		}
		if loc.Git == "" && !filepath.IsAbs(loc.Path) {
			loc.Path = filepath.ToSlash(loc.Path)
		}
		if existing, ok := p.m.Feeds[o.feedName]; ok && existing != loc {
			return fmt.Errorf("feed %s already points to %s", o.feedName, existing.describe())
		}
		if p.m.Feeds == nil {
			p.m.Feeds = map[string]feed{}
		}
		p.m.Feeds[o.feedName] = loc
		if nf, err = p.feed(o.feedName); err != nil {
			return err
		}
		if nf.override != "" {
			return fmt.Errorf("%s overrides feed %s; remove the override or choose another name", nf.override, o.feedName)
		}
	} else {
		if o.subpath != "" {
			return fmt.Errorf("--subpath needs --feed NAME and a git+URL location")
		}
		if nf, err = p.feed(o.inputs[0]); err != nil {
			return err
		}
	}
	opened, err := nf.open(o.ref)
	if err != nil {
		return err
	}
	scan, err := scanFeed(opened)
	if err != nil {
		return err
	}
	// A feed inside the project must not offer the manifest or earlier copies.
	scan.entries = slices.DeleteFunc(scan.entries, func(e feedEntry) bool { return p.owns(opened.local(e.Path), o.dir) })
	if len(scan.entries) == 0 {
		return fmt.Errorf("no valid LDL documents in feed %s (%d invalid)", nf.name, scan.invalid)
	}
	chosen, err := chooseEntries(in, out, p, nf, scan, o)
	if err != nil || chosen == nil {
		return err
	}
	pl := &plan{Manifest: p.file, Feed: nf.name, Location: nf.feed.describe(), Ref: opened.ref, Commit: opened.commit}
	if p.legacy {
		pl.Warnings = append(pl.Warnings, "upgrades the manifest to "+projectFormat+": sources become references, including in author checks")
	}
	if scan.invalid > 0 {
		pl.Warnings = append(pl.Warnings, fmt.Sprintf("%d documents in the feed failed validation and were ignored", scan.invalid))
	}
	reasons := map[string]string{}
	var queue []feedEntry
	for _, e := range chosen {
		reasons[e.key()] = "selected"
		queue = append(queue, e)
	}
	// Follow pinned dependencies through the same feed revision.
	for i := 0; i < len(queue); i++ {
		for _, dep := range queue[i].Dependencies {
			if _, seen := reasons[dep]; seen {
				continue
			}
			id, version, _ := strings.Cut(dep, "@")
			if j := p.find(id); j >= 0 {
				if have := p.m.References[j]; have.Version != version {
					return fmt.Errorf("%s needs %s but the project pins %s", queue[i].key(), dep, have.label())
				}
				continue
			}
			e, ok := scan.lookup(dep)
			if !ok || o.noDeps {
				msg := fmt.Sprintf("%s needs %s, which is not referenced", queue[i].key(), dep)
				if !o.noDeps {
					return fmt.Errorf("%s and is not in feed %s", msg, nf.name)
				}
				pl.Warnings = append(pl.Warnings, msg)
				continue
			}
			reasons[dep] = "required by " + queue[i].key()
			queue = append(queue, e)
		}
	}
	checked := map[string]bool{}
	for _, e := range queue {
		r := reference{ID: e.ID, Version: e.Version, SHA256: e.SHA256, Feed: nf.name, Source: e.Path, Ref: opened.ref, Commit: opened.commit}
		var copied bool
		if r.Path, copied, err = p.placement(opened, e.Path, o.dir); err != nil {
			return err
		}
		if err := attachRelease(&r, scan, opened, checked); err != nil {
			return err
		}
		if o.releaseSHA != "" && r.ReleaseSHA256 != o.releaseSHA {
			return fmt.Errorf("%s is not from the release index %s", e.Path, o.releaseSHA)
		}
		if i := p.find(r.key()); i >= 0 || r.ID != "" && p.find(r.ID) >= 0 {
			if i < 0 {
				i = p.find(r.ID)
			}
			have := p.m.References[i]
			switch {
			case have.key() == r.key() && have.SHA256 == r.SHA256:
				pl.Unchanged = append(pl.Unchanged, have.label())
				continue
			case have.key() == r.key():
				return fmt.Errorf("%s is already pinned with different bytes; a version must never change", have.label())
			}
			return fmt.Errorf("the project already pins %s; use ldl project reference update", have.label())
		}
		if p.find(r.Path) >= 0 {
			return fmt.Errorf("%s is already a reference", r.Path)
		}
		if copied {
			// Never take ownership of a file the CLI did not create.
			current, err := os.ReadFile(filepath.Join(p.dir, filepath.FromSlash(r.Path)))
			switch {
			case err == nil && bytes.Equal(current, e.data):
				copied = false
				pl.Warnings = append(pl.Warnings, r.Path+" already exists with the same bytes; it is pinned and will never be deleted by the CLI")
			case err == nil:
				return fmt.Errorf("%s already exists with different content", r.Path)
			case !errors.Is(err, fs.ErrNotExist):
				return err
			}
		}
		r.Copied = copied
		pl.References = append(pl.References, planned{Reference: r, Reason: reasons[e.key()], Copy: copied})
		if copied {
			pl.file(fileChange{Path: r.Path, Action: "copy", data: e.data})
		}
		p.m.References = append(p.m.References, r)
	}
	if len(pl.References) == 0 {
		return printPlan(out, pl, o.json)
	}
	return p.applyPlan(out, pl, o)
}

func shaPattern(s string) bool {
	return len(s) == 64 && strings.Trim(s, "0123456789abcdef") == ""
}

func chooseEntries(in io.Reader, out io.Writer, p *projectFile, nf namedFeed, scan feedScan, o projectOptions) ([]feedEntry, error) {
	switch {
	case o.all:
		return scan.entries, nil
	case len(o.selects) > 0:
		var chosen []feedEntry
		for _, sel := range o.selects {
			sel = strings.Trim(filepath.ToSlash(sel), "/")
			found := false
			for _, e := range scan.entries {
				if e.Path == sel || strings.HasPrefix(e.Path, sel+"/") || e.key() == sel {
					if !slices.ContainsFunc(chosen, func(x feedEntry) bool { return x.Path == e.Path }) {
						chosen = append(chosen, e)
					}
					found = true
				}
			}
			if !found {
				return nil, fmt.Errorf("no valid LDL document matches %q in feed %s", sel, nf.name)
			}
		}
		return chosen, nil
	case o.browse:
		var entries []importEntry
		for _, e := range scan.entries {
			entries = append(entries, importEntry{name: e.Path, hash: e.SHA256})
		}
		browser := importBrowser{source: nf.feed.describe(), target: p.file, entries: entries, skipped: scan.invalid, folded: map[string]bool{}}
		ok, err := browser.run(in, out)
		if err != nil {
			return nil, err
		}
		if !ok {
			_, err = fmt.Fprintln(out, "Cancelled. Nothing changed.")
			return nil, err
		}
		var chosen []feedEntry
		for _, item := range browser.selection() {
			for _, e := range scan.entries {
				if e.Path == item.name {
					chosen = append(chosen, e)
				}
			}
		}
		return chosen, nil
	}
	if len(scan.entries) == 1 {
		return scan.entries, nil
	}
	return nil, fmt.Errorf("feed %s has %d documents; choose with --select PATH, --all or --browse", nf.name, len(scan.entries))
}

// ---- list, remove ----

// Documents that depend on each reference, from the pinned local bytes.
func (p *projectFile) dependents() (map[string][]string, error) {
	needs := map[string][]string{}
	for _, r := range p.m.References {
		data, err := os.ReadFile(filepath.Join(p.dir, filepath.FromSlash(r.Path)))
		if errors.Is(err, fs.ErrNotExist) {
			continue // validate reports the missing file; it requires nothing
		}
		if err != nil {
			return nil, err
		}
		e, err := describeDocument(r.Path, data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", r.Path, err)
		}
		for _, dep := range e.Dependencies {
			needs[dep] = append(needs[dep], r.label())
		}
	}
	for _, root := range p.m.Roots {
		key, _, _ := strings.Cut(root, "#")
		needs[key] = append(needs[key], "root "+root)
	}
	return needs, nil
}

func referenceList(out io.Writer, o projectOptions) error {
	if err := expectInputs(o, 0, 0, "reference list"); err != nil {
		return err
	}
	p, err := loadProject(o.manifest, false)
	if err != nil {
		return err
	}
	needs, err := p.dependents()
	if err != nil {
		return err
	}
	type row struct {
		reference
		RequiredBy []string `json:"requiredBy,omitempty"`
	}
	var rows []row
	for _, r := range p.m.References {
		rows = append(rows, row{r, needs[r.key()]})
	}
	if o.json {
		_, err = out.Write(encode(rows))
		return err
	}
	if len(rows) == 0 {
		_, err = fmt.Fprintln(out, "No references.")
		return err
	}
	for _, r := range rows {
		line := fmt.Sprintf("%s  %s  sha256 %s", r.label(), r.Path, r.SHA256[:12])
		if r.Feed != "" {
			line += "  from " + r.Feed + ":" + r.Source
		}
		if r.Ref != "" {
			line += " @ " + r.Ref + " " + r.Commit[:12]
		}
		if r.Release != "" {
			line += "  release " + r.Release
		}
		if len(r.RequiredBy) > 0 {
			line += "  required by " + strings.Join(r.RequiredBy, ", ")
		}
		fmt.Fprintln(out, line)
	}
	return nil
}

// The manifest and the copy folder belong to the project, not to a feed.
func (p *projectFile) owns(local, dir string) bool {
	if local == "" {
		return false
	}
	for _, base := range []string{p.file, filepath.Join(p.dir, filepath.FromSlash(dir))} {
		if rel, err := filepath.Rel(base, local); err == nil && (rel == "." || filepath.IsLocal(rel)) {
			return true
		}
	}
	return false
}

func referenceRemove(out io.Writer, o projectOptions) error {
	if err := expectInputs(o, 1, 1, "reference remove ID|PATH"); err != nil {
		return err
	}
	p, err := loadProject(o.manifest, false)
	if err != nil {
		return err
	}
	i := p.find(o.inputs[0])
	if i < 0 {
		return fmt.Errorf("no reference %s", o.inputs[0])
	}
	r := p.m.References[i]
	needs, err := p.dependents()
	if err != nil {
		return err
	}
	if users := needs[r.key()]; len(users) > 0 {
		return fmt.Errorf("%s is required by %s", r.label(), strings.Join(users, ", "))
	}
	pl := &plan{Manifest: p.file}
	if r.Copied {
		pl.Files = append(pl.Files, fileChange{Path: r.Path, Action: "delete", expect: r.SHA256})
	} else {
		pl.Warnings = append(pl.Warnings, r.Path+" stays in place because the CLI did not create it")
	}
	fmt.Fprintf(out, "Remove reference %s\n", r.label())
	p.m.References = slices.Delete(p.m.References, i, i+1)
	return p.applyPlan(out, pl, o)
}
