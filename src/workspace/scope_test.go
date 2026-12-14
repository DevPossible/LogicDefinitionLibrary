package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscovery(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"z.ldl", "a.ldl", "sub/a.ldl", "sub/extra.ldl", "test.workspace.ldl", "z.bundle.ldl", "generated/a.ldl", ".git/x.ldl", "note.md"} {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := Scope{Folder: "."}
	files, err := s.Discover(dir)
	if err != nil || len(files) != 2 || filepath.Base(files[0].Path) != "a.ldl" {
		t.Fatal(files, err)
	}
	s.Recursive = true
	s.Include = []string{"*.ldl"}
	s.Exclude = []string{"sub/extra*"}
	s.ReadOnly = []string{"sub/*"}
	files, err = s.Discover(dir)
	if err != nil || len(files) != 3 || !files[1].ReadOnly || files[0].ReadOnly {
		t.Fatal(files, err)
	}
	for _, key := range []string{"", "a.ldl", "../a.ldl", "note.md"} {
		if _, err := Select(files, key); err == nil {
			t.Fatal(key)
		}
	}
	if f, err := Select(files, files[1].Path); err != nil || f != files[1] {
		t.Fatal(f, err)
	}
	if f, err := Select(files, "z.ldl"); err != nil || f != files[2] {
		t.Fatal(f, err)
	}
	if f, err := Select(files[:1], ""); err != nil || f != files[0] {
		t.Fatal(f, err)
	}
	for _, bad := range []Scope{
		{}, {Files: []string{"a.ldl"}, Folder: "."}, {Files: []string{"a.ldl", "a.ldl"}}, {Files: []string{"../file.ldl"}},
		{Folder: "../"}, {Folder: ".", Include: []string{"["}}, {Folder: ".", Exclude: []string{"*"}},
		{Files: []string{"missing"}}, {Files: []string{"sub"}}, {Folder: "z.ldl"}, {Files: []string{""}},
		{Files: []string{"a.ldl"}, Recursive: true},
	} {
		if _, err := bad.Discover(dir); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "sub"), filepath.Join(dir, "linked")); err == nil {
		if _, err := (Scope{Files: []string{"linked/a.ldl"}}).Discover(dir); err == nil {
			t.Fatal("accepted linked file")
		}
		if _, err := (Scope{Folder: "linked"}).Discover(dir); err == nil {
			t.Fatal("accepted linked folder")
		}
	}
}

func TestDocumentExtensions(t *testing.T) {
	dir := t.TempDir()
	s := Scope{Folder: dir}
	for _, name := range []string{"a.ldl", "b.ldl.ton", "old.ton", "scope.workspace.ldl", "scope.workspace.ton", "a.bundle.ldl", "a.bundle.ton", ".hidden.ldl", "other.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
		want := name == "a.ldl" || name == "b.ldl.ton" || name == "old.ton"
		if s.AllowsCreation(name) != want {
			t.Errorf("wrong creation permission for %s", name)
		}
	}
	files, err := s.Discover("")
	if err != nil || len(files) != 3 {
		t.Fatal(files, err)
	}
	s.Include = []string{"*.ldl"}
	files, err = s.Discover("")
	if err != nil || len(files) != 1 || filepath.Base(files[0].Path) != "a.ldl" || s.AllowsCreation("old.ton") {
		t.Fatal(files, err)
	}
}

func TestScopeCreation(t *testing.T) {
	s := Scope{Folder: ".", Recursive: true, Include: []string{"*.ldl"}, Exclude: []string{"private/*"}, ReadOnly: []string{"copy.ldl"}}
	for _, path := range []string{".git/a.ldl", "../test.ldl", "generated/x.ldl", "private/a.ldl", "foo/copy.ldl", "x.workspace.ldl", "x.bundle.ldl", "foo\\x.ldl", "a.txt"} {
		if s.AllowsCreation(path) {
			t.Fatal(path)
		}
	}
	if !s.AllowsCreation("open/first.ldl") {
		t.Fatal("missing writable folder")
	}
	s.Recursive = false
	if s.AllowsCreation("open/first.ldl") || !s.AllowsCreation("first.ldl") {
		t.Fatal("depth limit")
	}
}
