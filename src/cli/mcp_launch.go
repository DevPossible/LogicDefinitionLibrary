package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type serverDetails struct {
	PID       int    `json:"pid"`
	File      string `json:"file"`
	Protocol  string `json:"protocolVersion"`
	Transport string `json:"transport"`
	URL       string `json:"url,omitempty"`
	TokenFile string `json:"tokenFile,omitempty"`
	StopURL   string `json:"stopUrl,omitempty"`
}

func serveMCP(in io.Reader, out io.Writer, args []string, version string) error {
	f := flag.NewFlagSet("mcp", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	var path string
	f.Func("file", "draft path", func(v string) error {
		if path != "" || v == "" {
			return fmt.Errorf("expected one draft file")
		}
		path = v
		return nil
	})
	background := f.Bool("background", false, "launch an independent local server")
	stdio := f.Bool("stdio", false, "use stdin and stdout")
	if err := f.Parse(args); err != nil || path == "" || f.NArg() != 0 || (*background && *stdio) {
		return fmt.Errorf("usage: ldl mcp --file FILE [--background | --stdio]")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected regular draft file")
	}
	details := serverDetails{PID: os.Getpid(), File: path, Protocol: mcpVersion}
	switch {
	case *stdio:
		details.Transport = "stdio"
		if err := json.NewEncoder(os.Stderr).Encode(details); err != nil {
			return err
		}
		return serveStdio(in, out, path, version)
	case *background:
		return launchMCP(out, path)
	default:
		return serveHTTP(out, details, version)
	}
}

// The child binds its own port and writes one startup record after listen.
// Its stdin and stderr go to the null device, never the launcher's terminal.
func launchMCP(out io.Writer, path string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "mcp", "--file", path)
	detach(cmd)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	defer pipe.Close()
	if err := cmd.Start(); err != nil {
		return err
	}
	started := false
	defer func() {
		if !started {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	var details serverDetails
	result := make(chan error, 1)
	go func() { result <- json.NewDecoder(pipe).Decode(&details) }()
	select {
	case err := <-result:
		if err != nil || details.PID != cmd.Process.Pid || details.URL == "" || details.File != path {
			return fmt.Errorf("MCP startup failed, run without --background for diagnostics")
		}
	case <-time.After(10 * time.Second):
		return fmt.Errorf("MCP startup timed out")
	}
	if err := json.NewEncoder(out).Encode(details); err != nil {
		_ = os.Remove(details.TokenFile)
		return err
	}
	started = true
	return cmd.Process.Release()
}
