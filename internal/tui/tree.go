package tui

import (
	"path/filepath"
	"sort"
	"strings"

	"mdician/internal/layout"
	"mdician/internal/scanner"
)

// TreeNodeKind identifies the type of sidebar tree node.
type TreeNodeKind int

const (
	TreeDirectory TreeNodeKind = iota
	TreeFile
)

// TreeKey is a normalized key understood by the sidebar tree model.
type TreeKey string

const (
	TreeKeyUp    TreeKey = "up"
	TreeKeyDown  TreeKey = "down"
	TreeKeyLeft  TreeKey = "left"
	TreeKeyRight TreeKey = "right"
	TreeKeyEnter TreeKey = "enter"
	TreeKeyJ     TreeKey = "j"
	TreeKeyK     TreeKey = "k"
)

// TreeRow is a visible sidebar row snapshot.
type TreeRow struct {
	Index        int
	Depth        int
	Name         string
	RelPath      string
	Kind         TreeNodeKind
	Expanded     bool
	Selected     bool
	LastSibling  bool
	AncestorMore []bool
	Document     scanner.Document
}

// TreeEvent reports behavior that later TUI integration can react to.
type TreeEvent struct {
	FocusSidebar     bool
	HasRow           bool
	Row              TreeRow
	HasDocument      bool
	Document         scanner.Document
	DirectoryToggled bool
}

// TreeHit is the row found by mouse hit testing.
type TreeHit struct {
	Index int
	Row   TreeRow
}

// Tree models the Markdown file sidebar independently from rendering.
type Tree struct {
	roots    []*treeNode
	expanded map[string]bool
	selected int
	scrollY  int
}

type treeNode struct {
	name     string
	relPath  string
	kind     TreeNodeKind
	document scanner.Document
	children []*treeNode
}

type treeBuilder struct {
	tree        *Tree
	directories map[string]*treeNode
	files       map[string]struct{}
}

// NewTree builds a Markdown tree from a scanner result.
func NewTree(result scanner.Result) Tree {
	tree := Tree{
		expanded: make(map[string]bool),
		selected: -1,
	}

	builder := newTreeBuilder(&tree)
	for _, document := range result.Documents {
		builder.addDocument(document)
	}

	sortTreeNodes(tree.roots)
	builder.expandDirectories()
	tree.ensureSelection()

	return tree
}

// NewTreePreservingState builds a refreshed tree while keeping the visible
// selection and expanded directories when their paths still exist.
func NewTreePreservingState(result scanner.Result, previous Tree, height int) Tree {
	tree := NewTree(result)
	for relPath, expanded := range previous.expanded {
		if _, ok := tree.expanded[relPath]; ok {
			tree.expanded[relPath] = expanded
		}
	}
	if row, ok := previous.SelectedRow(); ok && tree.SelectRelPath(row.RelPath, height) {
		return tree
	}
	tree.ensureSelection()
	tree.EnsureSelectedVisible(height)
	return tree
}

func newTreeBuilder(tree *Tree) treeBuilder {
	return treeBuilder{
		tree:        tree,
		directories: make(map[string]*treeNode),
		files:       make(map[string]struct{}),
	}
}

func (b *treeBuilder) addDocument(document scanner.Document) {
	if !markdownRelPath(document.RelPath) {
		return
	}
	parts := documentParts(document)
	if len(parts) == 0 || !b.registerFile(document.RelPath) {
		return
	}

	parentChildren := b.ensureParentDirectories(parts)
	*parentChildren = append(*parentChildren, &treeNode{
		name:     parts[len(parts)-1],
		relPath:  document.RelPath,
		kind:     TreeFile,
		document: document,
	})
}

func (b *treeBuilder) ensureParentDirectories(parts []string) *[]*treeNode {
	children := &b.tree.roots
	for i := 0; i < len(parts)-1; i++ {
		relPath := strings.Join(parts[:i+1], "/")
		directory := b.ensureDirectory(children, parts[i], relPath)
		children = &directory.children
	}
	return children
}

