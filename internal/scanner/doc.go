// Package scanner will discover Markdown documents inside a workspace.
package scanner

// Document identifies a Markdown document found under a workspace root.
type Document struct {
	Path string
}

// Result is the future workspace scan result consumed by the sidebar tree.
type Result struct {
	Workspace string
	Documents []Document
}
