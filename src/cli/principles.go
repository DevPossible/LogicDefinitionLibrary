package cli

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

func validDate(value string) bool {
	_, err := time.Parse(time.DateOnly, value)
	return err == nil
}

// The map key is the public ID for both forms. Retired records keep their
// original statement, rationale and references in the same document.
func (g governance) validatePrinciples(records fields) error {
	history := map[string][]string{}
	for _, id := range slices.Sorted(maps.Keys(records)) {
		if text, ok := records[id].(string); ok {
			if strings.TrimSpace(text) == "" {
				return fmt.Errorf("%s: missing statement", id)
			}
			continue
		}
		p, ok := records[id].(fields)
		if !ok {
			return fmt.Errorf("%s: expected a statement or record", id)
		}
		if err := checkProperties(p, "statement rationale status decisions evidence retiredOn reason replacement"); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		for _, key := range []string{"statement", "rationale"} {
			if strings.TrimSpace(stringField(p, key)) == "" {
				return fmt.Errorf("%s: missing %s", id, key)
			}
		}
		switch p["status"] {
		case "Draft", "Approved":
			if p["reason"] != nil || p["retiredOn"] != nil || p["replacement"] != nil {
				return fmt.Errorf("%s: only retired records have retirement details", id)
			}
		case "Retired":
			if !validDate(stringField(p, "retiredOn")) || strings.TrimSpace(stringField(p, "reason")) == "" {
				return fmt.Errorf("%s: retirement requires retiredOn and reason", id)
			}
			if _, ok := p["replacement"]; ok {
				next := stringField(p, "replacement")
				if records[next] == nil {
					return fmt.Errorf("%s: unknown replacement %q", id, next)
				}
				history[id] = []string{next}
			}
		default:
			return fmt.Errorf("%s: expected Draft, Approved or Retired", id)
		}
		for _, field := range []string{"decisions", "evidence"} {
			refs, err := stringsOf(p, field)
			if err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
			seen := map[string]bool{}
			for _, ref := range refs {
				if field == "decisions" {
					target, err := g.Keys.resolve("decision", ref)
					if err != nil {
						return err
					}
					d, ok := g.Decisions[target]
					if !ok || p["status"] != "Draft" && d.Status != "accepted" {
						return fmt.Errorf("%s: missing or unaccepted decision %s", id, ref)
					}
					ref = target
				}
				if strings.TrimSpace(ref) == "" || seen[ref] {
					return fmt.Errorf("%s: invalid or duplicate %s", id, field)
				}
				seen[ref] = true
			}
		}
	}
	return checkCycles(history)
}

func (opt editOptions) reviewPrinciple(old any) error {
	p := opt.properties
	record, structured := old.(fields)
	if record["status"] == "Retired" {
		return fmt.Errorf("retired records are immutable")
	}
	if record["status"] == "Approved" {
		if p["status"] != "Retired" || checkProperties(p, "status retiredOn reason replacement") != nil {
			return fmt.Errorf("retire an approved record instead of editing it")
		}
	}
	if opt.action == "remove" {
		return nil
	}
	if _, short := p[""]; short {
		if structured || len(p) != 1 {
			return fmt.Errorf("use shorthand --text alone on a string or --statement on a record")
		}
		return nil
	}
	if text, ok := old.(string); ok && p["statement"] == nil {
		p["statement"] = text
	}
	return nil
}
