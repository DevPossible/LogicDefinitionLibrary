package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func TestOutlineEditorParity(t *testing.T) {
	file, other := newFeatureFile(t), newFeatureFile(t)
	run(t, "", "add", file, "scenario", "S1", "--title", "Check <item>", "--steps", "When I request <item>", "--steps", "Then I see <result>",
		"--example-column", "item", "--example-column", "result",
		"--example-row", "--example-cell", "a|b", "--example-cell", "one\ntwo",
		"--example-row", "--example-cell", `c:\new\`, "--example-cell", "",
		"--examples", "More", "--example-column", "result", "--example-column", "item", "--example-row", "--example-cell", "café", "--example-cell", `\|`)
	host := &mcpHost{files: []workspace.File{{Path: other}}}
	invokeTool(t, host, "add", fields{"id": "S1", "kind": "scenario", "properties": fields{
		"title": "Check <item>", "steps": []string{"When I request <item>", "Then I see <result>"},
		"examples": []fields{
			{"columns": []string{"item", "result"}, "rows": [][]string{{"a|b", "one\ntwo"}, {`c:\new\`, ""}}},
			{"title": "More", "columns": []string{"result", "item"}, "rows": [][]string{{"café", `\|`}}},
		},
	}}, false)
	invokeTool(t, host, "save", fields{}, false)
	if !bytes.Equal(read(t, file), read(t, other)) {
		t.Fatal("editor outputs differ")
	}
	run(t, "", "update", file, "scenario", "S1", "--status", "Approved", "--approval", "review", "--ticket", "T1", "--if-sha256", digest(read(t, file)))
	before := read(t, file)
	run(t, "reopen", "update", file, "scenario", "S1", "--clear-examples")
	if !bytes.Equal(before, read(t, file)) {
		t.Fatal("approved data changed")
	}
	got := run(t, "", "gherkin", file, "--strict", "--scenario", "S1")
	if got != run(t, "", "gherkin", file, "--strict") || !strings.HasSuffix(got, `  Scenario Outline: Check <item>
    When I request <item>
    Then I see <result>

    Examples:
      | item | result |
      | a\|b | one\ntwo |
      | c:\\new\\ |  |

    Examples: More
      | result | item |
      | café | \\\| |
`) {
		t.Fatal(got)
	}
	invokeTool(t, host, "update", fields{"id": "SC1", "kind": "scenario", "properties": fields{"examples": nil}}, false)
	invokeTool(t, host, "save", fields{}, false)
	if strings.Contains(run(t, "", "read", other), "examples") {
		t.Fatal("examples survived clear")
	}
}

func TestOutlineInvalidTables(t *testing.T) {
	file := newFeatureFile(t)
	base := string(read(t, "../../docs/examples/bootstrap.requirements.ldl"))
	dest := filepath.Join(t.TempDir(), "absent.feature")
	for _, table := range []string{
		`[]`, `[{}]`, `[{columns=["a"], rows=[]}]`,
		`[{columns=["a","a"], rows=[["1","2"]]}]`,
		`[{columns=[" "], rows=[["x"]]}]`,
		`[{columns=["a"], rows=[["a","b"]]}]`,
		`[{columns=["a"], rows=[[1]]}]`,
		`[{columns=["a"], rows=[[" x"]]}]`,
		`[{columns=["a"], rows=[["x"]], title="Bad\nScenario: hidden"}]`,
		`[{columns=["a"], rows=[["x"]], typo="ignored"}]`,
	} {
		write(t, file, []byte(strings.Replace(base, `status = "Draft"`, `status = "Draft", examples = `+table, 1)))
		run(t, "examples", "gherkin", file, "--strict", "--scenario", "F-006-01", "--out", dest)
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatal("invalid table wrote output")
		}
	}
	write(t, file, []byte(featureDraft))
	for _, args := range [][]string{{"--example-cell", "x"}, {"--example-row"}, {"--example-column", "x", "--example-row", "--example-column", "y"}, {"--example-column", "a", "--example-row", "--example-cell", "1", "--example-cell", "2"}} {
		run(t, "example", append([]string{"add", file, "scenario", "S1", "--title", "Invalid"}, args...)...)
	}
	if string(read(t, file)) != featureDraft {
		t.Fatal("invalid edit changed source")
	}
}
