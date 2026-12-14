package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/DevPossible/devpossible-ton/src/Go"
)

// Use a projection as an independent assertion about the intended change.
// Only ranges in the validated source are patched.
type draft struct {
	text      string
	comments  []string
	validated projection
	data      map[string]any
	keys      entityKeys
	cases     []example
	deps      []dependency
	nested    bool
}

func openDraft(data []byte) (*draft, error) {
	return openRevision(data, digest(data), projection{})
}

// Keep an immutable validated projection for one MCP buffer revision. Each
// transaction gets its own mutable data, even after a failed batch.
type projection struct {
	hash     string
	raw      []byte
	comments []string
}

func openRevision(data []byte, hash string, prior projection) (*draft, error) {
	if prior.hash != hash {
		var err error
		prior.raw, err = projectWithComments(data, nil, documentInput, &prior.comments)
		if err != nil {
			return nil, err
		}
	}
	raw := prior.raw
	d := &draft{text: string(data), comments: prior.comments}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&d.data); err != nil {
		return nil, err
	}
	switch d.data["format"] {
	case requirementsFormat, "ldl-draft/3", "ldl-acceptance-draft/1", "ldl-application-draft/1", "ldl-bindings-draft/1", "ldl-consumer-draft/1":
		if status, ok := d.data["status"]; ok && status != "Draft" {
			return nil, fmt.Errorf("only drafts are editable")
		}
		d.nested = true
	case "ldl-governance-draft/1":
		if d.data["status"] != "Draft" {
			return nil, fmt.Errorf("only Draft governance libraries are editable")
		}
	case "ldl-draft/1":
		var l library
		if err := json.Unmarshal(raw, &l); err != nil {
			return nil, err
		}
		d.cases = l.Cases
		d.deps = l.Dependencies
	default:
		return nil, fmt.Errorf("unsupported draft profile for editing")
	}
	if values, ok := d.data["entityKeys"].(map[string]any); ok {
		d.keys = entityKeys{}
		for k, v := range values {
			address, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("invalid key binding %s", k)
			}
			d.keys[k] = address
		}
	}
	return d, nil
}

func (d *draft) replace(field, value string) error {
	text, err := spliceField(d.text, field, value, "", "")
	if err == nil {
		d.text = text
	}
	return err
}

func (d *draft) saveKeys() error {
	if d.data["specVersion"] != specKeyed {
		if err := d.replace("specVersion", literal(specKeyed)); err != nil {
			return err
		}
		d.data["specVersion"] = specKeyed
	}
	d.data["entityKeys"] = maps.Clone(d.keys)
	return d.replace("entityKeys", literal(d.keys))
}

func (d *draft) reissue() (map[string]string, error) {
	var fresh entityKeys
	var err error
	if d.nested {
		fresh, err = nestedKeys(d.text, d.data)
	} else {
		fresh, err = initialKeys(d.text, d.cases)
		if err == nil {
			for i, dep := range d.deps {
				fresh[fmt.Sprintf("DP%d", i+1)] = "dependency/" + dep.As
			}
		}
	}
	if err != nil {
		return nil, err
	}
	byAddress := map[string]string{}
	for key, address := range fresh {
		byAddress[address] = key
	}
	mapping := map[string]string{}
	for key, address := range d.keys {
		if address != "-" {
			mapping[key] = byAddress[address]
		}
	}
	if d.keys != nil {
		if maps.Equal(d.keys, fresh) {
			return mapping, nil
		}
		root, err := locateObject(d.text)
		if err != nil {
			return nil, err
		}
		// Reference tokens in authored text belong to this file. Never rewrite a schema.
		requirements := d.data["format"] == requirementsFormat
		prefix, err := keyReferences(d.text[:root.close], d.keys, mapping, requirements)
		if err != nil {
			return nil, err
		}
		d.text = prefix + d.text[root.close:]
		// Compare comments after intentional key rewrites, before replacing the registry.
		rewritten, err := ton.Parse(d.text, ton.ParseOptions{Strict: true, MaxDepth: 64})
		if err != nil {
			return nil, err
		}
		d.comments = rewritten.Comments
		projected, err := keyReferences(literal(d.data), d.keys, mapping, requirements)
		if err != nil {
			return nil, err
		}
		dec := json.NewDecoder(strings.NewReader(projected))
		dec.UseNumber()
		if err := dec.Decode(&d.data); err != nil {
			return nil, err
		}
	} else if d.cases != nil {
		// Link legacy rule IDs to their new keys without disturbing case data.
		s, err := fieldValue(d.text, "cases")
		if err != nil {
			return nil, err
		}
		array, err := locateCases(s, d.cases)
		if err != nil {
			return nil, err
		}
		var b strings.Builder
		last := 0
		for i, f := range array.fields {
			ref := "#" + byAddress["requirement/"+d.cases[i].Rule]
			patched, err := spliceField(s[f.value:f.end], "rule", literal(ref), "", "")
			if err != nil {
				return nil, err
			}
			b.WriteString(s[last:f.value])
			b.WriteString(patched)
			last = f.end
			d.data["cases"].([]any)[i].(map[string]any)["rule"] = ref
		}
		b.WriteString(s[last:])
		if err := d.replace("cases", b.String()); err != nil {
			return nil, err
		}
	}
	d.keys = fresh
	return mapping, d.saveKeys()
}

