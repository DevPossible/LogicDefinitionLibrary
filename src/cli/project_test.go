package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Resolve fixtures before any test changes directory.
var examples, _ = filepath.Abs("../../docs/examples")

// Isolate overrides and the git cache from the developer's own settings.
func isolateFeeds(t *testing.T) {
	t.Helper()
	t.Setenv("LDL_FEEDS", filepath.Join(t.TempDir(), "feeds.ldl"))
	t.Setenv("LDL_CACHE", t.TempDir())
}

// A publisher folder holding discount and its rounding dependency.
func releaseFolder(t *testing.T, discountVersion string, edit func(string) string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "pricing")
	if err := os.MkdirAll(filepath.Join(dir, "pricing"), 0755); err != nil {
		t.Fatal(err)
	}
	discount := string(read(t, filepath.Join(examples, "discount.ldl")))
	discount = strings.Replace(discount, "id = \"example/discount\",\n  version = \"1.0.0\"", "id = \"example/discount\",\n  version = \""+discountVersion+"\"", 1)
	if edit != nil {
		discount = edit(discount)
	}
	write(t, filepath.Join(dir, "pricing", "discount.ldl"), []byte(discount))
	write(t, filepath.Join(dir, "pricing", "round.ldl"), read(t, filepath.Join(examples, "round.ldl")))
	write(t, filepath.Join(dir, "README.md"), []byte("Pricing rules.\n"))
	return dir
}

func addCase(s string) string {
	return strings.Replace(s, `{ id = "free"`, `{ id = "extra", rule = "D1", args = [100, 10], result = 10 },
    { id = "free"`, 1)
}

func changeCase(s string) string {
	return strings.Replace(s, "args = [1999, 15], result = 300", "args = [1999, 15], result = 299", 1)
}

func manifest(t *testing.T, file string) projectManifest {
	t.Helper()
	m, legacy, err := parseProject(read(t, file))
	if err != nil || legacy {
		t.Fatalf("%v legacy=%v", err, legacy)
	}
	return m
}

func TestReleaseIndexCheckAndPublish(t *testing.T) {
	isolateFeeds(t)
	v1 := releaseFolder(t, "1.0.0", nil)
	if out := run(t, "", "release", "index", v1, "--id", "example/pricing", "--version", "1.0.0"); !strings.Contains(out, "Preview only") {
		t.Fatal(out)
	}
	run(t, "read release index", "release", "check", v1)
	run(t, "", "release", "index", v1, "--id", "example/pricing", "--version", "1.0.0", "--apply")
	run(t, "", "release", "check", v1)
	var idx releaseIndex
	if err := decode(read(t, filepath.Join(v1, "release.ldl")), &idx); err != nil || len(idx.Members) != 3 {
		t.Fatalf("%v %+v", err, idx)
	}
	if m, _ := idx.member("pricing/discount.ldl"); strings.Join(m.Dependencies, ",") != "example/round@1.0.0" {
		t.Fatalf("%+v", m)
	}

	// A stale index fails before anything is compared or published.
	write(t, filepath.Join(v1, "README.md"), []byte("Changed.\n"))
	run(t, "does not match the folder", "release", "check", v1)
	run(t, "", "release", "index", v1, "--apply")

	feedDir := t.TempDir()
	run(t, "", "release", "publish", v1, "--to", feedDir)
	if _, err := os.Stat(filepath.Join(feedDir, "example", "pricing", "1.0.0")); !os.IsNotExist(err) {
		t.Fatal("preview published")
	}
	run(t, "", "release", "publish", v1, "--to", feedDir, "--apply")
	run(t, "already published", "release", "publish", v1, "--to", feedDir, "--apply")
	run(t, "", "release", "check", filepath.Join(feedDir, "example", "pricing", "1.0.0"))

	// A new case is a minor change; a changed expectation is major.
	minor := releaseFolder(t, "1.1.0", addCase)
	run(t, "", "release", "index", minor, "--id", "example/pricing", "--version", "1.1.0", "--apply")
	out := run(t, "", "release", "check", minor, "--previous", v1)
	if !strings.Contains(out, `"required": "minor"`) || !strings.Contains(out, "case extra added") {
		t.Fatal(out)
	}
	under := releaseFolder(t, "1.0.1", changeCase)
	run(t, "", "release", "index", under, "--id", "example/pricing", "--version", "1.0.1", "--apply")
	run(t, "needs a major bump", "release", "check", under, "--previous", v1)
	same := releaseFolder(t, "1.0.0", addCase)
	run(t, "", "release", "index", same, "--id", "example/pricing", "--version", "1.0.0", "--apply")
	run(t, "version above 1.0.0", "release", "check", same, "--previous", v1)
}

