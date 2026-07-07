# Requirements

## Problem Statement

Developers often need to read project Markdown documentation while staying inside their terminal workflow. Opening a full IDE, browser, or GUI notes app adds friction, breaks focus, and complicates terminal pane layouts that are already handled well by iTerm2, Terminal, and tmux.

`mdician` solves this by providing a lightweight, keyboard-centric terminal Markdown browser for developer workspaces. It lets users browse Markdown files, render them cleanly in a dark terminal UI, navigate local document links with the mouse, resize the reading layout, and edit the active Markdown file inline.

## Success Criteria

- [ ] A user can launch `mdician` against a workspace directory from the terminal.
- [ ] The app displays a two-column terminal UI with a Markdown file tree on the left and a rendered Markdown viewport on the right.
- [ ] The file tree includes `.md` and `.markdown` files only.
- [ ] The file tree ignores heavy or irrelevant directories including `.git`, `node_modules`, `.build`, `dist`, and `vendor`.
- [ ] The sidebar starts at 30 terminal columns wide and the viewport uses the remaining terminal width.
- [ ] The sidebar can be resized by dragging the divider with the mouse.
- [ ] The sidebar can be resized with `Shift+Left` and `Shift+Right`.
- [ ] The selected sidebar width is remembered per workspace in the user config directory.
- [ ] Rendered Markdown wraps at no more than 120 content columns.
- [ ] Rendered content starts one space after the line-number gutter.
- [ ] The UI uses a compact dark theme with clear sidebar selection, active pane, clickable link, and divider styling.
- [ ] `Tab` switches keyboard focus between the sidebar and viewport.
- [ ] Mouse clicks set focus to the clicked pane.
- [ ] Rendered Markdown shows line numbers in the viewport with a simple gutter and no divider pipe.
- [ ] Clicking any rendered viewport line number copies `path/from/workspace.md:line: text` to the clipboard and briefly highlights the copied row.
- [ ] Arrow keys are first-class navigation controls.
- [ ] `j` and `k` work as aliases for down and up navigation.
- [ ] In the sidebar, `Left` selects parent folders and collapses expanded folders while `Right` expands folders and moves into the first child folder.
- [ ] In the sidebar, `Enter` opens a file or toggles a folder.
- [ ] In the sidebar, mouse double-click opens a folder.
- [ ] In the viewport, `Up` and `Down` scroll by line.
- [ ] In the viewport, `PageUp` and `PageDown` scroll by full page.
- [ ] In the viewport, `u` and `d` scroll by half page.
- [ ] Mouse wheel scrolling works in the rendered Markdown viewport.
- [ ] Relative Markdown links can be activated by mouse click when they resolve to Markdown files inside the workspace.
- [ ] Obsidian-style wiki-links can be activated by mouse click when they resolve to Markdown files inside the workspace.
- [ ] Ambiguous wiki-links show a chooser rather than silently selecting one destination.
- [ ] Broken, unsupported, or outside-workspace links show a transient status message and leave the current document open.
- [ ] Document links are not keyboard-focusable and cannot be activated by keyboard.
- [ ] `Backspace` navigates back through document history.
- [ ] `Shift+R` rescans the workspace file listing, preserves the current sidebar selection when the selected row still exists, and reloads the active document from disk when it still exists.
- [ ] Pressing `e` opens the active Markdown file in the user's `$EDITOR`.
- [ ] Pressing `e` enters inline edit mode for the active Markdown file.
- [ ] Pressing `Esc` in edit mode exits and discards unsaved edits.
- [ ] Pressing `Ctrl+S` in edit mode saves the active file.
- [ ] Pressing terminal-forwarded `Cmd+S` in edit mode also saves the active file.
- [ ] Edit mode clearly indicates whether the buffer is saved or modified.
- [ ] `q` and `Ctrl+C` gracefully quit the app.
- [ ] If a workspace has no Markdown files, the app stays open and shows an empty state message.
- [ ] Launching into a workspace does not require automatically opening a startup document.
- [ ] Non-fatal errors, including file read errors and unresolved links, are shown as status messages.

## Constraints

- The implementation targets macOS terminal environments, especially iTerm2, Terminal, and tmux panes.
- The app should use Go and the latest Charmbracelet v2 package APIs where available.
- Bubble Tea should provide the terminal application model and event loop.
- Lip Gloss and related Charmbracelet components may be used for layout and styling.
- Glamour should provide high-quality terminal Markdown rendering.
- Glow is not required as a dependency; it is only a visual quality reference if useful.
- Markdown link extraction and resolution must be modeled separately from rendered ANSI output so mouse link activation is reliable enough for the custom viewport.
- Workspace browsing is limited to Markdown documents, not source code or arbitrary files.
- Widths are measured in terminal character columns, not percentages, except for informal initial layout descriptions.
- The app should not write project-local configuration files into the workspace.
- Per-workspace layout settings should be stored under the user config directory.
- Outside-workspace link navigation is unsupported.

## Non-Goals

- `mdician` is not a general-purpose code editor.
- `mdician` will not parse source code, build ASTs, index code, or provide code search.
- `mdician` will not browse non-Markdown files.
- `mdician` will not act as a terminal window manager.
- `mdician` will not manage iTerm2, Terminal, or tmux panes.
- `mdician` will not shell out to Glow for rendering.
- `mdician` will not embed Glow's full viewer UI.
- `mdician` will not support keyboard traversal or keyboard activation of document links.
- `mdician` will not open links outside the workspace root.
- `mdician` will not require a startup document or last-opened-file restoration for the initial version.
