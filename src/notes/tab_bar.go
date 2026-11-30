package notes

import (
	"fmt"
	"strings"

	"github.com/kloneets/tools/src/helpers"
	"github.com/mattn/go-runewidth"
)

type tabBarHit struct{ start, end, close, index int }

type tabBarControl struct {
	start, end int
	name       string
}

func (w *Workspace) TakePendingTabList() bool {
	requested := w.pendingTabList
	w.pendingTabList = false
	return requested
}

type tabBarState struct {
	start, width, end, picker    int
	count, current               int
	labels                       string
	active                       *Editor
	hits                         []tabBarHit
	controls                     []tabBarControl
	first                        *Editor
	previewSource, previewTarget *Editor
}

// SelectTab uses the same navigation path as clicking a note tab.
func (w *Workspace) SelectTab(index int) bool {
	if w == nil || index < 0 || index >= len(w.Tabs) {
		return false
	}
	w.setCurrentTab(index)
	w.tabBar.active = nil
	w.leaveSidebar()
	w.ensureEditorVisible()
	w.updateSession()
	return true
}

func (w *Workspace) ScrollTabs(delta int) bool {
	if w == nil || len(w.Tabs) == 0 {
		return false
	}
	if delta > 0 && w.tabBar.end >= len(w.Tabs) {
		return false
	}
	next := min(max(0, w.tabBar.start+delta), len(w.Tabs)-1)
	if next == w.tabBar.start {
		return false
	}
	w.tabBar.start = next
	return true
}

func (w *Workspace) TabBarControlAtColumn(col int) string {
	if w == nil || col < 0 || col >= w.tabBar.width || len(w.Tabs) == 0 {
		return ""
	}
	for _, control := range w.tabBar.controls {
		if col >= control.start && col < control.end {
			return control.name
		}
	}
	return ""
}

func (w *Workspace) renderTabBar(width int) string {
	if w == nil {
		return ""
	}
	b := &w.tabBar
	source, target := w.tabDragPreviewIndices()
	oldWidth, oldActive := b.width, b.active
	removed := len(w.Tabs) < b.count
	if removed && b.first != nil {
		for index, tab := range w.Tabs {
			if tab == b.first {
				b.start = index
				break
			}
		}
	}
	var labels strings.Builder
	for i, tab := range w.Tabs {
		labels.WriteString(noteTabLabel(i, tab))
		labels.WriteByte(0)
	}
	changed := b.count != len(w.Tabs) || b.current != w.CurrentTab || b.labels != labels.String()
	b.labels = labels.String()
	b.count, b.current = len(w.Tabs), w.CurrentTab
	b.width = max(0, width)
	b.hits = nil
	b.controls = nil
	if len(w.Tabs) == 0 {
		b.start, b.end, b.picker = 0, 0, b.width
		b.active, b.first = nil, nil
		return runewidth.Truncate("No open notes", b.width, "")
	}
	b.active = w.ActiveEditor()
	picker := fmt.Sprintf("▾ %d", len(w.Tabs))
	pickerWidth := runewidth.StringWidth(picker)
	b.picker = max(0, b.width-pickerWidth)
	budget := b.width - pickerWidth - 8
	if budget < 4 {
		b.end = b.start
		b.picker = 0
		line := runewidth.Truncate(picker, b.width, "")
		b.controls = []tabBarControl{{start: 0, end: runewidth.StringWidth(line), name: "list"}}
		return line
	}
	b.start = min(max(0, b.start), len(w.Tabs)-1)
	build := func(start int) (string, []tabBarHit, int) {
		var out strings.Builder
		var hits []tabBarHit
		used, end := 0, start
		for i := start; i < len(w.Tabs); i++ {
			title := helpers.SanitizeSingleLine(noteTabLabel(i, w.Tabs[i]))
			n := runewidth.StringWidth(title) + 4
			if used == 0 && n > budget {
				if budget == 4 {
					title = ""
				} else {
					title = runewidth.Truncate(title, budget-4, "…")
				}
				n = runewidth.StringWidth(title) + 4
			}
			sep := 0
			if used > 0 {
				sep = 1
			}
			if used+sep+n > budget {
				break
			}
			if sep > 0 {
				out.WriteByte(' ')
				used++
			}
			hits = append(hits, tabBarHit{start: 4 + used, end: 4 + used + n, close: 4 + used + n - 2, index: i})
			label := "[" + title + " x]"
			if i == w.CurrentTab {
				label = helpers.ANSIRoleActiveTab + "[" + title + " " + helpers.ANSIRoleActiveTabClose + "x" + helpers.ANSIRoleActiveTab + "]\x1b[0m"
			}
			if i == source {
				label = helpers.ANSI(helpers.ANSIDim, "["+title+" x]")
			} else if i == target {
				placeholder := strings.Repeat("-", n-1) + "|"
				if source > target {
					placeholder = "|" + strings.Repeat("-", n-1)
				}
				label = helpers.ANSI(helpers.ANSIRoleSearch, placeholder)
			}
			out.WriteString(label)
			used += n
			end = i + 1
		}
		out.WriteString(strings.Repeat(" ", budget-used))
		return out.String(), hits, end
	}
	line, hits, end := build(b.start)
	if (!removed && changed) || oldWidth != width || oldActive != b.active {
		if w.CurrentTab < b.start {
			b.start = w.CurrentTab
		}
		for w.CurrentTab >= end && b.start < w.CurrentTab {
			b.start++
			_, _, end = build(b.start)
		}
		line, hits, end = build(b.start)
	}
	// Removal first fills the viewport from the following tabs. At the end,
	// use spare space for whole preceding tabs instead of leaving avoidable gaps.
	fullWidth := func(start, end int) int {
		used := 0
		for i := start; i < end; i++ {
			if i > start {
				used++
			}
			used += runewidth.StringWidth(helpers.SanitizeSingleLine(noteTabLabel(i, w.Tabs[i]))) + 4
		}
		return used
	}
	if fullWidth(0, len(w.Tabs)) <= budget {
		b.start = 0
	} else if removed && end == len(w.Tabs) {
		for b.start > 0 && fullWidth(b.start-1, len(w.Tabs)) <= budget {
			b.start--
		}
	}
	line, hits, end = build(b.start)
	b.hits, b.end, b.first = hits, end, w.Tabs[b.start]
	b.controls = []tabBarControl{
		{start: 0, end: 3, name: "previous"},
		{start: 4 + budget + 1, end: 4 + budget + 4, name: "next"},
		{start: b.picker, end: b.width, name: "list"},
	}
	left, right := "[<]", "[>]"
	if b.start == 0 {
		left = helpers.ANSI(helpers.ANSIDim, left)
	}
	if end == len(w.Tabs) {
		right = helpers.ANSI(helpers.ANSIDim, right)
	}
	return left + " " + line + " " + right + picker
}

