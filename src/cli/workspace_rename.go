package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

type renameRequest struct {
	File     string `json:"file"`
	Kind     string `json:"kind"`
	ID       string `json:"id"`
	NewID    string `json:"newId"`
	Apply    bool   `json:"apply"`
	Expected string `json:"ifSha256"`
	Repin    bool   `json:"repin"`
}

func renameWorkspaceCommand(out io.Writer, args []string) error {
	if len(args) < 4 {
		return fmt.Errorf("expected FILE KIND ID NEW-ID and workspace scope")
	}
	r := renameRequest{File: args[0], Kind: args[1], ID: args[2], NewID: args[3]}
	var o scopeOptions
	f := flag.NewFlagSet("rename-workspace", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	o.flags(f)
	f.BoolVar(&r.Apply, "apply", false, "apply a reviewed preview")
	f.BoolVar(&r.Repin, "repin", false, "include reviewed draft source digest updates")
	f.StringVar(&r.Expected, "if-sha256", "", "hash from the preview")
	if err := f.Parse(args[4:]); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected rename arguments")
	}
	files, err := o.discover()
	if err != nil {
		return err
	}
	r.File, err = filepath.Abs(r.File)
	if err != nil {
		return err
	}
	report, err := renameWorkspace(context.Background(), files, r)
	if err != nil {
		return err
	}
	_, err = out.Write(encode(report))
	return err
}

// Locate a value without serializing the containing object or array.
func editAt(text string, path []string, edit func(string) (string, error)) (string, error) {
	if len(path) == 0 {
		return edit(text)
	}
	var start, end int
	if strings.HasPrefix(text, "[") {
		index, err := strconv.Atoi(path[0])
		if err != nil || index < 0 {
			return "", fmt.Errorf("expected array index")
		}
		start = skipTrivia(text, 1)
		for i := 0; i <= index; i++ {
			if start >= len(text) || text[start] == ']' {
				return "", fmt.Errorf("missing array index %d", index)
			}
			end = valueEnd(text, start)
			if i == index {
				break
			}
			comma := skipTrivia(text, end)
			if comma >= len(text) || text[comma] != ',' {
				return "", fmt.Errorf("missing array separator")
			}
			start = skipTrivia(text, comma+1)
		}
	} else {
		obj, err := locateObject(text)
		if err != nil {
			return "", err
		}
		i := obj.index(path[0])
		if i < 0 {
			return "", fmt.Errorf("missing field %s", path[0])
		}
		start, end = obj.fields[i].value, obj.fields[i].end
	}
	next, err := editAt(text[start:end], path[1:], edit)
	if err != nil {
		return "", err
	}
	return text[:start] + next + text[end:], nil
}

type renameFile struct {
	replacement
	root fields
	file workspace.File
	refs []string
	pin  bool
}

func (d *renameFile) patch(value string, path ...string) error {
	text, err := editAt(string(d.next), path, func(s string) (string, error) {
		if len(s) == 0 || (s[0] != '"' && s[0] != 39) || quotedEnd(s, 0) != len(s) {
			return "", fmt.Errorf("expected a string at %s", strings.Join(path, "/"))
		}
		return literal(value), nil
	})
	if err != nil {
		return err
	}
	d.next = []byte(text)
	d.refs = append(d.refs, strings.Join(path, "/"))
	return nil
}

func qualifiedID(v fields) string { return stringField(v, "id") + "@" + stringField(v, "version") }

