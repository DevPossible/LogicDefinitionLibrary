package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func TestSessionCancellation(t *testing.T) {
	path := draftFile(t)
	h := &mcpHost{files: []workspace.File{{Path: path}}}
	other := &mcpHost{}
	session := mcpSession{ready: true}
	input := []byte(`{"jsonrpc":"2.0","id":"edit","method":"tools/call","params":{"name":"ldl_remove","arguments":{"kind":"policy","id":"P003"}}}`)
	message := []byte(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"edit"}}`)
	ctx := context.Background()
	work := h.track(ctx, input)
	other.track(ctx, message).done()
	if work.ctx.Err() != nil {
		t.Fatal("other client cancelled the request")
	}
	h.track(ctx, message).done()
	if work.ctx.Err() == nil || session.respond(work, h, "test") != nil || h.buffers != nil {
		t.Fatal("cancelled edit was evaluated")
	}
	if _, ok := h.pending.Load(`"edit"`); ok {
		t.Fatal("request retained")
	}
	if res := session.respond(h.track(ctx, input), h, "test"); res == nil {
		t.Fatal("cancellation affected the next request")
	}
	var out bytes.Buffer
	if err := serveStdio(strings.NewReader("{\n{}\n"+string(message)+"\n"), &out, h, "test"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "-32700") || !strings.Contains(out.String(), "-32600") || strings.Count(out.String(), "\n") != 2 {
		t.Fatal(out.String())
	}
}

func TestRevisionPatches(t *testing.T) {
	for _, pair := range [][2]string{{"", "xyz"}, {"xyz", ""}, {"test", "test"}, {"café", "cafè"}, {"012345", "0567"}, {"東京", "Tokyo"}} {
		a, b := []byte(pair[0]), []byte(pair[1])
		next, reverse := delta(a, b).apply(a)
		restored, _ := reverse.apply(next)
		if !bytes.Equal(next, b) || !bytes.Equal(restored, a) {
			t.Fatal(pair)
		}
	}
	a := bytes.Repeat([]byte("a"), 1<<20)
	b := bytes.Clone(a)
	b[len(b)/2] = 'b'
	if patch := delta(a, b); len(patch.value) != 1 || cap(patch.value) > 64 {
		t.Fatal("history kept the document")
	}
}

func TestEditTranscript(t *testing.T) {
	file := filepath.Join(fixture(t), "discount.ldl.ton")
	files := []workspace.File{{Path: file}}
	h := &mcpHost{files: files}
	original := read(t, file)
	var c changeSet
	if err := decode([]byte(discountChanges), &c); err != nil {
		t.Fatal(err)
	}
	var preview bytes.Buffer
	if err := runCLI([]string{"apply", file, "--from", "-", "--dry-run"}, strings.NewReader(discountChanges), &preview, nil, "test"); err != nil {
		t.Fatal(err)
	}
	var cli, session fields
	if err := json.Unmarshal(preview.Bytes(), &cli); err != nil {
		t.Fatal(err)
	}
	args := fields{"operations": c.Operations}
	invokeTool(t, h, "apply", args, false)
	diff := invokeTool(t, h, "diff", fields{}, false)
	if err := json.Unmarshal([]byte(diff), &session); err != nil || !reflect.DeepEqual(cli["diff"], session["diff"]) {
		t.Fatal("diff mismatch", err)
	}
	invokeTool(t, h, "apply", args, true)
	if !bytes.Equal(read(t, file), original) {
		t.Fatal("failed transaction reached disk")
	}
	invokeTool(t, h, "save", fields{}, false)
	if digest(read(t, file)) != cli["newSha256"] {
		t.Fatal("unexpected saved digest")
	}
	h = &mcpHost{files: files}
	refs := invokeTool(t, h, "references", fields{"kind": "requirement", "id": "RQ3"}, false)
	if refs != run(t, "", "references", file, "requirement", "RQ3") || !strings.Contains(refs, "zeroCents") {
		t.Fatal(refs)
	}
	errMsg := invokeTool(t, h, "remove", fields{"kind": "requirement", "id": "RQ3"}, true)
	err := runCLI([]string{"remove", file, "requirement", "RQ3"}, strings.NewReader(""), &bytes.Buffer{}, nil, "test")
	if err == nil || errMsg != err.Error() {
		t.Fatal(err, errMsg)
	}
}
