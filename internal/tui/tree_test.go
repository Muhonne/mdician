package tui

import (
	"reflect"
	"strings"
	"testing"

	"mdician/internal/layout"
	"mdician/internal/scanner"
)

func TestNewTreeBuildsMarkdownHierarchy(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		document("README.md"),
		document("docs/guide.markdown"),
		document("docs/api/index.md"),
		document("docs/api/source.go"),
	}})

	rows := tree.VisibleRows()
	want := []rowExpectation{
		{relPath: "docs", name: "docs", kind: TreeDirectory, depth: 0, expanded: false},
		{relPath: "README.md", name: "README.md", kind: TreeFile, depth: 0},
	}
	assertRows(t, rows, want)

	if tree.SelectedIndex() != 0 {
		t.Fatalf("SelectedIndex() = %d, want 0", tree.SelectedIndex())
	}
	selected, ok := tree.SelectedRow()
	if !ok {
		t.Fatal("SelectedRow() ok = false, want true")
	}
	if !selected.Selected || selected.RelPath != "docs" {
		t.Fatalf("SelectedRow() = %#v, want selected docs row", selected)
	}
}

func TestNewTreeStartsWithAllDirectoriesCollapsed(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		document("docs/api/index.md"),
		document("docs/guide.md"),
		document("README.md"),
	}})

	rows := tree.VisibleRows()
	want := []rowExpectation{
		{relPath: "docs", name: "docs", kind: TreeDirectory, depth: 0, expanded: false},
		{relPath: "README.md", name: "README.md", kind: TreeFile, depth: 0},
	}
	assertRows(t, rows, want)

	tree.HandleKey(TreeKeyRight)
	rows = tree.VisibleRows()
	if len(rows) != 4 {
		t.Fatalf("len(VisibleRows()) after expand = %d, want docs, api, guide, README", len(rows))
	}
	if rows[0].RelPath != "docs" || !rows[0].Expanded {
		t.Fatalf("first row after expand = %#v, want expanded docs", rows[0])
	}
	if rows[1].RelPath != "docs/api" || rows[1].Expanded {
		t.Fatalf("first child after expand = %#v, want collapsed docs/api", rows[1])
	}
}

func TestTreeExpandAndSelectDirectory(t *testing.T) {
	documents := []scanner.Document{document("README.md")}
	for i := 0; i < 9; i++ {
		documents = append(documents, document("docs/api/"+string(rune('a'+i))+".md"))
	}
	tree := NewTree(scanner.Result{Documents: documents})

	if !tree.ExpandAndSelectDirectory("docs/api", 4) {
		t.Fatal("ExpandAndSelectDirectory() = false, want true")
	}
	row, ok := tree.SelectedRow()
	if !ok || row.RelPath != "docs/api" || !row.Expanded {
		t.Fatalf("SelectedRow() = %#v, %v, want expanded docs/api", row, ok)
	}
	assertRelPaths(t, tree.VisibleRows()[:3], []string{
		"docs",
		"docs/api",
		"docs/api/a.md",
	})
	if tree.ExpandAndSelectDirectory("missing", 4) {
		t.Fatal("ExpandAndSelectDirectory(missing) = true, want false")
	}
}

func TestNewTreePreservingStateKeepsSelectionAndExpansion(t *testing.T) {
	previous := NewTree(scanner.Result{Documents: []scanner.Document{
		document("docs/guide.md"),
		document("README.md"),
	}})
	previous.HandleKey(TreeKeyRight)
	previous.HandleKey(TreeKeyDown)
	assertSelectedRelPath(t, previous, "docs/guide.md")

	refreshed := NewTreePreservingState(scanner.Result{Documents: []scanner.Document{
		document("docs/api.md"),
		document("docs/guide.md"),
		document("README.md"),
	}}, previous, 4)

	assertSelectedRelPath(t, refreshed, "docs/guide.md")
	assertRelPaths(t, refreshed.VisibleRows(), []string{
		"docs",
		"docs/api.md",
		"docs/guide.md",
		"README.md",
	})
}

