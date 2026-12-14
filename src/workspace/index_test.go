package workspace

import (
	"reflect"
	"strings"
	"testing"
)

func TestIndex(t *testing.T) {
	a := &Document{File: File{Path: "a"}, Text: "abc" + strings.Repeat("棕", 200) + " needle", Nodes: []Node{
		{Kind: "case", ID: "a.tie", Key: "TC1", Names: []string{"A"}, Links: []string{"C"}, End: 3},
		{Kind: "case", ID: "b.tie", Key: "TC2", Names: []string{"B"}, Links: []string{"A", "missing"}, Start: 3, End: 610},
	}}
	b := &Document{File: File{Path: "b"}, Text: "def", Nodes: []Node{{Kind: "case", ID: "other", Key: "TC1", Names: []string{"C"}, Links: []string{"B"}, End: 3}}}
	var idx Index
	for _, d := range []*Document{a, b} {
		if err := idx.Put(d); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []Query{{Action: "unknown"}, {Action: "get"}, {Action: "get", ID: "tie"}, {Action: "get", ID: "TC1"}, {Action: "get", ID: "missing"}, {Action: "list", Limit: 101}, {Action: "search"}, {Action: "get", File: "other", ID: "TC1"}} {
		if _, err := idx.Query(q); err == nil {
			t.Fatalf("accepted %+v", q)
		}
	}
	page, err := idx.Query(Query{Action: "list", Limit: 1, Offset: 1})
	if err != nil || page.Total != 3 || *page.Next != 2 || page.Items[0].ID != "b.tie" || len(page.Unresolved) != 1 {
		t.Fatal(page, err)
	}
	page, err = idx.Query(Query{Action: "get", ID: "#TC1", File: "a"})
	if err != nil || page.Items[0].Excerpt != "abc" {
		t.Fatal(page, err)
	}
	page, err = idx.Query(Query{Action: "search", Text: "NEEDLE"})
	if err != nil || len(page.Items) != 1 || !page.Items[0].Truncated || !strings.Contains(page.Items[0].Excerpt, "needle") {
		t.Fatal(page, err)
	}
	q := Query{Action: "references", ID: "id:a.tie"}
	page, err = idx.Query(q)
	if err != nil || len(page.Items) != 1 || page.Items[0].Key != "TC2" {
		t.Fatal(page, err)
	}
	q.Action = "impact"
	page, err = idx.Query(q)
	if err != nil || len(page.Items) != 2 || len(page.Items[1].Via) != 2 {
		t.Fatal(page, err)
	}
	if err := idx.Put(&Document{File: File{Path: "a"}, Nodes: []Node{{End: 1}}}); err == nil {
		t.Fatal("bad range")
	}
	changed := &Document{File: b.File, Text: "ghi", Nodes: []Node{{Kind: "case", ID: "replaced", Names: []string{"D"}, Links: []string{"A"}, End: 3}}}
	if err := idx.Put(changed); err != nil {
		t.Fatal(err)
	}
	var full Index
	if err := full.Put(a); err != nil {
		t.Fatal(err)
	}
	if err := full.Put(changed); err != nil {
		t.Fatal(err)
	}
	updated, err := idx.Query(q)
	clean, other := full.Query(q)
	if err != nil || other != nil || !reflect.DeepEqual(updated, clean) {
		t.Fatal(updated, clean, err, other)
	}
}
