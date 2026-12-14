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

func serveHTTP(out io.Writer, details serverDetails, version string) error {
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
		Handler:     mcpHandler(host, token, &mcpHost{files: details.Files}, version, stop),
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
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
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
		// Stateless transport. No session ID or handshake state is shared between clients.
		session := mcpSession{ready: true}
		response := session.respond(body, server, version)
		if response == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if response.Error != nil && (response.Error.Code == -32700 || response.Error.Code == -32600) {
			w.WriteHeader(http.StatusBadRequest)
		}
		_ = json.NewEncoder(w).Encode(response)
	}
}
