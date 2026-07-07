# User Flows

These Gherkin-style scenarios describe the user-facing workflows expected for
`mdician`. They are documentation targets for implementation and automated
verification; they do not define implementation internals.

Feature: Terminal Markdown workspace browsing

Background:
  Given a macOS terminal environment such as iTerm2, Terminal, or tmux
  And `mdician` is available as a terminal command
  And the app scans only `.md` and `.markdown` files
  And the app ignores `.git`, `node_modules`, `.build`, `dist`, and `vendor`
  And document links are activated by mouse click only

Scenario: Launch into a workspace with Markdown files
  Given a workspace contains Markdown files
  When the user starts `mdician` with that workspace
  Then the app enters a compact dark terminal UI
  And the sidebar shows the Markdown file tree
  And the sidebar starts at 30 terminal columns wide
  And the viewport uses the remaining terminal width
  And no startup document is required to open automatically
  And keyboard focus starts in the file tree

Scenario: Launch into an empty workspace
  Given a workspace contains no `.md` or `.markdown` files
  When the user starts `mdician` with that workspace
  Then the app stays open
  And the sidebar has no Markdown files to show
  And the app shows an empty state message
  And the app does not exit as an error

Scenario: Navigate the file tree and open a Markdown file
  Given the app is open in a workspace with nested Markdown files
  And the file tree is focused
  When the user presses `Down` or `j`
  Then the tree selection moves down
  When the user presses `Up` or `k`
  Then the tree selection moves up
  When the user presses `Right` on a folder
  Then the folder expands
  When the user presses `Right` on an expanded folder with child folders
  Then the first child folder is selected
  When the user presses `Left` on a child file or collapsed child folder
  Then the parent folder is selected
  When the user presses `Left` on an expanded folder
  Then the folder collapses
  When the user presses `Enter` on a Markdown file
  Then the file opens in the rendered viewport

Scenario: Open a Markdown file with the mouse
  Given the app is open in a workspace with Markdown files
  When the user clicks a Markdown file in the sidebar
  Then focus moves to the sidebar
  And the clicked file opens in the rendered viewport

Scenario: Open a folder with the mouse
  Given the app is open in a workspace with collapsed Markdown folders
  When the user double-clicks a folder in the sidebar
  Then focus moves to the sidebar
  And the folder opens to show its children

Scenario: Copy a line reference from the rendered viewport
  Given a Markdown document is open
  And the rendered viewport shows line numbers
  When the user clicks a line number
  Then the app copies the workspace-relative path, line number, and line text
  And the copied text uses `path/from/workspace.md:line: text`
  And clicking a rendered line number past source line 100 also copies that line
  And the copied row briefly shows a light background

Scenario: Scroll rendered Markdown
  Given a long Markdown document is open
  And the viewport is focused
  When the user presses `Down`
  Then the viewport scrolls down by one line
  When the user presses `Up`
  Then the viewport scrolls up by one line
  When the user presses `PageDown`
  Then the viewport scrolls down by a full page
  When the user presses `PageUp`
  Then the viewport scrolls up by a full page
  When the user presses `d`
  Then the viewport scrolls down by a half page
  When the user presses `u`
  Then the viewport scrolls up by a half page
  When the user uses the mouse wheel over the viewport
  Then the rendered document scroll position changes

Scenario: Render Markdown in a wide viewport
  Given a Markdown document is open
  And the viewport is wider than the Markdown content cap
  When the document is rendered
  Then Markdown content wraps at no more than 120 content columns
  And the rendered text starts one space after the line-number gutter

Scenario: Resize the sidebar with the keyboard
  Given the app is open
  When the user presses `Shift+Right`
  Then the sidebar width increases within usable terminal limits
  And the viewport reflows to the remaining width
  When the user presses `Shift+Left`
  Then the sidebar width decreases within usable terminal limits
  And the viewport reflows to the remaining width

Scenario: Resize the sidebar with the mouse
  Given the app is open
  When the user drags the vertical divider
  Then the sidebar width follows the drag within usable terminal limits
  And the viewport reflows to the remaining width
  And the selected sidebar width is remembered for that workspace

