// Package workspace defines host-selected file scopes and queryable LDL snapshots.
package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Scope paths are relative to base. A manifest is never allowed to expand
// beyond its directory. Absolute host paths are accepted for command flags.
type Scope struct {
	Files     []string `json:"files,omitempty"`
	Folder    string   `json:"folder,omitempty"`
	Recursive bool     `json:"recursive,omitempty"`
	Include   []string `json:"include,omitempty"`
	Exclude   []string `json:"exclude,omitempty"`
	ReadOnly  []string `json:"readOnly,omitempty"`
}

type File struct {
	Path     string `json:"path"`
	ReadOnly bool   `json:"readOnly"`
}

func identity(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(path)
	}
	return path
}

// Verify each path component. A symlink or junction substituted since
// discovery must not redirect a later request to a different directory.
func (f File) Check() error {
	resolved, err := filepath.EvalSymlinks(f.Path)
	if err != nil {
		return err
	}
	if identity(resolved) != identity(f.Path) {
		return fmt.Errorf("linked workspace path %s", f.Path)
	}
	info, err := os.Lstat(f.Path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected regular draft file: %s", f.Path)
	}
	return nil
}

func matches(patterns []string, rel string) bool {
	for _, p := range patterns {
		target := rel
		if !strings.Contains(p, "/") {
			target = filepath.Base(rel)
		}
		if ok, _ := filepath.Match(filepath.FromSlash(p), filepath.FromSlash(target)); ok {
			return true
		}
	}
	return false
}

// Folder scopes also accept older TON filenames. Bundle and workspace
// containers are inputs to commands, not editable workspace members.
func documentName(name string) bool {
	name = strings.ToLower(filepath.Base(name))
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	return (ext == ".ldl" || ext == ".ton") && !strings.HasPrefix(name, ".") &&
		!strings.HasSuffix(base, ".workspace") && !strings.HasSuffix(base, ".bundle")
}

// Discover fixes membership at launch. Explicit names grant no rights to
// siblings. Folder globs match relative paths, or basenames when slashless.
func (s Scope) Discover(base string) ([]File, error) {
	if (len(s.Files) == 0) == (s.Folder == "") || s.Recursive && s.Folder == "" {
		return nil, fmt.Errorf("choose --file paths or --folder with optional --recursive")
	}
	for _, group := range [][]string{s.Include, s.Exclude, s.ReadOnly} {
		for _, p := range group {
			if _, err := filepath.Match(filepath.FromSlash(p), ""); err != nil || !fs.ValidPath(p) || strings.ContainsAny(p, "\\:") {
				return nil, fmt.Errorf("invalid workspace pattern %q", p)
			}
		}
	}
	pathFor := func(p string) (string, error) {
		if p == "" {
			return "", fmt.Errorf("missing workspace path")
		}
		if base != "" {
			if !fs.ValidPath(p) || !filepath.IsLocal(p) || strings.ContainsAny(p, "\\:") {
				return "", fmt.Errorf("unsafe workspace path %q", p)
			}
			p = filepath.Join(base, p)
		}
		return filepath.Abs(p)
	}
	var files []File
	seen := map[string]bool{}
	add := func(path, rel string) error {
		rel = filepath.ToSlash(rel)
		if len(s.Include) > 0 && !matches(s.Include, rel) || matches(s.Exclude, rel) {
			return nil
		}
		file := File{path, matches(s.ReadOnly, rel)}
		if err := file.Check(); err != nil {
			return err
		}
		if seen[identity(path)] {
			return fmt.Errorf("duplicate workspace file %s", path)
		}
		seen[identity(path)] = true
		files = append(files, file)
		return nil
	}
	for _, p := range s.Files {
		path, err := pathFor(p)
		if err != nil {
			return nil, err
		}
		if err := add(path, p); err != nil {
			return nil, err
		}
	}
	if s.Folder != "" {
		root, err := pathFor(s.Folder)
		if err != nil {
			return nil, err
		}
		resolved, err := filepath.EvalSymlinks(root)
		if err != nil {
			return nil, err
		}
		if identity(root) != identity(resolved) {
			return nil, fmt.Errorf("linked workspace folder %s", root)
		}
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if path == root {
				if !entry.IsDir() {
					return fmt.Errorf("expected directory %s", path)
				}
				return nil
			}
			name := entry.Name()
			if entry.IsDir() {
				if !s.Recursive || strings.HasPrefix(name, ".") || name == "generated" || name == "node_modules" {
					return fs.SkipDir
				}
				return nil
			}
			if entry.Type()&os.ModeSymlink != 0 || !documentName(name) {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			return add(path, rel)
		})
		if err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, ErrEmpty
	}
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return files, nil
}

var ErrEmpty = errors.New("no LDL files in scope")

// AllowsCreation applies the same directory filters to a future member.
func (s Scope) AllowsCreation(rel string) bool {
	if s.Folder == "" || !fs.ValidPath(rel) || !filepath.IsLocal(rel) || strings.ContainsAny(rel, "\\:") ||
		!documentName(rel) {
		return false
	}
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		if strings.HasPrefix(p, ".") || i < len(parts)-1 && (!s.Recursive || p == "generated" || p == "node_modules") {
			return false
		}
	}
	return (len(s.Include) == 0 || matches(s.Include, rel)) && !matches(s.Exclude, rel) && !matches(s.ReadOnly, rel)
}

// Select resolves only an existing member and never joins a tool-supplied
// filename to the host folder.
func Select(files []File, selector string) (File, error) {
	if selector == "" && len(files) == 1 {
		return files[0], nil
	}
	var match File
	for _, f := range files {
		if selector == f.Path {
			return f, nil
		}
		if selector == filepath.Base(f.Path) {
			if match.Path != "" {
				return File{}, fmt.Errorf("ambiguous file %q; use the full listed path", selector)
			}
			match = f
		}
	}
	if match.Path == "" {
		return File{}, fmt.Errorf("choose a file in the workspace")
	}
	return match, nil
}