func (b *treeBuilder) ensureDirectory(siblings *[]*treeNode, name, relPath string) *treeNode {
	if directory, ok := b.directories[relPath]; ok {
		return directory
	}
	directory := &treeNode{
		name:    name,
		relPath: relPath,
		kind:    TreeDirectory,
	}
	b.directories[relPath] = directory
	*siblings = append(*siblings, directory)
	return directory
}

func (b *treeBuilder) registerFile(relPath string) bool {
	if _, exists := b.files[relPath]; exists {
		return false
	}
	b.files[relPath] = struct{}{}
	return true
}

func (b *treeBuilder) expandDirectories() {
	for relPath := range b.directories {
		b.tree.expanded[relPath] = false
	}
}

// VisibleRows returns the rows visible under the current expand/collapse state.
func (t *Tree) VisibleRows() []TreeRow {
	rows := make([]TreeRow, 0)
	var appendRows func(nodes []*treeNode, depth int, ancestorMore []bool)
	appendRows = func(nodes []*treeNode, depth int, ancestorMore []bool) {
		for i, node := range nodes {
			lastSibling := i == len(nodes)-1
			row := TreeRow{
				Index:        len(rows),
				Depth:        depth,
				Name:         node.name,
				RelPath:      node.relPath,
				Kind:         node.kind,
				Expanded:     t.expanded[node.relPath],
				LastSibling:  lastSibling,
				AncestorMore: append([]bool(nil), ancestorMore...),
				Document:     node.document,
			}
			row.Selected = row.Index == t.selected
			rows = append(rows, row)
			if node.kind == TreeDirectory && t.expanded[node.relPath] {
				childAncestorMore := append(append([]bool(nil), ancestorMore...), !lastSibling)
				appendRows(node.children, depth+1, childAncestorMore)
			}
		}
	}
	appendRows(t.roots, 0, nil)
	return rows
}

// SelectedIndex returns the visible row index selected by the cursor.
func (t *Tree) SelectedIndex() int {
	return t.selected
}

// ScrollY returns the current top visible row index.
func (t *Tree) ScrollY() int {
	return t.scrollY
}

// MaxScrollY returns the largest valid top row index for a sidebar height.
func (t *Tree) MaxScrollY(height int) int {
	if height <= 0 {
		return 0
	}
	return max(0, len(t.VisibleRows())-height)
}

// SelectedRow returns the selected visible row.
func (t *Tree) SelectedRow() (TreeRow, bool) {
	rows := t.VisibleRows()
	if t.selected < 0 || t.selected >= len(rows) {
		return TreeRow{}, false
	}
	return rows[t.selected], true
}

// SelectedDocument returns the selected file document.
func (t *Tree) SelectedDocument() (scanner.Document, bool) {
	row, ok := t.SelectedRow()
	if !ok || row.Kind != TreeFile {
		return scanner.Document{}, false
	}
	return row.Document, true
}

// OpenSelectedDirectory expands the selected directory when it is collapsed.
func (t *Tree) OpenSelectedDirectory() TreeEvent {
	row, ok := t.SelectedRow()
	if !ok {
		return TreeEvent{}
	}
	event := TreeEvent{HasRow: true, Row: row}
	if row.Kind != TreeDirectory {
		return event
	}
	if !t.expanded[row.RelPath] {
		t.expanded[row.RelPath] = true
		event.DirectoryToggled = true
	}
	event.Row.Expanded = true
	t.ensureSelection()
	return event
}

// SelectRelPath selects a visible file or directory by workspace-relative path.
// Ancestor directories are expanded so nested rows can be restored after a scan.
func (t *Tree) SelectRelPath(relPath string, height int) bool {
	if relPath == "" {
		return false
	}
	t.expandAncestors(relPath)
	rows := t.VisibleRows()
	for _, row := range rows {
		if row.RelPath == relPath {
			t.selected = row.Index
			t.EnsureSelectedVisible(height)
			return true
		}
	}
	return false
}

