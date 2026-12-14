package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"strconv"
	"strings"
)

// Properties shared by the CLI and the typed change interface.
func listProperty(option string) bool {
	switch option {
	case "applies-to", "requires", "forbids", "decisions", "decision-key", "member", "member-key", "alternative", "links", "evidence", "depends-on":
		return true
	}
	return false
}

// Each property has a named flag. Repeat a flag for a list, preserving order.
func (opt editOptions) propertyFlags(f *flag.FlagSet) {
	opt.nestedFlags(f)
	p := opt.properties
	assign := func(key string, v any) error {
		if _, ok := p[key]; ok {
			return fmt.Errorf("duplicate or conflicting property %s", key)
		}
		p[key] = v
		return nil
	}
	single := func(option, key string) {
		f.Func(option, "text", func(v string) error { return assign(key, v) })
	}
	multi := func(option, key string) {
		f.Func(option, "repeat for multiple values", func(v string) error {
			if old, ok := p[key]; ok && old == nil {
				return fmt.Errorf("cannot clear and set %s", key)
			}
			values, _ := p[key].([]string)
			if strings.HasSuffix(option, "-key") {
				v = "#" + strings.TrimPrefix(v, "#")
			}
			p[key] = append(values, v)
			return nil
		})
	}
	clear := func(key string) {
		if opt.action != "update" {
			return
		}
		f.BoolFunc("clear-"+key, "remove the optional property", func(v string) error {
			if v != "true" {
				return fmt.Errorf("omit this flag to retain the property")
			}
			return assign(key, nil)
		})
	}
	if opt.kind == "decision" || opt.kind == "policy" || opt.kind == "guidance" {
		single("source", "source")
		single("rationale", "rationale")
		multi("links", "links")
		for _, field := range []string{"source", "rationale", "links"} {
			clear(field)
		}
	}
	switch opt.kind {
	case "policy":
		multi("alternative", "alternatives")
		clear("alternatives")
		single("review-question", "reviewQuestion")
		if opt.action == "update" {
			f.BoolFunc("clear-review-question", "clear a resolved question", func(v string) error {
				if v != "true" {
					return fmt.Errorf("omit the flag to keep the question")
				}
				return assign("reviewQuestion", nil)
			})
		}
		single("requirement", "requirement")
		multi("applies-to", "appliesTo")
		for _, key := range []string{"requires", "forbids", "decisions"} {
			multi(key, key)
			clear(key)
		}
		multi("decision-key", "decisions")
	case "guidance":
		single("recommendation", "recommendation")
		multi("applies-to", "appliesTo")
	case "set":
		multi("member", "")
		multi("member-key", "")
	case "requirement":
		single("text", "")
		multi("given", "given")
		multi("then", "then")
		f.Func("when", "action", func(v string) error { return assign("when", []string{v}) })
	case "tenet", "doctrine":
		single("text", "")
		for _, field := range []string{"statement", "rationale", "status", "reason", "replacement", "retiredOn"} {
			single(optionName(field), field)
		}
		multi("evidence", "evidence")
		multi("decisions", "decisions")
		multi("decision-key", "decisions")
		clear("evidence")
		clear("decisions")
	case "decision":
		for _, key := range []string{"title", "status", "context", "decision", "consequences", "supersedes", "amends", "clarifies", "number", "date", "ticket", "scope"} {
			single(key, key)
		}
		for _, key := range []string{"supersedes", "amends", "clarifies", "scope"} {
			clear(key)
		}
		multi("depends-on", "dependsOn")
		if opt.action == "update" {
			f.BoolFunc("clear-depends-on", "clear dependencies", func(v string) error {
				if v != "true" {
					return fmt.Errorf("omit this flag to keep dependencies")
				}
				return assign("dependsOn", nil)
			})
		}
		multi("alternative", "alternatives")
	case "case":
		if f.Lookup("case-id") == nil {
			f.Func("source-key", "source entry key, e.g. OP1 or RQ1", func(v string) error { return assign("source", "#"+strings.TrimPrefix(v, "#")) })
		}
		single("error", "error")
		for _, kind := range []string{"string", "number", "bool", "null"} {
			for _, field := range []string{"arg", "result"} {
				set := func(s string) error {
					var v any = s
					switch kind {
					case "number":
						if !json.Valid([]byte(s)) || strings.TrimSpace(s) != s || len(s) == 0 || !strings.ContainsRune("-0123456789", rune(s[0])) {
							return fmt.Errorf("expected a number")
						}
						v = json.Number(s)
					case "bool":
						b, err := strconv.ParseBool(s)
						if err != nil {
							return err
						}
						v = b
					case "null":
						if s != "true" {
							return fmt.Errorf("omit this flag to omit null")
						}
						v = json.RawMessage("null")
					}
					if field == "result" {
						return assign("result", v)
					}
					args, _ := p["args"].([]any)
					p["args"] = append(args, v)
					return nil
				}
				if kind == "null" {
					f.BoolFunc(field+"-null", "explicit null", set)
				} else {
					f.Func(field+"-"+kind, "typed "+field, set)
				}
			}
		}
	}
}
