package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"sqlnav/internal/tui"
)

func main() {
	dir := flag.String("dir", "./db", "directory containing SQLite databases")
	flag.Parse()

	p := tea.NewProgram(tui.New(*dir), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
