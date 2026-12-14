package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMCPTransport(t *testing.T) {
	path := draftFile(t)
	for _, args := range [][]string{
		{"mcp", "--file", path, "--stdio", "--background"},
		{"mcp", "--file", path, "--file", path},
		{"mcp", "--file", path, "extra"},
		{"mcp", "--file", path, "--folder", "."},
	} {
		run(t, "usage", args...)
	}
	run(t, "regular", "mcp", "--file", t.TempDir())
	stopped := false
	var scope scopeOptions
	scope.Files = []string{path}
	files, err := scope.discover()
	if err != nil {
		t.Fatal(err)
	}
	handler := mcpHandler("127.0.0.1:9000", "auth", &mcpHost{files: files}, "test", func() { stopped = true })
	for _, tc := range []struct {
		name   string
		change func(*http.Request)
		body   string
		status int
	}{
		{"no token", func(r *http.Request) { r.Header.Del("Authorization") }, "", 401},
		{"host", func(r *http.Request) { r.Host = "other" }, "", 403},
		{"origin", func(r *http.Request) { r.Header.Set("Origin", "https://example.org") }, "", 403},
		{"untrusted stop", func(r *http.Request) { r.URL.Path = "/stop"; r.Header.Del("Authorization") }, "", 401},
		{"unsupported stream", func(r *http.Request) { r.Method = "GET" }, "", 405},
		{"path", func(r *http.Request) { r.URL.Path = "/other" }, "", 404},
		{"content type", func(r *http.Request) { r.Header.Del("Content-Type") }, "", 415},
		{"version", func(r *http.Request) { r.Header.Set("MCP-Protocol-Version", "bogus") }, "", 400},
		{"bad request", nil, "{", 400},
		{"oversized", nil, strings.Repeat("x", maxRPCBytes+1), 400},
		{"notification", nil, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, 202},
		{"preview", nil, `{"jsonrpc":"2.0","method":"tools/call","id":1,"params":{"name":"ldl_reissue_keys"}}`, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "http://127.0.0.1:9000/mcp", strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer auth")
			req.Header.Set("Content-Type", "application/json")
			if tc.change != nil {
				tc.change(req)
			}
			w := httptest.NewRecorder()
			handler(w, req)
			if stopped || w.Code != tc.status {
				t.Fatalf("unexpected status %d, stopped %v", w.Code, stopped)
			}
			if tc.status == 200 && (!json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), "newSha256")) {
				t.Fatal(w.Body.String())
			}
		})
	}
}
