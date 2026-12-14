package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tryImport(t *testing.T, input, problem string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	err := runCLI(args, strings.NewReader(input), &out, os.DirFS("../.."), "test")
	if problem == "" && err != nil || problem != "" && (err == nil || !strings.Contains(err.Error(), problem)) {
		t.Fatalf("%v: expected %q, got %v\n%s", args, problem, err, out.String())
	}
	return out.String()
}

func importLibraryFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "alpha.ldl.ton"), []byte(featureDraft))
	write(t, filepath.Join(dir, "docs", "feature.ldl"), read(t, "../../docs/examples/bootstrap.requirements.ton"))
	write(t, filepath.Join(dir, "other.ton"), []byte(`{ note = "ordinary TON" }`))
	write(t, filepath.Join(dir, "broken.ldl.ton"), []byte("{"))
	write(t, filepath.Join(dir, "notes.txt"), []byte("ignore"))
	return dir
}

func TestLibraryImport(t *testing.T) {
	src := importLibraryFixture(t)
	dest := filepath.Join(t.TempDir(), "new project")
	args := []string{"LibraryImport", src, "--targetdir", dest}
	view := tryImport(t, "1\n3\nimport\ny\n", "", args...)
	for _, want := range []string{"[ ] alpha.ldl.ton", "[x] feature.ldl", "Selected (2)", "docs/feature.ldl", "Imported 2"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q\n%s", want, view)
		}
	}
	for _, name := range []string{"alpha.ldl.ton", "docs/feature.ldl"} {
		if !bytes.Equal(read(t, filepath.Join(src, name)), read(t, filepath.Join(dest, name))) {
			t.Fatal(name)
		}
	}
	if strings.Contains(view, "notes.txt") || strings.Contains(view, "other.ton") {
		t.Fatal(view)
	}
	if err := os.Remove(filepath.Join(dest, "alpha.ldl.ton")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dest, "docs", "feature.ldl"), []byte("local edit"))
	tryImport(t, "a\nimport\ny\n", "already exists", args...)
	if _, err := os.Stat(filepath.Join(dest, "alpha.ldl.ton")); !os.IsNotExist(err) || string(read(t, filepath.Join(dest, "docs", "feature.ldl"))) != "local edit" {
		t.Fatal("wrote before checking all destinations")
	}
}

func TestLibraryImportDefaultAndCancel(t *testing.T) {
	src := importLibraryFixture(t)
	project := t.TempDir()
	t.Chdir(project)
	for _, input := range []string{"q\n", "a\n", "1\nimport\nn\nq\n", "import\nq\n", "a\nimport\n"} {
		view := tryImport(t, input, "", "library-import", src)
		if !strings.Contains(view, "Cancelled") {
			t.Fatal(view)
		}
		if entries, err := os.ReadDir(project); err != nil || len(entries) > 0 {
			t.Fatal(entries, err)
		}
	}
	tryImport(t, "3\nimport\ny\n", "", "library-import", src)
	if _, err := os.Stat("alpha.ldl.ton"); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if !bytes.Equal(read(t, "docs/feature.ldl"), read(t, filepath.Join(src, "docs/feature.ldl"))) {
		t.Fatal("wrong destination")
	}
	tryImport(t, "", "usage", "LibraryImport")
	tryImport(t, "", "no valid LDL", "LibraryImport", t.TempDir())
	if !strings.Contains(run(t, "", "licenses"), "golang.org/x/term") {
		t.Fatal("missing license")
	}
}

func TestLibraryImportConcurrentCreator(t *testing.T) {
	dest := t.TempDir()
	root, err := os.OpenRoot(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	entries := []importEntry{{name: "first.ton", hash: digest([]byte("one"))}, {name: "second.ton", hash: digest([]byte("two"))}}
	write(t, filepath.Join(dest, "second.ton"), []byte("another writer"))
	if err := installSelection(root, entries, output{"first.ton": []byte("one"), "second.ton": []byte("two")}); err == nil {
		t.Fatal("overwrote existing destination")
	}
	left, err := os.ReadDir(dest)
	if err != nil || len(left) != 1 || string(read(t, filepath.Join(dest, "second.ton"))) != "another writer" {
		t.Fatal(left, err)
	}
}
