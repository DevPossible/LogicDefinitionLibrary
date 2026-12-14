package cli

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type filePin struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

func (pin filePin) read(root sourceReader) ([]byte, error) {
	if !fs.ValidPath(pin.Path) || !filepath.IsLocal(pin.Path) || strings.ContainsAny(pin.Path, "\\:") {
		return nil, fmt.Errorf("unsafe pin path %q", pin.Path)
	}
	data, err := root.ReadFile(pin.Path)
	if err != nil {
		return nil, err
	}
	if digest(data) != pin.SHA256 {
		return nil, fmt.Errorf("SHA-256 mismatch for %s", pin.Path)
	}
	return data, nil
}

type adoptionRequest struct {
	SpecVersion string   `json:"specVersion"`
	Format      string   `json:"format"`
	Target      string   `json:"target"`
	Library     source   `json:"library"`
	Application *source  `json:"application,omitempty"`
	Bindings    filePin  `json:"bindings"`
	Governance  filePin  `json:"governance"`
	Reviewers   []string `json:"reviewers"`
}

type adoptionPlan struct {
	Format         string          `json:"format"`
	ManifestSHA256 string          `json:"manifestSha256"`
	Request        adoptionRequest `json:"request"`
	Selection      domainSelection `json:"selection"`
	Governance     governancePlan  `json:"governance"`
	Fingerprint    string          `json:"fingerprint"`
}

func readSourceDocument(root sourceReader, pin source, used map[string]string, format string) ([]byte, error) {
	data, err := pin.read(root, used)
	if err != nil {
		return nil, err
	}
	raw, err := readTON(data)
	if err != nil {
		return nil, err
	}
	var header struct{ ID, Version, Format string }
	if err := json.Unmarshal(raw, &header); err != nil {
		return nil, err
	}
	if header.Format != format || header.ID != pin.ID || header.Version != pin.Version {
		return nil, fmt.Errorf("unexpected profile or identity for %s", pin.Path)
	}
	return raw, nil
}

func (p *adoptionPlan) selectApplication(root sourceReader, used map[string]string) error {
	pin := p.Request.Application
	if pin == nil {
		return nil
	}
	raw, err := readSourceDocument(root, *pin, used, "ldl-application-draft/1")
	if err != nil {
		return err
	}
	var app struct {
		Libraries  []struct{ ID, Version string }
		Interfaces map[string]struct{ Operation string }
		Surfaces   []struct{ Uses string }
	}
	if err := json.Unmarshal(raw, &app); err != nil {
		return err
	}
	lib := p.Request.Library
	if !slices.ContainsFunc(app.Libraries, func(item struct{ ID, Version string }) bool { return item.ID == lib.ID && item.Version == lib.Version }) {
		return fmt.Errorf("application library pin mismatch")
	}
	for _, surface := range app.Surfaces {
		if app.Interfaces[surface.Uses].Operation == p.Request.Target {
			p.Selection.Labels = append(p.Selection.Labels, "userInterfaces")
			return nil
		}
	}
	return fmt.Errorf("no application surface reaches %s", p.Request.Target)
}

func (p *adoptionPlan) assign(r *governanceRequest) error {
	parts := strings.Split(p.Selection.Target, ".")
	if r.Target != p.Request.Target {
		return fmt.Errorf("governance target mismatch")
	}
	for _, scope := range r.Scopes {
		expected := map[string]string{"domain": parts[0], "module": parts[1], "definition": r.Target, "library": p.Request.Library.ID}
		if p.Request.Application != nil {
			expected["application"] = p.Request.Application.ID
		}
		if id, ok := expected[scope.Kind]; ok && scope.ID != id {
			return fmt.Errorf("%s scope must match %s", scope.Kind, id)
		}
	}
	for _, label := range p.Selection.Labels {
		if !slices.Contains(r.Labels, label) {
			r.Labels = append(r.Labels, label)
		}
	}
	for _, resource := range r.Resources {
		if !slices.Contains(p.Selection.Resources, resource) {
			return fmt.Errorf("resource %s lacks a selected binding", resource)
		}
	}
	r.Resources = p.Selection.Resources
	for _, e := range r.Evidence {
		if e.Status != "declared" || p.Selection.Cases[e.Case] == nil {
			return fmt.Errorf("expected a declared selected case for %s", e.Policy)
		}
	}
	return r.validate()
}

func resolveAdoption(path, exceptions string) (adoptionPlan, error) {
	var p adoptionPlan
	data, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if err := decode(data, &p.Request); err != nil {
		return p, err
	}
	r := p.Request
	if r.Format != "ldl-adoption-draft/1" {
		return p, fmt.Errorf("expected an adoption manifest")
	}
	p.Format = "ldl-adoption-lock-draft/1"
	p.ManifestSHA256 = digest(data)
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return p, err
	}
	defer root.Close()
	used := map[string]string{}
	library, err := readSourceDocument(root, r.Library, used, "ldl-draft/3")
	if err != nil {
		return p, err
	}
	var doc domainDocument
	if err = json.Unmarshal(library, &doc); err != nil {
		return p, err
	}
	binding, err := r.Bindings.read(root)
	if err != nil {
		return p, err
	}
	raw, err := readTON(binding)
	if err != nil {
		return p, err
	}
	var b domainBindings
	if err = json.Unmarshal(raw, &b); err != nil {
		return p, err
	}
	if p.Selection, err = selectDomain(r.Target, doc, b); err != nil {
		return p, err
	}
	if err = p.selectApplication(root, used); err != nil {
		return p, err
	}
	gov, err := r.Governance.read(root)
	if err != nil {
		return p, err
	}
	var request governanceRequest
	if err = decode(gov, &request); err != nil {
		return p, err
	}
	govRoot, err := root.OpenRoot(filepath.Dir(r.Governance.Path))
	if err != nil {
		return p, err
	}
	defer govRoot.Close()
	if err = p.assign(&request); err != nil {
		return p, err
	}
	libs, err := request.loadLibraries(govRoot)
	if err != nil {
		return p, err
	}
	g := governancePlan{Target: r.Target, ManifestSHA256: digest(gov), Sources: request.Sources, Sets: map[string][]string{}, Policies: map[string]*obligation{}, Guidance: map[string]*recommendation{}, Blockers: []string{}}
	if err := g.collect(request, libs); err != nil {
		return p, err
	}
	if exceptions != "" {
		if err := g.review(exceptions, p.ManifestSHA256); err != nil {
			return p, err
		}
		for _, id := range slices.Sorted(maps.Keys(g.Policies)) {
			if e := g.Policies[id].Exception; e != nil && !slices.Contains(r.Reviewers, e.ApprovedBy) {
				return p, fmt.Errorf("unauthorized reviewer for %s", id)
			}
		}
	}
	if err := g.assess(request, true); err != nil {
		return p, err
	}
	p.Governance = g
	p.Fingerprint = digest(encode(p))
	return p, nil
}
