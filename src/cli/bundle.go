package cli

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

type member struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  []byte `json:"bytes"`
}

type bundle struct {
	SpecVersion string   `json:"specVersion"`
	Format      string   `json:"format"`
	SHA256      string   `json:"sha256"`
	Members     []member `json:"members"`
	base        string
}

func validMember(name string) bool {
	if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\:*?\"<>|") || !filepath.IsLocal(name) {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if strings.TrimRight(part, ". ") != part || strings.HasPrefix(part, ".") {
			return false
		}
	}
	return true
}

func (b bundle) checksum() string {
	var list [][2]string
	for _, m := range b.Members {
		list = append(list, [2]string{m.Path, m.SHA256})
	}
	return digest(encode(list))
}

func (b bundle) validate() error {
	if b.Format != "ldl-bundle-draft/1" || len(b.Members) < 2 {
		return fmt.Errorf("expected an LDL bundle with two or more members")
	}
	seen := map[string]bool{}
	for _, m := range b.Members {
		key := strings.ToLower(m.Path)
		if !validMember(m.Path) || seen[key] {
			return fmt.Errorf("unsafe or duplicate bundle path %q", m.Path)
		}
		seen[key] = true
		if digest(m.Bytes) != m.SHA256 {
			return fmt.Errorf("SHA-256 mismatch for %s", m.Path)
		}
		if _, err := projectTON(m.Bytes, nil, memberInput); err != nil {
			return fmt.Errorf("%s: %w", m.Path, err)
		}
	}
	for name := range seen {
		for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
			if seen[dir] {
				return fmt.Errorf("bundle path %q is both a file and a directory", dir)
			}
		}
	}
	if b.SHA256 != b.checksum() {
		return fmt.Errorf("bundle membership digest mismatch")
	}
	return nil
}

func (b bundle) ReadFile(name string) ([]byte, error) {
	wanted := path.Join(b.base, name)
	for _, m := range b.Members {
		if m.Path == wanted {
			return m.Bytes, nil
		}
	}
	return nil, fmt.Errorf("no bundle member %s: %w", wanted, fs.ErrNotExist)
}

func readBundle(file string) (bundle, error) {
	var b bundle
	raw, err := os.ReadFile(file)
	if err != nil {
		return b, err
	}
	err = decode(raw, &b)
	return b, err
}

// Publish only a fully written candidate. Link refuses an occupied
// destination, including a concurrent creator or an input file.
func createOutput(dest string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".ldl-output-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Link(tmp.Name(), dest); err != nil {
		return fmt.Errorf("choose a fresh output on a filesystem supporting hard links: %w", err)
	}
	return nil
}

func parseInputs(f *flag.FlagSet, args []string) ([]string, error) {
	f.SetOutput(io.Discard)
	var inputs []string
	for len(args) > 0 {
		if err := f.Parse(args); err != nil {
			return nil, err
		}
		args = f.Args()
		if len(args) > 0 {
			inputs = append(inputs, args[0])
			args = args[1:]
		}
	}
	return inputs, nil
}

func bundleCommand(out io.Writer, action string, args []string) error {
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	dest := f.String("out", "", "fresh destination")
	root := f.String("root", "", "base directory for member names")
	inputs, err := parseInputs(f, args)
	if err != nil {
		return err
	}
	if *dest == "" {
		return fmt.Errorf("expected --out")
	}
	if _, err := os.Lstat(*dest); !os.IsNotExist(err) {
		return fmt.Errorf("choose a fresh output %s", *dest)
	}
	if action == "unbundle" {
		if len(inputs) != 1 || *root != "" {
			return fmt.Errorf("expected one bundle")
		}
		b, err := readBundle(inputs[0])
		if err != nil {
			return err
		}
		tmp, err := os.MkdirTemp(filepath.Dir(*dest), ".ldl-extract-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		if err := b.extract(tmp); err != nil {
			return err
		}
		if err := os.Rename(tmp, *dest); err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "Extracted %d documents to %s\n", len(b.Members), *dest)
		return err
	}
	if len(inputs) < 2 {
		return fmt.Errorf("expected two or more files")
	}
	b := bundle{SpecVersion: specUnkeyed, Format: "ldl-bundle-draft/1"}
	for _, file := range inputs {
		name := filepath.Base(file)
		if *root != "" {
			abs, err := filepath.Abs(file)
			if err != nil {
				return err
			}
			base, err := filepath.Abs(*root)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(base, abs)
			if err != nil {
				return err
			}
			name = filepath.ToSlash(rel)
		}
		if !validMember(name) {
			return fmt.Errorf("invalid member path %q", name)
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		b.Members = append(b.Members, member{name, digest(data), data})
	}
	slices.SortFunc(b.Members, func(a, b member) int { return strings.Compare(a.Path, b.Path) })
	b.SHA256 = b.checksum()
	data := encode(b)
	if _, err := readTON(data); err != nil {
		return err
	}
	if err := createOutput(*dest, data); err != nil {
		return err
	}
	_, err = out.Write(encode(fields{"path": *dest, "sha256": digest(data), "count": len(inputs)}))
	return err
}

func (b bundle) extract(dest string) error {
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, m := range b.Members {
		local := filepath.FromSlash(m.Path)
		if err := root.MkdirAll(filepath.Dir(local), 0700); err != nil {
			return err
		}
		file, err := root.OpenFile(local, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = file.Write(m.Bytes)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	}
	return nil
}
