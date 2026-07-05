// Package links will extract and resolve Markdown and wiki document links.
package links

// Reference is a source-level document link discovered in Markdown content.
type Reference struct {
	Target string
	Wiki   bool
}
