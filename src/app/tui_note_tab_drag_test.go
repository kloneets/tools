package app

import (
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/kloneets/tools/src/notes"
	"github.com/kloneets/tools/src/settings"
	"github.com/rivo/tview"
)

func dragTabsApp(t *testing.T, width int) *terminalApp {
	t.Helper()
	a := noteTabsTestApp(t)
	a.notes.Tabs = a.notes.Tabs[:4]
	for i, title := range []string{"First", "仕事", "Third", "Fourth"} {
		a.notes.Tabs[i].Title = title
		a.notes.Tabs[i].Path = filepath.Join(t.TempDir(), title+".md")
	}
	a.editor.SetBorder(true)
	a.editor.SetRect(9, 3, width+2, 12)
	a.notes.TabsText(width)
	return a
}

func dragTabColumn(t *testing.T, a *terminalApp, index int) int {
	t.Helper()
	_, _, width, _ := a.editor.GetInnerRect()
	a.notes.TabsText(width)
	for col := 0; col < width; col++ {
		if i, ok := a.notes.TabLabelIndexAtColumn(col); ok && i == index {
			return col
		}
	}
	t.Fatalf("tab %d not visible", index)
	return -1
}

func sendTabMouse(t *testing.T, a *terminalApp, col, row int, action tview.MouseAction) {
	t.Helper()
	ex, ey, width, _ := a.editor.GetInnerRect()
	event, _ := a.captureMouse(tcell.NewEventMouse(ex+col, ey+row, tcell.Button1, 0), action)
	if event != nil {
		t.Fatalf("tab gesture event %v not consumed", action)
	}
	a.notes.TabsText(width)
}

func TestNoteTabDragBothDirectionsPreservesActiveAndEditor(t *testing.T) {
	for _, pair := range [][2]int{{2, 0}, {0, 2}, {1, 3}, {3, 1}} {
		t.Run(string(rune('0'+pair[0])), func(t *testing.T) {
			a := dragTabsApp(t, 90)
			original := append([]*notes.Editor(nil), a.notes.Tabs...)
			a.notes.CurrentTab = 1
			active := a.notes.ActiveEditor()
			active.Cursor = 3
			a.notes.TabsText(90)
			from, to := dragTabColumn(t, a, pair[0]), dragTabColumn(t, a, pair[1])
			sendTabMouse(t, a, from, 0, tview.MouseLeftDown)
			if a.notes.ActiveEditor() != active {
				t.Fatal("down selected drag source")
			}
			sendTabMouse(t, a, to, 0, tview.MouseMove)
			if a.notes.Tabs[pair[0]] != original[pair[0]] {
				t.Fatal("drag mutated order before drop")
			}
			sendTabMouse(t, a, to, 0, tview.MouseLeftUp)
			if a.notes.Tabs[pair[1]] != original[pair[0]] || a.notes.ActiveEditor() != active || active.Cursor != 3 {
				t.Fatal("drop lost source/active identity")
			}
			sendTabMouse(t, a, to, 0, tview.MouseLeftClick)
			sendTabMouse(t, a, to, 0, tview.MouseLeftDoubleClick)
			if a.notes.ActiveEditor() != active || active.Cursor != 3 {
				t.Fatal("release-associated click leaked")
			}
			// A fresh mouse down must allow a normal click to select another tab.
			col := dragTabColumn(t, a, 0)
			want := a.notes.Tabs[0]
			sendTabMouse(t, a, col, 0, tview.MouseLeftDown)
			sendTabMouse(t, a, col, 0, tview.MouseLeftUp)
			if a.notes.ActiveEditor() != want {
				t.Fatal("new click remained suppressed")
			}
		})
	}
}

func TestNoteTabDragHoverScrollAndInvalidDrop(t *testing.T) {
	a := dragTabsApp(t, 30)
	source := a.notes.Tabs[0]
	sendTabMouse(t, a, dragTabColumn(t, a, 0), 0, tview.MouseLeftDown)
	next := noteTabControlColumn(t, a, "next")
	sendTabMouse(t, a, next, 0, tview.MouseMove)
	sendTabMouse(t, a, next, 0, tview.MouseMove)
	target := dragTabColumn(t, a, 2)
	if a.notes.Tabs[0] != source {
		t.Fatal("hover scroll reordered source")
	}
	sendTabMouse(t, a, target, 0, tview.MouseLeftUp)
	if a.notes.Tabs[2] != source {
		t.Fatal("drop after hover scroll used stale source index")
	}
	// Releasing over the close button, a control, or outside the row cancels.
	for _, invalid := range []string{"close", "control", "outside", "separator"} {
		t.Run(invalid, func(t *testing.T) {
			a := dragTabsApp(t, 90)
			before := append([]*notes.Editor(nil), a.notes.Tabs...)
			start := dragTabColumn(t, a, 0)
			sendTabMouse(t, a, start, 0, tview.MouseLeftDown)
			col, row := 0, 0
			switch invalid {
			case "close":
				for i := 0; i < 90; i++ {
					if a.notes.IsTabCloseAtColumn(i) {
						col = i
						break
					}
				}
			case "control":
				col = noteTabControlColumn(t, a, "next")
			case "outside":
				col, row = start, 2
			case "separator":
				col = 3
			}
			sendTabMouse(t, a, col, row, tview.MouseMove)
			sendTabMouse(t, a, col, row, tview.MouseLeftUp)
			sendTabMouse(t, a, col, row, tview.MouseLeftClick)
			for i, tab := range before {
				if a.notes.Tabs[i] != tab {
					t.Fatal("invalid drop changed tabs")
				}
			}
		})
	}
}

