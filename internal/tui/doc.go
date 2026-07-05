// Package tui contains Bubble Tea application models and event routing.
package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// FocusPane identifies which pane receives keyboard events.
type FocusPane int

const (
	FocusSidebar FocusPane = iota
	FocusViewport
)

// Model is the Bubble Tea model shell used to route events between components.
type Model struct {
	Tree     Tree
	Viewport Viewport
	Focus    FocusPane
}

// Init satisfies tea.Model.
func (Model) Init() tea.Cmd {
	return nil
}

// Update satisfies tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if m.Focus == FocusViewport {
			if key, ok := normalizedViewportKey(msg); ok {
				m.Viewport.HandleKey(key)
			}
		}
	case tea.MouseWheelMsg:
		m.Viewport.HandleMouseWheel(msg.Button)
	}
	return m, nil
}

// View satisfies tea.Model.
func (m Model) View() tea.View {
	return tea.NewView(lipgloss.NewStyle().Render(m.Viewport.View()))
}

var _ tea.Model = Model{}
