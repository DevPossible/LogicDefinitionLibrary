package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func draftFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sales draft.ldl.ton")
	write(t, path, read(t, governanceExample))
	return path
}

func TestPolicyPropertyFlags(t *testing.T) {
	path := draftFile(t)
	before := read(t, path)
	requirement := "Audit Sam's \"edit\", including C:\\data and naïve text."
	args := []string{"add", path, "policy", "P004", "--requirement", requirement, "--applies-to", "userEdits", "--applies-to", "imports", "--requires", "auditSystem", "--decisions", "ADR1"}
	preview := run(t, "", append(args, "--dry-run")...)
	if !strings.Contains(preview, "P004") || !bytes.Equal(before, read(t, path)) {
		t.Fatal(preview)
	}
	run(t, "", append(args, "--if-sha256", digest(before))...)
	var g governance
	if err := json.Unmarshal([]byte(run(t, "", "read", path)), &g); err != nil {
		t.Fatal(err)
	}
	p := g.Policies["P004"]
	if p.Requirement != requirement || strings.Join(p.AppliesTo, ",") != "userEdits,imports" || len(p.Requires) != 1 || len(p.Decisions) != 1 {
		t.Fatal(p)
	}
	run(t, "", "update", path, "policy", "P004", "--requirement", "Save edits", "--clear-requires")
	if err := decode(read(t, path), &g); err != nil {
		t.Fatal(err)
	}
	p = g.Policies["P004"]
	if p.Requirement != "Save edits" || len(p.Requires) != 0 || len(p.AppliesTo) != 2 || len(p.Decisions) != 1 {
		t.Fatal(p)
	}
	run(t, "", "remove", path, "policy", "P004")
	if strings.Contains(run(t, "", "read", path), "P004") {
		t.Fatal("policy still present")
	}
}

func TestPropertyEditPreservesUnrelatedBytes(t *testing.T) {
	path := draftFile(t)
	text := strings.ReplaceAll(string(read(t, path)), "\n", "\r\n")
	text = strings.Replace(text, "P002 = {", "/* } P001 = fake */ P002 = {", 1)
	text += "\r\n#! { /policies/P001/requirement = string(minLength(8)) }\r\n"
	write(t, path, []byte(text))
	run(t, "", "update", path, "policy", "P001", "--requirement", "Never display a plaintext password.")
	if string(read(t, path)) != text {
		t.Fatal("no-op changed bytes")
	}
	run(t, "", "update", path, "policy", "P001", "--requirement", "Mask passwords")
	want := strings.Replace(text, "Never display a plaintext password.", "Mask passwords", 1)
	if string(read(t, path)) != want {
		t.Fatal("unrelated content changed")
	}
	run(t, "author schema", "update", path, "policy", "P001", "--requirement", "mask")
	if string(read(t, path)) != want {
		t.Fatal("failed edit persisted")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
}
