package app

import (
	"github.com/gdamore/tcell/v2"
	"github.com/kloneets/tools/src/notes"
	"github.com/rivo/tview"
)

// Tab gestures are independent of editor text selection and hold editor identity
// rather than an index that can change while the tab viewport scrolls.
type noteTabGesture struct {
	source    *notes.Editor
	workspace *notes.Workspace
	x, y      int
	rect      [4]int
	moved     bool
	suppress  bool
}

func (a *terminalApp) cancelNoteTabGesture() {
	if a.noteTabGesture.source != nil {
		a.noteTabGesture = noteTabGesture{suppress: true}
	}
}

func (a *terminalApp) noteTabGestureContext() bool {
	if a.view != viewNotes || a.notes == nil || a.editor == nil || a.showHelp || a.shuttingDown || a.noteTabsList != nil || a.notes.SidebarBrowsing {
		return false
	}
	if a.pagesRoot != nil {
		front, _ := a.pagesRoot.GetFrontPage()
		if front != "" && front != "main" {
			return false
		}
	}
	return true
}

func (a *terminalApp) noteTabSourceIndex() int {
	for index, tab := range a.notes.Tabs {
		if tab == a.noteTabGesture.source {
			return index
		}
	}
	return -1
}

func (a *terminalApp) validateNoteTabGesture() {
	g := &a.noteTabGesture
	if g.source == nil {
		return
	}
	if !a.noteTabGestureContext() || a.notes != g.workspace {
		a.cancelNoteTabGesture()
		return
	}
	x, y, width, height := a.editor.GetInnerRect()
	if g.rect != [4]int{x, y, width, height} || a.noteTabSourceIndex() < 0 {
		a.cancelNoteTabGesture()
	}
}

func (a *terminalApp) handleNoteTabGesture(event *tcell.EventMouse, action tview.MouseAction) bool {
	a.validateNoteTabGesture()
	if action == tview.MouseLeftDown {
		a.cancelNoteTabGesture()
		a.noteTabGesture = noteTabGesture{}
		if !a.noteTabGestureContext() {
			return false
		}
		x, y := event.Position()
		ex, ey, width, height := a.editor.GetInnerRect()
		if y != ey || x < ex || x >= ex+width {
			return false
		}
		index, ok := a.notes.TabLabelIndexAtColumn(x - ex)
		if !ok {
			return false
		}
		a.noteTabGesture = noteTabGesture{source: a.notes.Tabs[index], workspace: a.notes, x: x, y: y, rect: [4]int{ex, ey, width, height}}
		a.notesMouseDragging, a.notesMouseMoved = false, false
		return true
	}
	g := &a.noteTabGesture
	if g.source == nil {
		return g.suppress && (action == tview.MouseLeftUp || action == tview.MouseLeftClick || action == tview.MouseLeftDoubleClick)
	}
	x, y := event.Position()
	if x != g.x || y != g.y {
		g.moved = true
	}
	ex, ey, width, _ := a.editor.GetInnerRect()
	onRow := y == ey && x >= ex && x < ex+width
	// tview shares one event across actions from a native mouse report. A
	// release at changed coordinates emits Move(ButtonNone) before LeftUp;
	// consuming that move makes the subsequent Up nil, so finish here.
	if action == tview.MouseMove && event.Buttons()&tcell.Button1 == 0 {
		action = tview.MouseLeftUp
	}
	switch action {
	case tview.MouseMove:
		if g.moved && onRow {
			switch a.notes.TabBarControlAtColumn(x - ex) {
			case "previous":
				a.notes.ScrollTabs(-1)
			case "next":
				a.notes.ScrollTabs(1)
			}
			a.refresh()
		}
		return true
	case tview.MouseLeftUp, tview.MouseLeftClick, tview.MouseLeftDoubleClick:
		source, moved := a.noteTabSourceIndex(), g.moved
		target, valid := a.notes.TabLabelIndexAtColumn(x - ex)
		a.noteTabGesture = noteTabGesture{suppress: true}
		if onRow && valid && source >= 0 {
			if moved {
				a.notes.MoveTab(source, target)
			} else {
				a.notes.SelectTab(source)
			}
			a.refresh()
		}
		return true
	default:
		// No editor selection, wheel, or unrelated tab action may run mid-gesture.
		return true
	}
}
