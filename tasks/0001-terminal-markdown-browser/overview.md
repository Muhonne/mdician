# Terminal Markdown Browser

Build `mdician`, a macOS-oriented terminal Markdown browser for developer workspaces. The feature includes a Go/Charmbracelet TUI, Markdown-only workspace scanning, a resizable two-pane reader, Glamour rendering, mouse-only document link navigation, editor escape hatch, per-workspace layout persistence, automated tests, and project documentation for users and agents.

## Sub-tasks

| Step | Title | Done | Description |
|------|-------|------|-------------|
| [001](001.md) | Document Project Workflow | [x] | Add top-level user and agent documentation, including startup instructions, Gherkin user flows, and TDD workflow guidance. |
| [002](002.md) | Initialize Go Project | [x] | Establish the Go module, command entrypoint, dependency baseline, and testable package structure for the terminal app. |
| [003](003.md) | Implement Workspace Scanning | [x] | Add Markdown-only workspace discovery for `.md` and `.markdown` files with required directory exclusions and empty workspace handling. |
| [004](004.md) | Implement File Tree Model | [x] | Build the sidebar tree behavior for expand/collapse, selection, keyboard navigation, and mouse selection. |
| [005](005.md) | Implement Layout And Persistence | [ ] | Build two-pane layout state, sidebar resizing, terminal resize behavior, Markdown width constraints, and per-workspace config persistence. |
| [006](006.md) | Implement Markdown Rendering And Viewport | [ ] | Add Glamour-backed dark Markdown rendering, viewport scrolling, content width cap, and wide-viewport left padding. |
| [007](007.md) | Implement Link Resolution And History | [ ] | Add relative-link and wiki-link extraction, mouse-only link activation, ambiguous wiki chooser behavior, unsupported-link status handling, and back navigation history. |
| [008](008.md) | Implement Bubble Tea App Shell | [ ] | Integrate scanner, tree, layout, viewport, renderer, links, status messages, focus routing, mouse handling, and graceful quit into the TUI. |
| [009](009.md) | Implement External Editor Escape Hatch | [ ] | Add `$EDITOR` integration with fallback editor behavior, TUI suspension/resumption, and active document reload after editing. |
| [010](010.md) | Complete Automated Verification | [ ] | Add unit, integration, and terminal UI verification for the required behaviors, including documentation workflow checks and no manual testing requirement. |
