package cli

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// A qualified owner selects exactly one collection in a document. Keep
// ranges relative to the original while composing the replacement.
type ownerRecord struct {
	kind, id   string
	data       fields
	start, end int
}

func permits(parent, kind string) bool {
	switch parent {
	case "ldl-draft/1":
		return kind == "dependency"
	case "ldl-consumer-draft/1":
		return kind == "source"
	case "ldl-bindings-draft/1":
		return kind == "binding"
	case "ldl-application-draft/1":
		return slices.Contains([]string{"library", "target", "interface", "surface", "journey"}, kind)
	case "ldl-acceptance-draft/1":
		return slices.Contains([]string{"case", "requirement", "constraint", "validation", "evidence"}, kind)
	case requirementsFormat:
		return slices.Contains([]string{"feature", "scenario", "requirement", "case", "relationship", "evidence"}, kind)
	case "ldl-draft/3":
		return kind == "dependency" || kind == "domain"
	case "domain", "module":
		return records[kind].collection == "definitions"
	case "function", "process", "workflow":
		return kind == "requirement" || kind == "case" || kind == "access" || kind == "step" && parent == "workflow"
	case "binding", "step":
		return kind == "access"
	case "case":
		return kind == "step"
	case "surface":
		return kind == "action"
	}
	return false
}

func (d *draft) findOwner(opt editOptions) (ownerRecord, string, error) {
	root := ownerRecord{stringField(d.data, "format"), "", d.data, 0, len(d.text)}
	id, owner := opt.id, opt.owner
	if opt.action != "add" {
		var err error
		id, err = d.selector(opt.kind, id)
		if err != nil {
			return ownerRecord{}, "", err
		}
	}
	if owner != "" {
		var err error
		owner, err = d.selector("", owner)
		if err != nil {
			return ownerRecord{}, "", err
		}
	}
	if owner == "" && permits(root.kind, opt.kind) {
		return root, id, nil
	}
	var candidates []ownerRecord
	c := catalog{visit: func(kind, qualified string, value any, start, end int) {
		if !permits(kind, opt.kind) {
			return
		}
		if owner != "" && owner != qualified {
			return
		}
		obj, _ := value.(fields)
		if obj == nil {
			return
		}
		local := strings.TrimPrefix(id, qualified+".")
		if strings.Contains(local, ".") && opt.kind != "access" {
			return
		}
		if opt.action == "add" {
			if owner == "" && local == id && kind != "domain" {
				return
			}
		} else if d.keys.keyFor(opt.kind, qualified+"."+local) == "" {
			return
		}
		candidates = append(candidates, ownerRecord{kind, qualified, obj, start, end})
	}}
	if err := c.walk(d.text, d.data, "", 0); err != nil {
		return ownerRecord{}, "", err
	}
	if len(candidates) != 1 {
		return ownerRecord{}, "", fmt.Errorf("expected one compatible --owner for %s %q, found %d", opt.kind, id, len(candidates))
	}
	p := candidates[0]
	return p, strings.TrimPrefix(id, p.id+"."), nil
}

func (p ownerRecord) qualify(id string) string {
	if p.id == "" {
		return id
	}
	return p.id + "." + id
}

func (p ownerRecord) collection(kind string) string {
	if p.kind == "binding" && kind == "access" {
		return "allow"
	}
	return records[kind].collection
}

func (p ownerRecord) rowKey(kind string) string {
	if kind == "dependency" {
		return "as"
	}
	if kind == "step" && p.kind == "workflow" {
		return "name"
	}
	return "id"
}

func validEntryID(kind, id string) bool {
	if kind == "source" || kind == "library" {
		return identity.MatchString(id)
	}
	if kind == "binding" {
		for _, part := range strings.Split(id, ".") {
			if !name.MatchString(part) {
				return false
			}
		}
		return true
	}
	return name.MatchString(id)
}

