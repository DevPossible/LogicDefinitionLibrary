package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func renamePreview(t *testing.T, s string) string {
	t.Helper()
	var v struct {
		SHA256        string
		RequiresRepin bool
		Files         []fields
	}
	if err := json.Unmarshal([]byte(s), &v); err != nil || v.SHA256 == "" || !v.RequiresRepin || len(v.Files) < 2 {
		t.Fatal(s, err)
	}
	return v.SHA256
}

func TestRenameWorkspaceOperation(t *testing.T) {
	recoverySandbox(t)
	dir := fixture(t)
	round, discount, manifest := filepath.Join(dir, "round.ldl.ton"), filepath.Join(dir, "discount.ldl.ton"), filepath.Join(dir, "ldl.ton")
	before := read(t, round)
	args := []string{"rename-workspace", round, "operation", "nearest", "rounded", "--folder", dir}
	preview := run(t, "", args...)
	if !strings.Contains(preview, "calls/0") || !strings.Contains(preview, "sources/1/sha256") || !bytes.Equal(before, read(t, round)) {
		t.Fatal(preview)
	}
	hash := renamePreview(t, preview)
	apply := append(args, "--apply", "--if-sha256", hash)
	run(t, "--repin", apply...)
	stale := read(t, manifest)
	write(t, manifest, append(stale, ' '))
	run(t, "stale workspace", append(apply, "--repin")...)
	if !bytes.Equal(before, read(t, round)) {
		t.Fatal("changed before apply")
	}
	write(t, manifest, stale)
	run(t, "", append(apply, "--repin")...)
	if !bytes.Contains(read(t, discount), []byte("round.rounded")) || !strings.Contains(run(t, "", "plan", "--manifest", manifest), "#rounded") {
		t.Fatal("missing call")
	}
	args = []string{"rename-workspace", discount, "operation", "root", "savings", "--folder", dir}
	hash = renamePreview(t, run(t, "", args...))
	run(t, "", append(args, "--apply", "--if-sha256", hash, "--repin")...)
	if !strings.Contains(run(t, "", "plan", "--manifest", manifest), "#savings") {
		t.Fatal("missing root")
	}
}

func TestRenameWorkspaceGovernance(t *testing.T) {
	recoverySandbox(t)
	dir := t.TempDir()
	g, c := filepath.Join(dir, "governance.ldl.ton"), filepath.Join(dir, "consumer.ton")
	write(t, g, read(t, governanceExample))
	write(t, c, read(t, consumerGovernance))
	h := &mcpHost{files: []workspace.File{{Path: g}, {Path: c, ReadOnly: true}}}
	args := fields{"file": g, "kind": "policy", "id": "P003", "newId": "auditChanges"}
	if !strings.Contains(invokeTool(t, h, "rename_workspace", args, true), "read-only") {
		t.Fatal("missed read-only dependent")
	}
	h.files[1].ReadOnly = false
	invokeTool(t, h, "update", fields{"file": g, "kind": "policy", "id": "P003", "properties": fields{"requirement": "Test."}}, false)
	invokeTool(t, h, "rename_workspace", args, true)
	invokeTool(t, h, "discard", fields{"file": g}, false)
	preview := invokeTool(t, h, "rename_workspace", args, false)
	if !strings.Contains(preview, "evidence/0/policy") {
		t.Fatal(preview)
	}
	args["apply"], args["repin"], args["ifSha256"] = true, true, renamePreview(t, preview)
	invokeTool(t, h, "rename_workspace", args, false)
	if !strings.Contains(run(t, "", "plan", "--governance", c), "#auditChanges") {
		t.Fatal("evidence lost")
	}
	args = fields{"file": g, "kind": "set", "id": "dataProtection", "newId": "protection"}
	preview = invokeTool(t, h, "rename_workspace", args, false)
	if !strings.Contains(preview, "scopes/0/sets/0") {
		t.Fatal(preview)
	}
	args["apply"], args["repin"], args["ifSha256"] = true, true, renamePreview(t, preview)
	invokeTool(t, h, "rename_workspace", args, false)
	if !strings.Contains(run(t, "", "plan", "--governance", c), "#protection") {
		t.Fatal("set lost")
	}
	write(t, c, read(t, consumerGovernance))
	args = fields{"file": g, "kind": "policy", "id": "P001", "newId": "other"}
	if !strings.Contains(invokeTool(t, h, "rename_workspace", args, true), "stale pin") {
		t.Fatal("missed stale source")
	}
}

func TestIncrementalMatchesRebuild(t *testing.T) {
	path := draftFile(t)
	h := &mcpHost{files: []workspace.File{{Path: path}}}
	check := func() {
		t.Helper()
		for _, action := range []string{"list", "references", "impact"} {
			q := fields{}
			args := []string{action, path}
			if action != "list" {
				q["kind"], q["id"] = "decision", "ADR1"
				args = append(args, "decision", "ADR1")
			}
			got := invokeTool(t, h, action, q, false)
			if want := run(t, "", args...); got != want {
				t.Fatalf("incremental %s differs from full rebuild", action)
			}
		}
	}
	check()
	run(t, "", "add", path, "policy", "disposable", "--requirement", "Test.", "--applies-to", "review", "--decisions", "ADR1")
	check()
	run(t, "", "rename", path, "policy", "disposable", "another")
	check()
	run(t, "", "remove", path, "policy", "another")
	check()
	write(t, path, append([]byte("// External edit\n"), read(t, path)...))
	check()
}

func TestRenameWorkspaceRejectsAmbiguousLibrary(t *testing.T) {
	dir := fixture(t)
	file := filepath.Join(dir, "discount.ldl.ton")
	write(t, filepath.Join(dir, "second.ton"), read(t, file))
	run(t, "ambiguous", "rename-workspace", file, "operation", "root", "savings", "--folder", dir)
	run(t, "unknown operation", "rename", file, "operation", "other", "savings")
	run(t, "invalid new operation", "rename", file, "operation", "root", "1invalid")
}
