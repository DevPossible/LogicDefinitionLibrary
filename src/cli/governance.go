package cli

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
)

type governance struct {
	SpecVersion string              `json:"specVersion"`
	Format      string              `json:"format"`
	ID          string              `json:"id"`
	Version     string              `json:"version"`
	License     string              `json:"license"`
	Status      string              `json:"status"`
	Keys        entityKeys          `json:"entityKeys,omitempty"`
	Tenets      fields              `json:"tenets"`
	Doctrines   fields              `json:"doctrines"`
	Decisions   map[string]decision `json:"decisions"`
	Policies    map[string]policy   `json:"policies"`
	Guidance    map[string]advice   `json:"guidance"`
	Sets        map[string][]string `json:"guidanceSets"`
}

type provenance struct {
	Source    string   `json:"source,omitempty"`
	Rationale string   `json:"rationale,omitempty"`
	Links     []string `json:"links,omitempty"`
}

type decision struct {
	provenance
	Title        string   `json:"title"`
	Status       string   `json:"status"`
	Context      string   `json:"context"`
	Alternatives []string `json:"alternatives"`
	Decision     string   `json:"decision"`
	Consequences string   `json:"consequences"`
	Supersedes   string   `json:"supersedes,omitempty"`
}

type policy struct {
	provenance
	Alternatives   []string `json:"alternatives,omitempty"`
	ReviewQuestion string   `json:"reviewQuestion,omitempty"`
	Requirement    string   `json:"requirement"`
	AppliesTo      []string `json:"appliesTo"`
	Requires       []string `json:"requires,omitempty"`
	Forbids        []string `json:"forbids,omitempty"`
	Decisions      []string `json:"decisions,omitempty"`
}

type advice struct {
	provenance
	Recommendation string   `json:"recommendation"`
	AppliesTo      []string `json:"appliesTo"`
}

// A set member must have one unambiguous meaning even across record kinds.
func (g governance) validate() error {
	seen := map[string]bool{}
	entities := map[string]bool{}
	groups := map[string][]string{
		"tenet": slices.Sorted(maps.Keys(g.Tenets)), "doctrine": slices.Sorted(maps.Keys(g.Doctrines)),
		"decision": slices.Sorted(maps.Keys(g.Decisions)), "policy": slices.Sorted(maps.Keys(g.Policies)),
		"guidance": slices.Sorted(maps.Keys(g.Guidance)), "set": slices.Sorted(maps.Keys(g.Sets)),
	}
	for _, kind := range slices.Sorted(maps.Keys(groups)) {
		for _, id := range groups[kind] {
			if !name.MatchString(id) {
				return fmt.Errorf("invalid ID %q", id)
			}
			key := strings.ToLower(id)
			if seen[key] {
				return fmt.Errorf("duplicate ID %q", id)
			}
			seen[key] = true
			entities[kind+"/"+id] = true
		}
	}

	if err := g.Keys.check(entities); err != nil {
		return err
	}
	if err := g.resolveLinks(); err != nil {
		return err
	}
	if err := g.validatePrinciples(g.Tenets); err != nil {
		return err
	}
	if err := g.validatePrinciples(g.Doctrines); err != nil {
		return err
	}
	history := map[string][]string{}
	successors := map[string]string{}
	for _, id := range slices.Sorted(maps.Keys(g.Decisions)) {
		d := g.Decisions[id]
		if d.Supersedes == "" {
			continue
		}
		if g.Decisions[d.Supersedes].Status != "accepted" {
			return fmt.Errorf("decision %s must supersede an accepted decision, got %q", id, d.Supersedes)
		}
		history[id] = []string{d.Supersedes}
		if d.Status == "accepted" {
			if other := successors[d.Supersedes]; other != "" {
				return fmt.Errorf("decisions %s and %s both supersede %s", other, id, d.Supersedes)
			}
			successors[d.Supersedes] = id
		}
	}
	if err := checkCycles(history); err != nil {
		return err
	}
	for _, id := range slices.Sorted(maps.Keys(g.Policies)) {
		p := g.Policies[id]
		if strings.TrimSpace(p.Requirement) == "" {
			return fmt.Errorf("/policies/%s/requirement: missing text", id)
		}
		for _, ref := range p.Decisions {
			if _, ok := g.Decisions[ref]; !ok {
				return fmt.Errorf("policy %s: unknown decision %q", id, ref)
			}
			if next := successors[ref]; next != "" {
				return fmt.Errorf("policy %s: decision %s superseded by %s", id, ref, next)
			}
		}
		for _, resource := range slices.Concat(p.Requires, p.Forbids) {
			if !name.MatchString(resource) {
				return fmt.Errorf("policy %s: invalid resource %q", id, resource)
			}
		}
		if err := validateScopes(id, p.AppliesTo); err != nil {
			return err
		}
	}
	for _, id := range slices.Sorted(maps.Keys(g.Guidance)) {
		if strings.TrimSpace(g.Guidance[id].Recommendation) == "" {
			return fmt.Errorf("/guidance/%s/recommendation: missing text", id)
		}
		if err := validateScopes(id, g.Guidance[id].AppliesTo); err != nil {
			return err
		}
	}
	for _, id := range slices.Sorted(maps.Keys(g.Sets)) {
		members := map[string]bool{}
		for _, ref := range g.Sets[id] {
			if members[ref] {
				return fmt.Errorf("set %s: duplicate member %q", id, ref)
			}
			members[ref] = true
			_, p := g.Policies[ref]
			_, a := g.Guidance[ref]
			_, set := g.Sets[ref]
			if !p && !a && !set {
				return fmt.Errorf("set %s: unknown member %q", id, ref)
			}
		}
	}
	return checkCycles(g.Sets)
}

