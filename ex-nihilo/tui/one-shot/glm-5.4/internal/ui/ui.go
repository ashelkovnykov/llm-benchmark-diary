package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"sqltui/internal/db"
)

type mode int

const (
	modeSelect mode = iota
	modeCreate
	modeView
)

type loadedMsg struct {
	name    string
	count   int64
	columns []string
	rows    [][]string
	err     error
}

type Model struct {
	mode     mode
	dbs      []string
	cursor   int
	input    textinput.Model
	inputErr string
	loadErr  string

	name    string
	count   int64
	columns []string
	rows    [][]string
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	selStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
)

func Run() error {
	dbs, err := db.List()
	if err != nil {
		return err
	}
	ti := textinput.New()
	ti.Placeholder = "mydb"
	ti.CharLimit = 64
	ti.Width = 40

	m := &Model{dbs: dbs, input: ti}
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}

func (m *Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.mode {
		case modeSelect:
			return m.updateSelect(msg)
		case modeCreate:
			return m.updateCreate(msg)
		case modeView:
			return m.updateView(msg)
		}
	case loadedMsg:
		if msg.err != nil {
			m.loadErr = msg.err.Error()
			m.mode = modeSelect
			return m, nil
		}
		m.name, m.count, m.columns, m.rows = msg.name, msg.count, msg.columns, msg.rows
		m.loadErr = ""
		m.mode = modeView
		return m, nil
	}
	if m.mode == modeCreate {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) updateSelect(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "down", "j":
		if m.cursor < len(m.dbs) { // +1 for "create" entry
			m.cursor++
		}
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "enter":
		if m.cursor == 0 { // "Create new database"
			m.inputErr = ""
			m.input.SetValue("")
			m.mode = modeCreate
			return m, m.input.Focus()
		}
		name := m.dbs[m.cursor-1]
		return m, loadCmd(name)
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m *Model) updateCreate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeSelect
		return m, nil
	case "enter":
		name := m.input.Value()
		if err := db.ValidateName(name); err != nil {
			m.inputErr = err.Error()
			return m, nil
		}
		if err := db.Create(name); err != nil {
			m.inputErr = err.Error()
			return m, nil
		}
		m.inputErr = ""
		return m, loadCmd(name)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) updateView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		dbs, err := db.List()
		if err == nil {
			m.dbs = dbs
		}
		m.cursor = 0
		m.mode = modeSelect
		return m, nil
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func loadCmd(name string) tea.Cmd {
	return func() tea.Msg {
		count, columns, rows, err := db.Load(name)
		return loadedMsg{name, count, columns, rows, err}
	}
}

func (m *Model) View() string {
	switch m.mode {
	case modeCreate:
		return m.viewCreate()
	case modeView:
		return m.viewView()
	default:
		return m.viewSelect()
	}
}

func (m *Model) viewSelect() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Select a database") + "\n\n")
	b.WriteString(renderItem(m.cursor == 0, "Create a new database"))
	for i, name := range m.dbs {
		b.WriteString(renderItem(m.cursor == i+1, name))
	}
	b.WriteString("\n↑/↓ move • enter select • q quit\n")
	if m.loadErr != "" {
		b.WriteString(errStyle.Render(m.loadErr) + "\n")
	}
	return b.String()
}

func (m *Model) viewCreate() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("New database") + "\n\n")
	b.WriteString("Name: " + m.input.View() + "\n\n")
	if m.inputErr != "" {
		b.WriteString(errStyle.Render("Invalid name: "+m.inputErr) + "\n\n")
	}
	b.WriteString("enter create • esc back\n")
	return b.String()
}

func (m *Model) viewView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Database: "+m.name) + "\n\n")
	b.WriteString(fmt.Sprintf("Total records: %d\n\n", m.count))

	if len(m.columns) > 0 {
		table := make([][]string, 0, len(m.rows)+1)
		table = append(table, m.columns)
		table = append(table, m.rows...)
		b.WriteString(renderTable(table))
	} else {
		b.WriteString("(no records)\n")
	}
	b.WriteString("\nesc back • q quit\n")
	return b.String()
}

func renderItem(selected bool, text string) string {
	if selected {
		return selStyle.Render("➜ "+text) + "\n"
	}
	return "  " + text + "\n"
}

func renderTable(rows [][]string) string {
	if len(rows) == 0 || len(rows[0]) == 0 {
		return ""
	}
	cols := len(rows[0])
	widths := make([]int, cols)
	for _, r := range rows {
		for i, c := range r {
			if len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	var b strings.Builder
	writeRow := func(r []string) {
		for i, c := range r {
			b.WriteString(fmt.Sprintf(" %-*s |", widths[i], c))
		}
		b.WriteString("\n")
	}
	writeRow(rows[0])
	for _, w := range widths {
		b.WriteString(strings.Repeat("-", w+2) + "+")
	}
	b.WriteString("\n")
	for _, r := range rows[1:] {
		writeRow(r)
	}
	return b.String()
}