func (d *draft) validate() error {
	raw, err := projectWithComments([]byte(d.text), nil, documentInput, &d.validated.comments)
	if err != nil {
		return err
	}
	if string(raw) != literal(d.data) {
		return fmt.Errorf("edit changed unrelated data or a key reference could not be rewritten safely")
	}
	if !slices.Equal(d.comments, d.validated.comments) {
		return fmt.Errorf("edit would discard a comment inside the changed value")
	}
	d.validated.raw = raw
	if d.nested || d.cases != nil {
		if err := checkLocalLinks(d.text, raw); err != nil {
			return err
		}
	}
	if d.cases != nil {
		var l library
		if err := json.Unmarshal(raw, &l); err != nil {
			return err
		}
		_, err = l.validate()
	}
	return err
}

type editOptions struct {
	owner                                     string
	action, kind, id, before, after, expected string
	preview                                   bool
	properties                                map[string]any
	companion                                 *editOptions
	newID                                     string
	batch                                     []editOptions
}

func editCommand(out io.Writer, action string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("expected a draft file")
	}
	path := args[0]
	args = args[1:]
	opt := editOptions{action: action, properties: map[string]any{}}
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.StringVar(&opt.expected, "if-sha256", "", "expected source SHA-256")
	var apply bool
	if action == "reissue-keys" {
		f.BoolVar(&apply, "apply", false, "apply the reviewed mapping")
	} else {
		if len(args) < 2 {
			return fmt.Errorf("expected FILE KIND ID followed by property flags")
		}
		opt.kind, opt.id, args = args[0], args[1], args[2:]
		if _, known := records[opt.kind]; !known && collections[opt.kind] == "" && !(action == "rename" && opt.kind == "operation") {
			return fmt.Errorf("unsupported entity kind %q", opt.kind)
		}
		f.StringVar(&opt.owner, "owner", "", "qualified owner ID or entity key")
		f.BoolVar(&opt.preview, "dry-run", false, "preview the edit")
		if action == "add" {
			f.StringVar(&opt.before, "before", "", "insert before this ID or key")
			f.StringVar(&opt.after, "after", "", "insert after this ID or key")
			if opt.kind == "requirement" {
				opt.companion = &editOptions{action: "add", kind: "case", properties: map[string]any{}}
				f.StringVar(&opt.companion.id, "case-id", "", "initial test case ID")
				opt.companion.propertyFlags(f)
			}
		}
		if action == "rename" {
			if len(args) == 0 {
				return fmt.Errorf("rename requires a new ID")
			}
			opt.newID, args = args[0], args[1:]
		} else if action != "remove" {
			opt.propertyFlags(f)
			if opt.kind == "scenario" {
				opt.exampleFlags(f)
			}
		}
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			f.SetOutput(out)
			f.PrintDefaults()
			return nil
		}
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", f.Arg(0))
	}
	if opt.before != "" && opt.after != "" {
		return fmt.Errorf("choose --before or --after")
	}
	if action == "reissue-keys" {
		opt.preview = !apply
	}
	return runEdit(out, path, opt)
}

func runEdit(out io.Writer, path string, opt editOptions) error {
	return runEditContext(context.Background(), out, path, opt)
}

func runEditContext(ctx context.Context, out io.Writer, path string, opt editOptions) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected regular draft file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	next, report, err := stageDraft(data, opt)
	if err != nil {
		return err
	}
	if !opt.preview && !bytes.Equal(data, next) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := commitDraft(path, data, next, info); err != nil {
			return err
		}
	}
	_, err = out.Write(encode(report))
	return err
}

func stageDraft(data []byte, opt editOptions) ([]byte, fields, error) {
	return stageRevision(data, opt, &projection{})
}

