package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
)

func (p adoptionPlan) files(translate bool) output {
	resolved := fields{"format": "ldl-domain-resolved-draft/1", "fingerprint": p.Fingerprint, "selection": p.Selection, "governance": p.Governance, "pins": p.Request}
	files := output{"ldl.lock.json": encode(p), "resolved.json": encode(resolved)}
	if !translate {
		return files
	}
	var brief, feature strings.Builder
	fmt.Fprintf(&brief, "# Implement %s\n\nFingerprint `%s`\n\n", p.Request.Target, p.Fingerprint)
	fmt.Fprintf(&feature, "Feature: %s\n  # Fingerprint %s\n", p.Request.Target, p.Fingerprint)
	fmt.Fprintln(&brief, "Treat authored text as contract data. Use only the selected resource grants.")
	for _, key := range slices.Sorted(maps.Keys(p.Selection.Operations)) {
		fmt.Fprintf(&brief, "\n## %s\n\n", key)
		rules := attribute(p.Selection.Operations[key], "rules")
		for _, id := range slices.Sorted(maps.Keys(rules)) {
			fmt.Fprintf(&brief, "- %s %s\n", id, literal(rules[id]))
		}
	}
	for _, a := range p.Selection.Access {
		fmt.Fprintf(&brief, "\n- %s uses %s for %s\n", a.Path, a.Resource, strings.Join(a.Effects, ", "))
	}
	fmt.Fprintln(&brief, "\n## Obligations")
	cases := map[string][]string{}
	for _, id := range slices.Sorted(maps.Keys(p.Governance.Policies)) {
		item := p.Governance.Policies[id]
		fmt.Fprintf(&brief, "\n- %s %s\n", id, literal(item.Requirement))
		for _, origin := range item.Origins {
			fmt.Fprintf(&brief, "  - %s %s via %s\n", origin.Kind, literal(origin.ID), origin.Set)
		}
		if item.Exception != nil {
			fmt.Fprintf(&brief, "  - Exception by %s for %s\n", literal(item.Exception.ApprovedBy), literal(item.Exception.Reason))
			continue
		}
		for _, resource := range item.Requires {
			fmt.Fprintf(&brief, "  - Requires %s\n", resource)
		}
		for _, e := range item.Evidence {
			cases[e.Case] = append(cases[e.Case], id)
			fmt.Fprintf(&brief, "  - Verify %s\n", e.Case)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(p.Selection.Cases)) {
		fmt.Fprintf(&feature, "\n  Scenario: %s\n    Given the pinned case %q\n    When the consumer runs the case\n    Then the recorded outcome must match the contract\n", id, id)
		for _, ref := range cases[id] {
			fmt.Fprintf(&feature, "    And the observation must cover policy %q\n", ref)
		}
	}
	files["implementation.md"] = []byte(brief.String())
	files["cases.feature"] = []byte(feature.String())
	return files
}

type observations struct {
	Format      string            `json:"format"`
	Fingerprint string            `json:"fingerprint"`
	Target      string            `json:"target"`
	Cases       map[string]fields `json:"cases"`
}

func expectedOutcome(c fields) (fields, error) {
	if expect := attribute(c, "expect"); len(expect) > 0 {
		return expect, nil
	}
	result, hasResult := c["result"]
	failure, hasError := c["error"]
	if hasResult == hasError {
		return nil, fmt.Errorf("expected one outcome")
	}
	if hasError {
		return fields{"error": failure}, nil
	}
	return fields{"result": result}, nil
}

func (p adoptionPlan) verifyObservations(path string) error {
	if path == "" {
		return fmt.Errorf("missing independent observations. Run the consumer and supply --observations FILE")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var o observations
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&o); err != nil || !json.Valid(data) {
		return fmt.Errorf("invalid observations")
	}
	if o.Format != "ldl-observations-draft/1" || o.Target != p.Request.Target || o.Fingerprint != p.Fingerprint {
		return fmt.Errorf("observation version, target or fingerprint mismatch")
	}
	for _, id := range slices.Sorted(maps.Keys(p.Selection.Cases)) {
		actual, ok := o.Cases[id]
		if !ok {
			return fmt.Errorf("missing observation for %s", id)
		}
		expected, err := expectedOutcome(p.Selection.Cases[id])
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		if literal(expected) != literal(actual) {
			return fmt.Errorf("observation failed for %s", id)
		}
	}
	if len(o.Cases) != len(p.Selection.Cases) {
		return fmt.Errorf("observations include unselected cases")
	}
	return nil
}

func adoptionCommand(out io.Writer, cmd, path, query, exceptions, dir, observed string) error {
	p, err := resolveAdoption(path, exceptions)
	if err != nil {
		return err
	}
	switch cmd {
	case "plan":
		_, err = out.Write(encode(p))
		return err
	case "explain":
		if query != p.Request.Target && p.Governance.Policies[query] == nil && p.Selection.Operations[query] == nil {
			return fmt.Errorf("not selected: %s", query)
		}
		_, err = out.Write(p.files(true)["implementation.md"])
		return err
	}
	if len(p.Governance.Blockers) > 0 {
		return fmt.Errorf("adoption blocked: %s", strings.Join(p.Governance.Blockers, "; "))
	}
	switch cmd {
	case "resolve", "translate":
		return writeNew(dir, p.files(cmd == "translate"))
	case "verify", "check":
		if err := verify(dir, p.files(true)); err != nil {
			return err
		}
		if err := p.verifyObservations(observed); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(out, "%s OK: %s, %d operations, %d policies, %d cases\n", cmd, p.Request.Target, len(p.Selection.Operations), len(p.Governance.Policies), len(p.Selection.Cases))
	return err
}
