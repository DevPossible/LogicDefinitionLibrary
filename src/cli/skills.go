package cli

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var workflows = []string{"publish", "extract", "migrate", "consume"}
var agents = []string{"agents", "codex", "claude", "github", "cursor", "gemini"}

func skillName(workflow string) (string, error) {
	if !slices.Contains(workflows, workflow) {
		return "", fmt.Errorf("choose a workflow from %s", strings.Join(workflows, ", "))
	}
	if workflow == "migrate" {
		return "ldl-extract", nil
	}
	return "ldl-" + workflow, nil
}

func prompt(input *bufio.Scanner, out io.Writer, question string, options []string, fallback string) (string, error) {
	for {
		fmt.Fprintln(out, question)
		for i, option := range options {
			fmt.Fprintf(out, "  %d. %s\n", i+1, option)
		}
		fmt.Fprint(out, "Choose a name or number: ")
		if !input.Scan() {
			if err := input.Err(); err != nil {
				return "", err
			}
			return "", fmt.Errorf("input ended, use --workflow NAME and optionally --agent AGENT")
		}
		choice := strings.ToLower(strings.TrimSpace(input.Text()))
		if choice == "" && fallback != "" {
			return fallback, nil
		}
		if i, err := strconv.Atoi(choice); err == nil && i > 0 && i <= len(options) {
			return options[i-1], nil
		}
		if slices.Contains(options, choice) {
			return choice, nil
		}
		fmt.Fprintln(out, "Unknown choice. Please try again.")
	}
}

func skillFiles(source fs.FS, skill string) (output, error) {
	folder, err := fs.Sub(source, "skills/"+skill)
	if err != nil {
		return nil, err
	}
	files := output{}
	err = fs.WalkDir(folder, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		files[path], err = fs.ReadFile(folder, path)
		return err
	})
	if err != nil {
		return nil, err
	}
	if len(files["SKILL.md"]) == 0 {
		return nil, fmt.Errorf("missing SKILL.md for %s", skill)
	}
	return files, nil
}

func exportSkills(stdout io.Writer, source fs.FS, workflow, dir string, list bool) error {
	if list == (dir != "") {
		return fmt.Errorf("export requires either --list or --out NEW_DIRECTORY")
	}
	names := []string{"ldl-consume", "ldl-extract", "ldl-publish"}
	if workflow != "" {
		name, err := skillName(workflow)
		if err != nil {
			return err
		}
		names = []string{name}
	}
	files := output{}
	for _, name := range names {
		skill, err := skillFiles(source, name)
		if err != nil {
			return err
		}
		for path, data := range skill {
			files[name+"/"+path] = data
		}
	}
	if !list {
		return writeNew(dir, files)
	}
	for _, path := range slices.Sorted(maps.Keys(files)) {
		if _, err := fmt.Fprintln(stdout, path); err != nil {
			return err
		}
	}
	return nil
}

// Never follow an agent folder or skills link out of the current project.
func directoryExists(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.IsDir() || info.Mode()&fs.ModeSymlink != 0 {
		return false, fmt.Errorf("expected a project directory at %s, refusing files and links", path)
	}
	return true, nil
}

func destinations(agent string) ([]string, error) {
	if agent != "" && !slices.Contains(agents, agent) {
		return nil, fmt.Errorf("choose an agent from %s", strings.Join(agents, ", "))
	}
	var folders []string
	for _, candidate := range agents {
		if agent != "" && candidate != agent {
			continue
		}
		if agent == "" {
			exists, err := directoryExists("." + candidate)
			if err != nil {
				return nil, err
			}
			if !exists {
				continue
			}
		}
		if candidate == "codex" {
			candidate = "agents"
		}
		root := "." + candidate
		if !slices.Contains(folders, root) {
			folders = append(folders, root)
		}
	}
	return folders, nil
}

func installSkills(stdin io.Reader, stdout io.Writer, source fs.FS, workflow, agent string) error {
	input := bufio.NewScanner(stdin)
	interactive := workflow == ""
	folders, err := destinations(agent)
	if err != nil {
		return err
	}
	if interactive {
		workflow, err = prompt(input, stdout, "Which workflow do you want to use?", workflows, "")
		if err != nil {
			return err
		}
	}
	skill, err := skillName(workflow)
	if err != nil {
		return err
	}
	if len(folders) == 0 {
		agent = "agents"
		if interactive {
			agent, err = prompt(input, stdout, "No agent folder found. Press Enter for .agents/skills or choose an agent.", agents, agent)
			if err != nil {
				return err
			}
		}
		folders, err = destinations(agent)
		if err != nil {
			return err
		}
	}
	files, err := skillFiles(source, skill)
	if err != nil {
		return err
	}
	for _, root := range folders {
		for _, path := range []string{root, filepath.Join(root, "skills"), filepath.Join(root, "skills", skill)} {
			if _, err := directoryExists(path); err != nil {
				return err
			}
		}
	}
	var conflicts bool
	for _, root := range folders {
		parent := filepath.Join(root, "skills")
		dir := filepath.Join(parent, skill)
		if err := os.MkdirAll(parent, 0755); err != nil {
			return err
		}
		if err := writeNew(dir, files); err != nil {
			if !errors.Is(err, fs.ErrExist) {
				return err
			}
			if !sameSkill(dir, files) {
				fmt.Fprintln(stdout, "Preserved local skill", dir)
				conflicts = true
				continue
			}
			fmt.Fprintln(stdout, "Already installed", dir)
			continue
		}
		fmt.Fprintln(stdout, "Installed", dir)
	}
	if conflicts {
		return fmt.Errorf("review differences with ldl export --workflow %s --out NEW_DIRECTORY", workflow)
	}
	fmt.Fprintf(stdout, "Ask your project agent to use %s for the %s workflow.\n", skill, workflow)
	return nil
}

func sameSkill(dir string, files output) bool {
	count := 0
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		expected, ok := files[path]
		if !ok || !entry.Type().IsRegular() {
			return fs.ErrInvalid
		}
		data, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil || !bytes.Equal(expected, data) {
			return fs.ErrInvalid
		}
		count++
		return nil
	})
	return err == nil && count == len(files)
}
