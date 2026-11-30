# Note tab drag placeholder

## Task
- Request: Show a visual placeholder and insertion position while dragging open note tabs.
- Date: 2026-11-30.
- Branch/base: `feat/note-tab-drag-placeholder`, `origin/main` at `787d2d3`.

## Accepted Plan
1. Store transient source and target editor pointers on the workspace; preview must not reorder tabs, select notes, modify buffers, or persist session state.
2. Begin preview only after mouse movement. Dim the source tab. On a different valid target, replace that target's visible tab cells with a highlighted dashed placeholder of exactly the same width. Put a vertical marker at the left edge when moving left (insert before the hovered tab), or at the right edge when moving right (insert after it), matching final-index `MoveTab` behavior.
3. Preserve layout and all renderer-backed tab/title/close/control hits, including Unicode, truncation, and scrolling. Self or invalid hover dims only the source; picker-only layouts show no ghost.
4. Update preview on every moved event. Hovering a scroll control scrolls normally and clears the target. Leaving the row clears the target and repaints.
5. Clear the original gesture workspace's preview on every completion or cancellation: valid/no-op/invalid drops, native buttonless release moves, keyboard and buffered Escape, a fresh mouse down, context/workspace/geometry changes, or source removal. Invalid release and cancellation must repaint without recursive refresh.
6. Test renderer dimensions/hits, directional markers, unchanged editor/order/selection/settings during preview, and actual gesture lifecycle cleanup. Include real widget repaint assertions without manually rendering between events.
7. Update README and help, format Go, run focused/full tests and build, obtain independent review, fix findings, and perform an independent completion audit.

## Implementation Notes
- Coding agent: separate coding agent using the strongest available inherited model. GPT-5.5 is unavailable; this model substitution is recorded rather than omitting a workflow stage.
- Preview source/target pointers live in workspace tab-bar state. Rendering decorates the existing cells without changing geometry, hit ranges, or tab order. Invalid/stale pointers are discarded safely.
- Gesture cancellation clears the originating workspace, including after the app switches to another workspace. Cancellation returns a change flag so buffered keyboard input can repaint immediately, while validation called inside refresh never recursively refreshes.
- Every moved event refreshes the source/target decoration, even outside the row. All release paths clear preview and repaint, including invalid and no-op drops.
- Files: `src/notes/tab_bar.go`, `src/notes/tab_drag_preview_test.go`, `src/notes/tui_model.go`, `src/app/tui_note_tab_drag.go`, `src/app/tui_note_tab_drag_test.go`, `src/app/tui.go`, `README.md`, and this record.
- Plan deviations: none.

## Verification
- `gofmt` on changed Go files: passed.
- `go test ./src/notes ./src/app -run 'TestTabDragPreview|TestNoteTabDrag' -count=1`: passed.
- Renderer tests cover unchanged hit geometry, Unicode, actual title truncation, marker direction, source-only decoration, picker-only layout, source invalidation, editor snapshots, and unchanged persisted settings bytes.
- Actual gesture tests cover original-workspace cleanup, context cancellation, hover controls, native shared-event release, self-hover, leaving the row, and source/target clearing. A real editor widget regression checks held-move repaint, outside-row target clearing, invalid-release source clearing, and immediate buffered Escape repaint without manual rendering between events.
- Root verified `go test ./...`, `go build -o /tmp/koko-tools`, and `git diff --check`: all passed.
- No live interactive terminal session was exercised; mouse behavior is verified through actual app event routing and widget rendering tests.

## Review
- Separate reviewer: initial production review clean. Recommended test gaps for actual truncation and widget repaint have been covered.
- Final review status: `clean`. Independent reviewer confirmed all fixes and focused tests; no findings or waivers.
- Waivers: none.

## Final Audit
- Done auditor: separate planner reassigned to the done-auditor role, using the inherited available model as fallback for unavailable GPT-5.5.
- Status: `complete`. Accepted plan, final code, regression tests, documentation, verification, and clean review checked; no incomplete items.
- Waivers: none.
