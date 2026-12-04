package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/example/sql-navigator/internal/db"
	"github.com/example/sql-navigator/internal/tui"
)

const dbDirectory = "./db"

func main() {
	if err := db.EnsureDir(dbDirectory); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize DB directory: %v\n", err)
		os.Exit(1)
	}

	m, err := tui.NewModel(dbDirectory)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize UI: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Application error: %v\n", err)
		os.Exit(1)
	}
}
