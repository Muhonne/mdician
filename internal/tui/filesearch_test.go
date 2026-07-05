package tui

import (
	"testing"

	"mdician/internal/scanner"
)

func TestFileSearchRanksAndFiltersDocuments(t *testing.T) {
	search := NewFileSearch(scannerDocumentBuilders{
		"README.md",
		"tasks/0001-terminal-markdown-browser/architecture.md",
		"tasks/0001-terminal-markdown-browser/user-flows.md",
		"notes/random.md",
	}.documents())

	search.OpenSearch()
	search.Insert("arch")

	if got := relPathsFromDocuments(search.Matches); len(got) == 0 || got[0] != "tasks/0001-terminal-markdown-browser/architecture.md" {
		t.Fatalf("Matches = %#v, want architecture first", got)
	}

	search.Backspace()
	search.Backspace()
	search.Backspace()
	search.Backspace()
	if got := len(search.Matches); got != 4 {
		t.Fatalf("after clearing query matches = %d, want all documents", got)
	}
}

func TestFileSearchSupportsFuzzySubsequenceAndSelection(t *testing.T) {
	search := NewFileSearch(scannerDocumentBuilders{
		"README.md",
		"tasks/0001-terminal-markdown-browser/user-flows.md",
	}.documents())

	search.OpenSearch()
	search.Insert("uf")

	if got := relPathsFromDocuments(search.Matches); len(got) != 1 || got[0] != "tasks/0001-terminal-markdown-browser/user-flows.md" {
		t.Fatalf("Matches = %#v, want fuzzy user-flows match", got)
	}
	search.Move(10)
	chosen, ok := search.Choose()
	if !ok || chosen.RelPath != "tasks/0001-terminal-markdown-browser/user-flows.md" {
		t.Fatalf("Choose() = %#v, %v, want user-flows", chosen, ok)
	}
}

type scannerDocumentBuilder string

type scannerDocumentBuilders []scannerDocumentBuilder

func (builders scannerDocumentBuilders) documents() []scanner.Document {
	documents := make([]scanner.Document, len(builders))
	for i, builder := range builders {
		relPath := string(builder)
		documents[i] = scanner.Document{
			Path:    "/workspace/" + relPath,
			RelPath: relPath,
			Parts:   stringsSplit(relPath),
		}
	}
	return documents
}

func relPathsFromDocuments(documents []scanner.Document) []string {
	paths := make([]string, len(documents))
	for i, document := range documents {
		paths[i] = document.RelPath
	}
	return paths
}
