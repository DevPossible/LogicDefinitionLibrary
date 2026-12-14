package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type domainSelection struct {
	Target     string              `json:"target"`
	Operations map[string]fields   `json:"operations"`
	Edges      map[string][]string `json:"edges"`
	Bindings   map[string]int      `json:"bindingRevisions"`
	Access     []selectedAccess    `json:"access"`
	Labels     []string            `json:"labels"`
	Resources  []string            `json:"resources"`
	Cases      map[string]fields   `json:"cases"`
}

type selectedAccess struct {
	Path            string   `json:"path"`
	Resource        string   `json:"resource"`
	Use             fields   `json:"use"`
	Effects         []string `json:"effects"`
	ProviderReads   []string `json:"providerReads,omitempty"`
	ProviderInserts []string `json:"providerInserts,omitempty"`
}

type domainDocument struct {
	ID, Version, Format string
	Domain              struct {
		Name        string
		Definitions map[string]fields
	}
}

type grant struct {
	Revision    int
	Allow       []fields
	DenyEffects []string
}

type domainBindings struct {
	Format, Target string
	Roots          []string
	Bindings       map[string]grant
}

func attribute(obj fields, parts ...string) fields {
	for _, part := range parts {
		obj, _ = obj[part].(fields)
	}
	return obj
}

func stringsOf(obj fields, key string) ([]string, error) {
	raw, ok := obj[key]
	if !ok {
		return []string{}, nil
	}
	var values []string
	if err := json.Unmarshal([]byte(literal(raw)), &values); err != nil || values == nil {
		return nil, fmt.Errorf("expected a list of strings at %s", key)
	}
	for _, s := range values {
		if s == "" {
			return nil, fmt.Errorf("empty entry at %s", key)
		}
	}
	return values, nil
}

func matchGrant(use fields, permissions []fields) (fields, error) {
	var matched fields
	for _, rule := range permissions {
		same := true
		for _, key := range []string{"schema", "table", "view", "procedure", "action", "operation", "scope"} {
			if literal(use[key]) != literal(rule[key]) {
				same = false
				break
			}
		}
		if same {
			if matched != nil {
				return nil, fmt.Errorf("ambiguous grant")
			}
			matched = rule
		}
	}
	if matched == nil {
		return nil, fmt.Errorf("missing grant")
	}
	return matched, nil
}

func authorizeAccess(use, resource fields, g grant) (selectedAccess, error) {
	var selected selectedAccess
	if resource["kind"] != "resource" || g.Revision <= 0 || literal(resource["revision"]) != fmt.Sprint(g.Revision) {
		return selected, fmt.Errorf("missing or incompatible binding")
	}
	allowed, err := matchGrant(use, g.Allow)
	if err != nil {
		return selected, err
	}
	selected.Use = use
	var provider fields
	switch resource["type"] {
	case "database":
		schema, action := stringField(use, "schema"), stringField(use, "action")
		var objectKind, objectName string
		for _, k := range []string{"table", "view", "procedure"} {
			if value := stringField(use, k); value != "" {
				if objectKind != "" {
					return selected, fmt.Errorf("ambiguous database object")
				}
				objectKind, objectName = k, value
			}
		}
		provider = attribute(resource, "schemas", schema, objectKind+"s", objectName)
		if provider == nil || use["scope"] != "currentTenant" {
			return selected, fmt.Errorf("unknown object or tenant scope")
		}
		groups := []string{"columns"}
		switch {
		case objectKind == "procedure" && action == "execute":
			groups = []string{"inputs", "outputs"}
			selected.Effects, err = stringsOf(provider, "effects")
		case objectKind != "procedure" && action == "select":
			selected.Effects = []string{"database.read"}
		case objectKind == "table" && action == "update":
			selected.Effects = []string{"database.write"}
		default:
			return selected, fmt.Errorf("unsupported database action %q", action)
		}
		for _, group := range groups {
			available := attribute(provider, group)
			wanted, e := stringsOf(use, group)
			granted, e2 := stringsOf(allowed, group)
			if e != nil || e2 != nil || len(wanted) == 0 {
				return selected, fmt.Errorf("invalid %s", group)
			}
			for _, key := range wanted {
				if available[key] == nil || !slices.Contains(granted, key) {
					return selected, fmt.Errorf("unknown or denied %s member %s", group, key)
				}
			}
			if group == "inputs" {
				for key := range available {
					if !slices.Contains(wanted, key) {
						return selected, fmt.Errorf("incomplete procedure inputs")
					}
				}
			}
		}
	case "audit":
		if use["operation"] != "append" || use["scope"] != "currentTenant" {
			return selected, fmt.Errorf("expected tenant-scoped audit append")
		}
		provider = attribute(resource, "operations", "append")
		selected.Effects, err = stringsOf(provider, "effects")
		if !slices.Equal(selected.Effects, []string{"audit.append"}) {
			return selected, fmt.Errorf("invalid audit effects")
		}
	default:
		return selected, fmt.Errorf("unsupported resource type")
	}
	if err != nil || len(selected.Effects) == 0 {
		return selected, fmt.Errorf("missing provider effects")
	}
	for _, obj := range []fields{provider, use} {
		extra, err := stringsOf(obj, "effects")
		if err != nil {
			return selected, err
		}
		for _, effect := range extra {
			if !slices.Contains(selected.Effects, effect) {
				selected.Effects = append(selected.Effects, effect)
			}
		}
	}
	for _, effect := range selected.Effects {
		if slices.Contains(g.DenyEffects, effect) {
			return selected, fmt.Errorf("denied effect %s", effect)
		}
	}
	if selected.ProviderReads, err = stringsOf(provider, "providerReads"); err != nil {
		return selected, err
	}
	selected.ProviderInserts, err = stringsOf(provider, "providerInserts")
	return selected, err
}

