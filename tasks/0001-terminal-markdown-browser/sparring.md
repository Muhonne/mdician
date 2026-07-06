# What We're Building

`mdician` is a macOS-oriented terminal markdown browser for developer workspaces. It should run inside iTerm2, Terminal, and tmux, using Go with the latest Charmbracelet v2 package APIs where available: Bubble Tea for the TUI, Bubbles/Lip Gloss for components/layout/styling, and Glamour for high-quality terminal Markdown rendering.

## Current Scope

The app is a keyboard-centric Markdown reader, not a code editor, IDE, code indexer, or terminal window manager. It scopes itself to a workspace directory supplied by CLI argument, walks that directory for Markdown files only, and ignores heavy or irrelevant folders such as `.git`, `node_modules`, `.build`, `dist`, and `vendor`.

The Markdown scanner should include `.md` and `.markdown` files.

## Primary User Experience

The main screen is a two-column TUI:

- Left: a filtered Markdown file tree, initially 30 terminal columns wide.
- Right: a rendered Markdown viewport using the remaining available terminal width.

The two columns are resizable rather than permanently fixed. Users can resize by dragging the vertical divider with the mouse and with `Shift+Left` / `Shift+Right` keyboard commands. The layout responds to terminal resize events by recalculating safe widths, preserving the user-selected sidebar width where possible, and treating widths as fixed terminal character columns, not percentages. The selected sidebar width is remembered per workspace between launches in the user config directory.

The viewport takes the remaining space after the sidebar and divider. Rendered Markdown content should wrap at the smaller of the available viewport content width and 120 columns, so very wide terminals do not produce overly long Markdown lines. Line-numbered rendered text should start one space after the gutter.

There is no required automatic startup document. When launching into a workspace, mdician can start with the tree active and no document selected until the user selects a file. If the workspace contains no Markdown files, mdician should stay open and show an empty state message rather than exiting with an error or rendering a blank UI.

Users can navigate the file tree with arrow keys as the primary controls, with `j`/`k` also supported as Vim-style aliases. Users can expand/collapse directories, walk up to parent folders with `Left`, walk down into child folders with `Right`, select files with `Enter`, and use mouse clicks where supported. The rendered document can be scrolled with arrow keys, PageUp/PageDown, `u`/`d`, and mouse wheel. Document links are activated by mouse click only; there is no keyboard traversal or focus state for links.

Keyboard focus is explicit: `Tab` switches focus between the sidebar and viewport, and mouse clicks also set focus to the clicked pane. The focused pane should be visually distinguishable. When the sidebar is focused, Up/Down and `j`/`k` move the tree cursor, Left selects parent folders or collapses expanded folders, Right expands folders or selects the first child folder, and `Enter` opens files or toggles directories. When the viewport is focused, Up/Down scroll by line, PageUp/PageDown scroll by full page, and `u`/`d` scroll by half page.

## UI Layout And Theme

The UI should be dark, terminal-native, and compact rather than decorative. The palette is dominated by deep grays, rich blacks, and muted neon accent colors for readable headers and active elements. ANSI 256-color or TrueColor output should be used where the terminal supports it, while still degrading legibly in ordinary terminal color modes.

The two columns are separated by a subtle vertical border line using `│`. The divider participates in resizing: mouse press/drag on the divider adjusts the sidebar width, and `Shift+Left` / `Shift+Right` provide the same capability for terminal setups where mouse drag is unreliable or disabled. The file tree selection must be obvious through background inversion, strong contrast, or distinct accent coloring. Clickable links in the viewport should be visually distinguishable, but they are not keyboard-focusable.

## Key Commands

| Keybind | Action |
| --- | --- |
| `Tab` | Switch keyboard focus between file tree and rendered viewport |
| `Up` / `Down` | Primary up/down navigation in the focused pane |
| `Left` / `Right` | Walk up/collapse or expand/walk into folders in the sidebar tree |
| `Shift+Left` / `Shift+Right` | Decrease/increase sidebar width while respecting minimum pane widths |
| `j` / `k` | Vim-style aliases for down/up navigation |
| `PageUp` / `PageDown` | Scroll the rendered viewport by full page |
| `u` / `d` | Scroll the rendered viewport by half page |
| `Enter` | Expand folder or open file in the sidebar tree |
| Mouse click | Set pane focus, open clicked file in the tree, drag divider, or activate clicked document link |
| `Backspace` | Go back to the previous document in history |
| `e` | Open the active Markdown file in the default `$EDITOR` |
| `q` / `Ctrl+C` | Gracefully quit `mdician` |

