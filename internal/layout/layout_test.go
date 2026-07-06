package layout

import "testing"

func TestNewStateStartsWithInitialSidebarAndRemainingViewport(t *testing.T) {
	state := NewState(100, 40, 0)

	if state.TerminalWidth != 100 || state.TerminalHeight != 40 {
		t.Fatalf("terminal = %dx%d, want 100x40", state.TerminalWidth, state.TerminalHeight)
	}
	if state.SidebarWidth != InitialSidebarWidth {
		t.Fatalf("SidebarWidth = %d, want %d", state.SidebarWidth, InitialSidebarWidth)
	}
	if state.DividerX != state.SidebarWidth {
		t.Fatalf("DividerX = %d, want sidebar width %d", state.DividerX, state.SidebarWidth)
	}
	wantViewport := 100 - InitialSidebarWidth - DividerWidth
	if state.ViewportWidth != wantViewport {
		t.Fatalf("ViewportWidth = %d, want remaining width %d", state.ViewportWidth, wantViewport)
	}
	if state.ViewportX != InitialSidebarWidth+DividerWidth {
		t.Fatalf("ViewportX = %d, want after sidebar and divider", state.ViewportX)
	}
}

func TestKeyboardResizeUsesTerminalColumnsAndClampsToUsableLayout(t *testing.T) {
	state := NewState(80, 24, 30)

	if !state.HandleKey(KeyShiftLeft) {
		t.Fatal("HandleKey(shift+left) changed = false, want true")
	}
	if state.SidebarWidth != 29 {
		t.Fatalf("after shift+left sidebar = %d, want 29 terminal columns", state.SidebarWidth)
	}
	if !state.HandleKey(KeyShiftRight) {
		t.Fatal("HandleKey(shift+right) changed = false, want true")
	}
	if state.SidebarWidth != 30 {
		t.Fatalf("after shift+right sidebar = %d, want 30 terminal columns", state.SidebarWidth)
	}

	state.SetSidebarWidth(MinSidebarWidth)
	if state.HandleKey(KeyShiftLeft) {
		t.Fatal("HandleKey(shift+left) at minimum changed = true, want false")
	}

	state.SetSidebarWidth(80)
	max := 80 - DividerWidth - MinViewportWidth
	if state.SidebarWidth != max {
		t.Fatalf("clamped sidebar = %d, want max usable %d", state.SidebarWidth, max)
	}
	if state.HandleKey(KeyShiftRight) {
		t.Fatal("HandleKey(shift+right) at maximum changed = true, want false")
	}
}

func TestMouseDividerDragChangesSidebarWidth(t *testing.T) {
	state := NewState(120, 30, 30)

	if !state.BeginDividerDrag(state.DividerX) {
		t.Fatal("BeginDividerDrag() = false, want true on divider")
	}
	if !state.DragDivider(42) {
		t.Fatal("DragDivider() changed = false, want true")
	}
	if state.SidebarWidth != 42 {
		t.Fatalf("SidebarWidth = %d, want divider drag column 42", state.SidebarWidth)
	}
	if state.DividerX != 42 {
		t.Fatalf("DividerX = %d, want current sidebar width 42", state.DividerX)
	}
	state.EndDividerDrag()
	if state.DraggingDivider {
		t.Fatal("DraggingDivider = true, want false after EndDividerDrag")
	}
}

func TestTerminalResizeRecalculatesWithoutOverlap(t *testing.T) {
	state := NewState(120, 30, 60)

	state.ResizeTerminal(45, 20)

	if state.TerminalWidth != 45 || state.TerminalHeight != 20 {
		t.Fatalf("terminal = %dx%d, want 45x20", state.TerminalWidth, state.TerminalHeight)
	}
	if state.SidebarWidth+state.DividerWidth+state.ViewportWidth > state.TerminalWidth {
		t.Fatalf("layout overlaps: sidebar %d divider %d viewport %d terminal %d",
			state.SidebarWidth, state.DividerWidth, state.ViewportWidth, state.TerminalWidth)
	}
	if state.ViewportWidth < 0 || state.SidebarWidth < 0 {
		t.Fatalf("negative pane width: state = %#v", state)
	}

	state.ResizeTerminal(120, 30)
	if state.SidebarWidth != 60 {
		t.Fatalf("sidebar after widening = %d, want restored preferred width 60", state.SidebarWidth)
	}
}

