package cli

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const pendingFeatures = ".ldl-gherkin.pending.json"

// Check the nearest existing ancestor as well as the managed directory.
// A new directory below a junction must not redirect writes.
func checkDirectory(dir string) error {
	for {
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			parent := filepath.Dir(dir)
			if parent == dir {
				return err
			}
			dir = parent
			continue
		}
		if err != nil {
			return err
		}
		real, err := filepath.EvalSymlinks(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() || real != dir && !(runtime.GOOS == "windows" && strings.EqualFold(real, dir)) {
			return fmt.Errorf("linked or invalid directory %s", dir)
		}
		return nil
	}
}

// Publish complete bytes, using a no-replace link for new files.
func putOutput(root *os.Root, name string, data []byte, replace bool) error {
	tmp, err := stageOutput(root, data)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	if replace {
		return root.Rename(tmp, name)
	}
	return root.Link(tmp, name)
}

func stageOutput(root *os.Root, data []byte) (string, error) {
	tmp := ".ldl-stage-" + rand.Text()
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		root.Remove(tmp)
		return "", err
	}
	return tmp, nil
}

func scanFeatures(root *os.Root) (output, error) {
	found := output{}
	err := fs.WalkDir(root.FS(), ".", func(name string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("linked output path %s", name)
		}
		if e.IsDir() {
			return nil
		}
		if name != featureIndexName && name != pendingFeatures && !strings.HasSuffix(strings.ToLower(name), ".feature") {
			return nil
		}
		if !e.Type().IsRegular() {
			return fmt.Errorf("expected a regular file at %s", name)
		}
		data, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		found[name] = data
		return nil
	})
	return found, err
}

func (o featureWorkspaceOptions) compare(found, next output) ([]string, error) {
	old := map[string]string{}
	if raw, ok := found[featureIndexName]; ok {
		var prior featureIndex
		if err := json.Unmarshal(raw, &prior); err != nil || prior.Format != featureIndexFormat || !bytes.Equal(raw, encode(prior)) {
			return nil, fmt.Errorf("invalid or changed %s", featureIndexName)
		}
		var err error
		old, err = prior.ownership()
		if err != nil {
			return nil, err
		}
	}
	pending, resuming := found[pendingFeatures]
	if resuming && (o.check || !bytes.Equal(pending, next[featureIndexName])) {
		return nil, fmt.Errorf("interrupted generation: repeat the original command with unchanged inputs")
	}
	var obsolete []string
	var problems []error
	for _, name := range slices.Sorted(maps.Keys(found)) {
		if name == featureIndexName || name == pendingFeatures {
			continue
		}
		hash, owned := old[name]
		switch {
		case resuming && next[name] != nil && bytes.Equal(found[name], next[name]):
			continue
		case !owned:
			problems = append(problems, fmt.Errorf("unexpected output %s", name))
		case digest(found[name]) != hash:
			problems = append(problems, fmt.Errorf("changed output %s", name))
		case next[name] == nil:
			if !o.prune {
				problems = append(problems, fmt.Errorf("obsolete output %s (review and use --prune)", name))
			}
			obsolete = append(obsolete, name)
		}
	}
	if o.check {
		for _, name := range slices.Sorted(maps.Keys(next)) {
			if _, exists := found[name]; !exists {
				problems = append(problems, fmt.Errorf("missing output %s", name))
			} else if !bytes.Equal(found[name], next[name]) {
				problems = append(problems, fmt.Errorf("stale output %s", name))
			}
		}
	}
	return obsolete, errors.Join(problems...)
}

// The pending manifest permits a restart only for the same plan. The previous
// manifest remains authoritative until the last feature is in place.
func (o featureWorkspaceOptions) sync(dir string, next output, checkpoint func(string) error) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if err := checkDirectory(dir); err != nil {
		return err
	}
	if !o.check {
		recovery, err := recoveryRoot()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(recovery, 0700); err != nil {
			return err
		}
		lock, err := guardJournal(filepath.Join(recovery, ".gherkin-guard"))
		if err != nil {
			return err
		}
		defer lock.Close()
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	root, err := os.OpenRoot(dir)
	if os.IsNotExist(err) {
		return fmt.Errorf("missing output directory %s", dir)
	}
	if err != nil {
		return err
	}
	defer root.Close()
	found, err := scanFeatures(root)
	if err != nil {
		return err
	}
	obsolete, err := o.compare(found, next)
	if err != nil || o.check {
		return err
	}
	var changes []string
	for _, name := range slices.Sorted(maps.Keys(next)) {
		if name == featureIndexName || bytes.Equal(found[name], next[name]) {
			continue
		}
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := checkDirectory(filepath.Dir(target)); err != nil {
			return err
		}
		if _, err := root.Lstat(name); found[name] == nil && !os.IsNotExist(err) {
			return fmt.Errorf("occupied output %s", name)
		}
		changes = append(changes, name)
	}
	if maps.EqualFunc(found, next, bytes.Equal) {
		return nil
	}
	if found[pendingFeatures] == nil {
		if err := putOutput(root, pendingFeatures, next[featureIndexName], false); err != nil {
			return err
		}
	}
	for _, name := range append(append(changes, obsolete...), featureIndexName) {
		original, exists := found[name]
		if exists {
			current, err := root.ReadFile(name)
			if err != nil || !bytes.Equal(current, original) {
				return fmt.Errorf("output changed during generation: %s", name)
			}
		}
		if data, keep := next[name]; keep {
			if err := root.MkdirAll(filepath.Dir(name), 0755); err != nil {
				return err
			}
			if err := putOutput(root, name, data, exists); err != nil {
				return err
			}
		} else if err := root.Remove(name); err != nil {
			return err
		}
		if checkpoint != nil {
			if err := checkpoint(name); err != nil {
				return err
			}
		}
	}
	return root.Remove(pendingFeatures)
}
