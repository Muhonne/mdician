// Package markdown will render Markdown with Glamour and parse source
// Markdown separately for link extraction.
package markdown

import (
	"github.com/charmbracelet/glamour"
	"github.com/yuin/goldmark"
)

// Baseline records the rendering and parsing engines selected for mdician.
type Baseline struct {
	Renderer *glamour.TermRenderer
	Parser   goldmark.Markdown
}

// NewBaseline creates empty renderer/parser handles for dependency validation.
func NewBaseline() Baseline {
	return Baseline{
		Parser: goldmark.New(),
	}
}
