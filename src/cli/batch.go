package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"unicode/utf8"
)

type changeSet struct {
	SpecVersion string   `json:"specVersion"`
	Format      string   `json:"format"`
	Expected    string   `json:"ifSha256,omitempty"`
	Operations  []change `json:"operations"`
}

type change struct {
	Owner      string                     `json:"owner,omitempty"`
	Action     string                     `json:"action"`
	Kind       string                     `json:"kind"`
	ID         string                     `json:"id"`
	Before     string                     `json:"before,omitempty"`
	After      string                     `json:"after,omitempty"`
	NewID      string                     `json:"newId,omitempty"`
	Properties map[string]json.RawMessage `json:"properties,omitempty"`
}

func changeOptions(c change) (editOptions, error) {
	opt := editOptions{action: c.Action, kind: c.Kind, id: c.ID, newID: c.NewID, before: c.Before, after: c.After, properties: fields{}}
	opt.owner = c.Owner
	spec, known := records[c.Kind]
	if !known && collections[c.Kind] == "" && !(c.Action == "rename" && c.Kind == "operation") || c.ID == "" {
		return opt, fmt.Errorf("expected a supported kind and ID")
	}
	if c.Before != "" && c.After != "" || c.Action != "add" && (c.Before != "" || c.After != "") {
		return opt, fmt.Errorf("only an add accepts one insertion anchor")
	}
	if (c.Action == "rename") != (c.NewID != "") {
		return opt, fmt.Errorf("newId required only for rename")
	}
	switch c.Action {
	case "rename", "remove":
		if len(c.Properties) > 0 {
			return opt, fmt.Errorf("unexpected properties for %s", c.Action)
		}
		return opt, nil
	case "add", "update":
	default:
		return opt, fmt.Errorf("unsupported action %s", c.Action)
	}
	// The typed transport shares the same property allowlist and conversion
	// rules as the CLI. Values never go through a shell.
	f := flag.NewFlagSet(c.Action, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	opt.propertyFlags(f)
	for _, name := range slices.Sorted(maps.Keys(c.Properties)) {
		raw := c.Properties[name]
		var value any
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&value); err != nil {
			return opt, err
		}
		if c.Kind == "scenario" && name == "examples" {
			if value != nil || c.Action != "update" {
				if err := validateExamples(value); err != nil {
					return opt, fmt.Errorf("examples: %w", err)
				}
			}
			opt.properties[name] = value
			continue
		}
		if c.Kind == "case" && (name == "args" || name == "result") {
			if name == "args" {
				if _, ok := value.([]any); !ok {
					return opt, fmt.Errorf("args needs an array")
				}
			} else if value == nil {
				value = json.RawMessage("null")
			}
			opt.properties[name] = value
			continue
		}
		option := optionName(name)
		switch name {
		case "appliesTo":
			option = "applies-to"
		case "sourceKey":
			option = "source-key"
		case "decisionKeys":
			option = "decision-key"
		case "members":
			option = "member"
		case "memberKeys":
			option = "member-key"
		case "alternatives":
			option = "alternative"
		}
		if f.Lookup(option) == nil || strings.HasPrefix(option, "clear-") || strings.HasPrefix(option, "result-") || strings.HasPrefix(option, "arg-") {
			return opt, fmt.Errorf("unsupported %s property %q", c.Kind, name)
		}
		if value == nil {
			if err := f.Set("clear-"+option, "true"); err != nil {
				return opt, fmt.Errorf("cannot clear %s", name)
			}
			continue
		}
		values := []any{value}
		if list, ok := value.([]any); ok {
			repeatStep := c.Kind == "requirement" && (name == "given" || name == "then")
			if len(list) == 0 || !listProperty(option) && !spec.isList(name) && !repeatStep {
				return opt, fmt.Errorf("unexpected or empty list for %s", name)
			}
			values = list
		}
		for _, item := range values {
			s, ok := item.(string)
			if spec.isNumber(name) || spec.isBool(name) {
				switch value := item.(type) {
				case json.Number:
					s, ok = value.String(), spec.isNumber(name)
				case bool:
					s, ok = fmt.Sprint(value), spec.isBool(name)
				default:
					ok = false
				}
			}
			if !ok {
				return opt, fmt.Errorf("expected text for %s", name)
			}
			if err := f.Set(option, s); err != nil {
				return opt, err
			}
		}
	}
	return opt, nil
}

