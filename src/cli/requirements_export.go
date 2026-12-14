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

func exportRequirements(out io.Writer, root fields, hash string, selected, executors []string, dest string) error {
	feature := root["feature"].(fields)
	if len(executors) > 0 {
		tags := publicTags(feature)
		count := 0
		for i, tag := range executors {
			if !strings.HasPrefix(tag, "@") || len(tag) < 2 || slices.Contains(executors[:i], tag) || strings.ContainsAny(tag, " \r\n\t") {
				return fmt.Errorf("invalid or duplicate executor tag %q", tag)
			}
			if slices.Contains(tags, tag) {
				count++
			}
		}
		if count != 1 {
			return fmt.Errorf("%s: expected exactly one executor tag from %v", feature["id"], executors)
		}
	}
	rows, _ := root["scenarios"].([]any)
	statuses := map[string]string{}
	var source []string
	for _, row := range rows {
		s := row.(fields)
		id := stringField(s, "id")
		source = append(source, id)
		statuses[id] = stringField(s, "status")
	}
	wanted := map[string]bool{}
	for _, id := range selected {
		switch {
		case wanted[id]:
			return fmt.Errorf("duplicate scenario selection %q", id)
		case statuses[id] == "":
			return fmt.Errorf("missing scenario %q", id)
		case statuses[id] != "Approved":
			return fmt.Errorf("%s is %s, expected Approved", id, statuses[id])
		}
		wanted[id] = true
	}
	var b strings.Builder
	writeHeading(&b, feature, "", "Feature")
	if background, _ := stringsOf(feature, "background"); len(background) > 0 {
		b.WriteString("\n  Background:\n")
		writeStepLines(&b, background)
	}
	omitted := []fields{}
	var generated []string
	for _, row := range rows {
		s := row.(fields)
		id := stringField(s, "id")
		reason := statuses[id]
		if reason == "Approved" {
			reason = ""
			if len(selected) > 0 && !wanted[id] {
				reason = "not selected"
			}
		}
		if reason != "" {
			omitted = append(omitted, fields{"id": id, "reason": reason})
			continue
		}
		lines, err := stringsOf(s, "steps")
		if err != nil || len(lines) == 0 {
			return fmt.Errorf("%s: cannot emit approved scenario", id)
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
		generated = append(generated, id)
	}
	if len(generated) == 0 {
		return fmt.Errorf("%s: no approved scenarios", feature["id"])
	}
	headings := strings.Count(b.String(), "\n  Scenario: ") + strings.Count(b.String(), "\n  Scenario Outline: ")
	if len(selected) > 0 && len(generated) != len(selected) || headings != len(generated) {
		return fmt.Errorf("incomplete scenario export for %s", feature["id"])
	}
	if dest == "" {
		_, err := io.WriteString(out, b.String())
		return err
	}
	if err := createOutput(dest, []byte(b.String())); err != nil {
		return err
	}
	report := fields{"feature": feature["id"], "path": stringField(feature, "path"), "sha256": hash, "source": source, "generated": generated, "omitted": omitted}
	_, err := out.Write(encode(report))
	return err
}
