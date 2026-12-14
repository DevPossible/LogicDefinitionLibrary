package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type governanceRequest struct {
	SpecVersion string          `json:"specVersion"`
	Format      string          `json:"format"`
	Target      string          `json:"target"`
	Sources     []source        `json:"sources"`
	Inline      json.RawMessage `json:"inline,omitempty"`
	Scopes      []assignment    `json:"scopes"`
	Labels      []string        `json:"labels"`
	Excluded    []string        `json:"excluded"`
	Resources   []string        `json:"resources"`
	Evidence    []observation   `json:"evidence"`
	local       *governance
}

type assignment struct {
	Kind string   `json:"kind"`
	ID   string   `json:"id"`
	Sets []string `json:"sets"`
}

type observation struct {
	Policy      string `json:"policy"`
	Case        string `json:"case"`
	Status      string `json:"status"`
	Result      string `json:"result,omitempty"`
	Observation string `json:"observation,omitempty"`
}

type exceptionReview struct {
	SpecVersion    string      `json:"specVersion"`
	Format         string      `json:"format"`
	ManifestSHA256 string      `json:"manifestSha256"`
	Target         string      `json:"target"`
	Exceptions     []exception `json:"exceptions"`
}

type exception struct {
	Policy     string `json:"policy"`
	Reason     string `json:"reason"`
	ApprovedBy string `json:"approvedBy"`
}

type origin struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Set  string `json:"set"`
}

type obligation struct {
	policy
	Origins   []origin      `json:"origins"`
	Evidence  []observation `json:"evidence"`
	Exception *exception    `json:"exception,omitempty"`
}

type recommendation struct {
	advice
	Origins []origin `json:"origins"`
}

type governancePlan struct {
	Target           string                     `json:"target"`
	ManifestSHA256   string                     `json:"manifestSha256"`
	ExceptionsSHA256 string                     `json:"exceptionsSha256,omitempty"`
	Sources          []source                   `json:"sources"`
	Sets             map[string][]string        `json:"guidanceSets"`
	Policies         map[string]*obligation     `json:"policies"`
	Guidance         map[string]*recommendation `json:"guidance"`
	Blockers         []string                   `json:"blockers"`
}

func (r *governanceRequest) validate() error {
	if r.Format != "ldl-governance-consumer-draft/1" || strings.TrimSpace(r.Target) == "" {
		return fmt.Errorf("expected governance consumer and target")
	}
	if len(r.Inline) > 0 {
		// Validate against the same trusted profile without resolving any files.
		r.local = &governance{}
		if _, err := projectTON(r.Inline, r.local, inlineInput); err != nil {
			return fmt.Errorf("inline: %w", err)
		}
	}
	order := []string{"organization", "application", "library", "domain", "module", "definition"}
	last := -1
	sets := 0
	for _, scope := range r.Scopes {
		position := slices.Index(order, scope.Kind)
		if position <= last || strings.TrimSpace(scope.ID) == "" {
			return fmt.Errorf("invalid or out-of-order scope %q at %q", scope.Kind, scope.ID)
		}
		last = position
		sets += len(scope.Sets)
	}
	if sets == 0 || r.Scopes[len(r.Scopes)-1].ID != r.Target {
		return fmt.Errorf("expected at least one set and a final scope matching target %s", r.Target)
	}
	if err := validateScopes(r.Target, slices.Concat(r.Labels, r.Excluded, r.Resources)); err != nil {
		return err
	}
	for _, label := range r.Labels {
		if slices.Contains(r.Excluded, label) {
			return fmt.Errorf("contradictory applicability for %s", label)
		}
	}
	for _, e := range r.Evidence {
		if strings.TrimSpace(e.Case) == "" || (e.Status == "declared" && (e.Result != "" || e.Observation != "")) ||
			(e.Status != "declared" && (e.Result == "" || strings.TrimSpace(e.Observation) == "")) {
			return fmt.Errorf("inconsistent %s evidence for %s case %q", e.Status, e.Policy, e.Case)
		}
	}
	return nil
}