// MoveTab moves an existing editor to a final tab index without saving its text.
func (w *Workspace) MoveTab(from, to int) bool {
	if w == nil || from < 0 || to < 0 || from >= len(w.Tabs) || to >= len(w.Tabs) || from == to {
		return false
	}
	active := w.ActiveEditor()
	var last *Editor
	if w.LastAccessedTab >= 0 && w.LastAccessedTab < len(w.Tabs) {
		last = w.Tabs[w.LastAccessedTab]
	}
	moved := w.Tabs[from]
	if from < to {
		copy(w.Tabs[from:to], w.Tabs[from+1:to+1])
	} else {
		copy(w.Tabs[to+1:from+1], w.Tabs[to:from])
	}
	w.Tabs[to] = moved
	w.CurrentTab, w.LastAccessedTab = -1, -1
	for index, tab := range w.Tabs {
		if tab == active {
			w.CurrentTab = index
		}
		if last != nil && tab == last {
			w.LastAccessedTab = index
		}
	}
	w.tabBar.active = nil
	w.refreshTree()
	w.syncOpenSelectionToActive()
	w.persistSession()
	return true
}

// TabLabelIndexAtColumn uses the rendered title cells, excluding close buttons,
// borders, separators and controls. Wide characters retain their cell widths.
func (w *Workspace) TabLabelIndexAtColumn(col int) (int, bool) {
	if w == nil {
		return 0, false
	}
	for _, hit := range w.tabBar.hits {
		if col > hit.start && col < hit.close-1 {
			return hit.index, true
		}
	}
	return 0, false
}

// SetTabDragPreview decorates the existing layout without changing tab order,
// selection, editor buffers or the persisted session. A nil target dims only
// the source, as on self-hover, controls or invalid drop positions.
func (w *Workspace) SetTabDragPreview(source, target *Editor) {
	if w == nil {
		return
	}
	w.tabBar.previewSource, w.tabBar.previewTarget = source, target
	w.tabDragPreviewIndices()
}

func (w *Workspace) ClearTabDragPreview() bool {
	if w == nil {
		return false
	}
	changed := w.tabBar.previewSource != nil || w.tabBar.previewTarget != nil
	w.tabBar.previewSource, w.tabBar.previewTarget = nil, nil
	return changed
}

func (w *Workspace) tabDragPreviewIndices() (int, int) {
	source, target := -1, -1
	for index, tab := range w.Tabs {
		if tab != nil && tab == w.tabBar.previewSource {
			source = index
		}
		if tab != nil && tab == w.tabBar.previewTarget {
			target = index
		}
	}
	if source < 0 {
		w.ClearTabDragPreview()
		return -1, -1
	}
	if target < 0 || target == source {
		w.tabBar.previewTarget = nil
		target = -1
	}
	return source, target
}
