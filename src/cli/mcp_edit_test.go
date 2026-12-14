package cli

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func TestSessionEditHistory(t *testing.T) {
	path := draftFile(t)
	orig := read(t, path)
	h := &mcpHost{files: []workspace.File{{Path: path}}}
	invokeTool(t, h, "add", fields{"kind": "policy", "id": "test", "properties": fields{"appliesTo": []string{"review"}, "requirement": "Example text."}}, false)
	if !bytes.Equal(orig, read(t, path)) {
		t.Fatal("wrote before save")
	}
	if !strings.Contains(invokeTool(t, h, "get", fields{"id": "test"}, false), "Example text.") {
		t.Fatal("stale query")
	}
	invokeTool(t, h, "rename", fields{"kind": "policy", "id": "test", "newId": "renamed"}, false)
	invokeTool(t, h, "update", fields{"kind": "policy", "id": "PL4", "properties": fields{"requires": []string{"audit"}}}, false)
	invokeTool(t, h, "update", fields{"kind": "policy", "id": "PL4", "properties": fields{"requires": nil}}, false)
	invokeTool(t, h, "remove", fields{"kind": "policy", "id": "PL4"}, false)
	invokeTool(t, h, "undo", fields{}, false)
	invokeTool(t, h, "redo", fields{}, false)
	invokeTool(t, h, "undo", fields{}, false)
	invokeTool(t, h, "update", fields{"kind": "policy", "id": "PL4", "properties": fields{"requirement": "Final review."}}, false)
	invokeTool(t, h, "redo", fields{}, true)
	invokeTool(t, h, "validate", fields{}, false)
	invokeTool(t, h, "reissue_keys", fields{}, true)
	invokeTool(t, h, "save", fields{"ifSha256": digest(orig)}, true)
	diff := invokeTool(t, h, "diff", fields{}, false)
	if !strings.Contains(diff, "Final review.") {
		t.Fatal(diff)
	}
	invokeTool(t, h, "save", fields{}, false)
	saved := read(t, path)
	if !bytes.Contains(saved, []byte("Final review.")) {
		t.Fatal("missing change")
	}
	invokeTool(t, h, "undo", fields{}, false)
	if !strings.Contains(invokeTool(t, h, "redo", fields{}, false), `"dirty": false`) {
		t.Fatal("missed save point")
	}
	invokeTool(t, h, "undo", fields{}, false)
	invokeTool(t, h, "discard", fields{}, false)
	invokeTool(t, h, "undo", fields{}, true)
	if !bytes.Equal(saved, read(t, path)) {
		t.Fatal("discard changed file")
	}
}

func TestSessionBatchParity(t *testing.T) {
	path := filepath.Join(fixture(t), "discount.ldl.ton")
	orig := read(t, path)
	h := &mcpHost{files: []workspace.File{{Path: path}}}
	var c changeSet
	if err := decode([]byte(discountChanges), &c); err != nil {
		t.Fatal(err)
	}
	args := fields{"operations": c.Operations}
	invokeTool(t, h, "apply", args, false)
	invokeTool(t, h, "undo", fields{}, false)
	invokeTool(t, h, "undo", fields{}, true)
	invokeTool(t, h, "redo", fields{}, false)
	invokeTool(t, h, "save", fields{}, false)
	saved := read(t, path)
	write(t, path, orig)
	var out bytes.Buffer
	if err := runCLI([]string{"apply", path, "--from", "-"}, strings.NewReader(discountChanges), &out, nil, "test"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(read(t, path), saved) {
		t.Fatal("MCP/CLI batch disagreement")
	}
}

func TestHTTPClientIsolation(t *testing.T) {
	path := draftFile(t)
	orig := read(t, path)
	h := mcpHandler("127.0.0.1:80", "test", &mcpHost{files: []workspace.File{{Path: path}}}, "test", func() {})
	send := func(session, name string, args fields, status int) (string, string) {
		t.Helper()
		method, rpc, params := "POST", "tools/call", fields{"name": "ldl_" + name, "arguments": args}
		if name == "init" {
			rpc, params = "initialize", fields{"protocolVersion": mcpVersion}
		}
		if name == "end" {
			method = "DELETE"
		}
		r := httptest.NewRequest(method, "http://127.0.0.1:80/mcp", bytes.NewReader(encode(fields{"jsonrpc": "2.0", "id": 1, "method": rpc, "params": params})))
		r.Header.Set("Authorization", "Bearer test")
		r.Header.Set("Content-Type", "application/json")
		if session != "" {
			r.Header.Set("Mcp-Session-Id", session)
		}
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != status {
			t.Fatal(name, w.Code, w.Body.String())
		}
		var reply struct {
			Result struct{ Content []struct{ Text string } }
		}
		_ = json.Unmarshal(w.Body.Bytes(), &reply)
		msg := ""
		if len(reply.Result.Content) > 0 {
			msg = reply.Result.Content[0].Text
		}
		return w.Header().Get("Mcp-Session-Id"), msg
	}
	a, _ := send("", "init", nil, 200)
	b, _ := send("", "init", nil, 200)
	if a == b || a == "" || b == "" {
		t.Fatal("unbound session")
	}
	update := fields{"kind": "policy", "id": "P001", "properties": fields{"requirement": "Client A"}}
	send("", "update", update, 400)
	send("", "save_all", fields{}, 400)
	send("", "rename_workspace", fields{}, 400)
	send(a, "update", update, 200)
	if _, msg := send(b, "get", fields{"id": "P001"}, 200); strings.Contains(msg, "Client A") {
		t.Fatal("edit leaked")
	}
	update["properties"] = fields{"requirement": "Client B"}
	send(b, "update", update, 200)
	if !bytes.Equal(read(t, path), orig) {
		t.Fatal("premature save")
	}
	send(a, "save", fields{}, 200)
	if _, msg := send(b, "save", fields{}, 200); !strings.Contains(msg, "externally") {
		t.Fatal(msg)
	}
	if _, msg := send(b, "diff", fields{}, 200); !strings.Contains(msg, "Client B") {
		t.Fatal("lost dirty buffer", msg)
	}
	send(b, "end", nil, 204)
	send(b, "save", fields{}, 404)
	if !bytes.Contains(read(t, path), []byte("Client A")) {
		t.Fatal("stale overwrite")
	}
}
