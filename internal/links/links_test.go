package links

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"mdician/internal/scanner"
)

func TestExtractFindsMarkdownAndWikiLinksWithDisplayRegions(t *testing.T) {
	source := strings.Join([]string{
		"See [Guide](docs/guide.md), [[API]], and [[notes/todo|Todo List]].",
		"Keep [Web](https://example.com).",
	}, "\n")

	refs := Extract(source)
	if len(refs) != 4 {
		t.Fatalf("Extract() returned %d refs, want 4: %#v", len(refs), refs)
	}

	want := []Reference{
		{Target: "docs/guide.md", Text: "Guide", Line: 0, StartColumn: 4, EndColumn: 9},
		{Target: "API", Text: "API", Wiki: true, Line: 0, StartColumn: 11, EndColumn: 14},
		{Target: "notes/todo", Text: "Todo List", Wiki: true, Line: 0, StartColumn: 20, EndColumn: 29},
		{Target: "https://example.com", Text: "Web", Line: 1, StartColumn: 5, EndColumn: 8},
	}
	if !reflect.DeepEqual(refs, want) {
		t.Fatalf("Extract() = %#v, want %#v", refs, want)
	}
}

func TestExtractDoesNotDependOnRenderedANSIOutput(t *testing.T) {
	source := "\x1b[31m[Red](red.md)\x1b[0m and [[Blue]]"

	refs := Extract(source)
	if len(refs) != 2 {
		t.Fatalf("Extract() returned %d refs, want 2: %#v", len(refs), refs)
	}
	if refs[0].Target != "red.md" || refs[1].Target != "Blue" || !refs[1].Wiki {
		t.Fatalf("Extract() = %#v, want source-level links", refs)
	}
}

func TestExtractMarkdownLinkTitleKeepsOnlyDestination(t *testing.T) {
	source := `[Guide](docs/guide.md "Read this") and [Spec](<docs/spec.markdown> 'Spec title')`

	refs := Extract(source)
	if len(refs) != 2 {
		t.Fatalf("Extract() returned %d refs, want 2: %#v", len(refs), refs)
	}
	if refs[0].Target != "docs/guide.md" {
		t.Fatalf("first target = %q, want docs/guide.md", refs[0].Target)
	}
	if refs[1].Target != "docs/spec.markdown" {
		t.Fatalf("second target = %q, want docs/spec.markdown", refs[1].Target)
	}
}

func TestResolverResolvesRelativeMarkdownInsideWorkspace(t *testing.T) {
	root := t.TempDir()
	result := scanResult(root, "docs/current.md", "docs/guide.md", "docs/note.markdown")
	resolver := NewResolver(result)
	current := result.Documents[0]

	resolution := resolver.Resolve(current, Reference{Target: "./guide.md"})
	if resolution.Kind != ResolutionResolved || resolution.Document.RelPath != "docs/guide.md" {
		t.Fatalf("Resolve(relative) = %#v, want docs/guide.md", resolution)
	}

	resolution = resolver.Resolve(current, Reference{Target: "note.markdown#intro"})
	if resolution.Kind != ResolutionResolved || resolution.Document.RelPath != "docs/note.markdown" {
		t.Fatalf("Resolve(fragment) = %#v, want docs/note.markdown", resolution)
	}

	refs := Extract(`[Guide](guide.md "Guide title")`)
	resolution = resolver.Resolve(current, refs[0])
	if resolution.Kind != ResolutionResolved || resolution.Document.RelPath != "docs/guide.md" {
		t.Fatalf("Resolve(titled link) = %#v, want docs/guide.md", resolution)
	}
}

func TestResolverRejectsBrokenUnsupportedOutsideAndNonMarkdownLinks(t *testing.T) {
	root := t.TempDir()
	result := scanResult(root, "docs/current.md", "docs/guide.md")
	resolver := NewResolver(result)
	current := result.Documents[0]

	tests := []struct {
		name   string
		target string
		want   StatusCode
	}{
		{name: "broken", target: "missing.md", want: StatusBroken},
		{name: "unsupported scheme", target: "https://example.com", want: StatusUnsupported},
		{name: "outside workspace", target: "../../outside.md", want: StatusOutsideWorkspace},
		{name: "non markdown", target: "notes.txt", want: StatusUnsupported},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolution := resolver.Resolve(current, Reference{Target: tt.target})
			if resolution.Kind != ResolutionStatus || resolution.Status.Code != tt.want {
				t.Fatalf("Resolve(%q) = %#v, want status %v", tt.target, resolution, tt.want)
			}
			if resolution.Document.Path != "" {
				t.Fatalf("Resolve(%q) opened %#v, want no document", tt.target, resolution.Document)
			}
		})
	}
}

