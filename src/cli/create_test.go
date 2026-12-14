package cli

import (
	"bytes"
	"encoding/json"
	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateRequirements(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "work.ton")
	args := []string{"create", file, "--id", "F-1", "--title", "Review", "--tags", "@agent", "--background", "Given setup"}
	preview := run(t, "", append(args, "--dry-run")...)
	if _, err := os.Stat(file); !os.IsNotExist(err) || !strings.Contains(preview, "FE1") {
		t.Fatal(preview)
	}
	run(t, "", args...)
	before := read(t, file)
	run(t, "exists", args...)
	if !bytes.Equal(before, read(t, file)) || !strings.Contains(run(t, "", "get", file, "feature", "FE1"), "F-1") {
		t.Fatal("invalid create")
	}
	run(t, "invalid", "create", filepath.Join(dir, "bad.ton"), "--title", "X", "--id", "bad id")
	run(t, "usage", "create")
}

func TestMCPCreate(t *testing.T) {
	dir := t.TempDir()
	manifest := filepath.Join(dir, "project.workspace.ton")
	write(t, manifest, []byte(`{specVersion="1.0",format="ldl-workspace-draft/1",folder=".",include=["*.requirements.ton"],readOnly=["fixed*"],exclude=["private*"]}`))
	scope := scopeOptions{manifest: manifest}
	run(t, "permitted", "create", "fixed.requirements.ton", "--workspace", manifest, "--title", "Review", "--id", "F-1")
	run(t, "", "create", "first.requirements.ton", "--workspace", manifest, "--title", "Review", "--id", "F-1", "--dry-run")
	h, err := scope.host()
	if err != nil {
		t.Fatal(err)
	}
	req := fields{"file": "work.requirements.ton", "id": "F-1", "title": "Review"}
	for _, file := range []string{"fixed.requirements.ton", "private.requirements.ton", "../work.requirements.ton", "other.ton", "nested/new.requirements.ton", filepath.Join(dir, "new.requirements.ton")} {
		invokeTool(t, h, "create", fields{"file": file, "id": "F-1", "title": "Review"}, true)
	}
	invokeTool(t, &mcpHost{files: []workspace.File{{Path: manifest}}}, "create", req, true)
	var report fields
	if err := json.Unmarshal([]byte(invokeTool(t, h, "create", req, false)), &report); err != nil {
		t.Fatal(err)
	}
	if len(h.files) != 0 {
		t.Fatal("preview registered a file")
	}
	req["apply"] = true
	invokeTool(t, h, "create", req, true)
	req["ifSha256"] = report["sha256"]
	invokeTool(t, h, "create", req, false)
	invokeTool(t, h, "create", req, true)
	invokeTool(t, h, "add", fields{"kind": "scenario", "id": "A", "properties": fields{"title": "First"}}, false)
	invokeTool(t, h, "save", fields{}, false)
	if !strings.Contains(invokeTool(t, h, "get", fields{"id": "SC1"}, false), "First") {
		t.Fatal("not editable")
	}
	scope.readOnly = true
	h, err = scope.host()
	if err != nil {
		t.Fatal(err)
	}
	invokeTool(t, h, "create", fields{"file": "next.requirements.ton", "title": "Next", "id": "N"}, true)
	var out bytes.Buffer
	if err := serveMCP(strings.NewReader(""), &out, []string{"--stdio", "--folder", t.TempDir()}, "test"); err != nil {
		t.Fatal(err)
	}
}
