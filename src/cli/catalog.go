package cli

import (
	"encoding/json"
	"fmt"
	"strings"
)

// The owner path separates equal local IDs in different definitions. Only
// named entries get keys. Anonymous fields, arguments and observations are data.
type catalog struct {
	keys   entityKeys
	counts map[string]int
	visit  func(kind, id string, value any, start, end int)
}

func (c catalog) add(kind, id string, value any, start, end int) error {
	prefix := prefixes[kind]
	if id == "" || (prefix == "" && c.visit == nil) {
		return fmt.Errorf("missing name or unsupported kind %q at %s", kind, id)
	}
	if c.visit != nil {
		c.visit(kind, id, value, start, end)
		return nil
	}
	c.counts[prefix]++
	c.keys[fmt.Sprintf("%s%d", prefix, c.counts[prefix])] = kind + "/" + id
	return nil
}

func nestedKeys(text string, data map[string]any) (entityKeys, error) {
	c := catalog{keys: entityKeys{}, counts: map[string]int{}}
	if err := c.walk(text, data, "", 0); err != nil {
		return nil, err
	}
	return c.keys, nil
}

var objectKinds = map[string]string{
	"rules": "requirement", "behavioralConstraints": "constraint", "targets": "target", "interfaces": "interface", "bindings": "binding",
	"tenets": "tenet", "doctrines": "doctrine", "policies": "policy", "decisions": "decision", "guidance": "guidance", "guidanceSets": "set",
}
var arrayKinds = map[string]string{
	"scenarios": "scenario", "relationships": "relationship",
	"cases": "case", "steps": "step", "validations": "validation", "evidence": "evidence", "surfaces": "surface",
	"journeys": "journey", "actions": "action", "libraries": "library", "dependencies": "dependency", "sources": "source", "access": "access", "allow": "access",
}

func rowID(collection string, parent, row fields) string {
	if collection == "dependencies" {
		return stringField(row, "as")
	}
	if collection == "steps" && parent["kind"] == "workflow" {
		return stringField(row, "name")
	}
	if collection == "evidence" && parent["format"] == "ldl-governance-consumer-draft/1" {
		return stringField(row, "policy") + "/" + stringField(row, "case")
	}
	if id := stringField(row, "id"); id != "" {
		return id
	}
	if collection == "access" || collection == "allow" {
		// Older grants have no explicit ID. Resource and effect identify
		// the row independently of its position, columns and scope.
		var parts []string
		for _, key := range []string{"resource", "schema", "table", "view", "procedure", "action", "operation"} {
			if value := stringField(row, key); value != "" {
				parts = append(parts, value)
			}
		}
		return strings.Join(parts, ":")
	}
	return ""
}

func (c catalog) walk(text string, data map[string]any, owner string, offset int) error {
	obj, err := locateObject(text)
	if err != nil {
		return err
	}
	for _, f := range obj.fields {
		key := f.key
		s := text[f.value:f.end]
		base := offset + f.value
		switch {
		case data["format"] == "ldl-adoption-draft/1":
			// The bindings field pins a file. Only the selected target is named.
			if key == "target" {
				if err := c.add("target", stringField(data, key), data[key], base, offset+f.end); err != nil {
					return err
				}
			}
		case key == "feature" && data["format"] == requirementsFormat:
			feature, _ := data[key].(fields)
			if err := c.add("feature", stringField(feature, "id"), feature, base, offset+f.end); err != nil {
				return err
			}
		case key == "operation" && owner == "" && offset == 0:
			id, _ := data[key].(string)
			if data["format"] == "ldl-draft/1" {
				id = "root"
			}
			if err := c.add("operation", id, data[key], base, offset+f.end); err != nil {
				return err
			}
		case key == "domain" || key == "uxIntent":
			sub, ok := data[key].(map[string]any)
			if !ok {
				return fmt.Errorf("expected object %s", key)
			}
			prefix := owner
			if key == "domain" {
				id, _ := sub["name"].(string)
				if err := c.add("domain", id, sub, base, offset+f.end); err != nil {
					return err
				}
				prefix += id + "."
			}
			if err := c.walk(s, sub, prefix, base); err != nil {
				return err
			}
		case key == "definitions" || objectKinds[key] != "":
			children, err := locateObject(s)
			if err != nil {
				return err
			}
			values, _ := data[key].(map[string]any)
			for _, child := range children.fields {
				id := owner + child.key
				if key == "definitions" {
					sub, _ := values[child.key].(map[string]any)
					kind, _ := sub["kind"].(string)
					if err := c.add(kind, id, sub, base+child.value, base+child.end); err != nil {
						return err
					}
					if err := c.walk(s[child.value:child.end], sub, id+".", base+child.value); err != nil {
						return err
					}
				} else {
					kind := objectKinds[key]
					if err := c.add(kind, id, values[child.key], base+child.value, base+child.end); err != nil {
						return err
					}
					if key == "bindings" {
						sub, _ := values[child.key].(fields)
						if err := c.walk(s[child.value:child.end], sub, id+".", base+child.value); err != nil {
							return err
						}
					}
				}
			}
		case arrayKinds[key] != "":
			if (key == "scenarios" || key == "relationships") && data["format"] != requirementsFormat {
				continue
			}
			rows, ok := data[key].([]any)
			if !ok {
				return fmt.Errorf("expected array %s", key)
			}
			// Some definitions list scalar actions. Only named records are addressable.
			if len(rows) > 0 {
				if _, ok := rows[0].(map[string]any); !ok {
					continue
				}
			}
			parts, err := locateCases(s, make([]example, len(rows)))
			if err != nil {
				return err
			}
			for i, row := range rows {
				sub, ok := row.(map[string]any)
				if !ok {
					return fmt.Errorf("expected object in %s", key)
				}
				id := rowID(key, data, sub)
				if id == "" && key == "steps" {
					continue
				} // Invocations refer to a named step.
				if id == "" {
					return fmt.Errorf("missing id in %s", key)
				}
				part := parts.fields[i]
				kind := arrayKinds[key]
				if err := c.add(kind, owner+id, sub, base+part.value, base+part.end); err != nil {
					return err
				}
				if key == "cases" || key == "surfaces" || key == "steps" && data["kind"] == "workflow" {
					if err := c.walk(s[part.value:part.end], sub, owner+id+".", base+part.value); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func checkNestedKeys(data, raw []byte) (entityKeys, error) {
	var header struct {
		Format     string
		EntityKeys entityKeys
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		return nil, err
	}
	keys := header.EntityKeys
	if keys != nil {
		var document map[string]any
		if err := json.Unmarshal(raw, &document); err != nil {
			return nil, err
		}
		all, err := nestedKeys(string(data), document)
		if err != nil {
			return nil, err
		}
		entities := map[string]bool{}
		for _, address := range all {
			if entities[address] {
				return nil, fmt.Errorf("duplicate entity %s", address)
			}
			entities[address] = true
		}
		if err := keys.check(entities); err != nil {
			return nil, err
		}
	}
	_, err := keyReferences(string(raw), keys, nil, header.Format == requirementsFormat)
	return keys, err
}

func keyedSource(keys entityKeys, ref string) bool {
	kind, _, found := strings.Cut(keys[strings.TrimPrefix(ref, "#")], "/")
	return strings.HasPrefix(ref, "#") && found && kind != "case"
}
