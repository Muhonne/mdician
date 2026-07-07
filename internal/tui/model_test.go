package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	xansi "github.com/charmbracelet/x/ansi"

	"mdician/internal/config"
	"mdician/internal/layout"
	"mdician/internal/scanner"
)

func TestNewModelUsesLayoutDimensionsAndRendersShell(t *testing.T) {
	model := testModel(t, map[string]string{
		"README.md": "# Hello\n",
	}, 44)

	if model.Layout.PreferredSidebarWidth != 44 {
		t.Fatalf("PreferredSidebarWidth = %d, want 44", model.Layout.PreferredSidebarWidth)
	}
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 100, Height: 20})
	if model.Layout.SidebarWidth != 44 {
		t.Fatalf("SidebarWidth = %d, want 44", model.Layout.SidebarWidth)
	}
	if model.Layout.ViewportWidth != 55 {
		t.Fatalf("ViewportWidth = %d, want 55", model.Layout.ViewportWidth)
	}
	if model.Viewport.Width() != model.Layout.ViewportWidth {
		t.Fatalf("Viewport.Width = %d, want layout width %d", model.Viewport.Width(), model.Layout.ViewportWidth)
	}

	view := model.render()
	for _, want := range []string{"README.md", "|", "Select a Markdown file"} {
		if !strings.Contains(view, want) {
			t.Fatalf("View() missing %q in %q", want, view)
		}
	}
	model.Focus = FocusViewport
	if focusedViewport := model.render(); focusedViewport == view {
		t.Fatal("render output did not change when active pane changed")
	}
}