// ExpandAndSelectDirectory expands relPath and selects it when present.
func (t *Tree) ExpandAndSelectDirectory(relPath string, height int) bool {
	if relPath == "" {
		return false
	}
	if !t.directoryExists(relPath) {
		return false
	}
	parts := strings.Split(relPath, "/")
	for i := range parts {
		ancestor := strings.Join(parts[:i+1], "/")
		t.expanded[ancestor] = true
	}
	rows := t.VisibleRows()
	for _, row := range rows {
		if row.Kind == TreeDirectory && row.RelPath == relPath {
			t.selected = row.Index
			t.EnsureSelectedVisible(height)
			return true
		}
	}
	return false
}

// HandleKey applies a normalized key to the tree and reports any activation.
func (t *Tree) HandleKey(key TreeKey) TreeEvent {
	switch key {
	case TreeKeyUp, TreeKeyK:
		t.move(-1)
	case TreeKeyDown, TreeKeyJ:
		t.move(1)
	case TreeKeyLeft:
		t.collapseSelected()
	case TreeKeyRight:
		t.expandSelected()
	case TreeKeyEnter:
		return t.activateSelected()
	}
	return TreeEvent{}
}

// HitTest maps a terminal cell coordinate to a visible sidebar row.
func (t *Tree) HitTest(x, y int, area layout.Area) (TreeHit, bool) {
	if !area.Contains(x, y) {
		return TreeHit{}, false
	}
	rowIndex := t.scrollY + y - area.Y
	rows := t.VisibleRows()
	if rowIndex < 0 || rowIndex >= len(rows) {
		return TreeHit{}, false
	}
	return TreeHit{Index: rowIndex, Row: rows[rowIndex]}, true
}

// SelectMouse selects a row by mouse coordinate and reports file activation.
func (t *Tree) SelectMouse(x, y int, area layout.Area) TreeEvent {
	event := TreeEvent{FocusSidebar: area.Contains(x, y)}
	hit, ok := t.HitTest(x, y, area)
	if !ok {
		return event
	}

	t.selected = hit.Index
	rows := t.VisibleRows()
	row := rows[t.selected]
	event.HasRow = true
	event.Row = row
	if row.Kind == TreeFile {
		event.HasDocument = true
		event.Document = row.Document
	}
	return event
}

// ScrollBy moves the visible sidebar window by delta rows.
func (t *Tree) ScrollBy(delta, height int) bool {
	old := t.scrollY
	t.scrollY += delta
	t.clampScroll(height)
	return t.scrollY != old
}

// EnsureSelectedVisible scrolls just enough to keep the selected row in view.
func (t *Tree) EnsureSelectedVisible(height int) {
	if height <= 0 || t.selected < 0 {
		t.clampScroll(height)
		return
	}
	if t.selected < t.scrollY {
		t.scrollY = t.selected
	} else if t.selected >= t.scrollY+height {
		t.scrollY = t.selected - height + 1
	}
	t.clampScroll(height)
}

func (t *Tree) expandAncestors(relPath string) {
	parts := strings.Split(relPath, "/")
	for i := 1; i < len(parts); i++ {
		ancestor := strings.Join(parts[:i], "/")
		if _, ok := t.expanded[ancestor]; ok {
			t.expanded[ancestor] = true
		}
	}
}

func (t *Tree) move(delta int) {
	rows := t.VisibleRows()
	if len(rows) == 0 {
		t.selected = -1
		return
	}
	t.selected += delta
	if t.selected < 0 {
		t.selected = 0
	}
	if t.selected >= len(rows) {
		t.selected = len(rows) - 1
	}
}

func (t *Tree) collapseSelected() {
	row, ok := t.SelectedRow()
	if !ok {
		return
	}
	if row.Kind == TreeDirectory && t.expanded[row.RelPath] {
		t.expanded[row.RelPath] = false
		t.ensureSelection()
		return
	}
	t.selectParentDirectory(row)
}

