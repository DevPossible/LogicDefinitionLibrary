package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

const consumerGovernance = "../../docs/examples/reviews.governance.ton"

func TestUnconditionalPolicyAndProvenance(t *testing.T) {
	path := draftFile(t)
	run(t, "", "update", path, "policy", "P001", "--applies-to", "always", "--rationale", "Avoid credential exposure.", "--source", "security handbook", "--links", "guides/privacy", "--links", "guides/passwords")
	text := run(t, "", "explain", "sales", "--governance", path, "--scope", "persistentStorage")
	var g governanceReport
	if err := json.Unmarshal([]byte(text), &g); err != nil {
		t.Fatal(err)
	}
	p := g.Policies["P001"]
	if p.Source != "security handbook" || p.Rationale != "Avoid credential exposure." || len(p.Links) != 2 {
		t.Fatal(p)
	}
	if match, unknown := (governanceRequest{Excluded: []string{"userInterfaces"}}).matches(p.AppliesTo); !match || unknown {
		t.Fatal("lost unconditional policy")
	}
	run(t, "", "update", path, "policy", "P001", "--clear-links", "--clear-source", "--clear-rationale")
	if strings.Contains(run(t, "", "read", path), "handbook") {
		t.Fatal("metadata still present")
	}
}

func TestGovernancePlan(t *testing.T) {
	args := []string{"plan", "--governance", consumerGovernance}
	raw := run(t, "", args...)
	if raw != run(t, "", args...) {
		t.Fatal("unstable plan")
	}
	var report struct {
		Target, ManifestSHA256 string
		Policies               map[string]struct {
			Origins  []struct{ Kind, ID, Set string }
			Evidence []struct{ Status, Case string }
			Requires []string
		}
		Guidance map[string]any
		Blockers []string
	}
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		t.Fatal(err)
	}
	audit := report.Policies["example/governance@1.0.0#P003"]
	local := report.Policies["example/review-team@1.0.0#R1"]
	if report.Target != "sales.reviews.editNote" || report.ManifestSHA256 != digest(read(t, consumerGovernance)) ||
		len(report.Policies) != 3 || len(audit.Origins) != 2 || audit.Origins[0].Kind != "organization" ||
		audit.Origins[1].Kind != "module" || len(local.Origins) != 1 || local.Origins[0].Kind != "definition" ||
		len(audit.Evidence) != 1 || audit.Evidence[0].Status != "declared" || audit.Evidence[0].Case != "auditEdit" ||
		len(audit.Requires) != 1 || audit.Requires[0] != "auditSystem" || len(report.Guidance) != 1 ||
		!strings.Contains(strings.Join(report.Blockers, " "), "missing evidence") {
		t.Fatal(raw)
	}
	run(t, "declared", "validate", "--governance", consumerGovernance)
}

func TestGovernancePlanFailures(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "consumer.ton")
	write(t, filepath.Join(dir, "governance.ldl.ton"), read(t, governanceExample))
	original := string(read(t, consumerGovernance))
	for _, tc := range []struct{ from, to, want string }{
		{digest(read(t, governanceExample)), strings.Repeat("0", 64), "SHA-256 mismatch"},
		{"inline = {\n    specVersion = \"1.0\"", "inline = {\n    specVersion = \"future\"", "unsupported LDL specVersion"},
		{"governance.ldl.ton", "../outside.ton", "unsafe path"},
		{"governance.ldl.ton", "missing.ton", "missing.ton"},
		{"1.0.0", "1.2.0", "identity mismatch"},
		{"example/review-team", "example/governance", "conflicting pins"},
		{"@1.0.0#sales", "@1.0.1#sales", "missing pinned"},
		{"#dataProtection", "#absent", "unknown set"},
		{"organization", "module", "out-of-order"},
		{"userInterfaces", "userEdits", "contradictory"},
		{"sales.reviews.editNote", "sales.reviews.summary", "final scope"},
		{"declared", "manual", "inconsistent"},
		{"#P003", "#P001", "unknown policy"},
		{"tenets = {}", "exceptions = [], tenets = {}", "unknown field"},
		{"tenets = {}", "tools = ['grant'], tenets = {}", "unknown field"},
		{"requires =", "requirez =", "unknown field"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			changed := strings.Replace(original, tc.from, tc.to, 1)
			if changed == original {
				t.Fatal("fixture mismatch")
			}
			write(t, path, []byte(changed))
			if got := run(t, tc.want, "plan", "--governance", path); got != "" {
				t.Fatal(got)
			}
		})
	}
	for _, tc := range []struct{ from, to, want string }{
		{"excluded = [\"userInterfaces\"]", "excluded = []", "unknown applicability"},
		{"requires =", "forbids =", "forbids auditSystem required by example/governance@1.0.0#P003"},
		{"resources = [\"auditSystem\"]", "resources = []", "missing resource auditSystem"},
	} {
		write(t, path, []byte(strings.Replace(original, tc.from, tc.to, 1)))
		run(t, tc.want, "validate", "--governance", path)
	}
	run(t, "without --manifest", "plan", "--manifest", "a", "--governance", path)
	run(t, "--governance", "validate", "--exceptions", "x")
}

func TestGovernanceConsumerReview(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "consumer.ton")
	review := filepath.Join(dir, "exception.ton")
	raw := strings.Replace(string(read(t, governanceExample)), `"Draft"`, `"Approved"`, 1)
	write(t, filepath.Join(dir, "governance.ldl.ton"), []byte(raw))
	var request governanceRequest
	if err := decode(read(t, consumerGovernance), &request); err != nil {
		t.Fatal(err)
	}
	request.Sources[0].SHA256 = digest([]byte(raw))
	request.Inline = nil
	request.Scopes[5].Sets = []string{}
	request.Evidence = []observation{
		{"example/governance@1.0.0#P003", "audit", "executed", "pass", "runner-1"},
		{"example/governance@1.0.0#P002", "retain", "manual", "pass", "review-2"},
	}
	write(t, path, encode(request))
	run(t, "", "validate", "--governance", path)
	request.Evidence[1].Result = "fail"
	write(t, path, encode(request))
	run(t, "manual fail", "validate", "--governance", path)
	request.Evidence = request.Evidence[:1]
	write(t, path, encode(request))
	run(t, "missing evidence", "validate", "--governance", path)
	ex := exceptionReview{SpecVersion: specUnkeyed, Format: "ldl-governance-exceptions-draft/1", Target: request.Target, ManifestSHA256: digest(read(t, path)),
		Exceptions: []exception{{"example/governance@1.0.0#P002", "Test data only", "consumer-reviewer"}}}
	write(t, review, encode(ex))
	args := []string{"--governance", path, "--exceptions", review}
	run(t, "", append([]string{"validate"}, args...)...)
	if report := run(t, "", append([]string{"plan"}, args...)...); !strings.Contains(report, "consumer-reviewer") || !strings.Contains(report, digest(read(t, review))) {
		t.Fatal(report)
	}
	ex.Exceptions = append(ex.Exceptions, ex.Exceptions[0])
	write(t, review, encode(ex))
	run(t, "duplicate exception", append([]string{"plan"}, args...)...)
	write(t, path, append(read(t, path), ' '))
	run(t, "does not match", append([]string{"plan"}, args...)...)
}
