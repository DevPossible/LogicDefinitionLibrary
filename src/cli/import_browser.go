package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/term"
)

type importBrowser struct {
	source, target          string
	entries                 []importEntry
	folded                  map[string]bool
	cursor, offset, skipped int
	confirming              bool
	message                 string
}

type importRow struct {
	label string
	dir   string
	item  *importEntry
}

func displayPath(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return '�'
		}
		return r
	}, s)
}

func (b *importBrowser) selection() []importEntry {
	var selected []importEntry
	for _, item := range b.entries {
		if item.selected {
			selected = append(selected, item)
		}
	}
	return selected
}

func (b *importBrowser) rows() []importRow {
	seen := map[string]bool{}
	var rows []importRow
	for i := range b.entries {
		item := &b.entries[i]
		parts := strings.Split(item.name, "/")
		depth := 0
		dir := ""
		for _, folder := range parts[:len(parts)-1] {
			dir = path.Join(dir, folder)
			if !seen[dir] {
				marker := "[-] "
				if b.folded[dir] {
					marker = "[+] "
				}
				rows = append(rows, importRow{label: strings.Repeat("  ", depth) + marker + folder + "/", dir: dir})
				seen[dir] = true
			}
			if b.folded[dir] {
				break
			}
			depth++
		}
		if depth == len(parts)-1 {
			box := "[ ] "
			if item.selected {
				box = "[x] "
			}
			rows = append(rows, importRow{label: strings.Repeat("  ", depth) + box + path.Base(item.name), item: item})
		}
	}
	return rows
}

func fitImportText(s string, width int) string {
	text := []rune(displayPath(s))
	if len(text) > width {
		start := width / 2
		text = append(append(text[:start:start], '…'), text[len(text)-(width-start-1):]...)
	}
	return string(text) + strings.Repeat(" ", width-len(text))
}

func (b *importBrowser) screen(rows []importRow, width, height int, interactive bool) string {
	selected := b.selection()
	width = max(40, width-1)
	left := (width - 3) * 55 / 100
	right := width - left - 3
	var view strings.Builder
	line := func(text string) { view.WriteString(fitImportText(text, width) + "\r\n") }
	pair := func(a, c string) {
		cell := fitImportText(a, left)
		if interactive && strings.HasPrefix(a, ">") {
			cell = "\x1b[7m" + cell + "\x1b[0m"
		}
		view.WriteString(cell + " | " + fitImportText(c, right) + "\r\n")
	}
	line("LDL  /  Library import")
	line("From  " + b.source)
	line("To    " + b.target)
	line(strings.Repeat("-", width))
	pair(fmt.Sprintf("Library (%d)", len(b.entries)), fmt.Sprintf("Selected (%d)", len(selected)))
	start := b.cursor / height * height
	b.offset = min(b.offset, max(0, len(selected)-height))
	for i := 0; i < height; i++ {
		a, c := "", ""
		if n := start + i; n < len(rows) {
			pointer := " "
			if n == b.cursor {
				pointer = ">"
			}
			a = fmt.Sprintf("%s%3d  %s", pointer, n+1, rows[n].label)
		}
		if n := b.offset + i; n < len(selected) {
			c = fmt.Sprintf("%3d  %s", n+1, selected[n].name)
		}
		pair(a, c)
	}
	line(strings.Repeat("-", width))
	note := fmt.Sprintf("Row %d/%d", b.cursor+1, len(rows))
	if b.skipped > 0 {
		note += fmt.Sprintf("  |  %d invalid or non-LDL skipped", b.skipped)
	}
	if item := rows[b.cursor].item; item != nil {
		note += "  |  " + item.name
	}
	if b.message != "" {
		note = b.message
	}
	line(note)
	if interactive {
		line("Up/Down move   Space toggle   Enter review   Q cancel")
		line("A all   Left/Right fold/open   PgUp/PgDn page   [ ] page selection")
	} else {
		line("Number toggle/fold   a all   n/p page   [ ] page selection")
		line("import review   q cancel")
	}
	if b.confirming {
		fmt.Fprintf(&view, "Copy %d selected files? [y/N] ", len(selected))
	} else {
		view.WriteString("Choose > ")
	}
	return view.String()
}