func TestResolverResolvesWikiLinksAndAmbiguity(t *testing.T) {
	root := t.TempDir()
	result := scanResult(root,
		"docs/current.md",
		"docs/Guide.md",
		"api/Index.md",
		"notes/Index.markdown",
	)
	resolver := NewResolver(result)
	current := result.Documents[0]

	resolution := resolver.Resolve(current, Reference{Target: "Guide", Wiki: true})
	if resolution.Kind != ResolutionResolved || resolution.Document.RelPath != "docs/Guide.md" {
		t.Fatalf("Resolve(wiki Guide) = %#v, want docs/Guide.md", resolution)
	}

	resolution = resolver.Resolve(current, Reference{Target: "Index", Wiki: true})
	if resolution.Kind != ResolutionChoose {
		t.Fatalf("Resolve(ambiguous wiki) kind = %v, want chooser: %#v", resolution.Kind, resolution)
	}
	got := relPaths(resolution.Choices)
	want := []string{"api/Index.md", "notes/Index.markdown"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ambiguous choices = %#v, want %#v", got, want)
	}

	resolution = resolver.Resolve(current, Reference{Target: "Missing", Wiki: true})
	if resolution.Kind != ResolutionStatus || resolution.Status.Code != StatusBroken {
		t.Fatalf("Resolve(missing wiki) = %#v, want broken status", resolution)
	}
}

func TestResolverIgnoresOutOfWorkspaceDocumentsForWikiLinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	result := scanResult(root, "docs/current.md")
	result.Documents = append(result.Documents, scanner.Document{
		Path:    filepath.Join(outside, "Leaked.md"),
		RelPath: "../Leaked.md",
		Parts:   []string{"..", "Leaked.md"},
	})
	resolver := NewResolver(result)

	resolution := resolver.Resolve(result.Documents[0], Reference{Target: "Leaked", Wiki: true})
	if resolution.Kind != ResolutionStatus || resolution.Status.Code != StatusBroken {
		t.Fatalf("Resolve(outside wiki) = %#v, want broken status", resolution)
	}
	if resolution.Document.Path != "" || len(resolution.Choices) != 0 {
		t.Fatalf("Resolve(outside wiki) exposed document/choices: %#v", resolution)
	}
}

func TestChooserSelectionAndCancel(t *testing.T) {
	choices := []scanner.Document{
		document("/workspace", "a.md"),
		document("/workspace", "b.md"),
	}
	chooser := NewChooser(Reference{Target: "Note", Wiki: true}, choices)

	selected, ok := chooser.Choose(1)
	if !ok || selected.RelPath != "b.md" {
		t.Fatalf("Choose(1) = %#v, %v; want b.md", selected, ok)
	}
	if _, ok := chooser.Choose(99); ok {
		t.Fatal("Choose(99) ok = true, want false")
	}

	chooser.Cancel()
	if chooser.Open {
		t.Fatal("Cancel() left chooser open, want closed")
	}
	if len(chooser.Choices) != 2 {
		t.Fatalf("Cancel() changed choices = %#v", chooser.Choices)
	}
}

func scanResult(root string, relPaths ...string) scanner.Result {
	result := scanner.Result{Workspace: filepath.Clean(root)}
	for _, relPath := range relPaths {
		result.Documents = append(result.Documents, document(root, relPath))
	}
	return result
}

func document(root, relPath string) scanner.Document {
	return scanner.Document{
		Path:    filepath.Join(root, filepath.FromSlash(relPath)),
		RelPath: relPath,
		Parts:   strings.Split(relPath, "/"),
	}
}

func relPaths(documents []scanner.Document) []string {
	paths := make([]string, len(documents))
	for i, document := range documents {
		paths[i] = document.RelPath
	}
	return paths
}
