package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

const governanceExample = "../../docs/examples/governance.ldl.ton"

func TestReadGovernance(t *testing.T) {
	before := read(t, governanceExample)
	out := run(t, "", "read", governanceExample)
	if !json.Valid([]byte(out)) || !strings.Contains(out, "Never display a plaintext password.") ||
		!bytes.Equal(before, read(t, governanceExample)) {
		t.Fatal("expected the example policy without changing the source")
	}
}

func TestInvalidGovernance(t *testing.T) {
	original := string(read(t, governanceExample))
	for _, tc := range []struct{ from, to, want string }{
		{"P001 =", "G1 =", "duplicate"},
		{"P001 =", "'bad.id' =", "invalid ID"},
		{"[\"auditSystem\"]", "[\"\"]", "invalid resource"},
		{"[\"auditSystem\"]", "null", "/requires"},
		{"Prefer optimistic concurrency when editing records.", "  ", "/recommendation"},
		{"recommendation =", "recommendation = 'x', RECOMMENDATION =", "duplicate"},
		{"[\"userInterfaces\"]", "null", "/appliesTo"},
		{"[\"ADR1\"]", "null", "/decisions"},
		{"\"Never display a plaintext password.\"", "null", "/requirement"},
		{"\"Never display a plaintext password.\"", "\"   \"", "/requirement"},
		{"[\"userEdits\"]", "[\"user edits\"]", "invalid scope"},
		{"status = \"accepted\"", "status = \"accepted\", supersedes = \"ADR1\"", "cycle"},
		{"status = \"accepted\"", "status = \"accepted\", supersedes = \"missing\"", "accepted decision"},
		{"[\"ADR1\"]", "[\"D1\"]", "unknown decision"},
		{"[\"dataProtection\", \"G1\"]", "[\"missing\"]", "unknown member"},
		{"[\"dataProtection\", \"G1\"]", "[\"G1\", \"G1\"]", "duplicate member"},
		{"[\"P001\", \"P002\", \"P003\"]", "[\"sales\"]", "cycle"},
		{"[\"userEdits\"]", "[]", "/appliesTo"},
		{"requires =", "requirez =", "unknown field"},
		{"requirement =", "requirement = 'x', REQUIREMENT =", "duplicate"},
		{"\"accepted\"", "\"unknown\"", "/status"},
		{"\"1.0.0\"", "\"latest\"", "/version"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			source := strings.Replace(original, tc.from, tc.to, 1)
			if source == original {
				t.Fatal("fixture no longer matches")
			}
			path := filepath.Join(t.TempDir(), "invalid.ldl.ton")
			write(t, path, []byte(source))
			if got := run(t, tc.want, "read", path); got != "" {
				t.Fatal("partial projection", got)
			}
		})
	}
}

func TestGovernanceDecisionHistory(t *testing.T) {
	var document map[string]any
	if err := json.Unmarshal([]byte(run(t, "", "read", governanceExample)), &document); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "history.ldl.ton")
	decisions := document["decisions"].(map[string]any)
	replacement := map[string]any{
		"title": "Revised retention", "status": "proposed", "supersedes": "ADR1",
		"context": "Review", "alternatives": []string{"Keep original"},
		"decision": "Archive", "consequences": "Query archive",
	}
	decisions["ADR2"] = replacement
	write(t, path, encode(document))
	run(t, "", "read", path)
	replacement["status"] = "accepted"
	write(t, path, encode(document))
	run(t, "superseded by ADR2", "read", path)
	decisions["ADR3"] = replacement
	write(t, path, encode(document))
	run(t, "both supersede ADR1", "read", path)
}

func TestGovernanceSharedSet(t *testing.T) {
	original := string(read(t, governanceExample))
	source := strings.Replace(original, "sales = [", "common = ['dataProtection'], sales = ['common', ", 1)
	path := filepath.Join(t.TempDir(), "shared.ldl.ton")
	write(t, path, []byte(source))
	out := run(t, "", "explain", "sales", "--governance", path, "--scope", "persistentStorage")
	if strings.Count(out, `"dataProtection"`) != 3 || strings.Count(out, `"requirement"`) != 1 ||
		!strings.Contains(out, "ADR1") || strings.Contains(out, "auditSystem") || strings.Contains(out, "G1") {
		t.Fatal(out)
	}
}

func TestExplainGovernance(t *testing.T) {
	args := []string{"explain", "sales", "--governance", governanceExample}
	all := run(t, "", args...)
	if !strings.Contains(all, "ADR1") || !strings.Contains(all, "P001") ||
		!strings.Contains(all, digest(read(t, governanceExample))) {
		t.Fatal(all)
	}
	scoped := run(t, "", append(args, "--scope", "userEdits")...)
	var result struct {
		Policies     map[string]struct{ Requires []string }
		Guidance     map[string]struct{ Recommendation string }
		GuidanceSets map[string][]string
	}
	if err := json.Unmarshal([]byte(scoped), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Policies) != 1 || strings.Join(result.Policies["P003"].Requires, ",") != "auditSystem" ||
		result.Guidance["G1"].Recommendation == "" ||
		strings.Join(result.GuidanceSets["sales"], ",") != "dataProtection,G1" ||
		strings.Join(result.GuidanceSets["dataProtection"], ",") != "P003" ||
		strings.Contains(scoped, "P002") || strings.Contains(scoped, "ADR1") {
		t.Fatal(scoped)
	}
	run(t, "unknown scope", append(args, "--scope", "typo")...)
	run(t, "choose", append(args, "--manifest", "ldl.ton")...)
	run(t, "--governance", "explain", "sales", "--scope", "userEdits")
	run(t, "unknown set", "explain", "missing", "--governance", governanceExample)
	run(t, "governance", "explain", "sales", "--governance", "../../docs/examples/round.ldl.ton")
	run(t, "missing.ton", "explain", "sales", "--governance", filepath.Join(t.TempDir(), "missing.ton"))
}
