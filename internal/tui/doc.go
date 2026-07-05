// Package tui will contain the Bubble Tea application model and event routing.
package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Model is a minimal Bubble Tea model placeholder for the application shell.
type Model struct{}

// Init satisfies tea.Model.
func (Model) Init() tea.Cmd {
	return nil
}

// Update satisfies tea.Model.
func (m Model) Update(tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

// View satisfies tea.Model.
func (Model) View() tea.View {
	return tea.NewView(lipgloss.NewStyle().Render(""))
}

var _ tea.Model = Model{}
