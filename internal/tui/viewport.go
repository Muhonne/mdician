package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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
	sourceLines    []string
	scrollY        int
	linkReferences []links.Reference
	gutterWidth    int
	copiedLine     int
	copiedLineSet  bool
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
		v.updateGutterWidth()
		v.clampScroll()
		return
	}
	v.lines = strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	if len(v.lines) == 0 {
		v.lines = []string{""}
	}
	v.updateGutterWidth()
	v.clampScroll()
}

// SetSourceLines stores source Markdown lines for line-number copying.
func (v *Viewport) SetSourceLines(lines []string) {
	v.sourceLines = append([]string(nil), lines...)
	if len(v.sourceLines) == 0 {
		v.gutterWidth = 0
		return
	}
	v.updateGutterWidth()
	if v.copiedLineSet && v.copiedLine >= len(v.lines) {
		v.ClearCopiedLine()
	}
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

// LineGutterWidth returns the current line-number gutter width.
func (v Viewport) LineGutterWidth() int {
	return v.gutterWidth
}

// SetCopiedLine marks a source line for transient visual feedback.
func (v *Viewport) SetCopiedLine(line int) {
	v.copiedLine = line
	v.copiedLineSet = true
}

// ClearCopiedLine removes the transient copy feedback marker.
func (v *Viewport) ClearCopiedLine() {
	v.copiedLine = 0
	v.copiedLineSet = false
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
	if x < v.gutterWidth {
		return links.Reference{}, false
	}
	x -= v.gutterWidth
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

// HitTestLineNumber maps viewport-relative coordinates to a numbered rendered
// line, using source text when that rendered row still lines up with a source
// line.
func (v Viewport) HitTestLineNumber(x, y int) (int, string, bool) {
	if x < 0 || y < 0 || x >= v.gutterWidth || y >= v.height {
		return 0, "", false
	}
	line := v.scrollY + y
	if line < 0 || line >= len(v.lines) {
		return 0, "", false
	}
	if line < len(v.sourceLines) {
		return line, v.sourceLines[line], true
	}
	return line, renderedLineText(v.lines[line]), true
}

func (v *Viewport) updateGutterWidth() {
	if len(v.sourceLines) == 0 {
		v.gutterWidth = 0
		return
	}
	lineCount := max(len(v.sourceLines), len(v.lines))
	v.gutterWidth = lineNumberDigits(lineCount) + len("  ")
}

func renderedLineText(line string) string {
	return strings.TrimSpace(stripANSIEscapes(line))
}

func stripANSIEscapes(value string) string {
	var builder strings.Builder
	builder.Grow(len(value))
	for i := 0; i < len(value); {
		if value[i] == '\x1b' && i+1 < len(value) && value[i+1] == '[' {
			i += 2
			for i < len(value) {
				final := value[i]
				i++
				if final >= 0x40 && final <= 0x7e {
					break
				}
			}
			continue
		}
		builder.WriteByte(value[i])
		i++
	}
	return builder.String()
}

// View returns the visible rendered content.
func (v Viewport) View() string {
	lines := v.VisibleLines()
	if v.gutterWidth == 0 {
		return strings.Join(lines, "\n")
	}
	for i := range lines {
		lineNumber := v.scrollY + i + 1
		lines[i] = fmt.Sprintf(" %*d %s", v.gutterWidth-len("  "), lineNumber, lines[i])
		if v.copiedLineSet && lineNumber-1 == v.copiedLine {
			lines[i] = copiedLineStyle.Width(v.width).Render(lines[i])
		}
	}
	return strings.Join(lines, "\n")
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

func lineNumberDigits(value int) int {
	if value <= 0 {
		return 1
	}
	digits := 0
	for value > 0 {
		digits++
		value /= 10
	}
	return digits
}

var copiedLineStyle = lipgloss.NewStyle().
	Background(lipgloss.Color("250")).
	Foreground(lipgloss.Color("16"))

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