func TestTreeEmptyStateIsStable(t *testing.T) {
	tree := NewTree(scanner.Result{})

	if rows := tree.VisibleRows(); len(rows) != 0 {
		t.Fatalf("VisibleRows() = %#v, want empty", rows)
	}
	if tree.SelectedIndex() != -1 {
		t.Fatalf("SelectedIndex() = %d, want -1", tree.SelectedIndex())
	}
	if _, ok := tree.SelectedRow(); ok {
		t.Fatal("SelectedRow() ok = true, want false")
	}
	if event := tree.HandleKey(TreeKeyEnter); event.HasDocument || event.HasRow {
		t.Fatalf("HandleKey(enter) = %#v, want no activation", event)
	}

	event := tree.SelectMouse(0, 0, layout.Area{Width: 20, Height: 10})
	if !event.FocusSidebar {
		t.Fatal("SelectMouse() FocusSidebar = false, want true for sidebar click")
	}
	if event.HasRow || event.HasDocument {
		t.Fatalf("SelectMouse() = %#v, want focus only", event)
	}
}

func TestTreeKeyboardNavigationIsBounded(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		document("a.md"),
		document("b.md"),
		document("c.md"),
	}})

	tree.HandleKey(TreeKeyUp)
	if tree.SelectedIndex() != 0 {
		t.Fatalf("after Up at top, selected = %d, want 0", tree.SelectedIndex())
	}
	tree.HandleKey(TreeKeyDown)
	if tree.SelectedIndex() != 1 {
		t.Fatalf("after Down, selected = %d, want 1", tree.SelectedIndex())
	}
	tree.HandleKey(TreeKeyJ)
	if tree.SelectedIndex() != 2 {
		t.Fatalf("after j, selected = %d, want 2", tree.SelectedIndex())
	}
	tree.HandleKey(TreeKeyDown)
	if tree.SelectedIndex() != 2 {
		t.Fatalf("after Down at bottom, selected = %d, want 2", tree.SelectedIndex())
	}
	tree.HandleKey(TreeKeyK)
	if tree.SelectedIndex() != 1 {
		t.Fatalf("after k, selected = %d, want 1", tree.SelectedIndex())
	}
	tree.HandleKey(TreeKeyUp)
	if tree.SelectedIndex() != 0 {
		t.Fatalf("after Up, selected = %d, want 0", tree.SelectedIndex())
	}
}

func TestTreeExpandCollapseKeys(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		document("docs/api/v1/index.md"),
		document("docs/api/reference.md"),
		document("docs/guide.md"),
		document("README.md"),
	}})

	tree.HandleKey(TreeKeyLeft)
	assertRelPaths(t, tree.VisibleRows(), []string{"docs", "README.md"})

	tree.HandleKey(TreeKeyLeft)
	assertRelPaths(t, tree.VisibleRows(), []string{"docs", "README.md"})

	tree.HandleKey(TreeKeyRight)
	assertRelPaths(t, tree.VisibleRows(), []string{
		"docs",
		"docs/api",
		"docs/guide.md",
		"README.md",
	})
	assertSelectedRelPath(t, tree, "docs")

	tree.HandleKey(TreeKeyRight)
	assertSelectedRelPath(t, tree, "docs/api")

	tree.HandleKey(TreeKeyRight)
	assertRelPaths(t, tree.VisibleRows(), []string{
		"docs",
		"docs/api",
		"docs/api/v1",
		"docs/api/reference.md",
		"docs/guide.md",
		"README.md",
	})
	assertSelectedRelPath(t, tree, "docs/api")

	tree.HandleKey(TreeKeyLeft)
	assertRelPaths(t, tree.VisibleRows(), []string{
		"docs",
		"docs/api",
		"docs/guide.md",
		"README.md",
	})
	assertSelectedRelPath(t, tree, "docs/api")

	tree.HandleKey(TreeKeyLeft)
	assertSelectedRelPath(t, tree, "docs")

	tree.HandleKey(TreeKeyLeft)
	assertRelPaths(t, tree.VisibleRows(), []string{"docs", "README.md"})
	assertSelectedRelPath(t, tree, "docs")
}

