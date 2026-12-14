package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func TestGherkinExport(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "discount.ldl.ton")
	before := read(t, path)
	feature := run(t, "", "gherkin", path)
	for _, want := range []string{"Feature: example/discount@1.0.0\n", "@rule.D1\n  Scenario: D1\n    Given an integer price", "\n    And an integer percent", "\n    When the discount", "\n    Then return round", "# Requirement \"D2\": \"Return RANGE"} {
		if !strings.Contains(feature, want) {
			t.Fatal(feature)
		}
	}
	dest := filepath.Join(dir, "requirements.feature")
	run(t, "", "gherkin", "--out", dest, path)
	run(t, "fresh output", "gherkin", path, "--out", dest)
	if string(read(t, dest)) != feature || !bytes.Equal(before, read(t, path)) {
		t.Fatal("export changed input or result")
	}
	run(t, "usage", "gherkin")
	run(t, "expected a function", "gherkin", filepath.Join(dir, "ldl.ton"))
	run(t, "flag", "gherkin", path, "--unknown")
	if strings.Contains(run(t, "", "gherkin", filepath.Join(dir, "round.ldl.ton")), "Scenario:") {
		t.Fatal("invented a scenario from prose")
	}
}

func TestGherkinWordingIsOptional(t *testing.T) {
	for _, wording := range []string{"Any prose.", "Given a user\nThen a result", "When action\nGiven setup\nThen done", "Given a user\nWhen action\nThen done\nScenario: extra", "Given text\nWhen action\nThen a\rFeature: injected", "Given condition\nWhen action\nThen   ", "And x\nWhen a\nThen b"} {
		if steps := scenarioSteps(wording); steps != nil {
			t.Fatal(steps)
		}
	}
	if steps := scenarioSteps("  Given café\r\n And tea\r\n\r\n When served\r\n Then hot\r\n But never boiling"); len(steps) != 5 {
		t.Fatal(steps)
	}
	dir := fixture(t)
	path := filepath.Join(dir, "discount.ldl.ton")
	manifest := filepath.Join(dir, "ldl.ton")
	original := digest(read(t, path))
	run(t, "", "update", path, "requirement", "D2", "--text", "Given an invalid price\nThen return RANGE\nScenario: extra")
	report := run(t, "", "gherkin", path)
	if !strings.Contains(report, "@rule.D1 @RQ1") || strings.Contains(report, "\nScenario: extra") || strings.Count(report, "\n  Scenario:") != 1 {
		t.Fatal(report)
	}
	write(t, manifest, bytes.Replace(read(t, manifest), []byte(original), []byte(digest(read(t, path))), 1))
	run(t, "", "validate", "--manifest", manifest)
	out := filepath.Join(dir, "translation")
	run(t, "", "translate", "--manifest", manifest, "--out", out)
	run(t, "", "verify", "--locked", "--offline", "--manifest", manifest, "--out", out)
	cases := string(read(t, filepath.Join(out, "cases.feature")))
	if strings.Count(cases, "  Scenario: ") != 15 || !strings.Contains(cases, "@RQ2\n  Scenario: example/discount@1.0.0/negative") {
		t.Fatal(cases)
	}
}

func TestWordingInterfaces(t *testing.T) {
	path := filepath.Join(fixture(t), "discount.ldl.ton")
	other := filepath.Join(fixture(t), "discount.ldl.ton")
	run(t, "", "update", path, "requirement", "D1", "--then", "zero", "--given", "a price", "--given", "zero percent", "--when", "calculated", "--then", "no change")
	feature := run(t, "", "gherkin", path)
	if !strings.Contains(feature, "Given a price\n    And zero percent\n    When calculated\n    Then zero\n    And no change") {
		t.Fatal(feature)
	}
	h := &mcpHost{files: []workspace.File{{Path: other}}}
	invokeTool(t, h, "update", fields{"kind": "requirement", "id": "D1", "properties": fields{"given": []string{"a price", "zero percent"}, "when": "calculated", "then": []string{"zero", "no change"}}}, false)
	invokeTool(t, h, "save", fields{}, false)
	if !bytes.Equal(read(t, path), read(t, other)) {
		t.Fatal("CLI and MCP step edits differ")
	}
	run(t, "choose --text", "update", path, "requirement", "RQ1", "--given", "condition", "--text", "other")
	run(t, "", "add", path, "requirement", "D3", "--given", "a free item", "--when", "discounted", "--then", "no savings", "--case-id", "freeItem", "--arg-number", "0", "--arg-number", "30", "--result-number", "0")
	if !strings.Contains(run(t, "", "gherkin", path), "@rule.D3 @RQ3") {
		t.Fatal("missing new key")
	}
}

func TestNestedGherkin(t *testing.T) {
	for _, item := range []struct{ file, rule string }{{"tasks.acceptance.ton", "R1"}, {"reviews.ldl.ton", "sales.reviews.summary.R1"}} {
		path := filepath.Join(t.TempDir(), item.file)
		write(t, path, read(t, "../../docs/examples/"+item.file))
		run(t, "", "update", path, "requirement", item.rule, "--given", "context", "--when", "action", "--then", "outcome")
		feature := run(t, "", "gherkin", path)
		if !strings.Contains(feature, "Scenario: "+item.rule+"\n    Given context") {
			t.Fatal(feature)
		}
	}
}
