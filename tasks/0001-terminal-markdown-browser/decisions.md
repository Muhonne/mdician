# Decisions

## Use Go with Bubble Tea, Lip Gloss, and Glamour for high-quality terminal Markdown rendering.

The clarified requirement is nice Markdown rendering, not Glow specifically. Glamour directly provides the ANSI Markdown rendering capability; Glow can be ignored unless a specific reusable helper proves useful.

## Treat mdician as a Markdown reader with a focused inline editor for quick Markdown changes.

This keeps the main experience focused on rendered document browsing while allowing direct edits without leaving the TUI.

## Start from an empty repository with no existing architecture to preserve.

Repository inspection found no files and no `.git` metadata under `/Users/mattias/hobby/mdician`.

## Use a two-pane terminal architecture: left Markdown file tree, right rendered Markdown viewport, both controlled by a Bubble Tea MVU event loop.

The supplied architecture sketch defines the terminal-hosted mdician binary with sidebar and viewport components receiving keyboard and mouse events through Bubble Tea.

## Use a dark terminal theme with deep grays, rich blacks, muted neon accents, subtle vertical separator, and clear selection/focus highlighting.

The PRD explicitly requires dark ANSI/TrueColor styling, a `│` column divider, and high-contrast highlights for selected files and focused links.

## Support arrow keys as first-class navigation controls, with `j`/`k` as additional Vim-style aliases; support `Enter` for sidebar open/toggle, mouse click for file opening, document-link activation, and line reference copying, `Backspace` for history, `Shift+R` for manual workspace refresh, `e` for inline edit, `Esc` to discard edits, `Ctrl+S`/terminal-forwarded `Cmd+S` to save edits, and `q`/`Ctrl+C` to quit.

The user clarified that links should not be keyboard-focusable and only clicks should activate links, so `Enter` should not be specified as a document-link action.

## tab to switch and mouse click to select

How should keyboard focus switch between the file tree and rendered viewport?

## Arrow keys are first-class controls across the app; `j`/`k` remain supported convenience aliases.

The user explicitly clarified that arrow keys are the common navigation method and asked to add full support.

## Left selects parents and collapses; Right expands and selects child folders

How should Left/Right arrows behave in the sidebar tree?

## Mouse drag divider plus keyboard

How should users resize the two columns?

## Remember per workspace

Should mdician remember the resized sidebar width between launches?

## Do not require Glow; use Glamour directly if it delivers the desired rendered Markdown quality.

The user clarified that Glow is not the actual requirement. The requirement is attractive Markdown rendering, and Glow is unnecessary if Glamour achieves that directly.

## All we need is the nice md rendering, if that is achieved with glamour only then there's no need for Glow.

How deeply should mdician integrate Charmbracelet Glow?

## Shift+Left / Shift+Right

Which keyboard shortcuts should resize the sidebar?

## they shouldn't, only click should work with links

How should keyboard users move focus between links in the rendered viewport?

## Show status message only

What should happen when a Markdown or wiki link cannot be resolved?

## Empty state message

What should mdician show when the workspace contains no Markdown files?

## User config dir

Where should per-workspace layout settings be stored?

## Document links are activated by mouse click only; there is no keyboard focus traversal for links.

The user explicitly answered that keyboard users should not move focus between links and that only click should work with links.

## Half page

How much should `u` / `d` scroll in the viewport?

## Use `u` / `d` for half-page viewport scrolling.

The user selected half-page behavior for the viewport paging aliases.

## Minimum pane widths are measured in terminal character columns, not percentages.

The user asked for clarification; an ASCII string such as `IMPLEMENTATION_LOG_TEST` has one terminal column per character, so its 23 characters occupy 23 columns.

## Use a 30-column sidebar width; the viewport takes the remaining width, rendered Markdown content is capped at 120 columns, and line-numbered content starts one space after the gutter.

The user superseded the earlier 40-column sidebar with a 30-column sidebar, then tightened the line-numbered viewport so rendered text starts one space after the number.

## One-space line-number gutter gap, and make the sidebar 30 chars wide

When the viewport shows line numbers, rendered text should start one space after the number.

## When Markdown content is capped below viewport width, keep the line-number gutter tight.

The current line-numbered viewport should not add wide-viewport padding between the line number and rendered text; one separating space is enough.

## Target the latest Charmbracelet v2 package APIs for Bubble Tea/Bubbles/Lip Gloss/Glamour where available.

The user selected latest versions.

## When a wiki-link resolves to multiple Markdown files, show a chooser rather than picking silently.

The user accepted the wiki-link recommendation as fine.

## Do not require an automatic startup document; mdician can start with the tree active until the user selects a file.

The user said there is no need for a startup-document behavior.

## Include `.md` and `.markdown` files in the Markdown scanner.

The user accepted the recommended extension set.

## Do not support navigating outside the workspace root; outside-root links should be handled as unsupported/unresolved with a status message.

The user said no special link-root-boundary behavior is needed, so the implementation should avoid extra outside-workspace navigation support.
