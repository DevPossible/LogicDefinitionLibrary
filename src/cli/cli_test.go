package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(t *testing.T, wantErr string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	err := Run(args, &out, os.DirFS("../.."), "0.3.0")
	if (wantErr == "" && err != nil) || (wantErr != "" && (err == nil || !strings.Contains(err.Error(), wantErr))) {
		t.Fatalf("%v: wanted %q, got %v", args, wantErr, err)
	}
	return out.String()
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func fixture(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "sample with spaces")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"discount.consumer.ldl", "discount.ldl", "round.ldl"} {
		data := read(t, filepath.Join("../../docs/examples", file))
		if file == "discount.consumer.ldl" {
			file = "project.ldl"
		}
		write(t, filepath.Join(dir, file), data)
	}
	return dir
}

func TestManifestFilenames(t *testing.T) {
	dir := fixture(t)
	t.Chdir(dir)
	current := read(t, "project.ldl")
	valid := run(t, "", "plan", "--manifest", "project.ldl")
	if err := os.Rename("project.ldl", "ldl.ton"); err != nil {
		t.Fatal(err)
	}
	if run(t, "", "plan") != valid {
		t.Fatal("legacy project fallback changed the plan")
	}
	run(t, "project.ldl", "validate", "--manifest", "project.ldl")
	run(t, "", "bundle", "ldl.ton", "round.ldl", "discount.ldl", "--out", "old.bundle.ton")
	if run(t, "", "plan", "--bundle", "old.bundle.ton") != valid {
		t.Fatal("legacy bundle fallback changed the plan")
	}
	run(t, "no bundle member", "plan", "--bundle", "old.bundle.ton", "--manifest", "project.ldl")
	write(t, "project.ldl", []byte("{}"))
	run(t, "specVersion", "validate")
	write(t, "project.ldl", current)
	write(t, "ldl.ton", []byte("{}"))
	run(t, "", "validate")
	run(t, "", "explain", "example/round")
	run(t, "specVersion", "plan", "--manifest", "ldl.ton")
}

func TestCommands(t *testing.T) {
	if run(t, "", "version") != "0.3.0\n" || !strings.Contains(run(t, ""), "ldl init") {
		t.Fatal("unexpected help or version")
	}
	run(t, "unknown", "unknown")
	run(t, "flag", "validate", "--bogus")
	run(t, "unexpected", "plan", "m")
	dir := fixture(t)
	run(t, "flag", "init", "--out", dir)
	m := filepath.Join(dir, "project.ldl")
	out := filepath.Join(dir, "generated")
	if !strings.Contains(run(t, "", "validate", "--manifest", m), "15 cases") {
		t.Fatal("incomplete validation")
	}
	plan := run(t, "", "plan", "--manifest", m)
	if strings.Index(plan, "example/round@1.0.0/tie") >= strings.Index(plan, "example/discount@1.0.0/tie") {
		t.Fatal("wrong dependency order")
	}
	resolved := filepath.Join(dir, "resolved")
	run(t, "", "resolve", "--manifest", m, "--out", resolved)
	if string(read(t, filepath.Join(resolved, "ldl.lock.json"))) != plan {
		t.Fatal("lock differs from plan")
	}
	run(t, "", "translate", "--manifest", m, "--out", out)
	run(t, "new directory", "translate", "--manifest", m, "--out", out)
	if bytes.Count(read(t, filepath.Join(out, "cases.feature")), []byte("  Scenario: ")) != 15 {
		t.Fatal("missing cases")
	}
	run(t, "", "verify", "--manifest", m, "--out", out, "--locked", "--offline")
	run(t, "", "check", "--manifest", m, "--out", out)
	run(t, "cannot be disabled", "verify", "--manifest", m, "--offline=false")
	write(t, filepath.Join(out, "new"), nil)
	run(t, "unexpected output", "verify", "--manifest", m, "--out", out)
	if err := os.Remove(filepath.Join(out, "new")); err != nil {
		t.Fatal(err)
	}
	brief := filepath.Join(out, "implementation.md")
	write(t, brief, []byte("edited"))
	run(t, "changed output", "check", "--manifest", m, "--out", out)
	if string(read(t, brief)) != "edited" {
		t.Fatal("lost edit")
	}
	if err := os.Remove(brief); err != nil {
		t.Fatal(err)
	}
	run(t, "missing generated", "verify", "--manifest", m, "--out", out)
}

func TestInvalidInputs(t *testing.T) {
	for _, tc := range []struct{ from, to, reason string }{
		{`target =`, `target = "twice", target =`, "duplicate property"},
		{`target =`, `extra = true, target =`, "unknown field"},
		{"round.ldl", "../round.ldl", "unsafe path"},
		{"round.ldl", "discount.ldl", "SHA-256 mismatch"},
		{"#discount", "#missing", "missing pinned"},
		{"example/round", "example/discount", "conflicting pins"},
		{`"pricing"`, `null`, "target"},
	} {
		dir := fixture(t)
		m := filepath.Join(dir, "project.ldl")
		write(t, m, bytes.ReplaceAll(read(t, m), []byte(tc.from), []byte(tc.to)))
		out := filepath.Join(dir, "new")
		run(t, tc.reason, "translate", "--manifest", m, "--out", out)
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatal("wrote on failure")
		}
	}
}

func TestContracts(t *testing.T) {
	for _, tc := range []struct {
		edit   func(*library)
		reason string
	}{
		{func(l *library) { l.Cases = nil }, "/cases"},
		{func(l *library) { l.Cases[1] = l.Cases[0] }, "duplicate"},
		{func(l *library) { l.Cases[0].Rule = "unknown" }, "unknown rule"},
		{func(l *library) { l.Cases[0].Args = nil }, "/cases/0/args"},
		{func(l *library) { l.Cases[0].Error = json.RawMessage(`"FAIL"`) }, "exactly one"},
		{func(l *library) { l.Cases[0].Result = nil; l.Cases[0].Error = json.RawMessage(`null`) }, "/cases/0/error"},
		{func(l *library) { l.Access = nil }, "/access"},
		{func(l *library) { l.Rules["new"] = "untested" }, "uncovered"},
		{func(l *library) { l.Operation = "x(a, a) -> int" }, "parameter"},
		{func(l *library) { l.Format = "future" }, "unsupported LDL format"},
		{func(l *library) { l.Calls = []string{"missing.x"} }, "invalid call"},
		{func(l *library) { l.Calls = []string{} }, "unreferenced"},
		{func(l *library) { l.Dependencies[0].As = "" }, "/dependencies/0/as"},
		{func(l *library) { l.Dependencies[0].ID = l.ID; l.Calls = []string{"round.discount"} }, "cycle"},
		{func(l *library) { l.ID = "new/name" }, "identity"},
	} {
		dir := fixture(t)
		m := filepath.Join(dir, "project.ldl")
		var r request
		if err := decode(read(t, m), &r); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, r.Sources[0].Path)
		var l library
		if err := decode(read(t, p), &l); err != nil {
			t.Fatal(err)
		}
		tc.edit(&l)
		data := encode(l)
		write(t, p, data)
		r.Sources[0].SHA256 = digest(data)
		write(t, m, encode(r))
		run(t, tc.reason, "validate", "--manifest", m)
	}
}

func TestDecode(t *testing.T) {
	for _, in := range []string{`{} {}`, `{"k":1,"K":2}`, `[`, `{"x":`, "\xff", strings.Repeat("[", 66)} {
		var obj any
		if decode([]byte(in), &obj) == nil {
			t.Errorf("accepted %q", in)
		}
	}
}
