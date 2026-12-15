package cli

import (
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Only fingerprints from reviewed releases can authorize replacing a skill.
// Never trust a receipt supplied by the project itself.
var releasedSkills = map[string]string{
	// v0.10.0, before feeds and project references.
	"21e021a39e0f3192fb67419666610b96bd5ac6bc93cf9fc843739ffbac9e2355": "ldl-publish",
	"cf6fa3b4fb75a00f66c185604ca611268b9bc77f062a4ebbca080fb11ebc43b1": "ldl-consume",
	// v0.9.0, before the .ldl filename convention.
	"b14acffc7ea30ace70b662b431c1bf74f8778b48148d314f97acbf5f02d764a8": "ldl-publish",
	"fef7b7c14d714985e95ed6c601c61b362de19c9f47bd8363b441da2393003878": "ldl-consume",
	"5a90a06d018778c2cb7b873a72badfc1a7629ca3710f71215fdcb78ea6a4adf9": "ldl-extract",
	// v0.8.0 and v0.8.1, before feature review and typed relationships.
	"286f1b5cdcea69189d15746a4e1ace3ab4adfba045d83ae67f2df0f42a02925b": "ldl-publish",
	"afc757af2fcfcbe9d1182a27bb7649324ed227e6e72a939067dfa7f1ff488512": "ldl-consume",
	// v0.7.0, before the required specVersion header and test source links.
	"831c0a3a61709b1bdf0fdf141af563016fbb8d2bb204af022b2e64cf44cc2b6d": "ldl-publish",
	"12abc3acf9b8e93b8639469d5e5e14dad3906bb5c86c9a7e507629d4097e16bc": "ldl-extract",
	"4c058adcce6ce867990f7cd5cceb8fe77ee7f09f16e65f16e1a85073eddb263d": "ldl-consume",
	// v0.6.0, before the TON authoring guidance.
	"b25fd889c2314d5b072b3039a08990c919518da617fcc6d70d268932d49a3c3d": "ldl-publish",
	"7afe64c24a5a89932df4cd700c0acffe37955098db68e0b5dbd6e6a8390b1da5": "ldl-consume",
	"b6c384dd6ebbdb0213d6ee4ee409c7e12cbbb3054454f308dfc7e98efe52094d": "ldl-extract",
	// v0.5.0.
	"5b414d12c863dcdbc3aaa33b8780d1f167880a8df1c7004fcf5aeab3d94166e3": "ldl-consume",
	"3ecf3e7995ee4aefc0238c7e6fc6b8cc2d72925b371c94848671a3c252712e3c": "ldl-extract",
	"d430dd12875cc44e46cf8cdb0eb9d4b76da086be81b75b95110a290d995e8b12": "ldl-publish",
}

func fingerprint(files output) string {
	var lines strings.Builder
	for _, path := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(&lines, "%s  %s\n", digest(files[path]), path)
	}
	return digest([]byte(lines.String()))
}

func installedFingerprint(dir string) (string, error) {
	files := output{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if !entry.Type().IsRegular() || strings.ContainsAny(path, "\r\n") {
			return fmt.Errorf("unsupported file %s", path)
		}
		files[path], err = os.ReadFile(filepath.Join(dir, path))
		return err
	})
	if err != nil {
		return "", err
	}
	return fingerprint(files), nil
}

func updateSkills(out io.Writer, source fs.FS, workflow, agent string, apply bool, known map[string]string) error {
	names, err := skillNames(workflow)
	if err != nil {
		return err
	}
	folders, err := destinations(agent)
	if err != nil {
		return err
	}
	found, conflicts := false, false
	for _, root := range folders {
		parent := filepath.Join(root, "skills")
		for _, path := range []string{root, parent} {
			if _, err := directoryExists(path); err != nil {
				return err
			}
		}
		for _, name := range names {
			dir := filepath.Join(parent, name)
			exists, err := directoryExists(dir)
			if err != nil {
				return err
			}
			if !exists {
				continue
			}
			found = true
			files, err := skillFiles(source, name)
			if err != nil {
				return err
			}
			old, err := installedFingerprint(dir)
			switch {
			case err == nil && old == fingerprint(files):
				fmt.Fprintln(out, "Current", dir)
			case err != nil || known[old] != name:
				fmt.Fprintln(out, "Preserved local or unrecognized skill", dir)
				conflicts = true
			case !apply:
				fmt.Fprintln(out, "Would update", dir)
			default:
				backup, err := replaceSkill(root, dir, old, files)
				if err != nil {
					return err
				}
				fmt.Fprintf(out, "Updated %s (backup %s)\n", dir, backup)
			}
		}
	}
	if !found {
		fmt.Fprintln(out, "No matching installed skills. Use ldl install to add a workflow.")
	}
	if conflicts {
		return fmt.Errorf("compare preserved folders with ldl export --out NEW_DIRECTORY")
	}
	return nil
}

func replaceSkill(root, dir, old string, files output) (string, error) {
	// Keep backups outside the agent's skills search path, on the same volume.
	work, err := os.MkdirTemp(root, ".ldl-backup-")
	if err != nil {
		return "", err
	}
	candidate := filepath.Join(work, "candidate")
	backup := filepath.Join(work, filepath.Base(dir))
	if err := writeNew(candidate, files); err != nil {
		return "", err
	}
	if err := os.Rename(dir, backup); err != nil {
		return "", err
	}
	// Recheck the moved directory to catch edits made while staging.
	actual, err := installedFingerprint(backup)
	if err == nil && actual != old {
		err = fmt.Errorf("local changes detected during update")
	}
	if err == nil {
		err = os.Rename(candidate, dir)
	}
	if err != nil {
		if rollback := os.Rename(backup, dir); rollback != nil {
			return "", fmt.Errorf("restore %s from %s: %w", dir, backup, rollback)
		}
		return "", err
	}
	return backup, nil
}
