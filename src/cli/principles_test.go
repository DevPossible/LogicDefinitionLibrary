package cli

import (
	"bytes"
	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
	"strings"
	"testing"
)

func TestStructuredPrinciples(t *testing.T) {
	file := draftFile(t)
	run(t, "", "update", file, "tenet", "T1", "--rationale", "Protect trust.", "--status", "Approved", "--decisions", "ADR1", "--evidence", "review-42")
	run(t, "", "add", file, "doctrine", "D2", "--statement", "Keep the journal.", "--rationale", "Trace edits.", "--status", "Draft", "--decision-key", "DC1")
	h := &mcpHost{files: []workspace.File{{Path: file}}}
	invokeTool(t, h, "update", fields{"kind": "doctrine", "id": "D2", "properties": fields{"evidence": []string{"archive", "log"}, "status": "Approved"}}, false)
	invokeTool(t, h, "save", fields{}, false)
	text := run(t, "", "read", file)
	for _, s := range []string{"People should be able", `"D1":"The history`, `"statement":"Keep the journal."`, `"evidence":["archive","log"]`, `"decisions":["#DC1"]`} {
		if !strings.Contains(text, s) {
			t.Fatal(text)
		}
	}
	if queryPage(t, "references", file, "decision", "ADR1").Total != 3 {
		t.Fatal("missing principle links")
	}
	before := read(t, file)
	run(t, "retire", "remove", file, "tenet", "T1")
	run(t, "stable", "rename", file, "doctrine", "D2", "D3")
	run(t, "retire", "update", file, "doctrine", "D2", "--text", "bad")
	run(t, "replacement", "update", file, "doctrine", "D2", "--status", "Retired", "--retired-on", "2026-12-01", "--reason", "Old", "--replacement", "missing")
	run(t, "retiredOn", "update", file, "doctrine", "D2", "--status", "Retired", "--reason", "Old")
	run(t, "decision", "add", file, "tenet", "T2", "--statement", "Safe", "--rationale", "Test", "--status", "Draft", "--decisions", "missing")
	run(t, "shorthand", "add", file, "doctrine", "D3", "--text", "X", "--status", "Draft")
	if !bytes.Equal(before, read(t, file)) {
		t.Fatal("invalid edits changed source")
	}
	run(t, "", "update", file, "doctrine", "D2", "--status", "Retired", "--retired-on", "2026-12-01", "--reason", "Old", "--replacement", "D1")
	run(t, "retired", "update", file, "doctrine", "D2", "--status", "Draft")
	run(t, "", "update", file, "policy", "P001", "--alternative", "Hide the field entirely.", "--review-question", "Does the application need this field?")
	if !strings.Contains(run(t, "", "explain", "sales", "--governance", file), "Hide the field entirely.") {
		t.Fatal("missing alternatives")
	}
}
