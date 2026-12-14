package cli

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/DevPossible/devpossible-ton/src/Go"
)

//go:embed schemas/*.ton
var schemas embed.FS

//go:embed TON-LICENSE
var tonLicense string

// Reject lossy projections before TON metadata can turn into ordinary fields
// or undefined can collapse into an explicit null in a test vector.
func checkValues(value any) error {
	switch v := value.(type) {
	case *ton.Object:
		if v.ClassName != "" || len(v.Children) != 0 {
			return fmt.Errorf(": use named LDL properties instead of TON classes or anonymous children")
		}
		seen := map[string]bool{}
		for key, child := range v.Properties {
			folded := strings.ToLower(key)
			if seen[folded] {
				return fmt.Errorf("duplicate key %q", key)
			}
			seen[folded] = true
			if err := checkValues(child); err != nil {
				return fmt.Errorf("/%s%w", key, err)
			}
		}
	case []any:
		for i, child := range v {
			if err := checkValues(child); err != nil {
				return fmt.Errorf("/%d%w", i, err)
			}
		}
	case ton.Undefined:
		return fmt.Errorf(": undefined has no LDL representation")
	}
	return nil
}

func readTON(data []byte) ([]byte, error) {
	return projectTON(data, nil)
}

func decode(data []byte, out any) error {
	_, err := projectTON(data, out)
	return err
}

func projectTON(data []byte, out any) ([]byte, error) {
	options := ton.ParseOptions{Strict: true, MaxDepth: 64}
	doc, err := ton.Parse(string(data), options)
	if err != nil {
		return nil, err
	}
	if doc.Root == nil {
		return nil, fmt.Errorf("expected an LDL object")
	}
	if err := checkValues(doc.Root); err != nil {
		return nil, fmt.Errorf("LDL%w", err)
	}
	format, _ := doc.Root.Properties["format"].(string)
	var profile string
	switch format {
	case "ldl-consumer-draft/1":
		profile = "consumer"
	case "ldl-draft/1":
		profile = "function"
	case "ldl-draft/3":
		profile = "domain"
	case "ldl-application-draft/1":
		profile = "application"
	case "ldl-acceptance-draft/1":
		profile = "acceptance"
	case "ldl-bindings-draft/1":
		profile = "bindings"
	case "ldl-governance-draft/1":
		profile = "governance"
	case "ldl-governance-consumer-draft/1":
		profile = "governance-consumer"
	case "ldl-governance-exceptions-draft/1":
		profile = "governance-exceptions"
	default:
		return nil, fmt.Errorf("missing or unsupported LDL format %q", format)
	}
	// The author may add checks, but cannot replace the CLI's schema or
	// manufacture required fields by defining defaults in a source document.
	schema, err := schemas.ReadFile("schemas/" + profile + ".ton")
	if err != nil {
		return nil, err
	}
	trusted, err := ton.Parse(string(schema), options)
	if err != nil {
		return nil, fmt.Errorf("%s schema: %w", profile, err)
	}
	trusted.Root = doc.Root
	if err := trusted.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", format, err)
	}
	raw, err := json.Marshal(doc.Data())
	if err != nil {
		return nil, err
	}
	if err := doc.Validate(); err != nil {
		return nil, fmt.Errorf("author schema: %w", err)
	}
	after, err := json.Marshal(doc.Data())
	if err != nil || !bytes.Equal(raw, after) {
		return nil, fmt.Errorf("TON defaults changed the LDL document; declare values explicitly")
	}
	if profile == "domain" || profile == "acceptance" || profile == "application" {
		keys, err := checkNestedKeys(data, raw)
		if err != nil {
			return nil, err
		}
		if profile != "application" {
			if err := checkCaseLinks(raw, profile, keys); err != nil {
				return nil, err
			}
		}
	}
	// Reading or explaining governance must check the same local references.
	if out == nil {
		switch profile {
		case "function":
			out = &library{}
		case "governance-consumer":
			out = &governanceRequest{}
		case "governance-exceptions":
			out = &exceptionReview{}
		}
	}
	g, wantGovernance := out.(*governance)
	if wantGovernance && profile != "governance" {
		return nil, fmt.Errorf("expected a governance library")
	}
	if profile == "governance" && out == nil {
		g = &governance{}
		out = g
	}
	if out != nil {
		d := json.NewDecoder(bytes.NewReader(raw))
		d.DisallowUnknownFields()
		if err := d.Decode(out); err != nil {
			return nil, err
		}
	}
	if profile == "function" {
		var keys entityKeys
		if l, ok := out.(*library); ok {
			if err := l.resolveKeys(); err != nil {
				return nil, err
			}
			keys = l.Keys
		}
		if _, err := keyReferences(string(raw), keys, nil); err != nil {
			return nil, err
		}
	}
	if g != nil {
		if err := g.validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", format, err)
		}
		if _, err := keyReferences(string(raw), g.Keys, nil); err != nil {
			return nil, err
		}
	}
	if request, ok := out.(*governanceRequest); ok {
		if err := request.validate(); err != nil {
			return nil, err
		}
	}
	return raw, nil
}

func readDocument(out io.Writer, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: ldl read FILE")
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	raw, err := readTON(data)
	if err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	_, err = fmt.Fprintln(out, string(raw))
	return err
}
