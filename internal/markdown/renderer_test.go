package markdown

import (
	"errors"
	"strings"
	"testing"

	xansi "github.com/charmbracelet/x/ansi"

	"mdician/internal/layout"
)

func TestRendererUsesGlamourDarkAnsiRendering(t *testing.T) {
	state := layout.NewState(100, 24, 30)
	result := NewRenderer().Render("# Title\n\nThis is **bold** text.", state.MarkdownContentWidth, state.MarkdownLeftPadding)

	if result.Err != nil {
		t.Fatalf("Render() Err = %v, want nil", result.Err)
	}
	if !strings.Contains(xansi.Strip(result.Content), "Title") {
		t.Fatalf("rendered content = %q, want heading text", result.Content)
	}
	if !strings.Contains(result.Content, "\x1b[") {
		t.Fatalf("rendered content = %q, want ANSI styling from Glamour", result.Content)
	}
	if strings.Contains(result.Content, "\x1b[38;2;") || strings.Contains(result.Content, "\x1b[48;2;") {
		t.Fatalf("rendered content uses truecolor escapes, want ANSI-256 compatible output: %q", result.Content)
	}
}

func TestRendererWrapsAtMarkdownContentCap(t *testing.T) {
	state := layout.NewState(220, 24, 30)
	source := strings.Repeat("word ", 80)

	result := NewRenderer().Render(source, state.MarkdownContentWidth, state.MarkdownLeftPadding)
	if result.Err != nil {
		t.Fatalf("Render() Err = %v, want nil", result.Err)
	}
	if result.ContentWidth != layout.MarkdownContentWidthCap {
		t.Fatalf("ContentWidth = %d, want cap %d", result.ContentWidth, layout.MarkdownContentWidthCap)
	}

	for _, line := range strings.Split(result.Content, "\n") {
		width := xansi.StringWidth(line)
		if width > layout.MarkdownContentWidthCap+layout.WideViewportLeftPadding {
			t.Fatalf("line width = %d, want <= content cap plus padding: %q", width, line)
		}
	}
}

func TestRendererUsesAvailableNarrowViewportWidth(t *testing.T) {
	state := layout.NewState(90, 24, 30)
	source := strings.Repeat("narrow ", 40)

	result := NewRenderer().Render(source, state.MarkdownContentWidth, state.MarkdownLeftPadding)
	if result.Err != nil {
		t.Fatalf("Render() Err = %v, want nil", result.Err)
	}
	if result.ContentWidth != state.ViewportWidth {
		t.Fatalf("ContentWidth = %d, want viewport width %d", result.ContentWidth, state.ViewportWidth)
	}
	for _, line := range strings.Split(result.Content, "\n") {
		if width := xansi.StringWidth(line); width > state.ViewportWidth {
			t.Fatalf("line width = %d, want <= viewport width %d: %q", width, state.ViewportWidth, line)
		}
	}
}

func TestRendererAppliesWideViewportLeftPadding(t *testing.T) {
	state := layout.NewState(220, 24, 30)

	result := NewRenderer().Render("Plain text.", state.MarkdownContentWidth, state.MarkdownLeftPadding)
	if result.Err != nil {
		t.Fatalf("Render() Err = %v, want nil", result.Err)
	}
	if result.LeftPadding != layout.WideViewportLeftPadding {
		t.Fatalf("LeftPadding = %d, want %d", result.LeftPadding, layout.WideViewportLeftPadding)
	}

	prefix := strings.Repeat(" ", layout.WideViewportLeftPadding)
	for _, line := range strings.Split(result.Content, "\n") {
		if strings.TrimSpace(xansi.Strip(line)) == "" {
			continue
		}
		if !strings.HasPrefix(line, prefix) {
			t.Fatalf("line = %q, want %d columns of left padding", line, layout.WideViewportLeftPadding)
		}
	}
}

func TestRendererUpdatesWhenViewportWidthChanges(t *testing.T) {
	source := strings.Repeat("resize ", 60)
	narrow := layout.NewState(90, 24, 30)
	wide := layout.NewState(220, 24, 30)
	renderer := NewRenderer()

	narrowResult := renderer.Render(source, narrow.MarkdownContentWidth, narrow.MarkdownLeftPadding)
	wideResult := renderer.Render(source, wide.MarkdownContentWidth, wide.MarkdownLeftPadding)

	if narrowResult.Err != nil || wideResult.Err != nil {
		t.Fatalf("Render() errors = %v, %v; want nil", narrowResult.Err, wideResult.Err)
	}
	if narrowResult.ContentWidth == wideResult.ContentWidth {
		t.Fatalf("content widths both %d, want reflow for changed viewport width", narrowResult.ContentWidth)
	}
	if narrowResult.LeftPadding != 0 || wideResult.LeftPadding != layout.WideViewportLeftPadding {
		t.Fatalf("padding narrow/wide = %d/%d, want 0/%d",
			narrowResult.LeftPadding, wideResult.LeftPadding, layout.WideViewportLeftPadding)
	}
}

func TestRendererDoesNotSyntaxHighlightFencedMarkdownTokens(t *testing.T) {
	source := "```markdown\nRead /CLAUDE.md §2 and §4.\n- Target domain: «e-commerce»\n- §8 Policies (event → command reactions)\n```"

	result := NewRenderer().Render(source, 80, 0)

	if result.Err != nil {
		t.Fatalf("Render() Err = %v, want nil", result.Err)
	}
	if strings.Contains(result.Content, "\x1b[48;") {
		t.Fatalf("rendered fenced Markdown contains token background highlighting: %q", result.Content)
	}
	allowedColors := map[string]struct{}{
		"38;5;244": {},
		"38;5;252": {},
	}
	for color := range ansiForegroundSequences(result.Content) {
		if _, ok := allowedColors[color]; !ok {
			t.Fatalf("rendered fenced Markdown contains syntax-token foreground color %q: %q", color, result.Content)
		}
	}
	stripped := xansi.Strip(result.Content)
	for _, want := range []string{"§2", "«e-commerce»", "event → command"} {
		if !strings.Contains(stripped, want) {
			t.Fatalf("rendered fenced Markdown = %q, want %q", stripped, want)
		}
	}
}

func ansiForegroundSequences(value string) map[string]struct{} {
	sequences := make(map[string]struct{})
	for _, part := range strings.Split(value, "\x1b[")[1:] {
		end := strings.IndexByte(part, 'm')
		if end < 0 {
			continue
		}
		sequence := part[:end]
		if strings.Contains(sequence, "38;5;") {
			sequences[sequence] = struct{}{}
		}
	}
	return sequences
}

func TestRendererHandlesEmptyMarkdown(t *testing.T) {
	result := NewRenderer().Render("", 80, 0)

	if result.Err != nil {
		t.Fatalf("Render(empty) Err = %v, want nil", result.Err)
	}
	if result.Content != "" {
		t.Fatalf("Render(empty) Content = %q, want empty string", result.Content)
	}
}

func TestRendererReturnsRecoverableFailureResult(t *testing.T) {
	renderErr := errors.New("boom")
	renderer := Renderer{render: func(string, int) (string, error) {
		return "", renderErr
	}}

	result := renderer.Render("content", 80, 2)

	if !errors.Is(result.Err, renderErr) {
		t.Fatalf("Render() Err = %v, want %v", result.Err, renderErr)
	}
	if !strings.Contains(result.Content, "Markdown render failed") {
		t.Fatalf("failure Content = %q, want recoverable error content", result.Content)
	}
	if !strings.HasPrefix(result.Content, "  ") {
		t.Fatalf("failure Content = %q, want requested left padding", result.Content)
	}
}
