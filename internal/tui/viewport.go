package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"mdician/internal/links"
)

// ViewportKey is a normalized key understood by the Markdown viewport.
type ViewportKey string

const (
	ViewportKeyUp       ViewportKey = "up"
	ViewportKeyDown     ViewportKey = "down"
	ViewportKeyPageUp   ViewportKey = "pgup"
	ViewportKeyPageDown ViewportKey = "pgdown"
	ViewportKeyHalfUp   ViewportKey = "u"
	ViewportKeyHalfDown ViewportKey = "d"
	ViewportKeyEnter    ViewportKey = "enter"
)

// Viewport stores rendered Markdown lines and vertical scroll state.
type Viewport struct {
	width          int
	height         int
	lines          []string
	scrollY        int
	linkReferences []links.Reference
}

// NewViewport creates a viewport with stable dimensions and empty content.
func NewViewport(width, height int) Viewport {
	viewport := Viewport{}
	viewport.SetSize(width, height)
	viewport.SetContent("")
	return viewport
}

// SetSize updates viewport dimensions and clamps the current scroll position.
func (v *Viewport) SetSize(width, height int) {
	v.width = max(0, width)
	v.height = max(0, height)
	v.clampScroll()
}

// SetContent replaces rendered content and clamps the current scroll position.
func (v *Viewport) SetContent(content string) {
	if content == "" {
		v.lines = []string{""}
		v.clampScroll()
		return
	}
	v.lines = strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	if len(v.lines) == 0 {
		v.lines = []string{""}
	}
	v.clampScroll()
}

// Width returns the viewport width in terminal columns.
func (v Viewport) Width() int {
	return v.width
}

// Height returns the viewport height in terminal rows.
func (v Viewport) Height() int {
	return v.height
}

// ScrollY returns the current top rendered line index.
func (v Viewport) ScrollY() int {
	return v.scrollY
}

// LineCount returns the number of rendered content lines.
func (v Viewport) LineCount() int {
	return len(v.lines)
}

// MaxScrollY returns the largest valid top rendered line index.
func (v Viewport) MaxScrollY() int {
	return max(0, len(v.lines)-v.height)
}

// VisibleLines returns the currently visible rendered lines.
func (v Viewport) VisibleLines() []string {
	if v.height <= 0 || len(v.lines) == 0 {
		return nil
	}
	end := min(len(v.lines), v.scrollY+v.height)
	visible := make([]string, end-v.scrollY)
	copy(visible, v.lines[v.scrollY:end])
	return visible
}

// SetLinkReferences replaces the source-level references used for hit testing.
func (v *Viewport) SetLinkReferences(references []links.Reference) {
	v.linkReferences = append([]links.Reference(nil), references...)
}

// LinkReferences returns source-level link references without focus state.
func (v Viewport) LinkReferences() []links.Reference {
	return append([]links.Reference(nil), v.linkReferences...)
}

// HitTestLink maps viewport-relative terminal coordinates to a link reference.
func (v Viewport) HitTestLink(x, y int) (links.Reference, bool) {
	if x < 0 || y < 0 || x >= v.width || y >= v.height {
		return links.Reference{}, false
	}
	line := v.scrollY + y
	for _, reference := range v.linkReferences {
		if reference.Line == line &&
			x >= reference.StartColumn &&
			x < reference.EndColumn {
			return reference, true
		}
	}
	return links.Reference{}, false
}

// ActivateLinkAt activates a document link by mouse position only.
func (v Viewport) ActivateLinkAt(x, y int) (links.Reference, bool) {
	return v.HitTestLink(x, y)
}

// View returns the visible rendered content.
func (v Viewport) View() string {
	return strings.Join(v.VisibleLines(), "\n")
}

// ScrollBy moves the viewport by delta lines.
func (v *Viewport) ScrollBy(delta int) bool {
	old := v.scrollY
	v.scrollY += delta
	v.clampScroll()
	return v.scrollY != old
}

// HandleKey applies a normalized viewport scroll key.
func (v *Viewport) HandleKey(key ViewportKey) bool {
	switch key {
	case ViewportKeyUp:
		return v.ScrollBy(-1)
	case ViewportKeyDown:
		return v.ScrollBy(1)
	case ViewportKeyPageUp:
		return v.ScrollBy(-v.pageSize())
	case ViewportKeyPageDown:
		return v.ScrollBy(v.pageSize())
	case ViewportKeyHalfUp:
		return v.ScrollBy(-v.halfPageSize())
	case ViewportKeyHalfDown:
		return v.ScrollBy(v.halfPageSize())
	default:
		return false
	}
}

// HandleMouseWheel applies vertical mouse wheel scrolling.
func (v *Viewport) HandleMouseWheel(button tea.MouseButton) bool {
	switch button {
	case tea.MouseWheelUp:
		return v.ScrollBy(-1)
	case tea.MouseWheelDown:
		return v.ScrollBy(1)
	default:
		return false
	}
}

func (v *Viewport) pageSize() int {
	return max(1, v.height)
}

func (v *Viewport) halfPageSize() int {
	return max(1, v.height/2)
}

func (v *Viewport) clampScroll() {
	v.scrollY = clamp(v.scrollY, 0, v.MaxScrollY())
}

func normalizedViewportKey(msg tea.KeyPressMsg) (ViewportKey, bool) {
	switch msg.String() {
	case "up":
		return ViewportKeyUp, true
	case "down":
		return ViewportKeyDown, true
	case "pgup":
		return ViewportKeyPageUp, true
	case "pgdown":
		return ViewportKeyPageDown, true
	case "u":
		return ViewportKeyHalfUp, true
	case "d":
		return ViewportKeyHalfDown, true
	default:
		return "", false
	}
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
