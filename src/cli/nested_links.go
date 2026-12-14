package cli

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Follow typed properties only. A string in a rule, example result, schema
// or author comment is never a rename target.
func (d *draft) renameNestedLinks(p ownerRecord, kind, old, next string) error {
	if p.kind == requirementsFormat {
		return patchEndpoints(p.data, documentIdentity(p.data), kind, old, next, func(value string, at ...string) error {
			var err error
			d.text, err = editAt(d.text, at, func(string) (string, error) { return literal(value), nil })
			return err
		})
	}
	var path []string
	if p.id != "" {
		switch p.kind {
		case "domain", "function", "process", "workflow", "module":
			path = []string{"domain"}
			for _, id := range strings.Split(p.id, ".")[1:] {
				path = append(path, "definitions", id)
			}
		case "case", "surface", "step", "binding":
			// These parents have no sibling calls. Their external links are
			// handled by the owning document below.
		}
	}
	var err error
	if kind == "step" && p.kind == "case" {
		evidence, _ := d.data["evidence"].([]any)
		for i, v := range evidence {
			e := v.(fields)
			if e["case"] == p.id && e["step"] == old {
				d.text, err = editAt(d.text, []string{"evidence", strconv.Itoa(i), "step"}, func(string) (string, error) { return literal(next), nil })
				if err != nil {
					return err
				}
				e["step"] = next
			}
		}
		return nil
	}
	if kind == "source" || kind == "library" {
		roots, _ := d.data["roots"].([]any)
		for i, v := range roots {
			ref, _ := v.(string)
			if strings.HasPrefix(ref, old+"@") {
				replacement := next + strings.TrimPrefix(ref, old)
				d.text, err = editAt(d.text, []string{"roots", strconv.Itoa(i)}, func(string) (string, error) { return literal(replacement), nil })
				if err != nil {
					return err
				}
				roots[i] = replacement
			}
		}
		return nil
	}
	if records[kind].collection == "definitions" && (kind == "function" || kind == "process") {
		definitions := p.data["definitions"].(fields)
		def := definitions[next].(fields)
		if op := stringField(def, "operation"); strings.HasPrefix(op, old+"(") {
			operation := next + strings.TrimPrefix(op, old)
			d.text, err = editAt(d.text, append(slices.Clone(path), "definitions", next, "operation"), func(string) (string, error) { return literal(operation), nil })
			if err != nil {
				return err
			}
			def["operation"] = operation
		}
	}
	fieldsByKind := map[string][]string{
		"requirement": {"rule", "checks"}, "case": {"after", "case"},
		"constraint": {"constraint", "checks"}, "validation": {"checks"},
		"function": {"calls"}, "process": {"calls"}, "workflow": {"calls"},
		"module": {"calls"}, "dependency": {"calls", "consumes"}, "event": {"emits", "consumes"},
		"interface": {"uses", "requires"}, "journey": {"journey", "specified", "verified"},
		"surface": {"surface"}, "target": {"from", "to", "target"}, "step": {"name"},
		"resource": {"resource", "requires", "resources"}, "type": {"fields", "payload", "snapshotTypes"},
		"binding": {"resource"},
	}
	links := fieldsByKind[kind]
	if len(links) == 0 {
		return nil
	}
	replace := func(field, value string) string {
		if !slices.Contains(links, field) {
			return value
		}
		if value == old {
			return next
		}
		if (field == "calls" || field == "consumes") && strings.HasPrefix(value, old+".") {
			return next + strings.TrimPrefix(value, old)
		}
		if (field == "fields" || field == "snapshotTypes") && value == old+"?" {
			return next + "?"
		}
		return value
	}
	var walk func(any, []string, string) error
	walk = func(data any, at []string, field string) error {
		patch := func(key string, v any, set func(string)) error {
			sub := append(at, key)
			name := key
			if field == "fields" || field == "resources" || field == "snapshotTypes" {
				name = field
			}
			if _, ok := data.([]any); ok {
				name = field
			}
			if s, ok := v.(string); ok {
				changed := replace(name, s)
				if name == "source" && s == "#"+old && (kind == "requirement" || kind == "constraint" || kind == "validation") {
					changed = "#" + next
				}
				if s == changed {
					return nil
				}
				result, err := editAt(d.text, sub, func(string) (string, error) { return literal(changed), nil })
				if err != nil {
					return fmt.Errorf("rewrite %s: %w", strings.Join(sub, "/"), err)
				}
				d.text = result
				set(changed)
				return nil
			}
			if slices.Contains([]string{"entityKeys", "rules", "args", "result", "results", "expect", "initial", "row", "schemas", "replies", "payload"}, name) {
				return nil
			}
			return walk(v, sub, name)
		}
		switch v := data.(type) {
		case fields:
			for key, child := range v {
				if err := patch(key, child, func(s string) { v[key] = s }); err != nil {
					return err
				}
			}
		case []any:
			for i, child := range v {
				if err := patch(strconv.Itoa(i), child, func(s string) { v[i] = s }); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(p.data, path, "")
}
