package workspace

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// A node keeps byte offsets into an immutable source revision. Aliases and
// references are resolved only within the files selected by the host.
type Node struct {
	Qualified string   `json:"qualified,omitempty"`
	Edge      *Edge    `json:"edge,omitempty"`
	Kind      string   `json:"kind"`
	ID        string   `json:"id"`
	Key       string   `json:"key,omitempty"`
	Start     int      `json:"start"`
	End       int      `json:"end"`
	Line      int      `json:"line"`
	Names     []string `json:"-"`
	Links     []string `json:"-"`
}

type Document struct {
	File
	SHA256 string
	Format string
	Text   string
	Nodes  []Node
}

type Query struct {
	Incoming bool   `json:"incoming,omitempty"`
	Action   string `json:"-"`
	File     string `json:"file,omitempty"`
	Kind     string `json:"kind,omitempty"`
	ID       string `json:"id,omitempty"`
	Text     string `json:"text,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Offset   int    `json:"offset,omitempty"`
}

type Match struct {
	ViaRelations []string `json:"viaRelations,omitempty"`
	Node
	File
	SHA256    string   `json:"sha256"`
	Format    string   `json:"format"`
	Excerpt   string   `json:"excerpt,omitempty"`
	Truncated bool     `json:"truncated,omitempty"`
	Via       []string `json:"via,omitempty"`
}

type Page struct {
	Total      int      `json:"total"`
	Next       *int     `json:"nextOffset,omitempty"`
	Items      []Match  `json:"items"`
	Unresolved []string `json:"unresolved,omitempty"`
}

type nodeRef struct {
	doc  *Document
	node *Node
}

func (n nodeRef) label() string  { return n.doc.Path + "#" + n.node.Kind + "/" + n.node.ID }
func (n nodeRef) source() string { return n.doc.Text[n.node.Start:n.node.End] }

// Reverse lookups use symbolic names so replacing one document never
// invalidates cached nodes in other documents.
type Index struct {
	docs     map[string]*Document
	targets  map[string][]nodeRef
	incoming map[string][]nodeRef
}

func (idx *Index) Put(d *Document) error {
	if idx.docs == nil {
		idx.docs = map[string]*Document{}
		idx.targets = map[string][]nodeRef{}
		idx.incoming = map[string][]nodeRef{}
	}
	seen := map[string]bool{}
	for _, n := range d.Nodes {
		address := n.Kind + "/" + n.ID
		if n.Start < 0 || n.Start > n.End || n.End > len(d.Text) || seen[address] {
			return fmt.Errorf("invalid or duplicate workspace entry %s", address)
		}
		seen[address] = true
	}
	if prior := idx.docs[d.Path]; prior != nil {
		for _, n := range prior.Nodes {
			removeLinks(idx.targets, n.Names, prior)
			removeLinks(idx.incoming, n.Links, prior)
		}
	}
	idx.docs[d.Path] = d
	for i := range d.Nodes {
		ref := nodeRef{d, &d.Nodes[i]}
		for _, k := range ref.node.Names {
			idx.targets[k] = append(idx.targets[k], ref)
		}
		for _, k := range ref.node.Links {
			idx.incoming[k] = append(idx.incoming[k], ref)
		}
	}
	return nil
}

func removeLinks(index map[string][]nodeRef, keys []string, old *Document) {
	for _, key := range keys {
		left := slices.DeleteFunc(index[key], func(n nodeRef) bool { return n.doc == old })
		if len(left) == 0 {
			delete(index, key)
		} else {
			index[key] = left
		}
	}
}

func matchID(n *Node, selector string) bool {
	if id, ok := strings.CutPrefix(selector, "id:"); ok {
		return id == n.ID
	}
	if key, ok := strings.CutPrefix(selector, "#"); ok {
		return key != "" && key == n.Key
	}
	return selector == n.Qualified || selector == n.ID || strings.HasSuffix(n.ID, "."+selector) || (selector != "" && n.Key == selector)
}

type Edge struct {
	From     string `json:"from"`
	Relation string `json:"relation"`
	To       string `json:"to"`
}

type adjacency map[nodeRef]map[nodeRef]string

func (idx *Index) relationships(incoming bool) (adjacency, error) {
	edges := adjacency{}
	for _, d := range idx.docs {
		for _, node := range d.Nodes {
			e := node.Edge
			if e == nil {
				continue
			}
			for _, key := range []string{e.From, e.To} {
				switch len(idx.targets[key]) {
				case 0:
					return nil, fmt.Errorf("%s: unresolved endpoint %s", node.ID, key)
				case 1:
				default:
					return nil, fmt.Errorf("%s: ambiguous endpoint %s", node.ID, key)
				}
			}
			a, b := idx.targets[e.From][0], idx.targets[e.To][0]
			if incoming {
				a, b = b, a
			}
			if edges[a] == nil {
				edges[a] = map[nodeRef]string{}
			}
			if edges[a][b] != "" {
				return nil, fmt.Errorf("duplicate relationship %s to %s", e.From, e.To)
			}
			edges[a][b] = e.Relation
		}
	}
	return edges, nil
}

func (idx *Index) dependents(root nodeRef, transitive bool, edges adjacency) ([]nodeRef, map[nodeRef]nodeRef, error) {
	via := map[nodeRef]nodeRef{root: {}}
	queue := []nodeRef{root}
	for i := 0; i < len(queue); i++ {
		cur := queue[i]
		var next []nodeRef
		for n := range edges[cur] {
			next = append(next, n)
		}
		for _, name := range cur.node.Names {
			if len(idx.incoming[name]) > 0 && len(idx.targets[name]) > 1 {
				return nil, nil, fmt.Errorf("ambiguous reference %s", name)
			}
			next = append(next, idx.incoming[name]...)
		}
		slices.SortFunc(next, compareNodes)
		for _, n := range next {
			if _, ok := via[n]; ok {
				continue
			}
			via[n] = cur
			queue = append(queue, n)
		}
		if !transitive {
			break
		}
	}
	return queue[1:], via, nil
}

func compareNodes(a, b nodeRef) int {
	if a.doc.Path != b.doc.Path {
		return strings.Compare(a.doc.Path, b.doc.Path)
	}
	if a.node.Start != b.node.Start {
		return a.node.Start - b.node.Start
	}
	return strings.Compare(a.label(), b.label())
}

// Query returns a bounded page. Traversals use shortest paths and stop at
// cycles. A search hit includes a window around the matching text.
func (idx *Index) Query(q Query) (Page, error) {
	page := Page{Items: []Match{}}
	if q.Limit == 0 {
		q.Limit = 25
	}
	if q.Limit < 1 || q.Limit > 100 || q.Offset < 0 {
		return page, fmt.Errorf("limit must be 1..100 and offset nonnegative")
	}
	one := false
	switch q.Action {
	case "list":
	case "links":
		q.Kind = "relationship"
	case "search":
		if strings.TrimSpace(q.Text) == "" {
			return page, fmt.Errorf("missing search text")
		}
	case "get", "references", "impact":
		one = true
		if q.ID == "" {
			return page, fmt.Errorf("missing entity ID or key")
		}
	default:
		return page, fmt.Errorf("unknown query %q", q.Action)
	}
	if q.File != "" {
		var files []File
		for _, d := range idx.docs {
			files = append(files, d.File)
		}
		f, err := Select(files, q.File)
		if err != nil {
			return page, err
		}
		q.File = f.Path
	}
	var found []nodeRef
	var edges adjacency
	if q.Action == "references" || q.Action == "impact" || q.Action == "links" {
		var err error
		edges, err = idx.relationships(q.Action == "references" || q.Incoming)
		if err != nil {
			return page, err
		}
	}
	needle := strings.ToLower(q.Text)
	for _, d := range idx.docs {
		if q.File != "" && q.File != d.Path {
			continue
		}
		for i := range d.Nodes {
			n := &d.Nodes[i]
			if q.Kind != "" && q.Kind != n.Kind || one && !matchID(n, q.ID) {
				continue
			}
			ref := nodeRef{d, n}
			if needle != "" && !strings.Contains(strings.ToLower(n.ID+" "+n.Key), needle) && !strings.Contains(strings.ToLower(ref.source()), needle) {
				continue
			}
			found = append(found, ref)
		}
	}
	slices.SortFunc(found, compareNodes)
	var via map[nodeRef]nodeRef
	if one {
		if len(found) == 0 {
			return page, fmt.Errorf("unknown entity %q", q.ID)
		}
		if len(found) > 1 {
			return page, fmt.Errorf("ambiguous entity %q at %s and %s; qualify the owner, kind or file", q.ID, found[0].label(), found[1].label())
		}
		if q.Action != "get" {
			var err error
			found, via, err = idx.dependents(found[0], q.Action == "impact", edges)
			if err != nil {
				return page, err
			}
		}
	}
	page.Total = len(found)
	start := min(q.Offset, page.Total)
	end := min(start+q.Limit, page.Total)
	if end < page.Total {
		page.Next = &end
	}
	for _, ref := range found[start:end] {
		m := Match{Node: *ref.node, File: ref.doc.File, SHA256: ref.doc.SHA256, Format: ref.doc.Format}
		// Materialize paths only for this page. A chain of N dependencies
		// otherwise keeps N*(N-1)/2 labels alive during traversal.
		for child, parent := ref, via[ref]; parent.node != nil; child, parent = parent, via[parent] {
			m.Via = append(m.Via, parent.label())
			if len(edges) > 0 {
				relation := edges[parent][child]
				if relation == "" {
					relation = "reference"
				}
				m.ViaRelations = append(m.ViaRelations, relation)
			}
		}
		slices.Reverse(m.Via)
		slices.Reverse(m.ViaRelations)
		if q.Action != "list" {
			size := 256
			if q.Action == "get" {
				size = 8192
			}
			s := ref.source()
			pos := 0
			if needle != "" {
				pos = max(0, strings.Index(strings.ToLower(s), needle)-64)
			}
			pos = min(pos, len(s))
			for pos > 0 && pos < len(s) && !utf8.RuneStart(s[pos]) {
				pos--
			}
			last := min(pos+size, len(s))
			for last < len(s) && !utf8.RuneStart(s[last]) {
				last--
			}
			m.Excerpt = s[pos:last]
			m.Truncated = pos > 0 || last < len(s)
		}
		page.Items = append(page.Items, m)
	}
	var missing []string
	for k := range idx.incoming {
		if len(idx.targets[k]) == 0 {
			missing = append(missing, k)
		}
	}
	slices.Sort(missing)
	page.Unresolved = missing[:min(25, len(missing))]
	return page, nil
}
