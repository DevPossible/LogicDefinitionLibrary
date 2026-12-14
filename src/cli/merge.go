package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/DevPossible/devpossible-ton/src/Go"
)

type mergeSource struct {
	path, identity, hash, schema string
	doc                          *draft
}

func mergeCommand(out io.Writer, args []string) error {
	f := flag.NewFlagSet("merge", flag.ContinueOnError)
	id := f.String("id", "", "new owner/name")
	version := f.String("version", "", "new library version")
	dest := f.String("out", "", "new editable draft")
	domain := f.String("domain", "", "promote functions into a named domain")
	paths, err := parseInputs(f, args)
	if err != nil {
		return err
	}
	if len(paths) < 2 || !identity.MatchString(*id) || !semver.MatchString(*version) || *dest == "" {
		return fmt.Errorf("merge requires at least two files, --id owner/name, --version X.Y.Z and --out")
	}
	if *domain != "" && !name.MatchString(*domain) {
		return fmt.Errorf("invalid domain name")
	}
	if _, err := os.Lstat(*dest); !os.IsNotExist(err) {
		return fmt.Errorf("choose a fresh output %s", *dest)
	}
	var inputs []mergeSource
	revisions := map[string]mergeSource{}
	keyed := false
	for _, file := range paths {
		raw, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		d, err := openDraft(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		if err := d.validate(); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		if !identity.MatchString(stringField(d.data, "id")) || !semver.MatchString(stringField(d.data, "version")) {
			return fmt.Errorf("%s: merge requires a versioned library identity", file)
		}
		if *domain != "" && d.cases == nil {
			return fmt.Errorf("%s: --domain expects pure functions", file)
		}
		root, err := locateObject(d.text)
		if err != nil {
			return err
		}
		parsed, err := ton.Parse(d.text, ton.ParseOptions{Strict: true, MaxDepth: 64})
		if err != nil {
			return err
		}
		// Canonicalizing individual records would erase inline constraints.
		if hasInlineTypes(parsed.Root) {
			return fmt.Errorf("%s: move inline types to an explicit schema before merging", file)
		}
		input := mergeSource{file, stringField(d.data, "id") + "@" + stringField(d.data, "version"), digest(raw), strings.TrimSpace(d.text[root.close+1:]), d}
		if input.identity == *id+"@"+*version {
			return fmt.Errorf("%s: choose a new output identity", file)
		}
		if prev, ok := revisions[input.identity]; ok {
			if prev.hash != input.hash {
				return fmt.Errorf("conflicting identity %s at %s and %s", input.identity, prev.path, file)
			}
			continue
		}
		revisions[input.identity] = input
		keyed = keyed || d.keys != nil
		inputs = append(inputs, input)
	}
	var result fields
	var schema string
	var mappings []fields
	if *domain != "" {
		result, schema, mappings, err = promoteFunctions(inputs, *domain, keyed)
	} else {
		result, schema, mappings, err = combineProfiles(inputs, keyed)
	}
	if err != nil {
		return fmt.Errorf("merge %s: %w", strings.Join(paths, ", "), err)
	}
	result["id"], result["version"] = *id, *version
	spec := specUnkeyed
	if keyed {
		spec = specKeyed
	}
	delete(result, "specVersion")
	var body strings.Builder
	for _, input := range inputs {
		fmt.Fprintf(&body, "// Source %s sha256:%s\n", input.identity, input.hash)
	}
	// Keep the mandatory header first even though maps are encoded in sorted order.
	fmt.Fprintf(&body, "{\n  \"specVersion\": %q,\n", spec)
	body.Write(encode(result)[2:])
	if schema != "" {
		body.WriteString("\n" + schema + "\n")
	}
	data := []byte(body.String())
	candidate, err := openDraft(data)
	if err != nil {
		return fmt.Errorf("merged candidate from %s: %w", strings.Join(paths, ", "), err)
	}
	if err := candidate.validate(); err != nil {
		return fmt.Errorf("merged candidate from %s: %w", strings.Join(paths, ", "), err)
	}
	if result["format"] == "ldl-governance-draft/1" {
		var g governance
		if err := decode(data, &g); err != nil {
			return err
		}
		if err := checkMergedPolicies(g.Policies); err != nil {
			return fmt.Errorf("merge %s: %w", strings.Join(paths, ", "), err)
		}
	}
	if err := createOutput(*dest, data); err != nil {
		return err
	}
	_, err = out.Write(encode(fields{"path": *dest, "sha256": digest(data), "sources": mappings, "specVersion": spec}))
	return err
}

func checkMergedPolicies(policies map[string]policy) error {
	required := map[string]string{}
	ids := slices.Sorted(maps.Keys(policies))
	for _, id := range ids {
		p := policies[id]
		for _, scope := range p.AppliesTo {
			for _, r := range p.Requires {
				required[scope+"/"+r] = id
			}
		}
	}
	for _, id := range ids {
		p := policies[id]
		for _, scope := range p.AppliesTo {
			for _, r := range p.Forbids {
				if other := required[scope+"/"+r]; other != "" {
					return fmt.Errorf("policy conflict in %s: %s requires %s and %s forbids it", scope, other, r, id)
				}
			}
		}
	}
	return nil
}

func hasInlineTypes(value any) bool {
	switch v := value.(type) {
	case *ton.Object:
		if len(v.Types) > 0 {
			return true
		}
		for _, child := range v.Properties {
			if hasInlineTypes(child) {
				return true
			}
		}
	case []any:
		for _, row := range v {
			if hasInlineTypes(row) {
				return true
			}
		}
	}
	return false
}

// Allocate in per-input creation order, separately for every entity kind.
// Conflicting bodies for one address are checked after reference rebinding.
func mergeMapping(dest entityKeys, src entityKeys, translate func(string) string) map[string]string {
	mapping := map[string]string{}
	reverse := map[string]string{}
	counts := map[string]int{}
	for key, address := range dest {
		reverse[address] = key
		counts[key[:2]]++
	}
	ordered := slices.Sorted(maps.Keys(src))
	slices.SortFunc(ordered, func(a, b string) int {
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return strings.Compare(a, b)
	})
	for _, key := range ordered {
		address := src[key]
		if address == "-" {
			continue
		}
		if translate != nil {
			address = translate(address)
		}
		if reverse[address] == "" {
			kind, _, _ := strings.Cut(address, "/")
			prefix := prefixes[kind]
			counts[prefix]++
			fresh := fmt.Sprintf("%s%d", prefix, counts[prefix])
			dest[fresh], reverse[address] = address, fresh
		}
		mapping[key] = reverse[address]
	}
	return mapping
}

func (s mergeSource) remap(keys entityKeys, translate func(string) string) (fields, fields, error) {
	d := s.doc
	info := fields{"identity": s.identity, "sha256": s.hash}
	if keys == nil {
		return d.data, info, nil
	}
	if d.keys == nil {
		if _, err := d.reissue(); err != nil {
			return nil, nil, err
		}
	}
	mapping := mergeMapping(keys, d.keys, translate)
	info["mapping"] = mapping
	delete(d.data, "entityKeys")
	text, err := keyReferences(literal(d.data), d.keys, mapping, d.data["format"] == requirementsFormat)
	if err != nil {
		return nil, nil, err
	}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var data fields
	err = dec.Decode(&data)
	return data, info, err
}

func combineProfiles(inputs []mergeSource, keyed bool) (fields, string, []fields, error) {
	var result fields
	var keys entityKeys
	if keyed {
		keys = entityKeys{}
	}
	var schema string
	var origins []fields
	for i, input := range inputs {
		data, info, err := input.remap(keys, nil)
		if err != nil {
			return nil, "", nil, err
		}
		origins = append(origins, info)
		if i == 0 {
			result = data
			schema = input.schema
			continue
		}
		for _, field := range []string{"format", "license", "status"} {
			if result[field] != data[field] {
				return nil, "", nil, fmt.Errorf("incompatible %s", field)
			}
		}
		if input.schema != schema {
			return nil, "", nil, fmt.Errorf("different author schemas; reconcile them first")
		}
		for _, field := range slices.Sorted(maps.Keys(data)) {
			if field == "id" || field == "version" || field == "specVersion" {
				continue
			}
			v := data[field]
			if literal(result[field]) == literal(v) {
				continue
			}
			switch field {
			case "rules", "tenets", "doctrines", "decisions", "guidance", "policies", "guidanceSets", "behavioralConstraints", "targets", "interfaces":
				if err := mergeMembers(result[field], v, field); err != nil {
					return nil, "", nil, err
				}
			case "domain":
				a, _ := result[field].(fields)
				b, _ := v.(fields)
				if err := mergeDomains(a, b); err != nil {
					return nil, "", nil, err
				}
			case "dependencies", "cases", "calls", "surfaces", "journeys", "validations", "evidence", "libraries":
				rows, err := mergeRows(result[field], v, field)
				if err != nil {
					return nil, "", nil, err
				}
				result[field] = rows
			default:
				return nil, "", nil, fmt.Errorf("incompatible %s", field)
			}
		}
	}
	if keyed {
		result["entityKeys"] = keys
	}
	return result, schema, origins, nil
}

func mergeMembers(left, right any, field string) error {
	a, ok := left.(fields)
	b, ok2 := right.(fields)
	if !ok || !ok2 {
		return fmt.Errorf("incompatible %s", field)
	}
	for _, id := range slices.Sorted(maps.Keys(b)) {
		if v, ok := a[id]; ok && literal(v) != literal(b[id]) {
			return fmt.Errorf("conflict at %s/%s", field, id)
		}
		a[id] = b[id]
	}
	return nil
}

func mergeDomains(a, b fields) error {
	if a == nil || b == nil {
		return fmt.Errorf("incompatible domain")
	}
	left, right := maps.Clone(a), maps.Clone(b)
	delete(left, "definitions")
	delete(right, "definitions")
	if literal(left) != literal(right) {
		return fmt.Errorf("incompatible domain metadata")
	}
	return mergeMembers(a["definitions"], b["definitions"], "definitions")
}

func mergeRows(left, right any, field string) ([]any, error) {
	a, ok := left.([]any)
	b, ok2 := right.([]any)
	if !ok || !ok2 {
		return nil, fmt.Errorf("incompatible %s", field)
	}
	index := map[string]string{}
	versions := map[string]string{}
	var rows []any
	for _, row := range append(slices.Clone(a), b...) {
		id, _ := row.(string)
		if obj, ok := row.(fields); ok {
			id = stringField(obj, "id")
			if field == "dependencies" {
				version := stringField(obj, "version")
				if prior, ok := versions[id]; ok && prior != version {
					return nil, fmt.Errorf("conflicting versions of %s", id)
				}
				versions[id] = version
				id = stringField(obj, "as")
			}
		}
		if id == "" {
			return nil, fmt.Errorf("missing identity in %s", field)
		}
		body := literal(row)
		if prev, ok := index[id]; ok {
			if prev != body {
				return nil, fmt.Errorf("conflict at %s/%s", field, id)
			}
			continue
		}
		index[id] = body
		rows = append(rows, row)
	}
	return rows, nil
}