func TestCompareDocumentsAndBumps(t *testing.T) {
	base := read(t, filepath.Join(examples, "discount.ldl"))
	cases := map[string][]byte{
		"none":  base,
		"minor": []byte(addCase(string(base))),
		"major": []byte(changeCase(string(base))),
		"patch": []byte("// A new comment.\n" + string(base)),
	}
	for want, next := range cases {
		if got := compareDocuments(base, next); got.Bump != want {
			t.Fatalf("%s: %+v", want, got)
		}
	}
	for _, tc := range []struct {
		from, to string
		want     int
	}{{"1.0.0", "2.0.0", bumpMajor}, {"1.0.0", "1.1.0", bumpMinor}, {"1.0.0", "1.0.1", bumpPatch}, {"0.1.0", "0.2.0", bumpMajor}, {"1.0.0", "1.0.0", -1}, {"1.2.0", "1.1.9", -1}} {
		if got := declaredBump(tc.from, tc.to); got != tc.want {
			t.Fatalf("%s -> %s: %d", tc.from, tc.to, got)
		}
	}
}

func publishTo(t *testing.T, feedDir, version string, edit func(string) string) {
	t.Helper()
	dir := releaseFolder(t, version, edit)
	run(t, "", "release", "index", dir, "--id", "example/pricing", "--version", version, "--apply")
	run(t, "", "release", "publish", dir, "--to", feedDir, "--apply")
}

