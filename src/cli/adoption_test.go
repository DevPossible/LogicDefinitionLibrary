package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const adoptionExample = "../../docs/examples/adoption/"

func sampleAdoption(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files, err := filepath.Glob(adoptionExample + "*.ton")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		write(t, filepath.Join(dir, filepath.Base(file)), read(t, file))
	}
	return filepath.Join(dir, "edit.ton")
}

// Update one reviewed document and its parent digest, leaving the
// standalone examples immutable.
func revisePin(t *testing.T, path, member, old, next string) {
	t.Helper()
	file := filepath.Join(filepath.Dir(path), member)
	original := read(t, file)
	edited := bytes.Replace(original, []byte(old), []byte(next), 1)
	if bytes.Equal(original, edited) {
		t.Fatal("unchanged fixture", member, old)
	}
	write(t, file, edited)
	parent := read(t, path)
	revised := bytes.Replace(parent, []byte(digest(original)), []byte(digest(edited)), 1)
	if bytes.Equal(parent, revised) {
		t.Fatal("missing parent pin", member)
	}
	write(t, path, revised)
}

func TestAdoptionIndex(t *testing.T) {
	path := sampleAdoption(t)
	page := run(t, "", "list", path)
	if !strings.Contains(page, "sales.reviews.editNote") || strings.Contains(page, `"kind":"binding"`) {
		t.Fatalf("expected the selected target without file pin fields: %s", page)
	}
	refs := run(t, "", "references", "--folder", filepath.Dir(path), "--document", "reviews.ldl.ton", "sales.reviews.editNote")
	if !strings.Contains(refs, "edit.ton") || strings.Contains(refs, "summary.ton") {
		t.Fatalf("incorrect adoption references: %s", refs)
	}
}

func TestDomainAdoption(t *testing.T) {
	for _, root := range []string{"edit", "summary"} {
		path := adoptionExample + root + ".ton"
		s := run(t, "", "plan", "--adoption", path)
		if s != run(t, "", "plan", "--adoption", path) {
			t.Fatal("unstable lock")
		}
		var p adoptionPlan
		if err := json.Unmarshal([]byte(s), &p); err != nil {
			t.Fatal(err)
		}
		d := p.Selection
		if len(d.Cases) != 4 || len(p.Governance.Blockers) > 0 || p.Governance.Policies["example/retention@1.0.0#P1"] == nil {
			t.Fatal("missing obligations")
		}
		switch root {
		case "summary":
			if !slices.Contains(d.Labels, "userInterfaces") || !slices.Contains(d.Labels, "persistentStorage") {
				t.Fatal("surface or storage scope missing")
			}
			want := []string{"sales.reviews.note", "sales.reviews.status", "sales.reviews.summary"}
			if !slices.Equal(slices.Sorted(maps.Keys(d.Operations)), want) || len(d.Bindings) != 1 || d.Bindings["sales.ordersDb"] != 1 || strings.Contains(s, "auditSystem") || strings.Contains(s, "editNote") || strings.Contains(s, "database.write") {
				t.Fatal("reader received unrelated access")
			}
		case "edit":
			rule := p.Governance.Policies["example/audit@1.0.0#P3"]
			if rule == nil || len(rule.Origins) != 2 || len(rule.Evidence) != 4 || len(d.Bindings) != 2 || len(d.Operations) != 1 {
				t.Fatal("incomplete audit trace")
			}
			run(t, "", "explain", "example/audit@1.0.0#P3", "--adoption", path)
		}
		dir := filepath.Join(t.TempDir(), "output")
		run(t, "", "validate", "--adoption", path)
		run(t, "", "resolve", "--adoption", path, "--out", dir)
		if !bytes.Equal(read(t, filepath.Join(dir, "ldl.lock.json")), []byte(s)) {
			t.Fatal("different plan and lock")
		}
		run(t, "not selected", "explain", "unrelated", "--adoption", path)
		run(t, "cannot be disabled", "verify", "--adoption", path, "--offline=false")
		run(t, "own pinned", "validate", "--adoption", path, "--manifest", "other")
	}
}

func TestAdoptionGuards(t *testing.T) {
	for _, tc := range []struct{ file, old, next, want string }{
		{"bindings.ton", `revision = 1`, `revision = 2`, "incompatible binding"},
		{"bindings.ton", "database.delete", "database.write", "denied effect"},
		{"bindings.ton", `"note", "revision"`, `"note"`, "denied columns"},
		{"bindings.ton", "append", "other", "missing grant"},
		{"bindings.ton", "sales.reviews.editNote", "sales.reviews.other", "outside binding roots"},
		{"edit.governance.ton", `excluded = []`, `excluded = ["userEdits"]`, "contradictory applicability"},
		{"edit.governance.ton", `resources = []`, `resources = ["unknown"]`, "lacks a selected binding"},
		{"edit.governance.ton", `id = "reviews"`, `id = "another"`, "module scope"},
		{"edit.governance.ton", "editNote.retry", "editNote.absent", "expected a declared selected case"},
		{"reviews.ldl.ton", `operation = "editNote(id, expectedRevision, note, requestId) -> integer | STALE | AUDIT_UNAVAILABLE",`, `operation = "broken()",`, "unsupported operation"},
		{"reviews.ldl.ton", `calls = [], actions =`, `calls = ["editNote"], actions =`, "cycle"},
		{"reviews.ldl.ton", `effects = ["audit.append"]`, `effects = ["audit.delete"]`, "invalid audit effects"},
		{"reviews.ldl.ton", `Review = { columns`, `Review = { effects=["database.delete"], columns`, "denied effect database.delete"},
		{"reviews.ldl.ton", `rule = "E1", scenario = "Commit`, `rule = "MISSING", scenario = "Commit`, "unknown rule"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			path := sampleAdoption(t)
			revisePin(t, path, tc.file, tc.old, tc.next)
			run(t, tc.want, "validate", "--adoption", path)
		})
	}
	path := sampleAdoption(t)
	original := read(t, path)
	for _, tc := range []struct{ old, next, want string }{
		{"bindings.ton", "../bindings.ton", "unsafe"},
		{"ldl-adoption-draft/1", "ldl-adoption-draft/2", "unsupported"},
		{"example/audited-reviews", "example/other", "identity"},
	} {
		write(t, path, bytes.Replace(original, []byte(tc.old), []byte(tc.next), 1))
		run(t, tc.want, "plan", "--adoption", path)
	}
}

