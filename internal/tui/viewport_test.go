package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	xansi "github.com/charmbracelet/x/ansi"

	"mdician/internal/links"
	"mdician/internal/scanner"
)

func TestViewportTracksAndClampsScrollPosition(t *testing.T) {
	viewport := viewportWithLines(10, 3, 8)

	if viewport.ScrollY() != 0 {
		t.Fatalf("initial ScrollY = %d, want 0", viewport.ScrollY())
	}
	if viewport.MaxScrollY() != 5 {
		t.Fatalf("MaxScrollY = %d, want 5", viewport.MaxScrollY())
	}

	viewport.ScrollBy(99)
	if viewport.ScrollY() != 5 {
		t.Fatalf("after large down ScrollY = %d, want max 5", viewport.ScrollY())
	}
	viewport.ScrollBy(-99)
	if viewport.ScrollY() != 0 {
		t.Fatalf("after large up ScrollY = %d, want 0", viewport.ScrollY())
	}
}

func TestViewportLineScrolling(t *testing.T) {
	viewport := viewportWithLines(10, 3, 8)

	if !viewport.HandleKey(ViewportKeyDown) {
		t.Fatal("Down changed = false, want true")
	}
	if viewport.ScrollY() != 1 {
		t.Fatalf("after Down ScrollY = %d, want 1", viewport.ScrollY())
	}
	if !viewport.HandleKey(ViewportKeyUp) {
		t.Fatal("Up changed = false, want true")
	}
	if viewport.ScrollY() != 0 {
		t.Fatalf("after Up ScrollY = %d, want 0", viewport.ScrollY())
	}
	if viewport.HandleKey(ViewportKeyUp) {
		t.Fatal("Up at top changed = true, want false")
	}
}

func TestViewportFullPageScrolling(t *testing.T) {
	viewport := viewportWithLines(10, 4, 20)

	viewport.HandleKey(ViewportKeyPageDown)
	if viewport.ScrollY() != 4 {
		t.Fatalf("after PageDown ScrollY = %d, want 4", viewport.ScrollY())
	}
	viewport.HandleKey(ViewportKeyPageUp)
	if viewport.ScrollY() != 0 {
		t.Fatalf("after PageUp ScrollY = %d, want 0", viewport.ScrollY())
	}
}

func TestViewportHalfPageScrolling(t *testing.T) {
	viewport := viewportWithLines(10, 5, 20)

	viewport.HandleKey(ViewportKeyHalfDown)
	if viewport.ScrollY() != 2 {
		t.Fatalf("after d ScrollY = %d, want half page 2", viewport.ScrollY())
	}
	viewport.HandleKey(ViewportKeyHalfUp)
	if viewport.ScrollY() != 0 {
		t.Fatalf("after u ScrollY = %d, want 0", viewport.ScrollY())
	}

	tiny := viewportWithLines(10, 1, 3)
	tiny.HandleKey(ViewportKeyHalfDown)
	if tiny.ScrollY() != 1 {
		t.Fatalf("after d in one-line viewport ScrollY = %d, want at least one line", tiny.ScrollY())
	}
}

func TestViewportMouseWheelScrolling(t *testing.T) {
	viewport := viewportWithLines(10, 3, 8)

	if !viewport.HandleMouseWheel(tea.MouseWheelDown) {
		t.Fatal("wheel down changed = false, want true")
	}
	if viewport.ScrollY() != 1 {
		t.Fatalf("after wheel down ScrollY = %d, want 1", viewport.ScrollY())
	}
	if !viewport.HandleMouseWheel(tea.MouseWheelUp) {
		t.Fatal("wheel up changed = false, want true")
	}
	if viewport.ScrollY() != 0 {
		t.Fatalf("after wheel up ScrollY = %d, want 0", viewport.ScrollY())
	}
}

