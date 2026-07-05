package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreSavesAndLoadsPreferencesPerWorkspace(t *testing.T) {
	configRoot := t.TempDir()
	store := NewStore(configRoot)
	workspaceA := mkdir(t, t.TempDir(), "workspace-a")
	workspaceB := mkdir(t, t.TempDir(), "workspace-b")

	if issue := store.Save(workspaceA, WorkspacePreferences{SidebarWidth: 42}); issue != nil {
		t.Fatalf("Save(workspaceA) issue = %v, want nil", issue)
	}
	if issue := store.Save(workspaceB, WorkspacePreferences{SidebarWidth: 18}); issue != nil {
		t.Fatalf("Save(workspaceB) issue = %v, want nil", issue)
	}

	gotA, issue := store.Load(workspaceA)
	if issue != nil {
		t.Fatalf("Load(workspaceA) issue = %v, want nil", issue)
	}
	if gotA.SidebarWidth != 42 {
		t.Fatalf("workspaceA SidebarWidth = %d, want 42", gotA.SidebarWidth)
	}

	gotB, issue := store.Load(workspaceB)
	if issue != nil {
		t.Fatalf("Load(workspaceB) issue = %v, want nil", issue)
	}
	if gotB.SidebarWidth != 18 {
		t.Fatalf("workspaceB SidebarWidth = %d, want 18", gotB.SidebarWidth)
	}
}

func TestStoreWritesUnderConfigRootNotWorkspace(t *testing.T) {
	configRoot := t.TempDir()
	workspace := mkdir(t, t.TempDir(), "workspace")
	store := NewStore(configRoot)

	if issue := store.Save(workspace, WorkspacePreferences{SidebarWidth: 36}); issue != nil {
		t.Fatalf("Save() issue = %v, want nil", issue)
	}

	path, issue := store.PreferencesPath(workspace)
	if issue != nil {
		t.Fatalf("PreferencesPath() issue = %v, want nil", issue)
	}
	if !strings.HasPrefix(path, configRoot+string(filepath.Separator)) {
		t.Fatalf("preferences path %q is not under config root %q", path, configRoot)
	}
	if strings.HasPrefix(path, workspace+string(filepath.Separator)) {
		t.Fatalf("preferences path %q is under workspace %q", path, workspace)
	}

	entries, err := os.ReadDir(workspace)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("workspace entries = %#v, want no config files written into workspace", entries)
	}
}

func TestDefaultStoreUsesUserConfigDirectory(t *testing.T) {
	store := DefaultStore()

	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		if store.AvailabilityIssue() == nil {
			t.Fatal("os.UserConfigDir() failed but store has no availability issue")
		}
		return
	}

	if store.RootDir() != filepath.Join(userConfigDir, AppName) {
		t.Fatalf("RootDir() = %q, want user config app dir %q", store.RootDir(), filepath.Join(userConfigDir, AppName))
	}
}

func TestMissingPreferencesLoadAsEmptyWithoutIssue(t *testing.T) {
	store := NewStore(t.TempDir())
	workspace := mkdir(t, t.TempDir(), "workspace")

	got, issue := store.Load(workspace)
	if issue != nil {
		t.Fatalf("Load() issue = %v, want nil for missing preferences", issue)
	}
	if got.SidebarWidth != 0 {
		t.Fatalf("SidebarWidth = %d, want zero for missing preferences", got.SidebarWidth)
	}
}

func TestUnavailableConfigStorageReturnsNonFatalIssue(t *testing.T) {
	configRoot := filepath.Join(t.TempDir(), "config-file")
	if err := os.WriteFile(configRoot, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := NewStore(configRoot)
	workspace := mkdir(t, t.TempDir(), "workspace")

	issue := store.Save(workspace, WorkspacePreferences{SidebarWidth: 44})
	if issue == nil {
		t.Fatal("Save() issue = nil, want non-fatal issue")
	}
	if issue.Operation != "save preferences" {
		t.Fatalf("issue operation = %q, want save preferences", issue.Operation)
	}

	got, issue := store.Load(workspace)
	if issue == nil {
		t.Fatal("Load() issue = nil, want non-fatal issue")
	}
	if got.SidebarWidth != 0 {
		t.Fatalf("Load() SidebarWidth = %d, want zero after failed save", got.SidebarWidth)
	}
}

func TestInvalidPreferencesFileReturnsNonFatalIssue(t *testing.T) {
	store := NewStore(t.TempDir())
	workspace := mkdir(t, t.TempDir(), "workspace")
	path, issue := store.PreferencesPath(workspace)
	if issue != nil {
		t.Fatalf("PreferencesPath() issue = %v, want nil", issue)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, issue := store.Load(workspace)
	if issue == nil {
		t.Fatal("Load() issue = nil, want invalid JSON issue")
	}
	if got.SidebarWidth != 0 {
		t.Fatalf("SidebarWidth = %d, want empty preferences after invalid file", got.SidebarWidth)
	}
}

func mkdir(t *testing.T, root string, parts ...string) string {
	t.Helper()
	path := filepath.Join(append([]string{root}, parts...)...)
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