func (t *Tree) selectParentDirectory(row TreeRow) {
	parent := parentDirectoryRelPath(row)
	if parent == "" {
		return
	}
	t.selectVisibleDirectory(parent)
}

func parentDirectoryRelPath(row TreeRow) string {
	if row.RelPath == "" {
		return ""
	}
	relPath := row.RelPath
	if row.Kind == TreeFile {
		slash := strings.LastIndex(relPath, "/")
		if slash < 0 {
			return ""
		}
		return relPath[:slash]
	}
	slash := strings.LastIndex(relPath, "/")
	if slash < 0 {
		return ""
	}
	return relPath[:slash]
}

func (t *Tree) selectVisibleDirectory(relPath string) bool {
	rows := t.VisibleRows()
	for _, row := range rows {
		if row.Kind == TreeDirectory && row.RelPath == relPath {
			t.selected = row.Index
			return true
		}
	}
	return false
}

func (t *Tree) selectFirstChildDirectory(row TreeRow) bool {
	rows := t.VisibleRows()
	for i := row.Index + 1; i < len(rows); i++ {
		candidate := rows[i]
		if candidate.Depth <= row.Depth {
			return false
		}
		if candidate.Depth == row.Depth+1 && candidate.Kind == TreeDirectory {
			t.selected = candidate.Index
			return true
		}
	}
	return false
}

func (t *Tree) expandSelected() {
	row, ok := t.SelectedRow()
	if !ok || row.Kind != TreeDirectory {
		return
	}
	if !t.expanded[row.RelPath] {
		t.expanded[row.RelPath] = true
		t.ensureSelection()
		return
	}
	t.selectFirstChildDirectory(row)
}

func (t *Tree) activateSelected() TreeEvent {
	row, ok := t.SelectedRow()
	if !ok {
		return TreeEvent{}
	}
	event := TreeEvent{HasRow: true, Row: row}
	if row.Kind == TreeDirectory {
		t.expanded[row.RelPath] = !t.expanded[row.RelPath]
		event.DirectoryToggled = true
		event.Row.Expanded = t.expanded[row.RelPath]
		t.ensureSelection()
		return event
	}
	event.HasDocument = true
	event.Document = row.Document
	return event
}

func (t *Tree) ensureSelection() {
	rows := t.VisibleRows()
	if len(rows) == 0 {
		t.selected = -1
		t.scrollY = 0
		return
	}
	if t.selected < 0 {
		t.selected = 0
	} else if t.selected >= len(rows) {
		t.selected = len(rows) - 1
	}
	if t.scrollY >= len(rows) {
		t.scrollY = len(rows) - 1
	}
	if t.scrollY < 0 {
		t.scrollY = 0
	}
}

func (t *Tree) clampScroll(height int) {
	t.scrollY = clamp(t.scrollY, 0, t.MaxScrollY(height))
}

func (t *Tree) directoryExists(relPath string) bool {
	var exists func(nodes []*treeNode) bool
	exists = func(nodes []*treeNode) bool {
		for _, node := range nodes {
			if node.kind == TreeDirectory && node.relPath == relPath {
				return true
			}
			if exists(node.children) {
				return true
			}
		}
		return false
	}
	return exists(t.roots)
}

func documentParts(document scanner.Document) []string {
	if len(document.Parts) > 0 {
		return document.Parts
	}
	if document.RelPath == "" {
		return nil
	}
	return strings.Split(document.RelPath, "/")
}

func markdownRelPath(relPath string) bool {
	ext := strings.ToLower(filepath.Ext(relPath))
	return ext == ".md" || ext == ".markdown"
}

func sortTreeNodes(nodes []*treeNode) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if nodes[i].kind != nodes[j].kind {
			return nodes[i].kind == TreeDirectory
		}
		if nodes[i].name != nodes[j].name {
			return nodes[i].name < nodes[j].name
		}
		return nodes[i].relPath < nodes[j].relPath
	})
	for _, node := range nodes {
		sortTreeNodes(node.children)
	}
}
