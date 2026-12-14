package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

type mcpHost struct {
	mu      sync.Mutex
	files   []workspace.File
	idx     workspace.Index
	indexed map[string]string
}

func (h *mcpHost) refresh() error {
	if h.indexed == nil {
		h.indexed = map[string]string{}
	}
	for _, file := range h.files {
		if err := file.Check(); err != nil {
			return err
		}
		data, err := os.ReadFile(file.Path)
		if err != nil {
			return err
		}
		rev := digest(data)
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
	list := []fields{tool("files", "List paths and permissions in this host's fixed scope.", fields{})}
	for _, name := range []string{"list", "get", "search", "references", "impact"} {
		props := fields{"file": file, "kind": str, "limit": fields{"type": "integer", "minimum": 1, "maximum": 100}, "offset": fields{"type": "integer", "minimum": 0}}
		var required []string
		switch name {
		case "list":
		case "search":
			props["text"] = str
			required = []string{"text"}
		default:
			props["id"] = str
			required = []string{"id"}
		}
		list = append(list, tool(name, "Query the workspace by "+name+". Use qualified IDs or a local key. Returns a bounded page.", props, required...))
	}
	list = append(list, tool("reissue_keys", "Preview new keys and local references. Apply immediately only with the reviewed SHA-256.", fields{
		"file": file, "apply": fields{"type": "boolean"}, "ifSha256": fields{"type": "string", "pattern": "^[0-9a-f]{64}$"},
	}))
	return list
}

func toolResult(message string, err error) (any, *rpcError) {
	if err != nil {
		message = err.Error()
	}
	return fields{"isError": err != nil, "content": []fields{{"type": "text", "text": message}}}, nil
}

func (h *mcpHost) call(params json.RawMessage) (any, *rpcError) {
	h.mu.Lock()
	defer h.mu.Unlock()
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
	case "ldl_files":
		if err := dec.Decode(&struct{}{}); err != nil {
			return nil, invalid
		}
		return toolResult(string(encode(h.files)), nil)
	case "ldl_get", "ldl_list", "ldl_search", "ldl_references", "ldl_impact":
		var q workspace.Query
		if err := dec.Decode(&q); err != nil {
			return nil, invalid
		}
		q.Action = strings.TrimPrefix(call.Name, "ldl_")
		if err := h.refresh(); err != nil {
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
		if err := file.Check(); err != nil {
			return toolResult("", err)
		}
		var b bytes.Buffer
		err = runEdit(&b, file.Path, editOptions{action: "reissue-keys", preview: !args.Apply, expected: args.Expected})
		return toolResult(b.String(), err)
	default:
		return nil, &rpcError{-32602, "unknown LDL tool"}
	}
}
