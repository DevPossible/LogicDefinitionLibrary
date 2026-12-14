package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

type workspaceManifest struct {
	SpecVersion string `json:"specVersion"`
	Format      string `json:"format"`
	workspace.Scope
}

type scopeOptions struct {
	workspace.Scope
	manifest string
	readOnly bool
}

func (o *scopeOptions) flags(f *flag.FlagSet) {
	f.Func("file", "include one file, repeat for more", func(path string) error {
		if path == "" {
			return fmt.Errorf("empty file path")
		}
		o.Files = append(o.Files, path)
		return nil
	})
	f.StringVar(&o.Folder, "folder", "", "include the folder's .ldl and legacy .ton files")
	f.BoolVar(&o.Recursive, "recursive", false, "include subfolders")
	f.StringVar(&o.manifest, "workspace", "", "workspace manifest")
	f.BoolVar(&o.readOnly, "read-only", false, "disable edits")
}

func (o scopeOptions) discover() ([]workspace.File, error) {
	return o.members()
}

func (o *scopeOptions) members() ([]workspace.File, error) {
	base := ""
	if o.manifest != "" {
		if len(o.Files) > 0 || o.Folder != "" || o.Recursive {
			return nil, fmt.Errorf("use --workspace alone")
		}
		raw, err := os.ReadFile(o.manifest)
		if err != nil {
			return nil, err
		}
		var m workspaceManifest
		if err := decode(raw, &m); err != nil {
			return nil, err
		}
		if m.Format != "ldl-workspace-draft/1" {
			return nil, fmt.Errorf("expected workspace manifest")
		}
		base = filepath.Dir(o.manifest)
		o.Scope = m.Scope
	}
	files, err := o.Scope.Discover(base)
	if o.Folder != "" && (err == nil || err == workspace.ErrEmpty) {
		if base != "" {
			o.Folder = filepath.Join(base, o.Folder)
		}
	}
	if err != nil {
		return nil, err
	}
	if o.readOnly {
		for i := range files {
			files[i].ReadOnly = true
		}
	}
	return files, nil
}

func (o scopeOptions) host() (*mcpHost, error) {
	files, err := o.members()
	if err != nil && !(err == workspace.ErrEmpty && o.Folder != "" && !o.readOnly) {
		return nil, err
	}
	h := &mcpHost{files: append([]workspace.File{}, files...)}
	if !o.readOnly && o.Folder != "" {
		o.Folder, err = filepath.Abs(o.Folder)
		if err != nil {
			return nil, err
		}
		h.creation = o.Scope
	}
	return h, nil
}