func (r governanceRequest) libraries(path string) (map[string]governance, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return r.loadLibraries(root)
}

func (r governanceRequest) loadLibraries(root sourceReader) (map[string]governance, error) {
	used := map[string]string{}
	libs := map[string]governance{}
	if g := r.local; g != nil {
		used[g.ID] = "inline"
		libs[g.ID+"@"+g.Version] = *g
	}
	for _, s := range r.Sources {
		raw, err := s.read(root, used)
		if err != nil {
			return nil, err
		}
		var g governance
		if err := decode(raw, &g); err != nil {
			return nil, fmt.Errorf("%s: %w", s.Path, err)
		}
		if s.ID != g.ID || s.Version != g.Version {
			return nil, fmt.Errorf("identity mismatch for %s", s.Path)
		}
		libs[s.ID+"@"+s.Version] = g
	}
	return libs, nil
}

func (r governanceRequest) matches(labels []string) (match, unknown bool) {
	if slices.Contains(labels, "always") {
		return true, false
	}
	for _, label := range labels {
		if slices.Contains(r.Labels, label) {
			return true, false
		}
		if !slices.Contains(r.Excluded, label) {
			unknown = true
		}
	}
	return false, unknown
}

// Preserve set edges and each assignment while qualifying local member IDs.
func (p *governancePlan) collect(r governanceRequest, libs map[string]governance) error {
	seen := map[string]bool{}
	for _, scope := range r.Scopes {
		for _, ref := range scope.Sets {
			key, set, _ := strings.Cut(ref, "#")
			g, ok := libs[key]
			if !ok {
				return fmt.Errorf("%s: missing pinned governance library %s", scope.ID, key)
			}
			if _, ok := g.Sets[set]; !ok {
				return fmt.Errorf("%s: unknown set %s", scope.ID, ref)
			}
			if !seen[key] && g.Status != "Approved" {
				p.Blockers = append(p.Blockers, key+" is "+g.Status)
			}
			seen[key] = true
			selection := governanceReport{Sets: map[string][]string{}, Policies: map[string]policy{}, Guidance: map[string]advice{}, Decisions: map[string]decision{}}
			g.selectSet(&selection, set, map[string]bool{})
			for id, members := range selection.Sets {
				if _, exists := p.Sets[key+"#"+id]; exists {
					continue
				}
				for _, member := range members {
					p.Sets[key+"#"+id] = append(p.Sets[key+"#"+id], key+"#"+member)
				}
			}
			from := origin{scope.Kind, scope.ID, ref}
			for _, id := range slices.Sorted(maps.Keys(selection.Policies)) {
				rule := selection.Policies[id]
				qualified := key + "#" + id
				match, unknown := r.matches(rule.AppliesTo)
				if unknown {
					p.Blockers = append(p.Blockers, fmt.Sprintf("%s: unknown applicability for %s via %s", scope.ID, qualified, ref))
				}
				if !match {
					continue
				}
				if p.Policies[qualified] == nil {
					p.Policies[qualified] = &obligation{policy: rule, Evidence: []observation{}}
				}
				item := p.Policies[qualified]
				item.Origins = append(item.Origins, from)
			}
			for id, a := range selection.Guidance {
				if match, _ := r.matches(a.AppliesTo); !match {
					continue
				}
				qualified := key + "#" + id
				if p.Guidance[qualified] == nil {
					p.Guidance[qualified] = &recommendation{advice: a}
				}
				item := p.Guidance[qualified]
				item.Origins = append(item.Origins, from)
			}
		}
	}
	return nil
}

