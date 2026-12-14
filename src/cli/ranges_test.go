package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuleAndCaseSourceRanges(t *testing.T) {
	for _, newline := range []string{"\n", "\r\n"} {
		file := filepath.Join(fixture(t), "round.ldl.ton")
		text := strings.ReplaceAll(string(read(t, file)), "\r\n", "\n")
		text = strings.Replace(text, `R2 = "`, `/* 中文, } */ R2:string = "`, 1)
		write(t, file, []byte(strings.ReplaceAll(text, "\n", newline)))
		original := read(t, file)
		run(t, "", "update", file, "case", "tie", "--result-number", "1")
		if !bytes.Equal(read(t, file), original) {
			t.Fatal("no-op allocated keys")
		}
		issue(t, file)
		before := read(t, file)
		old := `"Return RANGE for an argument outside its domain. Do not coerce non-integers."`
		next := "Use RANGE – 保留.\nNo coercion."
		run(t, "", "update", file, "requirement", "RQ2", "--text", next)
		want := bytes.Replace(before, []byte(old), []byte(literal(next)), 1)
		if bytes.Equal(before, want) || !bytes.Equal(read(t, file), want) {
			t.Fatal("rule edit changed neighboring bytes")
		}
		run(t, "", "update", file, "case", "TC2", "--result-number", "2")
		expected := bytes.Replace(want, []byte("args = [50, 100], result = 1"), []byte("args = [50, 100], result = 2"), 1)
		if bytes.Equal(want, expected) || !bytes.Equal(read(t, file), expected) {
			t.Fatal("case edit changed neighboring bytes")
		}
		run(t, "", "read", file)
	}
}

func TestCollectionSeparators(t *testing.T) {
	for _, kind := range []string{"type", "access"} {
		for _, target := range []string{"first", "middle", "last", "only"} {
			t.Run(kind+"/"+target, func(t *testing.T) {
				file := nestedFixture(t, "reviews.ldl")
				owner := "sales"
				if kind == "access" {
					owner = "sales.reviews.label"
				}
				ids := []string{"first", "middle", "last"}
				if target == "only" {
					ids = []string{"only"}
				}
				for _, id := range ids {
					args := []string{"add", file, kind, id, "--owner", owner}
					if kind == "type" {
						args = append(args, "--base", "string")
					} else {
						args = append(args, "--resource", "db", "--operation", "read")
					}
					run(t, "", args...)
				}
				run(t, "", "remove", file, kind, target, "--owner", owner)
				for _, id := range ids {
					if id != target {
						run(t, "", "get", file, kind, owner+"."+id)
					}
				}
				run(t, "", "read", file)
			})
		}
	}
}
