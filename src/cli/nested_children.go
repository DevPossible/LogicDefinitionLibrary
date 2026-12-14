package cli

import (
	"fmt"
	"slices"
	"strings"
)

func (d *draft) patchChildren(body string, p ownerRecord, id string, opt editOptions) (string, error) {
	field := p.collection(opt.kind)
	array := arrayKinds[field] != ""
	children, ok := p.data[field]
	text := "{}"
	if array {
		text = "[]"
	}
	if ok {
		var err error
		text, err = fieldValue(body, field)
		if err != nil {
			return "", err
		}
	} else if array {
		children = []any{}
	} else {
		children = fields{}
	}
	rows, _ := children.([]any)
	members, _ := children.(fields)
	var obj tonObject
	var err error
	if array {
		obj, err = rowLayout(text, field, p.data, rows)
	} else {
		obj, err = locateObject(text)
	}
	if err != nil {
		return "", err
	}
	at := obj.index(id)
	if opt.action == "add" && at >= 0 {
		return "", fmt.Errorf("duplicate ID %q", id)
	}
	var old any
	previous := ""
	if opt.action != "add" {
		if at < 0 {
			return "", fmt.Errorf("unknown ID %q", id)
		}
		part := obj.fields[at]
		previous = text[part.value:part.end]
		if array {
			old = rows[at]
		} else {
			old = members[id]
		}
	}
	if opt.kind == "scenario" {
		prior, _ := old.(fields)
		if err := opt.reviewScenario(prior); err != nil {
			return "", err
		}
	}
	before, err := d.selector(opt.kind, opt.before)
	if err != nil {
		return "", err
	}
	after, err := d.selector(opt.kind, opt.after)
	if err != nil {
		return "", err
	}
	if p.id != "" {
		before = strings.TrimPrefix(before, p.id+".")
		after = strings.TrimPrefix(after, p.id+".")
	}
	nextID := id
	value := old
	updated := previous
	switch opt.action {
	case "rename":
		nextID = opt.newID
		if obj.index(nextID) >= 0 {
			return "", fmt.Errorf("duplicate ID %q", nextID)
		}
		if !array {
			part := obj.fields[at]
			end := part.start + len(id)
			if text[part.start] == '"' || text[part.start] == 39 {
				end = quotedEnd(text, part.start)
			}
			updated = literal(nextID)
			text = text[:part.start] + updated + text[end:]
			delete(members, id)
			members[nextID] = old
		} else {
			key := p.rowKey(opt.kind)
			updated, err = spliceField(previous, key, literal(nextID), "", "")
			old.(fields)[key] = nextID
		}
	case "add", "update":
		if opt.kind == "requirement" || opt.kind == "case" {
			if opt.kind == "case" && opt.action == "add" && p.kind == "ldl-acceptance-draft/1" {
				opt.properties["steps"] = []any{}
			}
			updated, value, err = opt.updatedValue(previous, old)
		} else {
			obj, _ := old.(fields)
			if opt.action == "add" {
				obj = newRecord(opt.kind)
				if array {
					obj[p.rowKey(opt.kind)] = id
				}
				if opt.kind == "step" && p.kind == "case" {
					obj = fields{"id": id}
				}
				previous = literal(obj)
			}
			if obj == nil {
				return "", fmt.Errorf("expected object for %s", id)
			}
			updated, err = applyProperties(previous, obj, opt.kind, opt.properties)
			if err == nil && opt.kind == "access" && rowID(field, p.data, obj) != id {
				updated, err = applyProperties(updated, obj, opt.kind, fields{"id": id})
			}
			value = obj
		}
	case "remove":
		updated = ""
	}
	if err != nil {
		return "", err
	}
	if opt.action != "rename" || array {
		text, err = obj.splice(text, id, updated, before, after)
		if err != nil {
			return "", err
		}
		if array {
			switch opt.action {
			case "add":
				pos := len(rows)
				if before != "" {
					pos = obj.index(before)
				}
				if after != "" {
					pos = obj.index(after) + 1
				}
				rows = slices.Insert(rows, pos, value)
			case "remove":
				rows = slices.Delete(rows, at, at+1)
			default:
				rows[at] = value
			}
			children = rows
		} else if opt.action == "remove" {
			delete(members, id)
		} else {
			members[id] = value
		}
	}
	p.data[field] = children
	return spliceField(body, field, text, "", "")
}
