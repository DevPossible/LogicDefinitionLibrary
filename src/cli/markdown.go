package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type manualEntry struct {
	kind, id string
	value    any
}
type manualDocument struct {
	id, hash string
	root     fields
	entries  []manualEntry
}

func markdownCommand(out io.Writer, args []string) error {
	f := flag.NewFlagSet("markdown", flag.ContinueOnError)
	dest := f.String("out", "", "fresh Markdown file")
	manifest := f.String("workspace", "", "requirements and governance workspace")
	files, err := parseInputs(f, args)
	if err != nil {
		return err
	}
	if (len(files) == 0) == (*manifest == "") {
		return fmt.Errorf("usage: ldl markdown (FILE ... | --workspace FILE) [--out NEW.md]")
	}
	if *manifest != "" {
		members, err := (scopeOptions{manifest: *manifest}).discover()
		if err != nil {
			return err
		}
		for _, member := range members {
			files = append(files, member.Path)
		}
	}
	var docs []manualDocument
	targets := map[string]bool{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		raw, err := readTON(data)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		doc := manualDocument{hash: digest(data)}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&doc.root); err != nil {
			return err
		}
		if doc.root["format"] != requirementsFormat && doc.root["format"] != "ldl-governance-draft/1" {
			return fmt.Errorf("%s: expected requirements or governance", file)
		}
		doc.id = documentIdentity(doc.root)
		if targets[doc.id] {
			return fmt.Errorf("duplicate document %s", doc.id)
		}
		targets[doc.id] = true
		c := catalog{visit: func(kind, id string, value any, _, _ int) {
			doc.entries = append(doc.entries, manualEntry{kind, id, value})
			targets[doc.id+"#"+kind+"/"+id] = true
		}}
		if err := c.walk(string(data), doc.root, "", 0); err != nil {
			return err
		}
		docs = append(docs, doc)
	}
	var m manual
	m.targets = targets
	for _, doc := range docs {
		m.document(doc)
	}
	if *dest != "" {
		return createOutput(*dest, []byte(m.String()))
	}
	_, err = io.WriteString(out, m.String())
	return err
}

// Keep source prose inert in headings, paragraphs and table cells.
var mdEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\\", "\\\\", "|", "\\|", "[", "\\[", "]", "\\]", "*", "\\*", "_", "\\_", "`", "\\`", "\r\n", "<br>", "\n", "<br>", "\r", "<br>")

type manual struct {
	strings.Builder
	targets map[string]bool
	doc     string
	keys    fields
	members map[string]string
}

func anchor(address string) string {
	return "ldl:" + strings.NewReplacer("/", ":", "#", ":").Replace(address)
}

func (m *manual) link(address, label string) string {
	if !m.targets[address] {
		return mdEscape.Replace(address)
	}
	return "[" + mdEscape.Replace(label) + "](#" + anchor(address) + ")"
}

func (m *manual) ref(kind, ref string) string {
	address := kind + "/" + ref
	if strings.HasPrefix(ref, "#") {
		address = stringField(m.keys, ref[1:])
		_, ref, _ = strings.Cut(address, "/")
	} else if kind == "member" {
		address = m.members[ref]
	}
	return m.link(m.doc+"#"+address, ref)
}

func (m *manual) line(label, value string) {
	if value != "" {
		fmt.Fprintf(m, "**%s**  %s\n\n", label, value)
	}
}

func (m *manual) document(doc manualDocument) {
	m.doc = doc.id
	m.keys, _ = doc.root["entityKeys"].(fields)
	m.members = map[string]string{}
	for _, entry := range doc.entries {
		m.members[entry.id] = entry.kind + "/" + entry.id
	}
	title := "Governance"
	if feature, ok := doc.root["feature"].(fields); ok {
		title = stringField(feature, "title")
	}
	fmt.Fprintf(m, "# %s · %s\n\n", mdEscape.Replace(title), mdEscape.Replace(doc.id))
	m.line("Status", stringField(doc.root, "status"))
	m.line("Source", fmt.Sprintf("`%s` · LDL %s · SHA-256 `%s`", doc.root["format"], doc.root["specVersion"], doc.hash))
	m.line("License", mdEscape.Replace(stringField(doc.root, "license")))
	for _, section := range [][2]string{
		{"feature", "Feature"}, {"requirement", "Requirements"}, {"scenario", "Scenarios"}, {"case", "Concrete tests"}, {"evidence", "Evidence"}, {"relationship", "Relationships"},
		{"tenet", "Tenets"}, {"doctrine", "Doctrines"}, {"decision", "Decisions"}, {"policy", "Mandatory policies"}, {"guidance", "Advisory guidance"}, {"set", "Guidance sets"},
	} {
		started := false
		for _, e := range doc.entries {
			if e.kind != section[0] {
				continue
			}
			if !started {
				fmt.Fprintf(m, "## %s\n\n", section[1])
				started = true
			}
			m.entry(e)
		}
	}
}

