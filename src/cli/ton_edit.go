package cli

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Locate fields in the original, already validated TON. This deliberately
// handles a smaller grammar than the reader. Reject ambiguous locations.
type tonField struct {
	key                      string
	start, value, end, comma int
}
type tonObject struct {
	fields []tonField
	close  int
}

func skipTrivia(s string, i int) int {
	for i < len(s) {
		switch {
		case strings.ContainsRune(" \r\n\t", rune(s[i])):
			i++
		case strings.HasPrefix(s[i:], "//"):
			end := strings.IndexAny(s[i:], "\r\n")
			if end < 0 {
				return len(s)
			}
			i += end
		case strings.HasPrefix(s[i:], "/*"):
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				return len(s)
			}
			i += end + 4
		default:
			return i
		}
	}
	return i
}

func quotedEnd(s string, i int) int {
	mark := s[i : i+1]
	if triple := strings.Repeat(mark, 3); strings.HasPrefix(s[i:], triple) {
		mark = triple
	}
	for i += len(mark); i < len(s); i++ {
		if strings.HasPrefix(s[i:], mark) {
			return i + len(mark)
		}
		if s[i] == '\\' {
			i++
		}
	}
	return len(s)
}

// Return the end of a single value. Ignore delimiters in strings and comments.
func valueEnd(s string, i int) int {
	depth := 0
	end := i
	for i < len(s) {
		i = skipTrivia(s, i)
		if i == len(s) {
			break
		}
		switch s[i] {
		case '\'', '"':
			i = quotedEnd(s, i)
		case '{', '[', '(':
			depth++
			i++
		case '}', ']', ')':
			if depth == 0 {
				return end
			}
			depth--
			i++
		case ',':
			if depth == 0 {
				return end
			}
			i++
		default:
			i++
		}
		end = i
	}
	return end
}

func locateObject(s string) (tonObject, error) {
	var obj tonObject
	i := skipTrivia(s, 0)
	if i == len(s) || s[i] != '{' {
		return obj, fmt.Errorf("editing requires a plain TON object")
	}
	for i = skipTrivia(s, i+1); i < len(s); {
		if s[i] == '}' {
			obj.close = i
			return obj, nil
		}
		f := tonField{start: i, comma: -1}
		if s[i] == '\'' || s[i] == '"' {
			i = quotedEnd(s, i)
			if i-f.start < 2 {
				return obj, fmt.Errorf("invalid key")
			}
			f.key = s[f.start+1 : i-1]
		} else {
			for i < len(s) && !strings.ContainsRune(":=/ \t\r\n", rune(s[i])) {
				i++
			}
			f.key = s[f.start:i]
		}
		i = skipTrivia(s, i)
		if (!name.MatchString(f.key) && s[f.start] != '"' && s[f.start] != '\'') || i == len(s) || (s[i] != '=' && s[i] != ':') {
			return obj, fmt.Errorf("unsupported TON field near byte %d", f.start)
		}
		f.value = skipTrivia(s, i+1)
		f.end = valueEnd(s, f.value)
		// A colon may introduce a TON type hint or a JSON-style value.
		// Keep the annotation and its assignment outside the patch.
		if s[i] == ':' && f.value < f.end && !strings.ContainsRune("{['\"", rune(s[f.value])) {
			if eq := strings.IndexByte(s[f.value:f.end], '='); eq >= 0 {
				f.value = skipTrivia(s, f.value+eq+1)
				if f.value >= f.end {
					return obj, fmt.Errorf("unsupported annotation on %s", f.key)
				}
			}
		}
		i = skipTrivia(s, f.end)
		if i < len(s) && s[i] == ',' {
			f.comma = i
			i = skipTrivia(s, i+1)
		}
		obj.fields = append(obj.fields, f)
	}
	return obj, fmt.Errorf("could not locate end of TON object")
}

func (obj tonObject) index(id string) int {
	for i, f := range obj.fields {
		if f.key == id {
			return i
		}
	}
	return -1
}

