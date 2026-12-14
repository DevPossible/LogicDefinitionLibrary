package cli

import (
	"bytes"
	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
	"path/filepath"
	"strings"
	"testing"
)

const checkpointExample = "../../docs/examples/checkpoints.governance.ton"

func TestAmendments(t *testing.T) {
	file := filepath.Join(t.TempDir(), "checkpoint.ton")
	write(t, file, read(t, checkpointExample))
	report := run(t, "", "explain", "review", "--governance", file)
	for _, want := range []string{`"0021"`, `"0022"`, `"amends": "ADR21"`, "Timing of complete suite runs", "DEMO-22", "Keep the results"} {
		if !strings.Contains(report, want) {
			t.Fatal(report)
		}
	}
	run(t, "", "add", file, "decision", "ADR23", "--title", "Clarify", "--status", "proposed", "--context", "Ambiguous", "--decision", "Keep all runs.", "--consequences", "More storage", "--alternative", "Only latest", "--clarifies", "#DC1", "--scope", "Retention", "--depends-on", "ADR22")
	if strings.Contains(run(t, "", "explain", "review", "--governance", file), "ADR23") {
		t.Fatal("proposal applied")
	}
	run(t, "number", "update", file, "decision", "ADR23", "--status", "accepted")
	h := &mcpHost{files: []workspace.File{{Path: file}}}
	invokeTool(t, h, "update", fields{"kind": "decision", "id": "ADR23", "properties": fields{"number": "0023", "date": "2026-12-01", "ticket": "DEMO-23", "status": "accepted"}}, false)
	invokeTool(t, h, "save", fields{}, false)
	if !strings.Contains(run(t, "", "explain", "review", "--governance", file), "ADR23") {
		t.Fatal("missing clarification")
	}
	if queryPage(t, "references", file, "decision", "ADR22").Total != 1 {
		t.Fatal("dependency not indexed")
	}
	before := read(t, file)
	run(t, "supersede", "update", file, "decision", "ADR21", "--decision", "Rewrite")
	run(t, "supersede", "remove", file, "decision", "ADR22")
	if !bytes.Equal(before, read(t, file)) {
		t.Fatal("accepted history changed")
	}
}
func TestInvalidAmendments(t *testing.T) {
	file := filepath.Join(t.TempDir(), "checkpoint.ton")
	base := string(read(t, checkpointExample))
	for _, bad := range []struct{ from, to, want string }{
		{"0022", "0021", "duplicate decision number"},
		{"2026-11-10", "2026-09-11", "predates"},
		{"2026-11-10", "2026-11-31", "date"},
		{`amends = "ADR21"`, `amends = "missing"`, "accepted decision"},
		{`amends = "ADR21"`, `amends = "ADR21", supersedes = "ADR21"`, "choose"},
		{`amends = "ADR21"`, `clarifies = "ADR22"`, "cycle"},
		{`scope = "Timing of complete suite runs"`, `scope = " "`, "scope"},
		{`amends = "ADR21", scope = "Timing of complete suite runs"`, `dependsOn = ["ADR22"]`, "cycle"},
	} {
		write(t, file, []byte(strings.Replace(base, bad.from, bad.to, 1)))
		run(t, bad.want, "read", file)
	}
}
