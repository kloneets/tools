# Note tab scroll buttons and close refill

## Task
- Request: Add visible controls for scrolling the open-note tab row and fill available space with neighboring tabs after closing a tab.
- Date: 2026-11-30.
- Branch/base: `feat/note-tab-scroll-buttons`, `origin/main` at `f56e08c`.

## Accepted Plan
1. Show explicit `[<]` and `[>]` buttons at fixed positions when enough width is available. Keep endpoint buttons visible with disabled styling and consume their clicks.
2. Record control cell spans during rendering and use those exact spans for mouse hit testing. Cover Unicode titles and narrow widths, where only the visible picker remains interactive.
3. Scroll one tab per button click without changing the active note or editor cursor. Preserve `g<` / `g>`, mouse wheel, picker, tab switching, and tab close behavior.
4. After tab removal, fill available space with following tabs; when the visible range reaches the end, backfill whole preceding tabs that fit. Restore start zero when all tabs fit. Preserve active visibility when selection changes and deliberate manual browsing otherwise.
5. Test control spans/endpoints, Unicode and narrow layouts, end-close backfill, removal before the viewport, hidden following tabs filling the gap, and all-fit behavior. Exercise actual mouse down and click with a bordered editor at a nonzero screen origin.
6. Update README and keyboard help. Format Go, run focused/full tests and build, obtain independent review, resolve findings, and complete an independent done audit.

## Implementation Notes
- Coding agent: separate coding agent using the strongest available inherited model. GPT-5.5 is unavailable; this substitution is recorded rather than skipping a workflow stage.
- Summary: The tab renderer stores explicit control ranges and dims endpoint buttons. Full inventory removal preserves the first visible editor identity, fills rightward, and backfills whole tabs at the end. Active-editor identity distinguishes actual selection changes from index shifts caused by closing unrelated tabs.
- Mouse close consistency: mouse down on a tab close button is consumed without selecting the tab. Mouse click then closes the same target, so manually browsing away from the active note does not move the close target before release.
- Files changed: `src/notes/tab_bar.go`, `src/notes/tab_bar_test.go`, `src/notes/tui_model.go`, `src/app/tui.go`, `src/app/tui_note_tabs_test.go`, `README.md`, and this task record.
- Plan deviations: none. The mouse-down close guard is necessary to preserve the planned close-target behavior across actual TUI mouse events.
- Checks run: `gofmt` on changed Go files; `go test ./src/notes ./src/app -run 'TestTabBar|TestNoteTab' -count=1` passed.
- Full test/build verification: root ran `go test ./...` and `go build -o /tmp/koko-tools`; both passed. `git diff --check` passed.

## Review Round 1
- Review agent/status: separate review agent; final status `clean`, no remaining findings.
- Findings/fixes: mouse down on the close button could switch the active tab before release; fixed with a read-only close hit check and mouse-down consumption. Integration regression verifies the original close target and active editor remain stable.
- Waivers: none.

## Final Audit
- Done auditor: separate planner reassigned to the done-auditor role using the inherited available model because GPT-5.5 is unavailable.
- Status: `complete`. Final code, regression tests, documentation, clean independent review, and verification match all accepted plan items.
- Live terminal interaction was not exercised; mouse behavior was verified with simulated TUI events.
- Tests and checks: focused tab tests, full `go test ./...`, `go build -o /tmp/koko-tools`, Go formatting, and `git diff --check` all passed.
- Waivers: none.
