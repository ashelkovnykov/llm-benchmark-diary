package tui

import (
	"fmt"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"sqlnav/internal/db"
)

// View implements tea.Model.
func (m Model) View() string {
	switch m.screen {
	case screenCreate:
		return m.createView()
	case screenViewer:
		return m.viewerView()
	default:
		return m.pickerView()
	}
}

func (m Model) pickerView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("sqlnav") + "\n")
	b.WriteString(helpStyle.Render("databases in "+m.dir) + "\n\n")

	if len(m.names) == 0 {
		b.WriteString(helpStyle.Render("  (none yet)") + "\n")
	}
	for i, n := range m.names {
		b.WriteString(m.line(i, n+db.Ext) + "\n")
	}
	b.WriteString(m.line(len(m.names), "+ create new database") + "\n")

	b.WriteString("\n" + helpStyle.Render("↑/↓ move · enter open · n new · r refresh · q quit"))
	b.WriteString(m.errorLine())
	return b.String() + "\n"
}

func (m Model) createView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("new database") + "\n")
	b.WriteString(helpStyle.Render("alphanumeric characters only, must be unique") + "\n\n")
	b.WriteString(m.input.View() + "\n")
	b.WriteString("\n" + helpStyle.Render("enter create · esc back · ctrl+c quit"))
	b.WriteString(m.errorLine())
	return b.String() + "\n"
}

func (m Model) viewerView() string {
	if m.current == nil {
		return "no database loaded\n"
	}

	var b strings.Builder
	b.WriteString(titleStyle.Render(m.current.Name))
	b.WriteString(helpStyle.Render("  "+m.current.Path) + "\n")
	b.WriteString(fmt.Sprintf("total records: %d\n\n", m.count))

	if len(m.rows) == 0 {
		b.WriteString(helpStyle.Render("(no rows)") + "\n")
	} else {
		b.WriteString(renderTable(m.cols, m.rows))
		b.WriteString(helpStyle.Render(fmt.Sprintf("showing %d of %d rows", len(m.rows), m.count)) + "\n")
	}

	b.WriteString("\n" + helpStyle.Render("r reload · b/esc back · q quit"))
	b.WriteString(m.errorLine())
	return b.String() + "\n"
}

func (m Model) line(i int, text string) string {
	if i == m.cursor {
		return selStyle.Render("› " + text)
	}
	return itemStyle.Render(text)
}

func (m Model) errorLine() string {
	if m.errMsg == "" {
		return ""
	}
	return "\n" + errStyle.Render("error: "+m.errMsg)
}

var cellCleaner = strings.NewReplacer("\t", " ", "\n", " ", "\r", "")

func renderTable(cols []string, rows [][]string) string {
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 0, 4, 2, ' ', 0)

	fmt.Fprintln(w, strings.Join(cols, "\t"))

	sep := make([]string, len(cols))
	for i, c := range cols {
		sep[i] = strings.Repeat("-", utf8.RuneCountInString(c))
	}
	fmt.Fprintln(w, strings.Join(sep, "\t"))

	for _, r := range rows {
		cells := make([]string, len(r))
		for i, c := range r {
			cells[i] = cellCleaner.Replace(c)
		}
		fmt.Fprintln(w, strings.Join(cells, "\t"))
	}
	w.Flush()
	return b.String()
}
