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

func TestTypedRelationships(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	gov := filepath.Join(dir, "policy.ldl")
	write(t, gov, read(t, governanceExample))
	f := filepath.Join(dir, "review.ldl")
	write(t, f, read(t, "../../docs/examples/bootstrap.requirements.ldl"))
	other := filepath.Join(dir, "other.ldl")
	write(t, other, bytes.ReplaceAll(read(t, f), []byte("F-006"), []byte("F-007")))
	run(t, "", "add", f, "case", "probe", "--source-key", "SC1", "--result-string", "ok")
	run(t, "", "add", f, "evidence", "log", "--source", "run/1", "--assertion", "passed")
	policy := "example/governance@1.0.0#policy/P002"
	scenario := "F-006#scenario/F-006-01"
	test := "F-006#case/probe"
	for _, e := range [][4]string{
		{"A", "example/governance@1.0.0#doctrine/D1", "constrains", "F-007#requirement/R1"},
		{"B", "example/governance@1.0.0#decision/ADR1", "establishes", policy},
		{"C", policy, "governs", scenario},
		{"D", scenario, "verifiedBy", test},
		{"E", test, "hasEvidence", "F-006#evidence/log"},
	} {
		run(t, "", "add", f, "relationship", e[0], "--from", e[1], "--relation", e[2], "--to", e[3])
	}
	run(t, "expected", "add", f, "relationship", "bad", "--from", policy, "--relation", "verifiedBy", "--to", test)
	run(t, "unresolved", "links", f)
	if p := queryPage(t, "links", "--folder", dir); p.Total != 5 {
		t.Fatal(p)
	}
	if p := queryPage(t, "references", "--folder", dir, "F-007#requirement/R1"); p.Total != 1 || p.Items[0].ID != "D1" {
		t.Fatal(p)
	}
	if p := queryPage(t, "impact", "--folder", dir, "--incoming", "F-006#evidence/log"); p.Total < 4 {
		t.Fatal(p)
	}
	issue(t, f)
	h := &mcpHost{files: []workspace.File{{Path: f}, {Path: gov}, {Path: other}}}
	invokeTool(t, h, "links", fields{}, false)
	if got := invokeTool(t, h, "impact", fields{"id": policy}, false); !strings.Contains(got, "hasEvidence") || !strings.Contains(got, "governs") {
		t.Fatal(got)
	}
	args := []string{"rename-workspace", gov, "policy", "P002", "P99", "--folder", dir}
	var report fields
	if err := json.Unmarshal([]byte(run(t, "", args...)), &report); err != nil {
		t.Fatal(err)
	}
	run(t, "", append(args, "--apply", "--if-sha256", report["sha256"].(string))...)
	run(t, "", "links", "--folder", dir)
	if !strings.Contains(string(read(t, f)), "#policy/P99") {
		t.Fatal("unpatched relationship")
	}
	copy := filepath.Join(dir, "duplicate.ldl")
	write(t, copy, read(t, other))
	run(t, "ambiguous", "links", "--folder", dir)
	if err := os.Remove(copy); err != nil {
		t.Fatal(err)
	}
	run(t, "", "remove", other, "requirement", "R1")
	run(t, "unresolved", "links", "--folder", dir)
}
