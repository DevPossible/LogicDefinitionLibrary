package cli

import (
	"fmt"
	"regexp"
	"strings"
)

var collections = map[string]string{
	"tenet": "tenets", "doctrine": "doctrines", "policy": "policies",
	"guidance": "guidance", "decision": "decisions", "set": "guidanceSets",
	"requirement": "rules", "case": "cases",
}

var prefixes = map[string]string{
	"feature": "FE", "scenario": "SC", "relationship": "RL",
	"operation": "OP", "requirement": "RQ", "case": "TC", "policy": "PL", "tenet": "TN",
	"doctrine": "DO", "decision": "DC", "guidance": "GD", "set": "GS",
	"domain": "DM", "module": "MD", "function": "FN", "process": "PR", "workflow": "WF",
	"step": "ST", "resource": "RS", "type": "TY", "event": "EV", "constraint": "CN",
	"validation": "VL", "evidence": "ED", "surface": "SF", "journey": "JR", "action": "AC",
	"target": "TG", "interface": "IF", "library": "LB", "dependency": "DP",
	"source": "SO", "binding": "BI", "access": "AX",
}

type entityKeys map[string]string

func (keys entityKeys) next(kind string) string {
	prefix := prefixes[kind]
	n := 1
	for key := range keys {
		if strings.HasPrefix(key, prefix) {
			n++
		}
	}
	return fmt.Sprintf("%s%d", prefix, n)
}

// Ordinary edits keep tombstones. Only explicit reissue may reuse a number.
func (keys entityKeys) check(entities map[string]bool) error {
	if keys == nil {
		return nil
	}
	bound := map[string]bool{}
	counts := map[string]int{}
	for key, address := range keys {
		if len(key) < 3 {
			return fmt.Errorf("invalid entity key %s", key)
		}
		counts[key[:2]]++
		if address == "-" {
			continue
		}
		kind, _, _ := strings.Cut(address, "/")
		if !entities[address] || bound[address] || prefixes[kind] != key[:2] {
			return fmt.Errorf("invalid or duplicate entity binding %s at %s", address, key)
		}
		bound[address] = true
	}
	for _, prefix := range prefixes {
		for i := 1; i <= counts[prefix]; i++ {
			key := fmt.Sprintf("%s%d", prefix, i)
			if keys[key] == "" {
				return fmt.Errorf("missing entity key %s", key)
			}
		}
		delete(counts, prefix)
	}
	if len(counts) > 0 {
		return fmt.Errorf("unknown entity key prefix")
	}
	if len(bound) != len(entities) {
		return fmt.Errorf("incomplete entity key registry")
	}
	return nil
}

func (keys entityKeys) resolve(kind, ref string) (string, error) {
	key, has := strings.CutPrefix(ref, "#")
	if !has {
		return ref, nil
	}
	actual, id, ok := strings.Cut(keys[key], "/")
	if !ok || kind != "" && kind != actual {
		return "", fmt.Errorf("unknown, retired or incompatible entity key %s", key)
	}
	return id, nil
}

var keyToken = func() *regexp.Regexp {
	var codes []string
	for _, code := range prefixes {
		codes = append(codes, code)
	}
	return regexp.MustCompile(`#(` + strings.Join(codes, "|") + `)[0-9]+`)
}()

func referenceRanges(text string) [][]int {
	var ranges [][]int
	for _, at := range keyToken.FindAllStringIndex(text, -1) {
		i, j := at[0], at[1]
		if i > 0 && strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_/#", rune(text[i-1])) {
			continue
		}
		if j < len(text) && strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_", rune(text[j])) {
			continue
		}
		ranges = append(ranges, at)
	}
	return ranges
}

