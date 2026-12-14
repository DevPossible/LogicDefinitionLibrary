package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeDomain(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		dir := fixture(t)
		a, b := filepath.Join(dir, "discount.ldl.ton"), filepath.Join(dir, "round.ldl.ton")
		dest := filepath.Join(dir, "pricing.ldl.ton")
		if keyed {
			run(t, "", "add", a, "case", "probe", "--source-key", "DP1", "--arg-number", "1", "--arg-number", "50", "--result-number", "1")
			issue(t, b)
		}
		original := read(t, a)
		args := []string{"merge", a, b, "--domain", "pricing", "--id", "example/pricing", "--version", "2.0.0", "--out", dest}
		run(t, "", args...)
		run(t, "fresh", args...)
		merged := read(t, dest)
		if !bytes.Equal(original, read(t, a)) || !bytes.Contains(merged, []byte(digest(original))) || !bytes.Contains(merged, []byte("/domain/definitions/nearest/cases/*/args")) {
			t.Fatal("lost inputs, provenance or author checks")
		}
		var doc struct {
			SpecVersion string
			EntityKeys  entityKeys
			Domain      struct {
				Definitions map[string]struct {
					Calls []string
					Cases []example
				}
			}
		}
		if err := json.Unmarshal([]byte(run(t, "", "read", dest)), &doc); err != nil {
			t.Fatal(err)
		}
		defs := doc.Domain.Definitions
		if len(defs) != 2 || defs["discount"].Calls[0] != "nearest" || len(defs["nearest"].Cases) != 5 {
			t.Fatal(doc)
		}
		if keyed {
			probe := defs["discount"].Cases[10]
			round := defs["nearest"].Cases[0]
			if doc.SpecVersion != "1.1" || doc.EntityKeys[probe.Source[1:]] != "function/pricing.nearest" || doc.EntityKeys[round.Source[1:]] != "requirement/pricing.nearest.R1" {
				t.Fatal(doc)
			}
		} else if doc.SpecVersion != "1.0" {
			t.Fatal(doc)
		}
		issue(t, dest)
		run(t, "", "read", dest)
	}
}

func TestMergeRulesAndCollisions(t *testing.T) {
	dir := fixture(t)
	a, b := filepath.Join(dir, "round.ldl.ton"), filepath.Join(dir, "more.ldl.ton")
	other := strings.NewReplacer("example/round", "example/more", "R1", "R3", "R2", "R4", "id = \"below\"", "id = \"small\"", "id = \"tie\"", "id = \"half\"", "id = \"above\"", "id = \"large\"", "id = \"limit\"", "id = \"max\"", "id = \"zero-divisor\"", "id = \"bad\"").Replace(string(read(t, a)))
	write(t, b, []byte(other))
	issue(t, a)
	issue(t, b)
	run(t, "", "update", b, "requirement", "RQ1", "--text", "See #RQ2.")
	dest := filepath.Join(dir, "out.ton")
	run(t, "", "merge", a, b, b, "--out", dest, "--id", "example/combined", "--version", "1.0.0")
	var l library
	if err := decode(read(t, dest), &l); err != nil || l.Rules["R3"] != "See #RQ4." || l.Keys["TC6"] != "case/small" || l.Cases[5].Rule != "#RQ3" || len(l.Cases) != 10 {
		t.Fatal(l, err)
	}
	run(t, "", "update", dest, "case", "TC6", "--result-number", "0")
}

func TestMergeConflicts(t *testing.T) {
	a := draftFile(t)
	dir := filepath.Dir(a)
	b, dest := filepath.Join(dir, "b.ton"), filepath.Join(dir, "merged.ton")
	original := string(read(t, a))
	second := strings.Replace(original, "example/governance", "example/other", 1)
	args := []string{"merge", a, b, "--id", "example/combined", "--version", "1.0.0", "--out", dest}
	for _, tc := range []struct{ body, want string }{
		{original + " ", "conflicting identity"},
		{strings.Replace(second, "illustrative-only", "restricted", 1), "incompatible license"},
		{strings.Replace(second, "Never display", "Display", 1), "policies/P001"},
		{second + "\n#! { /version = string(required) }", "different author schemas"},
		{strings.Replace(second, "policies = {", `policies = { Extra = { requirement="No audit", appliesTo=["userEdits"], forbids=["auditSystem"] },`, 1), "policy conflict"},
	} {
		write(t, b, []byte(tc.body))
		run(t, tc.want, args...)
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatal("partial output")
		}
	}
	write(t, b, []byte(second))
	run(t, "fresh", "merge", a, b, "--id", "example/combined", "--version", "1.0.0", "--out", a)
	run(t, ".ldl-output-", "merge", a, b, "--id", "example/combined", "--version", "1.0.0", "--out", filepath.Join(dir, "missing", "out.ton"))
	run(t, "", args...)
	run(t, "", "update", dest, "policy", "P001", "--requirement", "Keep private.")
}
