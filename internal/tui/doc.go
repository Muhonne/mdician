// Package tui contains Bubble Tea application models and event routing.
package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"

	"mdician/internal/config"
	"mdician/internal/editor"
	"mdician/internal/history"
	"mdician/internal/layout"
	"mdician/internal/links"
	"mdician/internal/markdown"
	"mdician/internal/scanner"
	"mdician/internal/status"
)

// FocusPane identifies which pane receives keyboard events.
type FocusPane int

const (
	FocusSidebar FocusPane = iota
	FocusViewport
)

// Model is the Bubble Tea model shell used to route events between components.
type Model struct {
	Tree      Tree
	Viewport  Viewport
	Focus     FocusPane
	Layout    layout.State
	Workspace string

	Current  scanner.Document
	Resolver links.Resolver
	Chooser  links.Chooser
	Search   FileSearch
	History  history.Stack
	Status   status.Message

	renderer markdown.Renderer
	store    config.Store
	result   scanner.Result
}

type editorFinishedMsg struct {
	Document scanner.Document
	Err      error
}

var execProcess = tea.ExecProcess

// NewModel creates a complete app shell from startup scan and preference state.
func NewModel(result scanner.Result, preferences config.WorkspacePreferences, store config.Store) Model {
	preferredWidth := preferences.SidebarWidth
	model := Model{
		Tree:      NewTree(result),
		Focus:     FocusSidebar,
		Workspace: result.Workspace,
		Resolver:  links.NewResolver(result),
		Search:    NewFileSearch(result.Documents),
		renderer:  markdown.NewRenderer(),
		store:     store,
		result:    result,
	}
	model.Layout = layout.NewState(0, 0, preferredWidth)
	model.Viewport = NewViewport(0, 0)
	if result.Empty() {
		model.setStatus("No Markdown files found")
	}
	for _, issue := range result.Issues {
		model.setStatus(issue.Message)
		break
	}
	return model
}

// Init satisfies tea.Model.
func (Model) Init() tea.Cmd {
	return nil
}

// Update satisfies tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
	case tea.KeyPressMsg:
		if cmd := m.handleKey(msg); cmd != nil {
			return m, cmd
		}
	case editorFinishedMsg:
		m.handleEditorFinished(msg)
	case tea.MouseClickMsg:
		m.handleMouseClick(tea.Mouse(msg))
	case tea.MouseMotionMsg:
		m.handleMouseMotion(tea.Mouse(msg))
	case tea.MouseReleaseMsg:
		m.Layout.EndDividerDrag()
	case tea.MouseWheelMsg:
		m.handleMouseWheel(tea.Mouse(msg))
	}
	return m, nil
}

// View satisfies tea.Model.
func (m Model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	if m.Search.Open {
		if normalizedGlobalKey(msg) == "force-quit" {
			return tea.Quit
		}
		m.handleSearchKey(msg)
		return nil
	}

	switch normalizedGlobalKey(msg) {
	case "force-quit":
		return tea.Quit
	case "quit":
		return tea.Quit
	case "search":
		m.Search.OpenSearch()
		m.Focus = FocusViewport
		return nil
	case "tab":
		m.toggleFocus()
		return nil
	case "back":
		m.navigateBack()
		return nil
	case "resize-left":
		if m.Layout.HandleKey(layout.KeyShiftLeft) {
			m.afterLayoutWidthChanged()
		}
		return nil
	case "resize-right":
		if m.Layout.HandleKey(layout.KeyShiftRight) {
			m.afterLayoutWidthChanged()
		}
		return nil
	case "edit":
		return m.editCurrentDocument()
	}

	if m.Chooser.Open {
		m.handleChooserKey(msg)
		return nil
	}

	switch m.Focus {
	case FocusSidebar:
		if key, ok := normalizedTreeKey(msg); ok {
			event := m.Tree.HandleKey(key)
			m.Tree.EnsureSelectedVisible(m.Layout.TerminalHeight)
			m.handleTreeEvent(event)
			if key == TreeKeyEnter && event.HasDocument {
				m.Focus = FocusViewport
			}
		}
	case FocusViewport:
		if msg.String() == "esc" {
			m.Focus = FocusSidebar
			return nil
		}
		if key, ok := normalizedViewportKey(msg); ok {
			m.Viewport.HandleKey(key)
		}
	}
	return nil
}

