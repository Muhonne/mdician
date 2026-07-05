// Package links extracts and resolves Markdown and wiki document links.
package links

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"mdician/internal/scanner"
	"mdician/internal/status"
)

// Reference is a source-level document link discovered in Markdown content.
type Reference struct {
	Target      string
	Text        string
	Wiki        bool
	Line        int
	StartColumn int
	EndColumn   int
}

// StatusCode identifies non-fatal link resolution failures.
type StatusCode string

const (
	StatusBroken           StatusCode = "broken"
	StatusUnsupported      StatusCode = "unsupported"
	StatusOutsideWorkspace StatusCode = "outside-workspace"
)

// ResolutionKind identifies the result of resolving a link reference.
type ResolutionKind int

const (
	ResolutionResolved ResolutionKind = iota
	ResolutionChoose
	ResolutionStatus
)

// Resolution is the non-fatal outcome of resolving a document link.
type Resolution struct {
	Kind     ResolutionKind
	Document scanner.Document
	Choices  []scanner.Document
	Status   Status
}

// Status is transient feedback ready for the TUI status area.
type Status struct {
	Code    StatusCode
	Message status.Message
}

// Resolver resolves extracted references against a scanned workspace.
type Resolver struct {
	workspace string
	byPath    map[string]scanner.Document
	documents []scanner.Document
}

// Chooser stores state for an ambiguous wiki-link destination.
type Chooser struct {
	Reference Reference
	Choices   []scanner.Document
	Open      bool
}

// Extract finds Markdown inline links and Obsidian-style wiki-links in source.
func Extract(source string) []Reference {
	lines := strings.Split(source, "\n")
	refs := make([]Reference, 0)
	for lineNumber, line := range lines {
		refs = append(refs, extractLine(lineNumber, line)...)
	}
	return refs
}

// NewResolver indexes scanned Markdown documents for link resolution.
func NewResolver(result scanner.Result) Resolver {
	resolver := Resolver{
		workspace: filepath.Clean(result.Workspace),
		byPath:    make(map[string]scanner.Document),
	}
	for _, document := range result.Documents {
		path := filepath.Clean(document.Path)
		if !insideWorkspace(resolver.workspace, path) {
			continue
		}
		resolver.byPath[path] = document
		resolver.documents = append(resolver.documents, document)
	}
	sort.Slice(resolver.documents, func(i, j int) bool {
		return resolver.documents[i].RelPath < resolver.documents[j].RelPath
	})
	return resolver
}

// Resolve maps a link reference to a document, chooser, or status message.
func (r Resolver) Resolve(current scanner.Document, ref Reference) Resolution {
	if ref.Wiki {
		return r.resolveWiki(ref)
	}
	return r.resolveRelative(current, ref)
}

// NewChooser creates an open chooser for an ambiguous wiki-link.
func NewChooser(reference Reference, choices []scanner.Document) Chooser {
	return Chooser{
		Reference: reference,
		Choices:   append([]scanner.Document(nil), choices...),
		Open:      true,
	}
}

// Choose returns the selected destination when index is valid.
func (c Chooser) Choose(index int) (scanner.Document, bool) {
	if index < 0 || index >= len(c.Choices) {
		return scanner.Document{}, false
	}
	return c.Choices[index], true
}

// Cancel dismisses the chooser without selecting a document.
func (c *Chooser) Cancel() {
	c.Open = false
}

func extractLine(lineNumber int, line string) []Reference {
	refs := make([]Reference, 0)
	displayColumn := 0
	for i := 0; i < len(line); {
		if strings.HasPrefix(line[i:], "[[") {
			if ref, next, ok := parseWiki(lineNumber, line, i, displayColumn); ok {
				refs = append(refs, ref)
				displayColumn += displayWidth(ref.Text)
				i = next
				continue
			}
		}
		if line[i] == '[' && (i == 0 || line[i-1] != '!') {
			if ref, next, ok := parseMarkdownLink(lineNumber, line, i, displayColumn); ok {
				refs = append(refs, ref)
				displayColumn += displayWidth(ref.Text)
				i = next
				continue
			}
		}

		_, width := utf8.DecodeRuneInString(line[i:])
		if width <= 0 {
			width = 1
		}
		displayColumn++
		i += width
	}
	return refs
}

func parseWiki(lineNumber int, line string, start, displayColumn int) (Reference, int, bool) {
	end := strings.Index(line[start+2:], "]]")
	if end < 0 {
		return Reference{}, start, false
	}
	end += start + 2
	body := strings.TrimSpace(line[start+2 : end])
	if body == "" {
		return Reference{}, start, false
	}
	target := body
	text := body
	if before, after, ok := strings.Cut(body, "|"); ok {
		target = strings.TrimSpace(before)
		text = strings.TrimSpace(after)
	}
	if text == "" {
		text = target
	}
	return Reference{
		Target:      target,
		Text:        text,
		Wiki:        true,
		Line:        lineNumber,
		StartColumn: displayColumn,
		EndColumn:   displayColumn + displayWidth(text),
	}, end + 2, true
}

