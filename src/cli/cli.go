package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const usage = `Logic Definition Library · project skills and local function drafts
  ldl version
  ldl init [--workflow NAME] [--agent AGENT]
  ldl install [--workflow NAME] [--agent AGENT]
  ldl export (--list | --out NEW_DIRECTORY) [--workflow NAME]
  ldl validate|plan [--manifest ldl.json]
  ldl resolve|translate [--manifest ldl.json] [--out generated]
  ldl check|verify --locked --offline [--manifest ldl.json] [--out generated]

Run init in the project root. Use install to add another workflow.
Workflows: publish, extract, migrate, consume. Omit --workflow for a prompt.
Agents: agents, codex, claude, github, cursor, gemini. Default: detect all
project folders, falling back to .agents/skills. Existing edits are preserved.
export lists or unpacks skills for manual installation.
resolve writes a lock and selected documents.
translate writes those plus a brief and Gherkin to a fresh directory.
check and verify compare a complete translation without changing any files.
`

type output map[string][]byte

func encode(v any) []byte {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	} // All values come from validated JSON or fixed internal structs.
	return append(data, '\n')
}

func (g graph) files(translate bool) output {
	var selected []library
	var brief, features strings.Builder
	fmt.Fprintf(&brief, "# Implementation brief for %s\n\nExpose only the requested roots. Run every selected case.\n", g.Target)
	fmt.Fprintf(&features, "Feature: %s\n", g.Target)
	for _, n := range g.Nodes {
		l := n.doc
		selected = append(selected, l)
		if !translate {
			continue
		}
		fmt.Fprintf(&brief, "\n## %s\n\n    %s\n\n", n.Key, l.Operation)
		if len(n.Needs) > 0 {
			fmt.Fprintf(&brief, "Requires %s.\n\n", strings.Join(n.Needs, ", "))
		}
		var ids []string
		for id := range l.Rules {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			fmt.Fprintf(&brief, "- %s. %s\n", id, l.Rules[id])
		}
		for i, c := range l.Cases {
			args, _ := json.Marshal(c.Args)
			kind, value := "result", c.Result
			if c.Error != nil {
				kind, value = "error", c.Error
			}
			v, _ := json.Marshal(value)
			fmt.Fprintf(&features, "\n  @%s\n  Scenario: %s\n    When I call \"%s\" with JSON %s\n    Then the %s equals JSON %s\n", c.Rule, n.Cases[i], n.Key, args, kind, v)
		}
	}
	files := output{"ldl.lock.json": encode(g), "resolved.json": encode(selected)}
	if translate {
		files["implementation.md"] = []byte(brief.String())
		files["cases.feature"] = []byte(features.String())
	}
	return files
}

func writeNew(dir string, files output) error {
	if err := os.Mkdir(dir, 0755); err != nil {
		return fmt.Errorf("choose a new directory: %w", err)
	}
	for name, data := range files {
		if !filepath.IsLocal(name) {
			return fmt.Errorf("invalid output path %q", name)
		}
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			return err
		}
	}
	return nil
}

func verify(dir string, files output) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		expected, ok := files[e.Name()]
		if !ok || !e.Type().IsRegular() {
			return fmt.Errorf("unexpected output %s", e.Name())
		}
		actual, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		if !bytes.Equal(actual, expected) {
			return fmt.Errorf("changed output %s", e.Name())
		}
	}
	if len(entries) != len(files) {
		return fmt.Errorf("missing generated output in %s", dir)
	}
	return nil
}

// Run executes an offline command. No publisher code or agent is invoked.
func Run(args []string, stdout io.Writer, source fs.FS, version string) error {
	return runCLI(args, os.Stdin, stdout, source, version)
}

func runCLI(args []string, stdin io.Reader, stdout io.Writer, source fs.FS, version string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		_, err := io.WriteString(stdout, usage)
		return err
	}
	cmd := args[0]
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var manifest, out, workflow, agent string
	var list bool
	switch cmd {
	case "init", "install":
		flags.StringVar(&workflow, "workflow", "", "project workflow")
		flags.StringVar(&agent, "agent", "", "project agent")
	case "export":
		flags.StringVar(&workflow, "workflow", "", "project workflow")
		flags.BoolVar(&list, "list", false, "list embedded files")
		flags.StringVar(&out, "out", "", "new directory for embedded files")
	case "version", "--version":
		if len(args) != 1 {
			return fmt.Errorf("version takes no arguments")
		}
		_, err := fmt.Fprintln(stdout, version)
		return err
	case "plan", "validate", "resolve", "translate", "check", "verify":
		flags.StringVar(&manifest, "manifest", "ldl.json", "local manifest")
		if cmd != "plan" && cmd != "validate" {
			flags.StringVar(&out, "out", "generated", "translation directory")
		}
		if cmd == "check" || cmd == "verify" {
			flags.Bool("locked", true, "always use the existing lock")
			flags.Bool("offline", true, "always offline")
		}
	default:
		return fmt.Errorf("unknown command %q, see ldl help", cmd)
	}
	if err := flags.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			_, err = io.WriteString(stdout, usage)
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if cmd == "export" {
		return exportSkills(stdout, source, workflow, out, list)
	}
	if cmd == "init" || cmd == "install" {
		return installSkills(stdin, stdout, source, workflow, agent)
	}
	g, err := resolve(manifest)
	if err != nil {
		return err
	}
	switch cmd {
	case "plan":
		_, err = stdout.Write(encode(g))
		return err
	case "resolve", "translate":
		return writeNew(out, g.files(cmd == "translate"))
	case "verify", "check":
		for _, f := range []string{"offline", "locked"} {
			if flags.Lookup(f).Value.String() != "true" {
				return fmt.Errorf("--%s cannot be disabled", f)
			}
		}
		if err := verify(out, g.files(true)); err != nil {
			return err
		}
	}
	total := 0
	for _, n := range g.Nodes {
		total += len(n.Cases)
	}
	_, err = fmt.Fprintf(stdout, "%s OK: %s, %d operations, %d cases\n", cmd, g.Target, len(g.Nodes), total)
	return err
}