func (obj tonObject) insert(s, key, value, before, after string) (string, error) {
	field := key + " = " + value
	if !name.MatchString(key) || key == "true" || key == "false" || key == "null" || key == "undefined" {
		field = literal(key) + " = " + value
	}
	if s[0] == '[' {
		field = value
	}
	at := len(obj.fields)
	if before != "" || after != "" {
		anchor := before + after
		at = obj.index(anchor)
		if at < 0 {
			return "", fmt.Errorf("missing anchor %q", anchor)
		}
		if after != "" {
			at++
		}
	}
	if len(obj.fields) == 0 {
		return s[:obj.close] + field + s[obj.close:], nil
	}
	first := obj.fields[0].start
	sep := " "
	if line := strings.LastIndexByte(s[:first], '\n'); line >= 0 && strings.TrimSpace(s[line+1:first]) == "" {
		sep = s[line:first]
		if line > 0 && s[line-1] == '\r' {
			sep = "\r" + sep
		}
	}
	if at < len(obj.fields) {
		pos := obj.fields[at].start
		// Keep a standalone comment directly above its original member.
		start := strings.IndexAny(s, "{[") + 1
		if at > 0 {
			start = obj.fields[at-1].comma + 1
		}
		if start > 0 && start < pos {
			if offset := strings.IndexByte(s[start:pos], '/'); offset >= 0 {
				comment := start + offset
				line := strings.LastIndexByte(s[:comment], '\n') + 1
				if strings.TrimSpace(s[line:comment]) == "" {
					pos = comment
				}
			}
		}
		return s[:pos] + field + "," + sep + s[pos:], nil
	}
	last := obj.fields[len(obj.fields)-1]
	return s[:last.end] + "," + sep + field + s[last.end:], nil
}

func spliceField(s, key, value, before, after string) (string, error) {
	obj, err := locateObject(s)
	if err != nil {
		return "", err
	}
	return obj.splice(s, key, value, before, after)
}

func (obj tonObject) splice(s, key, value, before, after string) (string, error) {
	i := obj.index(key)
	if i < 0 {
		if value == "" {
			return s, nil
		}
		return obj.insert(s, key, value, before, after)
	}
	f := obj.fields[i]
	if value != "" {
		return s[:f.value] + value + s[f.end:], nil
	}
	// Keep trivia around the removed key and either separator.
	if f.comma >= 0 {
		return s[:f.start] + s[f.end:f.comma] + s[f.comma+1:], nil
	}
	if i > 0 && obj.fields[i-1].comma >= 0 {
		comma := obj.fields[i-1].comma
		return s[:comma] + s[comma+1:f.start] + s[f.end:], nil
	}
	return s[:f.start] + s[f.end:], nil
}

func locateCases(s string, cases []example) (tonObject, error) {
	var obj tonObject
	if !strings.HasPrefix(s, "[") {
		return obj, fmt.Errorf("expected a case array")
	}
	i := skipTrivia(s, 1)
	for _, c := range cases {
		if i >= len(s) || s[i] != '{' {
			return obj, fmt.Errorf("unsupported case layout")
		}
		f := tonField{key: c.ID, start: i, value: i, end: valueEnd(s, i), comma: -1}
		i = skipTrivia(s, f.end)
		if i < len(s) && s[i] == ',' {
			f.comma = i
			i = skipTrivia(s, i+1)
		}
		obj.fields = append(obj.fields, f)
	}
	if i >= len(s) || s[i] != ']' {
		return obj, fmt.Errorf("unsupported case array")
	}
	obj.close = i
	return obj, nil
}

func fieldValue(s, key string) (string, error) {
	obj, err := locateObject(s)
	if err != nil {
		return "", err
	}
	i := obj.index(key)
	if i < 0 {
		return "", fmt.Errorf("cannot locate field %q", key)
	}
	f := obj.fields[i]
	return s[f.value:f.end], nil
}

// JSON literals for individual strings and string lists are valid TON.
func literal(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
