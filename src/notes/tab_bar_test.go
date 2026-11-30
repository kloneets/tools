package notes

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kloneets/tools/src/helpers"
	"github.com/kloneets/tools/src/settings"
	"github.com/mattn/go-runewidth"
)

func tabBarWorkspace() *Workspace {
	w := &Workspace{}
	for _, title := range []string{"Plan", "仕事", "Notes", "Fourth", "A very long note title", "Last"} {
		w.Tabs = append(w.Tabs, &Editor{Title: title})
	}
	return w
}

func TestTabBarActiveVisibilityAndResize(t *testing.T) {
	for _, width := range []int{60, 30, 20, 16} {
		w := tabBarWorkspace()
		w.CurrentTab = 5
		line := helpers.StripANSI(w.TabsText(width))
		if runewidth.StringWidth(line) > width {
			t.Fatalf("width %d: %q", width, line)
		}
		if len(w.tabBar.hits) == 0 || w.tabBar.hits[len(w.tabBar.hits)-1].index != 5 {
			t.Fatalf("active hidden at width %d: %q", width, line)
		}
		w.TabsText(width + 10)
		found := false
		for _, h := range w.tabBar.hits {
			found = found || h.index == 5
		}
		if !found {
			t.Fatal("resize hid active tab")
		}
	}
}

func TestTabBarScrollAndCellTargets(t *testing.T) {
	w := tabBarWorkspace()
	w.TabsText(30)
	if !w.ScrollTabs(1) {
		t.Fatal("cannot scroll right")
	}
	w.TabsText(30)
	if w.tabBar.start != 1 {
		t.Fatal("render reset manual scrolling")
	}
	for _, hit := range w.tabBar.hits {
		for col := hit.start; col < hit.end; col++ {
			if index, ok := w.tabIndexAtColumn(col); !ok || index != hit.index {
				t.Fatalf("bad hit at cell %d", col)
			}
		}
		if index, ok := w.tabCloseIndexAtColumn(hit.close); !ok || index != hit.index {
			t.Fatal("close target mismatch")
		}
	}
	if w.TabBarControlAtColumn(0) != "previous" || w.TabBarControlAtColumn(29) != "list" {
		t.Fatal("control hit mismatch")
	}
	w.CurrentTab = 5
	w.TabsText(30)
	if w.tabBar.end != 6 {
		t.Fatal("switch did not reveal active")
	}
}

func TestTabBarLongTitleAndNarrowWidths(t *testing.T) {
	w := tabBarWorkspace()
	w.CurrentTab = 4
	for _, width := range []int{0, 1, 3, 9, 16, 25} {
		line := helpers.StripANSI(w.TabsText(width))
		if runewidth.StringWidth(line) > width {
			t.Fatalf("overflow at %d: %q", width, line)
		}
		if width >= 12 && !strings.Contains(line, "x]") {
			t.Fatalf("missing close: %q", line)
		}
	}
}

func TestTabBarRevealsActiveAfterLabelChanges(t *testing.T) {
	for _, change := range []string{"dirty", "rename"} {
		t.Run(change, func(t *testing.T) {
			w := tabBarWorkspace()
			w.CurrentTab = 1
			w.TabsText(28)
			if change == "dirty" {
				w.Tabs[1].Dirty = true
			} else {
				w.Tabs[1].Title = "A much longer renamed note"
			}
			w.TabsText(28)
			for _, hit := range w.tabBar.hits {
				if hit.index == 1 {
					return
				}
			}
			t.Fatal("active tab disappeared after label change")
		})
	}
}

