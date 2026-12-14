package cli

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func (d decision) predecessors() []string {
	refs := slices.Clone(d.DependsOn)
	for _, ref := range []string{d.Supersedes, d.Amends, d.Clarifies} {
		if ref != "" {
			refs = append(refs, ref)
		}
	}
	return refs
}

// Only full supersession invalidates policy references to the older decision.
// All four kinds of edge participate in validation, including proposals.
func (g governance) decisionHistory() (map[string]string, error) {
	history := map[string][]string{}
	successors := map[string]string{}
	numbers := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(g.Decisions)) {
		d := g.Decisions[id]
		if d.Number != "" {
			if numbers[d.Number] || strings.TrimSpace(d.Number) != d.Number {
				return nil, fmt.Errorf("invalid or duplicate decision number %q", d.Number)
			}
			numbers[d.Number] = true
		}
		if d.Date != "" && !validDate(d.Date) {
			return nil, fmt.Errorf("%s: invalid decision date", id)
		}
		partial := d.Amends != "" || d.Clarifies != ""
		if d.Supersedes != "" && partial || d.Amends != "" && d.Clarifies != "" {
			return nil, fmt.Errorf("%s: choose one of supersedes, amends or clarifies", id)
		}
		if partial && strings.TrimSpace(d.Scope) == "" || !partial && d.Scope != "" {
			return nil, fmt.Errorf("%s: scope is required only for an amendment or clarification", id)
		}
		if d.Status == "accepted" && (partial || len(d.DependsOn) > 0) && (d.Date == "" || d.Number == "" || strings.TrimSpace(d.Ticket) == "") {
			return nil, fmt.Errorf("%s: accepted amendment, clarification or dependency requires number, date and ticket", id)
		}
		for _, ref := range d.predecessors() {
			prior := g.Decisions[ref]
			if prior.Status != "accepted" {
				return nil, fmt.Errorf("decision %s must reference an accepted decision, got %q", id, ref)
			}
			if d.Date != "" && prior.Date != "" && d.Date < prior.Date {
				return nil, fmt.Errorf("decision %s predates %s", id, ref)
			}
			if slices.Contains(history[id], ref) {
				return nil, fmt.Errorf("duplicate decision reference %s in %s", ref, id)
			}
			history[id] = append(history[id], ref)
		}
		if d.Status == "accepted" && d.Supersedes != "" {
			if other := successors[d.Supersedes]; other != "" {
				return nil, fmt.Errorf("decisions %s and %s both supersede %s", other, id, d.Supersedes)
			}
			successors[d.Supersedes] = id
		}
	}
	return successors, checkCycles(history)
}

func (g governance) includeDecision(out map[string]decision, id string) {
	if _, seen := out[id]; seen {
		return
	}
	d := g.Decisions[id]
	out[id] = d
	for _, target := range d.predecessors() {
		g.includeDecision(out, target)
	}
	for next, change := range g.Decisions {
		if change.Status == "accepted" && (change.Amends == id || change.Clarifies == id) {
			g.includeDecision(out, next)
		}
	}
}