func TestInvalidPreferredSidebarWidthIsClamped(t *testing.T) {
	tooSmall := NewState(100, 30, -5)
	if tooSmall.SidebarWidth != InitialSidebarWidth {
		t.Fatalf("negative preferred sidebar = %d, want initial %d", tooSmall.SidebarWidth, InitialSidebarWidth)
	}

	tooLarge := NewState(70, 30, 500)
	wantMax := 70 - DividerWidth - MinViewportWidth
	if tooLarge.SidebarWidth != wantMax {
		t.Fatalf("oversized preferred sidebar = %d, want clamped %d", tooLarge.SidebarWidth, wantMax)
	}
}

func TestStoredSidebarWidthClampedAtStartupCanBeRestoredAfterTerminalWidens(t *testing.T) {
	state := NewState(45, 20, 60)
	if state.SidebarWidth != 24 {
		t.Fatalf("narrow startup sidebar = %d, want clamped width 24", state.SidebarWidth)
	}

	state.ResizeTerminal(120, 30)
	if state.SidebarWidth != 60 {
		t.Fatalf("sidebar after widening = %d, want stored preferred width 60", state.SidebarWidth)
	}
}

func TestMarkdownContentWidthAndPadding(t *testing.T) {
	narrow := NewState(100, 30, 30)
	if narrow.MarkdownContentWidth != narrow.ViewportWidth {
		t.Fatalf("narrow content width = %d, want viewport width %d", narrow.MarkdownContentWidth, narrow.ViewportWidth)
	}
	if narrow.MarkdownLeftPadding != 0 {
		t.Fatalf("narrow padding = %d, want 0", narrow.MarkdownLeftPadding)
	}

	wide := NewState(200, 30, 30)
	if wide.MarkdownContentWidth != MarkdownContentWidthCap {
		t.Fatalf("wide content width = %d, want cap %d", wide.MarkdownContentWidth, MarkdownContentWidthCap)
	}
	if wide.MarkdownLeftPadding != WideViewportLeftPadding {
		t.Fatalf("wide padding = %d, want %d", wide.MarkdownLeftPadding, WideViewportLeftPadding)
	}

	barelyWide := NewState(152, 30, 30)
	if barelyWide.ViewportWidth <= MarkdownContentWidthCap {
		t.Fatalf("test setup viewport = %d, want wider than cap", barelyWide.ViewportWidth)
	}
	if barelyWide.MarkdownContentWidth+barelyWide.MarkdownLeftPadding > barelyWide.ViewportWidth {
		t.Fatalf("content plus padding = %d, want within viewport %d",
			barelyWide.MarkdownContentWidth+barelyWide.MarkdownLeftPadding, barelyWide.ViewportWidth)
	}
}

func TestAreasExposePaneAndHitTestingCoordinates(t *testing.T) {
	state := NewState(100, 25, 30)

	sidebar := state.SidebarArea()
	if sidebar.X != 0 || sidebar.Y != 0 || sidebar.Width != 30 || sidebar.Height != 25 {
		t.Fatalf("SidebarArea() = %#v, want 30x25 at origin", sidebar)
	}

	divider := state.DividerArea()
	if divider.X != state.SidebarWidth || divider.Width != DividerWidth {
		t.Fatalf("DividerArea() = %#v, want x/sidebar width %d and width %d", divider, state.SidebarWidth, DividerWidth)
	}
	if !state.HitDivider(divider.X, 10) {
		t.Fatal("HitDivider() = false, want true at divider")
	}

	viewport := state.ViewportArea()
	if viewport.X != state.SidebarWidth+DividerWidth || viewport.Width != state.ViewportWidth {
		t.Fatalf("ViewportArea() = %#v, want after divider with viewport width %d", viewport, state.ViewportWidth)
	}
	if !state.HitViewport(viewport.X, 0) {
		t.Fatal("HitViewport() = false, want true inside viewport")
	}
}
