package cli

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
)

// exportKit reads only the embedded filesystem and never runs the bundled scripts.
func exportKit(stdout io.Writer, source fs.FS, version, dir string, list bool) error {
	if list == (dir != "") {
		return fmt.Errorf("export requires either --list or --out NEW_DIRECTORY")
	}
	files := output{}
	for _, root := range []string{"README.md", "docs", "skills/ldl-extract", "src/ldl.ps1", "scripts/reviews.skill.in"} {
		err := fs.WalkDir(source, root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			files[path], err = fs.ReadFile(source, path)
			return err
		})
		if err != nil {
			return err
		}
	}
	files["ldl-helper/VERSION"] = []byte(version)
	files["ldl-helper/ldl.ps1"] = files["src/ldl.ps1"]
	delete(files, "src/ldl.ps1")
	if err := files.addReviewSkill(); err != nil {
		return err
	}
	if !list {
		return writeNew(dir, files)
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if _, err := fmt.Fprintln(stdout, name); err != nil {
			return err
		}
	}
	return nil
}

// Render the same skill template used by the PowerShell pilot from its bundled examples.
func (files output) addReviewSkill() error {
	const template = "scripts/reviews.skill.in"
	const skill = "skills/ldl-sales-reviews/"
	var library struct {
		Version string
		Domain  struct {
			Definitions map[string]struct {
				Definitions map[string]struct{ Operation string }
			}
		}
	}
	if err := json.Unmarshal(files["docs/examples/reviews.ldl.json"], &library); err != nil {
		return fmt.Errorf("embedded sales library: %w", err)
	}
	operations := library.Domain.Definitions["reviews"].Definitions
	if len(operations) == 0 || library.Version == "" {
		return fmt.Errorf("incomplete embedded sales library")
	}
	var members, hashes []string
	for _, name := range slices.Sorted(maps.Keys(operations)) {
		members = append(members, "- sales.reviews."+name+" - "+operations[name].Operation)
	}
	for _, name := range []string{"reviews.ldl.json", "checkout.ldl.json", "consumer.json", "Get-ReviewPlan.ps1", "Convert-ReviewLibrary.ps1"} {
		data, ok := files["docs/examples/"+name]
		if !ok {
			return fmt.Errorf("missing embedded file %s", name)
		}
		files[skill+"bundle/"+name] = data
		files["ldl-helper/bundle/"+name] = data
		hashes = append(hashes, fmt.Sprintf("- %s sha256:%x", name, sha256.Sum256(data)))
	}
	render := strings.NewReplacer("{version}", library.Version, "{members}", strings.Join(members, "\n"), "{hashes}", strings.Join(hashes, "\n"))
	files[skill+"SKILL.md"] = []byte(render.Replace(string(files[template])))
	delete(files, template)
	return nil
}
