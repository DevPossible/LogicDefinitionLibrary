package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestNestedKeyIssuance(t *testing.T) {
	for _, tc := range []struct{ file, key, address string }{
		{"tasks.acceptance", "TC1", "case/duplicates"},
		{"reviews.ldl", "MD1", "module/sales.reviews"},
		{"checkout.ldl", "WF1", "workflow/checkout.approval"},
		{"dashboard.application", "SF1", "surface/review"},
		{"consumer", "BI1", "binding/sales.ordersDb"},
		{"consumer", "AX1", "access/sales.ordersDb.sales:Review:select"},
		{"discount.consumer", "SO1", "source/example/discount"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "example.ton")
			write(t, path, read(t, "../../docs/examples/"+tc.file+".ton"))
			issue(t, path)
			var result struct{ EntityKeys entityKeys }
			if err := json.Unmarshal([]byte(run(t, "", "read", path)), &result); err != nil {
				t.Fatal(err)
			}
			if result.EntityKeys[tc.key] != tc.address {
				t.Fatal(result)
			}
			old := read(t, path)
			issue(t, path)
			if !bytes.Equal(read(t, path), old) {
				t.Fatal("second reissue changed bytes")
			}
		})
	}
}

func TestSourceEntryChecks(t *testing.T) {
	for _, tc := range []struct{ file, match, replace, want string }{
		{"reviews.ldl", `rule = "L1",`, "", "needs a source entry"},
		{"reviews.ldl", `rule = "L1",`, `source = "#sales.reviews.label",`, ""},
		{"reviews.ldl", `rule = "L1",`, `source = "#missing",`, "unknown source"},
		{"reviews.ldl", `rule = "L1",`, `rule = "L2",`, "unknown rule"},
		{"tasks.acceptance", `checks = ["R2"]`, `checks = ["BAD"]`, "unknown check"},
		{"round.ldl", `rule = "R1",`, "", "needs exactly one source entry"},
	} {
		orig := string(read(t, "../../docs/examples/"+tc.file+".ton"))
		changed := strings.Replace(orig, tc.match, tc.replace, 1)
		if orig == changed {
			t.Fatal("fixture changed")
		}
		path := filepath.Join(t.TempDir(), "example.ton")
		write(t, path, []byte(changed))
		run(t, tc.want, "read", path)
	}
}

func TestEditTriviaAndConflicts(t *testing.T) {
	path := draftFile(t)
	orig := string(read(t, path))
	annotated := strings.Replace(orig, "requirement =", "requirement:string =", 1)
	write(t, path, []byte(annotated))
	run(t, "", "update", path, "policy", "P001", "--requirement", "Hide secrets.")
	if string(read(t, path)) != strings.Replace(annotated, "Never display a plaintext password.", "Hide secrets.", 1) {
		t.Fatal("lost annotation")
	}
	commented := strings.Replace(orig, `["userEdits"]`, `[/* keep */ "userEdits"]`, 1)
	write(t, path, []byte(commented))
	run(t, "discard a comment", "update", path, "policy", "P003", "--applies-to", "imports")
	write(t, path+".ldl-lock", nil)
	run(t, "lock draft", "update", path, "policy", "P001", "--requirement", "changed")
	if string(read(t, path)) != commented {
		t.Fatal("overwrote a locked draft")
	}
}
