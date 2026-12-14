package cli

import (
	"fmt"
	"strings"
)

// Move simple function-local author checks into their qualified domain paths.
// Unknown schema syntax cannot be silently stripped or broadened.
func promotedChecks(s, operation string) ([]string, error) {
	var rules []string
	if s == "" {
		return rules, nil
	}
	start := strings.Index(s, "#!")
	if start < 0 {
		return nil, fmt.Errorf("unsupported text following the data")
	}
	prefix := s[:start]
	if skipTrivia(prefix, 0) != len(prefix) {
		return nil, fmt.Errorf("unsupported schema prefix")
	}
	body := strings.TrimSpace(s[start+2:])
	if !strings.HasPrefix(body, "{") || !strings.HasSuffix(body, "}") {
		return nil, fmt.Errorf("expected one author schema")
	}
	for _, line := range strings.Split(body[1:len(body)-1], "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), ","))
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if !strings.HasPrefix(line, "/cases/") && !strings.HasPrefix(line, "/rules/") {
			return nil, fmt.Errorf("reconcile schema path %s", line)
		}
		if strings.Contains(line, "#!") || strings.Contains(line, "//") || strings.Count(line, "=") != 1 {
			return nil, fmt.Errorf("unsupported schema rule %s", line)
		}
		rules = append(rules, "  /domain/definitions/"+operation+line)
	}
	return rules, nil
}

// In a promoted domain, calls to another selected library become local.
// References to a removed dependency now name that function directly.
func promoteFunctions(inputs []mergeSource, domain string, keyed bool) (fields, string, []fields, error) {
	names := map[string]string{}
	selected := map[string]string{}
	license := inputs[0].doc.data["license"]
	for _, input := range inputs {
		if input.doc.data["license"] != license {
			return nil, "", nil, fmt.Errorf("incompatible license")
		}
		op, _, _ := strings.Cut(stringField(input.doc.data, "operation"), "(")
		if prev := names[op]; prev != "" {
			return nil, "", nil, fmt.Errorf("operation %s from %s conflicts with %s", op, prev, input.identity)
		}
		names[op], selected[input.identity] = input.identity, op
	}
	var keys entityKeys
	if keyed {
		keys = entityKeys{"DM1": "domain/" + domain}
	}
	defs := fields{}
	var dependencies = []any{}
	var origins []fields
	var rules []string
	edges := map[string][]string{}
	for _, input := range inputs {
		op := selected[input.identity]
		local := map[string]string{}
		external := map[string]bool{}
		for _, dep := range input.doc.deps {
			if !name.MatchString(dep.As) || local[dep.As] != "" || external[dep.As] {
				return nil, "", nil, fmt.Errorf("duplicate or invalid alias %q", dep.As)
			}
			ref := dep.ID + "@" + dep.Version
			if target := selected[ref]; target != "" {
				local[dep.As] = target
				continue
			}
			external[dep.As] = true
			var err error
			dependencies, err = mergeRows(dependencies, []any{fields{"as": dep.As, "id": dep.ID, "version": dep.Version}}, "dependencies")
			if err != nil {
				return nil, "", nil, err
			}
		}
		data, info, err := input.remap(keys, func(address string) string {
			kind, id, _ := strings.Cut(address, "/")
			switch kind {
			case "operation":
				return "function/" + domain + "." + op
			case "dependency":
				if target := local[id]; target != "" {
					return "function/" + domain + "." + target
				}
				return address
			default:
				return kind + "/" + domain + "." + op + "." + id
			}
		})
		if err != nil {
			return nil, "", nil, err
		}
		origins = append(origins, info)
		calls := data["calls"].([]any)
		used := map[string]bool{}
		for i, call := range calls {
			alias, method, ok := strings.Cut(call.(string), ".")
			if !ok || used[alias] || !name.MatchString(method) {
				return nil, "", nil, fmt.Errorf("invalid call %s", call)
			}
			used[alias] = true
			if target := local[alias]; target != "" {
				if target != method {
					return nil, "", nil, fmt.Errorf("missing pinned operation %s", method)
				}
				calls[i] = target
				edges[op] = append(edges[op], target)
			} else if !external[alias] {
				return nil, "", nil, fmt.Errorf("unknown alias %s", alias)
			}
		}
		if len(used) != len(input.doc.deps) {
			return nil, "", nil, fmt.Errorf("unused dependency of %s", op)
		}
		for _, row := range data["cases"].([]any) {
			test := row.(fields)
			if strings.HasPrefix(stringField(test, "rule"), "#") {
				test["source"] = test["rule"]
				delete(test, "rule")
			}
		}
		def := fields{"kind": "function"}
		for _, k := range []string{"operation", "rules", "cases", "calls", "access", "requires"} {
			def[k] = data[k]
		}
		defs[op] = def
		checks, err := promotedChecks(input.schema, op)
		if err != nil {
			return nil, "", nil, err
		}
		rules = append(rules, checks...)
	}
	if err := checkCycles(edges); err != nil {
		return nil, "", nil, err
	}
	result := fields{"format": "ldl-draft/3", "license": license, "dependencies": dependencies, "domain": fields{"name": domain, "definitions": defs}}
	if keyed {
		result["entityKeys"] = keys
	}
	schema := ""
	if len(rules) > 0 {
		schema = "#! {\n" + strings.Join(rules, ",\n") + "\n}"
	}
	return result, schema, origins, nil
}