func TestModelViewUsesFullWindowTerminalMode(t *testing.T) {
	model := testModel(t, map[string]string{
		"README.md": "# Hello\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 100, Height: 20})

	view := model.View()

	if !view.AltScreen {
		t.Fatal("View().AltScreen = false, want full-window alternate screen")
	}
	if view.MouseMode != tea.MouseModeCellMotion {
		t.Fatalf("View().MouseMode = %v, want cell-motion mouse mode", view.MouseMode)
	}
}

func TestModelRenderUsesTwoPaneDarkANSIStyles(t *testing.T) {
	model := testModel(t, map[string]string{
		"README.md": "# Hello\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 100, Height: 8})

	view := model.render()

	for _, want := range []string{
		"\x1b[38;5;255;40m", // focused sidebar background
		"48;5;232",          // blurred viewport background
		"38;5;39",           // divider accent
		"48;5;236",          // status background
		"README.md",
		"|",
		"Select a Markdown file",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("rendered shell missing %q in %q", want, view)
		}
	}
}

func TestModelRenderUpdatesFocusedPaneAndSelectedTreeRowStyling(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
		"b.md": "# B\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 90, Height: 8})

	sidebarFocused := model.render()
	if !strings.Contains(sidebarFocused, "\x1b[38;5;255;40m") {
		t.Fatalf("sidebar-focused render missing black focused sidebar background: %q", sidebarFocused)
	}
	if strings.Contains(sidebarFocused, "48;5;238") {
		t.Fatalf("sidebar-focused render contains grey focused sidebar background: %q", sidebarFocused)
	}
	if !strings.Contains(sidebarFocused, "38;5;255") {
		t.Fatalf("sidebar-focused render missing bright focused row text: %q", sidebarFocused)
	}
	if strings.Contains(sidebarFocused, "38;5;245") {
		t.Fatalf("sidebar-focused render contains dim row text: %q", sidebarFocused)
	}
	if !strings.Contains(sidebarFocused, "\x1b[1;") {
		t.Fatalf("render missing bold selected tree row style: %q", sidebarFocused)
	}
	if !strings.Contains(sidebarFocused, "48;5;240") {
		t.Fatalf("render missing selected tree row background: %q", sidebarFocused)
	}
	if strings.Contains(sidebarFocused, "38;5;229") {
		t.Fatalf("render contains old yellow selected tree row text: %q", sidebarFocused)
	}

	model = updateModel(t, model, key(tea.KeyTab, "", 0))
	viewportFocused := model.render()
	if !strings.Contains(viewportFocused, "48;5;233") {
		t.Fatalf("viewport-focused render missing focused viewport style: %q", viewportFocused)
	}
	if !strings.Contains(viewportFocused, "38;5;245") {
		t.Fatalf("viewport-focused render missing dim blurred sidebar rows: %q", viewportFocused)
	}
	if viewportFocused == sidebarFocused {
		t.Fatal("render output did not change when focus moved to viewport")
	}
}

func TestModelSidebarRowsTruncateWithoutWrapping(t *testing.T) {
	model := testModel(t, map[string]string{
		"step-007-link-history-apis-with-a-very-long-name.md": "# Long\n",
	}, 12)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 60, Height: 8})

	sidebar := xansi.Strip(model.renderSidebar(model.Layout.TerminalHeight))
	lines := strings.Split(sidebar, "\n")
	if len(lines) != model.Layout.TerminalHeight {
		t.Fatalf("sidebar line count = %d, want %d", len(lines), model.Layout.TerminalHeight)
	}
	for _, line := range lines {
		if width := xansi.StringWidth(line); width > model.Layout.SidebarWidth {
			t.Fatalf("sidebar line width = %d, want <= %d: %q", width, model.Layout.SidebarWidth, line)
		}
	}
	if !strings.Contains(sidebar, "...") {
		t.Fatalf("sidebar = %q, want truncated row with ellipsis", sidebar)
	}
}

func TestModelSidebarRendersTreeConnectorsAndFolderSuffix(t *testing.T) {
	model := testModel(t, map[string]string{
		"docs/api/index.md": "# API\n",
		"docs/guide.md":     "# Guide\n",
		"README.md":         "# Root\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 8})
	model.Tree.ExpandAndSelectDirectory("docs/api", model.Layout.TerminalHeight)

	sidebar := xansi.Strip(model.renderSidebar(model.Layout.TerminalHeight))
	for _, want := range []string{
		"|- docs/",
		"|  |- api/",
		"|  |  |- index.md",
		"|  |- guide.md",
		"|- README.md",
	} {
		if !strings.Contains(sidebar, want) {
			t.Fatalf("sidebar = %q, want connector row %q", sidebar, want)
		}
	}
	if strings.Contains(sidebar, "`") {
		t.Fatalf("sidebar = %q, want no backtick tree connector", sidebar)
	}
	if strings.Contains(sidebar, "v docs") || strings.Contains(sidebar, "> docs") {
		t.Fatalf("sidebar = %q, want no disclosure marker", sidebar)
	}
}

func TestModelRenderShowsDividerDragState(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 8})

	model = updateModel(t, model, tea.MouseClickMsg{X: model.Layout.DividerX, Y: 0, Button: tea.MouseLeft})

	if !model.Layout.DraggingDivider {
		t.Fatal("DraggingDivider = false, want active divider drag")
	}
	if view := model.render(); !strings.Contains(view, "#") {
		t.Fatalf("dragging divider render = %q, want drag marker", view)
	}
}

func TestModelRendersClickableLinksWithoutKeyboardLinkFocus(t *testing.T) {
	model := testModel(t, map[string]string{
		"root.md":  "[Guide](guide.md)\n",
		"guide.md": "# Guide\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 90, Height: 8})
	root, _ := model.documentByRelPath("root.md")
	model.openDocument(root, false)
	model.Focus = FocusViewport

	linkLine := model.Viewport.View()
	if !strings.Contains(xansi.Strip(linkLine), "Guide") || !strings.Contains(linkLine, "\x1b[") {
		t.Fatalf("rendered link line = %q, want visible styled link text", linkLine)
	}
	if got := len(model.Viewport.LinkReferences()); got != 1 {
		t.Fatalf("LinkReferences length = %d, want one mouse hit region", got)
	}

	model = updateModel(t, model, key(tea.KeyEnter, "", 0))
	assertCurrentDocument(t, model, "root.md")
}

func TestModelWideViewportCapsMarkdownContentWithoutExtraGutterGap(t *testing.T) {
	model := testModel(t, map[string]string{
		"wide.md": strings.Repeat("word ", 80),
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 180, Height: 12})
	wide, _ := model.documentByRelPath("wide.md")
	model.openDocument(wide, false)

	if model.Layout.MarkdownContentWidth != layout.MarkdownContentWidthCap {
		t.Fatalf("MarkdownContentWidth = %d, want %d", model.Layout.MarkdownContentWidth, layout.MarkdownContentWidthCap)
	}
	if model.Layout.MarkdownLeftPadding != layout.WideViewportLeftPadding {
		t.Fatalf("MarkdownLeftPadding = %d, want %d", model.Layout.MarkdownLeftPadding, layout.WideViewportLeftPadding)
	}
	for _, line := range strings.Split(model.Viewport.View(), "\n") {
		stripped := xansi.Strip(line)
		content := stripRenderedLineNumber(stripped)
		if strings.TrimSpace(content) == "" {
			continue
		}
		if strings.HasPrefix(content, strings.Repeat(" ", layout.WideViewportLeftPadding)) {
			t.Fatalf("rendered line = %q, want one space between line number and text", stripped)
		}
		maxWidth := layout.MarkdownContentWidthCap
		if width := xansi.StringWidth(line); width > maxWidth {
			t.Fatalf("rendered line width = %d, want <= content cap: %q", width, line)
		}
	}
}

func TestModelNarrowTerminalRenderIsStableAndNonOverlapping(t *testing.T) {
	model := testModel(t, map[string]string{
		"README.md": "# Hello\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 5, Height: 4})

	total := model.Layout.SidebarWidth + model.Layout.DividerWidth + model.Layout.ViewportWidth
	if total > model.Layout.TerminalWidth {
		t.Fatalf("layout total = %d, terminal width = %d", total, model.Layout.TerminalWidth)
	}
	view := model.render()
	for _, line := range strings.Split(view, "\n") {
		if width := xansi.StringWidth(line); width > 5 {
			t.Fatalf("narrow render line width = %d, want <= 5: %q", width, line)
		}
	}
}

func TestNewModelEmptyWorkspaceShowsEmptyState(t *testing.T) {
	workspace := t.TempDir()
	result, err := scanner.Scan(workspace)
	if err != nil {
		t.Fatal(err)
	}
	model := NewModel(result, config.WorkspacePreferences{}, config.NewStore(t.TempDir()))
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})

	if !strings.Contains(model.render(), "No Markdown files found") {
		t.Fatalf("View() = %q, want empty state", model.render())
	}
}

func TestModelTabAndMouseClicksSetFocus(t *testing.T) {
	model := testModel(t, map[string]string{"README.md": "# Hello\n"}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})

	model = updateModel(t, model, key(tea.KeyTab, "", 0))
	if model.Focus != FocusViewport {
		t.Fatalf("after Tab Focus = %v, want viewport", model.Focus)
	}
	model = updateModel(t, model, tea.MouseClickMsg{X: 1, Y: 0, Button: tea.MouseLeft})
	if model.Focus != FocusSidebar {
		t.Fatalf("after sidebar click Focus = %v, want sidebar", model.Focus)
	}
	model = updateModel(t, model, tea.MouseClickMsg{X: model.Layout.ViewportX, Y: 0, Button: tea.MouseLeft})
	if model.Focus != FocusViewport {
		t.Fatalf("after viewport click Focus = %v, want viewport", model.Focus)
	}
}

func TestModelDoubleClickFolderOpensIt(t *testing.T) {
	now := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	model := testModel(t, map[string]string{
		"docs/guide.md": "# Guide\n",
		"README.md":     "# Hello\n",
	}, 0)
	model.now = func() time.Time { return now }
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})

	model = updateModel(t, model, tea.MouseClickMsg{X: 1, Y: 0, Button: tea.MouseLeft})
	assertRelPaths(t, model.Tree.VisibleRows(), []string{"docs", "README.md"})
	now = now.Add(200 * time.Millisecond)
	model = updateModel(t, model, tea.MouseClickMsg{X: 1, Y: 0, Button: tea.MouseLeft})

	assertRelPaths(t, model.Tree.VisibleRows(), []string{"docs", "docs/guide.md", "README.md"})
	row, ok := model.Tree.SelectedRow()
	if !ok || row.RelPath != "docs" || !row.Expanded {
		t.Fatalf("SelectedRow() = %#v, %v, want expanded docs folder", row, ok)
	}

	now = now.Add(time.Second)
	model = updateModel(t, model, tea.MouseClickMsg{X: 1, Y: 0, Button: tea.MouseLeft})
	now = now.Add(200 * time.Millisecond)
	model = updateModel(t, model, tea.MouseClickMsg{X: 1, Y: 0, Button: tea.MouseLeft})

	assertRelPaths(t, model.Tree.VisibleRows(), []string{"docs", "docs/guide.md", "README.md"})
}