func TestViewportLinkHitTestingAccountsForScroll(t *testing.T) {
	viewport := viewportWithLines(30, 3, 8)
	viewport.SetLinkReferences([]links.Reference{
		{Target: "hidden.md", Text: "Hidden", Line: 0, StartColumn: 0, EndColumn: 6},
		{Target: "guide.md", Text: "Guide", Line: 3, StartColumn: 8, EndColumn: 13},
	})
	viewport.ScrollBy(2)

	ref, ok := viewport.HitTestLink(9, 1)
	if !ok || ref.Target != "guide.md" {
		t.Fatalf("HitTestLink(9, 1) = %#v, %v; want guide.md", ref, ok)
	}
	if _, ok := viewport.HitTestLink(9, 0); ok {
		t.Fatal("HitTestLink on non-link row ok = true, want false")
	}
	if _, ok := viewport.HitTestLink(14, 1); ok {
		t.Fatal("HitTestLink outside link columns ok = true, want false")
	}
	if _, ok := viewport.HitTestLink(0, -1); ok {
		t.Fatal("HitTestLink outside viewport ok = true, want false")
	}
}

func TestViewportLineNumberGutterRendersAndHitTestsSourceLines(t *testing.T) {
	viewport := viewportWithLines(30, 3, 8)
	viewport.SetSourceLines([]string{"first", "second", "third", "fourth"})
	viewport.ScrollBy(1)

	view := viewport.View()
	if !strings.Contains(view, " 2 line-01") || strings.Contains(view, "|") {
		t.Fatalf("View() = %q, want visible line-number gutter without pipe", view)
	}
	if viewport.LineGutterWidth() != len(" 1 ") {
		t.Fatalf("LineGutterWidth() = %d, want %d", viewport.LineGutterWidth(), len(" 1 "))
	}

	line, text, ok := viewport.HitTestLineNumber(0, 1)
	if !ok || line != 2 || text != "third" {
		t.Fatalf("HitTestLineNumber(0, 1) = %d, %q, %v; want third source line", line, text, ok)
	}
	if _, _, ok := viewport.HitTestLineNumber(viewport.LineGutterWidth(), 1); ok {
		t.Fatal("HitTestLineNumber outside gutter ok = true, want false")
	}
}

func TestViewportLineNumberGutterHitTestsRenderedLinesBeyondSourceLines(t *testing.T) {
	viewport := viewportWithLines(30, 3, 103)
	sourceLines := make([]string, 100)
	for i := range sourceLines {
		sourceLines[i] = fmt.Sprintf("source-%02d", i)
	}
	viewport.SetSourceLines(sourceLines)
	viewport.ScrollBy(99)

	line, text, ok := viewport.HitTestLineNumber(0, 1)
	if !ok || line != 100 || text != "line-100" {
		t.Fatalf("HitTestLineNumber(0, 1) = %d, %q, %v; want rendered line 101", line, text, ok)
	}
}

func TestViewportCopiedLineGetsLightBackground(t *testing.T) {
	viewport := viewportWithLines(30, 3, 8)
	viewport.SetSourceLines([]string{"first", "second", "third"})
	viewport.SetCopiedLine(1)

	view := viewport.View()
	if !strings.Contains(view, "48;5;250") || !strings.Contains(xansi.Strip(view), " 2 line-01") {
		t.Fatalf("View() = %q, want copied line highlight on second row", view)
	}

	viewport.ClearCopiedLine()
	if view := viewport.View(); strings.Contains(view, "48;5;250") {
		t.Fatalf("View() = %q, want copied line highlight cleared", view)
	}
}

func TestViewportLinkHitTestingOffsetsLineNumberGutter(t *testing.T) {
	viewport := viewportWithLines(30, 3, 8)
	viewport.SetSourceLines([]string{"[Guide](guide.md)"})
	viewport.SetLinkReferences([]links.Reference{
		{Target: "guide.md", Text: "Guide", Line: 0, StartColumn: 0, EndColumn: 5},
	})

	if _, ok := viewport.HitTestLink(0, 0); ok {
		t.Fatal("HitTestLink inside line-number gutter ok = true, want false")
	}
	ref, ok := viewport.HitTestLink(viewport.LineGutterWidth(), 0)
	if !ok || ref.Target != "guide.md" {
		t.Fatalf("HitTestLink after gutter = %#v, %v; want guide.md", ref, ok)
	}
}

