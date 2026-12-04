package tui

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("63"))

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
)

func (m Model) View() string {
	switch m.screen {
	case selectScreen:
		return m.selectView()
	case createScreen:
		return m.createView()
	case dataScreen:
		return m.dataView()
	default:
		return ""
	}
}

func (m Model) selectView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Load a database"))
	b.WriteString("\n\n")

	if len(m.databases) == 0 {
		b.WriteString(mutedStyle.Render("No databases found in ./db/."))
		b.WriteString("\n\n")
	}

	for i, database := range m.databases {
		if i == m.cursor {
			b.WriteString(selectedStyle.Render("> " + database.Name))
		} else {
			b.WriteString("  " + database.Name)
		}
		b.WriteString("\n")
	}

	createLabel := "Create new database"
	if m.cursor == len(m.databases) {
		b.WriteString(selectedStyle.Render("> " + createLabel))
	} else {
		b.WriteString("  " + createLabel)
	}
	b.WriteString("\n")

	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render(m.err.Error()))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("↑/↓ move • enter select • n new • q quit"))
	b.WriteString("\n")

	return b.String()
}

func (m Model) createView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Create a new database"))
	b.WriteString("\n\n")
	b.WriteString("Name (alphanumeric characters only):\n\n")
	b.WriteString(m.input.View())
	b.WriteString("\n")

	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render(m.err.Error()))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("enter create • esc cancel"))
	b.WriteString("\n")

	return b.String()
}

func (m Model) dataView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Database contents"))
	b.WriteString("\n\n")

	if m.summary == nil {
		b.WriteString("No database loaded.\n")
		return b.String()
	}

	fmt.Fprintf(&b, "Database: %s\n", m.selected.Name)
	fmt.Fprintf(&b, "Total records: %d\n\n", m.summary.RecordCount)

	if len(m.summary.Rows) == 0 {
		b.WriteString("No records.\n")
	} else {
		fmt.Fprintf(&b, "Showing %d row(s):\n\n", len(m.summary.Rows))
		b.WriteString(renderTable(m.summary.Columns, m.summary.Rows))
	}

	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("esc back • q quit"))
	b.WriteString("\n")

	return b.String()
}

func renderTable(columns []string, rows [][]string) string {
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 0, 4, 2, ' ', 0)

	writeRow := func(row []string) {
		for i, cell := range row {
			if i > 0 {
				fmt.Fprint(w, "\t")
			}
			fmt.Fprint(w, cleanCell(cell))
		}
		fmt.Fprintln(w)
	}

	writeRow(columns)

	separators := make([]string, len(columns))
	for i, column := range columns {
		width := len([]rune(cleanCell(column)))
		if width < 3 {
			width = 3
		}
		if width > 24 {
			width = 24
		}
		separators[i] = strings.Repeat("-", width)
	}
	writeRow(separators)

	for _, row := range rows {
		writeRow(row)
	}

	w.Flush()
	return b.String()
}

func cleanCell(value string) string {
	value = strings.NewReplacer(
		"\t", " ",
		"\n", " ",
		"\r", " ",
	).Replace(value)

	runes := []rune(value)
	if len(runes) > 48 {
		return string(runes[:45]) + "..."
	}

	return value
}
