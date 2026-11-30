# Reorder open note tabs

## Task
- Request: Reorder open note tabs using both keyboard shortcuts and mouse drag-and-drop.
- Date: 2026-11-30.
- Branch/base: `feat/reorder-note-tabs`, `origin/main` at `9b8842f`.

## Accepted Plan
1. Add normal-mode `gH` / `gL` to move the active tab left/right by one final index, with no-op boundaries. Preserve `g<`, `g>`, `gN`, and insert-mode literal text.
2. Add `Workspace.MoveTab(from, to)`. Validate indices, move existing editor pointers, preserve active and last-accessed identities and all editor contents/state, refresh sidebar order, reveal the active tab, and immediately persist only local session order via `persistSession`.
3. Add renderer-backed title-cell hit testing that excludes close buttons, controls, brackets, separators, and unrendered cells, using cell widths for Unicode labels.
4. Keep tab dragging separate from editor text selection. Capture source editor identity on mouse down without selecting it. A simple click selects normally; dragging leaves the active editor unchanged until a valid drop, which uses final-index `MoveTab`.
5. Hovering `[<]` / `[>]` scrolls one tab per move event without reordering. Releasing over an invalid cell or outside the row cancels. Consume release-associated clicks/double-clicks; a fresh down resets suppression.
6. Cancel pending gestures on keyboard input, view/help/picker/modal/browser changes, geometry changes, workspace replacement, or source removal.
7. Test pointer identity/state preservation, boundaries, local persistence/restoration without saving note contents, keyboard routing, Unicode and bordered/nonzero-origin mouse hits, hover scrolling, invalid drops, click suppression, context cancellation, and real tview release action ordering.
8. Update README, contextual help, and keyboard overlay. Format Go, run focused/full tests and build, obtain independent review, fix findings, and perform an independent final audit.

## Implementation Notes
- Coding agent: separate coding agent using the strongest available inherited model. GPT-5.5 is unavailable; this substitution is recorded rather than skipping the workflow stage.
- Implementation: `MoveTab` moves editor pointers and remaps active/last-accessed identities without modifying editor buffers or saving note contents. Title hits use renderer-recorded cell ranges. The app keeps a separate source-pointer gesture with context checks, hover scrolling, and consumed release events.
- Files: `src/notes/tab_bar.go`, `src/notes/tab_reorder_test.go`, `src/notes/tui_model.go`, `src/app/tui.go`, `src/app/tui_note_tabs.go`, `src/app/tui_note_tab_drag.go`, `src/app/tui_note_tab_drag_test.go`, `README.md`, and this record.
- Plan deviations: none.
- Checks: `gofmt` on changed Go files; focused `go test ./src/notes ./src/app -run 'TestMoveTab|TestTabLabel|TestNoteTabDrag|TestNoteTabReorder|TestNoteTabMouse|TestNoteTabClose|TestNoteTabScroll' -count=1` passed. Root verified `go test ./...`, `go build -o /tmp/koko-tools`, and `git diff --check`; all passed.

## Review Round 1
- Root finding: cancelling only after decoded input left the gesture alive during an Escape/CSI ambiguity buffer, permitting a drop before keyboard cancellation.
- Fix: cancel immediately at the beginning of `captureInput`, before sequence buffering, while retaining cancellation for directly routed decoded events. Regression covers an Escape prefix before release.
- Reviewer finding: tview reuses one mouse event across actions. A native release at changed coordinates emits `MouseMove(ButtonNone)` before `MouseLeftUp`; consuming the move passes nil to Up, preventing a drop if completion happens only on Up.
- Fix: finish an active gesture on buttonless MouseMove using the same release logic. Regression reproduces the shared pointer, passing the consumed/nil result from MouseMove into MouseLeftUp and checking successful commit.
- Waivers: none.
- Final independent review status: `clean`, with no remaining findings.

## Final Audit
- Done auditor: separate planner reassigned to the done-auditor role with the inherited available model as fallback for unavailable GPT-5.5.
- Status: `complete`. Accepted plan, final implementation, regression tests, clean review, and verification checked; no incomplete items.
- Live terminal interaction was not exercised; native mouse ordering was verified through simulated TUI events.
- Tests and checks: focused/full tests, build, formatting, and whitespace checks passed.
- Waivers: none.
