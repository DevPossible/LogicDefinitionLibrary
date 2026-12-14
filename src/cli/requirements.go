package cli

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

const requirementsFormat = "ldl-requirements-draft/1"

// Keep the authoring surface closed. A misspelled steps field must never
// silently disappear on export.
func checkProperties(record fields, allowed string) error {
	names := strings.Fields(allowed)
	for field, value := range record {
		if !slices.Contains(names, field) {
			return fmt.Errorf("unsupported property %q", field)
		}
		if value == nil && field != "result" {
			return fmt.Errorf("null %s", field)
		}
	}
	return nil
}

func validateRequirements(raw []byte, keys entityKeys) error {
	var root fields
	if err := json.Unmarshal(raw, &root); err != nil {
		return err
	}
	if err := checkProperties(root, "specVersion format entityKeys feature rules scenarios cases evidence relationships"); err != nil {
		return err
	}
	feature, _ := root["feature"].(fields)
	id := stringField(feature, "id")
	if !name.MatchString(id) {
		return fmt.Errorf("invalid feature ID %q", id)
	}
	if err := checkProperties(feature, "id title description tags background path"); err != nil {
		return err
	}
	if path, ok := feature["path"].(string); ok && (!validMember(path) || !strings.HasSuffix(path, ".feature")) {
		return fmt.Errorf("invalid relative feature path %q", path)
	}
	scenarios, _ := root["scenarios"].([]any)
	statuses := map[string]string{}
	for _, row := range scenarios {
		scenario, _ := row.(fields)
		sid := stringField(scenario, "id")
		if !name.MatchString(sid) || sid == id || statuses[sid] != "" {
			return fmt.Errorf("invalid or duplicate scenario ID %q", sid)
		}
		status := stringField(scenario, "status")
		if err := checkProperties(scenario, "id title description tags status ticket approval source reason retiredOn replacement steps examples"); err != nil {
			return fmt.Errorf("%s: %w", sid, err)
		}
		if tables, ok := scenario["examples"]; ok {
			if err := validateExamples(tables); err != nil {
				return fmt.Errorf("%s examples: %w", sid, err)
			}
		}
		switch status {
		case "Approved":
			if strings.TrimSpace(stringField(scenario, "ticket")) == "" || strings.TrimSpace(stringField(scenario, "approval")) == "" {
				return fmt.Errorf("%s: approval and ticket required", sid)
			}
		case "Retired":
			if strings.TrimSpace(stringField(scenario, "reason")) == "" {
				return fmt.Errorf("%s: retirement reason required", sid)
			}
			if strings.EqualFold(strings.TrimSpace(stringField(scenario, "reason")), "Not recorded") && strings.TrimSpace(stringField(scenario, "source")) == "" {
				return fmt.Errorf("%s: cite the historical source when the retirement reason is not recorded", sid)
			}
			if scenario["retiredOn"] != nil && !validDate(stringField(scenario, "retiredOn")) {
				return fmt.Errorf("%s: invalid retirement date", sid)
			}
		case "Draft":
			if scenario["approval"] != nil {
				return fmt.Errorf("%s: draft cannot carry approval", sid)
			}
		default:
			return fmt.Errorf("%s: invalid status", sid)
		}
		if status != "Retired" && (scenario["replacement"] != nil || scenario["reason"] != nil || scenario["retiredOn"] != nil) {
			return fmt.Errorf("%s: only retired scenarios have a reason or replacement", sid)
		}
		statuses[sid] = status
	}
	if err := validateGherkinRecord(feature, "background", id, statuses); err != nil {
		return err
	}
	for _, row := range scenarios {
		scenario := row.(fields)
		if err := validateGherkinRecord(scenario, "steps", id, statuses); err != nil {
			return err
		}
		if next, ok := scenario["replacement"].(string); ok && (statuses[next] == "" || statuses[next] == "Retired") {
			return fmt.Errorf("%s: missing or retired replacement %q", scenario["id"], next)
		}
	}
	rules, _ := root["rules"].(fields)
	for key := range rules {
		if !name.MatchString(key) || strings.TrimSpace(stringField(rules, key)) == "" {
			return fmt.Errorf("invalid requirement %q", key)
		}
	}
	cases, _ := root["cases"].([]any)
	seen := map[string]bool{}
	for _, row := range cases {
		c, _ := row.(fields)
		cid := stringField(c, "id")
		if !name.MatchString(cid) || seen[cid] {
			return fmt.Errorf("invalid or duplicate case ID %q", cid)
		}
		seen[cid] = true
		if err := checkProperties(c, "id source args result error"); err != nil {
			return err
		}
		if !keyedSource(keys, stringField(c, "source")) {
			return fmt.Errorf("%s: expected a non-test source key", cid)
		}
		_, result := c["result"]
		if result == (c["error"] != nil) {
			return fmt.Errorf("%s: choose a result or an error", cid)
		}
	}
	return validateRelationships(root)
}

