package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

type mcpHost struct {
	creation workspace.Scope
	pending  sync.Map
	mu       sync.Mutex
	files    []workspace.File
	idx      workspace.Index
	indexed  map[string]string
	buffers  map[string]*draftBuffer
}

func (h *mcpHost) refresh(ctx context.Context) error {
	if h.indexed == nil {
		h.indexed = map[string]string{}
	}
	for _, file := range h.files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := file.Check(); err != nil {
			return err
		}
		data, err := os.ReadFile(file.Path)
		if err != nil {
			return err
		}
		rev := digest(data)
		if buf := h.buffers[file.Path]; buf != nil {
			if !bytes.Equal(buf.saved, data) && !buf.dirty() {
				delete(h.buffers, file.Path)
			} else {
				data = buf.current
				rev = digest(data)
			}
		}
		if h.indexed[file.Path] == rev {
			continue
		}
		if err := indexFile(&h.idx, file, data); err != nil {
			return fmt.Errorf("%s: %w", file.Path, err)
		}
		h.indexed[file.Path] = rev
	}
	return nil
}

type fields = map[string]any

func tool(name, description string, props fields, required ...string) fields {
	schema := fields{"type": "object", "additionalProperties": false, "properties": props}
	if len(required) > 0 {
		schema["required"] = required
	}
	return fields{"name": "ldl_" + name, "description": description, "inputSchema": schema}
}

func (h *mcpHost) tools() []fields {
	str := fields{"type": "string"}
	file := fields{"type": "string", "description": "Absolute path or unique basename from ldl_files. Required for multi-file changes."}
	list := []fields{tool("files", "List paths and permissions in this session, including newly created files.", fields{})}
	if h.creation.Folder != "" {
		list = append(list, createTool())
	}
	for _, name := range []string{"list", "get", "search", "references", "impact", "links"} {
		props := fields{"file": file, "kind": str, "limit": fields{"type": "integer", "minimum": 1, "maximum": 100}, "offset": fields{"type": "integer", "minimum": 0}}
		var required []string
		switch name {
		case "list", "links":
		case "search":
			props["text"] = str
			required = []string{"text"}
		default:
			if name == "impact" {
				props["incoming"] = fields{"type": "boolean"}
			}
			props["id"] = str
			required = []string{"id"}
		}
		list = append(list, tool(name, "Query the workspace by "+name+". Use qualified IDs or a local key. Returns a bounded page.", props, required...))
	}
	list = append(list, tool("reissue_keys", "Preview new keys and local references. Apply immediately only with the reviewed SHA-256.", fields{
		"file": file, "apply": fields{"type": "boolean"}, "ifSha256": fields{"type": "string", "pattern": "^[0-9a-f]{64}$"},
	}))
	list = append(list, tool("save_all", "Save every dirty file in the session with recoverable replacements.", fields{}))
	list = append(list, tool("rename_workspace", "Preview a cross-file rename. Apply the reviewed hash immediately from a clean session.", fields{
		"file": file, "kind": str, "id": str, "newId": str, "apply": fields{"type": "boolean"}, "ifSha256": str, "repin": fields{"type": "boolean"},
	}, "file", "kind", "id", "newId"))
	return append(list, editingTools(file)...)
}

func toolResult(message string, err error) (any, *rpcError) {
	if err != nil {
		message = err.Error()
	}
	return fields{"isError": err != nil, "content": []fields{{"type": "text", "text": message}}}, nil
}

func (h *mcpHost) call(params json.RawMessage) (any, *rpcError) {
	return h.callContext(context.Background(), params)
}

func (h *mcpHost) callContext(ctx context.Context, params json.RawMessage) (any, *rpcError) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return toolResult("", err)
	}
	var call struct {
		Name      string
		Arguments json.RawMessage
	}
	if err := json.Unmarshal(params, &call); err != nil {
		return nil, &rpcError{-32602, "invalid tool call"}
	}
	if len(call.Arguments) == 0 {
		call.Arguments = json.RawMessage("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(call.Arguments))
	dec.DisallowUnknownFields()
	invalid := &rpcError{-32602, "invalid tool arguments"}
	if !strings.HasPrefix(strings.TrimSpace(string(call.Arguments)), "{") {
		return nil, invalid
	}
	switch call.Name {
	case "ldl_create":
		var req createRequest
		if err := dec.Decode(&req); err != nil {
			return nil, invalid
		}
		report, err := h.create(ctx, req)
		return toolResult(string(encode(report)), err)
	case "ldl_rename_workspace":
		var args renameRequest
		if err := dec.Decode(&args); err != nil {
			return nil, invalid
		}
		for _, b := range h.buffers {
			if b.dirty() {
				return toolResult("", fmt.Errorf("save or discard staged edits before a workspace rename"))
			}
		}
		report, err := renameWorkspace(ctx, h.files, args)
		if err == nil && args.Apply {
			h.buffers = nil
		}
		return toolResult(string(encode(report)), err)
	case "ldl_save_all":
		if err := dec.Decode(&struct{}{}); err != nil {
			return nil, invalid
		}
		report, err := h.saveAll(ctx)
		return toolResult(string(encode(report)), err)
	case "ldl_files":
		if err := dec.Decode(&struct{}{}); err != nil {
			return nil, invalid
		}
		return toolResult(string(encode(h.files)), nil)
	case "ldl_get", "ldl_list", "ldl_search", "ldl_references", "ldl_impact", "ldl_links":
		var q workspace.Query
		if err := dec.Decode(&q); err != nil {
			return nil, invalid
		}
		q.Action = strings.TrimPrefix(call.Name, "ldl_")
		if err := h.refresh(ctx); err != nil {
			return toolResult("", err)
		}
		page, err := h.idx.Query(q)
		return toolResult(string(encode(page)), err)
	case reissueTool:
		var args struct {
			File     string
			Apply    bool
			Expected string `json:"ifSha256"`
		}
		if err := dec.Decode(&args); err != nil {
			return nil, invalid
		}
		file, err := workspace.Select(h.files, args.File)
		if err != nil {
			return toolResult("", err)
		}
		if args.Apply && file.ReadOnly {
			return toolResult("", fmt.Errorf("read-only workspace file"))
		}
		if b := h.buffers[file.Path]; b != nil && b.dirty() {
			return toolResult("", fmt.Errorf("save or discard staged edits before reissuing keys"))
		}
		if err := file.Check(); err != nil {
			return toolResult("", err)
		}
		var b bytes.Buffer
		err = runEditContext(ctx, &b, file.Path, editOptions{action: "reissue-keys", preview: !args.Apply, expected: args.Expected})
		if err == nil && args.Apply {
			delete(h.buffers, file.Path)
		}
		return toolResult(b.String(), err)
	case "ldl_apply", "ldl_add", "ldl_update", "ldl_remove", "ldl_rename", "ldl_validate", "ldl_diff", "ldl_undo", "ldl_redo", "ldl_save", "ldl_discard":
		var args editArguments
		if err := dec.Decode(&args); err != nil {
			return nil, invalid
		}
		report, err := h.edit(ctx, strings.TrimPrefix(call.Name, "ldl_"), args)
		return toolResult(string(encode(report)), err)
	default:
		return nil, &rpcError{-32602, "unknown LDL tool"}
	}
}
