package verification

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestUserFlowDocumentationCoversMainGherkinJourneys(t *testing.T) {
	userFlows := readRepoFile(t, "tasks/0001-terminal-markdown-browser/user-flows.md")

	for _, want := range []string{
		"Feature: Terminal Markdown workspace browsing",
		"Background:",
		"Given ",
		"When ",
		"Then ",
		"Scenario: Launch into a workspace with Markdown files",
		"Scenario: Launch into an empty workspace",
		"Scenario: Navigate the file tree and open a Markdown file",
		"Scenario: Open a Markdown file with the mouse",
		"Scenario: Scroll rendered Markdown",
		"Scenario: Render Markdown in a wide viewport",
		"Scenario: Resize the sidebar with the keyboard",
		"Scenario: Resize the sidebar with the mouse",
		"Scenario: Restore per-workspace sidebar width",
		"Scenario: Activate a relative Markdown link by mouse click",
		"Scenario: Reject keyboard activation of document links",
		"Scenario: Activate an unambiguous wiki-link",
		"Scenario: Choose a destination for an ambiguous wiki-link",
		"Scenario: Cancel an ambiguous wiki-link chooser",
		"Scenario: Show a status message for a broken link",
		"Scenario: Show a status message for an outside-workspace link",
		"Scenario: Navigate back through document history",
		"Scenario: Press Backspace with empty history",
		"Scenario: Edit the active document through the external editor",
		"Scenario: Handle editor launch failure",
		"Scenario: Quit gracefully with q",
		"Scenario: Quit gracefully with Ctrl+C",
	} {
		if !strings.Contains(userFlows, want) {
			t.Fatalf("user-flows.md missing %q", want)
		}
	}
}

func TestReadmeDocumentsStartupBuildRunAndAutomatedTestCommands(t *testing.T) {
	readme := readRepoFile(t, "README.md")

	for _, want := range []string{
		"## Start The App",
		"`mdician <workspace-directory>`",
		"## Build The App",
		"`go build ./cmd/mdician`",
		"## Run From Source",
		"`go run ./cmd/mdician <workspace-directory>`",
		"## Run Automated Tests",
		"`go test ./...`",
		"Manual-only acceptance is not sufficient",
	} {
		if !strings.Contains(readme, want) {
			t.Fatalf("README.md missing %q", want)
		}
	}
}

func TestAgentsDocumentIndexesWorkflowAndTDDExpectations(t *testing.T) {
	agents := readRepoFile(t, "AGENTS.md")

	for _, want := range []string{
		"`README.md`: user-facing project overview",
		"`AGENTS.md`: this agent-facing index",
		"`tasks/0001-terminal-markdown-browser/overview.md`",
		"`tasks/0001-terminal-markdown-browser/requirements.md`",
		"`tasks/0001-terminal-markdown-browser/architecture.md`",
		"`tasks/0001-terminal-markdown-browser/testing.md`",
		"`tasks/0001-terminal-markdown-browser/user-flows.md`",
		"## TDD And Verification",
		"Define the expected behavior from the active task and Gherkin flows",
		"Add or update automated tests",
		"Run the relevant automated tests",
		"Manual-only acceptance is not allowed",
	} {
		if !strings.Contains(agents, want) {
			t.Fatalf("AGENTS.md missing %q", want)
		}
	}
}

func TestVerificationDocsRequireAutomationAndDocumentLimitations(t *testing.T) {
	testingPlan := readRepoFile(t, "tasks/0001-terminal-markdown-browser/testing.md")
	requirements := readRepoFile(t, "tasks/0001-terminal-markdown-browser/requirements.md")
	readme := readRepoFile(t, "README.md")

	for _, want := range []string{
		"## Manual Testing",
		"**None** - all verification must be automated.",
		"`go test ./...`",
	} {
		if !strings.Contains(testingPlan+"\n"+readme, want) {
			t.Fatalf("verification docs missing %q", want)
		}
	}
	for _, want := range []string{
		"## Non-Goals",
		"will not support keyboard traversal or keyboard activation of document links",
		"will not open links outside the workspace root",
		"Broken, unsupported, or outside-workspace links show a transient status message",
	} {
		if !strings.Contains(requirements, want) {
			t.Fatalf("requirements.md missing limitation/status text %q", want)
		}
	}
}

func readRepoFile(t *testing.T, relPath string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	content, err := os.ReadFile(filepath.Join(root, relPath))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