func batchOptions(operations []change) (editOptions, error) {
	opt := editOptions{action: "apply"}
	if len(operations) == 0 {
		return opt, fmt.Errorf("expected at least one operation")
	}
	for i, c := range operations {
		step, err := changeOptions(c)
		if err != nil {
			return opt, fmt.Errorf("operation %d (%s %s %s): %w", i+1, c.Action, c.Kind, c.ID, err)
		}
		opt.batch = append(opt.batch, step)
	}
	return opt, nil
}

func batchCommand(in io.Reader, out io.Writer, args []string) (err error) {
	if len(args) == 0 {
		return fmt.Errorf("usage: ldl apply FILE --from CHANGES.ldl|-")
	}
	f := flag.NewFlagSet("apply", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	from := f.String("from", "", "change file or - for stdin")
	preview := f.Bool("dry-run", false, "preview without writing")
	structured := f.Bool("json", false, "return structured errors")
	human := f.Bool("human", false, "show a concise summary")
	expected := f.String("if-sha256", "", "expected source digest")
	if err = f.Parse(args[1:]); err != nil {
		return err
	}
	if *human && *structured {
		return fmt.Errorf("choose --human or --json")
	}
	var file changeSet
	defer func() {
		if err != nil && *structured {
			diagnostic := fields{"code": "invalid_change", "path": args[0], "message": err.Error()}
			var n int
			if _, e := fmt.Sscanf(err.Error(), "operation %d", &n); e == nil && n > 0 {
				diagnostic["operation"] = n
				if n <= len(file.Operations) {
					step := file.Operations[n-1]
					diagnostic["id"], diagnostic["kind"], diagnostic["action"] = step.ID, step.Kind, step.Action
				}
			}
			if strings.Contains(err.Error(), "stale source") {
				diagnostic["code"] = "stale_source"
			}
			_, _ = out.Write(encode(diagnostic))
		}
	}()
	if *from == "" || f.NArg() != 0 {
		return fmt.Errorf("expected --from CHANGES.ldl or --from -")
	}
	var data []byte
	if *from == "-" {
		data, err = io.ReadAll(in)
	} else {
		data, err = os.ReadFile(*from)
	}
	if err != nil {
		return err
	}
	if err = decode(data, &file); err != nil {
		return err
	}
	if file.Format != "ldl-changes-draft/1" {
		return fmt.Errorf("expected ldl-changes-draft/1")
	}
	opt, err := batchOptions(file.Operations)
	if err != nil {
		return err
	}
	opt.preview = *preview
	opt.expected = file.Expected
	if *expected != "" {
		if file.Expected != "" && file.Expected != *expected {
			return fmt.Errorf("conflicting source digests")
		}
		opt.expected = *expected
	}
	if !*human {
		return runEdit(out, args[0], opt)
	}
	var report bytes.Buffer
	if err = runEdit(&report, args[0], opt); err != nil {
		return err
	}
	var summary struct{ SHA256, NewSHA256 string }
	if err = json.Unmarshal(report.Bytes(), &summary); err != nil {
		return err
	}
	verb := "Applied"
	if *preview {
		verb = "Previewed"
	}
	_, err = fmt.Fprintf(out, "%s %d operations on %s\nSHA-256 %s -> %s\n", verb, len(opt.batch), args[0], summary.SHA256, summary.NewSHA256)
	return err
}

// One contiguous replacement, measured in bytes. Show bounded excerpts
// even when the first and last changes are far apart.
func sourceDiff(old, next []byte) fields {
	start := 0
	for start < len(old) && start < len(next) && old[start] == next[start] {
		start++
	}
	if start == len(old) && start == len(next) {
		return fields{"changed": false}
	}
	for start > 0 && start < len(old) && !utf8.RuneStart(old[start]) {
		start--
	}
	a, b := len(old), len(next)
	for a > start && b > start && old[a-1] == next[b-1] {
		a--
		b--
	}
	for a < len(old) && !utf8.RuneStart(old[a]) {
		a++
		b++
	}
	excerpt := func(v []byte) string {
		end := min(len(v), 4096)
		for end < len(v) && !utf8.RuneStart(v[end]) {
			end--
		}
		return string(v[:end])
	}
	return fields{"changed": true, "start": start, "end": a, "newEnd": b, "before": excerpt(old[start:a]), "after": excerpt(next[start:b]), "truncated": a-start > 4096 || b-start > 4096}
}
