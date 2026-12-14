package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Key links retain their identity when the ID changes. Upgrade typed
// governance references by ID without touching ordinary prose.
func (d *draft) rename(opt editOptions, report fields) error {
	kind, next := opt.kind, opt.newID
	if kind == "operation" {
		sig := stringField(d.data, "operation")
		current, rest, ok := strings.Cut(sig, "(")
		root, err := d.selector(kind, opt.id)
		if err != nil {
			return err
		}
		if d.cases == nil || !ok || root != "root" && root != current {
			return fmt.Errorf("unknown operation %q", opt.id)
		}
		if !signature.MatchString(next+"("+rest) || next == current {
			return fmt.Errorf("invalid new operation name %q", next)
		}
		d.data["operation"] = next + "(" + rest
		report["kind"], report["id"], report["newId"], report["key"] = kind, current, next, d.keys.keyFor(kind, "root")
		return d.replace("operation", literal(d.data["operation"]))
	}
	old, err := d.selector(kind, opt.id)
	if err != nil {
		return err
	}
	key := d.keys.keyFor(kind, old)
	if key == "" {
		return fmt.Errorf("unknown %s ID %q", kind, old)
	}
	if !name.MatchString(next) {
		return fmt.Errorf("invalid ID %q", next)
	}
	if d.keys.keyFor(kind, next) != "" {
		return fmt.Errorf("duplicate ID %q", next)
	}
	if kind == "case" {
		change := editOptions{action: "update", kind: "case", id: "id:" + old, properties: fields{"id": next}}
		if err := d.edit(change, fields{}); err != nil {
			return err
		}
	} else {
		collection := collections[kind]
		rows, _ := d.data[collection].(map[string]any)
		if kind == "tenet" || kind == "doctrine" {
			if _, ok := rows[old].(fields); ok {
				return fmt.Errorf("structured %s IDs are stable", kind)
			}
		}
		if kind == "decision" && rows[old].(map[string]any)["status"] == "accepted" {
			return fmt.Errorf("supersede an accepted decision instead")
		}
		text, err := fieldValue(d.text, collection)
		if err != nil {
			return err
		}
		obj, err := locateObject(text)
		if err != nil {
			return err
		}
		i := obj.index(old)
		if i < 0 {
			return fmt.Errorf("cannot locate %q", old)
		}
		start := obj.fields[i].start
		end := start + len(old)
		spelling := next
		if text[start] == '"' || text[start] == '\'' {
			end = quotedEnd(text, start)
			spelling = text[start:start+1] + next + text[start:start+1]
		} else if next == "true" || next == "false" || next == "null" || next == "undefined" {
			spelling = literal(next)
		}
		if err := d.replace(collection, text[:start]+spelling+text[end:]); err != nil {
			return err
		}
		rows[next] = rows[old]
		delete(rows, old)
	}
	d.keys[key] = kind + "/" + next
	report["kind"], report["id"], report["newId"], report["key"] = kind, old, next, key
	if d.cases == nil {
		if err := d.renameGovernanceLinks(kind, old, next); err != nil {
			return err
		}
	}
	if err := d.saveKeys(); err != nil {
		return err
	}
	var mentions []int
	for i, line := range strings.Split(d.text, "\n") {
		if strings.Contains(line, old) {
			mentions = append(mentions, i+1)
		}
	}
	if len(mentions) > 0 {
		report["reviewLines"] = mentions
	}
	return nil
}

func (d *draft) renameGovernanceLinks(kind, old, next string) error {
	for _, target := range []string{"set", "policy", "decision", "tenet", "doctrine"} {
		if target != "set" && kind != "decision" {
			continue
		}
		entries, _ := d.data[collections[target]].(map[string]any)
		for _, id := range slices.Sorted(maps.Keys(entries)) {
			field := ""
			current := entries[id]
			if target != "set" {
				if target == "decision" {
					field = "supersedes"
				} else {
					field = "decisions"
				}
				obj, _ := entries[id].(fields)
				current = obj[field]
			}
			if current == nil {
				continue
			}
			var replacement any
			if field == "supersedes" {
				if current == old {
					replacement = next
				}
			} else {
				var refs []string
				if err := json.Unmarshal([]byte(literal(current)), &refs); err != nil {
					return err
				}
				for i, ref := range refs {
					if ref == old {
						refs[i] = next
						replacement = refs
					}
				}
			}
			if replacement != nil {
				opt := editOptions{action: "update", kind: target, id: "id:" + id, properties: fields{field: replacement}}
				if err := d.edit(opt, fields{}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
