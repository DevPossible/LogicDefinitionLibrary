package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func TestCreateRequirements(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "work.ldl")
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
	run(t, "invalid", "create", filepath.Join(dir, "bad.ldl"), "--title", "X", "--id", "bad id")
	run(t, "usage", "create")
}

func TestCreateCompetingWriters(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "one.ldl")
	start := make(chan struct{})
	type result struct {
		report fields
		err    error
	}
	results := make(chan result, 2)
	for _, id := range []string{"A", "B"} {
		req := createRequest{File: file, ID: id, Title: id}
		preview, err := req.write(context.Background(), false)
		if err != nil {
			t.Fatal(err)
		}
		req.Apply, req.Expected = true, preview["sha256"].(string)
		go func() {
			<-start
			report, err := req.write(context.Background(), true)
			results <- result{report, err}
		}()
	}
	close(start)
	first, second := <-results, <-results
	if (first.err == nil) == (second.err == nil) {
		t.Fatalf("expected a single winner, got %v and %v", first.err, second.err)
	}
	if first.err != nil {
		first = second
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || string(read(t, file)) != first.report["document"] {
		t.Fatalf("unexpected files or content after competing creates: %v, %v", files, err)
	}
}

func TestMCPCreate(t *testing.T) {
	dir := t.TempDir()
	manifest := filepath.Join(dir, "project.workspace.ldl")
	write(t, manifest, []byte(`{specVersion="1.0",format="ldl-workspace-draft/1",folder=".",include=["*.requirements.ldl"],readOnly=["fixed*"],exclude=["private*"]}`))
	scope := scopeOptions{manifest: manifest}
	run(t, "permitted", "create", "fixed.requirements.ldl", "--workspace", manifest, "--title", "Review", "--id", "F-1")
	run(t, "", "create", "first.requirements.ldl", "--workspace", manifest, "--title", "Review", "--id", "F-1", "--dry-run")
	h, err := scope.host()
	if err != nil {
		t.Fatal(err)
	}
	req := fields{"file": "work.requirements.ldl", "id": "F-1", "title": "Review"}
	for _, file := range []string{"fixed.requirements.ldl", "private.requirements.ldl", "../work.requirements.ldl", "other.ldl", "nested/new.requirements.ldl", filepath.Join(dir, "new.requirements.ldl")} {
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
	invokeTool(t, h, "create", fields{"file": "next.requirements.ldl", "title": "Next", "id": "N"}, true)
	var out bytes.Buffer
	if err := serveMCP(strings.NewReader(""), &out, []string{"--stdio", "--folder", t.TempDir()}, "test"); err != nil {
		t.Fatal(err)
	}
}