func (m *Model) handleMouseClick(mouse tea.Mouse) {
	if mouse.Button != tea.MouseLeft {
		return
	}

	if m.Layout.HitDivider(mouse.X, mouse.Y) {
		m.Layout.BeginDividerDrag(mouse.X)
		return
	}

	if m.inSidebar(mouse.X, mouse.Y) {
		m.Focus = FocusSidebar
		event := m.Tree.SelectMouse(mouse.X, mouse.Y, m.treeArea())
		m.handleTreeEvent(event)
		return
	}

	if m.inViewport(mouse.X, mouse.Y) {
		m.Focus = FocusViewport
		if m.Search.Open {
			m.handleSearchClick(mouse.X, mouse.Y)
			return
		}
		if m.Chooser.Open {
			m.handleChooserClick(mouse.X, mouse.Y)
			return
		}
		area := m.contentViewportArea()
		ref, ok := m.Viewport.HitTestLink(mouse.X-area.X, mouse.Y-area.Y)
		if ok {
			m.resolveReference(ref)
		}
	}
}

func (m *Model) handleMouseMotion(mouse tea.Mouse) {
	if m.Layout.DraggingDivider && m.Layout.DragDivider(mouse.X) {
		m.afterLayoutWidthChanged()
	}
}

func (m *Model) handleMouseWheel(mouse tea.Mouse) {
	if m.inSidebar(mouse.X, mouse.Y) {
		m.Focus = FocusSidebar
		m.Tree.ScrollBy(mouseWheelDelta(mouse.Button), m.Layout.TerminalHeight)
		return
	}
	if m.inViewport(mouse.X, mouse.Y) {
		m.Focus = FocusViewport
		m.Viewport.HandleMouseWheel(mouse.Button)
	}
}

func (m *Model) handleTreeEvent(event TreeEvent) {
	if event.FocusSidebar {
		m.Focus = FocusSidebar
	}
	if event.HasDocument {
		m.openDocument(event.Document, true)
	}
}

func (m *Model) editCurrentDocument() tea.Cmd {
	if m.Current.Path == "" {
		m.setStatus("No active Markdown file to edit")
		return nil
	}

	document := m.Current
	command := editor.Select(os.Environ())
	process := command.Process(document.Path)
	return execProcess(process, func(err error) tea.Msg {
		return editorFinishedMsg{Document: document, Err: err}
	})
}

func (m *Model) handleEditorFinished(msg editorFinishedMsg) {
	if msg.Document.Path == "" {
		m.setStatus("No active Markdown file to reload")
		return
	}

	reloaded := m.reloadDocument(msg.Document, false)
	if msg.Err != nil && reloaded {
		m.setStatus(fmt.Sprintf("Editor %s: %v", msg.Document.RelPath, msg.Err))
	}
}

func (m *Model) resolveReference(ref links.Reference) {
	if m.Current.Path == "" {
		return
	}
	resolution := m.Resolver.Resolve(m.Current, ref)
	switch resolution.Kind {
	case links.ResolutionResolved:
		m.openDocument(resolution.Document, true)
	case links.ResolutionChoose:
		m.Chooser = links.NewChooser(ref, resolution.Choices)
		m.setStatus(fmt.Sprintf("Choose destination for [[%s]]", ref.Target))
	case links.ResolutionStatus:
		m.Status = resolution.Status.Message
	}
}

func (m *Model) handleChooserKey(msg tea.KeyPressMsg) {
	switch msg.String() {
	case "esc":
		m.Chooser.Cancel()
		m.setStatus("Chooser cancelled")
	case "enter":
		if document, ok := m.Chooser.Choose(0); ok {
			m.Chooser.Cancel()
			m.openDocument(document, true)
		}
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		index := int(msg.String()[0] - '1')
		if document, ok := m.Chooser.Choose(index); ok {
			m.Chooser.Cancel()
			m.openDocument(document, true)
		}
	}
}

