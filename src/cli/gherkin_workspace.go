package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const featureIndexName = "ldl-gherkin.json"
const featureIndexFormat = "ldl-gherkin/1"

type featureWorkspaceOptions struct {
	manifest, revision string
	check, prune       bool
}

type featureIndex struct {
	Format    string          `json:"format"`
	Revision  string          `json:"revision,omitempty"`
	Selection []string        `json:"selection"`
	Executors []string        `json:"executorTags"`
	Documents []featureReport `json:"documents"`
}

// Validate the entire namespace, including paths belonging to omitted drafts.
// Reserve directory names so a file cannot also be another file's parent.
func (idx featureIndex) ownership() (map[string]string, error) {
	owned := map[string]string{}
	files := map[string]bool{featureIndexName: true}
	dirs := map[string]bool{}
	for _, doc := range idx.Documents {
		name := doc.Path
		if !validMember(name) || !strings.HasSuffix(name, ".feature") || strings.ContainsAny(name, "\r\n\x00") {
			return nil, fmt.Errorf("unsafe feature path %q", name)
		}
		key := strings.ToLower(name)
		if files[key] || dirs[key] {
			return nil, fmt.Errorf("output path collision at %q", name)
		}
		files[key] = true
		for dir := path.Dir(key); dir != "."; dir = path.Dir(dir) {
			if files[dir] {
				return nil, fmt.Errorf("output path collision at %q", dir)
			}
			dirs[dir] = true
		}
		if doc.OutputSHA256 != "" {
			if len(doc.Generated) == 0 || len(doc.OutputSHA256) != 64 {
				return nil, fmt.Errorf("invalid output record for %s", name)
			}
			owned[name] = doc.OutputSHA256
		}
	}
	return owned, nil
}

func (o featureWorkspaceOptions) plan(selected, executors []string) (output, error) {
	manifest, err := filepath.Abs(o.manifest)
	if err != nil {
		return nil, err
	}
	files, err := (scopeOptions{manifest: manifest}).discover()
	if err != nil {
		return nil, err
	}
	selection, err := selectScenarios(selected)
	if err != nil {
		return nil, err
	}
	idx := featureIndex{Format: featureIndexFormat, Revision: o.revision, Selection: append([]string{}, selected...), Executors: append([]string{}, executors...)}
	slices.Sort(idx.Selection)
	slices.Sort(idx.Executors)
	result := output{}
	for _, file := range files {
		rel, err := filepath.Rel(filepath.Dir(manifest), file.Path)
		if err != nil {
			return nil, err
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(file.Path)
		if err != nil {
			return nil, err
		}
		raw, err := readTON(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		var root fields
		if err := json.Unmarshal(raw, &root); err != nil {
			return nil, err
		}
		if root["format"] != requirementsFormat {
			return nil, fmt.Errorf("%s: expected %s", rel, requirementsFormat)
		}
		doc := featureReport{Input: rel, SHA256: digest(data)}
		generated, err := selection.render(root, executors, &doc)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		if doc.Path == "" {
			doc.Path = strings.TrimSuffix(rel, path.Ext(rel)) + ".feature"
		}
		idx.Documents = append(idx.Documents, doc)
		if generated != nil {
			result[doc.Path] = generated
		}
	}
	if err := selection.verify(selected); err != nil {
		return nil, err
	}
	if _, err := idx.ownership(); err != nil {
		return nil, err
	}
	// Compare slash-normalized names for reproducibility across platforms.
	slices.SortFunc(idx.Documents, func(a, b featureReport) int { return strings.Compare(a.Input, b.Input) })
	result[featureIndexName] = encode(idx)
	return result, nil
}

func (o featureWorkspaceOptions) run(out io.Writer, dir string, selected, executors []string) error {
	files, err := o.plan(selected, executors)
	if err != nil {
		return err
	}
	if err := o.sync(dir, files, nil); err != nil {
		return err
	}
	_, err = out.Write(files[featureIndexName])
	return err
}