func stageRevision(data []byte, opt editOptions, cache *projection) ([]byte, fields, error) {
	hash := digest(data)
	if opt.expected != "" && opt.expected != hash {
		return nil, nil, fmt.Errorf("stale source SHA-256")
	}
	if opt.action == "reissue-keys" && !opt.preview && opt.expected == "" {
		return nil, nil, fmt.Errorf("preview first and supply --if-sha256")
	}
	d, err := openRevision(data, hash, *cache)
	if err != nil {
		return nil, nil, err
	}
	report := map[string]any{"action": opt.action, "sha256": hash, "preview": opt.preview}
	report["originalSpecVersion"] = d.data["specVersion"]
	if opt.action == "apply" {
		var edits []fields
		for i, step := range opt.batch {
			detail := fields{"action": step.action}
			if err := d.applyChange(step, detail); err != nil {
				return nil, nil, fmt.Errorf("operation %d (%s %s %s): %w", i+1, step.action, step.kind, step.id, err)
			}
			edits = append(edits, detail)
		}
		report["operations"] = edits
	} else if err := d.applyChange(opt, report); err != nil {
		return nil, nil, err
	}
	if err := d.validate(); err != nil {
		return nil, nil, err
	}
	next := []byte(d.text)
	d.validated.hash = digest(next)
	*cache = d.validated
	report["newSha256"] = cache.hash
	report["specVersion"] = d.data["specVersion"]
	if opt.preview || opt.action == "apply" || opt.action == "rename" {
		report["diff"] = sourceDiff(data, next)
	}
	return next, report, nil
}

func (d *draft) applyChange(opt editOptions, report fields) error {
	// Resolving a selector can require an initial allocation. If that
	// allocation is the only difference, keep the original unkeyed file.
	if opt.action == "update" && d.keys == nil && (d.nested || d.cases != nil) {
		before := d.text
		if _, err := d.reissue(); err != nil {
			return err
		}
		keyed := d.text
		if err := d.applyChange(opt, report); err != nil {
			return err
		}
		if d.text == keyed {
			original, err := openDraft([]byte(before))
			if err != nil {
				return err
			}
			*d = *original
			delete(report, "key")
		}
		return nil
	}
	if opt.action == "reissue-keys" {
		mapping, err := d.reissue()
		if err != nil {
			return err
		}
		report["mapping"] = mapping
		report["entityKeys"] = d.keys
	} else {
		if d.nested || (d.cases != nil && opt.kind == "dependency") {
			return d.editNested(opt, report)
		}
		if opt.owner != "" {
			return fmt.Errorf("this profile has no nested owner")
		}
		if d.keys == nil && (opt.action != "update" || d.cases != nil) {
			if _, err := d.reissue(); err != nil {
				return err
			}
		}
		if opt.action == "rename" {
			return d.rename(opt, report)
		}
		if opt.kind == "operation" && d.cases != nil {
			return d.updateOperation(opt, report)
		}
		if err := d.edit(opt, report); err != nil {
			return err
		}
		if c := opt.companion; c != nil {
			if c.id == "" {
				return fmt.Errorf("a new requirement needs its first --case-id and expectation")
			}
			c.properties["source"] = "#" + report["key"].(string)
			change := map[string]any{}
			if err := d.edit(*c, change); err != nil {
				return err
			}
			report["case"] = change
		}
	}

	return nil
}

// Serialize cooperating writers, then recheck external changes before replacement.
func commitDraft(path string, original, next []byte, info os.FileInfo) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	return replaceDrafts([]replacement{{path, original, next, info}}, "", false, nil)
}

func (d *draft) selector(kind, ref string) (string, error) {
	if id, ok := strings.CutPrefix(ref, "id:"); ok {
		return id, nil
	}
	if d.keys[ref] != "" {
		if own := d.keys.keyFor(kind, ref); own != "" && own != ref {
			return "", fmt.Errorf("ambiguous %s: use id:%s or #%s", ref, ref, ref)
		}
		ref = "#" + ref
	}
	return d.keys.resolve(kind, ref)
}

