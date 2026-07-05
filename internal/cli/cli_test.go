package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMainRequiresExactlyOneWorkspaceArgument(t *testing.T) {
	tests := map[string][]string{
		"missing": nil,
		"empty":   {""},
		"extra":   {"one", "two"},
	}

	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := Main(args, &stdout, &stderr)

			if code != 2 {
				t.Fatalf("Main() exit code = %d, want 2", code)
			}
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), "usage: mdician <workspace-directory>") {
				t.Fatalf("stderr = %q, want usage", stderr.String())
			}
		})
	}
}

func TestMainAcceptsWorkspaceDirectoryArgument(t *testing.T) {
	workspace := t.TempDir()
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := Main([]string{workspace}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("Main() exit code = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	wantWorkspaceLine := "workspace: " + workspace
	if !strings.Contains(stdout.String(), wantWorkspaceLine) {
		t.Fatalf("stdout = %q, want %q", stdout.String(), wantWorkspaceLine)
	}
	if !strings.Contains(stdout.String(), "terminal UI not implemented yet") {
		t.Fatalf("stdout = %q, want scaffold status", stdout.String())
	}
}

func TestMainRejectsNonDirectoryWorkspace(t *testing.T) {
	file := filepath.Join(t.TempDir(), "README.md")
	if err := os.WriteFile(file, []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := Main([]string{file}, &stdout, &stderr)

	if code != 1 {
		t.Fatalf("Main() exit code = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "is not a directory") {
		t.Fatalf("stderr = %q, want non-directory error", stderr.String())
	}
}
