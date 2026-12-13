package cli

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestCheckRelease(t *testing.T) {
	original := githubClient
	t.Cleanup(func() { githubClient = original })
	calls := 0
	body := `{"tag_name":"v0.10.0"}`
	status := 200
	githubClient = &http.Client{Transport: fakeTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.String() != releaseURL || req.Method != "GET" || req.Body != nil {
			t.Fatal("unexpected request")
		}
		if status == 0 {
			return nil, errors.New("offline")
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	run(t, "", "version")
	run(t, "", "help")
	run(t, "choose", "update")
	run(t, "choose", "update", "--check", "--apply")
	run(t, "choose", "update", "--check", "--skills")
	if calls != 0 {
		t.Fatal("implicit network access")
	}
	for _, command := range []string{"version", "update"} {
		if !strings.Contains(run(t, "", command, "--check"), "Update available") {
			t.Fatal("incorrect semver comparison")
		}
	}
	for installed, msg := range map[string]string{"dev": "Development", "0.10.0": "Up to date", "0.11.0": "ahead", "0.10.0-rc": "Development", "0.10.1": "ahead"} {
		var out bytes.Buffer
		if err := checkRelease(&out, installed, githubClient); err != nil || !strings.Contains(out.String(), msg) {
			t.Fatal(installed, err, out.String())
		}
	}
	for _, value := range []string{`{"tag_name":"v1.0.0","draft":true}`, `{"tag_name":"v2.0.0","prerelease":true}`, `{"tag_name":"bad"}`} {
		body = value
		run(t, "stable", "version", "--check")
	}
	body = "!"
	run(t, "invalid", "update", "--check")
	status = 403
	run(t, "HTTP 403", "update", "--check")
	status = 0
	run(t, "offline", "update", "--check")
}

func TestExplainSharedDependency(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "ldl.json")
	var m request
	if err := decode(read(t, path), &m); err != nil {
		t.Fatal(err)
	}
	other := bytes.ReplaceAll(read(t, filepath.Join(dir, "discount.ldl.json")), []byte("example/discount"), []byte("example/other"))
	write(t, filepath.Join(dir, "other.json"), other)
	m.Roots = append(m.Roots, "example/other@1.0.0#discount")
	m.Sources = append(m.Sources, source{ID: "example/other", Version: "1.0.0", SHA256: digest(other), Path: "other.json"})
	write(t, path, encode(m))
	out := run(t, "", "explain", "example/round", "--manifest", path)
	if strings.Count(out, " -> example/round@1.0.0#nearest") != 2 || !strings.Contains(out, m.Sources[1].SHA256) {
		t.Fatal(out)
	}
	for _, query := range []string{"example/round@1.0.0", "example/round@1.0.0#nearest"} {
		if run(t, "", "explain", "--manifest", path, query) != out {
			t.Fatal(query)
		}
	}
	if strings.Contains(run(t, "", "explain", "example/other", "--manifest", path), "example/discount") {
		t.Fatal("unrelated root")
	}
	run(t, "requires", "explain")
	run(t, "not selected", "explain", "example/round@2.0.0", "--manifest", path)
	write(t, filepath.Join(dir, "other.json"), []byte("changed"))
	run(t, "SHA-256", "explain", "example/round", "--manifest", path)
}

func TestUpdatePreservesLocalSkills(t *testing.T) {
	cmd := project(t)
	if !strings.Contains(cmd("", "", "update", "--skills", "--apply"), "No matching") {
		t.Fatal("unexpected installation")
	}
	cmd("", "choose", "update", "--skills", "--workflow", "nope")
	cmd("", "choose", "update", "--skills", "--agent", "nope")
	cmd("", "", "init", "--workflow", "extract")
	if !strings.Contains(cmd("", "", "update", "--skills", "--workflow", "migrate"), "Current") {
		t.Fatal("migration skill not recognized")
	}
	local := ".agents/skills/ldl-extract/SKILL.md"
	write(t, local, []byte("local"))
	cmd("", "preserved", "update", "--skills", "--apply")
	if string(read(t, local)) != "local" {
		t.Fatal("overwrote customization")
	}
	if entries, _ := os.ReadDir(".agents"); len(entries) != 1 {
		t.Fatal("created unnecessary backup")
	}
}

func TestSafeUpdateAndRollback(t *testing.T) {
	project(t, ".claude/skills/ldl-consume", ".github/skills/ldl-consume")
	dir := ".claude/skills/ldl-consume"
	write(t, dir+"/SKILL.md", []byte("old"))
	write(t, ".github/skills/ldl-consume/SKILL.md", []byte("old"))
	next := fstest.MapFS{"skills/ldl-consume/SKILL.md": {Data: []byte("new")}}
	known := map[string]string{fingerprint(output{"SKILL.md": []byte("old")}): "ldl-consume"}
	var out bytes.Buffer
	if err := updateSkills(&out, next, "consume", "claude", false, known); err != nil || !strings.Contains(out.String(), "Would update") {
		t.Fatal(out.String(), err)
	}
	if string(read(t, dir+"/SKILL.md")) != "old" {
		t.Fatal("preview mutated skill")
	}
	if err := updateSkills(&out, next, "consume", "claude", true, known); err != nil {
		t.Fatal(err)
	}
	backups, _ := filepath.Glob(".claude/.ldl-backup-*/ldl-consume/SKILL.md")
	if len(backups) != 1 || string(read(t, backups[0])) != "old" || string(read(t, dir+"/SKILL.md")) != "new" || string(read(t, ".github/skills/ldl-consume/SKILL.md")) != "old" {
		t.Fatal("backup or filter failed")
	}
	if _, err := replaceSkill(".claude", dir, "stale fingerprint", output{"SKILL.md": []byte("changed")}); err == nil || string(read(t, dir+"/SKILL.md")) != "new" {
		t.Fatal("failed to roll back a concurrent edit")
	}
}
