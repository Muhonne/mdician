package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"mdician/internal/config"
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
	if model.Current.RelPath != "a.md" {
		t.Fatalf("Current = %q, want a.md", model.Current.RelPath)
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

func TestModelMouseLinksNavigateStatusAndChooser(t *testing.T) {
	model := testModel(t, map[string]string{
		"root.md":   "[Guide](guide.md)\n[Missing](missing.md)\n[Web](https://example.com)\n[[note]]\n",
		"guide.md":  "# Guide\n",
		"a/note.md": "# A\n",
		"b/note.md": "# B\n",
	}, 0)
	model = updateModel(t, model, tea.WindowSizeMsg{Width: 100, Height: 12})
	root, _ := model.documentByRelPath("root.md")
	model.openDocument(root, false)

	model = clickViewport(t, model, 1, 0)
	if model.Current.RelPath != "guide.md" {
		t.Fatalf("after Guide click Current = %q, want guide.md", model.Current.RelPath)
	}
	model.navigateBack()
	model = clickViewport(t, model, 1, 1)
	if model.Current.RelPath != "root.md" {
		t.Fatalf("after broken click Current = %q, want root.md", model.Current.RelPath)
	}
	if !strings.Contains(model.Status.Text, "Broken link") {
		t.Fatalf("Status = %q, want broken link message", model.Status.Text)
	}
	model = clickViewport(t, model, 1, 2)
	if model.Current.RelPath != "root.md" {
		t.Fatalf("after unsupported click Current = %q, want root.md", model.Current.RelPath)
	}
	if !strings.Contains(model.Status.Text, "Unsupported link") {
		t.Fatalf("Status = %q, want unsupported link message", model.Status.Text)
	}

	model = clickViewport(t, model, 1, 3)
	if !model.Chooser.Open {
		t.Fatal("Chooser.Open = false, want ambiguous wiki chooser")
	}
	model = updateModel(t, model, printable("2"))
	if model.Current.RelPath != "b/note.md" {
		t.Fatalf("after chooser Current = %q, want b/note.md", model.Current.RelPath)
	}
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
	if model.Current.RelPath != "a.md" {
		t.Fatalf("after Backspace Current = %q, want a.md", model.Current.RelPath)
	}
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
	if model.Current.RelPath != "a.md" {
		t.Fatalf("Current = %q, want a.md after failed open", model.Current.RelPath)
	}
	if model.History.Len() != 0 {
		t.Fatalf("History.Len = %d, want 0 after failed open", model.History.Len())
	}
	if !strings.Contains(model.Status.Text, "Open b.md") {
		t.Fatalf("Status = %q, want read error", model.Status.Text)
	}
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

	if model.Current.RelPath != "a.md" {
		t.Fatalf("Current = %q, want a.md after failed reload", model.Current.RelPath)
	}
	if !strings.Contains(model.Status.Text, "Reload a.md") {
		t.Fatalf("Status = %q, want reload error", model.Status.Text)
	}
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

func clickViewport(t *testing.T, model Model, x, y int) Model {
	t.Helper()
	return updateModel(t, model, tea.MouseClickMsg{
		X:      model.Layout.ViewportX + x,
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
