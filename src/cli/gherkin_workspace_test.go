package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func featureWorkspace(t *testing.T) (string, string, []string) {
	t.Helper()
	dir := t.TempDir()
	manifest := filepath.Join(dir, "features.workspace.ton")
	write(t, manifest, []byte(`{specVersion="1.0",format="ldl-workspace-draft/1",files=["b.ton","a.ton"]}`))
	base := string(read(t, "../../docs/examples/bootstrap.requirements.ton"))
	write(t, filepath.Join(dir, "a.ton"), []byte(base))
	write(t, filepath.Join(dir, "b.ton"), []byte(strings.NewReplacer("F-006", "F-007", "cli/init.feature", "other/read.feature").Replace(base)))
	out := filepath.Join(dir, "generated")
	return dir, out, []string{"gherkin", "--workspace", manifest, "--strict", "--out", out, "--revision", "demo-1", "--executor-tag", "@cli"}
}

func TestFeatureWorkspace(t *testing.T) {
	dir, out, args := featureWorkspace(t)
	check := append(args, "--check")
	run(t, "missing", check...)
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("check created directory")
	}
	got := run(t, "", args...)
	a := filepath.Join(out, "cli", "init.feature")
	b := filepath.Join(out, "other", "read.feature")
	manifest := filepath.Join(out, "ldl-gherkin.json")
	if strings.Contains(got, dir) || !strings.Contains(got, "demo-1") || got != string(read(t, manifest)) || got != run(t, "", check...) {
		t.Fatal(got)
	}
	if string(read(t, a)) != run(t, "", "gherkin", filepath.Join(dir, "a.ton"), "--strict") {
		t.Fatal("single and workspace differ")
	}
	original := read(t, b)
	write(t, filepath.Join(out, "notes.txt"), []byte("local"))
	if got != run(t, "", args...) {
		t.Fatal("unstable manifest")
	}
	write(t, b, []byte("custom"))
	run(t, "changed", check...)
	run(t, "changed", args...)
	if string(read(t, b)) != "custom" {
		t.Fatal("overwrote local edit")
	}
	write(t, b, original)
	extra := filepath.Join(out, "extra.feature")
	write(t, extra, []byte("extra"))
	run(t, "unexpected", check...)
	run(t, "unexpected", args...)
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	run(t, "missing", check...)
	run(t, "", args...)
	src := filepath.Join(dir, "b.ton")
	write(t, src, bytes.Replace(read(t, src), []byte("demo-review-1"), []byte("new-review"), 1))
	run(t, "stale", check...)
	if got != string(read(t, manifest)) {
		t.Fatal("check rewrote approval digest")
	}
	run(t, "", args...)
	subset := append(args, "--scenario", "F-006-01")
	run(t, "obsolete", append(subset, "--check")...)
	run(t, "--prune", subset...)
	run(t, "", append(subset, "--prune")...)
	run(t, "", append(subset, "--check")...)
	if _, err := os.Stat(b); !os.IsNotExist(err) || string(read(t, filepath.Join(out, "notes.txt"))) != "local" {
		t.Fatal("incorrect pruning")
	}
}

func TestFeatureWorkspacePreflight(t *testing.T) {
	dir, out, args := featureWorkspace(t)
	b := filepath.Join(dir, "b.ton")
	original := read(t, b)
	for _, bad := range []struct{ from, to, reason string }{
		{"other/read.feature", "CLI/INIT.feature", "collision"},
		{"other/read.feature", "cli/init.feature/nested.feature", "collision"},
		{"F-007-03", "F-006-02", "duplicate"},
		{`id = "F-007"`, `id = "F-006"`, "duplicate"},
		{"@cli", "@other", "executor"},
		{"other/read.feature", "../other.feature", "relative"},
		{"demo-review-1", " ", "approval"},
	} {
		write(t, b, bytes.Replace(original, []byte(bad.from), []byte(bad.to), 1))
		run(t, bad.reason, append(args, "--scenario", "F-006-01")...)
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatal("partial write")
		}
	}
	write(t, b, original)
	run(t, "Draft", append(args, "--scenario", "F-007-02")...)
	run(t, "missing", append(args, "--scenario", "unknown")...)
	run(t, "duplicate", append(args, "--scenario", "F-006-01", "--scenario", "F-006-01")...)
	run(t, "", args...)
	originalManifest := read(t, filepath.Join(out, "ldl-gherkin.json"))
	run(t, "", "update", b, "scenario", "F-007-01", "--status", "Draft")
	run(t, "stale", append(args, "--check")...)
	run(t, "Draft", append(args, "--scenario", "F-007-01", "--check")...)
	if !bytes.Equal(originalManifest, read(t, filepath.Join(out, "ldl-gherkin.json"))) {
		t.Fatal("check changed manifest")
	}
}

func TestFeatureWorkspaceRestart(t *testing.T) {
	dir, out, args := featureWorkspace(t)
	options := featureWorkspaceOptions{manifest: args[2], revision: "demo-1"}
	files, err := options.plan(nil, []string{"@cli"})
	if err != nil {
		t.Fatal(err)
	}
	if err := options.sync(out, files, func(string) error { return os.ErrClosed }); err != os.ErrClosed {
		t.Fatal(err)
	}
	run(t, "interrupted", append(args, "--check")...)
	run(t, "interrupted", append(args, "--revision", "other")...)
	run(t, "", args...)
	run(t, "", append(args, "--check")...)
	target := filepath.Join(out, "other", "read.feature")
	write(t, target, []byte("user edit"))
	run(t, "changed", append(args, "--prune", "--scenario", "F-006-01")...)
	if string(read(t, target)) != "user edit" {
		t.Fatal("removed changed output")
	}
	original := read(t, filepath.Join(out, featureIndexName))
	write(t, filepath.Join(out, featureIndexName), bytes.Replace(original, []byte("cli/init.feature"), []byte("../unsafe.feature"), 1))
	run(t, "unsafe", args...)
	if err := os.Symlink(out, filepath.Join(dir, "link")); err == nil {
		run(t, "linked", append(args, "--out", filepath.Join(dir, "link"))...)
	}
}

func TestFeatureWorkspaceDefaults(t *testing.T) {
	dir, out, args := featureWorkspace(t)
	file := filepath.Join(dir, "a.ton")
	write(t, file, bytes.Replace(read(t, file), []byte(`, path = "cli/init.feature"`), nil, 1))
	run(t, "", args...)
	if !strings.Contains(string(read(t, filepath.Join(out, "a.feature"))), "@F-006-01") {
		t.Fatal("missing default path")
	}
	run(t, "usage", append(args, "--check", "--prune")...)
	write(t, filepath.Join(dir, "b.ton"), read(t, "../../docs/examples/discount.ldl.ton"))
	run(t, "expected ldl-requirements", args...)
}
