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

const featureDraft = `{
  specVersion = "1.0",
  format = "ldl-requirements-draft/1",
  feature = { id = "F-006", title = "Bootstrap", path = "cli/init.feature" }
}`

func newFeatureFile(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "init.ldl.ton")
	write(t, file, []byte(featureDraft))
	return file
}

func TestRequirementsEditing(t *testing.T) {
	file := newFeatureFile(t)
	run(t, "", "read", file)
	run(t, "", "add", file, "requirement", "R1", "--text", "Allow offline setup.", "--dry-run")
	if string(read(t, file)) != featureDraft {
		t.Fatal("preview wrote draft")
	}
	run(t, "", "add", file, "requirement", "R1", "--text", "Allow offline setup.")
	run(t, "", "update", file, "feature", "FE1", "--tags", "@cli", "--tags", "@T-11", "--background", "Given a configured machine")
	original := read(t, file)
	h := &mcpHost{files: []workspace.File{{Path: file}}}
	invokeTool(t, h, "add", fields{"kind": "scenario", "id": "F-006-01", "properties": fields{"title": "Start", "steps": []string{"When I start", "Then I see a folder"}}}, false)
	invokeTool(t, h, "update", fields{"kind": "scenario", "id": "SC1", "properties": fields{"title": "Start offline"}}, false)
	invokeTool(t, h, "undo", fields{}, false)
	invokeTool(t, h, "redo", fields{}, false)
	if !strings.Contains(invokeTool(t, h, "get", fields{"id": "SC1"}, false), "Start offline") || !bytes.Equal(original, read(t, file)) {
		t.Fatal("staged edit")
	}
	invokeTool(t, h, "update", fields{"kind": "scenario", "id": "SC1", "properties": fields{"status": "Approved", "ticket": "T-1", "approval": "review-1"}}, true)
	invokeTool(t, h, "save", fields{}, false)
	got := run(t, "", "read", file)
	for _, want := range []string{`"specVersion":"1.1"`, `"SC1":"scenario/F-006-01"`, `"RQ1":"requirement/R1"`, `"status":"Draft"`} {
		if !strings.Contains(got, want) {
			t.Fatal(got)
		}
	}
	run(t, "", "add", file, "case", "probe", "--source-key", "SC1", "--result-string", "folder")
	run(t, "source", "add", file, "case", "invalid", "--source-key", "TC1", "--result-string", "folder")
	run(t, "", "add", file, "scenario", "F-006-02", "--title", "Earlier", "--before", "SC1")
	issue(t, file)
	if !strings.Contains(run(t, "", "get", file, "case", "probe"), "#SC2") {
		t.Fatal("lost binding")
	}
	if !strings.Contains(run(t, "", "get", file, "scenario", "SC2"), "F-006-01") {
		t.Fatal("renumbered public ID")
	}
}

func TestRequirementsApproval(t *testing.T) {
	file := newFeatureFile(t)
	run(t, "", "add", file, "scenario", "A", "--title", "Launch", "--steps", "When I launch", "--steps", "Then ready")
	run(t, "separate", "update", file, "scenario", "A", "--status", "Approved", "--title", "Changed", "--approval", "review", "--ticket", "T1", "--if-sha256", digest(read(t, file)))
	run(t, "", "update", file, "scenario", "A", "--status", "Approved", "--approval", "review", "--ticket", "T1", "--if-sha256", digest(read(t, file)))
	before := read(t, file)
	run(t, "reopen", "update", file, "feature", "FE1", "--background", "Given different setup")
	run(t, "reopen", "update", file, "scenario", "A", "--title", "Changed")
	run(t, "stable", "rename", file, "scenario", "A", "B")
	run(t, "stable", "remove", file, "scenario", "A")
	if !bytes.Equal(before, read(t, file)) {
		t.Fatal("modified approved source")
	}
	run(t, "", "update", file, "scenario", "A", "--status", "Draft")
	run(t, "", "update", file, "scenario", "A", "--title", "Changed")
	if strings.Contains(run(t, "", "read", file), "review") {
		t.Fatal("retained stale approval")
	}
	run(t, "reason", "update", file, "scenario", "A", "--status", "Retired")
	run(t, "replacement", "update", file, "scenario", "A", "--status", "Retired", "--reason", "Old", "--replacement", "Missing")
	run(t, "", "update", file, "scenario", "A", "--status", "Retired", "--reason", "Old")
	run(t, "retired", "update", file, "scenario", "A", "--status", "Draft")
}

