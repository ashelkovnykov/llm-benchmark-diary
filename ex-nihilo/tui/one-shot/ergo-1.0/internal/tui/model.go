package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"dbbrowser/internal/db"
)

type screen int

const (
	selectScreen screen = iota
	createScreen
	dataScreen
)

type Model struct {
	screen    screen
	databases []db.Database
	cursor    int
	input     textinput.Model
	selected  db.Database
	summary   *db.Summary
	err       error
}

type databasesLoadedMsg struct {
	databases []db.Database
	err       error
}

func New() Model {
	input := textinput.New()
	input.Placeholder = "databaseName"
	input.Prompt = "> "
	input.Width = 40

	return Model{
		screen: selectScreen,
		input:  input,
	}
}

func (m Model) Init() tea.Cmd {
	return loadDatabases
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case databasesLoadedMsg:
		if msg.err != nil {
			m.err = fmt.Errorf("list databases: %w", msg.err)
			return m, nil
		}

		m.databases = msg.databases
		m.err = nil
		if m.cursor > len(m.databases) {
			m.cursor = len(m.databases)
		}
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		switch m.screen {
		case selectScreen:
			return m.updateSelect(msg)
		case createScreen:
			return m.updateCreate(msg)
		case dataScreen:
			return m.updateData(msg)
		}
	}

	return m, nil
}

func (m Model) updateSelect(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		} else {
			m.cursor = len(m.databases)
		}

	case "down", "j":
		if m.cursor < len(m.databases) {
			m.cursor++
		} else {
			m.cursor = 0
		}

	case "n":
		m.beginCreate()
		return m, textinput.Blink

	case "enter":
		if m.cursor == len(m.databases) {
			m.beginCreate()
			return m, textinput.Blink
		}

		selected := m.databases[m.cursor]
		summary, err := db.Load(selected)
		if err != nil {
			m.err = fmt.Errorf("load %s: %w", selected.Name, err)
			return m, nil
		}

		m.selected = selected
		m.summary = summary
		m.screen = dataScreen
		m.err = nil
	}

	return m, nil
}

func (m Model) updateCreate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.input.Blur()
		m.screen = selectScreen
		m.err = nil
		return m, loadDatabases

	case "enter":
		database, err := db.Create(m.input.Value())
		if err != nil {
			m.err = err
			return m, nil
		}

		summary, err := db.Load(database)
		if err != nil {
			m.err = fmt.Errorf("database created, but could not be loaded: %w", err)
			return m, nil
		}

		m.selected = database
		m.summary = summary
		m.screen = dataScreen
		m.err = nil
		m.input.Blur()

		return m, loadDatabases

	default:
		m.err = nil
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
}

func (m Model) updateData(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit

	case "esc", "backspace":
		m.screen = selectScreen
		m.summary = nil
		m.err = nil
		return m, loadDatabases
	}

	return m, nil
}

func (m *Model) beginCreate() {
	m.screen = createScreen
	m.err = nil
	m.input.SetValue("")
	m.input.Focus()
}

func loadDatabases() tea.Msg {
	databases, err := db.List()
	return databasesLoadedMsg{
		databases: databases,
		err:       err,
	}
}
