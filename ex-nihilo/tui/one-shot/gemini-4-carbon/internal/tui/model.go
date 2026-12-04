package tui

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/example/sql-navigator/internal/db"
)

type sessionState int

const (
	stateSelectDB sessionState = iota
	stateCreateDB
	stateViewDB
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("170")).
				Bold(true)

	normalItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	createOptionStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("86"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1)

	metaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			MarginBottom(1)
)

type Model struct {
	state      sessionState
	dbDir      string
	dbs        []string
	cursor     int
	textInput  textinput.Model
	errMsg     string
	activeConn *sql.DB
	summary    *db.Summary
	dataTable  table.Model
}

func NewModel(dbDir string) (*Model, error) {
	dbs, err := db.ListDBs(dbDir)
	if err != nil {
		return nil, err
	}

	ti := textinput.New()
	ti.Placeholder = "Enter alphanumeric DB name"
	ti.CharLimit = 64
	ti.Width = 32

	return &Model{
		state:     stateSelectDB,
		dbDir:     dbDir,
		dbs:       dbs,
		cursor:    0,
		textInput: ti,
	}, nil
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.closeActiveDB()
			return m, tea.Quit
		}
	}

	switch m.state {
	case stateSelectDB:
		return m.updateSelectDB(msg)
	case stateCreateDB:
		return m.updateCreateDB(msg)
	case stateViewDB:
		return m.updateViewDB(msg)
	}

	return m, nil
}

func (m *Model) updateSelectDB(msg tea.Msg) (tea.Model, tea.Cmd) {
	totalOptions := len(m.dbs) + 1 // Existing DBs + "+ Generate new DB"

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			m.closeActiveDB()
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < totalOptions-1 {
				m.cursor++
			}
		case "n":
			return m.enterCreateState()
		case "enter":
			if m.cursor == len(m.dbs) {
				return m.enterCreateState()
			}
			selectedName := m.dbs[m.cursor]
			conn, err := db.OpenDB(m.dbDir, selectedName)
			if err != nil {
				m.errMsg = fmt.Sprintf("Error opening DB: %v", err)
				return m, nil
			}
			if err := m.transitionToViewDB(conn, selectedName); err != nil {
				conn.Close()
				m.errMsg = fmt.Sprintf("Error loading DB data: %v", err)
				return m, nil
			}
			return m, nil
		}
	}
	return m, nil
}

func (m *Model) enterCreateState() (tea.Model, tea.Cmd) {
	m.state = stateCreateDB
	m.errMsg = ""
	m.textInput.SetValue("")
	m.textInput.Focus()
	return m, textinput.Blink
}

func (m *Model) updateCreateDB(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.state = stateSelectDB
			m.errMsg = ""
			m.textInput.Blur()
			return m, nil
		case "enter":
			name := m.textInput.Value()
			if err := db.ValidateNewDBName(m.dbDir, name); err != nil {
				m.errMsg = err.Error()
				return m, nil
			}

			conn, err := db.CreateAndSeedDB(m.dbDir, name)
			if err != nil {
				m.errMsg = err.Error()
				return m, nil
			}

			if err := m.transitionToViewDB(conn, name); err != nil {
				conn.Close()
				m.errMsg = fmt.Sprintf("Error loading new DB: %v", err)
				return m, nil
			}
			m.textInput.Blur()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m *Model) updateViewDB(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			m.closeActiveDB()
			return m, tea.Quit
		case "b", "esc":
			m.closeActiveDB()
			dbs, err := db.ListDBs(m.dbDir)
			if err != nil {
				m.errMsg = fmt.Sprintf("Failed refreshing DB list: %v", err)
			} else {
				m.dbs = dbs
				m.errMsg = ""
			}
			m.cursor = 0
			m.state = stateSelectDB
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.dataTable, cmd = m.dataTable.Update(msg)
	return m, cmd
}

