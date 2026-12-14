package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

const reissueTool = "ldl_reissue_keys"

func keyTool() map[string]any {
	return map[string]any{
		"name":        reissueTool,
		"description": "Preview new keys and local reference changes in the bound draft. Apply only with the reviewed SHA-256.",
		"inputSchema": map[string]any{"type": "object", "additionalProperties": false,
			"properties": map[string]any{
				"apply":    map[string]string{"type": "boolean"},
				"ifSha256": map[string]string{"type": "string", "pattern": "^[0-9a-f]{64}$"},
			}},
	}
}

// The file is fixed by the host. No tool argument can select another path.
func callKeyTool(path string, params json.RawMessage) (any, *rpcError) {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil || call.Name != reissueTool {
		return nil, &rpcError{-32602, "expected ldl_reissue_keys"}
	}
	var args struct {
		Apply    bool   `json:"apply"`
		Expected string `json:"ifSha256"`
	}
	if len(call.Arguments) > 0 {
		d := json.NewDecoder(bytes.NewReader(call.Arguments))
		d.DisallowUnknownFields()
		if err := d.Decode(&args); err != nil {
			return nil, &rpcError{-32602, "invalid reissue arguments"}
		}
	}
	var b bytes.Buffer
	err := runEdit(&b, path, editOptions{action: "reissue-keys", preview: !args.Apply, expected: args.Expected})
	message := b.String()
	if err != nil {
		message = err.Error()
	}
	return map[string]any{"isError": err != nil, "content": []map[string]string{{"type": "text", "text": message}}}, nil
}

const mcpVersion = "2025-06-18"
const maxRPCBytes = 1 << 20

type mcpSession struct {
	initialized, ready bool
}

func (s *mcpSession) respond(line []byte, path, version string) *rpcResponse {
	var req rpcRequest
	res := rpcResponse{JSONRPC: "2.0"}
	switch {
	case !json.Valid(line):
		res.Error = &rpcError{-32700, "parse error"}
	case json.Unmarshal(line, &req) != nil || req.JSONRPC != "2.0" || req.Method == "":
		res.Error = &rpcError{-32600, "invalid request"}
	case len(req.ID) == 0:
		if s.initialized && req.Method == "notifications/initialized" {
			s.ready = true
		}
		return nil
	case req.Method == "initialize" && !s.initialized:
		var init struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if json.Unmarshal(req.Params, &init) != nil || init.ProtocolVersion == "" {
			res.Error = &rpcError{-32602, "expected protocolVersion"}
			break
		}
		s.initialized = true
		res.Result = map[string]any{"protocolVersion": mcpVersion, "serverInfo": map[string]string{"name": "ldl", "version": version}, "capabilities": map[string]any{"tools": map[string]bool{"listChanged": false}}}
	case req.Method == "ping":
		res.Result = struct{}{}
	case !s.ready:
		res.Error = &rpcError{-32600, "initialize the server first"}
	case req.Method == "tools/list":
		res.Result = map[string]any{"tools": []any{keyTool()}}
	case req.Method == "tools/call":
		res.Result, res.Error = callKeyTool(path, req.Params)
	default:
		res.Error = &rpcError{-32601, "method not found"}
	}
	res.ID = req.ID
	return &res
}

func serveStdio(in io.Reader, out io.Writer, path, version string) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(nil, maxRPCBytes)
	encoder := json.NewEncoder(out)
	var session mcpSession
	for scanner.Scan() {
		if res := session.respond(scanner.Bytes(), path, version); res != nil {
			if err := encoder.Encode(res); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
