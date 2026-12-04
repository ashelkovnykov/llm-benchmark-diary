package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"sqlnav/internal/db"
)

type screen int

const (
	screenPicker screen = iota
	screenCreate
	screenViewer
)

const previewLimit = 10

// Model is the root TUI model.
type Model struct {
	dir    string
	screen screen

	names  []string
	cursor int

	input textinput.Model

	current *db.DB
	count   int
	cols    []string
	rows    [][]string

	errMsg string
	width  int
	height int
}

// New builds the initial model, listing the databases in dir.
func New(dir string) Model {
	ti := textinput.New()
	ti.Placeholder = "mydb"
	ti.Prompt = "name> "
	ti.CharLimit = 64

	m := Model{dir: dir, input: ti, screen: screenPicker}
	m.refresh()
	return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return textinput.Blink }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			m.close()
			return m, tea.Quit
		}
		switch m.screen {
		case screenPicker:
			return m.updatePicker(msg)
		case screenCreate:
			return m.updateCreate(msg)
		case screenViewer:
			return m.updateViewer(msg)
		}
	}

	if m.screen == screenCreate {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) updatePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		m.close()
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.names) {
			m.cursor++
		}
	case "n":
		return m.startCreate()
	case "r":
		m.errMsg = ""
		m.refresh()
	case "enter", " ":
		if m.cursor == len(m.names) {
			return m.startCreate()
		}
		d, err := db.Open(m.dir, m.names[m.cursor])
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		m.current = d
		m.errMsg = ""
		m.screen = screenViewer
		m.loadPreview()
	}
	return m, nil
}

func (m Model) startCreate() (tea.Model, tea.Cmd) {
	m.screen = screenCreate
	m.errMsg = ""
	m.input.SetValue("")
	return m, m.input.Focus()
}

func (m Model) updateCreate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.input.Blur()
		m.errMsg = ""
		m.screen = screenPicker
		return m, nil

	case tea.KeyEnter:
		d, err := db.Create(m.dir, strings.TrimSpace(m.input.Value()))
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		m.input.Blur()
		m.current = d
		m.errMsg = ""
		m.refresh()
		m.screen = screenViewer
		m.loadPreview()
		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) updateViewer(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		m.close()
		return m, tea.Quit
	case "esc", "b":
		m.close()
		m.errMsg = ""
		m.screen = screenPicker
		m.refresh()
	case "r":
		m.loadPreview()
	}
	return m, nil
}

func (m *Model) refresh() {
	if err := db.EnsureDir(m.dir); err != nil {
		m.errMsg = err.Error()
		return
	}
	names, err := db.List(m.dir)
	if err != nil {
		m.errMsg = err.Error()
		return
	}
	m.names = names
	if m.cursor > len(names) {
		m.cursor = len(names)
	}
}

func (m *Model) loadPreview() {
	if m.current == nil {
		return
	}
	count, err := m.current.Count()
	if err != nil {
		m.errMsg = err.Error()
		return
	}
	cols, rows, err := m.current.Preview(previewLimit)
	if err != nil {
		m.errMsg = err.Error()
		return
	}
	m.count, m.cols, m.rows = count, cols, rows
	m.errMsg = ""
}

func (m *Model) close() {
	if m.current != nil {
		m.current.Close()
		m.current = nil
	}
}