func (m *Model) transitionToViewDB(conn *sql.DB, dbName string) error {
	summary, err := db.LoadSummary(conn, dbName, 10)
	if err != nil {
		return err
	}

	m.closeActiveDB()
	m.activeConn = conn
	m.summary = summary
	m.dataTable = buildTable(summary)
	m.errMsg = ""
	m.state = stateViewDB
	return nil
}

func (m *Model) closeActiveDB() {
	if m.activeConn != nil {
		_ = m.activeConn.Close()
		m.activeConn = nil
	}
}

func buildTable(s *db.Summary) table.Model {
	cols := make([]table.Column, len(s.Columns))
	for i, colName := range s.Columns {
		width := len(colName) + 4
		for _, r := range s.Rows {
			if i < len(r) && len(r[i])+2 > width {
				width = len(r[i]) + 2
			}
		}
		if width > 30 {
			width = 30
		}
		cols[i] = table.Column{
			Title: colName,
			Width: width,
		}
	}

	rows := make([]table.Row, len(s.Rows))
	for i, r := range s.Rows {
		rows[i] = table.Row(r)
	}

	height := len(rows) + 1
	if height < 3 {
		height = 3
	}

	t := table.New(
		table.WithColumns(cols),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(height),
	)

	st := table.DefaultStyles()
	st.Header = st.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	st.Selected = st.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(st)

	return t
}

func (m *Model) View() string {
	switch m.state {
	case stateSelectDB:
		return m.viewSelectDB()
	case stateCreateDB:
		return m.viewCreateDB()
	case stateViewDB:
		return m.viewDB()
	default:
		return ""
	}
}

func (m *Model) viewSelectDB() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Select a SQLite Database"))
	b.WriteString("\n")

	if len(m.dbs) == 0 {
		b.WriteString(normalItemStyle.Render("  (No existing databases found in ./db/)"))
		b.WriteString("\n\n")
	} else {
		for i, name := range m.dbs {
			cursor := "  "
			style := normalItemStyle
			if m.cursor == i {
				cursor = "> "
				style = selectedItemStyle
			}
			b.WriteString(style.Render(fmt.Sprintf("%s%s.db", cursor, name)))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	createIdx := len(m.dbs)
	createCursor := "  "
	createStyle := createOptionStyle
	if m.cursor == createIdx {
		createCursor = "> "
		createStyle = selectedItemStyle
	}
	b.WriteString(createStyle.Render(fmt.Sprintf("%s+ Generate new DB", createCursor)))
	b.WriteString("\n")

	if m.errMsg != "" {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render("Error: " + m.errMsg))
		b.WriteString("\n")
	}

	b.WriteString(helpStyle.Render("↑/↓ or j/k: navigate • enter: select • n: new DB • q: quit"))
	return b.String()
}

func (m *Model) viewCreateDB() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Generate New Database"))
	b.WriteString("\n")
	b.WriteString("Database Name (alphanumeric only, without .db extension):\n\n")
	b.WriteString(m.textInput.View())
	b.WriteString("\n")

	if m.errMsg != "" {
		b.WriteString("\n")
		b.WriteString(errorStyle.Render("Invalid name: " + m.errMsg))
		b.WriteString("\n")
	}

	b.WriteString(helpStyle.Render("enter: create & load • esc: cancel • ctrl+c: quit"))
	return b.String()
}

func (m *Model) viewDB() string {
	if m.summary == nil {
		return "No database loaded."
	}

	var b strings.Builder

	b.WriteString(titleStyle.Render(fmt.Sprintf("Database: %s.db", m.summary.DBName)))
	b.WriteString("\n")

	meta := fmt.Sprintf(
		"Table: records | Total Records: %d | Showing: first %d rows",
		m.summary.TotalRows,
		len(m.summary.Rows),
	)
	b.WriteString(metaStyle.Render(meta))
	b.WriteString("\n")

	b.WriteString(m.dataTable.View())
	b.WriteString("\n")

	b.WriteString(helpStyle.Render("↑/↓ or j/k: scroll rows • b/esc: back to DB selection • q: quit"))
	return b.String()
}
