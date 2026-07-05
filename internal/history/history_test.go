package history

import "testing"

func TestStackRecordsDocumentTransitionsAndBack(t *testing.T) {
	stack := Stack{}

	if !stack.Record("/workspace/a.md", "/workspace/b.md") {
		t.Fatal("Record(a -> b) = false, want true")
	}
	if !stack.Record("/workspace/b.md", "/workspace/c.md") {
		t.Fatal("Record(b -> c) = false, want true")
	}
	if stack.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", stack.Len())
	}

	entry, ok := stack.Back()
	if !ok || entry.Path != "/workspace/b.md" {
		t.Fatalf("Back() = %#v, %v; want b.md", entry, ok)
	}
	entry, ok = stack.Back()
	if !ok || entry.Path != "/workspace/a.md" {
		t.Fatalf("second Back() = %#v, %v; want a.md", entry, ok)
	}
	if _, ok := stack.Back(); ok {
		t.Fatal("Back() on empty ok = true, want false")
	}
}

func TestStackBackspaceKeyUsesHistoryWhenAvailable(t *testing.T) {
	stack := Stack{}

	if _, ok := stack.HandleKey(KeyBackspace); ok {
		t.Fatal("HandleKey(backspace) on empty ok = true, want false")
	}

	stack.Record("/workspace/a.md", "/workspace/b.md")
	entry, ok := stack.HandleKey(KeyBackspace)
	if !ok || entry.Path != "/workspace/a.md" {
		t.Fatalf("HandleKey(backspace) = %#v, %v; want a.md", entry, ok)
	}
}

func TestStackIgnoresNonHistoryKeys(t *testing.T) {
	stack := Stack{}
	stack.Record("/workspace/a.md", "/workspace/b.md")

	if _, ok := stack.HandleKey(Key("enter")); ok {
		t.Fatal("HandleKey(enter) ok = true, want false")
	}
	if stack.Len() != 1 {
		t.Fatalf("Len() = %d, want history unchanged", stack.Len())
	}
}

func TestStackSkipsNoopAndDuplicateTransitionLoops(t *testing.T) {
	stack := Stack{}

	if stack.Record("", "/workspace/a.md") {
		t.Fatal("Record(empty current) = true, want false")
	}
	if stack.Record("/workspace/a.md", "/workspace/a.md") {
		t.Fatal("Record(a -> a) = true, want false")
	}
	if !stack.Record("/workspace/a.md", "/workspace/b.md") {
		t.Fatal("Record(a -> b) = false, want true")
	}
	if stack.Record("/workspace/a.md", "/workspace/b.md") {
		t.Fatal("duplicate Record(a -> b) = true, want false")
	}
	if stack.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", stack.Len())
	}
}
