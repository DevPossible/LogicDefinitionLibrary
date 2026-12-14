package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"time"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

type serverDetails struct {
	PID       int              `json:"pid"`
	File      string           `json:"file,omitempty"`
	Files     []workspace.File `json:"files"`
	Protocol  string           `json:"protocolVersion"`
	Transport string           `json:"transport"`
	URL       string           `json:"url,omitempty"`
	TokenFile string           `json:"tokenFile,omitempty"`
	StopURL   string           `json:"stopUrl,omitempty"`
}

func serveMCP(in io.Reader, out io.Writer, args []string, version string) error {
	f := flag.NewFlagSet("mcp", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	var scope scopeOptions
	scope.flags(f)
	background := f.Bool("background", false, "launch an independent local server")
	stdio := f.Bool("stdio", false, "use stdin and stdout")
	if err := f.Parse(args); err != nil || f.NArg() != 0 || (*background && *stdio) {
		return fmt.Errorf("usage: ldl mcp (--file FILE ... | --folder DIR [--recursive] | --workspace FILE) [--read-only] [--background | --stdio]")
	}
	host, err := scope.host()
	if err != nil {
		return fmt.Errorf("usage: ldl mcp: %w", err)
	}
	files := host.files
	details := serverDetails{PID: os.Getpid(), Files: files, Protocol: mcpVersion}
	if len(files) == 1 {
		details.File = files[0].Path
	}
	switch {
	case *stdio:
		details.Transport = "stdio"
		if err := json.NewEncoder(os.Stderr).Encode(details); err != nil {
			return err
		}
		return serveStdio(in, out, host, version)
	case *background:
		return launchMCP(out, args, files)
	default:
		return serveHTTP(out, details, version, host)
	}
}

// The child binds its own port and writes one startup record after listen.
// Its stdin and stderr go to the null device, never the launcher's terminal.
func launchMCP(out io.Writer, args []string, files []workspace.File) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	childArgs := append([]string{"mcp"}, args...)
	cmd := exec.Command(exe, append(childArgs, "--background=false")...)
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
		if err != nil || details.PID != cmd.Process.Pid || details.URL == "" || !slices.Equal(details.Files, files) {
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