func (m *Model) handleChooserClick(x, y int) {
	area := m.contentViewportArea()
	row := y - area.Y - 1
	if document, ok := m.Chooser.Choose(row); ok {
		m.Chooser.Cancel()
		m.openDocument(document, true)
	}
}

func (m *Model) handleSearchKey(msg tea.KeyPressMsg) {
	switch msg.String() {
	case "esc":
		m.Search.Close()
	case "enter":
		if match, ok := m.Search.Choose(); ok {
			m.openSearchMatch(match)
		}
	case "up", "ctrl+p":
		m.Search.Move(-1)
	case "down", "ctrl+n":
		m.Search.Move(1)
	case "backspace":
		m.Search.Backspace()
	default:
		if text := msg.Key().Text; text != "" {
			m.Search.Insert(text)
		}
	}
}

func (m *Model) handleSearchClick(x, y int) {
	area := m.contentViewportArea()
	index := y - area.Y - 1
	if index < 0 || index >= len(m.Search.Matches) {
		return
	}
	m.Search.Selected = index
	if match, ok := m.Search.Choose(); ok {
		m.openSearchMatch(match)
	}
}

func (m *Model) openSearchMatch(match FileSearchMatch) {
	m.Search.Close()
	switch match.Kind {
	case TreeDirectory:
		if m.Tree.ExpandAndSelectDirectory(match.RelPath, m.Layout.TerminalHeight) {
			m.Focus = FocusSidebar
			m.setStatus(match.DisplayPath())
		}
	case TreeFile:
		m.openDocument(match.Document, true)
		m.Focus = FocusViewport
	}
}

func (m *Model) openDocument(document scanner.Document, recordHistory bool) {
	source, err := os.ReadFile(document.Path)
	if err != nil {
		m.setStatus(fmt.Sprintf("Open %s: %v", document.RelPath, err))
		return
	}
	if recordHistory {
		m.History.Record(m.Current.Path, document.Path)
	}
	m.Current = document
	if !m.renderDocument(string(source), true) {
		m.Status = status.Message{Text: document.RelPath}
	}
}

func (m *Model) reloadDocument(document scanner.Document, resetScroll bool) bool {
	source, err := os.ReadFile(document.Path)
	if err != nil {
		m.setStatus(fmt.Sprintf("Reload %s: %v", document.RelPath, err))
		return false
	}
	m.Current = document
	if !m.renderDocument(string(source), resetScroll) {
		m.Status = status.Message{Text: document.RelPath}
	}
	return true
}

func (m *Model) navigateBack() {
	entry, ok := m.History.HandleKey(history.KeyBackspace)
	if !ok {
		return
	}
	document, ok := m.documentByPath(entry.Path)
	if !ok {
		m.setStatus("History destination is no longer available")
		return
	}
	m.openDocument(document, false)
}

func (m *Model) documentByPath(path string) (scanner.Document, bool) {
	clean := filepath.Clean(path)
	for _, document := range m.result.Documents {
		if filepath.Clean(document.Path) == clean {
			return document, true
		}
	}
	return scanner.Document{}, false
}

func (m *Model) renderDocument(source string, resetScroll bool) bool {
	result := m.renderer.Render(source, m.Layout.MarkdownContentWidth, m.Layout.MarkdownLeftPadding)
	if resetScroll {
		m.Viewport.scrollY = 0
	}
	m.Viewport.SetContent(result.Content)
	m.Viewport.SetLinkReferences(links.Extract(source))
	if result.Err != nil {
		m.setStatus(result.Err.Error())
		return true
	}
	return false
}

func (m *Model) resize(width, height int) {
	m.Layout.ResizeTerminal(width, max(0, height-1))
	m.Viewport.SetSize(m.Layout.ViewportWidth, m.Layout.ViewportHeight)
	if m.Current.Path != "" {
		source, err := os.ReadFile(m.Current.Path)
		if err != nil {
			m.setStatus(fmt.Sprintf("Reload %s: %v", m.Current.RelPath, err))
			return
		}
		m.renderDocument(string(source), false)
	}
}

