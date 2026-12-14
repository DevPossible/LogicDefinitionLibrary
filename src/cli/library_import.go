package cli

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

//go:embed TERMINAL-LICENSE
var terminalLicense string

const importUsage = "usage: ldl LibraryImport LIBRARY_DIRECTORY [--targetdir PROJECT_DIRECTORY]"

type importEntry struct {
	name, hash string
	selected   bool
}

func libraryImport(in io.Reader, out io.Writer, args []string) error {
	flags := flag.NewFlagSet("LibraryImport", flag.ContinueOnError)
	dest := flags.String("targetdir", ".", "project directory (defaults to current directory)")
	inputs, err := parseInputs(flags, args)
	if err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, importUsage)
		return err
	}
	if err != nil {
		return err
	}
	if len(inputs) != 1 || inputs[0] == "" || *dest == "" {
		return fmt.Errorf("%s", importUsage)
	}
	source, err := filepath.Abs(inputs[0])
	if err != nil {
		return err
	}
	target, err := filepath.Abs(*dest)
	if err != nil {
		return err
	}
	if err := checkDirectory(target); err != nil {
		return err
	}
	entries, skipped, err := scanLibrary(source)
	if err != nil {
		return err
	}
	browser := importBrowser{source: source, target: target, entries: entries, skipped: skipped, folded: map[string]bool{}}
	ok, err := browser.run(in, out)
	if err != nil {
		return err
	}
	if !ok {
		_, err = fmt.Fprintln(out, "Cancelled. No files copied.")
		return err
	}
	chosen := browser.selection()
	if err := copySelection(source, target, chosen); err != nil {
		return err
	}
	noun := "files"
	if len(chosen) == 1 {
		noun = "file"
	}
	_, err = fmt.Fprintf(out, "Imported %d LDL %s into %s\n", len(chosen), noun, displayPath(target))
	return err
}

// Keep only validated LDL records and a fingerprint. Re-read the selected
// bytes after confirmation so changes while browsing cannot slip through.
func scanLibrary(source string) ([]importEntry, int, error) {
	if err := checkDirectory(source); err != nil {
		return nil, 0, err
	}
	var entries []importEntry
	skipped := 0
	err := filepath.WalkDir(source, func(file string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if file == source {
			return nil
		}
		if e.IsDir() {
			if e.Name() == ".git" || e.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(file))
		if !e.Type().IsRegular() || ext != ".ton" && ext != ".ldl" {
			return nil
		}
		rel, err := filepath.Rel(source, file)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !fs.ValidPath(rel) || strings.ContainsAny(rel, "\\:") {
			skipped++
			return nil
		}
		if err := (workspace.File{Path: file}).Check(); err != nil {
			return err
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := readTON(data); err != nil {
			skipped++
			return nil
		}
		entries = append(entries, importEntry{name: rel, hash: digest(data)})
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	if len(entries) == 0 {
		return nil, skipped, fmt.Errorf("no valid LDL files found in %s (%d skipped)", displayPath(source), skipped)
	}
	return entries, skipped, nil
}

func copySelection(source, target string, chosen []importEntry) error {
	if len(chosen) == 0 {
		return fmt.Errorf("select at least one LDL file")
	}
	if err := checkDirectory(target); err != nil {
		return err
	}
	files := output{}
	used := map[string]bool{}
	for _, item := range chosen {
		name := item.name
		if !fs.ValidPath(name) || !filepath.IsLocal(name) || strings.ContainsAny(name, "\\:") {
			return fmt.Errorf("invalid import path %q", name)
		}
		folded := strings.ToLower(name)
		if used[folded] {
			return fmt.Errorf("import path collision at %q", name)
		}
		used[folded] = true
		src := filepath.Join(source, filepath.FromSlash(name))
		if err := (workspace.File{Path: src}).Check(); err != nil {
			return err
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		if digest(data) != item.hash {
			return fmt.Errorf("library file %q changed during selection", name)
		}
		dst := filepath.Join(target, filepath.FromSlash(name))
		if err := checkDirectory(filepath.Dir(dst)); err != nil {
			return err
		}
		if _, err := os.Lstat(dst); err == nil {
			return fmt.Errorf("destination already exists: %q", dst)
		} else if !os.IsNotExist(err) {
			return err
		}
		files[name] = data
	}
	for name := range files {
		for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
			if used[strings.ToLower(dir)] {
				return fmt.Errorf("import path collision at %q", dir)
			}
		}
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		return err
	}
	root, err := os.OpenRoot(target)
	if err != nil {
		return err
	}
	defer root.Close()
	return installSelection(root, chosen, files)
}

// Link only after all files are staged. If another writer wins a destination,
// roll back only unchanged links to our own staged files.
func installSelection(root *os.Root, chosen []importEntry, files output) (err error) {
	staged := map[string]string{}
	for _, item := range chosen {
		if err := root.MkdirAll(filepath.Dir(item.name), 0755); err != nil {
			return err
		}
		tmp, err := stageOutput(root, files[item.name])
		if err != nil {
			return err
		}
		staged[item.name] = tmp
		defer root.Remove(tmp)
	}
	for _, item := range chosen {
		tmp := staged[item.name]
		if err := root.Link(tmp, item.name); err != nil {
			return fmt.Errorf("import %q: %w", item.name, err)
		}
		defer func() {
			if err == nil {
				return
			}
			old, e1 := root.Lstat(tmp)
			now, e2 := root.Lstat(item.name)
			if e1 != nil || e2 != nil || !os.SameFile(old, now) {
				return
			}
			if data, readErr := root.ReadFile(item.name); readErr == nil && digest(data) == item.hash {
				err = errors.Join(err, root.Remove(item.name))
			}
		}()
	}
	return nil
}
