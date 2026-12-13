package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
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
		if !json.Valid([]byte(raw)) || !bytes.Equal(read(t, file), before) {
			t.Fatalf("invalid projection or changed source %s", file)
		}
	}
	run(t, "usage", "read")
	run(t, "missing.ton", "read", filepath.Join(t.TempDir(), "missing.ton"))
}

func TestTONValidationLayers(t *testing.T) {
	const input = "{format='ldl-bindings-draft/1', target='abc', roots=['root'], bindings={}}"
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
		_, block, found := strings.Cut(string(read(t, path)), "```ton\n")
		text, _, closed := strings.Cut(block, "\n```")
		if !found || !closed {
			t.Fatalf("missing TON example in %s", path)
		}
		if _, err := readTON([]byte(text)); err != nil {
			t.Fatalf("%s: %v", path, err)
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