func (m *Model) afterLayoutWidthChanged() {
	m.Viewport.SetSize(m.Layout.ViewportWidth, m.Layout.ViewportHeight)
	if m.Current.Path != "" {
		source, err := os.ReadFile(m.Current.Path)
		if err != nil {
			m.setStatus(fmt.Sprintf("Reload %s: %v", m.Current.RelPath, err))
		} else {
			m.renderDocument(string(source), false)
		}
	}
	if issue := m.store.Save(m.Workspace, config.WorkspacePreferences{SidebarWidth: m.Layout.PreferredSidebarWidth}); issue != nil {
		m.setStatus(issue.Error())
	}
}

func (m *Model) toggleFocus() {
	if m.Focus == FocusSidebar {
		m.Focus = FocusViewport
		return
	}
	m.Focus = FocusSidebar
}

func (m *Model) setStatus(text string) {
	m.Status = status.Message{Text: text}
}

func (m Model) render() string {
	contentHeight := m.Layout.TerminalHeight
	sidebar := m.renderSidebar(contentHeight)
	divider := m.renderDivider(contentHeight)
	viewport := m.renderViewport(contentHeight)
	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, divider, viewport)
	statusLine := m.renderStatus()
	if body == "" {
		return statusLine
	}
	return body + "\n" + statusLine
}

func (m Model) renderSidebar(height int) string {
	rows := m.Tree.VisibleRows()
	start := m.Tree.ScrollY()
	lines := make([]string, max(0, height))
	for i := range lines {
		rowIndex := start + i
		if rowIndex >= len(rows) {
			lines[i] = ""
			continue
		}
		lines[i] = m.formatTreeRow(rows[rowIndex], m.Layout.SidebarWidth, m.Focus == FocusSidebar)
	}
	style := sidebarStyle(m.Focus == FocusSidebar).Width(m.Layout.SidebarWidth).Height(height)
	return style.Render(strings.Join(lines, "\n"))
}

func (m Model) formatTreeRow(row TreeRow, width int, focused bool) string {
	name := row.Name
	if row.Kind == TreeDirectory {
		name += "/"
	}
	line := truncateLine(treeRowPrefix(row)+name, width)
	if row.Selected {
		return selectedRowStyle(focused).Render(line)
	}
	return treeRowStyle(focused).Render(line)
}

func treeRowPrefix(row TreeRow) string {
	var prefix strings.Builder
	for _, hasMore := range row.AncestorMore {
		if hasMore {
			prefix.WriteString("|  ")
		} else {
			prefix.WriteString("   ")
		}
	}
	prefix.WriteString("|- ")
	return prefix.String()
}

func truncateLine(line string, width int) string {
	if width <= 0 {
		return ""
	}
	if xansi.StringWidth(line) <= width {
		return line
	}
	return xansi.Truncate(line, width, "...")
}

func mouseWheelDelta(button tea.MouseButton) int {
	switch button {
	case tea.MouseWheelUp:
		return -1
	case tea.MouseWheelDown:
		return 1
	default:
		return 0
	}
}

func (m Model) renderDivider(height int) string {
	char := "|"
	if m.Layout.DraggingDivider {
		char = "#"
	}
	lines := make([]string, max(0, height))
	for i := range lines {
		lines[i] = char
	}
	return dividerStyle.Width(m.Layout.DividerWidth).Height(height).Render(strings.Join(lines, "\n"))
}

func (m Model) renderViewport(height int) string {
	if m.Search.Open {
		return viewportStyle(true).
			Width(m.Layout.ViewportWidth).
			Height(height).
			Render(m.renderSearch())
	}

	if m.Chooser.Open {
		return viewportStyle(m.Focus == FocusViewport).
			Width(m.Layout.ViewportWidth).
			Height(height).
			Render(m.renderChooser())
	}

	content := m.Viewport.View()
	if m.result.Empty() {
		content = "No Markdown files found"
	} else if m.Current.Path == "" {
		content = "Select a Markdown file"
	}
	return viewportStyle(m.Focus == FocusViewport).
		Width(m.Layout.ViewportWidth).
		Height(height).
		Render(content)
}