func applyProperties(text string, values fields, kind string, properties fields) (string, error) {
	for _, key := range slices.Sorted(maps.Keys(properties)) {
		holder, child := nestedProperty(kind, key)
		value := properties[key]
		item, scope := text, values
		if holder != "" {
			nested, ok := values[holder].(fields)
			item = "{}"
			if ok {
				var err error
				item, err = fieldValue(text, holder)
				if err != nil {
					return "", err
				}
			} else {
				if value == nil {
					continue
				}
				nested = fields{}
				values[holder] = nested
			}
			scope = nested
		}
		if literal(scope[child]) == literal(value) && value != nil {
			continue
		}
		encoded := ""
		if value == nil {
			delete(scope, child)
		} else {
			scope[child] = value
			encoded = literal(value)
		}
		updated, err := spliceField(item, child, encoded, "", "")
		if err != nil {
			return "", err
		}
		if holder != "" {
			updated, err = spliceField(text, holder, updated, "", "")
			if err != nil {
				return "", err
			}
		}
		text = updated
	}
	return text, nil
}

func newRecord(kind string) fields {
	v := fields{}
	if records[kind].collection == "definitions" {
		v["kind"] = kind
	}
	switch kind {
	case "module":
		v["definitions"], v["resources"], v["requires"] = fields{}, fields{}, []any{}
	case "function", "process":
		v["calls"], v["access"], v["rules"], v["cases"] = []any{}, []any{}, fields{}, []any{}
	case "workflow":
		v["steps"], v["rules"], v["cases"] = []any{}, fields{}, []any{}
	case "step":
		v["calls"], v["access"] = []any{}, []any{}
	case "binding":
		v["allow"], v["denyEffects"] = []any{}, []any{}
	case "target":
		v["roots"], v["requires"] = []any{}, []any{}
	}
	return v
}

// An array record is identified by its own ID, alias or workflow step
// name. Positions are only used to locate the current source span.
func rowLayout(text, collection string, owner fields, rows []any) (tonObject, error) {
	labels := make([]example, len(rows))
	for i, row := range rows {
		data, ok := row.(fields)
		if !ok {
			return tonObject{}, fmt.Errorf("expected named records in %s", collection)
		}
		labels[i].ID = rowID(collection, owner, data)
		if labels[i].ID == "" {
			return tonObject{}, fmt.Errorf("unnamed row in %s", collection)
		}
	}
	return locateCases(text, labels)
}