func parseMarkdownLink(lineNumber int, line string, start, displayColumn int) (Reference, int, bool) {
	labelEnd := strings.Index(line[start+1:], "]")
	if labelEnd < 0 {
		return Reference{}, start, false
	}
	labelEnd += start + 1
	if labelEnd+1 >= len(line) || line[labelEnd+1] != '(' {
		return Reference{}, start, false
	}
	targetEnd := strings.Index(line[labelEnd+2:], ")")
	if targetEnd < 0 {
		return Reference{}, start, false
	}
	targetEnd += labelEnd + 2
	label := line[start+1 : labelEnd]
	target := markdownDestination(line[labelEnd+2 : targetEnd])
	if label == "" || target == "" {
		return Reference{}, start, false
	}
	return Reference{
		Target:      target,
		Text:        label,
		Line:        lineNumber,
		StartColumn: displayColumn,
		EndColumn:   displayColumn + displayWidth(label),
	}, targetEnd + 1, true
}

func (r Resolver) resolveRelative(current scanner.Document, ref Reference) Resolution {
	target := strings.TrimSpace(ref.Target)
	if target == "" || strings.HasPrefix(target, "#") || unsupportedTarget(target) {
		return statusResolution(StatusUnsupported, "Unsupported link: %s", ref.Target)
	}

	pathOnly := stripFragment(target)
	if !markdownPath(pathOnly) {
		return statusResolution(StatusUnsupported, "Unsupported link: %s", ref.Target)
	}

	candidate := pathOnly
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(filepath.Dir(current.Path), filepath.FromSlash(candidate))
	}
	candidate = filepath.Clean(candidate)

	if !insideWorkspace(r.workspace, candidate) {
		return statusResolution(StatusOutsideWorkspace, "Link points outside workspace: %s", ref.Target)
	}
	document, ok := r.byPath[candidate]
	if !ok {
		return statusResolution(StatusBroken, "Broken link: %s", ref.Target)
	}
	return Resolution{Kind: ResolutionResolved, Document: document}
}

func (r Resolver) resolveWiki(ref Reference) Resolution {
	target := stripWikiDecorators(strings.TrimSpace(ref.Target))
	if target == "" {
		return statusResolution(StatusUnsupported, "Unsupported wiki-link: %s", ref.Target)
	}

	matches := make([]scanner.Document, 0)
	for _, document := range r.documents {
		if wikiMatches(target, document.RelPath) {
			matches = append(matches, document)
		}
	}

	switch len(matches) {
	case 0:
		return statusResolution(StatusBroken, "Broken wiki-link: %s", ref.Target)
	case 1:
		return Resolution{Kind: ResolutionResolved, Document: matches[0]}
	default:
		return Resolution{Kind: ResolutionChoose, Choices: matches}
	}
}

func statusResolution(code StatusCode, format string, args ...any) Resolution {
	return Resolution{
		Kind: ResolutionStatus,
		Status: Status{
			Code:    code,
			Message: status.Message{Text: fmt.Sprintf(format, args...)},
		},
	}
}

func unsupportedTarget(target string) bool {
	parsed, err := url.Parse(target)
	if err != nil {
		return true
	}
	return parsed.Scheme != "" || strings.HasPrefix(target, "//")
}

func markdownDestination(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "<") {
		if end := strings.Index(raw, ">"); end > 1 {
			return strings.TrimSpace(raw[1:end])
		}
	}
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func stripFragment(target string) string {
	if before, _, ok := strings.Cut(target, "#"); ok {
		return before
	}
	return target
}

func stripWikiDecorators(target string) string {
	target = stripFragment(target)
	if before, _, ok := strings.Cut(target, "^"); ok {
		target = before
	}
	return strings.TrimSpace(target)
}

func markdownPath(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".md" || ext == ".markdown"
}

func insideWorkspace(workspace, path string) bool {
	if workspace == "" {
		return false
	}
	rel, err := filepath.Rel(workspace, path)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".." && !filepath.IsAbs(rel))
}

func wikiMatches(target, relPath string) bool {
	normalizedTarget := strings.Trim(filepath.ToSlash(filepath.Clean(target)), "/")
	normalizedRel := strings.Trim(filepath.ToSlash(filepath.Clean(relPath)), "/")
	relWithoutExt := strings.TrimSuffix(normalizedRel, filepath.Ext(normalizedRel))
	base := filepath.Base(normalizedRel)
	baseWithoutExt := strings.TrimSuffix(base, filepath.Ext(base))

	if strings.Contains(normalizedTarget, "/") {
		return strings.EqualFold(normalizedTarget, normalizedRel) ||
			strings.EqualFold(normalizedTarget, relWithoutExt)
	}
	return strings.EqualFold(normalizedTarget, base) ||
		strings.EqualFold(normalizedTarget, baseWithoutExt)
}

func displayWidth(text string) int {
	return utf8.RuneCountInString(text)
}
