package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Each kind exposes specific property names on both transports. Repeated
// flags are arrays. Complex values are assembled by named child operations.
type recordSpec struct {
	collection                     string
	text, lists, numbers, booleans string
}

var records = map[string]recordSpec{
	"relationship": {collection: "relationships", text: "from relation to"},
	"feature":      {text: "title description path", lists: "tags background"},
	"scenario":     {collection: "scenarios", text: "title description status ticket approval source reason retiredOn replacement", lists: "tags steps"},
	"operation":    {text: "operation", lists: "calls"},
	"domain":       {text: "description"},
	"module":       {collection: "definitions", text: "description", lists: "requires"},
	"type":         {collection: "definitions", text: "base unit description", numbers: "min max"},
	"event":        {collection: "definitions", text: "payload correlateBy delivery deduplicateBy", numbers: "version"},
	"resource":     {collection: "definitions", text: "type phase description", numbers: "revision"},
	"process":      {collection: "definitions", text: "operation description", lists: "calls requires consumes emits actions"},
	"function":     {collection: "definitions", text: "operation description", lists: "calls requires consumes emits actions"},
	"workflow":     {collection: "definitions", text: "initial description", lists: "terminal snapshot requires"},
	"step":         {collection: "steps", text: "from to action text target creates", lists: "calls emits checks"},
	"access":       {collection: "access", text: "resource operation schema table view procedure action scope", lists: "columns inputs outputs effects"},
	"dependency":   {collection: "dependencies", text: "libraryId version"},
	"library":      {collection: "libraries", text: "version"},
	"source":       {collection: "sources", text: "version path sha256"},
	"binding":      {collection: "bindings", lists: "denyEffects", numbers: "revision"},
	"case":         {collection: "cases", text: "scenario actor after instanceId"},
	"requirement":  {collection: "rules"},
	"target":       {collection: "targets", lists: "roots requires"},
	"interface":    {collection: "interfaces", text: "from to request operation authorization"},
	"surface":      {collection: "surfaces", text: "target entry purpose", lists: "states actors"},
	"action":       {collection: "actions", text: "state intent journey"},
	"journey":      {collection: "journeys", text: "surface case actor goal outcome state trigger given expect"},
	"constraint":   {collection: "behavioralConstraints", text: "kind subject condition whitespace"},
	"validation":   {collection: "validations", text: "constraint when failureError failureRetain", lists: "actions failureEffects", booleans: "failureStop"},
	"evidence":     {collection: "evidence", text: "source assertion disposition case step reason", lists: "checks"},
}

func optionName(key string) string {
	var b strings.Builder
	for _, r := range key {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('-')
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (s recordSpec) isList(key string) bool   { return slices.Contains(strings.Fields(s.lists), key) }
func (s recordSpec) isNumber(key string) bool { return slices.Contains(strings.Fields(s.numbers), key) }
func (s recordSpec) isBool(key string) bool   { return slices.Contains(strings.Fields(s.booleans), key) }

func (opt editOptions) nestedFlags(f *flag.FlagSet) {
	s, ok := records[opt.kind]
	if !ok {
		return
	}
	for _, key := range strings.Fields(s.text + " " + s.lists + " " + s.numbers + " " + s.booleans) {
		option := optionName(key)
		if f.Lookup(option) != nil {
			continue
		}
		f.Func(option, "set "+key, func(raw string) error {
			prior, set := opt.properties[key]
			if set && (!s.isList(key) || prior == nil) {
				return fmt.Errorf("duplicate or conflicting property %s", key)
			}
			var v any = raw
			switch {
			case s.isList(key):
				list, _ := prior.([]any)
				v = append(list, raw)
			case s.isNumber(key):
				if _, err := strconv.ParseInt(raw, 10, 64); err != nil || !json.Valid([]byte(raw)) {
					return fmt.Errorf("expected integer for %s", key)
				}
				v = json.Number(raw)
			case s.isBool(key):
				if raw != "true" && raw != "false" {
					return fmt.Errorf("expected true or false for %s", key)
				}
				v = raw == "true"
			}
			opt.properties[key] = v
			return nil
		})
		if opt.action == "update" {
			f.BoolFunc("clear-"+option, "remove "+key, func(v string) error {
				if _, set := opt.properties[key]; set || v != "true" {
					return fmt.Errorf("conflicting clear for %s", key)
				}
				if key == "calls" {
					opt.properties[key] = []any{}
				} else {
					opt.properties[key] = nil
				}
				return nil
			})
		}
	}
}

func nestedProperty(kind, key string) (parent, child string) {
	switch key {
	case "purpose", "actors":
		if kind == "surface" {
			return "uxIntent", key
		}
	case "failureStop", "failureError", "failureRetain", "failureEffects":
		if kind == "validation" {
			return "failure", strings.ToLower(key[7:8]) + key[8:]
		}
	case "libraryId":
		if kind == "dependency" {
			return "", "id"
		}
	}
	return "", key
}
