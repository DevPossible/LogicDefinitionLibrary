package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscovery(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"z.ton", "a.ton", "sub/a.ton", "sub/extra.ton", "test.workspace.ton", "z.bundle.ton", "generated/a.ton", ".git/x.ton", "note.md"} {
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
	if err != nil || len(files) != 2 || filepath.Base(files[0].Path) != "a.ton" {
		t.Fatal(files, err)
	}
	s.Recursive = true
	s.Include = []string{"*.ton"}
	s.Exclude = []string{"sub/extra*"}
	s.ReadOnly = []string{"sub/*"}
	files, err = s.Discover(dir)
	if err != nil || len(files) != 3 || !files[1].ReadOnly || files[0].ReadOnly {
		t.Fatal(files, err)
	}
	for _, key := range []string{"", "a.ton", "../a.ton", "note.md"} {
		if _, err := Select(files, key); err == nil {
			t.Fatal(key)
		}
	}
	if f, err := Select(files, files[1].Path); err != nil || f != files[1] {
		t.Fatal(f, err)
	}
	if f, err := Select(files, "z.ton"); err != nil || f != files[2] {
		t.Fatal(f, err)
	}
	if f, err := Select(files[:1], ""); err != nil || f != files[0] {
		t.Fatal(f, err)
	}
	for _, bad := range []Scope{
		{}, {Files: []string{"a.ton"}, Folder: "."}, {Files: []string{"a.ton", "a.ton"}}, {Files: []string{"../file.ton"}},
		{Folder: "../"}, {Folder: ".", Include: []string{"["}}, {Folder: ".", Exclude: []string{"*"}},
		{Files: []string{"missing"}}, {Files: []string{"sub"}}, {Folder: "z.ton"}, {Files: []string{""}},
		{Files: []string{"a.ton"}, Recursive: true},
	} {
		if _, err := bad.Discover(dir); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "sub"), filepath.Join(dir, "linked")); err == nil {
		if _, err := (Scope{Files: []string{"linked/a.ton"}}).Discover(dir); err == nil {
			t.Fatal("accepted linked file")
		}
		if _, err := (Scope{Folder: "linked"}).Discover(dir); err == nil {
			t.Fatal("accepted linked folder")
		}
	}
}

func TestScopeCreation(t *testing.T) {
	s := Scope{Folder: ".", Recursive: true, Include: []string{"*.ton"}, Exclude: []string{"private/*"}, ReadOnly: []string{"copy.ton"}}
	for _, path := range []string{".git/a.ton", "../test.ton", "generated/x.ton", "private/a.ton", "foo/copy.ton", "x.workspace.ton", "x.bundle.ton", "foo\\x.ton", "a.txt"} {
		if s.AllowsCreation(path) {
			t.Fatal(path)
		}
	}
	if !s.AllowsCreation("open/first.ton") {
		t.Fatal("missing writable folder")
	}
	s.Recursive = false
	if s.AllowsCreation("open/first.ton") || !s.AllowsCreation("first.ton") {
		t.Fatal("depth limit")
	}
}