func TestScenarioArchive(t *testing.T) {
	file := newFeatureFile(t)
	run(t, "", "add", file, "scenario", "A", "--title", "Historical", "--source", "archive@abc#A")
	run(t, "no approved", "gherkin", file, "--strict")
	run(t, "invalid retirement date", "update", file, "scenario", "A", "--status", "Retired", "--reason", "Not recorded", "--retired-on", "2024-02-30")
	run(t, "", "update", file, "scenario", "A", "--status", "Retired", "--reason", "Not recorded", "--retired-on", "2024-02-29")
	if got := run(t, "", "markdown", file); !strings.Contains(got, "archive@abc#A") || !strings.Contains(got, "2024-02-29") {
		t.Fatal(got)
	}
	run(t, "", "add", file, "scenario", "B", "--title", "No evidence")
	run(t, "source", "update", file, "scenario", "B", "--status", "Retired", "--reason", "Not recorded")
}

func TestRequirementsStrict(t *testing.T) {
	file := filepath.Join("..", "..", "docs", "examples", "bootstrap.requirements.ton")
	args := []string{"gherkin", file, "--strict", "--scenario", "F-006-01"}
	feature := run(t, "", args...)
	if feature != run(t, "", args...) || feature != run(t, "", "gherkin", file, "--strict") || feature != `@cli @T-11 @F-006
Feature: Bootstrap a project
  Work offline.

  Background:
    Given a configured machine

  @R-05 @F-006-01
  Scenario: Initialise the current directory
    Keep the existing files.
    When I run "init"
    Then a project folder exists
    And local files are unchanged
` {
		t.Fatal(feature)
	}
	dest := filepath.Join(t.TempDir(), "init.feature")
	for _, test := range []struct{ id, reason string }{{"F-006-01", "duplicate"}, {"F-006-02", "Draft"}, {"F-006-03", "Retired"}, {"bogus", "missing"}} {
		run(t, test.reason, append(args, "--scenario", test.id, "--out", dest)...)
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatal("wrote failed export")
		}
	}
	report := run(t, "", append(args, "--out", dest)...)
	var r struct {
		Source, Generated []string
		Omitted           []struct{ ID, Reason string }
		Path, SHA256      string
	}
	if json.Unmarshal([]byte(report), &r) != nil || strings.Join(r.Source, ",") != "F-006-01,F-006-02,F-006-03" || strings.Join(r.Generated, ",") != "F-006-01" || len(r.Omitted) != 2 || r.Omitted[0].Reason != "Draft" || r.Omitted[1].Reason != "Retired" || r.Path != "cli/init.feature" || r.SHA256 != digest(read(t, file)) || string(read(t, dest)) != feature {
		t.Fatal(report)
	}
	run(t, "fresh output", append(args, "--out", dest)...)
}

