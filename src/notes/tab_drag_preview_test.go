package notes

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kloneets/tools/src/helpers"
	"github.com/mattn/go-runewidth"
)

func TestTabDragPreviewKeepsLayoutStateAndPersistence(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		source, target, width int
	}{
		{"right", 0, 2, 80}, {"left Unicode target", 2, 1, 80}, {"truncated target", 2, 0, 18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := reorderWorkspace(t)
			w.CurrentTab = tc.target
			w.persistSession()
			beforeSettings, err := os.ReadFile(filepath.Join(filepath.Dir(notesDir()), "settings.json"))
			if err != nil {
				t.Fatal(err)
			}
			baseline := w.TabsText(tc.width)
			hits := append([]tabBarHit(nil), w.tabBar.hits...)
			controls := append([]tabBarControl(nil), w.tabBar.controls...)
			start, end := w.tabBar.start, w.tabBar.end
			editors := append([]*Editor(nil), w.Tabs...)
			snapshots := []Editor{*editors[0], *editors[1], *editors[2]}
			current, last := w.CurrentTab, w.LastAccessedTab
			w.SetTabDragPreview(w.Tabs[tc.source], w.Tabs[tc.target])
			frame := w.TabsText(tc.width)
			if runewidth.StringWidth(helpers.StripANSI(frame)) != runewidth.StringWidth(helpers.StripANSI(baseline)) || !reflect.DeepEqual(hits, w.tabBar.hits) || !reflect.DeepEqual(controls, w.tabBar.controls) || start != w.tabBar.start || end != w.tabBar.end {
				t.Fatal("preview changed layout or hit ranges")
			}
			var targetHit tabBarHit
			for _, hit := range hits {
				if hit.index == tc.target {
					targetHit = hit
				}
				if hit.index == tc.source && !strings.Contains(frame, helpers.ANSIDim+"[") {
					t.Fatal("visible source not dimmed")
				}
				for col := hit.start; col < hit.end; col++ {
					if got, ok := w.tabIndexAtColumn(col); !ok || got != hit.index {
						t.Fatal("preview changed tab hit")
					}
				}
				if got, ok := w.tabCloseIndexAtColumn(hit.close); !ok || got != hit.index {
					t.Fatal("preview changed close hit")
				}
			}
			marker := strings.Repeat("-", targetHit.end-targetHit.start-1) + "|"
			if tc.source > tc.target {
				marker = "|" + strings.Repeat("-", targetHit.end-targetHit.start-1)
			}
			if !strings.Contains(frame, helpers.ANSI(helpers.ANSIRoleSearch, marker)) {
				t.Fatalf("wrong insertion preview: %q", frame)
			}
			if current != w.CurrentTab || last != w.LastAccessedTab || !reflect.DeepEqual(w.Tabs, editors) {
				t.Fatal("preview changed selection or order")
			}
			for i, tab := range w.Tabs {
				if !reflect.DeepEqual(*tab, snapshots[i]) {
					t.Fatal("preview changed editor state")
				}
			}
			afterSettings, err := os.ReadFile(filepath.Join(filepath.Dir(notesDir()), "settings.json"))
			if err != nil || string(afterSettings) != string(beforeSettings) {
				t.Fatal("preview persisted session changes")
			}
			if !w.ClearTabDragPreview() || w.TabsText(tc.width) != baseline {
				t.Fatal("clear did not restore original rendering")
			}
			if w.ClearTabDragPreview() {
				t.Fatal("second clear reported a change")
			}
		})
	}
}

func TestTabDragPreviewSelfInvalidAndPickerOnly(t *testing.T) {
	w := reorderWorkspace(t)
	for _, target := range []*Editor{nil, w.Tabs[0], {Title: "outside"}} {
		w.SetTabDragPreview(w.Tabs[0], target)
		frame := w.TabsText(80)
		if strings.Contains(frame, helpers.ANSIRoleSearch) || !strings.Contains(frame, helpers.ANSI(helpers.ANSIDim, "[1:A* x]")) {
			t.Fatal("self/invalid hover should only dim source")
		}
	}
	w.SetTabDragPreview(w.Tabs[0], w.Tabs[2])
	narrow := w.TabsText(9)
	if strings.Contains(narrow, helpers.ANSIRoleSearch) || strings.Contains(helpers.StripANSI(narrow), "-") {
		t.Fatal("picker-only bar rendered a ghost")
	}
	w.Tabs = w.Tabs[1:]
	frame := w.TabsText(80)
	if w.tabBar.previewSource != nil || w.tabBar.previewTarget != nil || strings.Contains(frame, helpers.ANSIRoleSearch) {
		t.Fatal("removed source retained preview")
	}
}