func (m Model) renderChooser() string {
	lines := []string{"Choose destination:"}
	for i, choice := range m.Chooser.Choices {
		lines = append(lines, fmt.Sprintf("%d. %s", i+1, choice.RelPath))
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderSearch() string {
	lines := []string{fmt.Sprintf("Open file: %s", m.Search.Query)}
	if len(m.Search.Matches) == 0 {
		lines = append(lines, "No matching Markdown files")
		return strings.Join(lines, "\n")
	}
	for i, document := range m.Search.Matches {
		line := truncateLine(document.DisplayPath(), m.Layout.ViewportWidth)
		if i == m.Search.Selected {
			line = selectedSearchRowStyle.Render(line)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderStatus() string {
	text := m.Status.Text
	if text == "" {
		text = " "
	}
	return statusStyle.
		Width(max(0, m.Layout.TerminalWidth)).
		Render(text)
}

func (m Model) treeArea() layout.Area {
	return m.Layout.SidebarArea()
}

func (m Model) contentViewportArea() layout.Area {
	return m.Layout.ViewportArea()
}

func (m Model) inSidebar(x, y int) bool {
	return m.Layout.SidebarArea().Contains(x, y)
}

func (m Model) inViewport(x, y int) bool {
	return m.Layout.HitViewport(x, y)
}

func normalizedGlobalKey(msg tea.KeyPressMsg) string {
	key := msg.Key()
	switch {
	case msg.String() == "ctrl+c":
		return "force-quit"
	case msg.String() == "q":
		return "quit"
	case msg.String() == "O":
		return "search"
	case key.Code == tea.KeyTab:
		return "tab"
	case key.Code == tea.KeyBackspace:
		return "back"
	case key.Code == tea.KeyLeft && key.Mod&tea.ModShift != 0:
		return "resize-left"
	case key.Code == tea.KeyRight && key.Mod&tea.ModShift != 0:
		return "resize-right"
	case msg.String() == "e":
		return "edit"
	default:
		return ""
	}
}

func normalizedTreeKey(msg tea.KeyPressMsg) (TreeKey, bool) {
	switch msg.String() {
	case "up":
		return TreeKeyUp, true
	case "down":
		return TreeKeyDown, true
	case "left":
		return TreeKeyLeft, true
	case "right":
		return TreeKeyRight, true
	case "enter":
		return TreeKeyEnter, true
	case "j":
		return TreeKeyJ, true
	case "k":
		return TreeKeyK, true
	default:
		return "", false
	}
}

var (
	sidebarBaseStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("235")).
				Foreground(lipgloss.Color("245"))
	sidebarFocusedStyle = sidebarBaseStyle.
				Background(lipgloss.Color("0")).
				Foreground(lipgloss.Color("255"))
	sidebarBlurredStyle = sidebarBaseStyle.
				Background(lipgloss.Color("235")).
				Foreground(lipgloss.Color("245"))
	treeRowFocusedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("255"))
	treeRowBlurredStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("245"))
	selectedRowFocusedStyle = treeRowFocusedStyle.
				Background(lipgloss.Color("240")).
				Bold(true)
	selectedRowBlurredStyle = treeRowBlurredStyle.
				Background(lipgloss.Color("240")).
				Bold(true)
	dividerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")).
			Background(lipgloss.Color("234"))
	viewportBaseStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("232")).
				Foreground(lipgloss.Color("252"))
	viewportFocusedStyle = viewportBaseStyle.
				Background(lipgloss.Color("233")).
				Foreground(lipgloss.Color("255"))
	viewportBlurredStyle = viewportBaseStyle.
				Background(lipgloss.Color("232")).
				Foreground(lipgloss.Color("252"))
	statusStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("250"))
	selectedSearchRowStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("240")).
				Bold(true)
)

func sidebarStyle(focused bool) lipgloss.Style {
	if focused {
		return sidebarFocusedStyle
	}
	return sidebarBlurredStyle
}

func treeRowStyle(focused bool) lipgloss.Style {
	if focused {
		return treeRowFocusedStyle
	}
	return treeRowBlurredStyle
}

func selectedRowStyle(focused bool) lipgloss.Style {
	if focused {
		return selectedRowFocusedStyle
	}
	return selectedRowBlurredStyle
}

func viewportStyle(focused bool) lipgloss.Style {
	if focused {
		return viewportFocusedStyle
	}
	return viewportBlurredStyle
}

var _ tea.Model = Model{}
