# Architecture

## Components Affected

- CLI application: create the terminal entrypoint that accepts a workspace directory, validates it, initializes app state, and starts the TUI.
- Terminal UI shell: create the Bubble Tea application model that owns focus, key routing, mouse routing, status messages, window sizing, and graceful quit behavior.
- Workspace scanner: create Markdown-only workspace discovery that includes `.md` and `.markdown` files while ignoring `.git`, `node_modules`, `.build`, `dist`, and `vendor`.
- File tree: create a left-sidebar tree that represents filtered Markdown files and directories, supports expand/collapse state, selection, keyboard navigation, and mouse selection.
- Viewport: create the rendered document pane that scrolls by line, full page, half page, and mouse wheel while maintaining document scroll state.
- Layout manager: create the two-column layout behavior with a 30-column initial sidebar, mouse divider resizing, `Shift+Left` and `Shift+Right` resizing, terminal resize handling, 120-column Markdown content cap, and 6-column left padding for capped content in wider viewports.
- Markdown renderer: create a Glamour-backed rendering layer that produces a cohesive dark terminal Markdown view and respects viewport width constraints.
- Link extraction and resolution: create a separate model for Markdown links and Obsidian-style wiki-links so mouse clicks can resolve visible links independently from ANSI-rendered output.
- Wiki-link chooser: create a chooser state for ambiguous wiki-links that match multiple Markdown files.
- History: create lightweight document navigation history so `Backspace` returns to the previous document.
- External editor launcher: create the edit escape hatch that suspends the TUI, opens the active Markdown file in `$EDITOR` or a fallback terminal editor, then resumes and reloads the document.
- Configuration storage: create per-workspace layout persistence in the user config directory without writing project-local config files.
- Status messaging: create transient non-fatal feedback for unresolved links, unsupported outside-workspace links, file read errors, editor errors, and other recoverable conditions.
- Documentation: add top-level project documentation in later phases covering startup/build/run/test instructions, Gherkin user-flow scenarios, and agentic development guidance with a TDD workflow.

## New Entities/Endpoints

- Workspace: the root directory selected at launch and used as the boundary for scanning, document loading, link resolution, and per-workspace layout persistence.
- Markdown file tree: the filtered representation of directories and Markdown files shown in the sidebar.
- Document state: the currently loaded Markdown document, rendered content, scroll position, link regions, and read/reload status.
- Link registry: extracted relative Markdown links and wiki-links associated with the current document and visible mouse hit regions.
- Wiki-link match set: the list of possible Markdown files for an ambiguous wiki-link, shown through a chooser before navigation.
- Navigation history: the stack of previously viewed documents used by `Backspace`.
- Layout state: terminal dimensions, active pane, sidebar width, divider position, drag state, Markdown content cap, and content padding.
- Workspace preferences: persisted per-workspace layout settings stored in the user config directory.
- Status message: transient user-visible feedback for non-fatal errors and unsupported actions.
- Documentation artifacts: top-level README, agent instructions, and user-flow documentation are needed later because no existing docs cover startup, usage, Gherkin flows, or TDD workflow.

No network endpoints or service APIs are required.

## Integration Points

- Launch flow: the CLI receives a workspace path, resolves it as the workspace root, scans for Markdown files, initializes layout and focus state, then starts the terminal UI.
- Scanner to file tree: the scanner provides a Markdown-only directory structure to the sidebar; the sidebar displays and navigates that structure.
- File tree to document loader: selecting a Markdown file loads that file into the current document state and resets or updates viewport state according to navigation context.
- Document loader to renderer: loaded Markdown content is passed to the renderer, which produces terminal-rendered content constrained by the viewport and Markdown width rules.
- Document loader to link extractor: the same source Markdown is parsed separately for link extraction so click behavior is not dependent on Glamour's rendered ANSI output.
- Link resolver to document loader: clicking a resolvable in-workspace link requests navigation to another Markdown file and records history.
- Link resolver to status model: unresolved, broken, or outside-workspace links produce a status message and do not change the current document.
- Wiki-link resolver to chooser: ambiguous wiki-links show a chooser; the selected destination then follows the normal document navigation flow.
- Viewport to link registry: mouse clicks in the rendered viewport are interpreted against visible link regions and current scroll position.
- Layout to renderer and viewport: terminal resize, sidebar resize, and viewport width changes trigger re-rendering or reflowing as needed so Markdown wrapping remains correct.
- Layout to config storage: user-selected sidebar width is saved per workspace and restored on later launches.
- Bubble Tea event loop to components: keyboard and mouse events are routed to the active pane, divider drag handling, viewport scrolling, file tree interaction, history navigation, edit mode, and quit handling.
- Editor launcher to document loader: after the external editor exits, the active file is reloaded and the viewport reflects the updated content.
- Documentation to development workflow: future README, Gherkin user-flow docs, and `AGENTS.md` should document how users start the app and how agents should follow a TDD workflow.

## Failure Modes

- Workspace path is missing, unreadable, or not a directory: show a clear startup error and exit without entering a broken TUI state.
- Workspace contains no Markdown files: keep the TUI open and show an empty state message.
- File scanning encounters unreadable directories or files: skip inaccessible entries where possible and surface a non-fatal status message.
- Markdown file cannot be read: keep the current state stable and show a status message.
- Markdown rendering fails: keep the app open and show a readable error state or status message for the active document.
- Link cannot be resolved: keep the current document open and show a transient status message.
- Link points outside the workspace root: treat it as unsupported or unresolved, keep the current document open, and show a status message.
- Wiki-link matches multiple files: show the chooser rather than navigating silently.
- Wiki-link chooser is cancelled or dismissed: keep the current document open.
- Mouse click does not map to a known link region: treat it as a normal viewport click with no document navigation.
- Mouse drag events are unavailable or inconsistent in the terminal: keyboard resizing remains available through `Shift+Left` and `Shift+Right`.
- Terminal is too narrow for the preferred layout: clamp dimensions to usable values, preserve app stability, and avoid overlapping UI.
- User config directory is unavailable or preferences cannot be saved: continue running with in-memory layout state and show a non-fatal status message.
- Stored sidebar width is invalid for the current terminal size: clamp it to a usable width.
- `$EDITOR` is unset: use the configured fallback terminal editor.
- External editor fails to start: keep the TUI running and show a status message.
- Active file is changed or deleted while editing: reload if possible; otherwise keep the app open and show a status message.
- History is empty and `Backspace` is pressed: do nothing or show a minimal status message without changing documents.
- Terminal color support is limited: degrade styling legibly while preserving selection, focus, and link visibility.
