package cli

import (
	"bufio"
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

const mcpVersion = "2025-06-18"
const maxRPCBytes = 1 << 20

type mcpSession struct {
	initialized, ready bool
}

func (s *mcpSession) respond(line []byte, host *mcpHost, version string) *rpcResponse {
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
		res.Result = map[string]any{"tools": host.tools()}
	case req.Method == "tools/call":
		res.Result, res.Error = host.call(req.Params)
	default:
		res.Error = &rpcError{-32601, "method not found"}
	}
	res.ID = req.ID
	return &res
}

func serveStdio(in io.Reader, out io.Writer, host *mcpHost, version string) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(nil, maxRPCBytes)
	encoder := json.NewEncoder(out)
	var session mcpSession
	for scanner.Scan() {
		if res := session.respond(scanner.Bytes(), host, version); res != nil {
			if err := encoder.Encode(res); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
