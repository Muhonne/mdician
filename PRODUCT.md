# Product

`mdician` is a terminal Markdown browser for developer workspaces. It is built
for reading project documentation without leaving a terminal pane.

For setup, build, run, and test commands, see `README.md`.

## Core Experience

- Open a workspace and browse only Markdown files with `.md` or `.markdown`
  extensions.
- Use a two-pane terminal UI: file tree on the left, rendered Markdown on the
  right.
- Start with the tree focused and no required startup document.
- Stay open with an empty state when the workspace contains no Markdown files.

## Workspace Rules

- The launch directory or explicit CLI argument is the workspace boundary.
- The file tree ignores `.git`, `node_modules`, `.build`, `dist`, and `vendor`.
- Links outside the workspace are not opened.
- App configuration is stored under the user config directory, not in the
  browsed workspace.

## Reading

- Markdown is rendered with terminal styling through Glamour.
- Rendered content wraps at a maximum of 120 content columns.
- Line-numbered content starts one space after the gutter.
- The viewport scrolls by line, half page, full page, and mouse wheel.

## File Tree

- `Up` / `Down` move selection.
- `j` / `k` also move selection.
- `Right` expands a collapsed folder or moves into the first child folder.
- `Left` collapses an expanded folder or moves to its parent folder.
- `Enter` opens a file or toggles a folder.
- Mouse clicks select files and folders.
- Mouse double-click opens a folder.

## Links And History

- Relative Markdown links open by mouse click when they resolve inside the
  workspace.
- Wiki-style links open by mouse click when they resolve to Markdown files.
- Ambiguous wiki links show a chooser.
- Broken, unsupported, or outside-workspace links leave the current document
  open and show a status message.
- `Backspace` returns to the previous document in history.
- Document links are mouse-only; keyboard link activation is intentionally not
  supported.

## Line References

- Rendered documents show a line-number gutter with a leading space and no
  divider pipe.
- Clicking any rendered line number copies `path/from/workspace.md:line: text`
  to the clipboard.
- The copied row briefly flashes with a light background.
- The copied path is relative to the workspace root.

## Editing And Refresh

- `e` enters inline edit mode for the active Markdown file.
- Edit mode shows raw Markdown text with line numbers and a visible cursor.
- The status line shows `Editing: saved` or `Editing: modified`.
- `Esc` leaves edit mode and discards unsaved changes.
- `Ctrl+S` saves the edit buffer; `Cmd+S` also works when the terminal forwards
  that key to the app.
- `Shift+R` rescans the workspace, refreshes the file listing, refreshes search
  and link resolution state, and reloads the active document if it still exists.
- `Shift+R` keeps the current sidebar selection when the selected row still
  exists after the rescan.

## Layout

- The sidebar starts at 30 terminal columns.
- `Shift+Left` and `Shift+Right` resize the sidebar.
- Dragging the divider with the mouse also resizes the sidebar.
- Sidebar width is persisted per workspace.

## Non-Goals

- It does not browse non-Markdown files.
- It does not index source code.
- It does not manage terminal windows or panes.
- It does not shell out to Glow for rendering.