func TestReferenceLifecycleFromPathFeed(t *testing.T) {
	isolateFeeds(t)
	feedDir := t.TempDir()
	publishTo(t, feedDir, "1.0.0", nil)
	project := t.TempDir()
	t.Chdir(project)

	run(t, "", "project", "feed", "add", "pricing", feedDir, "--apply")
	run(t, "unknown feed", "project", "reference", "add", "missing", "--all")
	out := run(t, "", "project", "reference", "add", "pricing", "--select", "example/pricing/1.0.0/pricing/discount.ldl")
	if !strings.Contains(out, "required by example/discount@1.0.0") || !strings.Contains(out, "Preview only") {
		t.Fatal(out)
	}
	if m := manifest(t, "project.ldl"); len(m.References) != 0 {
		t.Fatal("preview wrote references")
	}
	run(t, "", "project", "reference", "add", "pricing", "--select", "example/pricing/1.0.0/pricing/discount.ldl", "--apply")
	m := manifest(t, "project.ldl")
	if len(m.References) != 2 || m.References[0].Release != "example/pricing@1.0.0" || m.References[0].ReleaseSHA256 == "" {
		t.Fatalf("%+v", m.References)
	}
	copied := filepath.Join("ldl", "pricing", "example", "pricing", "1.0.0", "pricing", "round.ldl")
	if _, err := os.Stat(copied); err != nil {
		t.Fatal(err)
	}
	if out := run(t, "", "validate"); !strings.Contains(out, "validate OK: 2 references") {
		t.Fatal(out)
	}
	if out := run(t, "", "project", "reference", "list"); !strings.Contains(out, "required by example/discount@1.0.0") {
		t.Fatal(out)
	}
	run(t, "", "project", "reference", "verify")
	if out := run(t, "", "project", "reference", "add", "pricing", "--select", "example/pricing/1.0.0/pricing/discount.ldl", "--apply"); !strings.Contains(out, "Already pinned: example/discount@1.0.0") {
		t.Fatal(out)
	}
	run(t, "required by", "project", "reference", "remove", "example/round")
	run(t, "used by", "project", "feed", "remove", "pricing", "--apply")

	// Select the discount operation and resolve through the new manifest.
	text := strings.Replace(string(read(t, "project.ldl")), "format = \"ldl-consumer-draft/2\",", "format = \"ldl-consumer-draft/2\",\n  target = \"pricing\",\n  roots = [\"example/discount@1.0.0#discount\"],", 1)
	write(t, "project.ldl", []byte(text))
	plan := run(t, "", "plan")
	if !strings.Contains(plan, "example/round@1.0.0#nearest") {
		t.Fatal(plan)
	}

	// Newer releases: an added case (minor) and a changed expectation (major).
	publishTo(t, feedDir, "1.1.0", addCase)
	publishTo(t, feedDir, "2.0.0", func(s string) string { return changeCase(addCase(s)) })
	out = run(t, "", "project", "reference", "outdated", "--json")
	var rows []outdatedRow
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Latest != "2.0.0" || rows[0].Change.Bump != "major" || rows[0].Selected == nil || !*rows[0].Selected || rows[1].Status != "current" {
		t.Fatal(out)
	}
	run(t, "updates at or above major", "project", "reference", "outdated", "--fail-on", "major")
	out = run(t, "", "project", "reference", "update", "example/discount", "--to", "1.1.0")
	if !strings.Contains(out, "case extra added") || !strings.Contains(out, "regenerate") {
		t.Fatal(out)
	}
	run(t, "", "project", "reference", "update", "example/discount", "--apply")
	m = manifest(t, "project.ldl")
	if m.References[0].Version != "2.0.0" || m.Roots[0] != "example/discount@2.0.0#discount" {
		t.Fatalf("%+v %v", m.References[0], m.Roots)
	}
	if _, err := os.Stat(filepath.Join("ldl", "pricing", "example", "pricing", "1.0.0", "pricing", "discount.ldl")); !os.IsNotExist(err) {
		t.Fatal("old copy kept")
	}
	run(t, "", "plan")
	if out := run(t, "", "project", "reference", "update"); !strings.Contains(out, "current") {
		t.Fatal(out)
	}

	// Edited copies and changed feeds are reported, never overwritten.
	write(t, copied, []byte("// edited\n"+string(read(t, copied))))
	run(t, "SHA-256 mismatch", "validate")
	run(t, "1 of 2 references failed", "project", "reference", "verify")
	run(t, "required by example/discount@2.0.0", "project", "reference", "remove", "example/round", "--apply")
}

func TestReferenceAddUpgradesLegacyManifest(t *testing.T) {
	isolateFeeds(t)
	dir := fixture(t)
	t.Chdir(dir)
	feedDir := t.TempDir()
	write(t, filepath.Join(feedDir, "note.ldl"), read(t, filepath.Join(examples, "bootstrap.requirements.ldl")))
	before := run(t, "", "plan")
	run(t, "", "project", "reference", "add", filepath.Join(feedDir, "note.ldl"), "--feed", "notes", "--apply")
	text := string(read(t, "project.ldl"))
	if !strings.Contains(text, "// Start with the selected root.") || !strings.Contains(text, "ldl-consumer-draft/2") || strings.Contains(text, "sources =") {
		t.Fatal(text)
	}
	m := manifest(t, "project.ldl")
	if len(m.References) != 3 || m.References[2].Path != "ldl/notes/note.ldl" || m.Feeds["notes"].Path == "" {
		t.Fatalf("%+v", m)
	}
	var a, b graph
	json.Unmarshal([]byte(before), &a)
	json.Unmarshal([]byte(run(t, "", "plan")), &b)
	if len(a.Nodes) != len(b.Nodes) || a.Nodes[0].Key != b.Nodes[0].Key {
		t.Fatal("upgrading the manifest changed the selection")
	}
}

