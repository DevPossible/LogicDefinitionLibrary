package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/DevPossible/LogicDefinitionLibrary/src/workspace"
)

func queryCommand(out io.Writer, action string, args []string) error {
	var o scopeOptions
	q := workspace.Query{Action: action}
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	o.flags(f)
	if action == "impact" {
		f.BoolVar(&q.Incoming, "incoming", false, "trace incoming typed relationships")
	}
	f.StringVar(&q.Kind, "kind", "", "entity kind")
	f.StringVar(&q.File, "document", "", "limit the starting point to a workspace file")
	f.IntVar(&q.Limit, "limit", 25, "page size (1..100)")
	f.IntVar(&q.Offset, "offset", 0, "first result, starting at zero")
	// Allow scope options before or after the positional query.
	var pos []string
	for len(args) > 0 {
		if err := f.Parse(args); err != nil {
			return err
		}
		args = f.Args()
		if len(args) == 0 {
			break
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
	if len(o.Files) == 0 && o.Folder == "" && o.manifest == "" && len(pos) > 0 {
		o.Files = pos[:1]
		pos = pos[1:]
	}
	switch {
	case (action == "list" || action == "links") && len(pos) == 0:
	case action == "search" && len(pos) == 1:
		q.Text = pos[0]
	case action != "search" && action != "list" && len(pos) == 1:
		q.ID = pos[0]
	case action != "search" && action != "list" && len(pos) == 2 && q.Kind == "":
		q.Kind, q.ID = pos[0], pos[1]
	default:
		return fmt.Errorf("invalid %s arguments, see ldl help", action)
	}
	files, err := o.discover()
	if err != nil {
		return err
	}
	var idx workspace.Index
	for _, file := range files {
		data, err := os.ReadFile(file.Path)
		if err != nil {
			return err
		}
		if err := indexFile(&idx, file, data); err != nil {
			return fmt.Errorf("%s: %w", file.Path, err)
		}
	}
	page, err := idx.Query(q)
	if err != nil {
		return err
	}
	_, err = out.Write(encode(page))
	return err
}

func stringField(obj map[string]any, k string) string {
	v, _ := obj[k].(string)
	return v
}

func indexFile(idx *workspace.Index, file workspace.File, data []byte) error {
	raw, err := readTON(data)
	if err != nil {
		return err
	}
	return indexProjection(idx, file, data, raw)
}

func indexProjection(idx *workspace.Index, file workspace.File, data, raw []byte) error {
	var root map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&root); err != nil {
		return err
	}
	d := &workspace.Document{File: file, SHA256: digest(data), Format: stringField(root, "format"), Text: string(data)}
	if status := stringField(root, "status"); status != "" && status != "Draft" || d.Format == "ldl-adoption-draft/1" {
		d.ReadOnly = true
	}
	keys := map[string]string{}
	bindings, _ := root["entityKeys"].(map[string]any)
	for key, v := range bindings {
		if address, ok := v.(string); ok {
			keys[address] = key
		}
	}
	docID := documentIdentity(root)
	aliases := map[string]string{}
	deps, _ := root["dependencies"].([]any)
	for _, dep := range deps {
		item, _ := dep.(map[string]any)
		aliases[stringField(item, "as")] = stringField(item, "id") + "@" + stringField(item, "version")
	}
	local := file.Path + "#"
	line, prev := 1, 0
	c := catalog{visit: func(kind, id string, value any, start, end int) {
		line += strings.Count(d.Text[prev:start], "\n")
		prev = start
		n := workspace.Node{Kind: kind, ID: id, Start: start, End: end, Line: line, Key: keys[kind+"/"+id]}
		n.Names = []string{local + kind + "/" + id}
		if docID != "" && docID != "@" {
			n.Qualified = docID + "#" + kind + "/" + id
			n.Names = append(n.Names, n.Qualified)
		}
		if n.Key != "" {
			n.Names = append(n.Names, local+"#"+n.Key)
		}
		attr, _ := value.(map[string]any)
		parent := ""
		if i := strings.LastIndexByte(id, '.'); i >= 0 {
			parent = id[:i+1]
		}
		switch kind {
		case "relationship":
			n.Edge = &workspace.Edge{From: stringField(attr, "from"), Relation: stringField(attr, "relation"), To: stringField(attr, "to")}
		case "operation":
			name, _, _ := strings.Cut(stringField(root, "operation"), "(")
			n.Names = append(n.Names, docID+"#"+name, local+"call/"+name)
			attr = root
		case "domain", "module", "function", "process", "workflow", "event", "type", "resource", "step":
			n.Names = append(n.Names, local+"call/"+id, "external/"+id, docID+"#"+id)
		case "tenet", "doctrine", "policy", "guidance", "decision", "set":
			n.Names = append(n.Names, local+"member/"+id, docID+"#"+id)
		case "case":
			if parent != "" {
				n.Names = append(n.Names, "external/"+id)
			}
		}
		link := func(v string) {
			if v != "" && !slices.Contains(n.Links, v) {
				n.Links = append(n.Links, v)
			}
		}
		add := func(field, v string) {
			if v == "" {
				return
			}
			if strings.HasPrefix(v, "#") {
				if _, ok := bindings[v[1:]]; ok {
					link(local + v)
				} else {
					link(local + "call/" + v[1:])
				}
				return
			}
			switch field {
			case "member", "decisions", "supersedes", "amends", "clarifies", "dependsOn":
				link(local + "member/" + v)
			case "rule":
				link(local + "requirement/" + parent + v)
			case "calls", "emits":
				alias, name, qualified := strings.Cut(v, ".")
				if dep, ok := aliases[alias]; ok && qualified {
					link(local + "dependency/" + alias)
					link(dep + "#" + name)
				} else {
					owner := parent
					if kind == "step" {
						owner = outerOwner(parent)
					}
					link(local + "call/" + owner + v)
				}
			case "roots", "case", "operation":
				if strings.Contains(v, "#") {
					link(v)
				} else {
					link("external/" + v)
				}
			case "constraint", "journey", "surface", "after", "from", "to", "target", "uses":
				target := map[string]string{"constraint": "constraint", "journey": "journey", "surface": "surface", "after": "case", "from": "target", "to": "target", "target": "target", "uses": "interface"}[field]
				if field == "after" {
					v = parent + v
				}
				link(local + target + "/" + v)
			}
		}
		collect := func(field string, v any) {
			if s, ok := v.(string); ok {
				add(field, s)
			}
			if items, ok := v.([]any); ok {
				for _, it := range items {
					if s, ok := it.(string); ok {
						add(field, s)
					}
				}
			}
		}
		switch kind {
		case "set":
			collect("member", value)
		case "scenario":
			if replacement := stringField(attr, "replacement"); replacement != "" {
				link(local + "scenario/" + replacement)
			}
		case "case":
			collect("rule", attr["rule"])
			collect("source", attr["source"])
			collect("after", attr["after"])
		case "doctrine", "tenet":
			collect("decisions", attr["decisions"])
			if next := stringField(attr, "replacement"); next != "" {
				link(local + kind + "/" + next)
			}
		case "policy":
			collect("decisions", attr["decisions"])
		case "decision":
			for _, k := range []string{"supersedes", "amends", "clarifies", "dependsOn"} {
				collect(k, attr[k])
			}
		case "validation":
			collect("constraint", attr["constraint"])
		case "interface":
			for _, k := range []string{"from", "to", "operation"} {
				collect(k, attr[k])
			}
		case "target":
			collect("roots", attr["roots"])
			if d.Format == "ldl-adoption-draft/1" {
				library, _ := root["library"].(fields)
				link(qualifiedID(library) + "#" + id)
			}
		case "journey":
			collect("surface", attr["surface"])
			collect("case", attr["case"])
		case "surface":
			collect("uses", attr["uses"])
			collect("target", attr["target"])
		case "action":
			collect("journey", attr["journey"])
		case "source":
			scopes, _ := root["scopes"].([]any)
			for _, entry := range scopes {
				scope, _ := entry.(fields)
				sets, _ := scope["sets"].([]any)
				for _, v := range sets {
					if ref, ok := v.(string); ok && strings.HasPrefix(ref, id+"@") {
						link(ref)
					}
				}
			}
			roots, _ := root["roots"].([]any)
			for _, r := range roots {
				if s, ok := r.(string); ok && strings.HasPrefix(s, id+"@") {
					add("roots", s)
				}
			}
		case "evidence":
			if policy := stringField(attr, "policy"); policy != "" {
				link(policy)
			} else if root["format"] == "ldl-acceptance-draft/1" {
				if id := stringField(attr, "case"); id != "" {
					link(local + "case/" + id)
					if step := stringField(attr, "step"); step != "" {
						link(local + "step/" + id + "." + step)
					}
				}
			}
		case "operation", "function", "process", "workflow", "step":
			collect("calls", attr["calls"])
			collect("emits", attr["emits"])
		}
		// Index prose tokens once at the owning record, excluding child entities.
		if len(bindings) > 0 {
			tokens := referenceTokens(value)
			if kind == "scenario" {
				// Scenario steps are strings, not named child records.
				tokens = append(tokens, referenceTokens(attr["steps"])...)
			}
			for _, token := range tokens {
				if _, ok := bindings[token]; ok {
					link(local + "#" + token)
				}
			}
		}
		d.Nodes = append(d.Nodes, n)
	}}
	if err := c.walk(d.Text, root, "", 0); err != nil {
		return err
	}
	return idx.Put(d)
}

// External names need a resolver and explicit source pins. Every local
// target, including a renamed or removed sibling, must already exist.
func checkLocalLinks(text string, raw []byte) error {
	var idx workspace.Index
	if err := indexProjection(&idx, workspace.File{}, []byte(text), raw); err != nil {
		return err
	}
	page, err := idx.Query(workspace.Query{Action: "list", Limit: 1})
	if err != nil {
		return err
	}
	for _, ref := range page.Unresolved {
		if strings.HasPrefix(ref, "#") {
			return fmt.Errorf("unresolved local reference %s", ref)
		}
	}
	return nil
}

func outerOwner(parent string) string {
	if i := strings.LastIndexByte(strings.TrimSuffix(parent, "."), '.'); i >= 0 {
		return parent[:i+1]
	}
	return ""
}

func referenceTokens(value any) []string {
	var refs []string
	var visit func(any)
	visit = func(x any) {
		switch v := x.(type) {
		case string:
			for _, at := range referenceRanges(v) {
				refs = append(refs, v[at[0]+1:at[1]])
			}
		case map[string]any:
			for k, child := range v {
				if k != "definitions" && k != "uxIntent" && objectKinds[k] == "" && arrayKinds[k] == "" {
					visit(child)
				}
			}
		case []any:
			for _, child := range v {
				visit(child)
			}
		}
	}
	visit(value)
	return refs
}
