package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

type replacement struct {
	path           string
	original, next []byte
	info           os.FileInfo
}

func (r replacement) check() error {
	if err := (workspace.File{Path: r.path}).Check(); err != nil {
		return err
	}
	now, err := os.Lstat(r.path)
	if err != nil || !os.SameFile(r.info, now) || now.Mode() != r.info.Mode() {
		return fmt.Errorf("draft replaced during edit: %s", r.path)
	}
	current, err := os.ReadFile(r.path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, r.original) {
		return fmt.Errorf("draft changed during edit: %s", r.path)
	}
	return nil
}

func lockDraft(path, id string, recovering bool) error {
	lock, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		// Only the holder of this transaction's exclusive journal guard
		// may reclaim its own abandoned lock.
		if recovering && os.IsExist(err) && id != "" {
			if marker, e := os.ReadFile(path); e == nil && string(marker) == id {
				return nil
			}
		}
		return fmt.Errorf("cannot lock draft: %w", err)
	}
	_, err = lock.WriteString(id)
	if closeErr := lock.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func (r replacement) stage(path string) error {
	tmp, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = tmp.Write(r.next); err == nil {
		err = tmp.Chmod(r.info.Mode().Perm())
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func stageName(path, id string) string {
	return filepath.Join(filepath.Dir(path), ".ldl-edit-"+id+"-"+digest([]byte(path))[:16])
}

// Lock the entire set and stage every candidate before the first rename.
// The checkpoint hook lets tests interrupt a real sequence of replacements.
func replaceDrafts(rows []replacement, id string, recovering bool, checkpoint func(int) error) error {
	nonce := id
	if nonce == "" {
		nonce = rand.Text()
	}
	for _, r := range rows {
		if err := r.check(); err != nil {
			return err
		}
		lock := r.path + ".ldl-lock"
		if err := lockDraft(lock, id, recovering); err != nil {
			return err
		}
		defer os.Remove(lock)
	}
	for _, r := range rows {
		if err := r.check(); err != nil {
			return err
		}
		tmp := stageName(r.path, nonce)
		if recovering {
			if err := os.Remove(tmp); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
		if bytes.Equal(r.original, r.next) {
			continue
		}
		if err := r.stage(tmp); err != nil {
			return err
		}
		defer os.Remove(tmp)
	}
	for i, r := range rows {
		if bytes.Equal(r.original, r.next) {
			continue
		}
		if err := r.check(); err != nil {
			return err
		}
		if err := os.Rename(stageName(r.path, nonce), r.path); err != nil {
			return err
		}
		if checkpoint != nil {
			if err := checkpoint(i + 1); err != nil {
				return err
			}
		}
	}
	return nil
}

type backup struct {
	Path          string
	Mode          os.FileMode
	Original      []byte
	Before, After string
}

func recoveryRoot() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ldl", "recovery"), nil
}

// Keep the original bytes until every replacement succeeds. On restart the
// on-disk hashes indicate progress even if a crash followed a rename directly.
func saveGroup(root string, rows []replacement, checkpoint func(int) error) error {
	return saveGroupContext(context.Background(), root, rows, checkpoint)
}

func saveGroupContext(ctx context.Context, root string, rows []replacement, checkpoint func(int) error) error {
	if len(rows) == 0 {
		return fmt.Errorf("no staged changes")
	}
	slices.SortFunc(rows, func(a, b replacement) int { return strings.Compare(a.path, b.path) })
	var records []backup
	for _, r := range rows {
		if err := r.check(); err != nil {
			return err
		}
		if err := validateBuffer(r.next); err != nil {
			return fmt.Errorf("%s: %w", r.path, err)
		}
		records = append(records, backup{r.path, r.info.Mode(), r.original, digest(r.original), digest(r.next)})
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	id := rand.Text()
	path := filepath.Join(root, id+".json")
	guard, err := guardJournal(filepath.Join(root, ".guard"))
	if err != nil {
		return err
	}
	defer guard.Close()
	if err := createOutput(path, encode(records)); err != nil {
		return err
	}
	applied := 0
	err = replaceDrafts(rows, id, false, func(n int) error {
		applied = n
		if checkpoint != nil {
			return checkpoint(n)
		}
		return nil
	})
	if err != nil && applied > 0 {
		return fmt.Errorf("interrupted after %d replacements: %w. Inspect with ldl recover %s", applied, err, id)
	}
	if removeErr := os.Remove(path); removeErr != nil {
		return fmt.Errorf("review recovery record %s: %w", id, removeErr)
	}
	return err
}

var recoveryID = regexp.MustCompile("^[A-Z2-7]{26}$")

func recoverCommand(out io.Writer, root string, args []string) error {
	if len(args) == 0 {
		entries, err := os.ReadDir(root)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		ids := []string{}
		for _, entry := range entries {
			if id, ok := strings.CutSuffix(entry.Name(), ".json"); ok && recoveryID.MatchString(id) {
				ids = append(ids, id)
			}
		}
		_, err = out.Write(encode(ids))
		return err
	}
	f := flag.NewFlagSet("recover", flag.ContinueOnError)
	apply := f.Bool("apply", false, "restore originals")
	names, err := parseInputs(f, args)
	if err != nil || len(names) != 1 || !recoveryID.MatchString(names[0]) {
		return fmt.Errorf("expected ldl recover ID [--apply]")
	}
	id := names[0]
	path := filepath.Join(root, id+".json")
	guard, err := guardJournal(filepath.Join(root, ".guard"))
	if err != nil {
		return fmt.Errorf("cannot lock recovery record %s: %w", id, err)
	}
	defer guard.Close()
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var records []backup
	if err = json.Unmarshal(data, &records); err != nil || len(records) == 0 {
		return fmt.Errorf("invalid recovery record")
	}
	var rows []replacement
	var conflicts []string
	var report []fields
	for _, b := range records {
		if !filepath.IsAbs(b.Path) || digest(b.Original) != b.Before {
			return fmt.Errorf("invalid recovery data for %s", b.Path)
		}
		err := (workspace.File{Path: b.Path}).Check()
		info, statErr := os.Lstat(b.Path)
		var current []byte
		if err == nil {
			current, err = os.ReadFile(b.Path)
		}
		state := "original"
		switch {
		case err != nil || statErr != nil || info.Mode() != b.Mode || digest(current) != b.Before && digest(current) != b.After:
			state = "conflict"
			conflicts = append(conflicts, b.Path)
		case digest(current) == b.After:
			state = "restore"
		}
		rows = append(rows, replacement{b.Path, current, b.Original, info})
		report = append(report, fields{"file": b.Path, "state": state})
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("cannot recover changed paths: %s", strings.Join(conflicts, ", "))
	}
	if *apply {
		if err := replaceDrafts(rows, id, true, nil); err != nil {
			return err
		}
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	_, err = out.Write(encode(fields{"files": report, "restored": *apply}))
	return err
}
