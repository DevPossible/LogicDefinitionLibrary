package cli

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportBrowserKeys(t *testing.T) {
	b := importBrowser{entries: []importEntry{{name: "a/nested.ton"}, {name: "b.ton"}, {name: "c.ton"}}, folded: map[string]bool{}}
	press := func(key string) (bool, bool) {
		t.Helper()
		cmd, err := readImportKey(bufio.NewReader(strings.NewReader(key)))
		if err != nil {
			t.Fatal(err)
		}
		return b.action(cmd, b.rows(), 2)
	}
	press("\x1b[C")
	press("\x1b[B")
	press(" ")
	press("\x1b[A")
	press("\x1b[D")
	if len(b.rows()) != 3 || len(b.selection()) != 1 {
		t.Fatal("collapse lost selection")
	}
	press("\x1b[6~")
	if b.cursor != 2 {
		t.Fatal(b.cursor)
	}
	press("\x1b[5~")
	press("a")
	press("]")
	view := b.screen(b.rows(), 80, 2, true)
	if !strings.Contains(view, "Selected (3)") || !strings.Contains(view, "c.ton") || !strings.Contains(view, "Enter review") || b.offset != 1 {
		t.Fatal(view)
	}
	press("[")
	press("\r")
	if !strings.Contains(b.screen(b.rows(), 80, 2, true), "Copy 3 selected") {
		t.Fatal("missing confirmation")
	}
	press("n")
	press("a")
	if len(b.selection()) != 0 || b.offset != 0 {
		t.Fatal("failed to clear")
	}
	press(" ")
	press("j")
	press(" ")
	press("\r")
	if done, ok := press("Y"); !done || !ok {
		t.Fatal("confirmation failed")
	}
	if done, ok := press("\x03"); !done || ok {
		t.Fatal("ctrl-c did not cancel")
	}
	if _, err := readImportKey(bufio.NewReader(strings.NewReader(""))); err != io.EOF {
		t.Fatal(err)
	}
	if got := fitImportText("long\x1bfilename.ton", 11); strings.Contains(got, "\x1b") || !strings.HasSuffix(got, ".ton") {
		t.Fatal(got)
	}
}

func TestImportGuards(t *testing.T) {
	src := importLibraryFixture(t)
	dest := filepath.Join(t.TempDir(), "out")
	items, skipped, err := scanLibrary(src)
	if err != nil || len(items) != 2 || skipped != 2 {
		t.Fatal(items, skipped, err)
	}
	for _, bad := range [][]importEntry{nil, {{name: "../other.ton"}}, {items[0], items[0]}} {
		if err := copySelection(src, dest, bad); err == nil {
			t.Fatal(bad)
		}
	}
	write(t, filepath.Join(src, "docs", "feature.ldl"), []byte(featureDraft))
	if err := copySelection(src, dest, items); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("created a partial target")
	}
	if err := os.Symlink(src, dest); err == nil {
		if err := copySelection(src, dest, items); err == nil || !strings.Contains(err.Error(), "linked") {
			t.Fatal(err)
		}
	}
	tryImport(t, "", "usage", "LibraryImport", src, "--targetdir", "")
	if !strings.Contains(tryImport(t, "", "", "LibraryImport", "--help"), "targetdir") {
		t.Fatal("missing help")
	}
	if !strings.Contains(tryImport(t, "x\nq\n", "", "LibraryImport", src), "Unknown command") {
		t.Fatal("missing input feedback")
	}
}