// Restrict selection to the reachable operations of a named module. Unsupported
// edges fail closed rather than granting access to another library.
func selectDomain(target string, doc domainDocument, bindings domainBindings) (domainSelection, error) {
	plan := domainSelection{Target: target, Operations: map[string]fields{}, Bindings: map[string]int{}, Edges: map[string][]string{}, Cases: map[string]fields{}, Access: []selectedAccess{}}
	parts := strings.Split(target, ".")
	if doc.Format != "ldl-draft/3" || len(parts) != 3 || parts[0] != doc.Domain.Name || !name.MatchString(parts[1]) || !name.MatchString(parts[2]) {
		return plan, fmt.Errorf("expected a qualified module operation")
	}
	if bindings.Format != "ldl-bindings-draft/1" || !slices.Contains(bindings.Roots, target) {
		return plan, fmt.Errorf("target outside binding roots")
	}
	module := doc.Domain.Definitions[parts[1]]
	if module["kind"] != "module" {
		return plan, fmt.Errorf("expected module %s", parts[1])
	}
	prefix := parts[0] + "." + parts[1] + "."
	labels, resources := map[string]bool{}, map[string]bool{}
	visiting := map[string]bool{}
	var visit func(string) error
	visit = func(id string) error {
		key := prefix + id
		if visiting[key] {
			return fmt.Errorf("call cycle at %s", key)
		}
		if plan.Operations[key] != nil {
			return nil
		}
		def := attribute(module, "definitions", id)
		if !name.MatchString(id) || def["kind"] != "function" && def["kind"] != "process" || !strings.HasPrefix(stringField(def, "operation"), id+"(") {
			return fmt.Errorf("unsupported operation %s", key)
		}
		visiting[key] = true
		calls, err := stringsOf(def, "calls")
		if err != nil {
			return err
		}
		plan.Edges[key] = []string{}
		for _, call := range calls {
			if err := visit(call); err != nil {
				return fmt.Errorf("%s -> %w", key, err)
			}
			plan.Edges[key] = append(plan.Edges[key], prefix+call)
		}
		for _, property := range []string{"consumes", "emits", "requires"} {
			values, err := stringsOf(def, property)
			if err != nil || len(values) > 0 {
				return fmt.Errorf("unresolved %s on %s", property, key)
			}
		}
		actions, err := stringsOf(def, "actions")
		if err != nil {
			return err
		}
		for _, a := range actions {
			labels[a] = true
		}
		uses, ok := def["access"].([]any)
		if !ok {
			return fmt.Errorf("expected explicit access at %s", key)
		}
		for _, raw := range uses {
			use, _ := raw.(fields)
			alias := stringField(use, "resource")
			actual := stringField(attribute(module, "resources"), alias)
			resource := doc.Domain.Definitions[actual]
			qualified := parts[0] + "." + actual
			binding := bindings.Bindings[qualified]
			selected, err := authorizeAccess(use, resource, binding)
			if err != nil {
				return fmt.Errorf("%s -> %s: %w", key, qualified, err)
			}
			selected.Path, selected.Resource = key, qualified
			plan.Access = append(plan.Access, selected)
			plan.Bindings[qualified] = binding.Revision
			resources[actual] = true
			if slices.Contains(selected.Effects, "database.delete") {
				resources["physicalDelete"] = true
			}
			if resource["type"] == "database" {
				labels["persistentStorage"] = true
			}
			if slices.Contains(selected.Effects, "database.write") {
				labels["userEdits"] = true
			}
		}
		tests, ok := def["cases"].([]any)
		if !ok || len(tests) == 0 {
			return fmt.Errorf("missing cases at %s", key)
		}
		for _, test := range tests {
			row, _ := test.(fields)
			id := stringField(row, "id")
			full := key + "." + id
			if !name.MatchString(id) || plan.Cases[full] != nil {
				return fmt.Errorf("invalid or duplicate case %s", full)
			}
			plan.Cases[full] = row
		}
		plan.Operations[key] = def
		delete(visiting, key)
		return nil
	}
	if err := visit(parts[2]); err != nil {
		return plan, err
	}
	plan.Labels = slices.Sorted(maps.Keys(labels))
	plan.Resources = slices.Sorted(maps.Keys(resources))
	return plan, nil
}