func TestModelSlowSecondFolderClickOnlySelects(t *testing.T) {
	now := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	model := testModel(t, map[string]string{
		"docs/guide.md": "# Guide\n",
		"README.md":     "# Hello\n",
	}, 0)
	model.now = func() time.Time { return now }
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})

	model = updateModel(t, model, tea.MouseClickMsg{X: 1, Y: 0, Button: tea.MouseLeft})
	now = now.Add(time.Second)
	model = updateModel(t, model, tea.MouseClickMsg{X: 1, Y: 0, Button: tea.MouseLeft})

	assertRelPaths(t, model.Tree.VisibleRows(), []string{"docs", "README.md"})
	assertSelectedRelPath(t, model.Tree, "docs")
}

func TestModelRoutesSidebarKeysAndEnterLoadsDocument(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
		"b.md": "# B\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})

	model = updateModel(t, model, key(tea.KeyDown, "", 0))
	if row, _ := model.Tree.SelectedRow(); row.RelPath != "b.md" {
		t.Fatalf("selected row = %q, want b.md", row.RelPath)
	}
	model = updateModel(t, model, printable("k"))
	if row, _ := model.Tree.SelectedRow(); row.RelPath != "a.md" {
		t.Fatalf("after k selected row = %q, want a.md", row.RelPath)
	}
	model = updateModel(t, model, printable("j"))
	if row, _ := model.Tree.SelectedRow(); row.RelPath != "b.md" {
		t.Fatalf("after j selected row = %q, want b.md", row.RelPath)
	}
	model = updateModel(t, model, key(tea.KeyUp, "", 0))
	model = updateModel(t, model, key(tea.KeyEnter, "", 0))
	assertCurrentDocument(t, model, "a.md")
	if model.Focus != FocusViewport {
		t.Fatalf("after opening file Focus = %v, want viewport", model.Focus)
	}
	model = updateModel(t, model, key(tea.KeyEscape, "", 0))
	if model.Focus != FocusSidebar {
		t.Fatalf("after Escape Focus = %v, want sidebar", model.Focus)
	}
}

func TestModelRoutesSidebarCollapseExpandKeys(t *testing.T) {
	model := testModel(t, map[string]string{
		"docs/a.md": "# A\n",
		"README.md": "# Root\n",
	}, 0)

	model = updateModel(t, model, key(tea.KeyLeft, "", 0))
	if got := visibleRelPaths(model.Tree.VisibleRows()); strings.Join(got, ",") != "docs,README.md" {
		t.Fatalf("visible rows = %#v, want collapsed docs and README", got)
	}
	model = updateModel(t, model, key(tea.KeyRight, "", 0))
	if got := visibleRelPaths(model.Tree.VisibleRows()); strings.Join(got, ",") != "docs,docs/a.md,README.md" {
		t.Fatalf("visible rows = %#v, want expanded docs", got)
	}
	model = updateModel(t, model, key(tea.KeyEnter, "", 0))
	if got := visibleRelPaths(model.Tree.VisibleRows()); strings.Join(got, ",") != "docs,README.md" {
		t.Fatalf("visible rows = %#v, want Enter to collapse docs", got)
	}
}

