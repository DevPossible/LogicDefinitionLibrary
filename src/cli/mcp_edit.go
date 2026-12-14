package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

type editArguments struct {
	change
	File       string   `json:"file,omitempty"`
	Expected   string   `json:"ifSha256,omitempty"`
	Operations []change `json:"operations,omitempty"`
}

// The server keeps revisions private to one client session. The disk
// snapshot is a save point, independent of the undo cursor.
type draftBuffer struct {
	info           os.FileInfo
	saved, current []byte
	undo, redo     []revisionPatch
	validated      projection
}

// Keep only the bytes needed to return to the previous revision. Cloning
// the changed span prevents a short patch retaining the full backing array.
type revisionPatch struct {
	start, end int
	value      []byte
}

func delta(from, to []byte) revisionPatch {
	i := 0
	for i < len(from) && i < len(to) && from[i] == to[i] {
		i++
	}
	left, right := len(from), len(to)
	for left > i && right > i && from[left-1] == to[right-1] {
		left--
		right--
	}
	return revisionPatch{i, left, bytes.Clone(to[i:right])}
}

func (p revisionPatch) apply(data []byte) ([]byte, revisionPatch) {
	out := make([]byte, 0, len(data)-p.end+p.start+len(p.value))
	out = append(out, data[:p.start]...)
	out = append(out, p.value...)
	out = append(out, data[p.end:]...)
	return out, revisionPatch{p.start, p.start + len(p.value), bytes.Clone(data[p.start:p.end])}
}

func (b *draftBuffer) dirty() bool { return !bytes.Equal(b.saved, b.current) }

func editingTools(file fields) []fields {
	str := fields{"type": "string"}
	digest := fields{"type": "string", "pattern": "^[0-9a-f]{64}$"}
	properties := fields{"type": "object", "description": "Use text or given, when, then for requirement wording. Given and then accept lists. Features use title, description, tags, background and path. Scenarios use title, description, tags and ordered steps. For an outline, supply examples as a list of tables with optional title, columns and rows of text cells. Approve a Draft separately with ifSha256, status, ticket and approval. Other properties include requirement, appliesTo, sourceKey, args, result or error. Arrays keep order. Null clears optional policy lists."}
	step := fields{"type": "object", "additionalProperties": false, "required": []string{"action", "kind", "id"}, "properties": fields{
		"action": fields{"type": "string", "enum": []string{"add", "update", "remove", "rename"}}, "id": str, "kind": str, "owner": str, "properties": properties, "before": str, "after": str, "newId": str,
	}}
	definitions := []struct{ name, description string }{
		{"add", "Stage a new entry. Use apply to add a requirement and case together."},
		{"update", "Stage individual property changes."},
		{"remove", "Stage removal of an unreferenced entry."},
		{"rename", "Stage an ID change and update local typed links."},
		{"apply", "Stage one ordered batch as a single undo step. Validate the final document."},
		{"validate", "Validate the current draft in memory."},
		{"diff", "Compare the current buffer with the last save point."},
		{"undo", "Undo one staged transaction in memory."},
		{"redo", "Redo an undone transaction in memory."},
		{"save", "Save this file after validation and checking for external changes."},
		{"discard", "Discard this file's unsaved changes and history, then reload from disk."},
	}
	var tools []fields
	for _, def := range definitions {
		props := fields{"file": file, "ifSha256": digest}
		var required []string
		switch def.name {
		case "add", "update", "rename", "remove":
			props["kind"], props["id"], props["owner"] = str, str, str
			required = []string{"kind", "id"}
			if def.name == "add" || def.name == "update" {
				props["properties"] = properties
				required = append(required, "properties")
			}
			if def.name == "add" {
				props["before"], props["after"] = str, str
			}
			if def.name == "rename" {
				props["newId"] = str
				required = append(required, "newId")
			}
		case "apply":
			props["operations"] = fields{"type": "array", "minItems": 1, "items": step}
			required = []string{"operations"}
		}
		tools = append(tools, tool(def.name, def.description, props, required...))
	}
	return tools
}