func TestAdoptionVerification(t *testing.T) {
	path := sampleAdoption(t)
	dir := filepath.Dir(path)
	output := filepath.Join(dir, "translation")
	run(t, "", "translate", "--adoption", path, "--out", output)
	for _, file := range []string{"ldl.lock.json", "resolved.json", "implementation.md", "cases.feature"} {
		body := string(read(t, filepath.Join(output, file)))
		if !strings.Contains(body, "example/audit@1.0.0#P3") || !strings.Contains(body, "sales.reviews.editNote.unavailable") {
			t.Fatal(file)
		}
	}
	base := []string{"verify", "--adoption", path, "--out", output, "--locked", "--offline"}
	run(t, "missing independent", base...)
	p, err := resolveAdoption(path, "")
	if err != nil {
		t.Fatal(err)
	}
	obs := observations{Format: "ldl-observations-draft/1", Target: p.Request.Target, Fingerprint: p.Fingerprint, Cases: map[string]fields{}}
	file := filepath.Join(dir, "observations.json")
	args := append(base, "--observations", file)
	write(t, file, encode(obs))
	run(t, "missing observation", args...)
	for id, c := range p.Selection.Cases {
		obs.Cases[id] = attribute(c, "expect")
	}
	write(t, file, encode(obs))
	run(t, "", args...)
	obs.Cases["sales.reviews.editNote.saved"]["audit"] = []any{}
	write(t, file, encode(obs))
	run(t, "observation failed", args...)
	obs.Fingerprint = "old"
	write(t, file, encode(obs))
	run(t, "fingerprint mismatch", args...)
	write(t, filepath.Join(output, "resolved.json"), []byte("{}"))
	run(t, "changed output", args...)
	if err := os.Remove(filepath.Join(output, "resolved.json")); err != nil {
		t.Fatal(err)
	}
	run(t, "missing generated", args...)
}

func TestAdoptionExceptionAuthority(t *testing.T) {
	path := sampleAdoption(t)
	dir := filepath.Dir(path)
	file := filepath.Join(dir, "review.ton")
	review := exceptionReview{SpecVersion: specUnkeyed, Format: "ldl-governance-exceptions-draft/1", ManifestSHA256: digest(read(t, path)), Target: "sales.reviews.editNote", Exceptions: []exception{{"example/retention@1.0.0#P2", "Synthetic exception", "publisher"}}}
	args := []string{"validate", "--adoption", path, "--exceptions", file}
	write(t, file, encode(review))
	run(t, "unauthorized reviewer", args...)
	review.Exceptions[0].ApprovedBy = "example-consumer-reviewer"
	write(t, file, encode(review))
	run(t, "", args...)
	write(t, path, append(read(t, path), ' '))
	run(t, "does not match", args...)
}

func TestPolicyReviewAndConflict(t *testing.T) {
	for _, tc := range []struct{ change, want string }{
		{`reviewQuestion = "Does every surface prohibit reveal controls?",`, "unresolved review question"},
		{`forbids = ["auditSystem"],`, "forbids auditSystem required by"},
	} {
		path := sampleAdoption(t)
		dir := filepath.Dir(path)
		consumer := filepath.Join(dir, "edit.governance.ton")
		before := digest(read(t, consumer))
		revisePin(t, consumer, "retention.ldl.ton", "P1 = {", "P1 = { "+tc.change)
		write(t, path, bytes.Replace(read(t, path), []byte(before), []byte(digest(read(t, consumer))), 1))
		result := run(t, "", "plan", "--adoption", path)
		if !strings.Contains(result, tc.want) {
			t.Fatal(tc.want)
		}
		if strings.Contains(tc.change, "forbids") && (!strings.Contains(result, "via organization example") || !strings.Contains(result, "via definition sales.reviews.editNote")) {
			t.Fatal("missing conflict origin")
		}
		run(t, tc.want, "translate", "--adoption", path, "--out", filepath.Join(dir, "out"))
	}
}

func TestGrantShapes(t *testing.T) {
	resource := fields{"kind": "resource", "type": "database", "revision": 1, "schemas": fields{"db": fields{"procedures": fields{"record": fields{"inputs": fields{"a": "string", "b": "string"}, "outputs": fields{"ok": "bool"}, "effects": []string{"database.write"}}}}}}
	use := fields{"schema": "db", "procedure": "record", "action": "execute", "scope": "currentTenant", "inputs": []string{"a", "b"}, "outputs": []string{"ok"}}
	grant := grant{Revision: 1, Allow: []fields{use}}
	if _, err := authorizeAccess(use, resource, grant); err != nil {
		t.Fatal(err)
	}
	use["inputs"] = []string{"a"}
	if _, err := authorizeAccess(use, resource, grant); err == nil {
		t.Fatal("missing input accepted")
	}
	grant.Allow = append(grant.Allow, use)
	if _, err := authorizeAccess(use, resource, grant); err == nil {
		t.Fatal("ambiguous grant accepted")
	}
}
