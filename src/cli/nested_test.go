package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func nestedFixture(t *testing.T, id string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), id+".ton")
	write(t, path, read(t, "../../docs/examples/"+id+".ton"))
	return path
}

func TestNestedFunction(t *testing.T) {
	file := nestedFixture(t, "reviews.ldl")
	run(t, "", "add", file, "function", "greeting", "--owner", "sales.reviews", "--operation", "greeting(id) -> string", "--before", "FN1")
	run(t, "", "add", file, "requirement", "G1", "--owner", "sales.reviews.greeting", "--text", "Greet this ID.", "--case-id", "greet", "--arg-string", "A", "--result-string", "Hello A")
	run(t, "", "update", file, "case", "greet", "--owner", "sales.reviews.greeting", "--scenario", "Use the supplied ID.")
	run(t, "", "rename", file, "function", "sales.reviews.greeting", "welcome")
	page := queryPage(t, "get", file, "function", "sales.reviews.welcome")
	if page.Items[0].Key == "FN1" || !strings.Contains(page.Items[0].Excerpt, "welcome(id)") || !strings.Contains(page.Items[0].Excerpt, "#RQ") {
		t.Fatal(page)
	}
	run(t, "dangling", "remove", file, "requirement", "sales.reviews.welcome.G1")
	run(t, "", "remove", file, "function", page.Items[0].Key)
	run(t, "", "get", file, "function", "FN1")
	run(t, "", "rename", file, "function", "FN2", "message")
	if !strings.Contains(run(t, "", "get", file, "process", "summary"), "message") {
		t.Fatal("lost call")
	}
	run(t, "", "update", file, "access", "AX1", "--columns", "id", "--columns", "note")
	run(t, "", "add", file, "access", "audit", "--owner", "sales.reviews.summary", "--resource", "db", "--operation", "log")
	run(t, "", "remove", file, "access", "sales.reviews.summary.audit")
	run(t, "author schema", "rename", file, "module", "MD1", "newReviews")
	run(t, "", "rename", file, "domain", "DM1", "sales2")
	run(t, "", "get", file, "function", "sales2.reviews.message")
}

func TestNestedApplication(t *testing.T) {
	file := nestedFixture(t, "dashboard.application")
	run(t, "", "update", file, "surface", "review", "--purpose", "Find the latest review.", "--actors", "manager", "--actors", "reviewer")
	run(t, "", "update", file, "action", "AC1", "--intent", "Sign in.")
	run(t, "", "rename", file, "target", "browser", "web")
	run(t, "", "rename", file, "interface", "summaryApi", "reviewApi")
	run(t, "", "rename", file, "journey", "offline", "unavailable")
	run(t, "", "update", file, "library", "LB1", "--version", "2.0.0")
	for _, want := range []string{"Find the latest review.", "manager", "Sign in.", `target = "web"`, `uses = "reviewApi"`, `journey = "unavailable"`, "2.0.0"} {
		if !bytes.Contains(read(t, file), []byte(want)) {
			t.Fatal(want)
		}
	}
	run(t, "", "add", file, "target", "batch", "--roots", "sales.reviews.summary")
	run(t, "", "remove", file, "target", "batch")
}

func TestNestedWorkflowAndScope(t *testing.T) {
	file := nestedFixture(t, "checkout.ldl")
	run(t, "", "rename", file, "step", "checkout.approval.approve", "accept")
	run(t, "", "update", file, "workflow", "WF1", "--terminal", "Approved", "--terminal", "Denied")
	run(t, "", "update", file, "event", "EV1", "--version", "2")
	run(t, "", "update", file, "resource", "RS1", "--revision", "2")
	run(t, "", "add", file, "type", "Distance", "--base", "integer", "--unit", "metres", "--min", "0")
	run(t, "", "add", file, "module", "billing", "--description", "Billing rules")
	run(t, "", "add", file, "process", "quote", "--owner", "checkout.billing", "--operation", "quote() -> integer")
	run(t, "ambiguous", "get", file, "process", "quote")
	run(t, "expected one", "update", file, "process", "quote", "--operation", "quote() -> integer")
	run(t, "", "update", file, "process", "checkout.billing.quote", "--operation", "quote(id) -> integer")
	run(t, "", "rename", file, "module", "billing", "invoicing")
	run(t, "", "get", file, "process", "checkout.invoicing.quote")
	run(t, "", "update", file, "dependency", "DP1", "--version", "2.0.0")
	run(t, "", "get", file, "step", "checkout.approval.accept")
}

