package cli

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestMarkdown(t *testing.T) {
	f := "../../docs/examples/bootstrap.requirements.ton"
	dest := filepath.Join(t.TempDir(), "manual.md")
	for _, file := range []string{f, checkpointExample, governanceExample} {
		got := run(t, "", "markdown", file)
		if !strings.Contains(got, digest(read(t, file))) || got != run(t, "", "markdown", file) {
			t.Fatal("unstable or missing digest")
		}
	}
	args := []string{"markdown", checkpointExample, f}
	got := run(t, "", args...)
	for _, want := range []string{`<a id="ldl:F-006:scenario:F-006-01"></a>`, "When I run", "@cli", "Retired", "DEMO-1", "demo-review-1", "Draft", "Mandatory policies", "Advisory guidance", "Rationale", "Timing of complete suite runs", "Amends", "0021", "2026-11-10", "DEMO-22", "[ADR21](#ldl:example:checkpoints@1.0.0:decision:ADR21)", "D1", "Review question"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s\n%s", want, got)
		}
	}
	for _, ref := range regexp.MustCompile(`\]\(#(ldl:[^)]+)\)`).FindAllStringSubmatch(got, -1) {
		if strings.Count(got, `id="`+ref[1]+`"`) != 1 {
			t.Fatal(ref[1])
		}
	}
	run(t, "", append(args, "--out", dest)...)
	run(t, "fresh output", append(args, "--out", dest)...)
	if string(read(t, dest)) != got {
		t.Fatal("changed output")
	}
	run(t, "duplicate", "markdown", f, f)
	run(t, "requirements or governance", "markdown", "../../docs/examples/round.ldl.ton")
	run(t, "usage", "markdown")
}
func TestMarkdownWorkspace(t *testing.T) {
	dir, _, args := featureWorkspace(t)
	file := filepath.Join(dir, "a.ton")
	run(t, "", "add", file, "scenario", "A", "--title", "<script>alert(1)</script>", "--steps", "When I use <value>", "--example-column", "value", "--example-row", "--example-cell", "x|y")
	run(t, "", "add", file, "case", "C", "--source-key", "SC1", "--result-string", "ok")
	run(t, "", "add", file, "relationship", "Rel", "--relation", "verifiedBy", "--from", "F-007#scenario/F-007-01", "--to", "F-006#case/C")
	got := run(t, "", "markdown", "--workspace", args[2])
	if strings.Contains(got, "<script>") || !strings.Contains(got, "&lt;script&gt;") || !strings.Contains(got, `x\|y`) || !strings.Contains(got, "#ldl:F-007:scenario:F-007-01") {
		t.Fatal(got)
	}
	issue(t, file)
	if !strings.Contains(run(t, "", "markdown", file), `id="ldl:F-006:scenario:A"`) {
		t.Fatal("unstable anchor")
	}
}
