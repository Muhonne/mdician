# Research

## Related Code

Existing files/patterns to reference or extend:

- `README.md` — Minimal top-level project README containing only the project title. It does not currently explain how to build, run, test, or use `mdician`.
- `tasks/0001-terminal-markdown-browser/requirements.md` — Requirements specification for the terminal Markdown browser. This is the primary source for user-facing behavior, constraints, and non-goals.
- `tasks/0001-terminal-markdown-browser/decisions.md` — Captured product and technical decisions from sparring. Relevant for settled choices such as Glamour rendering, mouse-only links, latest Charmbracelet v2 APIs, sidebar sizing, and config storage.
- `tasks/0001-terminal-markdown-browser/sparring.md` — Living sparring summary with detailed product shape, keybindings, runtime components, and research notes.

No Go source files, Go module file, CLI entrypoint, package structure, tests, or implementation code currently exist in the repository.

## Reuse Opportunities

- There is no existing application code to reuse.
- Existing task documentation can be reused as source material for later specification files.
- The top-level `README.md` can be expanded later, but currently contains no reusable usage or development instructions.
- There is no existing `AGENTS.md` to reuse for agentic development instructions.
- There are no existing Gherkin feature files or user-flow documents to reuse.
- There is no existing TDD workflow documentation to reuse.

## Patterns and Conventions

- The repository currently follows the task-spec directory convention under `tasks/0001-terminal-markdown-browser/`.
- Existing task documents are Markdown files.
- The project is effectively greenfield from an implementation perspective.
- The requirements and sparring documents consistently describe a Go terminal app using Charmbracelet libraries.
- The settled product shape uses a two-pane terminal UI, a Markdown-only workspace scanner, mouse-only document link activation, and inline editing for the active Markdown file.
- Documentation needs identified during investigation:
  - A top-level README should explain how to start, build, run, and test the app.
  - User flows should be documented with Gherkin scenarios.
  - An `AGENTS.md` should index top-level documents and describe the agentic development workflow.
  - The agentic workflow documentation should include a TDD workflow.

## Risks and Concerns

- There is no implementation scaffold, so architecture work cannot lean on existing package boundaries, naming conventions, tests, or helper functions.
- There is no Go module yet, so dependency choices and module path are not established in code.
- There is no existing test harness, CI configuration, or TDD workflow.
- There is no existing terminal UI pattern in the repo to match.
- There is no existing config handling pattern for user config directory storage.
- There is no existing Markdown rendering or link extraction implementation to extend.
- There is no existing documentation structure beyond task specs and a minimal README.
- The task docs include an older note that the repository was not a git repository; current inspection shows `.git` exists, but there is still no application source code.
- Link mouse hit testing remains the most technically sensitive requirement because rendered ANSI output does not inherently provide source-link coordinate mapping.
- Mouse drag behavior may vary across iTerm2, Terminal, and tmux, so implementation will need verification in terminal environments.
- Documentation requirements should be planned explicitly because README, Gherkin user-flow documentation, `AGENTS.md`, and TDD workflow documentation are all absent today.
