package cli

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func accessToken() (string, string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", "", err
	}
	file, err := os.CreateTemp(dir, "ldl-mcp-*.token")
	if err != nil {
		return "", "", err
	}
	token := rand.Text()
	_, err = file.WriteString(token)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(file.Name())
		return "", "", err
	}
	return token, file.Name(), nil
}

func serveHTTP(out io.Writer, details serverDetails, version string, template *mcpHost) error {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	token, file, err := accessToken()
	if err != nil {
		return err
	}
	defer os.Remove(file)
	host := listener.Addr().String()
	details.Transport = "streamable-http"
	details.URL = "http://" + host + "/mcp"
	details.StopURL = "http://" + host + "/stop"
	details.TokenFile = file

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := &http.Server{
		Handler:     mcpHandler(host, token, template, version, stop),
		ReadTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	if err := json.NewEncoder(out).Encode(details); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return server.Shutdown(timeout)
	}
}

func mcpHandler(host, token string, server *mcpHost, version string, stop func()) http.HandlerFunc {
	var mu sync.Mutex
	sessions := map[string]*mcpHost{}
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if r.Host != host || (origin != "" && origin != "http://"+host) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		sessionID := r.Header.Get("Mcp-Session-Id")
		if r.Method == http.MethodDelete && r.URL.Path == "/mcp" {
			mu.Lock()
			existing := sessions[sessionID]
			delete(sessions, sessionID)
			mu.Unlock()
			if existing == nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST, DELETE")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		switch r.URL.Path {
		case "/stop":
			w.WriteHeader(http.StatusAccepted)
			stop()
			return
		case "/mcp":
		default:
			http.NotFound(w, r)
			return
		}
		if v := r.Header.Get("MCP-Protocol-Version"); v != "" && v != mcpVersion {
			http.Error(w, "unsupported MCP protocol version", http.StatusBadRequest)
			return
		}
		if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
			w.WriteHeader(http.StatusUnsupportedMediaType)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRPCBytes))
		if err != nil {
			http.Error(w, "invalid or oversized request", http.StatusBadRequest)
			return
		}
		// Each initialized client owns its buffers. Stateless requests can
		// query or explicitly reissue, but cannot create a shared edit buffer.
		var request rpcRequest
		_ = json.Unmarshal(body, &request)
		client := server
		if sessionID != "" {
			mu.Lock()
			client = sessions[sessionID]
			mu.Unlock()
			if client == nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if request.Method == "initialize" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		} else if request.Method == "tools/call" {
			var tool struct{ Name string }
			_ = json.Unmarshal(request.Params, &tool)
			switch tool.Name {
			case "ldl_files", "ldl_get", "ldl_list", "ldl_search", "ldl_references", "ldl_impact", "ldl_validate", "ldl_reissue_keys":
			default:
				http.Error(w, "initialize and send Mcp-Session-Id for editing", http.StatusBadRequest)
				return
			}
		}
		session := mcpSession{ready: true}
		work := rpcWork{r.Context(), body, func() {}}
		if sessionID != "" {
			work = client.track(r.Context(), body)
		}
		response := session.respond(work, client, version)
		if response == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		if request.Method == "initialize" && response.Error == nil {
			mu.Lock()
			if len(sessions) >= 128 {
				mu.Unlock()
				http.Error(w, "too many active sessions", http.StatusServiceUnavailable)
				return
			}
			id := rand.Text()
			sessions[id] = &mcpHost{files: server.files[:len(server.files):len(server.files)], creation: server.creation}
			mu.Unlock()
			w.Header().Set("Mcp-Session-Id", id)
		}
		w.Header().Set("Content-Type", "application/json")
		if response.Error != nil && (response.Error.Code == -32700 || response.Error.Code == -32600) {
			w.WriteHeader(http.StatusBadRequest)
		}
		_ = json.NewEncoder(w).Encode(response)
	}
}
