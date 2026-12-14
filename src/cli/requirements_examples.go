package cli

import (
	"flag"
	"fmt"
	"strings"
)

// Keep each cell a separate argument. Explicit row boundaries make a missing
// cell an error instead of shifting every later value into another column.
func (opt editOptions) exampleFlags(f *flag.FlagSet) {
	p := opt.properties
	var table fields
	start := func(title string) error {
		if value, exists := p["examples"]; exists && value == nil {
			return fmt.Errorf("cannot clear and set examples")
		}
		table = fields{}
		if title != "" {
			table["title"] = title
		}
		tables, _ := p["examples"].([]any)
		p["examples"] = append(tables, table)
		return nil
	}
	f.Func("examples", "start an Examples table with this title", start)
	f.Func("example-column", "append a column name before the rows", func(value string) error {
		if table == nil {
			if err := start(""); err != nil {
				return err
			}
		}
		if table["rows"] != nil {
			return fmt.Errorf("declare example columns before the first row")
		}
		columns, _ := table["columns"].([]any)
		table["columns"] = append(columns, value)
		return nil
	})
	f.BoolFunc("example-row", "start a row of example cells", func(value string) error {
		if value != "true" || table["columns"] == nil {
			return fmt.Errorf("start an example row after its columns")
		}
		rows, _ := table["rows"].([]any)
		table["rows"] = append(rows, []any{})
		return nil
	})
	f.Func("example-cell", "append one string to the current row", func(value string) error {
		rows, _ := table["rows"].([]any)
		if len(rows) == 0 {
			return fmt.Errorf("start an example row before its cells")
		}
		i := len(rows) - 1
		rows[i] = append(rows[i].([]any), value)
		return nil
	})
	if opt.action == "update" {
		f.BoolFunc("clear-examples", "convert an outline to an ordinary scenario", func(value string) error {
			if _, set := p["examples"]; set || value != "true" {
				return fmt.Errorf("conflicting clear for examples")
			}
			p["examples"] = nil
			return nil
		})
	}
}

func validateExamples(value any) error {
	tables, _ := value.([]any)
	if len(tables) == 0 {
		return fmt.Errorf("expected one or more tables")
	}
	for i, v := range tables {
		table, _ := v.(fields)
		if err := checkProperties(table, "title columns rows"); err != nil {
			return err
		}
		if title, set := table["title"]; set {
			text, _ := title.(string)
			if !validGherkinLine(text) {
				return fmt.Errorf("invalid table %d title", i+1)
			}
		}
		columns, _ := table["columns"].([]any)
		rows, _ := table["rows"].([]any)
		if len(columns) == 0 || len(rows) == 0 {
			return fmt.Errorf("table %d needs columns and rows", i+1)
		}
		seen := map[string]bool{}
		for _, col := range columns {
			name, _ := col.(string)
			if !validGherkinLine(name) || seen[name] {
				return fmt.Errorf("table %d has an invalid or duplicate column %q", i+1, name)
			}
			seen[name] = true
		}
		for j, row := range rows {
			cells, _ := row.([]any)
			if len(cells) != len(columns) {
				return fmt.Errorf("table %d row %d has %d cells for %d columns", i+1, j+1, len(cells), len(columns))
			}
			for k, cell := range cells {
				text, ok := cell.(string)
				// Cucumber strips horizontal padding at the edges of a cell.
				if !ok || strings.Trim(text, " \t\v\f\u00a0") != text || strings.ContainsAny(text, "\x00\r\u0085\u2028\u2029") {
					return fmt.Errorf("table %d row %d column %d cannot round-trip as text", i+1, j+1, k+1)
				}
			}
		}
	}
	return nil
}

var escapeExampleCell = strings.NewReplacer("\\", "\\\\", "|", "\\|", "\n", "\\n")

// readTON has checked all tables, including those outside the selection.
func writeExamples(b *strings.Builder, tables []any) {
	writeRow := func(cells []any) {
		b.WriteString("      |")
		for _, cell := range cells {
			fmt.Fprintf(b, " %s |", escapeExampleCell.Replace(cell.(string)))
		}
		b.WriteByte('\n')
	}
	for _, v := range tables {
		table := v.(fields)
		b.WriteString("\n    Examples:")
		if title := stringField(table, "title"); title != "" {
			b.WriteString(" " + title)
		}
		b.WriteByte('\n')
		writeRow(table["columns"].([]any))
		for _, row := range table["rows"].([]any) {
			writeRow(row.([]any))
		}
	}
}
