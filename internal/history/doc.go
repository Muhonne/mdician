// Package history will track document navigation history.
package history

// Entry identifies a previously visited document.
type Entry struct {
	Path string
}

// Key is a normalized history command.
type Key string

const (
	// KeyBackspace returns to the most recent history entry.
	KeyBackspace Key = "backspace"
)

// Stack tracks prior document locations for Backspace navigation.
type Stack struct {
	entries []Entry
}

// Record stores current as the previous document before moving to next.
func (s *Stack) Record(current, next string) bool {
	if current == "" || current == next {
		return false
	}
	if len(s.entries) > 0 && s.entries[len(s.entries)-1].Path == current {
		return false
	}
	s.entries = append(s.entries, Entry{Path: current})
	return true
}

// Back returns and removes the most recent history entry.
func (s *Stack) Back() (Entry, bool) {
	if len(s.entries) == 0 {
		return Entry{}, false
	}
	last := len(s.entries) - 1
	entry := s.entries[last]
	s.entries = s.entries[:last]
	return entry, true
}

// HandleKey applies a normalized history key.
func (s *Stack) HandleKey(key Key) (Entry, bool) {
	if key != KeyBackspace {
		return Entry{}, false
	}
	return s.Back()
}

// Len returns the number of entries currently available for back navigation.
func (s Stack) Len() int {
	return len(s.entries)
}
