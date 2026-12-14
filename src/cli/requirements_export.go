package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

// ID tags can occupy an explicit position in the source. Otherwise append
// the public ID after the author's tags. Local keys never become selectors.
func publicTags(record fields) []string {
	tags, _ := stringsOf(record, "tags") // validated by readTON
	id := "@" + stringField(record, "id")
	if !slices.Contains(tags, id) {
		tags = append(tags, id)
	}
	return tags
}

func writeHeading(b *strings.Builder, record fields, indent, keyword string) {
	fmt.Fprintf(b, "%s%s\n%s%s: %s\n", indent, strings.Join(publicTags(record), " "), indent, keyword, record["title"])
	if description := stringField(record, "description"); description != "" {
		for _, line := range strings.Split(description, "\n") {
			fmt.Fprintf(b, "%s  %s\n", indent, line)
		}
	}
}

func writeStepLines(b *strings.Builder, lines []string) {
	for _, line := range lines {
		fmt.Fprintf(b, "    %s\n", line)
	}
}

type featureReport struct {
	Feature      string   `json:"feature"`
	Path         string   `json:"path"`
	Input        string   `json:"input,omitempty"`
	SHA256       string   `json:"sha256"`
	Source       []string `json:"source"`
	Generated    []string `json:"generated"`
	Omitted      []fields `json:"omitted"`
	OutputSHA256 string   `json:"outputSha256,omitempty"`
}

// The selection spans the whole workspace. Defer missing-ID checks until
// every document has been visited, including drafts outside the selection.
type scenarioSelection struct {
	requested map[string]bool
	public    map[string]bool
	emitted   int
}

func selectScenarios(ids []string) (*scenarioSelection, error) {
	s := &scenarioSelection{requested: map[string]bool{}, public: map[string]bool{}}
	for _, id := range ids {
		if _, ok := s.requested[id]; ok {
			return nil, fmt.Errorf("duplicate scenario selection %q", id)
		}
		s.requested[id] = false
	}
	return s, nil
}

func (s *scenarioSelection) claim(id string) error {
	if s.public[id] {
		return fmt.Errorf("duplicate public ID %q", id)
	}
	s.public[id] = true
	return nil
}

func (s *scenarioSelection) verify(ids []string) error {
	for _, id := range ids {
		if !s.requested[id] {
			return fmt.Errorf("missing scenario %q", id)
		}
	}
	if s.emitted == 0 {
		return fmt.Errorf("no approved scenarios")
	}
	if len(ids) > 0 && s.emitted != len(ids) {
		return fmt.Errorf("incomplete scenario export")
	}
	return nil
}

func exportRequirements(out io.Writer, root fields, hash string, selected, executors []string, dest string) error {
	selection, err := selectScenarios(selected)
	if err != nil {
		return err
	}
	report := featureReport{SHA256: hash}
	data, err := selection.render(root, executors, &report)
	if err != nil {
		return err
	}
	if err := selection.verify(selected); err != nil {
		return err
	}
	if dest == "" {
		_, err = out.Write(data)
		return err
	}
	if err := createOutput(dest, data); err != nil {
		return err
	}
	_, err = out.Write(encode(report))
	return err
}

func (selection *scenarioSelection) render(root fields, executors []string, report *featureReport) ([]byte, error) {
	feature := root["feature"].(fields)
	if len(executors) > 0 {
		tags := publicTags(feature)
		count := 0
		for i, tag := range executors {
			if !strings.HasPrefix(tag, "@") || len(tag) < 2 || slices.Contains(executors[:i], tag) || strings.ContainsAny(tag, " \r\n\t") {
				return nil, fmt.Errorf("invalid or duplicate executor tag %q", tag)
			}
			if slices.Contains(tags, tag) {
				count++
			}
		}
		if count != 1 {
			return nil, fmt.Errorf("%s: expected exactly one executor tag from %v", feature["id"], executors)
		}
	}
	rows, _ := root["scenarios"].([]any)

	report.Feature = stringField(feature, "id")
	report.Path = stringField(feature, "path")
	if err := selection.claim(report.Feature); err != nil {
		return nil, err
	}
	report.Source = []string{}
	report.Generated = []string{}
	report.Omitted = []fields{}
	var b strings.Builder
	writeHeading(&b, feature, "", "Feature")
	if background, _ := stringsOf(feature, "background"); len(background) > 0 {
		b.WriteString("\n  Background:\n")
		writeStepLines(&b, background)
	}
	for _, row := range rows {
		s := row.(fields)
		id := stringField(s, "id")
		if err := selection.claim(id); err != nil {
			return nil, err
		}
		report.Source = append(report.Source, id)
		reason := stringField(s, "status")
		_, requested := selection.requested[id]
		if requested && reason != "Approved" {
			return nil, fmt.Errorf("%s is %s, expected Approved", id, reason)
		}
		if reason == "Approved" {
			reason = ""
			if len(selection.requested) > 0 && !requested {
				reason = "not selected"
			}
		}
		if reason != "" {
			report.Omitted = append(report.Omitted, fields{"id": id, "reason": reason})
			continue
		}
		lines, err := stringsOf(s, "steps")
		if err != nil || len(lines) == 0 {
			return nil, fmt.Errorf("%s: cannot emit approved scenario", id)
		}
		b.WriteByte('\n')
		tables, _ := s["examples"].([]any)
		keyword := "Scenario"
		if len(tables) > 0 {
			keyword = "Scenario Outline"
		}
		writeHeading(&b, s, "  ", keyword)
		writeStepLines(&b, lines)
		writeExamples(&b, tables)
		report.Generated = append(report.Generated, id)
		if requested {
			selection.requested[id] = true
		}
		selection.emitted++
	}

	if len(report.Generated) == 0 {
		return nil, nil
	}
	headings := strings.Count(b.String(), "\n  Scenario: ") + strings.Count(b.String(), "\n  Scenario Outline: ")
	if headings != len(report.Generated) {
		return nil, fmt.Errorf("incomplete scenario export for %s", report.Feature)
	}
	data := []byte(b.String())
	report.OutputSHA256 = digest(data)
	return data, nil
}