func (p *governancePlan) review(path, manifestHash string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var review exceptionReview
	if err := decode(data, &review); err != nil {
		return err
	}
	if review.Format != "ldl-governance-exceptions-draft/1" || review.ManifestSHA256 != manifestHash || review.Target != p.Target {
		return fmt.Errorf("exception review does not match consumer hash and target")
	}
	p.ExceptionsSHA256 = digest(data)
	for _, e := range review.Exceptions {
		item := p.Policies[e.Policy]
		if item == nil || item.Exception != nil || strings.TrimSpace(e.Reason) == "" || strings.TrimSpace(e.ApprovedBy) == "" {
			return fmt.Errorf("invalid or duplicate exception for %s", e.Policy)
		}
		item.Exception = &e
	}
	return nil
}

func (p *governancePlan) assess(r governanceRequest, pending bool) error {
	seen := map[[2]string]bool{}
	for _, e := range r.Evidence {
		item := p.Policies[e.Policy]
		key := [2]string{e.Policy, e.Case}
		if item == nil || seen[key] {
			return fmt.Errorf("unknown policy or duplicate evidence for %s case %s", e.Policy, e.Case)
		}
		seen[key] = true
		item.Evidence = append(item.Evidence, e)
	}
	ids := slices.Sorted(maps.Keys(p.Policies))
	required := map[string][]string{}
	for _, id := range ids {
		item := p.Policies[id]
		if item.Exception != nil {
			continue
		}
		if item.ReviewQuestion != "" {
			p.Blockers = append(p.Blockers, id+": unresolved review question: "+item.ReviewQuestion)
		}
		if len(item.Evidence) == 0 {
			p.Blockers = append(p.Blockers, id+": missing evidence")
		}
		for _, e := range item.Evidence {
			if pending && e.Status == "declared" {
				continue
			}
			if e.Result != "pass" {
				p.Blockers = append(p.Blockers, strings.TrimSpace(fmt.Sprintf("%s: case %s %s %s", id, e.Case, e.Status, e.Result)))
			}
		}
		for _, resource := range item.Requires {
			required[resource] = append(required[resource], id)
			if !slices.Contains(r.Resources, resource) {
				p.Blockers = append(p.Blockers, id+": missing resource "+resource)
			}
		}
	}
	for _, id := range ids {
		item := p.Policies[id]
		if item.Exception != nil {
			continue
		}
		for _, resource := range item.Forbids {
			if needs := required[resource]; len(needs) > 0 {
				conflict := fmt.Sprintf("%s forbids %s required by %s", id, resource, strings.Join(needs, ", "))
				for _, policyID := range append([]string{id}, needs...) {
					for _, o := range p.Policies[policyID].Origins {
						conflict += fmt.Sprintf(" [%s via %s %s, %s]", policyID, o.Kind, o.ID, o.Set)
					}
				}
				p.Blockers = append(p.Blockers, conflict)
			} else if slices.Contains(r.Resources, resource) {
				p.Blockers = append(p.Blockers, id+": forbidden resource "+resource)
			}
		}
	}
	return nil
}

func planGovernance(out io.Writer, path, exceptions string, validate bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var r governanceRequest
	if err := decode(data, &r); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	libs, err := r.libraries(path)
	if err != nil {
		return err
	}
	p := governancePlan{Target: r.Target, ManifestSHA256: digest(data), Sources: r.Sources,
		Sets: map[string][]string{}, Policies: map[string]*obligation{}, Guidance: map[string]*recommendation{}, Blockers: []string{}}
	if err := p.collect(r, libs); err != nil {
		return err
	}
	if exceptions != "" {
		if err := p.review(exceptions, p.ManifestSHA256); err != nil {
			return err
		}
	}
	if err := p.assess(r, false); err != nil {
		return err
	}
	if validate {
		if len(p.Blockers) > 0 {
			return fmt.Errorf("governance: %s", strings.Join(p.Blockers, "; "))
		}
		_, err = fmt.Fprintf(out, "governance declarations OK: %s (observations not independently verified)\n", r.Target)
	} else {
		_, err = out.Write(encode(p))
	}
	return err
}