// Rewrite in one pass. In a swap, a replacement must never be read again.
func keyReferences(text string, keys entityKeys, mapping map[string]string, requirements bool) (string, error) {
	var b strings.Builder
	last := 0
	for _, at := range referenceRanges(text) {
		i, j := at[0], at[1]
		key := text[i+1 : j]
		// These tokens were ordinary prose in the earlier profiles.
		if !requirements && (key[:2] == "FE" || key[:2] == "SC" || key[:2] == "RL") {
			continue
		}
		if keys[key] == "" || keys[key] == "-" {
			return "", fmt.Errorf("dangling key reference #%s", key)
		}
		if replacement := mapping[key]; replacement != "" {
			b.WriteString(text[last : i+1])
			b.WriteString(replacement)
			last = j
		}
	}
	if last == 0 {
		return text, nil
	}
	b.WriteString(text[last:])
	return b.String(), nil
}

func (keys entityKeys) keyFor(kind, id string) string {
	for k, address := range keys {
		if address == kind+"/"+id {
			return k
		}
	}
	return ""
}

// Only the initial import uses source order. Future allocations append to
// the registry regardless of where the author places the new entity.
func initialKeys(text string, cases []example) (entityKeys, error) {
	root, err := locateObject(text)
	if err != nil {
		return nil, err
	}
	keys := entityKeys{}
	if cases != nil {
		keys["OP1"] = "operation/root"
	}
	for _, f := range root.fields {
		for kind, collection := range collections {
			if f.key != collection {
				continue
			}
			if kind == "case" {
				for i, c := range cases {
					keys[fmt.Sprintf("TC%d", i+1)] = "case/" + c.ID
				}
				continue
			}
			children, err := locateObject(text[f.value:f.end])
			if err != nil {
				return nil, err
			}
			for i, member := range children.fields {
				keys[fmt.Sprintf("%s%d", prefixes[kind], i+1)] = kind + "/" + member.key
			}
		}
	}
	return keys, nil
}

func (l *library) resolveKeys() error {
	entities := map[string]bool{"operation/root": true}
	for _, dep := range l.Dependencies {
		entities["dependency/"+dep.As] = true
	}
	for id := range l.Rules {
		entities["requirement/"+id] = true
	}
	for _, c := range l.Cases {
		if entities["case/"+c.ID] {
			return fmt.Errorf("duplicate case %q", c.ID)
		}
		entities["case/"+c.ID] = true
		if _, err := l.caseRule(c); err != nil {
			return err
		}
	}
	return l.Keys.check(entities)
}

// A case about the operation itself supplies no rule coverage.
func (l library) caseRule(c example) (string, error) {
	if (c.Source == "") == (c.Rule == "") {
		return "", fmt.Errorf("case %s needs exactly one source entry (source or rule)", c.ID)
	}
	ref := c.Source + c.Rule
	if c.Source == "#OP1" && l.Keys["OP1"] == "operation/root" {
		return "", nil
	}
	if strings.HasPrefix(c.Source, "#DP") && keyedSource(l.Keys, c.Source) {
		return "", nil
	}
	if (l.Keys != nil || c.Source != "") && !strings.HasPrefix(ref, "#RQ") {
		return "", fmt.Errorf("case %s: invalid source %q", c.ID, ref)
	}
	id, err := l.Keys.resolve("requirement", ref)
	if err != nil {
		return "", err
	}
	if !name.MatchString(id) || strings.TrimSpace(l.Rules[id]) == "" {
		return "", fmt.Errorf("case %s: unknown rule %q", c.ID, ref)
	}
	return id, nil
}

// Resolve typed links in the working model only. The read projection still
// carries the original key references, including after a rename.
func (g governance) resolveLinks() error {
	for _, members := range g.Sets {
		for i, ref := range members {
			id, err := g.Keys.resolve("", ref)
			if err != nil {
				return err
			}
			members[i] = id
		}
	}
	for _, p := range g.Policies {
		for i, ref := range p.Decisions {
			id, err := g.Keys.resolve("decision", ref)
			if err != nil {
				return err
			}
			p.Decisions[i] = id
		}
	}
	for id, d := range g.Decisions {
		refs := []*string{&d.Supersedes, &d.Amends, &d.Clarifies}
		for i := range d.DependsOn {
			refs = append(refs, &d.DependsOn[i])
		}
		for _, ref := range refs {
			prior, err := g.Keys.resolve("decision", *ref)
			if err != nil {
				return err
			}
			*ref = prior
		}
		g.Decisions[id] = d
	}
	return nil
}