func (d *renameFile) patchList(row fields, field, old, next string, owner ...string) error {
	items, _ := row[field].([]any)
	for i, item := range items {
		if item == old {
			if err := d.patch(next, append(owner, field, strconv.Itoa(i))...); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d *renameFile) updateConsumer(changed map[string]*renameFile, old, next string) error {
	sources, _ := d.root["sources"].([]any)
	for i, raw := range sources {
		item, _ := raw.(fields)
		target := changed[qualifiedID(item)]
		if target == nil {
			continue
		}
		rel := stringField(item, "path")
		if !filepath.IsLocal(rel) || filepath.Join(filepath.Dir(d.path), rel) != target.path || stringField(item, "sha256") != digest(target.original) {
			return fmt.Errorf("mismatched source path or stale pin for %s", qualifiedID(item))
		}
		if err := d.patch(digest(target.next), "sources", strconv.Itoa(i), "sha256"); err != nil {
			return err
		}
		d.pin = true
	}
	if err := d.patchList(d.root, "roots", old, next); err != nil {
		return err
	}
	scopes, _ := d.root["scopes"].([]any)
	for i, scope := range scopes {
		if err := d.patchList(scope.(fields), "sets", old, next, "scopes", strconv.Itoa(i)); err != nil {
			return err
		}
	}
	evidence, _ := d.root["evidence"].([]any)
	for i, e := range evidence {
		if e.(fields)["policy"] == old {
			if e.(fields)["status"] != "declared" {
				return fmt.Errorf("review recorded evidence for %s separately", old)
			}
			if err := d.patch(next, "evidence", strconv.Itoa(i), "policy"); err != nil {
				return err
			}
		}
	}
	if len(d.refs) > 0 && !d.pin {
		return fmt.Errorf("reference to %s lacks a matching source pin", old)
	}
	return nil
}

func loadRenameFiles(files []workspace.File) ([]*renameFile, error) {
	var docs []*renameFile
	seen := map[string]string{}
	for _, f := range files {
		if err := f.Check(); err != nil {
			return nil, err
		}
		info, err := os.Lstat(f.Path)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(f.Path)
		if err != nil {
			return nil, err
		}
		raw, err := readTON(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Path, err)
		}
		var root fields
		if err = json.Unmarshal(raw, &root); err != nil {
			return nil, err
		}
		if id := documentIdentity(root); id != "@" {
			if prior := seen[id]; prior != "" {
				return nil, fmt.Errorf("ambiguous %s at %s and %s", id, prior, f.Path)
			}
			seen[id] = f.Path
		}
		docs = append(docs, &renameFile{replacement: replacement{f.Path, data, data, info}, root: root, file: f})
	}
	return docs, nil
}

func renameWorkspace(ctx context.Context, files []workspace.File, r renameRequest) (fields, error) {
	file, err := workspace.Select(files, r.File)
	if err != nil {
		return nil, err
	}
	if r.ID == "" || r.NewID == "" || r.Kind != "operation" && r.Kind != "evidence" && collections[r.Kind] == "" {
		return nil, fmt.Errorf("expected a supported kind, ID and newId")
	}
	docs, err := loadRenameFiles(files)
	if err != nil {
		return nil, err
	}
	var target *renameFile
	for _, doc := range docs {
		if doc.path == file.Path {
			target = doc
		}
	}
	edited, change, err := stageDraft(target.original, editOptions{action: "rename", kind: r.Kind, id: r.ID, newID: r.NewID, preview: true})
	if err != nil {
		return nil, err
	}
	target.next = edited
	target.refs = []string{r.Kind + "/" + stringField(change, "id")}
	id, old := documentIdentity(target.root), stringField(change, "id")
	changed := map[string]*renameFile{id: target}
	if r.Kind == "operation" {
		for _, d := range docs {
			if d == target {
				continue
			}
			deps, _ := d.root["dependencies"].([]any)
			for _, dep := range deps {
				item, _ := dep.(fields)
				if qualifiedID(item) != id {
					continue
				}
				if d.root["format"] != "ldl-draft/1" {
					return nil, fmt.Errorf("review unsupported dependent %s", d.path)
				}
				alias := stringField(item, "as") + "."
				if err := d.patchList(d.root, "calls", alias+old, alias+r.NewID); err != nil {
					return nil, err
				}
				if len(d.refs) > 0 {
					changed[qualifiedID(d.root)] = d
				}
			}
		}
	}
	var rows []replacement
	var report []fields
	var reviewed []any
	repin := false
	for _, d := range docs {
		switch d.root["format"] {
		case requirementsFormat:
			if d != target {
				if err := patchEndpoints(d.root, id, r.Kind, old, r.NewID, d.patch); err != nil {
					return nil, err
				}
			}
		case "ldl-consumer-draft/1", "ldl-governance-consumer-draft/1":
			if err := d.updateConsumer(changed, id+"#"+old, id+"#"+r.NewID); err != nil {
				return nil, fmt.Errorf("%s: %w", d.path, err)
			}
		case "ldl-governance-exceptions-draft/1":
			if bytes.Contains(d.original, []byte(id+"#"+old)) {
				return nil, fmt.Errorf("review exception separately: %s", d.path)
			}
		}
		reviewed = append(reviewed, []any{d.file, digest(d.original), digest(d.next)})
		if bytes.Equal(d.original, d.next) {
			continue
		}
		if d.file.ReadOnly {
			return nil, fmt.Errorf("read-only dependent %s", d.path)
		}
		if err := validateBuffer(d.next); err != nil {
			return nil, fmt.Errorf("%s: %w", d.path, err)
		}
		repin = repin || d.pin
		rows = append(rows, d.replacement)
		report = append(report, fields{"file": d.path, "references": d.refs, "sha256": digest(d.original), "newSha256": digest(d.next), "diff": sourceDiff(d.original, d.next)})
	}
	hash := digest(encode(reviewed))
	if r.Apply {
		if r.Expected != hash {
			return nil, fmt.Errorf("stale workspace or missing SHA-256. Preview first")
		}
		if repin && !r.Repin {
			return nil, fmt.Errorf("explicit --repin required for reviewed changes to consumer pins")
		}
		root, err := recoveryRoot()
		if err != nil {
			return nil, err
		}
		if err = saveGroupContext(ctx, root, rows, nil); err != nil {
			return nil, err
		}
	}
	return fields{"sha256": hash, "applied": r.Apply, "requiresRepin": repin, "files": report, "scanned": len(docs)}, nil
}
