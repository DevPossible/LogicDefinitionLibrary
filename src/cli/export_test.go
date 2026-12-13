package cli

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestExportKit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "offline kit")
	run(t, "either", "export")
	run(t, "either", "export", "--out", dir, "--list")
	names := strings.Split(strings.TrimSpace(run(t, "", "export", "--list")), "\n")
	if !slices.IsSorted(names) || slices.Contains(names, "scripts/reviews.skill.in") {
		t.Fatal("unexpected inventory")
	}
	run(t, "", "export", "--out", dir)
	for _, name := range names {
		if !filepath.IsLocal(name) || len(read(t, filepath.Join(dir, name))) == 0 {
			t.Fatalf("invalid export %q", name)
		}
	}
	for _, name := range []string{"README.md", "docs/design.md", "skills/ldl-extract/SKILL.md", "skills/ldl-extract/references/draft.md"} {
		if !bytes.Equal(read(t, filepath.Join(dir, name)), read(t, filepath.Join("../..", name))) {
			t.Fatal(name)
		}
	}
	helper := filepath.Join(dir, "ldl-helper")
	if string(read(t, filepath.Join(helper, "VERSION"))) != "0.3.0" || !bytes.Equal(read(t, filepath.Join(helper, "ldl.ps1")), read(t, "../../src/ldl.ps1")) {
		t.Fatal("helper version or contents")
	}
	skill := filepath.Join(dir, "skills/ldl-sales-reviews")
	text := string(read(t, filepath.Join(skill, "SKILL.md")))
	if !strings.Contains(text, "sales.reviews.summary - summary(id)") || strings.Contains(text, "{version}") {
		t.Fatal("unrendered catalog")
	}
	for _, name := range []string{"consumer.json", "reviews.ldl.json", "checkout.ldl.json", "Get-ReviewPlan.ps1", "Convert-ReviewLibrary.ps1"} {
		data := read(t, filepath.Join(skill, "bundle", name))
		if !bytes.Equal(data, read(t, filepath.Join(helper, "bundle", name))) || !strings.Contains(text, fmt.Sprintf("%s sha256:%x", name, sha256.Sum256(data))) {
			t.Fatal(name)
		}
	}
	write(t, filepath.Join(dir, "README.md"), []byte("local edits"))
	run(t, "new directory", "export", "--out", dir)
	if string(read(t, filepath.Join(dir, "README.md"))) != "local edits" {
		t.Fatal("export replaced local edits")
	}
}

func TestExportErrors(t *testing.T) {
	if err := exportKit(io.Discard, fstest.MapFS{}, "dev", "", true); err == nil {
		t.Fatal("accepted empty bundle")
	}
	for _, raw := range []string{"?", "{}", string(read(t, "../../docs/examples/reviews.ldl.json"))} {
		files := output{"docs/examples/reviews.ldl.json": []byte(raw)}
		if err := files.addReviewSkill(); err == nil {
			t.Fatal("accepted incomplete library or bundle")
		}
	}
	dir := t.TempDir()
	if err := writeNew(filepath.Join(dir, "new"), output{"../unexpected": nil}); err == nil {
		t.Fatal("accepted non-local path")
	}
	if _, err := os.Stat(filepath.Join(dir, "unexpected")); !os.IsNotExist(err) {
		t.Fatal("path escaped new directory")
	}
}