func TestViewportHitTestsLinksButEnterDoesNot(t *testing.T) {
	viewport := NewViewport(20, 4)
	viewport.SetLinkReferences([]links.Reference{
		{Target: "guide.md", Text: "Guide", Line: 0, StartColumn: 2, EndColumn: 7},
	})

	ref, ok := viewport.HitTestLink(3, 0)
	if !ok || ref.Target != "guide.md" {
		t.Fatalf("HitTestLink(3, 0) = %#v, %v; want guide.md", ref, ok)
	}
	if viewport.HandleKey(ViewportKeyEnter) {
		t.Fatal("HandleKey(enter) = true, want false for mouse-only links")
	}
	if len(viewport.LinkReferences()) != 1 {
		t.Fatalf("LinkReferences() length = %d, want no keyboard focus targets created", len(viewport.LinkReferences()))
	}
}

func TestViewportVisibleLinesAndResizeClamp(t *testing.T) {
	viewport := viewportWithLines(10, 3, 6)
	viewport.ScrollBy(3)

	visible := viewport.VisibleLines()
	if len(visible) != 3 || visible[0] != "line-03" || visible[2] != "line-05" {
		t.Fatalf("VisibleLines() = %#v, want lines 3..5", visible)
	}

	viewport.SetSize(10, 5)
	if viewport.ScrollY() != 1 {
		t.Fatalf("after taller resize ScrollY = %d, want clamped max 1", viewport.ScrollY())
	}
}

func TestViewportEmptyContentIsStable(t *testing.T) {
	viewport := NewViewport(10, 5)

	if viewport.LineCount() != 1 {
		t.Fatalf("LineCount = %d, want one empty display line", viewport.LineCount())
	}
	if viewport.ScrollY() != 0 || viewport.MaxScrollY() != 0 {
		t.Fatalf("ScrollY/MaxScrollY = %d/%d, want 0/0", viewport.ScrollY(), viewport.MaxScrollY())
	}
}

func TestModelViewportScrollingDoesNotAffectSidebarSelection(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		{Path: "/workspace/a.md", RelPath: "a.md", Parts: []string{"a.md"}},
		{Path: "/workspace/b.md", RelPath: "b.md", Parts: []string{"b.md"}},
	}})
	tree.HandleKey(TreeKeyDown)
	before := tree.SelectedIndex()

	model := Model{
		Tree:     tree,
		Viewport: viewportWithLines(10, 3, 8),
		Focus:    FocusViewport,
	}

	updated, _ := model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	after := updated.(Model)

	if after.Viewport.ScrollY() != 1 {
		t.Fatalf("Viewport ScrollY = %d, want 1", after.Viewport.ScrollY())
	}
	if after.Tree.SelectedIndex() != before {
		t.Fatalf("Tree selected = %d, want unchanged %d", after.Tree.SelectedIndex(), before)
	}
}

func TestModelMouseWheelScrollsViewport(t *testing.T) {
	model := Model{
		Viewport: viewportWithLines(10, 3, 8),
	}
	model.Layout.ResizeTerminal(50, 10)
	model.Viewport.SetSize(model.Layout.ViewportWidth, 3)

	updated, _ := model.Update(tea.MouseWheelMsg{X: model.Layout.ViewportX, Y: 0, Button: tea.MouseWheelDown})
	after := updated.(Model)

	if after.Viewport.ScrollY() != 1 {
		t.Fatalf("Viewport ScrollY = %d, want 1 after mouse wheel", after.Viewport.ScrollY())
	}
}

func viewportWithLines(width, height, count int) Viewport {
	viewport := NewViewport(width, height)
	lines := make([]string, count)
	for i := range lines {
		lines[i] = fmt.Sprintf("line-%02d", i)
	}
	viewport.SetContent(strings.Join(lines, "\n"))
	return viewport
}
