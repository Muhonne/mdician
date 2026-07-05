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

	if got := relPathsFromMatches(search.Matches); len(got) == 0 || got[0] != "tasks/0001-terminal-markdown-browser/architecture.md" {
		t.Fatalf("Matches = %#v, want architecture first", got)
	}

	search.Backspace()
	search.Backspace()
	search.Backspace()
	search.Backspace()
	if got := len(search.Matches); got != 7 {
		t.Fatalf("after clearing query matches = %d, want directories and documents", got)
	}
}

func TestFileSearchMatchesDirectories(t *testing.T) {
	search := NewFileSearch(scannerDocumentBuilders{
		"README.md",
		"tasks/0001-terminal-markdown-browser/user-flows.md",
	}.documents())

	search.OpenSearch()
	search.Insert("tasks")

	chosen, ok := search.Choose()
	if !ok || chosen.Kind != TreeDirectory || chosen.RelPath != "tasks" || chosen.DisplayPath() != "tasks/" {
		t.Fatalf("Choose() = %#v, %v, want tasks directory", chosen, ok)
	}
}

func TestFileSearchSupportsFuzzySubsequenceAndSelection(t *testing.T) {
	search := NewFileSearch(scannerDocumentBuilders{
		"README.md",
		"tasks/0001-terminal-markdown-browser/user-flows.md",
	}.documents())

	search.OpenSearch()
	search.Insert("uf")

	if got := relPathsFromMatches(search.Matches); len(got) != 1 || got[0] != "tasks/0001-terminal-markdown-browser/user-flows.md" {
		t.Fatalf("Matches = %#v, want fuzzy user-flows match", got)
	}
	search.Move(10)
	chosen, ok := search.Choose()
	if !ok || chosen.RelPath != "tasks/0001-terminal-markdown-browser/user-flows.md" || chosen.Kind != TreeFile {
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

func relPathsFromMatches(matches []FileSearchMatch) []string {
	paths := make([]string, len(matches))
	for i, match := range matches {
		paths[i] = match.RelPath
	}
	return paths
}