func readImportKey(r *bufio.Reader) (string, error) {
	c, err := r.ReadByte()
	if err != nil {
		return "", err
	}
	switch c {
	case 3, 4:
		return "q", nil
	case ' ':
		return "toggle", nil
	case '\r', '\n':
		return "import", nil
	case 27:
		// Consume a complete cursor or paging sequence.
		prefix, err := r.ReadByte()
		if err != nil || prefix != '[' && prefix != 'O' {
			return "", err
		}
		key, err := r.ReadByte()
		if err != nil {
			return "", err
		}
		if key == '5' || key == '6' {
			if tail, err := r.ReadByte(); err != nil || tail != '~' {
				return "", err
			}
		}
		return map[byte]string{'A': "up", 'B': "down", 'C': "right", 'D': "left", '5': "p", '6': "n"}[key], nil
	}
	return strings.ToLower(string(c)), nil
}

func (b *importBrowser) action(cmd string, rows []importRow, height int) (done, accepted bool) {
	b.message = ""
	if cmd == "q" {
		return true, false
	}
	if b.confirming {
		b.confirming = false
		return cmd == "y", cmd == "y"
	}
	if number, err := strconv.Atoi(cmd); err == nil && number >= 1 && number <= len(rows) {
		b.cursor = number - 1
		cmd = "toggle"
	}
	row := rows[b.cursor]
	switch cmd {
	case "up", "k":
		b.cursor = max(0, b.cursor-1)
	case "down", "j":
		b.cursor = min(len(rows)-1, b.cursor+1)
	case "p":
		b.cursor = max(0, b.cursor-height)
	case "n":
		b.cursor = min(len(rows)-1, b.cursor+height)
	case "[":
		b.offset = max(0, b.offset-height)
	case "]":
		b.offset += height
	case "a":
		all := len(b.selection()) == len(b.entries)
		for i := range b.entries {
			b.entries[i].selected = !all
		}
		b.offset = 0
	case "toggle", "left", "right":
		if row.dir != "" {
			b.folded[row.dir] = cmd == "left" || cmd == "toggle" && !b.folded[row.dir]
		} else if cmd == "toggle" {
			row.item.selected = !row.item.selected
		}
	case "import":
		if len(b.selection()) == 0 {
			b.message = "Select at least one file first."
		} else {
			b.confirming = true
		}
	default:
		b.message = "Unknown command. Choose a row or press q to cancel."
	}
	return false, false
}

func (b *importBrowser) run(in io.Reader, out io.Writer) (bool, error) {
	input, isFile := in.(*os.File)
	output, isConsole := out.(*os.File)
	interactive := isFile && isConsole && term.IsTerminal(int(input.Fd())) && term.IsTerminal(int(output.Fd())) && os.Getenv("TERM") != "dumb"
	if interactive {
		restore, err := enableImportDisplay(output)
		if err != nil {
			return false, err
		}
		defer restore()
		state, err := term.MakeRaw(int(input.Fd()))
		if err != nil {
			return false, err
		}
		defer term.Restore(int(input.Fd()), state)
		fmt.Fprint(out, "\x1b[?1049h\x1b[?25l")
		defer fmt.Fprint(out, "\x1b[?25h\x1b[?1049l")
	}
	reader := bufio.NewReader(in)
	for {
		rows := b.rows()
		width, height := 92, min(18, len(rows))
		if interactive {
			w, h, err := term.GetSize(int(output.Fd()))
			if err != nil {
				return false, err
			}
			if w < 50 || h < 12 {
				return false, fmt.Errorf("LibraryImport needs a terminal at least 50 columns by 12 rows")
			}
			width, height = w, h-10
			fmt.Fprint(out, "\x1b[H\x1b[2J")
		}
		if _, err := io.WriteString(out, b.screen(rows, width, height, interactive)); err != nil {
			return false, err
		}
		var cmd string
		var err error
		if interactive {
			cmd, err = readImportKey(reader)
		} else {
			cmd, err = reader.ReadString('\n')
			cmd = strings.ToLower(strings.TrimSpace(cmd))
			fmt.Fprintln(out)
		}
		if err == io.EOF {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if done, ok := b.action(cmd, rows, height); done {
			return ok, nil
		}
	}
}