func TestReferenceInPlaceAndTampering(t *testing.T) {
	isolateFeeds(t)
	project := t.TempDir()
	t.Chdir(project)
	lib := releaseFolder(t, "1.0.0", nil)
	inside := filepath.Join(project, "shared")
	if err := os.Rename(lib, inside); err != nil {
		t.Fatal(err)
	}
	run(t, "", "release", "index", inside, "--id", "example/pricing", "--version", "1.0.0", "--apply")
	run(t, "", "project", "feed", "add", "shared", "shared", "--apply")
	run(t, "", "project", "reference", "add", "shared", "--all", "--apply")
	m := manifest(t, "project.ldl")
	if len(m.References) != 2 || m.References[0].Path != "shared/pricing/discount.ldl" {
		t.Fatalf("%+v", m.References)
	}
	if _, err := os.Stat("ldl"); !os.IsNotExist(err) {
		t.Fatal("in-place reference was copied")
	}
	out := run(t, "", "project", "reference", "remove", "example/discount", "--apply")
	if !strings.Contains(out, "stays in place") {
		t.Fatal(out)
	}
	if _, err := os.Stat(filepath.Join("shared", "pricing", "discount.ldl")); err != nil {
		t.Fatal(err)
	}

	// A file that differs from its release index is refused.
	other := releaseFolder(t, "1.0.0", nil)
	run(t, "", "release", "index", other, "--id", "example/pricing", "--version", "1.0.0", "--apply")
	write(t, filepath.Join(other, "README.md"), []byte("tampered\n"))
	run(t, "SHA-256 mismatch for README.md", "project", "reference", "add", other, "--feed", "other", "--select", "pricing/discount.ldl", "--apply")
	run(t, "", "release", "index", other, "--apply")
	run(t, "not from the release index", "project", "reference", "add", other, "--feed", "other", "--all", "--release-sha256", strings.Repeat("0", 64))
}