func TestRequirementsRoundTrip(t *testing.T) {
	file := newFeatureFile(t)
	run(t, "", "update", file, "feature", "F-006", "--tags", "@F-006", "--tags", "@cli", "--description", "When a project needs setup, start here.", "--background", "Given setup")
	run(t, "", "add", file, "requirement", "R1", "--text", "Use the local folder.")
	run(t, "", "add", file, "scenario", "B", "--title", "Inspect", "--steps", "Given #RQ1", "--steps", "Then ready", "--tags", "@B", "--tags", "@local")
	run(t, "", "add", file, "scenario", "A", "--title", "Repeat", "--steps", "When I run", "--steps", "Then ready", "--steps", "When I repeat", "--steps", "Then safe", "--steps", "But unchanged")
	run(t, "", "add", file, "scenario", "C", "--title", "Proposed")
	run(t, "", "add", file, "scenario", "D", "--title", "Legacy")
	run(t, "", "update", file, "scenario", "D", "--status", "Retired", "--reason", "Replaced", "--replacement", "A")
	for _, ref := range []struct{ kind, id, from string }{{"requirement", "RQ1", "B"}, {"scenario", "A", "D"}} {
		page := queryPage(t, "references", file, ref.kind, ref.id)
		if page.Total != 1 || page.Items[0].ID != ref.from {
			t.Fatal(page)
		}
	}
	h := &mcpHost{files: []workspace.File{{Path: file}}}
	before := read(t, file)
	approve := fields{"kind": "scenario", "id": "A", "properties": fields{"status": "Approved", "ticket": "demo", "approval": "review"}}
	invokeTool(t, h, "apply", fields{"ifSha256": digest(before), "operations": []fields{
		{"action": "update", "kind": "scenario", "id": "A", "properties": fields{"title": "Unreviewed"}},
		{"action": "update", "kind": "scenario", "id": "A", "properties": approve["properties"]},
	}}, true)
	approve["ifSha256"] = digest(before)
	invokeTool(t, h, "update", approve, false)
	invokeTool(t, h, "save", fields{}, false)
	run(t, "stale", "update", file, "scenario", "B", "--status", "Approved", "--approval", "review", "--ticket", "T1", "--if-sha256", digest(before))
	run(t, "", "update", file, "scenario", "B", "--status", "Approved", "--approval", "review", "--ticket", "T1", "--if-sha256", digest(read(t, file)))
	args := []string{"gherkin", file, "--strict", "--executor-tag", "@agent", "--executor-tag", "@cli"}
	got := run(t, "", append(args, "--scenario", "A", "--scenario", "B")...)
	if got != run(t, "", args...) || !strings.HasPrefix(got, "@F-006 @cli\n") || !strings.Contains(got, `  @B @local
  Scenario: Inspect
    Given #RQ1
    Then ready

  @A
  Scenario: Repeat
    When I run
    Then ready
    When I repeat
    Then safe
    But unchanged
`) || strings.Contains(got, "Unreviewed") || strings.Contains(got, "@C") || strings.Contains(got, "@D") {
		t.Fatal(got)
	}
	report := run(t, "", append(args, "--scenario", "B", "--out", filepath.Join(t.TempDir(), "one.feature"))...)
	if !strings.Contains(report, "not selected") {
		t.Fatal(report)
	}
	run(t, "exactly one", "gherkin", file, "--strict", "--executor-tag", "@agent")
	run(t, "duplicate", append(args, "--executor-tag", "@cli")...)
	run(t, "exactly one", append(args, "--executor-tag", "@F-006")...)
}

func TestRequirementsWholeSource(t *testing.T) {
	file := newFeatureFile(t)
	run(t, "--strict", "gherkin", file)
	run(t, "no approved", "gherkin", file, "--strict")
	base := string(read(t, "../../docs/examples/bootstrap.requirements.ton"))
	dest := filepath.Join(t.TempDir(), "unwritten.feature")
	for _, bad := range []struct{ old, next, problem string }{
		{`id = "F-006-02"`, `id = "F-006-01"`, "duplicate scenario"},
		{`id = "F-006-02"`, `id = "bad id"`, "invalid"},
		{`status = "Draft"`, `status = "Draft", steps = ["Then ok\nScenario: hidden"]`, "invalid"},
		{`status = "Draft"`, `status = "Draft", description = "Given a surprise"`, "description"},
		{`status = "Draft"`, `status = "Draft", tags = ["@F-006-01"]`, "conflicting tag"},
		{`status = "Draft"`, `status = "Draft", tags = ["@bad tag"]`, "invalid"},
		{`status = "Draft"`, `status = "Draft", exampels = []`, "unsupported property"},
		{`status = "Draft"`, `status = "Draft", approval = "old"`, "draft cannot"},
		{`status = "Draft"`, `status = "Approved", approval = "stale", ticket = "T1"`, "needs steps"},
		{`approval = "demo-review-1"`, `approval = " "`, "approval"},
		{"cli/init.feature", "../other.feature", "relative feature path"},
		{"Work offline.", "See #SC99", "dangling"},
		{`replacement = "F-006-01"`, `replacement = "F-006-03"`, "replacement"},
	} {
		write(t, file, []byte(strings.Replace(base, bad.old, bad.next, 1)))
		run(t, bad.problem, "gherkin", file, "--strict", "--scenario", "F-006-01", "--out", dest)
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatal("partial output")
		}
	}
	legacy := filepath.Join(fixture(t), "discount.ldl.ton")
	run(t, "", "update", legacy, "requirement", "D2", "--text", "External ticket #SC99 or #FE1.")
	run(t, "--strict requires", "gherkin", legacy, "--strict")
	if !strings.Contains(run(t, "", "gherkin", legacy), "#SC99 or #FE1") {
		t.Fatal("legacy prose lost")
	}
}