func TestTreeLeftSelectsParentFromFileAndWalksUpTree(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		document("docs/api/v1/index.md"),
		document("docs/api/reference.md"),
		document("README.md"),
	}})
	tree.HandleKey(TreeKeyRight)
	tree.HandleKey(TreeKeyRight)
	tree.HandleKey(TreeKeyRight)
	tree.HandleKey(TreeKeyRight)
	assertSelectedRelPath(t, tree, "docs/api/v1")
	tree.HandleKey(TreeKeyRight)
	assertRelPaths(t, tree.VisibleRows(), []string{
		"docs",
		"docs/api",
		"docs/api/v1",
		"docs/api/v1/index.md",
		"docs/api/reference.md",
		"README.md",
	})

	tree.HandleKey(TreeKeyDown)
	assertSelectedRelPath(t, tree, "docs/api/v1/index.md")

	tree.HandleKey(TreeKeyLeft)
	assertSelectedRelPath(t, tree, "docs/api/v1")

	tree.HandleKey(TreeKeyLeft)
	assertRelPaths(t, tree.VisibleRows(), []string{
		"docs",
		"docs/api",
		"docs/api/v1",
		"docs/api/reference.md",
		"README.md",
	})
	assertSelectedRelPath(t, tree, "docs/api/v1")

	tree.HandleKey(TreeKeyLeft)
	assertSelectedRelPath(t, tree, "docs/api")

	tree.HandleKey(TreeKeyLeft)
	assertRelPaths(t, tree.VisibleRows(), []string{
		"docs",
		"docs/api",
		"README.md",
	})
	assertSelectedRelPath(t, tree, "docs/api")
}

func TestTreeEnterTogglesDirectoriesAndReportsFiles(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		document("docs/guide.md"),
		document("README.md"),
	}})

	event := tree.HandleKey(TreeKeyEnter)
	if !event.HasRow || !event.DirectoryToggled {
		t.Fatalf("directory Enter event = %#v, want toggled row", event)
	}
	assertRelPaths(t, tree.VisibleRows(), []string{"docs", "docs/guide.md", "README.md"})

	tree.HandleKey(TreeKeyDown)
	tree.HandleKey(TreeKeyDown)
	event = tree.HandleKey(TreeKeyEnter)
	if !event.HasDocument || event.Document.RelPath != "README.md" {
		t.Fatalf("file Enter event = %#v, want README.md document", event)
	}
	selected, ok := tree.SelectedDocument()
	if !ok || selected.RelPath != event.Document.RelPath {
		t.Fatalf("SelectedDocument() = %#v, %v; want same as event %#v", selected, ok, event.Document)
	}
}

func TestTreeOpenSelectedDirectoryExpandsWithoutCollapsing(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		document("docs/guide.md"),
		document("README.md"),
	}})

	event := tree.OpenSelectedDirectory()
	if !event.HasRow || !event.DirectoryToggled || !event.Row.Expanded {
		t.Fatalf("OpenSelectedDirectory() = %#v, want expanded directory event", event)
	}
	assertRelPaths(t, tree.VisibleRows(), []string{"docs", "docs/guide.md", "README.md"})

	event = tree.OpenSelectedDirectory()
	if event.DirectoryToggled || !event.Row.Expanded {
		t.Fatalf("OpenSelectedDirectory() second call = %#v, want already-open directory unchanged", event)
	}
	assertRelPaths(t, tree.VisibleRows(), []string{"docs", "docs/guide.md", "README.md"})
}

func TestTreeMouseHitTestingAndSelection(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		document("docs/guide.md"),
		document("README.md"),
	}})
	tree.HandleKey(TreeKeyRight)
	area := layout.Area{X: 10, Y: 5, Width: 30, Height: 10}

	hit, ok := tree.HitTest(12, 6, area)
	if !ok {
		t.Fatal("HitTest() ok = false, want true")
	}
	if hit.Index != 1 || hit.Row.RelPath != "docs/guide.md" {
		t.Fatalf("HitTest() = %#v, want docs/guide.md at index 1", hit)
	}
	if _, ok := tree.HitTest(9, 6, area); ok {
		t.Fatal("HitTest() outside x ok = true, want false")
	}
	if _, ok := tree.HitTest(12, 9, layout.Area{X: 10, Y: 5, Width: 30, Height: 2}); ok {
		t.Fatal("HitTest() outside row area ok = true, want false")
	}

	event := tree.SelectMouse(12, 5, area)
	if !event.FocusSidebar || !event.HasRow || event.Row.Kind != TreeDirectory {
		t.Fatalf("SelectMouse(directory) = %#v, want focused directory row", event)
	}
	if event.HasDocument {
		t.Fatalf("SelectMouse(directory) HasDocument = true, want false")
	}
	if tree.SelectedIndex() != 0 {
		t.Fatalf("after directory click selected = %d, want 0", tree.SelectedIndex())
	}

	event = tree.SelectMouse(12, 6, area)
	if !event.FocusSidebar || !event.HasRow || !event.HasDocument {
		t.Fatalf("SelectMouse(file) = %#v, want focused file document", event)
	}
	if event.Document.RelPath != "docs/guide.md" {
		t.Fatalf("SelectMouse(file) document = %q, want docs/guide.md", event.Document.RelPath)
	}
	selected, ok := tree.SelectedDocument()
	if !ok || selected.RelPath != event.Document.RelPath {
		t.Fatalf("SelectedDocument() = %#v, %v; want same as mouse event %#v", selected, ok, event.Document)
	}
}

