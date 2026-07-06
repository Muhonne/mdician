package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mdician/internal/tui"
)

func TestMainRejectsInvalidWorkspaceArguments(t *testing.T) {
	tests := map[string][]string{
		"empty": {""},
		"extra": {"one", "two"},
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
			if !strings.Contains(stderr.String(), "usage: mdician [workspace-directory]") {
				t.Fatalf("stderr = %q, want usage", stderr.String())
			}
		})
	}
}

func TestMainDefaultsToCurrentDirectory(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "README.md"), []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldWorkingDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workspace); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldWorkingDir); err != nil {
			t.Fatalf("restore working directory: %v", err)
		}
	})

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	var ran bool
	oldRunProgram := runProgram
	runProgram = func(model tui.Model, output io.Writer) error {
		ran = true
		if output != &stdout {
			t.Fatalf("runProgram output = %T, want CLI stdout buffer", output)
		}
		wantWorkspace, err := filepath.EvalSymlinks(workspace)
		if err != nil {
			t.Fatal(err)
		}
		if model.Workspace != wantWorkspace {
			t.Fatalf("model.Workspace = %q, want %q", model.Workspace, wantWorkspace)
		}
		return nil
	}
	t.Cleanup(func() { runProgram = oldRunProgram })

	code := Main(nil, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("Main() exit code = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !ran {
		t.Fatal("runProgram was not called")
	}
}

func TestMainAcceptsWorkspaceDirectoryArgument(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "README.md"), []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	var ran bool
	oldRunProgram := runProgram
	runProgram = func(model tui.Model, output io.Writer) error {
		ran = true
		if output != &stdout {
			t.Fatalf("runProgram output = %T, want CLI stdout buffer", output)
		}
		wantWorkspace, err := filepath.EvalSymlinks(workspace)
		if err != nil {
			t.Fatal(err)
		}
		if model.Workspace != wantWorkspace {
			t.Fatalf("model.Workspace = %q, want %q", model.Workspace, wantWorkspace)
		}
		return nil
	}
	t.Cleanup(func() { runProgram = oldRunProgram })

	code := Main([]string{workspace}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("Main() exit code = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !ran {
		t.Fatal("runProgram was not called")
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
