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
}

func (c catalog) add(kind, id string) error {
	prefix := prefixes[kind]
	if prefix == "" || id == "" {
		return fmt.Errorf("missing name or unsupported kind %q at %s", kind, id)
	}
	c.counts[prefix]++
	c.keys[fmt.Sprintf("%s%d", prefix, c.counts[prefix])] = kind + "/" + id
	return nil
}

func nestedKeys(text string, data map[string]any) (entityKeys, error) {
	c := catalog{entityKeys{}, map[string]int{}}
	if op, ok := data["operation"].(string); ok {
		if err := c.add("operation", op); err != nil {
			return nil, err
		}
	}
	if err := c.walk(text, data, ""); err != nil {
		return nil, err
	}
	return c.keys, nil
}

var objectKinds = map[string]string{
	"rules": "requirement", "behavioralConstraints": "constraint", "targets": "target", "interfaces": "interface",
}
var arrayKinds = map[string]string{
	"cases": "case", "steps": "step", "validations": "validation", "evidence": "evidence", "surfaces": "surface",
	"journeys": "journey", "actions": "action", "libraries": "library", "dependencies": "dependency",
}

func (c catalog) walk(text string, data map[string]any, owner string) error {
	obj, err := locateObject(text)
	if err != nil {
		return err
	}
	for _, f := range obj.fields {
		key := f.key
		s := text[f.value:f.end]
		switch {
		case key == "domain" || key == "uxIntent":
			sub, ok := data[key].(map[string]any)
			if !ok {
				return fmt.Errorf("expected object %s", key)
			}
			prefix := owner
			if key == "domain" {
				id, _ := sub["name"].(string)
				if err := c.add("domain", id); err != nil {
					return err
				}
				prefix += id + "."
			}
			if err := c.walk(s, sub, prefix); err != nil {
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
					if err := c.add(kind, id); err != nil {
						return err
					}
					if err := c.walk(s[child.value:child.end], sub, id+"."); err != nil {
						return err
					}
				} else if err := c.add(objectKinds[key], id); err != nil {
					return err
				}
			}
		case arrayKinds[key] != "":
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
				id, _ := sub["id"].(string)
				if key == "dependencies" {
					id, _ = sub["as"].(string)
				}
				if id == "" && key == "steps" && data["kind"] == "workflow" {
					id, _ = sub["name"].(string)
				}
				if id == "" && key == "steps" {
					continue
				} // Invocations refer to a named step.
				if id == "" {
					return fmt.Errorf("missing id in %s", key)
				}
				if err := c.add(arrayKinds[key], owner+id); err != nil {
					return err
				}
				if key == "cases" || key == "surfaces" {
					part := parts.fields[i]
					if err := c.walk(s[part.value:part.end], sub, owner+id+"."); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func checkNestedKeys(data, raw []byte) (entityKeys, error) {
	var header struct{ EntityKeys entityKeys }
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
	_, err := keyReferences(string(raw), keys, nil)
	return keys, err
}

func keyedSource(keys entityKeys, ref string) bool {
	kind, _, found := strings.Cut(keys[strings.TrimPrefix(ref, "#")], "/")
	return strings.HasPrefix(ref, "#") && found && kind != "case"
}