func TestTreeScrollsVisibleWindowAndHitTesting(t *testing.T) {
	tree := NewTree(scanner.Result{Documents: []scanner.Document{
		document("00.md"),
		document("01.md"),
		document("02.md"),
		document("03.md"),
		document("04.md"),
	}})
	area := layout.Area{X: 0, Y: 2, Width: 20, Height: 2}

	if !tree.ScrollBy(2, area.Height) {
		t.Fatal("ScrollBy() = false, want visible window to move")
	}
	if tree.ScrollY() != 2 {
		t.Fatalf("ScrollY() = %d, want 2", tree.ScrollY())
	}
	hit, ok := tree.HitTest(1, 2, area)
	if !ok || hit.Row.RelPath != "02.md" {
		t.Fatalf("HitTest() = %#v, %v, want top scrolled row 02.md", hit, ok)
	}
	event := tree.SelectMouse(1, 3, area)
	if !event.HasDocument || event.Document.RelPath != "03.md" {
		t.Fatalf("SelectMouse() = %#v, want scrolled row 03.md", event)
	}

	tree.ScrollBy(99, area.Height)
	if tree.ScrollY() != 3 {
		t.Fatalf("after large scroll ScrollY() = %d, want max 3", tree.ScrollY())
	}
	tree.ScrollBy(-99, area.Height)
	if tree.ScrollY() != 0 {
		t.Fatalf("after large reverse ScrollY() = %d, want 0", tree.ScrollY())
	}
}

type rowExpectation struct {
	relPath  string
	name     string
	kind     TreeNodeKind
	depth    int
	expanded bool
}

func assertRows(t *testing.T, rows []TreeRow, want []rowExpectation) {
	t.Helper()
	if len(rows) != len(want) {
		t.Fatalf("len(VisibleRows()) = %d, want %d: %#v", len(rows), len(want), rows)
	}
	for i, row := range rows {
		if row.Index != i {
			t.Fatalf("row %d Index = %d, want %d", i, row.Index, i)
		}
		if row.RelPath != want[i].relPath ||
			row.Name != want[i].name ||
			row.Kind != want[i].kind ||
			row.Depth != want[i].depth ||
			row.Expanded != want[i].expanded {
			t.Fatalf("row %d = %#v, want %#v", i, row, want[i])
		}
	}
}

func assertRelPaths(t *testing.T, rows []TreeRow, want []string) {
	t.Helper()
	got := relPaths(rows)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("row relpaths = %#v, want %#v", got, want)
	}
}

func assertSelectedRelPath(t *testing.T, tree Tree, want string) {
	t.Helper()
	row, ok := tree.SelectedRow()
	if !ok {
		t.Fatalf("SelectedRow() ok = false, want %q", want)
	}
	if row.RelPath != want {
		t.Fatalf("SelectedRow().RelPath = %q, want %q", row.RelPath, want)
	}
}

func relPaths(rows []TreeRow) []string {
	paths := make([]string, 0, len(rows))
	for _, row := range rows {
		paths = append(paths, row.RelPath)
	}
	return paths
}

func document(relPath string) scanner.Document {
	return scanner.Document{
		Path:    "/workspace/" + relPath,
		RelPath: relPath,
		Parts:   stringsSplit(relPath),
	}
}

func stringsSplit(path string) []string {
	parts := make([]string, 0)
	for _, part := range strings.Split(path, "/") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}
