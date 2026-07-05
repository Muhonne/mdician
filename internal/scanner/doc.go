// Package scanner discovers Markdown documents inside a workspace.
package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var ignoredDirectories = map[string]struct{}{
	".git":         {},
	"node_modules": {},
	".build":       {},
	"dist":         {},
	"vendor":       {},
}

// Document identifies a Markdown document found under a workspace root.
type Document struct {
	// Path is the absolute native filesystem path.
	Path string
	// RelPath is the slash-separated path relative to the workspace root.
	RelPath string
	// Parts contains each component of RelPath for hierarchical sidebar models.
	Parts []string
}

// Issue is a recoverable scan problem that can later be shown as status text.
type Issue struct {
	Path    string
	RelPath string
	Message string
}

// Result is the workspace scan result consumed by the sidebar tree.
type Result struct {
	Workspace string
	Documents []Document
	Issues    []Issue
}

// Empty reports whether the workspace contains no displayable Markdown files.
func (r Result) Empty() bool {
	return len(r.Documents) == 0
}

type walkDirFunc func(string, fs.WalkDirFunc) error

// Scan discovers Markdown files inside workspace.
func Scan(workspace string) (Result, error) {
	return scan(workspace, filepath.WalkDir)
}

func scan(workspace string, walkDir walkDirFunc) (Result, error) {
	if workspace == "" {
		return Result{}, fmt.Errorf("workspace path is required")
	}

	root, err := filepath.Abs(workspace)
	if err != nil {
		return Result{}, fmt.Errorf("resolve workspace %q: %w", workspace, err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return Result{}, fmt.Errorf("resolve workspace %q: %w", workspace, err)
	}

	info, err := os.Stat(root)
	if err != nil {
		return Result{}, fmt.Errorf("workspace %q is not accessible: %w", workspace, err)
	}
	if !info.IsDir() {
		return Result{}, fmt.Errorf("workspace %q is not a directory", workspace)
	}

	result := Result{Workspace: root}
	if err := walkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			result.addIssue(root, path, walkErr)
			if samePath(path, root) {
				return walkErr
			}
			return nil
		}
		if entry == nil {
			return nil
		}
		if entry.IsDir() {
			if !samePath(path, root) && ignoredDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !markdownFile(entry.Name()) {
			return nil
		}

		relPath, err := workspaceRelPath(root, path)
		if err != nil {
			result.addIssue(root, path, err)
			return nil
		}

		result.Documents = append(result.Documents, Document{
			Path:    path,
			RelPath: relPath,
			Parts:   strings.Split(relPath, "/"),
		})
		return nil
	}); err != nil {
		return result, fmt.Errorf("scan workspace %q: %w", root, err)
	}

	sort.Slice(result.Documents, func(i, j int) bool {
		return result.Documents[i].RelPath < result.Documents[j].RelPath
	})
	sort.Slice(result.Issues, func(i, j int) bool {
		if result.Issues[i].RelPath == result.Issues[j].RelPath {
			return result.Issues[i].Message < result.Issues[j].Message
		}
		return result.Issues[i].RelPath < result.Issues[j].RelPath
	})

	return result, nil
}

func (r *Result) addIssue(root, path string, err error) {
	relPath, relErr := workspaceRelPath(root, path)
	if relErr != nil {
		relPath = filepath.ToSlash(filepath.Clean(path))
	}
	r.Issues = append(r.Issues, Issue{
		Path:    path,
		RelPath: relPath,
		Message: err.Error(),
	})
}

func workspaceRelPath(root, path string) (string, error) {
	relPath, err := filepath.Rel(root, path)
	if err != nil {
		return "", err
	}
	if relPath == "." || strings.HasPrefix(relPath, ".."+string(filepath.Separator)) || relPath == ".." || filepath.IsAbs(relPath) {
		return "", fmt.Errorf("path %q is outside workspace %q", path, root)
	}
	return filepath.ToSlash(relPath), nil
}

func ignoredDirectory(name string) bool {
	_, ignored := ignoredDirectories[name]
	return ignored
}

func markdownFile(name string) bool {
	ext := filepath.Ext(name)
	return strings.EqualFold(ext, ".md") || strings.EqualFold(ext, ".markdown")
}

func samePath(a, b string) bool {
	return filepath.Clean(a) == filepath.Clean(b)
}