func TestFeedOverrides(t *testing.T) {
	isolateFeeds(t)
	project := t.TempDir()
	t.Chdir(project)
	office, ci := releaseFolder(t, "1.0.0", nil), releaseFolder(t, "1.0.0", nil)
	run(t, "", "project", "feed", "add", "pricing", office, "--apply")
	run(t, "", "project", "reference", "add", "pricing", "--all", "--apply")
	if err := os.RemoveAll(office); err != nil {
		t.Fatal(err)
	}
	run(t, "2 of 2 references failed", "project", "reference", "verify")
	run(t, "", "project", "feed", "add", "pricing", ci, "--user", "--apply")
	if out := run(t, "", "project", "feed", "list"); !strings.Contains(out, "override from") {
		t.Fatal(out)
	}
	run(t, "", "project", "reference", "verify")
	run(t, "", "project", "feed", "remove", "pricing", "--user", "--apply")

	// An edited copy is never deleted.
	discount := filepath.Join("ldl", "pricing", "pricing", "discount.ldl")
	write(t, discount, append([]byte("// local edit\n"), read(t, discount)...))
	run(t, "was edited", "project", "reference", "remove", "example/discount", "--apply")
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestReferenceFromGitFeed(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	isolateFeeds(t)
	repo := releaseFolder(t, "1.0.0", nil)
	run(t, "", "release", "index", repo, "--id", "example/pricing", "--version", "1.0.0", "--apply")
	git(t, repo, "init", "--quiet")
	git(t, repo, "add", ".")
	git(t, repo, "commit", "--quiet", "-m", "v1")
	git(t, repo, "tag", "v1.0.0")
	project := t.TempDir()
	t.Chdir(project)
	url := "git+" + filepath.ToSlash(repo)
	run(t, "", "project", "reference", "add", url, "--feed", "pricing", "--subpath", "pricing", "--select", "discount.ldl", "--apply")
	m := manifest(t, "project.ldl")
	if len(m.References) != 2 || m.References[0].Ref != "v1.0.0" || len(m.References[0].Commit) != 40 || m.References[0].Release != "example/pricing@1.0.0" {
		t.Fatalf("%+v", m.References)
	}
	run(t, "", "project", "reference", "verify")

	// A newer tag is reported; a moved tag fails verification.
	discount := filepath.Join(repo, "pricing", "discount.ldl")
	write(t, discount, []byte(addCase(strings.Replace(string(read(t, discount)), "version = \"1.0.0\",\n  license", "version = \"1.1.0\",\n  license", 1))))
	run(t, "", "release", "index", repo, "--version", "1.1.0", "--apply")
	git(t, repo, "commit", "--quiet", "-am", "v1.1")
	git(t, repo, "tag", "v1.1.0")
	out := run(t, "", "project", "reference", "outdated")
	if !strings.Contains(out, "1.1.0 v1.1.0 (minor)") {
		t.Fatal(out)
	}
	run(t, "", "project", "reference", "update", "example/discount", "--apply")
	if m := manifest(t, "project.ldl"); m.References[0].Ref != "v1.1.0" || m.References[0].Version != "1.1.0" {
		t.Fatalf("%+v", m.References[0])
	}
	git(t, repo, "tag", "-f", "v1.1.0", "HEAD~1")
	if out := run(t, "1 of 2 references failed", "project", "reference", "verify"); !strings.Contains(out, "v1.1.0 moved from") {
		t.Fatal(out)
	}

	// A branch moves on: its new commit is an update, not a moved pin.
	branch := git(t, repo, "rev-parse", "--abbrev-ref", "HEAD")
	t.Chdir(t.TempDir())
	run(t, "", "project", "reference", "add", url, "--feed", "pricing", "--ref", branch, "--subpath", "pricing", "--select", "discount.ldl", "--apply")
	write(t, discount, []byte(strings.Replace(string(read(t, discount)), "version = \"1.1.0\"", "version = \"1.2.0\"", 1)))
	run(t, "", "release", "index", repo, "--version", "1.2.0", "--apply")
	git(t, repo, "commit", "--quiet", "-am", "v1.2")
	if out := run(t, "", "project", "reference", "outdated"); !strings.Contains(out, "1.2.0") || strings.Contains(out, "moved") {
		t.Fatal(out)
	}
	run(t, "", "project", "reference", "update", "example/discount", "--apply")
	if m := manifest(t, "project.ldl"); m.References[0].Ref != branch || m.References[0].Version != "1.2.0" || m.References[0].Commit != git(t, repo, "rev-parse", "HEAD") {
		t.Fatalf("%+v", m.References[0])
	}
	run(t, "", "project", "reference", "verify")
}

// Only files the CLI created are ever replaced or deleted, whatever the feed
// points to now.
func TestReferenceOwnershipFollowsTheManifest(t *testing.T) {
	isolateFeeds(t)
	project := t.TempDir()
	t.Chdir(project)
	if err := os.Rename(releaseFolder(t, "1.0.0", nil), filepath.Join(project, "shared")); err != nil {
		t.Fatal(err)
	}
	run(t, "", "project", "feed", "add", "shared", "shared", "--apply")
	run(t, "", "project", "reference", "add", "shared", "--all", "--apply")
	for _, r := range manifest(t, "project.ldl").References {
		if r.Copied {
			t.Fatalf("in-place reference marked as copied: %+v", r)
		}
	}
	// An override elsewhere must not turn the user's own file into a copy.
	run(t, "", "project", "feed", "add", "shared", releaseFolder(t, "1.0.0", nil), "--user", "--apply")
	if out := run(t, "", "project", "reference", "remove", "example/discount", "--apply"); !strings.Contains(out, "stays in place") {
		t.Fatal(out)
	}
	if _, err := os.Stat(filepath.Join("shared", "pricing", "discount.ldl")); err != nil {
		t.Fatal(err)
	}
	run(t, "overrides feed shared", "project", "reference", "add", "shared", "--feed", "shared", "--all")

	// A file already at the copy destination is pinned but never owned.
	other := t.TempDir()
	t.Chdir(other)
	lib := releaseFolder(t, "1.0.0", nil)
	dest := filepath.Join("ldl", "lib", "pricing", "round.ldl")
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		t.Fatal(err)
	}
	write(t, dest, read(t, filepath.Join(lib, "pricing", "round.ldl")))
	out := run(t, "", "project", "reference", "add", lib, "--feed", "lib", "--all", "--apply")
	if !strings.Contains(out, "already exists with the same bytes") {
		t.Fatal(out)
	}
	run(t, "", "project", "reference", "add", lib, "--feed", "lib", "--all")
	m := manifest(t, "project.ldl")
	if len(m.References) != 2 || !m.References[0].Copied || m.References[1].Copied {
		t.Fatalf("%+v", m.References)
	}
	// A reference whose copy has gone can still be removed.
	if err := os.Remove(filepath.Join("ldl", "lib", "pricing", "discount.ldl")); err != nil {
		t.Fatal(err)
	}
	run(t, "", "project", "reference", "remove", "example/discount", "--apply")
	run(t, "", "project", "reference", "remove", "example/round", "--apply")
	if _, err := os.Stat(dest); err != nil {
		t.Fatal("removed a file the CLI did not create")
	}
}

