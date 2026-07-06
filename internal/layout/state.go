package layout

const (
	// InitialSidebarWidth is the documented starting width for the file tree.
	InitialSidebarWidth = 30
	// DividerWidth is the terminal column occupied by the vertical pane divider.
	DividerWidth = 1
	// MinSidebarWidth is the smallest normal file tree width used while resizing.
	MinSidebarWidth = 10
	// MinViewportWidth is the smallest normal Markdown viewport width used while resizing.
	MinViewportWidth = 20
	// ResizeStep is the number of terminal columns changed by keyboard resizing.
	ResizeStep = 1
	// MarkdownContentWidthCap is the maximum rendered Markdown content width.
	MarkdownContentWidthCap = 120
	// WideViewportLeftPadding is applied when the viewport exceeds the cap.
	WideViewportLeftPadding = 6
)

// Key is a normalized layout key understood by the layout manager.
type Key string

const (
	// KeyShiftLeft decreases the sidebar width by ResizeStep.
	KeyShiftLeft Key = "shift+left"
	// KeyShiftRight increases the sidebar width by ResizeStep.
	KeyShiftRight Key = "shift+right"
)

// Area describes a rectangular terminal-cell region.
type Area struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Contains reports whether x,y is inside the area.
func (a Area) Contains(x, y int) bool {
	return x >= a.X &&
		y >= a.Y &&
		x < a.X+a.Width &&
		y < a.Y+a.Height
}

// State records terminal, pane, divider, and Markdown sizing dimensions.
type State struct {
	TerminalWidth  int
	TerminalHeight int

	PreferredSidebarWidth int
	SidebarWidth          int

	DividerX     int
	DividerWidth int

	ViewportX      int
	ViewportWidth  int
	ViewportHeight int

	MarkdownContentWidth int
	MarkdownLeftPadding  int

	DraggingDivider bool
}

// NewState creates a layout for a terminal. preferredSidebarWidth may be zero
// when no stored preference exists.
func NewState(terminalWidth, terminalHeight, preferredSidebarWidth int) State {
	if preferredSidebarWidth <= 0 {
		preferredSidebarWidth = InitialSidebarWidth
	}
	state := State{
		TerminalWidth:         max(0, terminalWidth),
		TerminalHeight:        max(0, terminalHeight),
		PreferredSidebarWidth: preferredSidebarWidth,
	}
	state.recalculate()
	return state
}

// ResizeTerminal applies a terminal resize and clamps pane widths as needed.
func (s *State) ResizeTerminal(width, height int) {
	s.TerminalWidth = max(0, width)
	s.TerminalHeight = max(0, height)
	s.recalculate()
}

// HandleKey applies a normalized keyboard resize command.
func (s *State) HandleKey(key Key) bool {
	switch key {
	case KeyShiftLeft:
		return s.ResizeSidebar(-ResizeStep)
	case KeyShiftRight:
		return s.ResizeSidebar(ResizeStep)
	default:
		return false
	}
}

// ResizeSidebar changes the sidebar by delta terminal columns.
func (s *State) ResizeSidebar(delta int) bool {
	return s.SetSidebarWidth(s.SidebarWidth + delta)
}

// SetSidebarWidth sets the preferred sidebar width, clamped to usable limits.
func (s *State) SetSidebarWidth(width int) bool {
	old := s.SidebarWidth
	s.PreferredSidebarWidth = clamp(width, s.minSidebarWidth(), s.maxSidebarWidth())
	s.recalculate()
	return s.SidebarWidth != old
}

// BeginDividerDrag starts mouse resizing when the coordinate is on the divider.
func (s *State) BeginDividerDrag(x int) bool {
	if !s.HitDivider(x, 0) {
		return false
	}
	s.DraggingDivider = true
	return true
}

// DragDivider moves the divider to x while a drag is active.
func (s *State) DragDivider(x int) bool {
	if !s.DraggingDivider {
		return false
	}
	return s.SetSidebarWidth(x)
}

// EndDividerDrag clears mouse divider drag state.
func (s *State) EndDividerDrag() {
	s.DraggingDivider = false
}

// SidebarArea returns the terminal region occupied by the sidebar.
func (s State) SidebarArea() Area {
	return Area{X: 0, Y: 0, Width: s.SidebarWidth, Height: s.TerminalHeight}
}

// DividerArea returns the terminal region occupied by the divider.
func (s State) DividerArea() Area {
	return Area{X: s.DividerX, Y: 0, Width: s.DividerWidth, Height: s.TerminalHeight}
}

// ViewportArea returns the terminal region occupied by the Markdown viewport.
func (s State) ViewportArea() Area {
	return Area{X: s.ViewportX, Y: 0, Width: s.ViewportWidth, Height: s.ViewportHeight}
}

// HitDivider reports whether x,y is inside the divider.
func (s State) HitDivider(x, y int) bool {
	return s.DividerArea().Contains(x, y)
}

// HitViewport reports whether x,y is inside the viewport.
func (s State) HitViewport(x, y int) bool {
	return s.ViewportArea().Contains(x, y)
}

func (s *State) recalculate() {
	if s.PreferredSidebarWidth <= 0 {
		s.PreferredSidebarWidth = InitialSidebarWidth
	}
	s.SidebarWidth = clamp(s.PreferredSidebarWidth, s.minSidebarWidth(), s.maxSidebarWidth())
	s.DividerWidth = s.effectiveDividerWidth()
	s.DividerX = s.SidebarWidth
	s.ViewportX = s.SidebarWidth + s.DividerWidth
	s.ViewportWidth = max(0, s.TerminalWidth-s.ViewportX)
	s.ViewportHeight = s.TerminalHeight
	s.MarkdownContentWidth, s.MarkdownLeftPadding = markdownDimensions(s.ViewportWidth)
}

func (s State) effectiveDividerWidth() int {
	if s.TerminalWidth <= 0 {
		return 0
	}
	return DividerWidth
}

func (s State) minSidebarWidth() int {
	maxWidth := s.maxSidebarWidth()
	if maxWidth >= MinSidebarWidth {
		return MinSidebarWidth
	}
	return max(0, maxWidth)
}

func (s State) maxSidebarWidth() int {
	if s.TerminalWidth <= DividerWidth {
		return 0
	}

	normalMax := s.TerminalWidth - DividerWidth - MinViewportWidth
	if normalMax >= MinSidebarWidth {
		return normalMax
	}

	// Extremely narrow terminals cannot satisfy both normal minimums. Preserve
	// a divider and at least one viewport column where possible.
	return max(0, s.TerminalWidth-DividerWidth-1)
}

func markdownDimensions(viewportWidth int) (contentWidth, leftPadding int) {
	if viewportWidth <= 0 {
		return 0, 0
	}
	if viewportWidth <= MarkdownContentWidthCap {
		return viewportWidth, 0
	}

	leftPadding = WideViewportLeftPadding
	contentWidth = min(MarkdownContentWidthCap, max(0, viewportWidth-leftPadding))
	return contentWidth, leftPadding
}

func clamp(value, low, high int) int {
	if high < low {
		return high
	}
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
