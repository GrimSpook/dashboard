package switcher

import (
	"dashboard/data"

	"github.com/sahilm/fuzzy"
)

type workspaceList struct {
	sections []data.Section
	visible  []data.Section
	items    []data.Workspace
	cursor   int
	matches  map[string][]int
}

func (l *workspaceList) Filter(query string) {
	var visible []data.Section
	var items []data.Workspace
	l.matches = make(map[string][]int)
	for _, section := range l.sections {
		section.List = filterWorkspaces(query, section.List, l.matches)
		if len(section.List) > 0 {
			visible = append(visible, section)
			items = append(items, section.List...)
		}
	}
	l.visible, l.items, l.cursor = visible, items, 0
}

func (l *workspaceList) Move(delta int) {
	if len(l.items) > 0 {
		l.cursor = max(0, min(l.cursor+delta, len(l.items)-1))
	}
}

func (l workspaceList) Visible() []data.Section {
	return l.visible
}

func (l workspaceList) Selected() (data.Workspace, bool) {
	if l.cursor >= len(l.items) {
		return data.Workspace{}, false
	}
	return l.items[l.cursor], true
}

func (m *Model) scrollToSelected() {
	selected, ok := m.workspaces.Selected()
	if !ok {
		return
	}

	lineNumber := 0
	for _, section := range m.workspaces.Visible() {
		lineNumber++
		for _, ws := range section.List {
			if ws.Id == selected.Id {
				height := m.viewport.Height()
				offset := m.viewport.YOffset()
				if lineNumber-1 < offset {
					m.viewport.SetYOffset(lineNumber - 1)
				} else if lineNumber+4 > offset+height {
					m.viewport.SetYOffset(lineNumber + 4 - height)
				}
				return
			}
			lineNumber++
		}
	}
}

func filterWorkspaces(query string, workspaces []data.Workspace, indexes map[string][]int) []data.Workspace {
	if query == "" {
		return workspaces
	}

	titles := make([]string, len(workspaces))
	for i, w := range workspaces {
		titles[i] = w.Title
	}

	matches := fuzzy.Find(query, titles)
	filtered := make([]data.Workspace, 0, len(matches))
	for _, match := range matches {
		workspace := workspaces[match.Index]
		indexes[workspace.Title] = match.MatchedIndexes
		filtered = append(filtered, workspace)
	}
	return filtered
}
