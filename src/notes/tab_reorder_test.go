package notes

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kloneets/tools/src/settings"
)

func reorderWorkspace(t *testing.T) *Workspace {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	settings.Init()
	if err := os.MkdirAll(notesDir(), 0755); err != nil {
		t.Fatal(err)
	}
	w := &Workspace{CurrentTab: 1, LastAccessedTab: 2}
	for _, title := range []string{"A", "仕事", "C"} {
		path := filepath.Join(notesDir(), title+".md")
		if err := os.WriteFile(path, []byte("saved"), 0644); err != nil {
			t.Fatal(err)
		}
		w.Tabs = append(w.Tabs, &Editor{Path: path, Title: title, Text: "unsaved text", Cursor: 3, Dirty: true, Mode: ModeNormal, UndoStack: []editorSnapshot{{Text: "previous"}}})
	}
	w.refreshTree()
	return w
}

func TestMoveTabPreservesEditorsAndSessionWithoutSavingContents(t *testing.T) {
	for _, tc := range []struct {
		from, to int
		order    []int
	}{
		{0, 2, []int{1, 2, 0}}, {2, 0, []int{2, 0, 1}}, {1, 2, []int{0, 2, 1}},
	} {
		t.Run(string(rune('0'+tc.from))+"to"+string(rune('0'+tc.to)), func(t *testing.T) {
			w := reorderWorkspace(t)
			original := append([]*Editor(nil), w.Tabs...)
			snapshots := []Editor{*original[0], *original[1], *original[2]}
			active, last := w.ActiveEditor(), w.Tabs[w.LastAccessedTab]
			if !w.MoveTab(tc.from, tc.to) {
				t.Fatal("move failed")
			}
			for i, index := range tc.order {
				if w.Tabs[i] != original[index] || !reflect.DeepEqual(*w.Tabs[i], snapshots[index]) {
					t.Fatalf("editor state changed at %d", i)
				}
				if w.Tree[i].Path != original[index].Path {
					t.Fatal("sidebar order stale")
				}
				data, err := os.ReadFile(w.Tabs[i].Path)
				if err != nil || string(data) != "saved" {
					t.Fatalf("note file changed: %q/%v", data, err)
				}
			}
			if w.ActiveEditor() != active || w.Tabs[w.LastAccessedTab] != last {
				t.Fatal("navigation identity changed")
			}
			w.TabsText(24)
			visible := false
			for _, hit := range w.tabBar.hits {
				visible = visible || hit.index == w.CurrentTab
			}
			if !visible {
				t.Fatal("active tab not revealed")
			}
			settings.Init() // Read from disk, proving order was immediately persisted.
			restored, err := NewWorkspace()
			if err != nil {
				t.Fatal(err)
			}
			if len(restored.Tabs) != 3 {
				t.Fatalf("restored %d tabs", len(restored.Tabs))
			}
			for i, tab := range restored.Tabs {
				if tab.Path != original[tc.order[i]].Path {
					t.Fatal("session order did not survive restart")
				}
			}
			if restored.ActiveEditor().Path != active.Path {
				t.Fatal("restart changed active note")
			}
		})
	}
}

func TestMoveTabRejectsInvalidAndBoundaryMoves(t *testing.T) {
	w := reorderWorkspace(t)
	before := append([]*Editor(nil), w.Tabs...)
	for _, pair := range [][2]int{{-1, 0}, {0, -1}, {3, 0}, {0, 3}, {1, 1}} {
		if w.MoveTab(pair[0], pair[1]) || !reflect.DeepEqual(w.Tabs, before) {
			t.Fatalf("invalid move %v changed tabs", pair)
		}
	}
	var empty *Workspace
	if empty.MoveTab(0, 1) || (&Workspace{}).MoveTab(0, 1) {
		t.Fatal("empty move accepted")
	}
}

func TestTabLabelHitUsesVisibleCellsOnly(t *testing.T) {
	w := reorderWorkspace(t)
	w.TabsText(60)
	for col := 0; col < 60; col++ {
		index, ok := w.TabLabelIndexAtColumn(col)
		want := false
		for _, hit := range w.tabBar.hits {
			if col > hit.start && col < hit.close-1 {
				want = true
				if index != hit.index {
					t.Fatal("wrong title index")
				}
			}
		}
		if ok != want {
			t.Fatalf("label hit at cell %d = %t want %t", col, ok, want)
		}
	}
	w.TabsText(9)
	for col := 0; col < 9; col++ {
		if _, ok := w.TabLabelIndexAtColumn(col); ok {
			t.Fatal("picker-only bar has title hit")
		}
	}
}