func (h *mcpHost) edit(ctx context.Context, action string, args editArguments) (fields, error) {
	file, err := workspace.Select(h.files, args.File)
	if err != nil {
		return nil, err
	}
	if err := file.Check(); err != nil {
		return nil, err
	}
	if file.ReadOnly && action != "diff" && action != "validate" {
		return nil, fmt.Errorf("read-only workspace file")
	}
	if args.Action != "" || action != "apply" && args.Operations != nil {
		return nil, fmt.Errorf("unexpected action or operations")
	}
	switch action {
	case "add", "remove", "rename", "update":
	default:
		if args.Owner != "" || args.ID != "" || args.Kind != "" || args.Properties != nil || args.NewID != "" || args.Before != "" || args.After != "" {
			return nil, fmt.Errorf("unexpected edit arguments")
		}
	}
	info, err := os.Lstat(file.Path)
	if err != nil {
		return nil, err
	}
	disk, err := os.ReadFile(file.Path)
	if err != nil {
		return nil, err
	}
	if h.buffers == nil {
		h.buffers = map[string]*draftBuffer{}
	}
	b := h.buffers[file.Path]
	stale := b != nil && (!os.SameFile(info, b.info) || !bytes.Equal(disk, b.saved))
	if b == nil || stale && !b.dirty() {
		b = &draftBuffer{info: info, saved: disk, current: disk}
		h.buffers[file.Path] = b
		stale = false
	}
	if args.Expected != "" && args.Expected != digest(b.current) {
		return nil, fmt.Errorf("stale buffer SHA-256")
	}
	if stale && action != "diff" && action != "discard" && action != "validate" {
		return nil, fmt.Errorf("source changed externally; inspect diff before discarding or reconciling")
	}
	result := fields{"action": action, "file": file.Path}
	switch action {
	case "add", "remove", "rename", "update", "apply":
		var opt editOptions
		if action == "apply" {
			opt, err = batchOptions(args.Operations)
		} else {
			args.Action = action
			opt, err = changeOptions(args.change)
		}
		if err != nil {
			return nil, err
		}
		opt.expected = args.Expected
		next, report, err := stageRevision(b.current, opt, &b.validated)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !bytes.Equal(next, b.current) {
			b.undo = append(b.undo, delta(next, b.current))
			b.current = next
			b.redo = nil
		}
		result["change"] = report
	case "diff":
		result["diff"] = sourceDiff(b.saved, b.current)
		result["externalChange"] = stale
		result["diskSha256"] = digest(disk)
	case "validate":
		if err := validateBuffer(b.current); err != nil {
			return nil, err
		}
		result["valid"] = true
	case "undo", "redo":
		from, to := &b.undo, &b.redo
		if action == "redo" {
			from, to = to, from
		}
		n := len(*from)
		if n == 0 {
			return nil, fmt.Errorf("nothing to %s", action)
		}
		current, inverse := (*from)[n-1].apply(b.current)
		*to = append(*to, inverse)
		b.current = current
		(*from)[n-1] = revisionPatch{}
		*from = (*from)[:n-1]
	case "save":
		if b.dirty() {
			if err := validateBuffer(b.current); err != nil {
				return nil, err
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if err := commitDraft(file.Path, b.saved, b.current, b.info); err != nil {
				return nil, err
			}
			b.saved = b.current
			b.info, err = os.Lstat(file.Path)
			if err != nil {
				delete(h.buffers, file.Path)
				return nil, err
			}
		}
	case "discard":
		delete(h.buffers, file.Path)
		b = &draftBuffer{saved: disk, current: disk}
	default:
		return nil, fmt.Errorf("unknown edit tool")
	}
	result["dirty"] = b.dirty()
	result["sha256"] = digest(b.current)
	result["savedSha256"] = digest(b.saved)
	result["undo"], result["redo"] = len(b.undo), len(b.redo)
	return result, nil
}

func (h *mcpHost) saveAll(ctx context.Context) (fields, error) {
	root, err := recoveryRoot()
	if err != nil {
		return nil, err
	}
	var rows []replacement
	for _, file := range h.files {
		b := h.buffers[file.Path]
		if b == nil || !b.dirty() {
			continue
		}
		if file.ReadOnly {
			return nil, fmt.Errorf("read-only workspace file %s", file.Path)
		}
		rows = append(rows, replacement{file.Path, b.saved, b.current, b.info})
	}
	if err := saveGroupContext(ctx, root, rows, nil); err != nil {
		return nil, err
	}
	revisions := fields{}
	for _, row := range rows {
		b := h.buffers[row.path]
		b.saved = b.current
		b.info, err = os.Lstat(row.path)
		if err != nil {
			delete(h.buffers, row.path)
		}
		revisions[row.path] = digest(row.next)
	}
	return fields{"saved": revisions}, nil
}

func validateBuffer(data []byte) error {
	raw, err := readTON(data)
	if err != nil {
		return err
	}
	var header struct{ Format string }
	if err := json.Unmarshal(raw, &header); err != nil {
		return err
	}
	if header.Format == "ldl-draft/1" {
		var l library
		if err := json.Unmarshal(raw, &l); err != nil {
			return err
		}
		_, err = l.validate()
	}
	return err
}
