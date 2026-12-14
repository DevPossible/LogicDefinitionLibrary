package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func queryPage(t *testing.T, args ...string) workspace.Page {
	t.Helper()
	var page workspace.Page
	if err := json.Unmarshal([]byte(run(t, "", args...)), &page); err != nil {
		t.Fatal(err)
	}
	return page
}

func TestWorkspaceQuery(t *testing.T) {
	dir := fixture(t)
	round := filepath.Join(dir, "round.ldl.ton")
	discount := filepath.Join(dir, "discount.ldl.ton")
	issue(t, round)
	page := queryPage(t, "list", "--folder", dir, "--kind", "case", "--limit", "2")
	if page.Total != 15 || len(page.Items) != 2 || *page.Next != 2 || page.Items[0].Excerpt != "" {
		t.Fatal(page)
	}
	run(t, "ambiguous", "get", "--file", round, "--file", discount, "case", "tie")
	run(t, "unknown entity", "get", round, "case", "zz")
	run(t, "limit", "search", round, "tie", "--limit", "200")
	page = queryPage(t, "get", "--folder", dir, "case", "TC2", "--document", "round.ldl.ton")
	m := page.Items[0]
	data := read(t, round)
	if m.ID != "tie" || m.Excerpt != string(data[m.Start:m.End]) || m.Line != bytes.Count(data[:m.Start], []byte("\n"))+1 || m.SHA256 != digest(data) {
		t.Fatal(m)
	}
	page = queryPage(t, "references", round, "requirement", "RQ1")
	if page.Total != 4 {
		t.Fatal(page)
	}
	page = queryPage(t, "impact", "--folder", dir, "operation", "root", "--document", "round.ldl.ton")
	if page.Total != 2 || page.Items[0].Path != discount || len(page.Items[1].Via) != 2 {
		t.Fatal(page)
	}
	page = queryPage(t, "search", round, "RANGE", "--kind", "case")
	if page.Total != 1 || page.Items[0].ID != "zero-divisor" {
		t.Fatal(page)
	}
	page = queryPage(t, "get", "../../docs/examples/reviews.ldl.ton", "function", "sales.reviews.label")
	if !strings.Contains(page.Items[0].Excerpt, "label(id)") {
		t.Fatal(page)
	}
	page = queryPage(t, "impact", "../../docs/examples/governance.ldl.ton", "decision", "ADR1")
	if page.Total != 3 || page.Items[2].ID != "sales" {
		t.Fatal(page)
	}
	page = queryPage(t, "list", "--folder", "../../docs/examples", "--kind", "function")
	if page.Total < 6 || len(page.Unresolved) != 0 {
		t.Fatal(page)
	}
	page = queryPage(t, "references", "../../docs/examples/checkout.ldl.ton", "process", "quote")
	if page.Total != 2 {
		t.Fatal(page)
	}
}

func invokeTool(t *testing.T, h *mcpHost, name string, args any, fail bool) string {
	t.Helper()
	result, problem := h.call(encode(fields{"name": "ldl_" + name, "arguments": args}))
	if problem != nil {
		t.Fatal(name, problem)
	}
	r := result.(fields)
	message := r["content"].([]fields)[0]["text"].(string)
	if r["isError"] != fail {
		t.Fatal(name, message)
	}
	return message
}

func TestManifestMCP(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "samples.workspace.ton")
	write(t, path, []byte(`{specVersion="1.0",format="ldl-workspace-draft/1",folder=".",recursive=true,include=["*.ldl.ton"],readOnly=["round.ldl.ton"]}`))
	page := queryPage(t, "list", "--workspace", path, "--kind", "case")
	if page.Total != 15 || !page.Items[14].ReadOnly || page.Items[0].ReadOnly {
		t.Fatal(page)
	}
	run(t, "alone", "list", "--workspace", path, "--folder", dir)
	scope := scopeOptions{manifest: path}
	files, err := scope.discover()
	if err != nil {
		t.Fatal(err)
	}
	h := &mcpHost{files: files}
	if got := invokeTool(t, h, "list", fields{"kind": "case"}, false); got != run(t, "", "list", "--workspace", path, "--kind", "case") {
		t.Fatal("MCP/CLI disagreement")
	}
	invokeTool(t, h, "get", fields{"file": "../round.ldl.ton", "id": "tie"}, true)
	invokeTool(t, h, "reissue_keys", fields{}, true)
	round := filepath.Join(dir, "round.ldl.ton")
	before := read(t, round)
	invokeTool(t, h, "reissue_keys", fields{"file": "round.ldl.ton", "apply": true, "ifSha256": digest(before)}, true)
	if !bytes.Equal(read(t, round), before) {
		t.Fatal("changed read-only file")
	}
	preview := invokeTool(t, h, "reissue_keys", fields{"file": "round.ldl.ton"}, false)
	if preview != run(t, "", "reissue-keys", round) {
		t.Fatal("wrong preview")
	}
	write(t, round, bytes.Replace(before, []byte("nearest integer"), []byte("closest integer"), 1))
	args := fields{"text": "closest integer", "kind": "requirement"}
	got := invokeTool(t, h, "search", args, false)
	if !strings.Contains(got, "closest integer") || got != run(t, "", "search", "--workspace", path, "closest integer", "--kind", "requirement") {
		t.Fatal("stale index", got)
	}
	if err := os.Remove(round); err != nil {
		t.Fatal(err)
	}
	invokeTool(t, h, "list", fields{}, true)
}
