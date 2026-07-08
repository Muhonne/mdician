// Package markdown renders Markdown with Glamour and parses source Markdown
// separately for link extraction.
package markdown

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/muesli/termenv"
	"github.com/yuin/goldmark"
)

const baselineRenderWidth = 80

// Baseline records the rendering and parsing engines selected for mdician.
type Baseline struct {
	Renderer *glamour.TermRenderer
	Parser   goldmark.Markdown
	Err      error
}

// NewBaseline creates renderer/parser handles for dependency validation.
func NewBaseline() Baseline {
	renderer, err := newTermRenderer(baselineRenderWidth)
	return Baseline{
		Renderer: renderer,
		Parser:   goldmark.New(),
		Err:      err,
	}
}

type renderFunc func(source string, width int) (string, error)

// Renderer converts Markdown source into terminal-rendered ANSI content.
type Renderer struct {
	render renderFunc
}

// RenderResult is a recoverable render outcome suitable for a viewport or
// status message.
type RenderResult struct {
	Content      string
	ContentWidth int
	LeftPadding  int
	Err          error
}

// NewRenderer creates the production Glamour-backed renderer.
func NewRenderer() Renderer {
	return Renderer{}
}

// Render converts source Markdown to ANSI terminal content using the supplied
// layout dimensions. The caller owns width and padding calculation.
func (r Renderer) Render(source string, contentWidth, leftPadding int) RenderResult {
	if contentWidth <= 0 {
		return RenderResult{
			ContentWidth: max(0, contentWidth),
			LeftPadding:  max(0, leftPadding),
		}
	}

	rendered, err := r.renderMarkdown(source, contentWidth)
	result := RenderResult{
		ContentWidth: contentWidth,
		LeftPadding:  max(0, leftPadding),
		Err:          err,
	}
	if err != nil {
		rendered = fmt.Sprintf("Markdown render failed: %v", err)
	}
	result.Content = addLeftPadding(rendered, result.LeftPadding)
	return result
}

func (r Renderer) renderMarkdown(source string, width int) (string, error) {
	if strings.TrimSpace(source) == "" {
		return "", nil
	}
	if r.render != nil {
		return r.render(source, width)
	}

	renderer, err := newTermRenderer(width)
	if err != nil {
		return "", err
	}
	return renderer.Render(source)
}

func newTermRenderer(width int) (*glamour.TermRenderer, error) {
	return glamour.NewTermRenderer(
		glamour.WithStyles(markdownStyleConfig()),
		glamour.WithWordWrap(width),
		glamour.WithColorProfile(termenv.ANSI256),
	)
}

func markdownStyleConfig() ansi.StyleConfig {
	style := styles.DarkStyleConfig
	style.CodeBlock.Chroma = nil
	style.CodeBlock.Theme = ""
	return style
}

func addLeftPadding(content string, leftPadding int) string {
	if leftPadding <= 0 || content == "" {
		return content
	}

	prefix := strings.Repeat(" ", leftPadding)
	lines := strings.Split(content, "\n")
	for i := range lines {
		if lines[i] != "" {
			lines[i] = prefix + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}
