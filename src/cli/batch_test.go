package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

const discountChanges = `{
 specVersion="1.0",
 format="ldl-changes-draft/1",
 operations=[
  {action="add",kind="requirement",id="D3",before="RQ1",properties={text="Zero stays zero. See #RQ1."}},
  {action="add",kind="case",id="zero",properties={sourceKey="RQ3",args=[0,50],result=0}},
  {action="rename",kind="case",id="zero",newId="zeroCents"}
 ]
}`

func TestDiscountBatch(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "discount.ldl.ton")
	before := read(t, path)
	file := filepath.Join(dir, "edits.ton")
	write(t, file, []byte(discountChanges))
	if !strings.Contains(run(t, "", "apply", path, "--from", file, "--dry-run", "--human"), "Previewed 3 operations") {
		t.Fatal("missing human summary")
	}
	var preview struct {
		NewSha256 string
		Diff      struct{ Changed bool }
	}
	if err := json.Unmarshal([]byte(run(t, "", "apply", path, "--from", file, "--dry-run")), &preview); err != nil || !preview.Diff.Changed || !bytes.Equal(read(t, path), before) {
		t.Fatal(preview, err)
	}
	var out bytes.Buffer
	if err := runCLI([]string{"apply", path, "--from", "-", "--if-sha256", digest(before)}, strings.NewReader(discountChanges), &out, nil, "test"); err != nil {
		t.Fatal(err)
	}
	saved := read(t, path)
	if digest(saved) != preview.NewSha256 || !bytes.Contains(saved, []byte("zeroCents")) || !bytes.Contains(saved, []byte("// Keep both ties.")) {
		t.Fatal(string(saved))
	}
	schema := bytes.Index(before, []byte("#!"))
	if !bytes.HasSuffix(saved, before[schema:]) {
		t.Fatal("changed author schema")
	}
	run(t, "retired", "remove", path, "requirement", "D3")
	if !bytes.Equal(saved, read(t, path)) {
		t.Fatal("removed a referenced requirement")
	}
	run(t, "", "rename", path, "requirement", "RQ3", "NewRule")
	var l library
	if err := decode(read(t, path), &l); err != nil || l.Keys["RQ3"] != "requirement/NewRule" || l.Cases[10].Source != "#RQ3" {
		t.Fatal(l, err)
	}
	run(t, "duplicate", "rename", path, "case", "TC1", "tie")
	run(t, "invalid ID", "rename", path, "case", "TC1", "bad name")
	run(t, "unknown", "rename", path, "case", "unknown", "c")
}

func TestBatchRollback(t *testing.T) {
	path := filepath.Join(fixture(t), "discount.ldl.ton")
	before := read(t, path)
	for _, tc := range []struct{ old, new, want string }{
		{"zeroCents", "tie", "operation 3"},
		{"RQ3", "OP1", "uncovered"},
		{"sourceKey", "unsupported", "unsupported"},
		{"result=0", "result=0,error='FAIL'", "choose a result"},
		{"args=[0,50]", "args=4", "needs an array"},
		{"args=[0,50]", "args=[0]", "count"},
		{"properties={text", "other={text", "unknown field"},
		{"text=", "text=null,bad=", "unsupported"},
		{"specVersion=\"1.0\"", "specVersion=\"1.2\"", "unsupported"},
	} {
		input := strings.Replace(discountChanges, tc.old, tc.new, 1)
		var out bytes.Buffer
		err := runCLI([]string{"apply", path, "--from", "-", "--json"}, strings.NewReader(input), &out, nil, "test")
		if err == nil || !strings.Contains(err.Error(), tc.want) || !json.Valid(out.Bytes()) || !bytes.Equal(before, read(t, path)) {
			t.Fatalf("%s: %v %s", tc.old, err, out.String())
		}
	}
}

func TestRenameGovernance(t *testing.T) {
	file := draftFile(t)
	run(t, "", "update", file, "policy", "P001", "--requirement", "Review P001 before release.")
	run(t, "", "rename", file, "policy", "P001", "privacy")
	var g governance
	if err := decode(read(t, file), &g); err != nil || g.Keys["PL1"] != "policy/privacy" || g.Sets["dataProtection"][0] != "privacy" || g.Policies["privacy"].Requirement != "Review P001 before release." {
		t.Fatal(g, err)
	}
	run(t, "supersede", "rename", file, "decision", "ADR1", "never")
	run(t, "", "rename", file, "set", "dataProtection", "protection")
	if !strings.Contains(run(t, "", "explain", "sales", "--governance", file), "protection") {
		t.Fatal("nested set link lost")
	}
}