func validGherkinLine(line string) bool {
	return line != "" && strings.TrimSpace(line) == line && !strings.ContainsAny(line, "\x00\r\n\u0085\u2028\u2029")
}

func validateGherkinRecord(record fields, stepField, featureID string, statuses map[string]string) error {
	id := stringField(record, "id")
	if !validGherkinLine(stringField(record, "title")) {
		return fmt.Errorf("%s: invalid title", id)
	}
	if description, ok := record["description"].(string); ok {
		for _, line := range strings.Split(description, "\n") {
			if !validGherkinLine(line) || strings.ContainsAny(line[:1], "@#|") || strings.HasPrefix(line, "\"\"\"") || strings.HasPrefix(line, "```") {
				return fmt.Errorf("%s: invalid description line", id)
			}
			// A feature description may start with "When". The same text
			// under Scenario would become an extra executable step.
			reserved := []string{"Feature:", "Business Need:", "Ability:", "Rule:", "Background:", "Scenario:", "Example:", "Scenario Outline:", "Scenario Template:", "Examples:", "Scenarios:"}
			if stepField == "steps" {
				reserved = append(reserved, "Given ", "When ", "Then ", "And ", "But ", "* ")
			}
			for _, prefix := range reserved {
				if strings.HasPrefix(line, prefix) {
					return fmt.Errorf("%s: Gherkin syntax in description", id)
				}
			}
		}
	}
	tags, err := stringsOf(record, "tags")
	if err != nil {
		return fmt.Errorf("%s: %w", id, err)
	}
	for _, tag := range tags {
		owner, ok := strings.CutPrefix(tag, "@")
		if !ok || owner == "" || strings.IndexFunc(tag, unicode.IsSpace) >= 0 || strings.ContainsAny(owner, "@\x00") || owner != id && (owner == featureID || statuses[owner] != "") {
			return fmt.Errorf("%s: invalid or conflicting tag %q", id, tag)
		}
	}
	steps, err := stringsOf(record, stepField)
	if err != nil {
		return fmt.Errorf("%s: %w", id, err)
	}
	if record["status"] == "Approved" && len(steps) == 0 {
		return fmt.Errorf("%s: approved scenario needs steps", id)
	}
	for _, line := range steps {
		keyword, body, _ := strings.Cut(line, " ")
		if !validGherkinLine(line) || !validGherkinLine(body) || !slices.Contains([]string{"Given", "When", "Then", "And", "But"}, keyword) {
			return fmt.Errorf("%s: invalid %s line %q", id, stepField, line)
		}
	}
	return nil
}

// Approval is a separate, digest-bound update. A batch step has no review
// digest of its own and cannot approve wording just staged in that batch.
func (opt editOptions) reviewScenario(old fields) error {
	p := opt.properties
	switch opt.action {
	case "add":
		if _, set := p["status"]; !set {
			p["status"] = "Draft"
		}
		if p["status"] != "Draft" {
			return fmt.Errorf("add a Draft first")
		}
		return nil
	case "update":
	default:
		return fmt.Errorf("scenario IDs are stable; retire the scenario instead")
	}
	if old["status"] == "Retired" {
		return fmt.Errorf("retired scenarios are immutable")
	}
	switch p["status"] {
	case "Approved":
		if old["status"] != "Draft" || opt.expected == "" || p["approval"] == nil || checkProperties(p, "status approval ticket") != nil {
			return fmt.Errorf("approve a reviewed Draft in a separate update with approval and --if-sha256")
		}
	case "Retired":
		if err := checkProperties(p, "status reason retiredOn replacement source"); err != nil {
			return err
		}
	default:
		if old["status"] == "Approved" {
			if p["status"] != "Draft" || len(p) != 1 {
				return fmt.Errorf("reopen the scenario with --status Draft before editing")
			}
			p["approval"] = nil
		}
	}
	return nil
}
