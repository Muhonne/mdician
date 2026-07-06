# Agent Instructions

This repository uses task specifications as the source of truth for agentic
development. Agents should keep implementation work aligned with the current
step, update only the files needed for that step, and preserve the documented
product decisions unless a later task explicitly changes them.

## Document Index

Top-level documents:

- `README.md`: user-facing project overview, startup guidance, build guidance,
  test guidance, controls, and documentation map.
- `PRODUCT.md`: product behavior and user-facing functionality.
- `AGENTS.md`: this agent-facing index and workflow guide.

Task documents:

- `tasks/0001-terminal-markdown-browser/overview.md`: ordered implementation
  steps for the terminal Markdown browser.
- `tasks/0001-terminal-markdown-browser/001.md`: documentation baseline step.
- `tasks/0001-terminal-markdown-browser/002.md`: Go project initialization.
- `tasks/0001-terminal-markdown-browser/003.md`: Markdown workspace scanning.
- `tasks/0001-terminal-markdown-browser/004.md`: sidebar file tree model.
- `tasks/0001-terminal-markdown-browser/005.md`: layout and persistence.
- `tasks/0001-terminal-markdown-browser/006.md`: Markdown rendering and
  viewport behavior.
- `tasks/0001-terminal-markdown-browser/007.md`: link resolution and history.
- `tasks/0001-terminal-markdown-browser/008.md`: Bubble Tea app shell.
- `tasks/0001-terminal-markdown-browser/009.md`: inline editing.
- `tasks/0001-terminal-markdown-browser/010.md`: complete automated
  verification.
- `tasks/0001-terminal-markdown-browser/requirements.md`: product
  requirements, constraints, and non-goals.
- `tasks/0001-terminal-markdown-browser/architecture.md`: component model,
  integration points, and failure modes.
- `tasks/0001-terminal-markdown-browser/testing.md`: unit, integration,
  terminal UI, documentation, and workflow test expectations.
- `tasks/0001-terminal-markdown-browser/sparring.md`: settled UX and
  architecture notes from product clarification.
- `tasks/0001-terminal-markdown-browser/decisions.md`: final decisions that
  implementation and documentation must reflect.
- `tasks/0001-terminal-markdown-browser/research.md`: supporting research.
- `tasks/0001-terminal-markdown-browser/user-flows.md`: Gherkin-style user
  journeys for the required terminal workflows.

## Development Workflow

For each implementation step:

1. Read the active step file first.
2. Read the related requirement, architecture, testing, sparring, and decision
   documents needed for that step.
3. Keep the change scoped to the active step.
4. Prefer the simplest robust design that satisfies the documented behavior.
5. Update documentation when behavior or workflow expectations change.
6. Run automated verification before considering the step complete.
7. Mark acceptance criteria only after the repository state satisfies them.
8. Do not commit changes unless the user explicitly asks for a commit.

The current product direction is a Go terminal app using latest available
Charmbracelet v2 package APIs where applicable, Bubble Tea for the event loop,
Glamour for Markdown rendering, mouse-only document link activation, inline
editing, and per-workspace layout persistence in the user config directory.

## TDD And Verification

Implementation should follow a test-driven development cycle:

1. Define the expected behavior from the active task and Gherkin flows.
2. Add or update automated tests that describe the missing behavior.
3. Implement the smallest useful change that satisfies those tests.
4. Run the relevant automated tests, then broaden to the full suite when the
   step touches shared behavior.
5. Treat failures as work remaining, not as manual exceptions.

Manual-only acceptance is not allowed. Manual observation can support
debugging, but the final verification for implemented behavior must be
automated through unit tests, integration tests, terminal UI tests, or
documentation workflow checks.

## Product Decisions To Preserve

- Browse only Markdown files with `.md` or `.markdown` extensions.
- Ignore `.git`, `node_modules`, `.build`, `dist`, and `vendor`.
- Use a two-pane TUI with a 30-column initial sidebar.
- Let the viewport use remaining terminal width.
- Cap Markdown content width at 120 columns.
- Keep one space between the line-number gutter and rendered text.
- Persist sidebar width per workspace under the user config directory.
- Do not write configuration into the browsed workspace.
- Start without requiring an automatic startup document.
- Keep links mouse-only; do not add keyboard focus or activation for document
  links.
- Show status messages for broken, unsupported, or outside-workspace links
  while keeping the current document open.
- Show a chooser when a wiki-link resolves to multiple Markdown files.
- Press `e` to edit the active document inline.
- Press `Esc` in edit mode to discard unsaved edits and return to reading.
- Press `Ctrl+S` or terminal-forwarded `Cmd+S` in edit mode to save.
- Quit gracefully on `q` and `Ctrl+C`.