func TestModelRoutesViewportKeysAndMouseWheel(t *testing.T) {
	model := testModel(t, map[string]string{"README.md": longDocument(20)}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 6})
	model.Viewport = viewportWithLines(model.Layout.ViewportWidth, model.Layout.ViewportHeight, 20)
	model.Focus = FocusViewport

	model = updateModel(t, model, key(tea.KeyDown, "", 0))
	if model.Viewport.ScrollY() != 1 {
		t.Fatalf("after Down ScrollY = %d, want 1", model.Viewport.ScrollY())
	}
	model = updateModel(t, model, key(tea.KeyPgDown, "", 0))
	if model.Viewport.ScrollY() <= 1 {
		t.Fatalf("after PageDown ScrollY = %d, want larger than 1", model.Viewport.ScrollY())
	}
	model = updateModel(t, model, printable("d"))
	if model.Viewport.ScrollY() <= 1 {
		t.Fatalf("after d ScrollY = %d, want half-page downward scroll", model.Viewport.ScrollY())
	}
	model = updateModel(t, model, printable("u"))
	if model.Viewport.ScrollY() == 0 {
		t.Fatalf("after u ScrollY = 0, want partial upward scroll")
	}
	before := model.Viewport.ScrollY()
	model = updateModel(t, model, tea.MouseWheelMsg{X: model.Layout.ViewportX, Y: 0, Button: tea.MouseWheelDown})
	if model.Viewport.ScrollY() <= before {
		t.Fatalf("after wheel ScrollY = %d, want > %d", model.Viewport.ScrollY(), before)
	}
}

func TestModelRoutesSidebarMouseWheel(t *testing.T) {
	files := map[string]string{}
	for i := 0; i < 8; i++ {
		files[fmt.Sprintf("%02d.md", i)] = "# Test\n"
	}
	model := testModel(t, files, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 5})

	beforeViewportScroll := model.Viewport.ScrollY()
	model = updateModel(t, model, tea.MouseWheelMsg{X: 1, Y: 1, Button: tea.MouseWheelDown})

	if model.Focus != FocusSidebar {
		t.Fatalf("after sidebar wheel Focus = %v, want sidebar", model.Focus)
	}
	if model.Tree.ScrollY() != 1 {
		t.Fatalf("after sidebar wheel Tree.ScrollY = %d, want 1", model.Tree.ScrollY())
	}
	if model.Viewport.ScrollY() != beforeViewportScroll {
		t.Fatalf("viewport scrolled on sidebar wheel: got %d, want %d", model.Viewport.ScrollY(), beforeViewportScroll)
	}
	rendered := xansi.Strip(model.renderSidebar(model.Layout.TerminalHeight))
	if strings.Contains(rendered, "00.md") || !strings.Contains(rendered, "01.md") {
		t.Fatalf("rendered sidebar after wheel = %q, want scrolled window starting after 00.md", rendered)
	}

	model = updateModel(t, model, tea.MouseWheelMsg{X: 1, Y: 1, Button: tea.MouseWheelUp})
	if model.Tree.ScrollY() != 0 {
		t.Fatalf("after sidebar wheel up Tree.ScrollY = %d, want 0", model.Tree.ScrollY())
	}
}