func TestReferenceUpdateKeepsDependentsWhole(t *testing.T) {
	isolateFeeds(t)
	feedDir := t.TempDir()
	publishTo(t, feedDir, "1.0.0", nil)
	t.Chdir(t.TempDir())
	run(t, "", "project", "feed", "add", "pricing", feedDir, "--apply")
	run(t, "", "project", "reference", "add", "pricing", "--all", "--apply")
	round := strings.Replace(string(read(t, filepath.Join(examples, "round.ldl"))), `version = "1.0.0"`, `version = "1.1.0"`, 1)
	if err := os.MkdirAll(filepath.Join(feedDir, "extra"), 0755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(feedDir, "extra", "round.ldl"), []byte(round))
	before := read(t, "project.ldl")
	run(t, "example/discount@1.0.0 still needs example/round@1.0.0", "project", "reference", "update", "example/round", "--apply")
	if string(read(t, "project.ldl")) != string(before) {
		t.Fatal("refused update changed the manifest")
	}
	run(t, "--ref applies to git feeds only", "project", "reference", "update", "example/discount", "--ref", "v2.0.0")
}

func TestDependencyDowngradeAndAnchoredGit(t *testing.T) {
	base := string(read(t, filepath.Join(examples, "discount.ldl")))
	down := strings.Replace(base, "id = \"example/round\",\n      version = \"1.0.0\"", "id = \"example/round\",\n      version = \"0.9.0\"", 1)
	if down == base {
		t.Fatal("fixture changed")
	}
	if got := compareDocuments([]byte(base), []byte(down)); got.Bump != "major" {
		t.Fatalf("%+v", got)
	}
	calls := strings.Replace(base, `calls = ["round.nearest"]`, `calls = []`, 1)
	if got := compareDocuments([]byte(base), []byte(calls)); len(got.Review) == 0 {
		t.Fatalf("calls change not listed for review: %+v", got)
	}
	base2 := t.TempDir()
	for loc, abs := range map[string]bool{"../rules": true, "https://example.com/r.git": false, "git@example.com:r.git": false} {
		got := feed{Git: loc}.anchored(base2).Git
		if (got != loc) != abs || abs && !filepath.IsAbs(got) {
			t.Fatalf("%s -> %s", loc, got)
		}
	}
}