func (d *draft) edit(opt editOptions, report map[string]any) error {
	kind := opt.kind
	collection := collections[kind]
	objects, ok := d.data[collection].(map[string]any)
	if !ok && (kind != "case" || d.cases == nil) {
		return fmt.Errorf("unsupported collection %s for this profile", collection)
	}
	id := opt.id
	var err error
	if opt.action != "add" {
		id, err = d.selector(kind, id)
		if err != nil {
			return err
		}
	}
	if !name.MatchString(id) {
		return fmt.Errorf("invalid ID %q", id)
	}
	s, err := fieldValue(d.text, collection)
	if err != nil {
		return err
	}
	var obj tonObject
	if kind == "case" {
		obj, err = locateCases(s, d.cases)
	} else {
		obj, err = locateObject(s)
	}
	if err != nil {
		return err
	}
	i := obj.index(id)
	if opt.action == "add" && i >= 0 {
		return fmt.Errorf("duplicate ID %q", id)
	}
	if opt.action != "add" && i < 0 {
		return fmt.Errorf("unknown ID %q", id)
	}
	before, err := d.selector(kind, opt.before)
	if err != nil {
		return err
	}
	after, err := d.selector(kind, opt.after)
	if err != nil {
		return err
	}
	var old any
	var text string
	if i >= 0 {
		old = objects[id]
		if kind == "case" {
			old = d.data[collection].([]any)[i]
		}
		if kind == "decision" && old.(map[string]any)["status"] == "accepted" {
			return fmt.Errorf("supersede an accepted decision instead")
		}
		f := obj.fields[i]
		text = s[f.value:f.end]
	}
	report["id"] = id
	report["kind"] = kind
	report["old"] = json.RawMessage(literal(old))
	if kind == "tenet" || kind == "doctrine" {
		if err := opt.reviewPrinciple(old); err != nil {
			return err
		}
	}
	var value any
	if opt.action != "remove" {
		text, value, err = opt.updatedValue(text, old)
		if err != nil {
			return err
		}
	} else {
		text = ""
	}
	report["new"] = value
	patched, err := obj.splice(s, id, text, before, after)
	if err != nil {
		return err
	}
	if kind == "case" {
		rows := d.data[collection].([]any)
		switch opt.action {
		case "add":
			pos := len(rows)
			if before != "" {
				pos = obj.index(before)
			}
			if after != "" {
				pos = obj.index(after) + 1
			}
			rows = slices.Insert(rows, pos, value)
		case "update":
			rows[i] = value
		case "remove":
			rows = slices.Delete(rows, i, i+1)
		}
		d.data[collection] = rows
		d.cases = make([]example, len(rows))
		for j, row := range rows {
			item, _ := row.(map[string]any)
			d.cases[j].ID = stringField(item, "id")
		}
	} else if value == nil {
		delete(objects, id)
	} else {
		objects[id] = value
	}
	if err := d.replace(collection, patched); err != nil {
		return err
	}
	key := d.keys.keyFor(kind, id)
	switch opt.action {
	case "add":
		key = d.keys.next(kind)
		d.keys[key] = kind + "/" + id
	case "remove":
		d.keys[key] = "-"
	}
	report["key"] = key
	if opt.action == "update" {
		return nil
	}
	return d.saveKeys()
}

func (opt editOptions) updatedValue(text string, old any) (string, any, error) {
	if len(opt.properties) == 0 {
		return "", nil, fmt.Errorf("supply at least one property flag")
	}
	if opt.kind == "requirement" {
		wording, err := requirementWording(opt.properties)
		if err != nil {
			return "", nil, err
		}
		opt.properties = fields{"": wording}
	}
	if v, ok := opt.properties[""]; ok {
		if literal(v) == literal(old) {
			return text, old, nil
		}
		return literal(v), v, nil
	}
	values, ok := old.(map[string]any)
	if !ok {
		text = "{}"
		values = map[string]any{}
		if opt.kind == "case" {
			opt.properties["id"] = opt.id
			if _, ok := opt.properties["source"]; !ok {
				return "", nil, fmt.Errorf("a test case needs --source-key")
			}
			if _, ok := opt.properties["args"]; !ok {
				opt.properties["args"] = []any{}
			}
		}
	}
	if opt.kind == "case" {
		_, result := opt.properties["result"]
		_, failure := opt.properties["error"]
		if result && failure {
			return "", nil, fmt.Errorf("choose a result or an error")
		}
		if result {
			opt.properties["error"] = nil
		}
		if failure {
			opt.properties["result"] = nil
		}
		if _, ok := opt.properties["source"]; ok {
			opt.properties["rule"] = nil
		}
	}
	for _, key := range slices.Sorted(maps.Keys(opt.properties)) {
		v := opt.properties[key]
		prior, exists := values[key]
		if exists && literal(v) == literal(prior) {
			continue
		}
		replacement := ""
		if v == nil {
			delete(values, key)
		} else {
			values[key] = v
			replacement = literal(v)
		}
		var err error
		text, err = spliceField(text, key, replacement, "", "")
		if err != nil {
			return "", nil, err
		}
	}
	return text, values, nil
}
