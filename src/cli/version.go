package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const releaseURL = "https://api.github.com/repos/DevPossible/LogicDefinitionLibrary/releases/latest"

var githubClient = &http.Client{
	Timeout: 10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func checkRelease(out io.Writer, installed string, client *http.Client) error {
	req, err := http.NewRequest(http.MethodGet, releaseURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ldl-cli")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("cannot check GitHub releases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub release check returned HTTP %d", resp.StatusCode)
	}
	var release struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || json.Unmarshal(data, &release) != nil {
		return fmt.Errorf("invalid GitHub release response")
	}
	latest, ok := strings.CutPrefix(release.Tag, "v")
	if !ok || !semver.MatchString(latest) || release.Draft || release.Prerelease {
		return fmt.Errorf("expected a stable vX.Y.Z GitHub release")
	}
	fmt.Fprintf(out, "Installed: %s\nLatest stable: %s\n", installed, latest)
	switch {
	case !semver.MatchString(installed):
		fmt.Fprintln(out, "Development build. Compare with the published release manually.")
	case installed == latest:
		fmt.Fprintln(out, "Up to date.")
	case newer(latest, installed):
		fmt.Fprintln(out, "Update available. Run npm install -g @devpossible/ldl@latest or verify the standalone download at https://github.com/DevPossible/LogicDefinitionLibrary/releases/latest")
		fmt.Fprintln(out, "Then run ldl update --skills to review project changes.")
	default:
		fmt.Fprintln(out, "Installed version is ahead of the latest stable release.")
	}
	return nil
}

func newer(a, b string) bool {
	left, right := strings.Split(a, "."), strings.Split(b, ".")
	for i, part := range left {
		if len(part) != len(right[i]) {
			return len(part) > len(right[i])
		}
		if part != right[i] {
			return part > right[i]
		}
	}
	return false
}
