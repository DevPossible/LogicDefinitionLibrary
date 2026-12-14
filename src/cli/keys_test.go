package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func issue(t *testing.T, path string) string {
	t.Helper()
	old := read(t, path)
	run(t, "", "reissue-keys", path)
	if !bytes.Equal(old, read(t, path)) {
		t.Fatal("preview changed source")
	}
	return run(t, "", "reissue-keys", path, "--apply", "--if-sha256", digest(old))
}

func TestKeysInCreationOrder(t *testing.T) {
	path := draftFile(t)
	issue(t, path)
	run(t, "", "add", path, "policy", "P004", "--before", "PL1", "--applies-to", "userEdits", "--requirement", "See #PL1, then #PL2. PL1 is plain text.")
	run(t, "", "add", path, "set", "other", "--member-key", "PL4", "--member-key", "PL1")
	run(t, "", "add", path, "tenet", "otherTenet", "--after", "TN1", "--text", "Keep #PL4.")
	run(t, "", "remove", path, "tenet", "TN2")
	run(t, "", "add", path, "tenet", "latest", "--text", "Review #PL4.")
	run(t, "", "update", path, "policy", "PL4", "--requires", "auditSystem")
	var g governance
	if err := decode(read(t, path), &g); err != nil {
		t.Fatal(err)
	}
	if g.Keys["PL4"] != "policy/P004" || g.Keys["TN2"] != "-" || g.Keys["TN3"] != "tenet/latest" || len(g.Policies["P004"].Requires) != 1 {
		t.Fatal(g)
	}
	run(t, "retired", "remove", path, "policy", "PL4")
	issue(t, path)
	after := read(t, path)
	if err := json.Unmarshal([]byte(run(t, "", "read", path)), &g); err != nil {
		t.Fatal(err)
	}
	if g.Keys["PL1"] != "policy/P004" || g.Keys["TN2"] != "tenet/latest" || g.Policies["P004"].Requirement != "See #PL2, then #PL3. PL1 is plain text." || strings.Join(g.Sets["other"], ",") != "#PL1,#PL2" || g.Tenets["latest"] != "Review #PL1." {
		t.Fatal(string(after))
	}
	issue(t, path)
	if !bytes.Equal(after, read(t, path)) {
		t.Fatal("reissue not idempotent")
	}
}

func TestCaseSources(t *testing.T) {
	path := filepath.Join(fixture(t), "discount.ldl.ton")
	issue(t, path)
	run(t, "", "add", path, "case", "added", "--before", "TC1", "--source-key", "OP1", "--arg-number", "10", "--arg-number", "50", "--result-number", "5")
	run(t, "", "update", path, "requirement", "RQ1", "--text", "Use #TC11 as a separate operation probe. See #RQ2.")
	var l library
	if err := decode(read(t, path), &l); err != nil {
		t.Fatal(err)
	}
	if l.Cases[0].Source != "#OP1" || l.Keys["TC11"] != "case/added" || l.Cases[1].Rule != "#RQ1" {
		t.Fatal(l)
	}
	issue(t, path)
	if !strings.Contains(string(read(t, path)), "Use #TC1 as a separate operation probe. See #RQ2.") {
		t.Fatal(string(read(t, path)))
	}
	run(t, "needs --source-key", "add", path, "case", "missing", "--result-number", "1")
	run(t, "invalid source", "update", path, "case", "TC1", "--source-key", "TC2")
	run(t, "incompatible", "update", path, "case", "TC1", "--source-key", "RQ999")
	run(t, "dangling", "remove", path, "case", "TC1")
	run(t, "retired", "remove", path, "requirement", "RQ1")
	run(t, "", "update", path, "case", "TC1", "--source-key", "RQ1")
}

func TestDependencyCaseTranslation(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "discount.ldl.ton")
	manifest := filepath.Join(dir, "ldl.ton")
	out := filepath.Join(dir, "translated")
	before := digest(read(t, path))
	run(t, "", "add", path, "requirement", "D3", "--text", "Round half up.", "--case-id", "half", "--arg-number", "5", "--arg-number", "50", "--result-number", "3")
	run(t, "uncovered rule D3", "update", path, "case", "half", "--source-key", "DP1")
	run(t, "", "update", path, "case", "tie", "--source-key", "DP1")
	run(t, "SHA-256 mismatch", "validate", "--manifest", manifest)
	write(t, manifest, bytes.Replace(read(t, manifest), []byte(before), []byte(digest(read(t, path))), 1))
	run(t, "", "translate", "--manifest", manifest, "--out", out)
	if !strings.Contains(string(read(t, filepath.Join(out, "cases.feature"))), "@DP1\n  Scenario: example/discount@1.0.0/tie") {
		t.Fatal("dependency source missing from the scenario")
	}
	run(t, "", "verify", "--manifest", manifest, "--out", out, "--locked", "--offline")
}

func TestReissueProtectsComments(t *testing.T) {
	path := draftFile(t)
	run(t, "", "add", path, "policy", "extra", "--before", "PL1", "--requirement", "Test", "--applies-to", "userEdits")
	text := "// See #PL1.\n" + string(read(t, path))
	pos := strings.Index(text, "entityKeys")
	if pos < 0 {
		t.Fatal("missing key registry")
	}
	annotated := text[:pos] + strings.Replace(text[pos:], "{", "{ /* preserve */ ", 1)
	write(t, path, []byte(annotated))
	run(t, "discard a comment", "reissue-keys", path)
	write(t, path, []byte(text))
	issue(t, path)
	if !strings.HasPrefix(string(read(t, path)), "// See #PL2.") {
		t.Fatal("comment lost its reference")
	}
}

func TestEditingFailures(t *testing.T) {
	path := draftFile(t)
	before := read(t, path)
	for _, tc := range []struct {
		want string
		args []string
	}{
		{"duplicate ID", []string{"add", path, "policy", "P001", "--requirement", "bad"}},
		{"missing anchor", []string{"add", path, "policy", "newItem", "--before", "missing", "--requirement", "x"}},
		{"supersede", []string{"update", path, "decision", "ADR1", "--title", "bad"}},
		{"unknown ID", []string{"remove", path, "policy", "bogus"}},
		{"--before", []string{"add", path, "tenet", "newItem", "--before", "T1", "--after", "T1", "--text", "bad"}},
		{"duplicate", []string{"update", path, "policy", "P001", "--requirement", "a", "--requirement", "b"}},
		{"--if-sha256", []string{"reissue-keys", path, "--apply"}},
		{"stale", []string{"reissue-keys", path, "--apply", "--if-sha256", "invalid"}},
		{"unknown member", []string{"remove", path, "policy", "P001"}},
		{"-skills", []string{"update", path, "policy", "P001", "--skills"}},
	} {
		run(t, tc.want, tc.args...)
		if !bytes.Equal(before, read(t, path)) {
			t.Fatal(tc.args)
		}
	}
}
