# Testing Plan

## Unit Tests

- [ ] Workspace scanner includes `.md` and `.markdown` files.
- [ ] Workspace scanner excludes non-Markdown files.
- [ ] Workspace scanner skips `.git`, `node_modules`, `.build`, `dist`, and `vendor`.
- [ ] Workspace scanner preserves enough directory structure for the sidebar tree.
- [ ] Workspace scanner handles unreadable paths without crashing the app.
- [ ] File tree tracks expand and collapse state.
- [ ] File tree moves selection with `Up`, `Down`, `j`, and `k`.
- [ ] File tree collapses folders with `Left`.
- [ ] File tree expands folders with `Right`.
- [ ] File tree opens files or toggles folders with `Enter`.
- [ ] File tree mouse hit testing selects the clicked file or folder.
- [ ] Layout state starts with a 30-column sidebar.
- [ ] Layout state gives remaining terminal width to the viewport.
- [ ] Layout state applies `Shift+Left` and `Shift+Right` sidebar resizing.
- [ ] Layout state applies mouse divider dragging.
- [ ] Layout state clamps invalid or oversized restored sidebar widths to usable values.
- [ ] Layout state recalculates safely when the terminal is resized.
- [ ] Markdown rendering caps content width at 120 columns.
- [ ] Markdown rendering applies 6 columns of left padding when the viewport is wider than the content cap.
- [ ] Markdown rendering uses the available viewport width when it is narrower than the content cap.
- [ ] Viewport scrolls by line with `Up` and `Down`.
- [ ] Viewport scrolls by full page with `PageUp` and `PageDown`.
- [ ] Viewport scrolls by half page with `u` and `d`.
- [ ] Viewport handles mouse wheel scrolling.
- [ ] Focus state switches panes with `Tab`.
- [ ] Mouse clicks set focus to the clicked pane.
- [ ] Link extraction finds relative Markdown links.
- [ ] Link extraction finds Obsidian-style wiki-links.
- [ ] Link resolution opens only in-workspace Markdown destinations.
- [ ] Link resolution rejects outside-workspace destinations.
- [ ] Link resolution reports broken links as non-fatal status messages.
- [ ] Ambiguous wiki-link resolution produces a chooser state.
- [ ] Mouse-only document links do not create keyboard focus targets.
- [ ] Clickable link regions account for current viewport scroll position.
- [ ] Navigation history records document transitions.
- [ ] `Backspace` navigates to the previous document when history exists.
- [ ] `Backspace` is harmless when history is empty.
- [ ] External editor command uses `$EDITOR` when set.
- [ ] External editor command uses a fallback editor when `$EDITOR` is unset.
- [ ] Document reload happens after the external editor exits.
- [ ] Config persistence stores and restores per-workspace sidebar width from the user config directory.
- [ ] Empty workspace state is represented without crashing or exiting.
- [ ] Status messages represent broken links, unsupported links, file read errors, editor errors, and other non-fatal failures.

## Integration Tests

- [ ] Launch flow: starting `mdician` with a workspace path scans Markdown files, enters the TUI, shows the sidebar, and starts with no required startup document.
- [ ] Empty workspace flow: starting with a workspace containing no Markdown files shows an empty state and keeps the app running.
- [ ] Sidebar navigation flow: a user can expand directories, collapse directories, select a Markdown file, and load it in the viewport using keyboard controls.
- [ ] Mouse tree flow: a user can click a file in the sidebar and load it in the viewport.
- [ ] Viewport scrolling flow: a long Markdown document can be scrolled by line, full page, half page, and mouse wheel.
- [ ] Resize flow: a user can resize the sidebar with `Shift+Left`, `Shift+Right`, and mouse divider dragging, and the rendered viewport updates accordingly.
- [ ] Persistence flow: after resizing the sidebar, closing the app, and reopening the same workspace, the sidebar width is restored from user config.
- [ ] Render width flow: a wide terminal keeps Markdown content capped at 120 columns with 6 columns of left padding.
- [ ] Relative link flow: clicking an in-workspace Markdown link opens the linked document and records history.
- [ ] Wiki-link flow: clicking a wiki-link opens a matching Markdown document.
- [ ] Ambiguous wiki-link flow: clicking a wiki-link with multiple matches shows a chooser and opens the chosen document.
- [ ] Broken link flow: clicking a missing or unsupported link keeps the current document open and shows a status message.
- [ ] Outside-root link flow: clicking a link outside the workspace keeps the current document open and shows a status message.
- [ ] History flow: after navigating through links, `Backspace` returns to the previous document.
- [ ] Edit flow: pressing `e` opens the active file in an external editor, resumes the TUI after editor exit, and reloads the file.
- [ ] Quit flow: `q` and `Ctrl+C` exit gracefully.
- [ ] Documentation flow: user-facing flows are represented as Gherkin scenarios in the documentation set.
- [ ] Development workflow flow: top-level documentation explains how to start, build, run, and test the app, and `AGENTS.md` indexes top-level documents and describes the TDD workflow.

## Browser/E2E Tests (for UI changes)

- [ ] User launches the app in a terminal-like test environment and sees the two-pane dark TUI with a sidebar, divider, and viewport.
- [ ] User presses `Tab` and sees active focus styling move between sidebar and viewport.
- [ ] User uses arrow keys in the sidebar and sees the selected row move predictably.
- [ ] User uses `Left` and `Right` on directories and sees collapse and expand behavior.
- [ ] User opens a Markdown file and sees rendered Markdown in the viewport.
- [ ] User scrolls the viewport with keyboard controls and mouse wheel and sees the document position change.
- [ ] User drags the divider and sees the sidebar resize while the viewport reflows.
- [ ] User presses `Shift+Left` and `Shift+Right` and sees the sidebar width decrease and increase.
- [ ] User clicks a rendered in-workspace document link and sees the target document open.
- [ ] User clicks a broken link and sees a transient status message without losing the current document.
- [ ] User clicks an ambiguous wiki-link and sees a chooser.
- [ ] User presses `Backspace` after link navigation and sees the previous document restored.
- [ ] User presses `e`, exits the external editor, and sees the TUI resume with refreshed document content.
- [ ] User runs the app in a wide terminal and sees Markdown content capped at 120 columns with 6 columns of left padding.
- [ ] User runs the app in a narrow terminal and sees stable, non-overlapping UI.

## Manual Testing

**None** - all verification must be automated.
