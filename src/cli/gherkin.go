package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
)

// Recognition is deliberately separate from validation. Unknown lines leave
// the whole requirement as data, including any embedded Gherkin directives.
func scenarioSteps(rule string) []string {
	var steps []string
	sequence := [...]string{"Given", "When", "Then"}
	next := 0
	for _, line := range strings.Split(rule, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		keyword, rest, ok := strings.Cut(line, " ")
		if !ok || strings.TrimSpace(rest) == "" || strings.ContainsAny(line, "\r\x00\u0085\u2028\u2029") {
			return nil
		}
		if next < len(sequence) && keyword == sequence[next] {
			next++
		} else if next == 0 || (keyword != "And" && keyword != "But") {
			return nil
		}
		steps = append(steps, line)
	}
	if next != len(sequence) {
		return nil
	}
	return steps
}

func requirementWording(p fields) (string, error) {
	if text, ok := p[""].(string); ok {
		if len(p) != 1 {
			return "", fmt.Errorf("choose --text or individual step flags")
		}
		return text, nil
	}
	var steps []string
	for _, field := range []string{"Given", "When", "Then"} {
		keyword := field
		list, _ := p[strings.ToLower(field)].([]string)
		for _, text := range list {
			steps = append(steps, keyword+" "+text)
			keyword = "And"
		}
	}
	return strings.Join(steps, "\n"), nil
}

func gherkinCommand(out io.Writer, args []string) error {
	flags := flag.NewFlagSet("gherkin", flag.ContinueOnError)
	dest := flags.String("out", "", "new feature file")
	strict := flags.Bool("strict", false, "export approved scenarios from a requirements document")
	var group featureWorkspaceOptions
	flags.StringVar(&group.manifest, "workspace", "", "requirements workspace manifest")
	flags.StringVar(&group.revision, "revision", "", "source revision label for a workspace")
	flags.BoolVar(&group.check, "check", false, "compare workspace outputs offline without writes")
	flags.BoolVar(&group.prune, "prune", false, "remove unchanged obsolete workspace outputs")
	var selected, executors []string
	flags.Func("scenario", "repeat for each requested public ID", func(id string) error {
		selected = append(selected, id)
		return nil
	})
	flags.Func("executor-tag", "require exactly one of these feature tags", func(tag string) error {
		executors = append(executors, tag)
		return nil
	})
	files, err := parseInputs(flags, args)
	if err != nil {
		return err
	}
	if group.manifest != "" || group.check || group.prune || group.revision != "" {
		if group.manifest == "" || !*strict || len(files) != 0 || *dest == "" || group.check && group.prune {
			return fmt.Errorf("usage: ldl gherkin --strict --workspace FILE --out DIR [--check | --prune] [--revision LABEL]")
		}
		return group.run(out, *dest, selected, executors)
	}
	if len(files) != 1 {
		return fmt.Errorf("usage: ldl gherkin FILE [--strict [--scenario ID] [--executor-tag TAG]] [--out NEW.feature]")
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		return err
	}
	raw, err := readTON(data)
	if err != nil {
		return err
	}
	var root fields
	if err := json.Unmarshal(raw, &root); err != nil {
		return err
	}
	if *strict {
		if root["format"] != requirementsFormat {
			return fmt.Errorf("--strict requires %s", requirementsFormat)
		}
		return exportRequirements(out, root, digest(data), selected, executors, *dest)
	}
	if root["format"] == requirementsFormat || len(selected)+len(executors) > 0 {
		return fmt.Errorf("use --strict for requirements scenario export")
	}
	switch root["format"] {
	case "ldl-draft/1", "ldl-draft/3", "ldl-acceptance-draft/1":
	default:
		return fmt.Errorf("expected a function, domain or acceptance document")
	}
	keys := map[string]string{}
	registry, _ := root["entityKeys"].(fields)
	for key, address := range registry {
		if name, ok := address.(string); ok {
			keys[name] = key
		}
	}
	var feature strings.Builder
	fmt.Fprintf(&feature, "Feature: %s\n", qualifiedID(root))
	c := catalog{visit: func(kind, id string, value any, _, _ int) {
		if kind != "requirement" {
			return
		}
		text, _ := value.(string)
		steps := scenarioSteps(text)
		if steps == nil || strings.ContainsAny(id, "\r\n\x00\u0085\u2028\u2029") {
			fmt.Fprintf(&feature, "\n  # Requirement %s: %s\n", literal(id), literal(text))
			return
		}
		fmt.Fprintf(&feature, "\n  @rule.%s", url.PathEscape(id))
		if key := keys["requirement/"+id]; key != "" {
			fmt.Fprintf(&feature, " @%s", key)
		}
		fmt.Fprintf(&feature, "\n  Scenario: %s\n", id)
		for _, step := range steps {
			fmt.Fprintf(&feature, "    %s\n", step)
		}
	}}
	if err := c.walk(string(data), root, "", 0); err != nil {
		return err
	}
	if *dest != "" {
		return createOutput(*dest, []byte(feature.String()))
	}
	_, err = io.WriteString(out, feature.String())
	return err
}
