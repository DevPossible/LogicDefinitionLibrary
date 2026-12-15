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
  ldl version [--check]
  ldl licenses
  ldl update --check
  ldl update --skills [--workflow NAME] [--agent AGENT] [--apply]
  ldl init [--workflow NAME] [--agent AGENT]
  ldl install [--workflow NAME] [--agent AGENT]
  ldl export (--list | --out NEW_DIRECTORY) [--workflow NAME]
  ldl read FILE
  ldl markdown (FILE ... | --workspace FILE) [--out NEW.md]
  ldl links (--folder DIR [--recursive] | --workspace FILE | --file FILE ...)
  ldl create FILE.ldl --id ID --title TITLE [--tags TAG] [--background STEP] [--path PATH]
             [--workspace FILE] [--dry-run] [--if-sha256 HASH]
  ldl LibraryImport LIBRARY_DIRECTORY [--targetdir PROJECT_DIRECTORY]
  ldl project feed add NAME (PATH | git+URL [--ref REF] [--subpath PATH]) [--user] [--apply]
  ldl project feed list | remove NAME [--user] [--apply]
  ldl project reference add FEED [--select PATH ...] [--all | --browse] [--ref REF] [--apply]
  ldl project reference add LOCATION --feed NAME [--select PATH ...] [--all | --browse] [--apply]
  ldl project reference list | remove ID [--apply] | outdated [--fail-on LEVEL]
  ldl project reference update [ID [--to X.Y.Z | --ref REF]] [--apply] | verify
  ldl release index FOLDER [--id OWNER/NAME --version X.Y.Z] [--apply]
  ldl release check FOLDER [--previous LOCATION [--ref REF]]
  ldl release publish FOLDER --to FOLDER [--apply]
  ldl gherkin FILE [--strict [--scenario ID] [--executor-tag TAG]] [--out NEW.feature]
  ldl gherkin --strict --workspace FILE --out DIR [--scenario ID] [--executor-tag TAG]
              [--revision LABEL] [--check | --prune]
  ldl bundle FILE FILE ... --out NEW.bundle.ldl [--root DIRECTORY]
  ldl unbundle FILE --out NEW_DIRECTORY
  ldl merge FILE FILE ... --id OWNER/NAME --version X.Y.Z --out NEW.ldl [--domain NAME]
  ldl list FILE [--kind KIND] [--offset N] [--limit N]
  ldl search FILE TEXT [--kind KIND]
  ldl get|references|impact FILE KIND ID
  ldl references|impact --workspace FILE QUALIFIED-ID  (impact also accepts --incoming)
  Replace FILE with --file FILE ... | --folder DIR [--recursive] | --workspace FILE
  ldl add|update|remove FILE KIND ID [--owner ID_OR_KEY] [property flags] [--dry-run] [--if-sha256 HASH]
  ldl rename FILE KIND ID NEW_ID [--owner ID_OR_KEY] [--dry-run] [--if-sha256 HASH]
  ldl apply FILE --from CHANGES.ldl|- [--dry-run] [--if-sha256 HASH] [--json | --human]
  ldl reissue-keys FILE [--apply --if-sha256 HASH]
  ldl recover [ID [--apply]]
  ldl rename-workspace FILE KIND ID NEW-ID (--workspace FILE | --folder DIR [--recursive] | --file FILE ...) [--apply --if-sha256 HASH [--repin]]
  ldl mcp (--file FILE ... | --folder DIR [--recursive] | --workspace FILE) [--read-only] [--background | --stdio]
  ldl validate|plan [--manifest project.ldl]
  ldl plan|validate|resolve|translate|check|verify --bundle FILE [--manifest NAME]
  ldl validate|plan --governance FILE [--exceptions FILE]
  ldl plan|validate|resolve|translate --adoption FILE [--exceptions FILE]
  ldl explain TARGET --adoption FILE [--exceptions FILE]
  ldl verify|check --adoption FILE --out DIR --observations FILE [--exceptions FILE]
  ldl explain OWNER/NAME[@VERSION[#OPERATION]] [--manifest project.ldl]
  ldl explain SET --governance FILE [--scope LABEL]
  ldl resolve|translate [--manifest project.ldl] [--out generated]
  ldl check|verify --locked --offline [--manifest project.ldl] [--out generated]

Run init in the project root. Use install to add another workflow.
Workflows: publish, extract, migrate, consume. Omit --workflow for a prompt.
Agents: agents, codex, claude, github, cursor, gemini. Default: detect all
project folders, falling back to .agents/skills. Existing edits are preserved.
export lists or unpacks skills for manual installation.
update --skills previews offline upgrades. --apply keeps a backup and skips edits.
Only version --check and update --check contact GitHub for the latest release.
explain shows the source pin and paths from selected roots to a dependency.
explain --governance prints the selected policies and recommendations as JSON.
read checks a TON document against its profile and prints JSON for adapters.
gherkin exports Given/When/Then requirements and keeps prose as comments.
Use --strict for approved scenarios in a requirements profile. Repeat --scenario
for public IDs. With --out, strict export prints a JSON coverage report.
For requirements use --given, --when, --then or free-form --text.
mcp serves local HTTP in the foreground. --background prints details and exits.
Use --stdio for an agent-managed process with details on stderr.
project commands manage feeds and pinned references in project.ldl. They
preview by default. Only reference add, outdated, update and verify read feeds.
release index, check and publish prepare a release folder for a feed.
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
			tag := strings.TrimPrefix(c.Rule+c.Source, "#")
			fmt.Fprintf(&features, "\n  @%s\n  Scenario: %s\n    When I call \"%s\" with JSON %s\n    Then the %s equals JSON %s\n", tag, n.Cases[i], n.Key, args, kind, v)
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

// Run contacts GitHub only on an explicit version check.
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
	var manifest, out, workflow, agent, query string
	var bundlePath string
	var adoption, observed string
	var governanceFile, scope, exceptions string
	var list, check, skills, apply bool
	params := args[1:]
	switch cmd {
	case "create":
		return createCommand(stdout, params)
	case "licenses":
		if len(params) != 0 {
			return fmt.Errorf("usage: ldl licenses")
		}
		_, err := io.WriteString(stdout, tonLicense+"\n"+terminalLicense)
		return err
	case "LibraryImport", "library-import", "libraryimport":
		return libraryImport(stdin, stdout, params)
	case "project":
		return projectCommand(stdin, stdout, params)
	case "release":
		return releaseCommand(stdout, params)
	case "read":
		return readDocument(stdout, params)
	case "markdown":
		return markdownCommand(stdout, params)
	case "gherkin":
		return gherkinCommand(stdout, params)
	case "recover":
		root, err := recoveryRoot()
		if err != nil {
			return err
		}
		return recoverCommand(stdout, root, params)
	case "rename-workspace":
		return renameWorkspaceCommand(stdout, params)
	case "bundle", "unbundle":
		return bundleCommand(stdout, cmd, params)
	case "merge":
		return mergeCommand(stdout, params)
	case "list", "get", "search", "references", "impact", "links":
		return queryCommand(stdout, cmd, params)
	case "mcp":
		return serveMCP(stdin, stdout, params, version)
	case "apply":
		return batchCommand(stdin, stdout, params)
	case "add", "remove", "rename", "reissue-keys":
		return editCommand(stdout, cmd, params)
	case "update":
		if len(params) > 0 && !strings.HasPrefix(params[0], "-") {
			return editCommand(stdout, cmd, params)
		}
		flags.BoolVar(&check, "check", false, "check the latest release")
		flags.BoolVar(&skills, "skills", false, "compare installed project skills")
		flags.BoolVar(&apply, "apply", false, "apply safe skill upgrades")
		flags.StringVar(&workflow, "workflow", "", "project workflow")
		flags.StringVar(&agent, "agent", "", "project agent")
	case "explain":
		flags.StringVar(&adoption, "adoption", "", "pinned domain selection")
		flags.StringVar(&exceptions, "exceptions", "", "reviewed consumer exceptions")
		flags.StringVar(&manifest, "manifest", "", "local manifest")
		flags.StringVar(&governanceFile, "governance", "", "local governance library")
		flags.StringVar(&scope, "scope", "", "filter by applicability label")
		if len(params) > 0 && !strings.HasPrefix(params[0], "-") {
			query, params = params[0], params[1:]
		}
	case "init", "install":
		flags.StringVar(&workflow, "workflow", "", "project workflow")
		flags.StringVar(&agent, "agent", "", "project agent")
	case "export":
		flags.StringVar(&workflow, "workflow", "", "project workflow")
		flags.BoolVar(&list, "list", false, "list embedded files")
		flags.StringVar(&out, "out", "", "new directory for embedded files")
	case "version", "--version":
		flags.BoolVar(&check, "check", false, "check the latest release")
	case "plan", "validate", "resolve", "translate", "check", "verify":
		flags.StringVar(&adoption, "adoption", "", "pinned domain selection")
		flags.StringVar(&exceptions, "exceptions", "", "reviewed consumer exceptions")
		flags.StringVar(&manifest, "manifest", "", "local manifest")
		flags.StringVar(&bundlePath, "bundle", "", "resolve inside this portable bundle")
		if cmd == "plan" || cmd == "validate" {
			flags.StringVar(&governanceFile, "governance", "", "consumer governance file")
		}
		if cmd != "plan" && cmd != "validate" {
			flags.StringVar(&out, "out", "generated", "translation directory")
		}
		if cmd == "check" || cmd == "verify" {
			flags.StringVar(&observed, "observations", "", "independent case observations")
			flags.Bool("locked", true, "always use the existing lock")
			flags.Bool("offline", true, "always offline")
		}
	default:
		return fmt.Errorf("unknown command %q, see ldl help", cmd)
	}
	if err := flags.Parse(params); err != nil {
		if err == flag.ErrHelp {
			_, err = io.WriteString(stdout, usage)
		}
		return err
	}
	if cmd == "explain" && query == "" && flags.NArg() == 1 {
		query = flags.Arg(0)
	} else if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	selected := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { selected[f.Name] = true })
	if selected["adoption"] {
		if adoption == "" || selected["manifest"] || selected["bundle"] || selected["governance"] || selected["scope"] || selected["exceptions"] && exceptions == "" {
			return fmt.Errorf("use --adoption FILE with its own pinned inputs")
		}
		for _, key := range []string{"offline", "locked"} {
			if selected[key] && flags.Lookup(key).Value.String() != "true" {
				return fmt.Errorf("--%s cannot be disabled", key)
			}
		}
		return adoptionCommand(stdout, cmd, adoption, query, exceptions, out, observed)
	}
	if selected["observations"] || selected["exceptions"] && cmd != "plan" && cmd != "validate" {
		return fmt.Errorf("expected --adoption FILE")
	}
	if cmd == "explain" {
		if query == "" {
			return fmt.Errorf("explain requires owner/name, owner/name@version, owner/name@version#operation or a governance set")
		}
		if governanceFile != "" {
			if manifest != "" || bundlePath != "" {
				return fmt.Errorf("choose --governance or --manifest")
			}
			return explainGovernance(stdout, governanceFile, query, scope)
		}
		if scope != "" {
			return fmt.Errorf("--scope requires --governance")
		}
	}
	if cmd == "plan" || cmd == "validate" {
		if selected["governance"] || selected["exceptions"] {
			if selected["manifest"] || bundlePath != "" || governanceFile == "" || selected["exceptions"] && exceptions == "" {
				return fmt.Errorf("use --governance FILE [--exceptions FILE] without --manifest")
			}
			return planGovernance(stdout, governanceFile, exceptions, cmd == "validate")
		}
	}
	if cmd == "update" {
		if check == skills || check && (apply || agent != "" || workflow != "") {
			return fmt.Errorf("choose update --check or update --skills [--workflow NAME] [--agent AGENT] [--apply]")
		}
		if skills {
			return updateSkills(stdout, source, workflow, agent, apply, releasedSkills)
		}
	}
	if check {
		return checkRelease(stdout, version, githubClient)
	}
	if cmd == "version" || cmd == "--version" {
		_, err := fmt.Fprintln(stdout, version)
		return err
	}
	if cmd == "export" {
		return exportSkills(stdout, source, workflow, out, list)
	}
	if cmd == "init" || cmd == "install" {
		return installSkills(stdin, stdout, source, workflow, agent)
	}
	if selected["manifest"] && manifest == "" {
		return fmt.Errorf("expected a manifest path")
	}
	g, err := resolve(manifest, bundlePath)
	if err != nil {
		return err
	}
	if len(g.Roots) == 0 {
		if cmd != "validate" {
			return fmt.Errorf("add a target and roots to the manifest before %s", cmd)
		}
		_, err = fmt.Fprintf(stdout, "validate OK: %d references\n", g.References)
		return err
	}
	switch cmd {
	case "explain":
		return g.explain(stdout, query)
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