func (m *manual) entry(e manualEntry) {
	obj, _ := e.value.(fields)
	title := e.id
	if t := stringField(obj, "title"); t != "" && e.kind != "feature" {
		title += " · " + t
	}
	fmt.Fprintf(m, "<a id=\"%s\"></a>\n\n### %s\n\n", anchor(m.doc+"#"+e.kind+"/"+e.id), mdEscape.Replace(title))
	if text, ok := e.value.(string); ok {
		fmt.Fprintf(m, "%s\n\n", mdEscape.Replace(text))
		return
	}
	if e.kind == "set" {
		var links []string
		for _, member := range e.value.([]any) {
			links = append(links, m.ref("member", member.(string)))
		}
		m.line("Members", strings.Join(links, ", "))
		return
	}
	if e.kind == "relationship" {
		from, to := stringField(obj, "from"), stringField(obj, "to")
		fmt.Fprintf(m, "%s → %s → %s\n\n", m.link(from, from), obj["relation"], m.link(to, to))
		return
	}
	for _, field := range [][2]string{
		{"status", "Status"}, {"number", "Number"}, {"date", "Date"}, {"ticket", "Ticket"}, {"approval", "Approval"}, {"path", "Output path"}, {"tags", "Tags"}, {"description", "Description"},
		{"statement", "Statement"}, {"requirement", "Requirement"}, {"recommendation", "Recommendation"}, {"appliesTo", "Applies to"}, {"requires", "Requires"}, {"forbids", "Forbids"},
		{"context", "Context"}, {"alternatives", "Alternatives"}, {"decision", "Decision"}, {"scope", "Scope"}, {"consequences", "Consequences"}, {"rationale", "Rationale"}, {"reviewQuestion", "Review question"},
		{"assertion", "Assertion"}, {"evidence", "Evidence"}, {"links", "Links"}, {"retiredOn", "Retired on"}, {"reason", "Retirement reason"},
	} {
		key, label := field[0], field[1]
		if text, ok := obj[key].(string); ok {
			m.line(label, mdEscape.Replace(text))
		}
		if list, ok := obj[key].([]any); ok {
			values := []string{}
			for _, v := range list {
				values = append(values, mdEscape.Replace(v.(string)))
			}
			m.line(label, strings.Join(values, " · "))
		}
	}
	for _, field := range [][2]string{{"decisions", "Decisions"}, {"supersedes", "Supersedes"}, {"amends", "Amends"}, {"clarifies", "Clarifies"}, {"dependsOn", "Depends on"}} {
		var refs []string
		if text, ok := obj[field[0]].(string); ok {
			refs = append(refs, m.ref("decision", text))
		}
		if list, ok := obj[field[0]].([]any); ok {
			for _, v := range list {
				refs = append(refs, m.ref("decision", v.(string)))
			}
		}
		m.line(field[1], strings.Join(refs, ", "))
	}
	if next := stringField(obj, "replacement"); next != "" {
		m.line("Replacement", m.ref(e.kind, next))
	}
	if src := stringField(obj, "source"); src != "" {
		if e.kind == "case" {
			m.line("Source", m.ref("", src))
		} else {
			m.line("Source", mdEscape.Replace(src))
		}
	}
	for _, k := range []string{"args", "result", "error"} {
		if v, ok := obj[k]; ok {
			m.line(strings.ToUpper(k[:1])+k[1:], mdEscape.Replace(literal(v)))
		}
	}
	for _, k := range []string{"background", "steps"} {
		if steps, ok := obj[k].([]any); ok && len(steps) > 0 {
			if k == "background" {
				m.WriteString("**Background**\n\n")
			}
			for _, step := range steps {
				fmt.Fprintf(m, "- %s\n", mdEscape.Replace(step.(string)))
			}
			m.WriteByte('\n')
		}
	}
	tables, _ := obj["examples"].([]any)
	for _, v := range tables {
		table := v.(fields)
		columns := table["columns"].([]any)
		fmt.Fprintf(m, "**Examples** %s\n\n", mdEscape.Replace(stringField(table, "title")))
		m.tableRow(columns)
		m.WriteString(strings.Repeat("| --- ", len(columns)) + "|\n")
		for _, row := range table["rows"].([]any) {
			m.tableRow(row.([]any))
		}
		m.WriteByte('\n')
	}
}

func (m *manual) tableRow(row []any) {
	for _, value := range row {
		fmt.Fprintf(m, "| %s ", mdEscape.Replace(value.(string)))
	}
	m.WriteString("|\n")
}
