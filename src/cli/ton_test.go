package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DevPossible/devpossible-ton/src/Go"
)

func TestTONProfiles(t *testing.T) {
	if !strings.Contains(run(t, "", "licenses"), "DevPossible") {
		t.Fatal("missing TON license")
	}
	run(t, "usage", "licenses", "unexpected")
	files, err := filepath.Glob("../../docs/examples/*.ton")
	if err != nil || len(files) < 8 {
		t.Fatal("missing TON examples", err)
	}
	for _, file := range files {
		before := read(t, file)
		raw := run(t, "", "read", file)
		if !json.Valid([]byte(raw)) || !strings.HasPrefix(raw, `{"specVersion":"`) || !bytes.Equal(read(t, file), before) {
			t.Fatalf("invalid projection or changed source %s", file)
		}
	}
	run(t, "usage", "read")
	run(t, "missing.ton", "read", filepath.Join(t.TempDir(), "missing.ton"))
}

func TestSpecVersion(t *testing.T) {
	dir := fixture(t)
	file := filepath.Join(dir, "round.ldl.ton")
	original := string(read(t, file))
	header := `specVersion = "1.0",`
	for _, tc := range []struct{ replacement, want string }{
		{"", "requires specVersion"},
		{"specVersion = 1,", "requires specVersion"},
		{`specVersion = "99.0.0",`, "unsupported LDL specVersion"},
		{`specVersion = "1.2",`, "unsupported LDL specVersion"},
		{`specVersion = "1.1",`, `expected specVersion = "1.0"`},
		{header + " entityKeys = {},", `expected specVersion = "1.1"`},
		{`specVersion = "1.1", entityKeys = null,`, "entityKeys must be an object"},
		{`something = "specVersion", ` + header, "first LDL property"},
		{header + header, "duplicate"},
	} {
		data := []byte(strings.Replace(original, header, tc.replacement, 1))
		write(t, file, data)
		run(t, tc.want, "read", file)
		run(t, tc.want, "reissue-keys", file, "--apply", "--if-sha256", digest(data))
		if !bytes.Equal(data, read(t, file)) {
			t.Fatal("invalid document changed")
		}
	}
	write(t, file, []byte(strings.Replace(original, header, "/* comment */ "+header, 1)))
	report := issue(t, file)
	if !strings.Contains(string(read(t, file)), `/* comment */ specVersion = "1.1",`) ||
		!strings.Contains(report, `"originalSpecVersion": "1.0"`) || !strings.Contains(report, `"specVersion": "1.1"`) {
		t.Fatal("key issuance did not upgrade the header", report)
	}
}

func TestSpecVersionInTranslation(t *testing.T) {
	dir := fixture(t)
	out := filepath.Join(dir, "generated")
	manifest := filepath.Join(dir, "ldl.ton")
	child := filepath.Join(dir, "round.ldl.ton")
	oldHash := digest(read(t, child))
	issue(t, child)
	write(t, manifest, bytes.Replace(read(t, manifest), []byte(oldHash), []byte(digest(read(t, child))), 1))
	run(t, "", "translate", "--manifest", manifest, "--out", out)
	var lock graph
	var docs []library
	if err := json.Unmarshal(read(t, filepath.Join(out, "ldl.lock.json")), &lock); err != nil || lock.SpecVersion != "1.0" {
		t.Fatal("missing lock specification", err)
	}
	if err := json.Unmarshal(read(t, filepath.Join(out, "resolved.json")), &docs); err != nil || len(docs) != 2 {
		t.Fatal("invalid resolved documents", err)
	}
	for _, doc := range docs {
		want := map[string]string{"example/round": "1.1", "example/discount": "1.0"}
		if doc.SpecVersion != want[doc.ID] || doc.Version != "1.0.0" || doc.Format != "ldl-draft/1" {
			t.Fatalf("incorrect versions for %s", doc.ID)
		}
	}
}

func TestTONValidationLayers(t *testing.T) {
	const input = "{specVersion='1.0', format='ldl-bindings-draft/1', target='abc', roots=['root'], bindings={}}"
	for _, tc := range []struct{ source, message string }{
		{input + "\n#! { /target = string(minLength(4)) }", "author schema: /target"},
		{input + "\n#! { /extra = string(default('x')) }", "defaults"},
		{strings.Replace(input, "target='abc'", "target=1", 1) + "\n#! { /target = int }", "/target"},
		{strings.Replace(input, "target='abc'", "target='abc', TARGET='b'", 1), "duplicate key"},
		{strings.Replace(input, "'root'", "undefined", 1), "undefined"},
		{strings.Replace(input, "bindings={}", "bindings={(hidden)}", 1), "named LDL properties"},
		{strings.Replace(input, "['root']", "[]", 1), "/roots"},
		{input + "\n#! { /target = string(noSuchRule) }", "noSuchRule"},
		{"[]", "object"},
	} {
		path := filepath.Join(t.TempDir(), "invalid.ton")
		write(t, path, []byte(tc.source))
		if got := run(t, tc.message, "read", path); got != "" {
			t.Errorf("partial projection %s", got)
		}
	}
}

func TestPublishedTONExamples(t *testing.T) {
	for _, path := range []string{"../../docs/ton.md", "../../skills/ldl-extract/references/draft.md"} {
		markdown := strings.ReplaceAll(string(read(t, path)), "\r\n", "\n")
		complete := 0
		for i, block := range strings.Split(markdown, "```ton\n")[1:] {
			text, _, closed := strings.Cut(block, "\n```")
			if !closed {
				t.Fatalf("%s example %d missing closing fence", path, i+1)
			}
			if strings.HasPrefix(text, "rules =") {
				text = "{\n" + text + "\n}"
			}
			doc, err := ton.Parse(text, ton.ParseOptions{Strict: true, MaxDepth: 64})
			if err != nil || doc.Root == nil {
				t.Fatalf("%s example %d: %v", path, i+1, err)
			}
			if doc.Root.Properties["format"] != nil {
				complete++
				if _, err := readTON([]byte(text)); err != nil {
					t.Fatalf("%s example %d: %v", path, i+1, err)
				}
			}
		}
		if complete == 0 {
			t.Fatalf("missing complete LDL document in %s", path)
		}
	}
}

func TestTONCommentsAndPins(t *testing.T) {
	dir := fixture(t)
	t.Chdir(dir)
	run(t, "", "validate")
	before := run(t, "", "read", "discount.ldl.ton")
	if strings.Contains(before, "Keep both ties") || !strings.Contains(before, "This is the amount saved.") {
		t.Fatal("wrong multiline rule or comment leaked")
	}
	data := append([]byte("/* reviewed again */\n"), read(t, "discount.ldl.ton")...)
	write(t, "discount.ldl.ton", data)
	if run(t, "", "read", "discount.ldl.ton") != before {
		t.Fatal("comment changed data")
	}
	run(t, "SHA-256 mismatch", "validate")
	if !bytes.Equal(data, read(t, "discount.ldl.ton")) {
		t.Fatal("source rewritten")
	}
}
