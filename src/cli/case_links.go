package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// These are the source entries that existing domain and acceptance drafts
// can cite. A workflow case may exercise several steps without naming a rule.
type caseOwner struct {
	Operation             string
	Rules                 map[string]string
	Definitions           map[string]caseOwner
	BehavioralConstraints map[string]json.RawMessage
	Validations           []struct{ ID string }
	Steps                 []struct{ Name string }
	Cases                 []struct {
		ID, Rule, Source string
		Steps            []struct {
			Name   string
			Checks []string
		}
	}
}

func checkCaseLinks(raw []byte, profile string, keys entityKeys) error {
	if profile == "domain" {
		var lib struct {
			Domain struct {
				Name        string
				Definitions map[string]caseOwner
			}
		}
		if err := json.Unmarshal(raw, &lib); err != nil {
			return err
		}
		return (caseOwner{Definitions: lib.Domain.Definitions}).checkSources(lib.Domain.Name, keys)
	}
	var owner caseOwner
	if err := json.Unmarshal(raw, &owner); err != nil {
		return err
	}
	return owner.checkSources(owner.Operation, keys)
}

func (owner caseOwner) checkSources(path string, keys entityKeys) error {
	for _, id := range slices.Sorted(maps.Keys(owner.Definitions)) {
		if err := owner.Definitions[id].checkSources(path+"."+id, keys); err != nil {
			return err
		}
	}
	if len(owner.Cases) == 0 {
		return nil
	}
	entries := map[string]bool{}
	for id, rule := range owner.Rules {
		entries[id] = strings.TrimSpace(rule) != ""
	}
	for id := range owner.BehavioralConstraints {
		entries[id] = true
	}
	for _, v := range owner.Validations {
		entries[v.ID] = true
	}
	steps := map[string]bool{}
	for _, step := range owner.Steps {
		steps[step.Name] = true
	}
	for _, c := range owner.Cases {
		linked := false
		if c.Source != "" {
			if !keyedSource(keys, c.Source) && c.Source != "#"+path && (!strings.HasPrefix(c.Source, "#") || !entries[c.Source[1:]]) {
				return fmt.Errorf("%s case %s: unknown source %s", path, c.ID, c.Source)
			}
			linked = true
		}
		if c.Rule != "" {
			if strings.TrimSpace(owner.Rules[c.Rule]) == "" {
				return fmt.Errorf("%s case %s: unknown rule %s", path, c.ID, c.Rule)
			}
			linked = true
		}
		for _, step := range c.Steps {
			if step.Name != "" && steps[step.Name] {
				linked = true
			}
			for _, check := range step.Checks {
				if !entries[check] {
					return fmt.Errorf("%s case %s: unknown check %s", path, c.ID, check)
				}
				linked = true
			}
		}
		if !linked {
			return fmt.Errorf("%s case %s needs a source entry", path, c.ID)
		}
	}
	return nil
}