Scenario: Restore per-workspace sidebar width
  Given the user resized the sidebar in a workspace
  And the sidebar width was saved under the user config directory
  When the user launches `mdician` for the same workspace again
  Then the saved sidebar width is restored when it fits the terminal
  And an invalid or oversized saved width is clamped to a usable value

Scenario: Activate a relative Markdown link by mouse click
  Given a Markdown document is open
  And the rendered document contains a relative link to another Markdown file inside the workspace
  When the user clicks the rendered link with the mouse
  Then the linked Markdown file opens in the viewport
  And the previous document is recorded in history

Scenario: Reject keyboard activation of document links
  Given a Markdown document with visible links is open
  When the user navigates with the keyboard
  Then document links do not receive keyboard focus
  And pressing `Enter` does not activate a document link in the viewport

Scenario: Activate an unambiguous wiki-link
  Given a Markdown document is open
  And the rendered document contains a wiki-link matching one Markdown file inside the workspace
  When the user clicks the rendered wiki-link with the mouse
  Then the matching Markdown file opens in the viewport
  And the previous document is recorded in history

Scenario: Choose a destination for an ambiguous wiki-link
  Given a Markdown document is open
  And the rendered document contains a wiki-link matching multiple Markdown files inside the workspace
  When the user clicks the rendered wiki-link with the mouse
  Then the app shows a chooser with the matching Markdown files
  When the user selects a destination from the chooser
  Then the selected Markdown file opens in the viewport
  And the previous document is recorded in history

Scenario: Cancel an ambiguous wiki-link chooser
  Given an ambiguous wiki-link chooser is visible
  When the user dismisses the chooser
  Then the current document remains open
  And no new history entry is recorded

Scenario: Show a status message for a broken link
  Given a Markdown document is open
  And the rendered document contains a link that does not resolve to a Markdown file
  When the user clicks the rendered link with the mouse
  Then the current document remains open
  And the app shows a transient status message

Scenario: Show a status message for an outside-workspace link
  Given a Markdown document is open
  And the rendered document contains a link outside the workspace root
  When the user clicks the rendered link with the mouse
  Then the current document remains open
  And the app treats the destination as unsupported
  And the app shows a transient status message

Scenario: Navigate back through document history
  Given the user opened a document
  And the user clicked an in-workspace document link
  And the linked document is currently open
  When the user presses `Backspace`
  Then the previous document opens again

Scenario: Press Backspace with empty history
  Given a document is open
  And no previous document exists in history
  When the user presses `Backspace`
  Then the current document remains open
  And the app remains stable

Scenario: Refresh workspace files manually
  Given the app is open in a workspace with Markdown files
  And a Markdown file has been added, removed, or changed on disk
  When the user presses `Shift+R`
  Then the sidebar reflects the current workspace Markdown files
  And the search index and document link resolver use the refreshed listing
  And the current sidebar selection is preserved when that row still exists
  And the active document is reloaded if it still exists

Scenario: Edit the active document inline
  Given a Markdown document is open
  When the user presses `e`
  Then the app shows raw Markdown edit mode for the active file
  And the status line indicates the edit buffer is saved
  When the user changes text
  Then the status line indicates the edit buffer is modified
  When the user presses `Ctrl+S`
  Then the active file is saved
  And the status line indicates the edit buffer is saved
  When the user changes text and presses `Esc`
  Then edit mode closes
  And the unsaved change is discarded

Scenario: Handle edit save failure
  Given a Markdown document is open
  And the app is in edit mode
  When the active file cannot be saved
  Then the app keeps running
  And edit mode remains open
  And the app shows a transient status message

Scenario: Quit gracefully with q
  Given the app is open
  When the user presses `q`
  Then `mdician` exits gracefully

Scenario: Quit gracefully with Ctrl+C
  Given the app is open
  When the user presses `Ctrl+C`
  Then `mdician` exits gracefully
