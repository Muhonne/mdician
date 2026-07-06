package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const AppName = "mdician"

// Issue is a recoverable configuration storage problem that can be surfaced as
// a status message by later TUI integration.
type Issue struct {
	Operation string
	Path      string
	Message   string
	Err       error
}

func (i Issue) Error() string {
	if i.Path == "" {
		return fmt.Sprintf("%s: %s", i.Operation, i.Message)
	}
	return fmt.Sprintf("%s %q: %s", i.Operation, i.Path, i.Message)
}

// Store reads and writes workspace preferences outside the browsed workspace.
type Store struct {
	rootDir           string
	availabilityIssue *Issue
}

// DefaultStore returns a store rooted below the user's config directory.
func DefaultStore() Store {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Store{availabilityIssue: &Issue{
			Operation: "locate user config directory",
			Message:   err.Error(),
			Err:       err,
		}}
	}
	return NewStore(filepath.Join(dir, AppName))
}

// NewStore creates a store rooted at rootDir. Tests can pass a temporary
// directory; production callers should use DefaultStore.
func NewStore(rootDir string) Store {
	if rootDir == "" {
		return Store{}
	}
	return Store{rootDir: filepath.Clean(rootDir)}
}

// RootDir reports the directory where mdician preferences are stored.
func (s Store) RootDir() string {
	return s.rootDir
}

// AvailabilityIssue returns a non-fatal issue when the user config directory
// could not be located.
func (s Store) AvailabilityIssue() *Issue {
	return s.availabilityIssue
}

// Load reads preferences for workspace. Missing preferences are not an issue.
func (s Store) Load(workspace string) (WorkspacePreferences, *Issue) {
	if s.availabilityIssue != nil {
		return WorkspacePreferences{}, s.availabilityIssue
	}

	path, issue := s.PreferencesPath(workspace)
	if issue != nil {
		return WorkspacePreferences{}, issue
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return WorkspacePreferences{}, nil
		}
		return WorkspacePreferences{}, newStorageIssue("load preferences", path, err)
	}

	var file preferencesFile
	if err := json.Unmarshal(data, &file); err != nil {
		return WorkspacePreferences{}, newStorageIssue("load preferences", path, err)
	}
	return file.Preferences, nil
}

// Save writes preferences for workspace under the config root.
func (s Store) Save(workspace string, preferences WorkspacePreferences) *Issue {
	if s.availabilityIssue != nil {
		return s.availabilityIssue
	}

	path, issue := s.PreferencesPath(workspace)
	if issue != nil {
		return issue
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return newStorageIssue("save preferences", filepath.Dir(path), err)
	}

	canonicalWorkspace, issue := canonicalWorkspace(workspace)
	if issue != nil {
		return issue
	}
	file := preferencesFile{
		Workspace:   canonicalWorkspace,
		Preferences: preferences,
	}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return newStorageIssue("save preferences", path, err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return newStorageIssue("save preferences", path, err)
	}
	return nil
}

// PreferencesPath returns the config-file path for workspace.
func (s Store) PreferencesPath(workspace string) (string, *Issue) {
	if s.availabilityIssue != nil {
		return "", s.availabilityIssue
	}
	if s.rootDir == "" {
		err := errors.New("config root is empty")
		return "", newStorageIssue("locate preferences", "", err)
	}
	canonicalWorkspace, issue := canonicalWorkspace(workspace)
	if issue != nil {
		return "", issue
	}
	sum := sha256.Sum256([]byte(canonicalWorkspace))
	name := hex.EncodeToString(sum[:]) + ".json"
	return filepath.Join(s.rootDir, "workspaces", name), nil
}

type preferencesFile struct {
	Workspace   string               `json:"workspace"`
	Preferences WorkspacePreferences `json:"preferences"`
}

func canonicalWorkspace(workspace string) (string, *Issue) {
	if workspace == "" {
		err := errors.New("workspace path is required")
		return "", newStorageIssue("resolve workspace", workspace, err)
	}
	abs, err := filepath.Abs(workspace)
	if err != nil {
		return "", newStorageIssue("resolve workspace", workspace, err)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", newStorageIssue("resolve workspace", workspace, err)
	}
	return filepath.Clean(resolved), nil
}

func newStorageIssue(operation, path string, err error) *Issue {
	return &Issue{
		Operation: operation,
		Path:      path,
		Message:   err.Error(),
		Err:       err,
	}
}