func TestTabBarScrollControlsMatchRenderedCells(t *testing.T) {
	for _, width := range []int{16, 30, 60} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			w := tabBarWorkspace()
			line := w.TabsText(width)
			plain := helpers.StripANSI(line)
			if runewidth.StringWidth(plain) != width || !strings.HasPrefix(plain, "[<] ") || !strings.Contains(plain, " [>]▾ 6") {
				t.Fatalf("wrong control layout: %q", plain)
			}
			if !strings.Contains(line, helpers.ANSI(helpers.ANSIDim, "[<]")) {
				t.Fatal("left endpoint not dimmed")
			}
			for _, control := range w.tabBar.controls {
				for col := control.start; col < control.end; col++ {
					if got := w.TabBarControlAtColumn(col); got != control.name {
						t.Fatalf("cell %d control=%q want %q", col, got, control.name)
					}
					if _, ok := w.tabIndexAtColumn(col); ok {
						t.Fatalf("control cell %d overlaps tab", col)
					}
				}
			}
			if w.ScrollTabs(-1) {
				t.Fatal("scrolled past left endpoint")
			}
			for w.ScrollTabs(1) {
				w.TabsText(width)
			}
			line = w.TabsText(width)
			if !strings.Contains(line, helpers.ANSI(helpers.ANSIDim, "[>]")) {
				t.Fatal("right endpoint not dimmed")
			}
			if got := w.TabBarControlAtColumn(w.tabBar.picker - 1); got != "next" {
				t.Fatalf("disabled right control lost hit: %q", got)
			}
		})
	}
}

func TestTabBarNarrowWidthsHaveOnlyVisiblePickerHits(t *testing.T) {
	for width := 0; width < 15; width++ {
		w := tabBarWorkspace()
		line := helpers.StripANSI(w.TabsText(width))
		if len(w.tabBar.hits) != 0 {
			t.Fatalf("width %d has invisible tab hits", width)
		}
		for col := 0; col < width; col++ {
			want := ""
			if col < runewidth.StringWidth(line) {
				want = "list"
			}
			if got := w.TabBarControlAtColumn(col); got != want {
				t.Fatalf("width %d col %d control %q want %q", width, col, got, want)
			}
		}
	}
}

func removalTabBarWorkspace(t *testing.T) *Workspace {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	settings.Init()
	w := &Workspace{LastAccessedTab: -1}
	for _, title := range []string{"A", "B", "C", "D", "E", "F"} {
		w.Tabs = append(w.Tabs, &Editor{Title: title, Path: filepath.Join(notesDir(), title+".md")})
	}
	w.TabsText(34) // Three whole tabs fit.
	return w
}

func TestTabBarRemovalRefillsViewport(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		start, remove, wantStart int
		first                    string
	}{
		{"end backfill", 3, 5, 2, "C"},
		{"before viewport preserves identity", 3, 1, 2, "D"},
		{"hidden right fills freed slot", 1, 2, 1, "B"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := removalTabBarWorkspace(t)
			active := w.ActiveEditor()
			w.ScrollTabs(tc.start)
			w.TabsText(34)
			if !w.CloseNoteByPath(w.Tabs[tc.remove].Path) {
				t.Fatal("close failed")
			}
			w.TabsText(34)
			if w.tabBar.start != tc.wantStart || w.Tabs[w.tabBar.start].Title != tc.first || len(w.tabBar.hits) != 3 {
				t.Fatalf("range=%d:%d hits=%v", w.tabBar.start, w.tabBar.end, w.tabBar.hits)
			}
			if w.ActiveEditor() != active {
				t.Fatal("closing inactive tab changed active editor")
			}
		})
	}
}

func TestTabBarRemovalRestoresAllFitAndKeepsNewActiveVisible(t *testing.T) {
	w := removalTabBarWorkspace(t)
	w.SelectTab(5)
	w.LastAccessedTab = -1
	w.TabsText(34)
	if !w.CloseCurrentNote() {
		t.Fatal("close failed")
	}
	w.TabsText(34)
	if w.CurrentTab < w.tabBar.start || w.CurrentTab >= w.tabBar.end || w.tabBar.start != 2 {
		t.Fatalf("active hidden after close: %+v", w.tabBar)
	}
	for len(w.Tabs) > 3 {
		w.CloseNoteByPath(w.Tabs[0].Path)
		w.TabsText(34)
	}
	if w.tabBar.start != 0 || w.tabBar.end != 3 {
		t.Fatalf("all-fit range=%d:%d", w.tabBar.start, w.tabBar.end)
	}
}
