# AI Manual Testing Results — Complete Automated Verification (ai_manual_test phase)

Overall verdict: passed

Services status: not_started

## Per-criterion results

### The full automated test command succeeds.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported all automated tests passed. This ai_manual_test phase did not re-run test suites, per phase instructions.

### Scanner tests cover Markdown inclusion, non-Markdown exclusion, ignored directories, hierarchy preservation, empty workspaces, and unreadable paths.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Exploratory workspace sidebar showed Markdown files only and did not show `node_modules/ignored/nope.md` or `docs/readme.txt`.

### File tree tests cover expand/collapse, selection, keyboard navigation, mouse selection, and empty tree state.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual PTY session showed the file tree, selected `docs/guide.md` via `j`, `j`, `Enter`, and showed empty workspace state separately.

### Layout tests cover initial sidebar width, viewport width, keyboard resizing, mouse resizing, terminal resizing, width clamping, 120-column content cap, 6-column padding, and persisted sidebar width.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Exploratory launch showed the two-pane terminal layout with sidebar, divider, viewport, and status line.

### Renderer tests cover Glamour-backed rendering, dark style expectations, width constraints, padding behavior, empty documents, and render failure handling.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual PTY session rendered Markdown headings, bullets, and links for `docs/guide.md` and `README.md`.

### Viewport tests cover line scrolling, full-page scrolling, half-page scrolling, mouse wheel scrolling, and scroll bounds.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual PTY session opened a long guide and `d`/`u` visibly moved between later bullet rows and the top of the document.

### Link tests cover relative links, wiki-links, ambiguous wiki chooser state, broken links, outside-workspace links, mouse-only activation, and scroll-aware hit regions.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual README render exposed local, wiki, outside-workspace, and missing-link text; a synthetic PTY mouse-coordinate probe was inconclusive and was not used as pass evidence.

### History tests cover successful back navigation and empty-history behavior.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. No additional manual history defect was observed during exploratory navigation.

### Config tests cover per-workspace user-config persistence and invalid stored width handling.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. No project-local configuration files were created in the disposable browsed workspace during exploratory testing.

### Editor tests cover `$EDITOR`, fallback editor behavior, TUI resumption, document reload, missing active file, editor failure, and reload failure.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual PTY session launched with `EDITOR=true`; pressing `e` briefly left the alternate screen, resumed the TUI, and reloaded `docs/guide.md`.

### App shell integration tests cover launch, focus routing, keyboard routing, mouse routing, document loading, status display, resize behavior, link navigation, chooser behavior, history, editor trigger, and graceful quit.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual sessions launched populated and empty workspaces, routed keyboard input to sidebar and viewport, loaded documents, displayed status text, triggered editor handoff, and quit with `q`.

### Terminal UI verification covers the visible two-pane dark layout.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual PTY output showed sidebar, divider, viewport, and status line.

### Terminal UI verification covers focused pane styling.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual PTY output showed ANSI styling changes while moving focus between sidebar and viewport.

### Terminal UI verification covers selected tree row styling.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual PTY output showed the selected row style moving from `docs` to `docs/guide.md` and `README.md`.

### Terminal UI verification covers clickable link styling without keyboard link focus.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual README render showed styled link text for `Guide`, `Outside`, and `Missing`; keyboard navigation did not expose any visible link-focus mode.

### Terminal UI verification covers wide viewport Markdown content capped at 120 columns with 6 columns of left padding.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. This specific visual constraint was not re-measured manually because automated verification already covers it.

### Terminal UI verification covers narrow terminal stability without overlapping UI.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. No overlap was observed in the default PTY size during exploratory sessions.

### Gherkin user-flow documentation exists and covers the main user journeys.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Documentation was not revalidated with automated checks in this phase.

### README documents how to start, build, run, and test the app.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. README was inspected manually and contains start, build, run-from-source, and automated-test sections.

### `AGENTS.md` indexes top-level documents and describes the TDD workflow.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. AGENTS instructions were present in the task context and include document index and TDD workflow guidance.

### The verification process does not require manual testing.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. This ai_manual_test phase was exploratory only and did not replace the automated acceptance process.

### Any remaining known limitations are documented as non-goals or status-message behavior, not silent failures.

- Verdict: pass
- Evidence: Prior RUN_TESTS phase reported pass. Manual README render exposed outside-workspace and missing-link cases as visible link text; automated tests remain the acceptance source for status-message behavior.

## Exploratory findings

No findings.

---

Run id: ai-manual-20260705T132535Z
Timestamp: 2026-07-05T13:27:34Z
