package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func recoverySandbox(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	for _, v := range []string{"HOME", "AppData", "XDG_CONFIG_HOME"} {
		t.Setenv(v, home)
	}
	root, err := recoveryRoot()
	if err != nil || !strings.HasPrefix(root, home) {
		t.Fatal(root, err)
	}
	return root
}

func saveRows(t *testing.T, dir string) []replacement {
	t.Helper()
	var rows []replacement
	for _, name := range []string{"a", "b", "c"} {
		path := filepath.Join(dir, name+".ton")
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		original := read(t, path)
		next := append([]byte("// "+name+"\n"), original...)
		rows = append(rows, replacement{path, original, next, info})
	}
	return rows
}

func saveFixture(t *testing.T) []replacement {
	t.Helper()
	dir := t.TempDir()
	data := read(t, draftFile(t))
	for _, name := range []string{"a", "b", "c"} {
		write(t, filepath.Join(dir, name+".ton"), data)
	}
	return saveRows(t, dir)
}

func TestRecoveryAfterProcessExit(t *testing.T) {
	if dir := os.Getenv("LDL_TEST_CRASH_DIR"); dir != "" {
		root, err := recoveryRoot()
		if err != nil {
			t.Fatal(err)
		}
		err = saveGroup(root, saveRows(t, dir), func(n int) error {
			if strconv.Itoa(n) == os.Getenv("LDL_TEST_CRASH_AFTER") {
				os.Exit(77)
			}
			return nil
		})
		t.Fatal("did not interrupt", err)
	}
	for _, n := range []int{1, 2, 3} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			recoverySandbox(t)
			rows := saveFixture(t)
			cmd := exec.Command(os.Args[0], "-test.run=^TestRecoveryAfterProcessExit$")
			cmd.Env = append(os.Environ(), "LDL_TEST_CRASH_DIR="+filepath.Dir(rows[0].path), "LDL_TEST_CRASH_AFTER="+strconv.Itoa(n))
			output, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 77 {
				t.Fatal(err, string(output))
			}
			var ids []string
			if err := json.Unmarshal([]byte(run(t, "", "recover")), &ids); err != nil || len(ids) != 1 {
				t.Fatal(ids, err)
			}
			preview := run(t, "", "recover", ids[0])
			if strings.Count(preview, `"state": "restore"`) != n {
				t.Fatal(preview)
			}
			for i, row := range rows {
				if bytes.Equal(read(t, row.path), row.next) != (i < n) {
					t.Fatal("wrong progress")
				}
			}
			run(t, "", "recover", ids[0], "--apply")
			for _, row := range rows {
				if !bytes.Equal(read(t, row.path), row.original) {
					t.Fatal(row.path)
				}
				run(t, "", "read", row.path)
			}
			files, _ := os.ReadDir(filepath.Dir(rows[0].path))
			if len(files) != 3 || strings.TrimSpace(run(t, "", "recover")) != "[]" {
				t.Fatal(files)
			}
		})
	}
}

func TestRecoveryRejectsLaterChanges(t *testing.T) {
	root := recoverySandbox(t)
	rows := saveFixture(t)
	err := saveGroup(root, rows, func(n int) error { return fmt.Errorf("injected failure") })
	if err == nil || !strings.Contains(err.Error(), "ldl recover ") {
		t.Fatal(err)
	}
	id := strings.Split(err.Error(), "ldl recover ")[1]
	write(t, rows[2].path, []byte("later edit"))
	run(t, "c.ton", "recover", id, "--apply")
	if !bytes.Equal(read(t, rows[0].path), rows[0].next) {
		t.Fatal("partial rollback")
	}
	write(t, rows[2].path, rows[2].original)
	guard, err := guardJournal(filepath.Join(root, ".guard"))
	if err != nil {
		t.Fatal(err)
	}
	run(t, "cannot lock", "recover", id, "--apply")
	guard.Close()
	run(t, "", "recover", id, "--apply")
	run(t, "expected ldl recover", "recover", "../escape")
}

func TestMultiFileSession(t *testing.T) {
	recoverySandbox(t)
	rows := saveFixture(t)
	h := &mcpHost{}
	for _, r := range rows {
		h.files = append(h.files, workspace.File{Path: r.path})
	}
	invokeTool(t, h, "save_all", fields{}, true)
	for _, r := range rows {
		invokeTool(t, h, "update", fields{"file": r.path, "kind": "policy", "id": "P001", "properties": fields{"requirement": "Revised."}}, false)
	}
	if _, problem := h.call(encode(fields{"name": "ldl_save_all", "arguments": fields{"file": rows[0].path}})); problem == nil {
		t.Fatal("save_all accepted a path")
	}
	h.files[1].ReadOnly = true
	invokeTool(t, h, "save_all", fields{}, true)
	h.files[1].ReadOnly = false
	write(t, rows[2].path, rows[2].next)
	invokeTool(t, h, "save_all", fields{}, true)
	if !bytes.Equal(read(t, rows[0].path), rows[0].original) {
		t.Fatal("partial write")
	}
	invokeTool(t, h, "discard", fields{"file": rows[2].path}, false)
	invokeTool(t, h, "save_all", fields{}, false)
	for _, r := range rows[:2] {
		if !bytes.Contains(read(t, r.path), []byte("Revised.")) || h.buffers[r.path].dirty() {
			t.Fatal("missed edit")
		}
	}
}

func TestPreflightAndConcurrentWriters(t *testing.T) {
	root := recoverySandbox(t)
	rows := saveFixture(t)
	for _, r := range rows {
		r.next[0] = '!'
		if err := saveGroup(root, rows, nil); err == nil {
			t.Fatal("invalid candidate")
		}
		r.next[0] = '/'
	}
	lock := rows[2].path + ".ldl-lock"
	write(t, lock, nil)
	if err := saveGroup(root, rows, nil); err == nil {
		t.Fatal("missing lock check")
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(read(t, rows[0].path), rows[0].original) {
		t.Fatal("partial write")
	}
	r := rows[0]
	done := make(chan error, 2)
	for range 2 {
		go func() { done <- commitDraft(r.path, r.original, r.next, r.info) }()
	}
	a, b := <-done, <-done
	if (a == nil) == (b == nil) {
		t.Fatal(a, b)
	}
	info, err := os.Stat(r.path)
	if err != nil || info.Mode() != r.info.Mode() {
		t.Fatal(info, err)
	}
	if err := r.stage(filepath.Join(t.TempDir(), "missing", "tmp")); err == nil {
		t.Fatal("missing stage failure")
	}
}