## Runtime Architecture

The supplied architecture is:

```text
Terminal Session
(iTerm2 shard / tmux pane / Terminal window)
        |
        v
mdician CLI Binary
        |
        +--> Left Sidebar: File Tree Widget
        |      - Includes .md and .markdown files only
        |      - Excludes heavy directories such as node_modules, .git, .build, dist, vendor
        |
        +--> Right Viewport: Rendered Content
               - Uses Glamour for ANSI dark Markdown rendering

Bubble Tea MVU Event Loop
- Captures keyboard navigation
- Captures mouse clicks and mouse wheel scrolling
- Dispatches tree selection, viewport scrolling, link traversal, history navigation, and edit-mode events
```

The architecture should be expanded into concrete internal packages or modules so the implementation remains testable:

- `cmd/mdician`: CLI entrypoint, argument parsing, program startup.
- Workspace scanner: walks the root, applies ignore rules, returns a Markdown-only tree for `.md` and `.markdown` files.
- File tree model: expand/collapse state, cursor, selection, mouse hit testing.
- Document loader: reads files, tracks current document, reloads after editing.
- Markdown renderer: renders with Glamour using a cohesive dark style, capped at 120 content columns with one-space line-number gutter spacing.
- Link extractor/resolver: extracts Markdown and wiki-links, resolves them relative to the current file/workspace, and provides mouse hit regions for visible links.
- Wiki-link chooser: shown when a wiki-link matches multiple Markdown files.
- Viewport model: owns scroll state, rendered content, mouse wheel behavior, keyboard paging, and click-to-link activation.
- Layout model: tracks terminal size, sidebar width, divider position, 30-column initial sidebar width, Markdown content width cap, gutter spacing, drag state, keyboard resize state, and per-workspace persistence.
- History stack: records document navigation and supports Backspace.
- Inline editor: edits the active Markdown file in place, supports discard and save, and reports saved or modified state.
- Status model: shows transient messages for broken links, unsupported outside-workspace links, file read errors, and other non-fatal actions.

## Navigation

The renderer should support relative Markdown document links and Obsidian-style wiki-links. Link destinations should open within the TUI only when activated by mouse click. There is no keyboard link focus or keyboard link activation. Backspace should return to the previous document through a lightweight history stack.

When a Markdown link or wiki-link cannot be resolved, mdician should show a transient status message and keep the current document open. Outside-workspace link navigation is out of scope and should be handled as unsupported/unresolved with a status message rather than opening files outside the workspace root.

When an Obsidian-style wiki-link matches multiple Markdown files, mdician should show a chooser rather than picking silently.

Important implementation concern: Glamour renders Markdown to styled ANSI text but should not be assumed to provide a DOM/link-coordinate model for mdician's custom viewport. The implementation should parse Markdown separately, likely with Goldmark or a similar Go Markdown parser, to build a link registry. Because links are mouse-only, the implementation can focus on visible click hit regions rather than keyboard focus traversal.

## Rendering Decision

The product requirement is attractive, high-fidelity Markdown rendering inside mdician. Glow is not required as a dependency if Glamour alone achieves that. Glow can remain a visual reference for quality, but the implementation should not shell out to Glow or embed Glow's full viewer unless a concrete reusable package benefit is identified during specification.

## Editing Escape Hatch

Pressing `e` enters inline edit mode for the current Markdown file. `Esc` leaves edit mode and discards unsaved changes. `Ctrl+S` saves the edit buffer, and terminal-forwarded `Cmd+S` should do the same when the terminal provides that key event.

## Configuration

Per-workspace layout settings, including remembered sidebar width, should be stored under the user config directory rather than writing project-local files into the workspace.

## Technical Notes From Research

- Bubble Tea receives key events needed for the inline edit mode, subject to the terminal forwarding modifier combinations such as `Cmd+S`.
- Bubbles viewport supports width/height configuration, mouse wheel scrolling, soft wrapping, and pager-like behavior.
- Glamour supports terminal Markdown rendering with dark styles and configurable word wrapping.
- Glow is Charmbracelet's terminal Markdown reader and uses Glamour for Markdown-to-ANSI rendering, but the clarified requirement does not require Glow itself.
- Goldmark exposes an AST with link nodes, which is useful for extracting Markdown links independently from Glamour-rendered ANSI output.

## Repository Context

The current `/Users/mattias/hobby/mdician` directory is empty and is not a git repository yet. There is no existing implementation, module structure, or test harness to preserve.
