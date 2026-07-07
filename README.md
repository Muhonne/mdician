# mdician

`mdician` is a macOS-oriented terminal Markdown browser for developer
workspaces. It is intended for developers who want to read project
documentation inside iTerm2, Terminal, or tmux without opening a browser,
IDE, or GUI notes app.

For product behavior and user-facing functionality, see `PRODUCT.md`. This
README covers setup, build, run, test, and repository documentation details.

The app is a compact two-pane terminal UI:

- A left sidebar shows only Markdown files from the selected workspace.
- A right viewport renders the selected Markdown document with Glamour.
- Keyboard controls handle tree navigation, scrolling, history, editing,
  workspace refresh, and quitting.
- Mouse controls handle pane focus, sidebar selection, divider resizing, and
  document link activation.
- Rendered documents show line numbers; clicking any rendered line number copies
  `path/from/workspace.md:line: text` to the clipboard and briefly highlights
  the copied row.

`mdician` is a Markdown reader with a small inline editing mode for quick
changes. It is not a code browser, source indexer, or terminal window manager.

## Project Status

This repository contains the Go command, Bubble Tea terminal UI, workspace
scanner, Markdown renderer, link navigation, inline editing,
per-workspace layout persistence, and automated verification for the documented
terminal Markdown browser behavior.

## Start The App

Start `mdician` in the workspace directory to browse:

`mdician`

The app treats the current directory as the workspace boundary for Markdown
scanning, document loading, link resolution, and per-workspace layout
preferences. To browse a different workspace, pass it explicitly:

`mdician <workspace-directory>`

Startup behavior:

- Scan only `.md` and `.markdown` files.
- Ignore heavy or irrelevant directories including `.git`, `node_modules`,
  `.build`, `dist`, and `vendor`.
- Open a two-pane TUI with a 30-column initial sidebar and a rendered Markdown
  viewport using the remaining width.
- Start with the tree active and no required automatic startup document.
- Stay open with an empty state message when the workspace contains no
  Markdown files.

## Build The App

Build from the repository root with the Go toolchain:

`go build ./cmd/mdician`

The implementation should target Go with the latest available Charmbracelet v2
package APIs where applicable. Bubble Tea is expected to own the TUI event
loop, Lip Gloss and related Charmbracelet components may handle layout and
styling, and Glamour should render Markdown.

## Run From Source

Run the command directly from the repository root during development:

`go run ./cmd/mdician`

## Run Automated Tests

Run the automated test suite from the repository root:

`go test ./...`

Verification should be automated. Manual-only acceptance is not sufficient for
project work. The test suite is expected to cover unit behavior, integration
flows, terminal UI behavior, and documentation workflow checks as described in
the task testing plan.

## Product Decisions

Current documentation and implementation should reflect these settled
decisions:

- Use Go and the latest Charmbracelet v2 APIs where available.
- Use Glamour for terminal Markdown rendering.
- Include `.md` and `.markdown` files only.
- Start the sidebar at 30 terminal columns.
- Cap rendered Markdown content at 120 columns.
- Keep one space between the line-number gutter and rendered text.
- Persist layout settings per workspace under the user config directory.
- Do not write project-local configuration into browsed workspaces.
- Do not require an automatic startup document.
- Activate document links by mouse click only.
- Show a chooser when a wiki-link matches multiple Markdown files.
- Treat outside-workspace links as unsupported and show a status message.
- Keep the current sidebar selection after `Shift+R` when the selected row
  still exists.

## Key Controls

| Input | Expected behavior |
| --- | --- |
| `Tab` | Switch focus between the file tree and rendered viewport |
| `Up` / `Down` | Move up or down in the focused pane |
| `j` / `k` | Move down or up in the sidebar as convenience aliases |
| `Left` / `Right` | Walk up/collapse or expand/walk into folders in the sidebar |
| `Shift+Left` / `Shift+Right` | Decrease or increase sidebar width |
| `Enter` | Open a file or toggle a folder in the sidebar |
| `PageUp` / `PageDown` | Scroll the viewport by a full page |
| `u` / `d` | Scroll the viewport by a half page |
| Mouse wheel | Scroll the rendered viewport |
| Mouse click | Set focus, select files, drag the divider, activate links, or copy a numbered line |
| Mouse double-click | Open a folder in the sidebar |
| `Backspace` | Return to the previous document in history |
| `Shift+R` | Rescan the workspace file listing, keep the current sidebar selection when possible, and reload the active document |
| `e` | Enter inline edit mode for the active Markdown file |
| `Esc` | Leave edit mode and discard unsaved edits |
| `Ctrl+S` / `Cmd+S` | Save the edit buffer when the terminal forwards the key |
| `q` / `Ctrl+C` | Quit gracefully |

## Documentation

- `AGENTS.md`: agent-facing project index and development workflow.
- `PRODUCT.md`: product behavior and user-facing functionality.
- `tasks/0001-terminal-markdown-browser/overview.md`: task sequence for the
  terminal Markdown browser feature.
- `tasks/0001-terminal-markdown-browser/requirements.md`: user-facing
  requirements, constraints, and non-goals.
- `tasks/0001-terminal-markdown-browser/architecture.md`: planned component
  boundaries, integration points, and failure modes.
- `tasks/0001-terminal-markdown-browser/testing.md`: automated verification
  plan and no-manual-testing policy.
- `tasks/0001-terminal-markdown-browser/sparring.md`: settled UX details,
  keybindings, layout behavior, and implementation notes.
- `tasks/0001-terminal-markdown-browser/decisions.md`: final product and
  technical decisions.
- `tasks/0001-terminal-markdown-browser/user-flows.md`: Gherkin-style
  user-flow scenarios.
