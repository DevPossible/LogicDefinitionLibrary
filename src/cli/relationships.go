package cli

import (
	"fmt"
	"strconv"
	"strings"
)

func documentIdentity(root fields) string {
	if root["format"] == requirementsFormat {
		feature, _ := root["feature"].(fields)
		return stringField(feature, "id")
	}
	return qualifiedID(root)
}

var relationshipKinds = map[string][2]string{
	"constrains":  {"doctrine", "requirement"},
	"establishes": {"decision", "policy"},
	"governs":     {"policy", "scenario"},
	"verifiedBy":  {"scenario", "case"},
	"hasEvidence": {"case", "evidence"},
}

func validateRelationships(root fields) error {
	local := documentIdentity(root)
	targets := map[string]bool{}
	rules, _ := root["rules"].(fields)
	for id := range rules {
		targets["requirement/"+id] = true
	}
	for _, key := range []string{"cases", "scenarios", "evidence", "relationships"} {
		rows, _ := root[key].([]any)
		for _, row := range rows {
			obj, _ := row.(fields)
			id := stringField(obj, "id")
			address := arrayKinds[key] + "/" + id
			if !name.MatchString(id) || targets[address] {
				return fmt.Errorf("invalid or duplicate %s", address)
			}
			targets[address] = true
			if key == "evidence" {
				if err := checkProperties(obj, "id source assertion"); err != nil {
					return err
				}
				if strings.TrimSpace(stringField(obj, "source")) == "" || strings.TrimSpace(stringField(obj, "assertion")) == "" {
					return fmt.Errorf("%s requires source and assertion", address)
				}
			}
		}
	}
	rows, _ := root["relationships"].([]any)
	seen := map[[3]string]bool{}
	for _, row := range rows {
		edge := row.(fields)
		if err := checkProperties(edge, "id from relation to"); err != nil {
			return err
		}
		rel := stringField(edge, "relation")
		kinds, ok := relationshipKinds[rel]
		if !ok {
			return fmt.Errorf("unsupported relationship %q", rel)
		}
		pair := [3]string{stringField(edge, "from"), stringField(edge, "to"), rel}
		if seen[pair] {
			return fmt.Errorf("duplicate relationship %s", edge["id"])
		}
		seen[pair] = true
		for i, kind := range kinds {
			doc, address, _ := strings.Cut(pair[i], "#")
			owner, version, versioned := strings.Cut(doc, "@")
			actual, id, _ := strings.Cut(address, "/")
			if !(name.MatchString(doc) || versioned && identity.MatchString(owner) && semver.MatchString(version)) || actual != kind || id == "" {
				return fmt.Errorf("%s: expected qualified %s, got %q", edge["id"], kind, pair[i])
			}
			for _, part := range strings.Split(id, ".") {
				if !name.MatchString(part) {
					return fmt.Errorf("invalid endpoint %q", pair[i])
				}
			}
			if doc == local && !targets[address] {
				return fmt.Errorf("missing local endpoint %s", pair[i])
			}
		}
	}
	return nil
}

// Only typed endpoints are patched. Wording, tickets and local keys retain
// their original spelling even if they mention the old public ID.
func patchEndpoints(root fields, doc, kind, old, next string, patch func(string, ...string) error) error {
	rows, _ := root["relationships"].([]any)
	prefix := doc + "#" + kind + "/"
	for i, row := range rows {
		edge := row.(fields)
		for _, field := range []string{"from", "to"} {
			if edge[field] == prefix+old {
				if err := patch(prefix+next, "relationships", strconv.Itoa(i), field); err != nil {
					return err
				}
				edge[field] = prefix + next
			}
		}
	}
	return nil
}
