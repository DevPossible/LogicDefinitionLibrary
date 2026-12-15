package cli

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/DevPossible/devpossible-ton/src/Go"
)

//go:embed schemas/*.ton
var schemas embed.FS

//go:embed TON-LICENSE
var tonLicense string

// The specification, profile revision, CLI release and library version
// evolve independently. Never infer a version from a profile or a filename.
const (
	specUnkeyed = "1.0"
	specKeyed   = "1.1"
)

var specField = regexp.MustCompile(`^(specVersion|"specVersion"|'specVersion')[\s/:=]`)

func checkSpec(text string, root *ton.Object, embedded bool) error {
	registry, keyed := root.Properties["entityKeys"]
	expected := specUnkeyed
	if keyed {
		expected = specKeyed
		if _, ok := registry.(*ton.Object); !ok {
			return fmt.Errorf("entityKeys must be an object")
		}
	}
	version, ok := root.Properties["specVersion"].(string)
	if !ok || version == "" {
		return fmt.Errorf("LDL requires specVersion = %q as the first property", expected)
	}
	if version != specUnkeyed && version != specKeyed {
		return fmt.Errorf("unsupported LDL specVersion %q (supported versions are %s and %s)", version, specUnkeyed, specKeyed)
	}
	if version != expected {
		return fmt.Errorf("expected specVersion = %q (use %s without entityKeys and %s with entityKeys)", expected, specUnkeyed, specKeyed)
	}
	// Embedded governance is already projected through a map, which loses
	// source order. Only the root of a file must start with the header.
	if !embedded {
		i := skipTrivia(text, 0)
		if i == len(text) || text[i] != '{' || !specField.MatchString(text[skipTrivia(text, i+1):]) {
			return fmt.Errorf("specVersion must be the first LDL property")
		}
	}
	return nil
}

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
	return projectTON(data, nil, documentInput)
}

func decode(data []byte, out any) error {
	_, err := projectTON(data, out, documentInput)
	return err
}

type inputKind int

const (
	documentInput inputKind = iota
	inlineInput
	memberInput
)

func projectTON(data []byte, out any, input inputKind) ([]byte, error) {
	return projectWithComments(data, out, input, nil)
}

func projectWithComments(data []byte, out any, input inputKind, comments *[]string) ([]byte, error) {
	options := ton.ParseOptions{Strict: true, MaxDepth: 64}
	doc, err := ton.Parse(string(data), options)
	if err != nil {
		return nil, err
	}
	if doc.Root == nil {
		return nil, fmt.Errorf("expected an LDL object")
	}
	if err := checkSpec(string(data), doc.Root, input == inlineInput); err != nil {
		return nil, err
	}
	if err := checkValues(doc.Root); err != nil {
		return nil, fmt.Errorf("LDL%w", err)
	}
	format, _ := doc.Root.Properties["format"].(string)
	var profile string
	switch format {
	case "ldl-adoption-draft/1":
		profile = "adoption"
	case "ldl-bundle-draft/1":
		if input != documentInput {
			return nil, fmt.Errorf("nested bundles are unsupported")
		}
		profile = "bundle"
	case "ldl-changes-draft/1":
		profile = "changes"
	case "ldl-workspace-draft/1":
		profile = "workspace"
	case "ldl-consumer-draft/1":
		profile = "consumer"
	case projectFormat:
		profile = "project"
	case releaseFormat:
		profile = "release"
	case feedsFormat:
		profile = "feeds"
	case "ldl-draft/1":
		profile = "function"
	case "ldl-draft/3":
		profile = "domain"
	case "ldl-application-draft/1":
		profile = "application"
	case "ldl-acceptance-draft/1":
		profile = "acceptance"
	case requirementsFormat:
		profile = "requirements"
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
	if doc.Root.Properties["specVersion"] == specKeyed {
		switch profile {
		case "function", "domain", "acceptance", "requirements", "application", "governance", "consumer", "project", "bindings":
		default:
			return nil, fmt.Errorf("%s does not support entityKeys", format)
		}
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
	if profile == "domain" || profile == "acceptance" || profile == "requirements" || profile == "application" || profile == "bindings" || profile == "consumer" || profile == "project" {
		keys, err := checkNestedKeys(data, raw)
		if err != nil {
			return nil, err
		}
		if profile == "requirements" {
			if err := validateRequirements(raw, keys); err != nil {
				return nil, fmt.Errorf("%s: %w", format, err)
			}
		}
		if profile == "domain" || profile == "acceptance" {
			if err := checkCaseLinks(raw, profile, keys); err != nil {
				return nil, err
			}
		}
	}
	// Reading or explaining governance must check the same local references.
	if out == nil {
		switch profile {
		case "adoption":
			out = &adoptionRequest{}
		case "bundle":
			out = &bundle{}
		case "release":
			out = &releaseIndex{}
		case "changes":
			out = &changeSet{}
		case "workspace":
			out = &workspaceManifest{}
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
		if _, err := keyReferences(string(raw), keys, nil, false); err != nil {
			return nil, err
		}
	}
	if g != nil {
		if err := g.validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", format, err)
		}
		if _, err := keyReferences(string(raw), g.Keys, nil, false); err != nil {
			return nil, err
		}
	}
	if request, ok := out.(*governanceRequest); ok {
		if err := request.validate(); err != nil {
			return nil, err
		}
	}
	if b, ok := out.(*bundle); ok {
		if err := b.validate(); err != nil {
			return nil, err
		}
	}
	if r, ok := out.(*releaseIndex); ok {
		if err := r.validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", format, err)
		}
	}
	if comments != nil {
		*comments = doc.Comments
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
	// JSON map encoding sorts keys. Restore the file header in adapter
	// output without converting exact numeric values through float64.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	version := fields["specVersion"]
	delete(fields, "specVersion")
	rest, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "{\"specVersion\":%s,%s\n", version, rest[1:])
	return err
}
