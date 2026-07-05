package scanner

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestScanIncludesMarkdownFilesAndExcludesOtherFiles(t *testing.T) {
	workspace := t.TempDir()
	writeFile(t, workspace, "README.md")
	writeFile(t, workspace, "notes.markdown")
	writeFile(t, workspace, "main.go")
	writeFile(t, workspace, "image.png")
	writeFile(t, filepath.Dir(workspace), "outside.md")

	result, err := Scan(workspace)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	assertRelPaths(t, result.Documents, []string{"README.md", "notes.markdown"})
	wantWorkspace := canonicalPath(t, workspace)
	if result.Workspace != wantWorkspace {
		t.Fatalf("Workspace = %q, want %q", result.Workspace, wantWorkspace)
	}
}

func TestScanIgnoresExcludedDirectories(t *testing.T) {
	workspace := t.TempDir()
	writeFile(t, workspace, "keep.md")
	for _, dir := range []string{".git", "node_modules", ".build", "dist", "vendor"} {
		writeFile(t, workspace, dir, "ignored.md")
	}

	result, err := Scan(workspace)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	assertRelPaths(t, result.Documents, []string{"keep.md"})
}

func TestScanPreservesHierarchyAndSortsDeterministically(t *testing.T) {
	workspace := t.TempDir()
	writeFile(t, workspace, "z-last.md")
	writeFile(t, workspace, "docs", "guide.markdown")
	writeFile(t, workspace, "docs", "api", "index.md")

	result, err := Scan(workspace)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	assertRelPaths(t, result.Documents, []string{
		"docs/api/index.md",
		"docs/guide.markdown",
		"z-last.md",
	})
	wantParts := []string{"docs", "api", "index.md"}
	if !reflect.DeepEqual(result.Documents[0].Parts, wantParts) {
		t.Fatalf("Parts = %#v, want %#v", result.Documents[0].Parts, wantParts)
	}
}

func TestScanEmptyWorkspace(t *testing.T) {
	result, err := Scan(t.TempDir())
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	if !result.Empty() {
		t.Fatalf("Empty() = false, want true")
	}
	if len(result.Documents) != 0 {
		t.Fatalf("Documents = %#v, want empty", result.Documents)
	}
	if len(result.Issues) != 0 {
		t.Fatalf("Issues = %#v, want empty", result.Issues)
	}
}

func TestScanUsesSymlinkedWorkspaceDirectory(t *testing.T) {
	parent := t.TempDir()
	workspace := filepath.Join(parent, "workspace")
	linkedWorkspace := filepath.Join(parent, "linked-workspace")
	if err := os.Mkdir(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, workspace, "README.md")
	if err := os.Symlink(workspace, linkedWorkspace); err != nil {
		t.Skipf("symlink workspace unavailable: %v", err)
	}

	result, err := Scan(linkedWorkspace)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	assertRelPaths(t, result.Documents, []string{"README.md"})
	wantWorkspace := canonicalPath(t, workspace)
	if result.Workspace != wantWorkspace {
		t.Fatalf("Workspace = %q, want canonical workspace %q", result.Workspace, wantWorkspace)
	}
}

func TestScanReportsUnreadablePathsAsNonFatalIssues(t *testing.T) {
	workspace := t.TempDir()

	result, err := scan(workspace, func(root string, fn fs.WalkDirFunc) error {
		okPath := filepath.Join(root, "ok.md")
		blockedPath := filepath.Join(root, "blocked")
		permissionErr := &fs.PathError{Op: "readdir", Path: blockedPath, Err: fs.ErrPermission}

		if err := fn(root, fakeDirEntry{name: filepath.Base(root), mode: fs.ModeDir}, nil); err != nil {
			return err
		}
		if err := fn(okPath, fakeDirEntry{name: "ok.md"}, nil); err != nil {
			return err
		}
		if err := fn(blockedPath, fakeDirEntry{name: "blocked", mode: fs.ModeDir}, permissionErr); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan() error = %v", err)
	}

	assertRelPaths(t, result.Documents, []string{"ok.md"})
	if len(result.Issues) != 1 {
		t.Fatalf("Issues = %#v, want one issue", result.Issues)
	}
	if result.Issues[0].RelPath != "blocked" {
		t.Fatalf("Issue RelPath = %q, want blocked", result.Issues[0].RelPath)
	}
	if !strings.Contains(result.Issues[0].Message, "permission denied") {
		t.Fatalf("Issue Message = %q, want permission denied", result.Issues[0].Message)
	}
}

func TestScanDoesNotInspectNonMarkdownFileContents(t *testing.T) {
	workspace := t.TempDir()
	writeFile(t, workspace, "README.md")
	unreadable := writeFile(t, workspace, "source.go")
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(unreadable, 0o644)
	})

	result, err := Scan(workspace)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	assertRelPaths(t, result.Documents, []string{"README.md"})
	if len(result.Issues) != 0 {
		t.Fatalf("Issues = %#v, want empty because non-Markdown files are not opened", result.Issues)
	}
}

func assertRelPaths(t *testing.T, documents []Document, want []string) {
	t.Helper()
	got := make([]string, 0, len(documents))
	for _, document := range documents {
		got = append(got, document.RelPath)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RelPaths = %#v, want %#v", got, want)
	}
}

func canonicalPath(t *testing.T, path string) string {
	t.Helper()
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return canonical
}

func writeFile(t *testing.T, root string, parts ...string) string {
	t.Helper()
	path := filepath.Join(append([]string{root}, parts...)...)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

type fakeDirEntry struct {
	name string
	mode fs.FileMode
}

func (f fakeDirEntry) Name() string {
	return f.name
}

func (f fakeDirEntry) IsDir() bool {
	return f.mode.IsDir()
}

func (f fakeDirEntry) Type() fs.FileMode {
	return f.mode.Type()
}

func (f fakeDirEntry) Info() (fs.FileInfo, error) {
	return fakeFileInfo{name: f.name, mode: f.mode}, nil
}

type fakeFileInfo struct {
	name string
	mode fs.FileMode
}

func (f fakeFileInfo) Name() string {
	return f.name
}

func (f fakeFileInfo) Size() int64 {
	return 0
}

func (f fakeFileInfo) Mode() fs.FileMode {
	return f.mode
}

func (f fakeFileInfo) ModTime() time.Time {
	return time.Time{}
}

func (f fakeFileInfo) IsDir() bool {
	return f.mode.IsDir()
}

func (f fakeFileInfo) Sys() any {
	return nil
}

var _ fs.DirEntry = fakeDirEntry{}
var _ fs.FileInfo = fakeFileInfo{}
