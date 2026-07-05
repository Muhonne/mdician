// Package editor will launch the active Markdown document in an external
// terminal editor and return control to the TUI afterward.
package editor

// Command describes the external editor invocation selected for a workspace.
type Command struct {
	Name string
	Args []string
}