func (d *draft) editNested(opt editOptions, report fields) error {
	if _, ok := records[opt.kind]; !ok {
		return fmt.Errorf("unsupported %s for this profile", opt.kind)
	}
	if d.keys == nil {
		if _, err := d.reissue(); err != nil {
			return err
		}
	}
	if opt.kind == "operation" {
		return fmt.Errorf("edit the named function or process in its owner")
	}
	p, id, err := d.findOwner(opt)
	if err != nil {
		return err
	}
	full := p.qualify(id)
	key := d.keys.keyFor(opt.kind, full)
	if opt.action == "add" {
		if !validEntryID(opt.kind, id) {
			return fmt.Errorf("invalid ID %q", id)
		}
		if key != "" {
			return fmt.Errorf("duplicate ID %q", full)
		}
	} else if key == "" {
		return fmt.Errorf("unknown %s %q", opt.kind, full)
	}
	if opt.action == "rename" && (!validEntryID(opt.kind, opt.newID) || d.keys.keyFor(opt.kind, p.qualify(opt.newID)) != "") {
		return fmt.Errorf("invalid or duplicate ID %q", opt.newID)
	}
	if opt.action == "update" && len(opt.properties) == 0 {
		return fmt.Errorf("supply at least one property flag")
	}
	if opt.kind == "function" || opt.kind == "process" {
		op, set := opt.properties["operation"]
		if (opt.action == "add" || set) && !strings.HasPrefix(fmt.Sprint(op), id+"(") {
			return fmt.Errorf("expected --operation starting with %s(", id)
		}
	}
	text := d.text[p.start:p.end]
	if opt.kind == "feature" {
		if opt.action != "update" {
			return fmt.Errorf("the feature has a stable ID and cannot be removed")
		}
		rows, _ := d.data["scenarios"].([]any)
		for _, row := range rows {
			if row.(fields)["status"] == "Approved" {
				return fmt.Errorf("reopen approved scenarios before changing shared feature details")
			}
		}
		text, err = editAt(text, []string{"feature"}, func(body string) (string, error) {
			return applyProperties(body, d.data["feature"].(fields), "feature", opt.properties)
		})
	} else if opt.kind == "domain" {
		if opt.action != "update" && opt.action != "rename" {
			return fmt.Errorf("a domain library requires exactly one domain")
		}
		properties := opt.properties
		if opt.action == "rename" {
			properties = fields{"name": opt.newID}
		}
		text, err = editAt(text, []string{"domain"}, func(body string) (string, error) {
			return applyProperties(body, d.data["domain"].(fields), "domain", properties)
		})
	} else {
		if opt.kind == "action" {
			ux, ok := p.data["uxIntent"].(fields)
			if !ok {
				return fmt.Errorf("set the surface purpose before adding an action")
			}
			p.data = ux
			text, err = editAt(text, []string{"uxIntent"}, func(body string) (string, error) { return d.patchChildren(body, p, id, opt) })
		} else {
			text, err = d.patchChildren(text, p, id, opt)
		}
	}
	if err != nil {
		return err
	}
	d.text = d.text[:p.start] + text + d.text[p.end:]
	if opt.action == "rename" {
		next := p.qualify(opt.newID)
		for k, address := range d.keys {
			kind, old, _ := strings.Cut(address, "/")
			if k == key || strings.HasPrefix(old, full+".") {
				d.keys[k] = kind + "/" + next + strings.TrimPrefix(old, full)
			}
		}
		if err := d.renameNestedLinks(p, opt.kind, id, opt.newID); err != nil {
			return err
		}
		report["newId"] = next
	}
	if err := d.syncKeys(); err != nil {
		return err
	}
	if opt.action == "add" {
		key = d.keys.keyFor(opt.kind, full)
	}
	report["id"], report["kind"], report["key"] = full, opt.kind, key
	if opt.companion != nil && opt.companion.id != "" {
		companion := *opt.companion
		companion.owner = p.id
		companion.properties["source"] = "#" + key
		test := fields{}
		if err := d.editNested(companion, test); err != nil {
			return err
		}
		report["case"] = test
	}
	return nil
}

func (d *draft) syncKeys() error {
	current, err := nestedKeys(d.text, d.data)
	if err != nil {
		return err
	}
	active := map[string]bool{}
	for _, address := range current {
		if active[address] {
			return fmt.Errorf("duplicate entry %s", address)
		}
		active[address] = true
	}
	for key, address := range d.keys {
		if !active[address] {
			d.keys[key] = "-"
		}
	}
	mergeMapping(d.keys, current, nil)
	if literal(d.data["entityKeys"]) == literal(d.keys) {
		return nil
	}
	return d.saveKeys()
}

func (d *draft) updateOperation(opt editOptions, report fields) error {
	id, err := d.selector("operation", opt.id)
	if err != nil {
		return err
	}
	current, _, _ := strings.Cut(stringField(d.data, "operation"), "(")
	if opt.action != "update" || id != "root" && id != current || len(opt.properties) == 0 {
		return fmt.Errorf("expected an update to the root operation")
	}
	if op, ok := opt.properties["operation"]; ok && !strings.HasPrefix(fmt.Sprint(op), current+"(") {
		return fmt.Errorf("use rename to change the operation name")
	}
	d.text, err = applyProperties(d.text, d.data, "operation", opt.properties)
	report["kind"], report["id"], report["key"] = "operation", "root", d.keys.keyFor("operation", "root")
	return err
}
