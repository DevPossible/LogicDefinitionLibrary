package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestMCPReissue(t *testing.T) {
	path := draftFile(t)
	run(t, "", "add", path, "policy", "extra", "--before", "PL1", "--requirement", "Preserve #PL1.", "--applies-to", "userEdits")
	before := read(t, path)
	cliPreview := run(t, "", "reissue-keys", path)
	input := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}
{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":3,"method":"tools/list"}
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"ldl_reissue_keys","arguments":{}}}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"ldl_reissue_keys","arguments":{"path":"elsewhere"}}}
{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"ldl_reissue_keys","arguments":{"apply":true}}}
{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"ldl_reissue_keys","arguments":{"apply":true,"ifSha256":"%s"}}}
{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"ldl_reissue_keys","arguments":{"apply":true,"ifSha256":"%s"}}}
{"jsonrpc":"2.0","id":9,"method":"ping"}
`, digest(before), digest(before))
	var out bytes.Buffer
	if err := runCLI([]string{"mcp", "--file", path, "--stdio"}, strings.NewReader(input), &out, nil, "test"); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 9 {
		t.Fatal(out.String())
	}
	for i, line := range lines {
		var response struct {
			ID     int
			Error  *rpcError
			Result struct {
				IsError bool
				Content []struct{ Text string }
			}
		}
		if err := json.Unmarshal([]byte(line), &response); err != nil || response.ID != i+1 {
			t.Fatal(line)
		}
		if (response.Error != nil) != (i == 0 || i == 4) || response.Result.IsError != (i == 5 || i == 7) {
			t.Fatal(line)
		}
		if i == 3 && (len(response.Result.Content) != 1 || response.Result.Content[0].Text != cliPreview) {
			t.Fatal(line)
		}
	}
	if !strings.Contains(lines[2], "ldl_reissue_keys") || !strings.Contains(string(read(t, path)), "Preserve #PL2.") {
		t.Fatal(out.String())
	}
	run(t, "usage", "mcp")
}

func TestAddRequirementWithCase(t *testing.T) {
	path := fixture(t) + "/round.ldl.ton"
	old := read(t, path)
	run(t, "--case-id", "add", path, "requirement", "R3", "--text", "Zero stays zero.")
	if !bytes.Equal(old, read(t, path)) {
		t.Fatal("partial requirement")
	}
	run(t, "", "add", path, "requirement", "R3", "--before", "RQ1", "--text", "Zero stays zero. See #RQ1.", "--case-id", "zero", "--arg-number", "0", "--arg-number", "1", "--result-number", "0")
	issue(t, path)
	var l library
	if err := decode(read(t, path), &l); err != nil {
		t.Fatal(err)
	}
	if l.Keys["RQ1"] != "requirement/R3" || l.Cases[0].Rule != "#RQ2" || l.Cases[5].Source != "#RQ1" || l.Rules["R3"] != "Zero stays zero. See #RQ2." {
		t.Fatal(l)
	}
	run(t, "uncovered", "update", path, "case", "TC6", "--source-key", "OP1")
}
