package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func project(t *testing.T, folders ...string) func(string, string, ...string) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	for _, dir := range folders {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	return func(input, wantErr string, args ...string) string {
		t.Helper()
		var out bytes.Buffer
		err := runCLI(args, strings.NewReader(input), &out, os.DirFS(root), "dev")
		if (err == nil) != (wantErr == "") || err != nil && !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("%v: expected %q, got %v, output %s", args, wantErr, err, out.String())
		}
		return out.String()
	}
}

func TestWorkflowSelection(t *testing.T) {
	for workflow, skill := range map[string]string{
		"publish": "ldl-publish", "consume": "ldl-consume", "extract": "ldl-extract", "migrate": "ldl-extract",
	} {
		t.Run(workflow, func(t *testing.T) {
			cmd := project(t)
			result := cmd("", "", "init", "--workflow", workflow)
			if !strings.Contains(result, "Installed") || strings.Contains(result, "Choose") {
				t.Fatalf("noninteractive output %s", result)
			}
			dir := filepath.Join(".agents", "skills", skill)
			if !strings.Contains(string(read(t, filepath.Join(dir, "SKILL.md"))), "name: "+skill+"\n") {
				t.Fatal("wrong skill")
			}
			if !strings.Contains(cmd("", "", "install", "--workflow", workflow), "Already installed") {
				t.Fatal("repeat changed the project")
			}
			entries, err := os.ReadDir(".")
			if err != nil || len(entries) != 1 || entries[0].Name() != ".agents" {
				t.Fatalf("unexpected project files %v, %v", entries, err)
			}
		})
	}
}

func TestInteractiveSetup(t *testing.T) {
	cmd := project(t)
	cmd("", "input ended", "init")
	cmd("extract\n", "input ended", "install")
	if result := cmd("bad\n3\nclaude\n", "", "init"); !strings.Contains(result, "No agent folder") {
		t.Fatal(result)
	}
	read(t, ".claude/skills/ldl-extract/references/draft.md")
	if result := cmd("consume\n", "", "install"); strings.Contains(result, "No agent folder") {
		t.Fatal(result)
	}
	read(t, ".claude/skills/ldl-consume/SKILL.md")
	if result := cmd("", "", "install", "--workflow", "extract"); !strings.Contains(result, "Already installed") {
		t.Fatal("migration and extraction should share the skill")
	}
}

func TestDefaultFallback(t *testing.T) {
	cmd := project(t)
	cmd("publish\n\n", "", "init")
	read(t, ".agents/skills/ldl-publish/SKILL.md")
}

func TestDetectionAndCustomizations(t *testing.T) {
	cmd := project(t, ".agents", ".codex", ".github/workflows", ".claude", ".cursor", ".gemini")
	out := cmd("", "", "init", "--workflow", "extract")
	if strings.Count(out, "Installed ") != 5 || strings.Contains(out, "Already installed") {
		t.Fatal(out)
	}
	for _, agent := range []string{"agents", "github", "claude", "cursor", "gemini"} {
		read(t, "."+agent+"/skills/ldl-extract/agents/openai.yaml")
	}
	custom := ".claude/skills/ldl-extract/references/draft.md"
	write(t, custom, []byte("team rules"))
	write(t, ".github/skills/ldl-extract/private", []byte("local"))
	if err := os.Remove(".agents/skills/ldl-extract/SKILL.md"); err != nil {
		t.Fatal(err)
	}
	out = cmd("", "review differences", "install", "--workflow", "migrate")
	if strings.Count(out, "Preserved") != 3 || string(read(t, custom)) != "team rules" {
		t.Fatal(out)
	}
	cmd("", "", "install", "--workflow", "consume", "--agent", "codex")
	read(t, ".agents/skills/ldl-consume/SKILL.md")
	if _, err := os.Stat(".claude/skills/ldl-consume"); !os.IsNotExist(err) {
		t.Fatal("explicit agent leaked into another folder")
	}
}

func TestBlockedTargets(t *testing.T) {
	cmd := project(t, ".claude", ".github")
	cmd("", "choose a workflow", "init", "--workflow", "../bad")
	cmd("", "choose an agent", "install", "--agent", "../../other")
	write(t, ".github/skills", []byte("local file"))
	cmd("", "refusing", "init", "--workflow", "publish")
	if _, err := os.Stat(".claude/skills"); !os.IsNotExist(err) {
		t.Fatal("wrote before preflight")
	}
	cmd("", "", "install", "--workflow", "publish", "--agent", "claude")
	read(t, ".claude/skills/ldl-publish/SKILL.md")
}

func TestNoAgentSymlinkTraversal(t *testing.T) {
	cmd := project(t)
	external := t.TempDir()
	if err := os.Symlink(external, ".agents"); err != nil {
		t.Skip(err)
	}
	cmd("", "refusing", "init", "--workflow", "consume")
	if _, err := os.Stat(filepath.Join(external, "skills")); !os.IsNotExist(err) {
		t.Fatal("followed symlink")
	}
}

func TestSkillExport(t *testing.T) {
	cmd := project(t)
	cmd("", "either", "export")
	cmd("", "either", "export", "--list", "--out", "kit")
	cmd("", "choose a workflow", "export", "--list", "--workflow", "other")
	all := cmd("", "", "export", "--list")
	if strings.Count(all, "/SKILL.md\n") != 3 || strings.Count(all, "\n") != 7 {
		t.Fatal(all)
	}
	cmd("", "", "export", "--out", "kit")
	for _, path := range strings.Fields(all) {
		read(t, filepath.Join("kit", path))
	}
	cmd("", "new directory", "export", "--out", "kit")
	cmd("", "", "export", "--workflow", "migrate", "--out", "manual")
	if entries, err := os.ReadDir("manual"); err != nil || len(entries) != 1 || entries[0].Name() != "ldl-extract" {
		t.Fatal(entries, err)
	}
	read(t, "manual/ldl-extract/SKILL.md")
	if err := exportSkills(io.Discard, fstest.MapFS{}, "", "", true); err == nil {
		t.Fatal("accepted empty bundle")
	}
	if err := writeNew("blocked", output{"../escaped": nil}); err == nil {
		t.Fatal("accepted unsafe path")
	}
}
