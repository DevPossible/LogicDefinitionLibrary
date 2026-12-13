package cli

import (
	"fmt"
	"io"
	"strings"
)

// Nodes are already ordered children first. Retain only edges that reach the
// requested operation so a shared child appears under every affected root.
func (g graph) explain(out io.Writer, query string) error {
	paths := map[string][]string{}
	var selected node
	for _, n := range g.Nodes {
		pin, _, _ := strings.Cut(n.Key, "#")
		if query == n.doc.ID || query == pin || query == n.Key {
			selected = n
			paths[n.Key] = nil
			continue
		}
		for _, child := range n.Needs {
			if _, ok := paths[child]; ok {
				paths[n.Key] = append(paths[n.Key], child)
			}
		}
	}
	if selected.Key == "" {
		return fmt.Errorf("%q is not selected by target %s", query, g.Target)
	}
	fmt.Fprintf(out, "Target: %s\nOperation: %s (%d cases)\n", g.Target, selected.Key, len(selected.Cases))
	for _, pin := range g.Sources {
		if pin.ID == selected.doc.ID {
			fmt.Fprintf(out, "Source: %s\nSHA-256: %s\n", pin.Path, pin.SHA256)
		}
	}
	var walk func(string, []string) error
	walk = func(key string, path []string) error {
		path = append(path, key)
		if key == selected.Key {
			_, err := fmt.Fprintln(out, strings.Join(path, " -> "))
			return err
		}
		for _, child := range paths[key] {
			if err := walk(child, path); err != nil {
				return err
			}
		}
		return nil
	}
	for _, root := range g.Roots {
		if err := walk(root, nil); err != nil {
			return err
		}
	}
	return nil
}