func validateScopes(id string, scopes []string) error {
	for _, scope := range scopes {
		if !name.MatchString(scope) {
			return fmt.Errorf("%s: invalid scope %q", id, scope)
		}
	}
	return nil
}

// Completed nodes can be shared by multiple sets. Only a back edge is a cycle.
func checkCycles(edges map[string][]string) error {
	active, done := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(id string) error {
		if active[id] {
			return fmt.Errorf("reference cycle at %s", id)
		}
		if done[id] {
			return nil
		}
		active[id] = true
		for _, ref := range edges[id] {
			if err := visit(ref); err != nil {
				return err
			}
		}
		delete(active, id)
		done[id] = true
		return nil
	}
	for _, id := range slices.Sorted(maps.Keys(edges)) {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}

type governanceReport struct {
	ID        string              `json:"id"`
	Version   string              `json:"version"`
	Status    string              `json:"status"`
	SHA256    string              `json:"sha256"`
	Set       string              `json:"set"`
	Scope     string              `json:"scope,omitempty"`
	Sets      map[string][]string `json:"guidanceSets"`
	Policies  map[string]policy   `json:"policies"`
	Guidance  map[string]advice   `json:"guidance"`
	Decisions map[string]decision `json:"decisions"`
}

func explainGovernance(out io.Writer, path, set, scope string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var g governance
	if err := decode(data, &g); err != nil {
		return fmt.Errorf("%s: governance library: %w", path, err)
	}
	set, err = g.Keys.resolve("set", set)
	if err != nil {
		return err
	}
	if _, ok := g.Sets[set]; !ok {
		return fmt.Errorf("unknown set %q in %s", set, g.ID)
	}
	report := governanceReport{
		ID: g.ID, Version: g.Version, Status: g.Status, SHA256: digest(data),
		Set: set, Scope: scope, Sets: map[string][]string{},
		Policies: map[string]policy{}, Guidance: map[string]advice{}, Decisions: map[string]decision{},
	}
	if !g.selectSet(&report, set, map[string]bool{}) {
		return fmt.Errorf("unknown scope %q in set %s", scope, set)
	}
	_, err = out.Write(encode(report))
	return err
}

// Retain every matching edge without expanding a shared set once per path.
// Validation has already ruled out cycles and unknown references.
func (g governance) selectSet(report *governanceReport, id string, visited map[string]bool) bool {
	if visited[id] {
		return len(report.Sets[id]) > 0
	}
	visited[id] = true
	for _, ref := range g.Sets[id] {
		if p, ok := g.Policies[ref]; ok {
			if report.Scope != "" && !slices.Contains(p.AppliesTo, report.Scope) && !slices.Contains(p.AppliesTo, "always") {
				continue
			}
			report.Policies[ref] = p
			for _, key := range p.Decisions {
				report.Decisions[key] = g.Decisions[key]
			}
		} else if a, ok := g.Guidance[ref]; ok {
			if report.Scope != "" && !slices.Contains(a.AppliesTo, report.Scope) && !slices.Contains(a.AppliesTo, "always") {
				continue
			}
			report.Guidance[ref] = a
		} else if !g.selectSet(report, ref, visited) {
			continue
		}
		report.Sets[id] = append(report.Sets[id], ref)
	}
	return len(report.Sets[id]) > 0
}