func TestNestedAcceptanceAndManifests(t *testing.T) {
	file := nestedFixture(t, "tasks.acceptance")
	run(t, "", "rename", file, "constraint", "C1", "hasText")
	run(t, "", "update", file, "validation", "V1", "--failure-stop", "true", "--failure-error", "EMPTY")
	run(t, "", "update", file, "evidence", "E1", "--reason", "Review again.")
	run(t, "", "rename", file, "step", "duplicates.blank", "invalid")
	run(t, "", "rename", file, "requirement", "R2", "selected")
	run(t, "", "get", file, "validation", "V1")
	if !bytes.Contains(read(t, file), []byte(`step = "invalid"`)) {
		t.Fatal("evidence lost")
	}
	file = nestedFixture(t, "consumer")
	run(t, "", "update", file, "binding", "sales.ordersDb", "--revision", "2")
	run(t, "", "update", file, "access", "AX1", "--columns", "id")
	file = filepath.Join(fixture(t), "ldl.ton")
	run(t, "", "update", file, "source", "example/round", "--version", "1.0.0")
	run(t, "", "plan", "--manifest", file)
}

func TestNestedTypedSession(t *testing.T) {
	file := nestedFixture(t, "reviews.ldl")
	h := &mcpHost{files: []workspace.File{{Path: file}}}
	original := read(t, file)
	args := fields{"operations": []fields{
		{"action": "add", "kind": "resource", "id": "audit", "owner": "sales", "properties": fields{"type": "log", "revision": 2}},
		{"action": "add", "kind": "function", "id": "other", "owner": "MD1", "properties": fields{"operation": "other(id) -> string", "calls": []string{"label"}}},
	}}
	invokeTool(t, h, "apply", args, false)
	invokeTool(t, h, "save", fields{}, false)
	var doc struct{ EntityKeys entityKeys }
	if err := json.Unmarshal([]byte(run(t, "", "read", file)), &doc); err != nil || doc.EntityKeys.keyFor("function", "sales.reviews.other") == "" {
		t.Fatal(err, doc)
	}
	if bytes.Equal(original, read(t, file)) {
		t.Fatal("no changes")
	}
}

func TestNestedReferencesAndGuards(t *testing.T) {
	file := nestedFixture(t, "reviews.ldl")
	before := read(t, file)
	run(t, "unresolved local", "remove", file, "function", "sales.reviews.note")
	run(t, "expected --operation", "add", file, "function", "newName", "--owner", "sales.reviews", "--operation", "different() -> string")
	run(t, "unresolved local", "update", file, "process", "summary", "--calls", "typo")
	if !bytes.Equal(before, read(t, file)) {
		t.Fatal("failed edits reached disk")
	}
	run(t, "", "update", file, "process", "summary", "--calls", "label")
	run(t, "", "remove", file, "function", "sales.reviews.note")
	run(t, "", "read", file)
}

func TestDependencyAndCallEditing(t *testing.T) {
	file := filepath.Join(fixture(t), "discount.ldl.ton")
	run(t, "", "rename", file, "dependency", "DP1", "money")
	if !bytes.Contains(read(t, file), []byte("money.nearest")) {
		t.Fatal("call alias not rewritten")
	}
	run(t, "unresolved local", "remove", file, "dependency", "money")
	run(t, "", "update", file, "operation", "OP1", "--clear-calls")
	run(t, "", "remove", file, "dependency", "money")
	run(t, "", "add", file, "dependency", "newRound", "--library-id", "example/round", "--version", "1.0.0")
	run(t, "", "update", file, "operation", "OP1", "--calls", "newRound.nearest")
	var l library
	if err := decode(read(t, file), &l); err != nil || l.Keys["DP2"] != "dependency/newRound" || l.Keys["DP1"] != "-" {
		t.Fatal(err, l.Keys)
	}
}
