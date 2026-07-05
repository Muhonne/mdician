// Package layout will calculate mdician's sidebar and Markdown viewport sizes.
package layout

const (
	// InitialSidebarWidth is the documented starting width for the file tree.
	InitialSidebarWidth = 30
	// MarkdownContentWidthCap is the maximum rendered Markdown content width.
	MarkdownContentWidthCap = 120
	// WideViewportLeftPadding is applied when the viewport exceeds the cap.
	WideViewportLeftPadding = 6
)

// State records the terminal and pane dimensions owned by the layout manager.
type State struct {
	TerminalWidth int
	SidebarWidth  int
	ViewportWidth int
}
