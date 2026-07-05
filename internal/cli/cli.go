// Package cli owns startup argument handling for the mdician command.
package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"mdician/internal/config"
	"mdician/internal/scanner"
	"mdician/internal/tui"
)

const usage = "usage: mdician <workspace-directory>"

var runProgram = func(model tui.Model, output io.Writer) error {
	_, err := tea.NewProgram(model, tea.WithOutput(output)).Run()
	return err
}

// Main runs the command-line entrypoint and returns a process exit code.
func Main(args []string, stdout io.Writer, stderr io.Writer) int {
	workspace, err := parseWorkspace(args)
	if err != nil {
		fmt.Fprintf(stderr, "mdician: %v\n%s\n", err, usage)
		return 2
	}

	resolved, err := resolveWorkspace(workspace)
	if err != nil {
		fmt.Fprintf(stderr, "mdician: %v\n", err)
		return 1
	}

	result, err := scanner.Scan(resolved)
	if err != nil {
		fmt.Fprintf(stderr, "mdician: %v\n", err)
		return 1
	}

	store := config.DefaultStore()
	preferences, issue := store.Load(result.Workspace)
	model := tui.NewModel(result, preferences, store)
	if issue != nil {
		model.Status.Text = issue.Error()
	}

	if err := runProgram(model, stdout); err != nil {
		fmt.Fprintf(stderr, "mdician: %v\n", err)
		return 1
	}
	return 0
}

func parseWorkspace(args []string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("workspace directory argument required")
	}
	if args[0] == "" {
		return "", fmt.Errorf("workspace directory argument required")
	}
	return args[0], nil
}

func resolveWorkspace(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("workspace %q is not accessible: %w", path, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("workspace %q is not a directory", path)
	}

	resolved, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve workspace %q: %w", path, err)
	}
	return resolved, nil
}
