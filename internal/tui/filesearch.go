package tui

import (
	"sort"
	"strings"

	"mdician/internal/scanner"
)

const fileSearchMatchLimit = 12

// FileSearch stores quick-open state for Markdown documents.
type FileSearch struct {
	Open     bool
	Query    string
	Matches  []scanner.Document
	Selected int

	documents []scanner.Document
}

// NewFileSearch creates a quick-open model over the scanned documents.
func NewFileSearch(documents []scanner.Document) FileSearch {
	search := FileSearch{
		documents: append([]scanner.Document(nil), documents...),
	}
	search.refresh()
	return search
}

// OpenSearch resets and opens the quick-open prompt.
func (s *FileSearch) OpenSearch() {
	s.Open = true
	s.Query = ""
	s.Selected = 0
	s.refresh()
}

// Close hides the quick-open prompt.
func (s *FileSearch) Close() {
	s.Open = false
}

// Insert appends printable text to the query.
func (s *FileSearch) Insert(text string) {
	if text == "" {
		return
	}
	s.Query += text
	s.Selected = 0
	s.refresh()
}

// Backspace deletes the last query rune.
func (s *FileSearch) Backspace() {
	if s.Query == "" {
		return
	}
	runes := []rune(s.Query)
	s.Query = string(runes[:len(runes)-1])
	s.Selected = 0
	s.refresh()
}

// Move changes the selected match.
func (s *FileSearch) Move(delta int) {
	if len(s.Matches) == 0 {
		s.Selected = 0
		return
	}
	s.Selected = clamp(s.Selected+delta, 0, len(s.Matches)-1)
}

// Choose returns the selected match.
func (s FileSearch) Choose() (scanner.Document, bool) {
	if s.Selected < 0 || s.Selected >= len(s.Matches) {
		return scanner.Document{}, false
	}
	return s.Matches[s.Selected], true
}

func (s *FileSearch) refresh() {
	matches := rankFileSearchMatches(s.documents, s.Query)
	if len(matches) > fileSearchMatchLimit {
		matches = matches[:fileSearchMatchLimit]
	}
	s.Matches = matches
	if len(s.Matches) == 0 {
		s.Selected = 0
		return
	}
	s.Selected = clamp(s.Selected, 0, len(s.Matches)-1)
}

type fileSearchCandidate struct {
	document scanner.Document
	score    int
	order    int
}

func rankFileSearchMatches(documents []scanner.Document, query string) []scanner.Document {
	query = strings.ToLower(strings.TrimSpace(query))
	candidates := make([]fileSearchCandidate, 0, len(documents))
	for i, document := range documents {
		score, ok := fileSearchScore(document.RelPath, query)
		if !ok {
			continue
		}
		candidates = append(candidates, fileSearchCandidate{
			document: document,
			score:    score,
			order:    i,
		})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].score != candidates[j].score {
			return candidates[i].score < candidates[j].score
		}
		if candidates[i].document.RelPath != candidates[j].document.RelPath {
			return candidates[i].document.RelPath < candidates[j].document.RelPath
		}
		return candidates[i].order < candidates[j].order
	})

	matches := make([]scanner.Document, len(candidates))
	for i, candidate := range candidates {
		matches[i] = candidate.document
	}
	return matches
}

func fileSearchScore(path, query string) (int, bool) {
	if query == "" {
		return 0, true
	}
	lowerPath := strings.ToLower(path)
	base := lowerPath
	if slash := strings.LastIndex(base, "/"); slash >= 0 {
		base = base[slash+1:]
	}
	if base == query {
		return 1, true
	}
	if strings.HasPrefix(base, query) {
		return 2, true
	}
	if strings.Contains(base, query) {
		return 3, true
	}
	if strings.Contains(lowerPath, query) {
		return 4, true
	}
	if fuzzySubsequence(lowerPath, strings.ReplaceAll(query, " ", "")) {
		return 5, true
	}
	return 0, false
}

func fuzzySubsequence(candidate, query string) bool {
	if query == "" {
		return true
	}
	position := 0
	for _, q := range query {
		found := false
		for position < len(candidate) {
			if rune(candidate[position]) == q {
				found = true
				position++
				break
			}
			position++
		}
		if !found {
			return false
		}
	}
	return true
}
