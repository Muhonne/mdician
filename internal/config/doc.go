// Package config persists per-workspace mdician preferences under the user
// config directory.
package config

// WorkspacePreferences is the future persisted preference shape.
type WorkspacePreferences struct {
	SidebarWidth int `json:"sidebar_width"`
}
