package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

type createRequest struct {
	File, ID, Title, Description, Path string
	Tags, Background                   []string
	Apply                              bool
	Expected                           string `json:"ifSha256"`
}

func createTool() fields {
	str := fields{"type": "string"}
	list := fields{"type": "array", "items": str}
	return tool("create", "Preview a new requirements file relative to the writable folder. Repeat with apply and the returned sha256 as ifSha256 to create and register it immediately.", fields{
		"file": str, "id": str, "title": str, "description": str, "path": str, "tags": list, "background": list, "apply": fields{"type": "boolean"}, "ifSha256": str,
	}, "file", "id", "title")
}

func createCommand(out io.Writer, args []string) error {
	var req createRequest
	f := flag.NewFlagSet("create", flag.ContinueOnError)
	preview := f.Bool("dry-run", false, "preview the new document")
	manifest := f.String("workspace", "", "require a writable path relative to this workspace folder")
	f.StringVar(&req.Expected, "if-sha256", "", "expected document digest from a preview")
	f.StringVar(&req.ID, "id", "", "public feature ID")
	f.StringVar(&req.Title, "title", "", "feature title")
	f.StringVar(&req.Description, "description", "", "feature description")
	f.StringVar(&req.Path, "path", "", "relative feature output")
	f.Func("tags", "repeat for each tag", func(s string) error { req.Tags = append(req.Tags, s); return nil })
	f.Func("background", "repeat for each step", func(s string) error { req.Background = append(req.Background, s); return nil })
	files, err := parseInputs(f, args)
	if err != nil {
		return err
	}
	if len(files) != 1 || req.ID == "" || req.Title == "" {
		return fmt.Errorf("usage: ldl create FILE.ldl --id ID --title TITLE [--dry-run]")
	}
	if *manifest != "" {
		h, e := (scopeOptions{manifest: *manifest}).host()
		if e != nil {
			return e
		}
		req.File, err = h.newPath(files[0])
	} else {
		req.File, err = filepath.Abs(files[0])
	}
	if err != nil {
		return err
	}
	req.Apply = !*preview
	report, err := req.write(context.Background(), req.Expected != "")
	if err != nil {
		return err
	}
	_, err = out.Write(encode(report))
	return err
}

func (h *mcpHost) newPath(name string) (string, error) {
	if !h.creation.AllowsCreation(name) {
		return "", fmt.Errorf("creation requires a permitted relative path in a writable folder")
	}
	dest := filepath.Join(h.creation.Folder, filepath.FromSlash(name))
	for _, f := range h.files {
		if strings.EqualFold(f.Path, dest) {
			return "", fmt.Errorf("already registered: %s", dest)
		}
	}
	return dest, nil
}

func (h *mcpHost) create(ctx context.Context, req createRequest) (fields, error) {
	dest, err := h.newPath(req.File)
	if err != nil {
		return nil, err
	}
	req.File = dest
	report, err := req.write(ctx, true)
	if err == nil && req.Apply {
		h.files = append(h.files, workspace.File{Path: req.File})
	}
	return report, err
}

func (req createRequest) write(ctx context.Context, review bool) (fields, error) {
	dir, file := filepath.Split(req.File)
	dir = filepath.Clean(dir)
	if !(workspace.Scope{Folder: dir}).AllowsCreation(file) {
		return nil, fmt.Errorf("expected a visible .ldl file")
	}
	if err := checkDirectory(dir); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if _, err := root.Lstat(file); !os.IsNotExist(err) {
		return nil, fmt.Errorf("destination exists or is inaccessible: %s", file)
	}
	feature := fields{"id": req.ID, "title": req.Title}
	if req.Description != "" {
		feature["description"] = req.Description
	}
	if req.Path != "" {
		feature["path"] = req.Path
	}
	if len(req.Tags) > 0 {
		feature["tags"] = req.Tags
	}
	if len(req.Background) > 0 {
		feature["background"] = req.Background
	}
	data := []byte(fmt.Sprintf("{\n  specVersion = %q,\n  format = %q,\n  feature = %s,\n  entityKeys = %s\n}\n", specKeyed, requirementsFormat, literal(feature), literal(entityKeys{"FE1": "feature/" + req.ID})))
	if err := validateBuffer(data); err != nil {
		return nil, err
	}
	hash := digest(data)
	report := fields{"file": req.File, "sha256": hash, "preview": !req.Apply, "document": string(data)}
	if !req.Apply {
		return report, nil
	}
	if review && req.Expected != hash {
		return nil, fmt.Errorf("preview first and supply the matching ifSha256")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := putOutput(root, file, data, false); err != nil {
		return nil, err
	}
	return report, nil
}