func TestNoteTabDragContextCancellation(t *testing.T) {
	for _, context := range []string{"keyboard", "escape prefix", "view", "help", "picker", "browser", "modal", "geometry", "source"} {
		t.Run(context, func(t *testing.T) {
			a := dragTabsApp(t, 90)
			source, target := dragTabColumn(t, a, 0), dragTabColumn(t, a, 2)
			first := a.notes.Tabs[0]
			sendTabMouse(t, a, source, 0, tview.MouseLeftDown)
			sendTabMouse(t, a, target, 0, tview.MouseMove)
			switch context {
			case "keyboard":
				a.captureInput(tcell.NewEventKey(tcell.KeyRune, 'h', 0))
			case "escape prefix":
				a.captureInput(tcell.NewEventKey(tcell.KeyEsc, 0, 0))
				defer a.flushInputSequence()
			case "view":
				a.switchAppTab(viewPassword)
			case "help":
				a.showHelp = true
				a.refresh()
			case "picker":
				a.showNoteTabsList()
			case "browser":
				a.notes.SidebarBrowsing = true
				a.refresh()
			case "modal":
				a.pagesRoot.AddPage("modal", tview.NewBox(), true, true)
				a.refresh()
			case "geometry":
				a.editor.SetRect(10, 4, 92, 12)
			case "source":
				a.notes.Tabs = a.notes.Tabs[1:]
			}
			sendTabMouse(t, a, target, 0, tview.MouseLeftUp)
			sendTabMouse(t, a, target, 0, tview.MouseLeftClick)
			if context != "source" && a.notes.Tabs[0] != first {
				t.Fatal("cancelled gesture committed")
			}
			if a.noteTabGesture.source != nil {
				t.Fatal("gesture survived cancellation")
			}
		})
	}
}

func TestNoteTabReorderKeyboardAndInsertLiterals(t *testing.T) {
	a := dragTabsApp(t, 90)
	settings.Inst().NotesApp.VimMode = true
	active := a.notes.ActiveEditor()
	sendShiftSpaceTestInput(a, "gL")
	if a.notes.CurrentTab != 1 || a.notes.ActiveEditor() != active {
		t.Fatal("gL did not move active right")
	}
	sendShiftSpaceTestInput(a, "gH")
	if a.notes.CurrentTab != 0 || a.notes.ActiveEditor() != active {
		t.Fatal("gH did not move active left")
	}
	sendShiftSpaceTestInput(a, "gH")
	if a.notes.CurrentTab != 0 {
		t.Fatal("boundary move wrapped")
	}
	active.Mode = notes.ModeInsert
	active.Text = ""
	active.Cursor = 0
	sendShiftSpaceTestInput(a, "gHgL")
	if active.Text != "gHgL" || a.notes.CurrentTab != 0 {
		t.Fatal("normal binding consumed insert text")
	}
}

func TestNoteTabDragNativeReleaseMoveCommitsBeforeNilUp(t *testing.T) {
	a := dragTabsApp(t, 90)
	source := a.notes.Tabs[0]
	from, target := dragTabColumn(t, a, 0), dragTabColumn(t, a, 2)
	sendTabMouse(t, a, from, 0, tview.MouseLeftDown)
	sendTabMouse(t, a, dragTabColumn(t, a, 1), 0, tview.MouseMove)
	x, y, _, _ := a.editor.GetInnerRect()
	// Match tview's event reuse: release at a different position first sends
	// MouseMove with no buttons, then reuses the returned pointer for LeftUp.
	event := tcell.NewEventMouse(x+target, y, tcell.ButtonNone, 0)
	event, _ = a.captureMouse(event, tview.MouseMove)
	event, _ = a.captureMouse(event, tview.MouseLeftUp)
	if event != nil || a.notes.Tabs[2] != source || a.noteTabGesture.source != nil {
		t.Fatal("native release move failed to commit before consumed/nil LeftUp")
	}
}
