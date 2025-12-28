package ui

import (
	"fmt"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/config"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
	tea "github.com/charmbracelet/bubbletea"
)

func Run(result *scan.ScanResult, cfg *config.Config) error {
	if len(result.Groups) == 0 {
		fmt.Println("No duplicates found.")
		return nil
	}

	m := NewModel(result, cfg)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("running TUI: %w", err)
	}

	return nil
}