func TestModelQuickOpenSearchOpensFiltersAndLoadsFile(t *testing.T) {
	model := testModel(t, map[string]string{
		"README.md":                         "# Root\n",
		"docs/architecture.md":              "# Architecture\n",
		"tasks/user-flows.md":               "# User flows\n",
		"tasks/implementation-checklist.md": "# Checklist\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 100, Height: 10})

	model = updateModel(t, model, printable("O"))
	if !model.Search.Open {
		t.Fatal("Search.Open = false, want quick-open visible")
	}
	if model.Focus != FocusViewport {
		t.Fatalf("after quick-open Focus = %v, want viewport", model.Focus)
	}
	if view := xansi.Strip(model.renderViewport(model.Layout.ViewportHeight)); !strings.Contains(view, "Open file:") {
		t.Fatalf("quick-open viewport = %q, want prompt", view)
	}

	for _, text := range []string{"a", "r", "c", "h"} {
		model = updateModel(t, model, printable(text))
	}
	if model.Search.Query != "arch" {
		t.Fatalf("Search.Query = %q, want arch", model.Search.Query)
	}
	if got := relPathsFromMatches(model.Search.Matches); len(got) == 0 || got[0] != "docs/architecture.md" {
		t.Fatalf("Search.Matches = %#v, want architecture first", got)
	}

	model = updateModel(t, model, key(tea.KeyEnter, "", 0))
	if model.Search.Open {
		t.Fatal("Search.Open = true after Enter, want closed")
	}
	assertCurrentDocument(t, model, "docs/architecture.md")
}

func TestModelQuickOpenSearchHandlesNavigationEscapeAndQInput(t *testing.T) {
	model := testModel(t, map[string]string{
		"alpha.md": "# Alpha\n",
		"query.md": "# Query\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 8})

	model = updateModel(t, model, printable("O"))
	model, cmd := updateModelWithCmd(t, model, printable("q"))
	if cmd != nil {
		t.Fatalf("typing q in quick-open returned cmd %#v, want nil", cmd)
	}
	if model.Search.Query != "q" {
		t.Fatalf("Search.Query = %q, want q", model.Search.Query)
	}

	model = updateModel(t, model, key(tea.KeyBackspace, "", 0))
	if model.Search.Query != "" {
		t.Fatalf("after Backspace Search.Query = %q, want empty", model.Search.Query)
	}
	model = updateModel(t, model, key(tea.KeyDown, "", 0))
	if model.Search.Selected != 1 {
		t.Fatalf("after Down Search.Selected = %d, want 1", model.Search.Selected)
	}
	model = updateModel(t, model, key(tea.KeyUp, "", 0))
	if model.Search.Selected != 0 {
		t.Fatalf("after Up Search.Selected = %d, want 0", model.Search.Selected)
	}
	model = updateModel(t, model, key(tea.KeyEscape, "", 0))
	if model.Search.Open {
		t.Fatal("Search.Open = true after Escape, want closed")
	}
}

func TestModelQuickOpenSearchMouseSelection(t *testing.T) {
	model := testModel(t, map[string]string{
		"alpha.md": "# Alpha\n",
		"beta.md":  "# Beta\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 8})
	model = updateModel(t, model, printable("O"))

	model = updateModel(t, model, tea.MouseClickMsg{X: model.Layout.ViewportX + 1, Y: 1, Button: tea.MouseLeft})

	if model.Search.Open {
		t.Fatal("Search.Open = true after mouse selection, want closed")
	}
	assertCurrentDocument(t, model, "alpha.md")
}

func TestModelQuickOpenSearchExpandsFolderMatch(t *testing.T) {
	files := map[string]string{
		"README.md": "# Root\n",
	}
	for i := 0; i < 9; i++ {
		files[fmt.Sprintf("tasks/%02d.md", i)] = "# Task\n"
	}
	model := testModel(t, files, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 6})
	if got := visibleRelPaths(model.Tree.VisibleRows()); strings.Join(got, ",") != "tasks,README.md" {
		t.Fatalf("initial visible rows = %#v, want collapsed tasks and README", got)
	}

	model = updateModel(t, model, printable("O"))
	for _, text := range []string{"t", "a", "s", "k", "s"} {
		model = updateModel(t, model, printable(text))
	}
	if got := relPathsFromMatches(model.Search.Matches); len(got) == 0 || got[0] != "tasks" {
		t.Fatalf("Search.Matches = %#v, want tasks folder first", got)
	}

	model = updateModel(t, model, key(tea.KeyEnter, "", 0))

	if model.Search.Open {
		t.Fatal("Search.Open = true after folder Enter, want closed")
	}
	if model.Focus != FocusSidebar {
		t.Fatalf("after folder Enter Focus = %v, want sidebar", model.Focus)
	}
	row, ok := model.Tree.SelectedRow()
	if !ok || row.RelPath != "tasks" || !row.Expanded {
		t.Fatalf("SelectedRow() = %#v, %v, want expanded tasks folder", row, ok)
	}
	if got := visibleRelPaths(model.Tree.VisibleRows()); !strings.Contains(strings.Join(got, ","), "tasks/00.md") {
		t.Fatalf("visible rows after folder Enter = %#v, want expanded task child", got)
	}
}

func TestModelLineNumberClickCopiesWorkspaceRelativeLineReference(t *testing.T) {
	model := testModel(t, map[string]string{
		"docs/guide.md": "first line\nsecond line\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 8})
	guide, _ := model.documentByRelPath("docs/guide.md")
	model.openDocument(guide, false)

	rendered := xansi.Strip(model.Viewport.View())
	if !strings.Contains(rendered, " 1 ") || !strings.Contains(rendered, " 2 ") || strings.Contains(rendered, "|") {
		t.Fatalf("Viewport = %q, want rendered line-number gutter without pipe", rendered)
	}

	model, cmd := updateModelWithCmd(t, model, tea.MouseClickMsg{
		X:      model.Layout.ViewportX,
		Y:      1,
		Button: tea.MouseLeft,
	})

	if cmd == nil {
		t.Fatal("line-number click command = nil, want clipboard command")
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatalf("line-number click command = %#v, want clipboard and flash timer batch", cmd())
	}
	if got, want := fmt.Sprint(batch[0]()), "docs/guide.md:2: second line"; got != want {
		t.Fatalf("clipboard message = %q, want %q", got, want)
	}
	if view := model.Viewport.View(); !strings.Contains(view, "48;5;250") {
		t.Fatalf("Viewport = %q, want copied line highlight", view)
	}
	assertStatusContains(t, model, "Copied docs/guide.md:2")

	model = updateModel(t, model, copiedLineFlashExpiredMsg{ID: model.copyFlashID})
	if view := model.Viewport.View(); strings.Contains(view, "48;5;250") {
		t.Fatalf("Viewport = %q, want copied line highlight cleared", view)
	}
}

func TestModelLineNumberClickCopiesRenderedLinesBeyondSourceLineCount(t *testing.T) {
	model := testModel(t, map[string]string{
		"docs/guide.md": "first line\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 8})
	guide, _ := model.documentByRelPath("docs/guide.md")
	model.openDocument(guide, false)
	model.Viewport = viewportWithLines(model.Layout.ViewportWidth, model.Layout.ViewportHeight, 107)
	sourceLines := make([]string, 100)
	for i := range sourceLines {
		sourceLines[i] = fmt.Sprintf("source-%02d", i)
	}
	model.Viewport.SetSourceLines(sourceLines)
	model.Viewport.ScrollBy(99)

	_, cmd := updateModelWithCmd(t, model, tea.MouseClickMsg{
		X:      model.Layout.ViewportX,
		Y:      1,
		Button: tea.MouseLeft,
	})

	if cmd == nil {
		t.Fatal("line-number click command = nil, want clipboard command")
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != 2 {
		t.Fatalf("line-number click command = %#v, want clipboard and flash timer batch", cmd())
	}
	if got, want := fmt.Sprint(batch[0]()), "docs/guide.md:101: line-100"; got != want {
		t.Fatalf("clipboard message = %q, want %q", got, want)
	}
}

func TestModelResizesWithKeyboardMouseAndTerminal(t *testing.T) {
	model := testModel(t, map[string]string{"README.md": "# Hello\n"}, 30)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 100, Height: 20})

	model = updateModel(t, model, key(tea.KeyRight, "", tea.ModShift))
	if model.Layout.SidebarWidth != 31 {
		t.Fatalf("after Shift+Right SidebarWidth = %d, want 31", model.Layout.SidebarWidth)
	}
	model = updateModel(t, model, key(tea.KeyLeft, "", tea.ModShift))
	if model.Layout.SidebarWidth != 30 {
		t.Fatalf("after Shift+Left SidebarWidth = %d, want 30", model.Layout.SidebarWidth)
	}
	model = updateModel(t, model, tea.MouseClickMsg{X: model.Layout.DividerX, Y: 0, Button: tea.MouseLeft})
	model = updateModel(t, model, tea.MouseMotionMsg{X: 40, Y: 0, Button: tea.MouseLeft})
	if model.Layout.SidebarWidth != 40 {
		t.Fatalf("after divider drag SidebarWidth = %d, want 40", model.Layout.SidebarWidth)
	}
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 70, Height: 8})
	total := model.Layout.SidebarWidth + model.Layout.DividerWidth + model.Layout.ViewportWidth
	if total != 70 {
		t.Fatalf("pane total = %d, want terminal width 70", total)
	}
	if model.Layout.TerminalHeight != 7 || model.Viewport.Height() != 7 {
		t.Fatalf("content height = %d/%d, want 7", model.Layout.TerminalHeight, model.Viewport.Height())
	}
}

func TestModelPersistsSidebarWidthOnResize(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "README.md"), []byte("# Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := scanner.Scan(workspace)
	if err != nil {
		t.Fatal(err)
	}
	store := config.NewStore(t.TempDir())
	model := NewModel(result, config.WorkspacePreferences{}, store)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 100, Height: 10})

	model = updateModel(t, model, key(tea.KeyRight, "", tea.ModShift))

	preferences, issue := store.Load(result.Workspace)
	if issue != nil {
		t.Fatalf("Load() issue = %v, want nil", issue)
	}
	if preferences.SidebarWidth != model.Layout.PreferredSidebarWidth {
		t.Fatalf("persisted SidebarWidth = %d, want %d", preferences.SidebarWidth, model.Layout.PreferredSidebarWidth)
	}
	restored := NewModel(result, preferences, store)
	restored = updateModel(t, restored, tea.WindowSizeMsg{Width: 100, Height: 10})
	if restored.Layout.SidebarWidth != model.Layout.SidebarWidth {
		t.Fatalf("restored SidebarWidth = %d, want %d", restored.Layout.SidebarWidth, model.Layout.SidebarWidth)
	}
}

func TestModelMouseLinksNavigateStatusAndChooser(t *testing.T) {
	model := testModel(t, map[string]string{
		"root.md":   "[Guide](guide.md)\n[Missing](missing.md)\n[Web](https://example.com)\n[Outside](../outside.md)\n[[note]]\n",
		"guide.md":  "# Guide\n",
		"a/note.md": "# A\n",
		"b/note.md": "# B\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 100, Height: 12})
	root, _ := model.documentByRelPath("root.md")
	model.openDocument(root, false)

	model = clickViewport(t, model, 1, 0)
	assertCurrentDocument(t, model, "guide.md")
	model.navigateBack()
	model = clickViewport(t, model, 1, 1)
	assertCurrentDocument(t, model, "root.md")
	assertStatusContains(t, model, "Broken link")
	model = clickViewport(t, model, 1, 2)
	assertCurrentDocument(t, model, "root.md")
	assertStatusContains(t, model, "Unsupported link")

	model = clickViewport(t, model, 1, 3)
	assertCurrentDocument(t, model, "root.md")
	assertStatusContains(t, model, "outside workspace")

	model = clickViewport(t, model, 1, 4)
	if !model.Chooser.Open {
		t.Fatal("Chooser.Open = false, want ambiguous wiki chooser")
	}
	model = updateModel(t, model, printable("2"))
	assertCurrentDocument(t, model, "b/note.md")
}

func TestModelBackspaceNavigatesHistory(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
		"b.md": "# B\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	b, _ := model.documentByRelPath("b.md")
	model.openDocument(a, false)
	model.openDocument(b, true)

	model = updateModel(t, model, key(tea.KeyBackspace, "", 0))
	assertCurrentDocument(t, model, "a.md")
}

func TestModelNonFatalReadErrorsBecomeStatus(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
		"b.md": "# B\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	b, _ := model.documentByRelPath("b.md")
	model.openDocument(a, false)
	if err := os.Remove(b.Path); err != nil {
		t.Fatal(err)
	}

	model.openDocument(b, true)
	assertCurrentDocument(t, model, "a.md")
	if model.History.Len() != 0 {
		t.Fatalf("History.Len = %d, want 0 after failed open", model.History.Len())
	}
	assertStatusContains(t, model, "Open b.md")
}

func TestModelResizeReloadErrorsBecomeStatus(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	model.openDocument(a, false)
	if err := os.Remove(a.Path); err != nil {
		t.Fatal(err)
	}

	model = updateModel(t, model, key(tea.KeyRight, "", tea.ModShift))

	assertCurrentDocument(t, model, "a.md")
	assertStatusContains(t, model, "Reload a.md")
}

func TestModelEditWithoutActiveDocumentSetsStatus(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})

	updated, cmd := updateModelWithCmd(t, model, printable("e"))

	if cmd != nil {
		t.Fatal("edit command = non-nil, want nil without active document")
	}
	if updated.Editing {
		t.Fatal("Editing = true, want false without active document")
	}
	assertStatusContains(t, updated, "No active Markdown file")
}

func TestModelEditModeEditsSavesAndShowsIndicator(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	model.openDocument(a, false)

	model = updateModel(t, model, printable("e"))

	if !model.Editing {
		t.Fatal("Editing = false, want inline edit mode")
	}
	if model.EditDirty {
		t.Fatal("EditDirty = true, want clean buffer on entry")
	}
	if !strings.Contains(model.render(), "Editing: saved") {
		t.Fatalf("render missing saved indicator: %q", model.render())
	}

	model = updateModel(t, model, printable("!"))

	if !model.EditDirty {
		t.Fatal("EditDirty = false, want modified buffer")
	}
	if got := model.EditLines[0]; got != "!# A" {
		t.Fatalf("EditLines[0] = %q, want inserted text", got)
	}
	if !strings.Contains(model.render(), "Editing: modified") {
		t.Fatalf("render missing modified indicator: %q", model.render())
	}

	model = updateModel(t, model, key('s', "s", tea.ModCtrl))

	content, err := os.ReadFile(a.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(content); got != "!# A\n" {
		t.Fatalf("file content = %q, want saved edit", got)
	}
	if model.EditDirty {
		t.Fatal("EditDirty = true, want clean buffer after save")
	}
	if !strings.Contains(model.render(), "Editing: saved") {
		t.Fatalf("render missing saved indicator after save: %q", model.render())
	}

	model = updateModel(t, model, printable("?"))
	model = updateModel(t, model, key('s', "s", tea.ModSuper))
	content, err = os.ReadFile(a.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(content); got != "!?# A\n" {
		t.Fatalf("file content = %q, want terminal-forwarded Cmd+S save", got)
	}
}

func TestModelEditEscapeDiscardsChanges(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "original\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	model.openDocument(a, false)

	model = updateModel(t, model, printable("e"))
	model = updateModel(t, model, printable("!"))
	model = updateModel(t, model, key(tea.KeyEsc, "", 0))

	if model.Editing {
		t.Fatal("Editing = true, want false after Esc")
	}
	assertCurrentDocument(t, model, "a.md")
	content, err := os.ReadFile(a.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(content); got != "original\n" {
		t.Fatalf("file content = %q, want discarded edit", got)
	}
	assertStatusContains(t, model, "Discarded edits")
}

func TestModelEditEnterAndBackspaceUpdateBuffer(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "ab\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	model.openDocument(a, false)

	model = updateModel(t, model, printable("e"))
	model = updateModel(t, model, key(tea.KeyRight, "", 0))
	model = updateModel(t, model, key(tea.KeyEnter, "", 0))

	if got := strings.Join(model.EditLines, "|"); got != "a|b" {
		t.Fatalf("EditLines = %q, want split line", got)
	}

	model = updateModel(t, model, key(tea.KeyBackspace, "", 0))

	if got := strings.Join(model.EditLines, "|"); got != "ab" {
		t.Fatalf("EditLines = %q, want joined line after backspace", got)
	}
}

func TestModelEditSaveFailureKeepsEditModeOpen(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	model.openDocument(a, false)
	model = updateModel(t, model, printable("e"))
	model = updateModel(t, model, printable("!"))
	if err := os.Remove(a.Path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(a.Path, 0o755); err != nil {
		t.Fatal(err)
	}

	model = updateModel(t, model, key('s', "s", tea.ModCtrl))

	if !model.Editing {
		t.Fatal("Editing = false, want edit mode to remain open after save failure")
	}
	if !model.EditDirty {
		t.Fatal("EditDirty = false, want unsaved buffer after save failure")
	}
	assertStatusContains(t, model, "Save a.md")
}

func TestModelRefreshWorkspaceRescansListingAndReloadsCurrentDocument(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# Old\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	model.openDocument(a, false)
	writeWorkspaceFile(t, model.Workspace, "a.md", "# New\n")
	writeWorkspaceFile(t, model.Workspace, "b.md", "# B\n")

	model = updateModel(t, model, printable("R"))

	assertCurrentDocument(t, model, "a.md")
	if !strings.Contains(model.Viewport.View(), "New") {
		t.Fatalf("Viewport = %q, want refreshed document content", model.Viewport.View())
	}
	assertRelPaths(t, model.Tree.VisibleRows(), []string{"a.md", "b.md"})
	if _, ok := model.documentByRelPath("b.md"); !ok {
		t.Fatal("documentByRelPath(b.md) ok = false, want refreshed scan result")
	}
	model.Search.OpenSearch()
	if got := relPathsFromMatches(model.Search.Matches); !containsString(got, "b.md") {
		t.Fatalf("Search matches = %#v, want refreshed b.md entry", got)
	}
	assertStatusContains(t, model, "Reloaded 2 Markdown files")
}

func TestModelRefreshWorkspaceKeepsSidebarSelection(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# Old\n",
		"b.md": "# B\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	model.openDocument(a, false)
	model.Tree.HandleKey(TreeKeyDown)
	assertSelectedRelPath(t, model.Tree, "b.md")
	writeWorkspaceFile(t, model.Workspace, "a.md", "# New\n")
	writeWorkspaceFile(t, model.Workspace, "c.md", "# C\n")

	model = updateModel(t, model, printable("R"))

	assertCurrentDocument(t, model, "a.md")
	if !strings.Contains(model.Viewport.View(), "New") {
		t.Fatalf("Viewport = %q, want refreshed active document content", model.Viewport.View())
	}
	assertSelectedRelPath(t, model.Tree, "b.md")
	assertRelPaths(t, model.Tree.VisibleRows(), []string{"a.md", "b.md", "c.md"})
}

func TestModelRefreshWorkspaceClearsDeletedActiveDocument(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
		"b.md": "# B\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	model.openDocument(a, false)
	if err := os.Remove(a.Path); err != nil {
		t.Fatal(err)
	}

	model = updateModel(t, model, printable("R"))

	if model.Current.Path != "" {
		t.Fatalf("Current.Path = %q, want cleared active document", model.Current.Path)
	}
	if strings.Contains(model.Viewport.View(), "A") {
		t.Fatalf("Viewport = %q, want deleted document content cleared", model.Viewport.View())
	}
	assertRelPaths(t, model.Tree.VisibleRows(), []string{"b.md"})
	assertStatusContains(t, model, "Active Markdown file is no longer available")
}

func TestModelRefreshWorkspaceReportsEmptyWorkspace(t *testing.T) {
	model := testModel(t, map[string]string{
		"a.md": "# A\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
	a, _ := model.documentByRelPath("a.md")
	model.openDocument(a, false)
	if err := os.Remove(a.Path); err != nil {
		t.Fatal(err)
	}

	model = updateModel(t, model, printable("R"))

	if model.Current.Path != "" {
		t.Fatalf("Current.Path = %q, want cleared active document", model.Current.Path)
	}
	if got := len(model.Tree.VisibleRows()); got != 0 {
		t.Fatalf("len(Tree.VisibleRows()) = %d, want empty listing", got)
	}
	assertStatusContains(t, model, "No Markdown files found")
}

func TestModelQuitKeysReturnQuitCommand(t *testing.T) {
	model := Model{}
	for _, msg := range []tea.KeyPressMsg{
		printable("q"),
		key('c', "", tea.ModCtrl),
	} {
		_, cmd := model.Update(msg)
		if cmd == nil {
			t.Fatalf("Update(%q) cmd = nil, want quit", msg.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("Update(%q) cmd() = %#v, want QuitMsg", msg.String(), cmd())
		}
	}
}

func testModel(t *testing.T, files map[string]string, sidebarWidth int) Model {
	t.Helper()
	workspace := t.TempDir()
	for relPath, content := range files {
		path := filepath.Join(workspace, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	result, err := scanner.Scan(workspace)
	if err != nil {
		t.Fatal(err)
	}
	return NewModel(result, config.WorkspacePreferences{SidebarWidth: sidebarWidth}, config.NewStore(t.TempDir()))
}

func updateModel(t *testing.T, model Model, msg tea.Msg) Model {
	t.Helper()
	updated, _ := model.Update(msg)
	return updated.(Model)
}

func updateModelWithCmd(t *testing.T, model Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	updated, cmd := model.Update(msg)
	return updated.(Model), cmd
}

func writeWorkspaceFile(t *testing.T, workspace, relPath, content string) {
	t.Helper()
	path := filepath.Join(workspace, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertCurrentDocument(t *testing.T, model Model, relPath string) {
	t.Helper()
	if model.Current.RelPath != relPath {
		t.Fatalf("Current = %q, want %q", model.Current.RelPath, relPath)
	}
}

func assertStatusContains(t *testing.T, model Model, substring string) {
	t.Helper()
	if !strings.Contains(model.Status.Text, substring) {
		t.Fatalf("Status = %q, want substring %q", model.Status.Text, substring)
	}
}

func clickViewport(t *testing.T, model Model, x, y int) Model {
	t.Helper()
	return updateModel(t, model, tea.MouseClickMsg{
		X:      model.Layout.ViewportX + model.Viewport.LineGutterWidth() + x,
		Y:      y,
		Button: tea.MouseLeft,
	})
}

func key(code rune, text string, mod tea.KeyMod) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code, Text: text, Mod: mod})
}

func printable(text string) tea.KeyPressMsg {
	runes := []rune(text)
	return key(runes[0], text, 0)
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func stripRenderedLineNumber(line string) string {
	line = strings.TrimLeft(line, " ")
	for i, r := range line {
		if r < '0' || r > '9' {
			if r == ' ' {
				return line[i+1:]
			}
			return line
		}
	}
	return line
}

func visibleRelPaths(rows []TreeRow) []string {
	paths := make([]string, len(rows))
	for i, row := range rows {
		paths[i] = row.RelPath
	}
	return paths
}

func longDocument(lines int) string {
	var builder strings.Builder
	for i := 0; i < lines; i++ {
		builder.WriteString("line\n")
	}
	return builder.String()
}

func (m Model) documentByRelPath(relPath string) (scanner.Document, bool) {
	for _, document := range m.result.Documents {
		if document.RelPath == relPath {
			return document, true
		}
	}
	return scanner.Document{}, false
}
