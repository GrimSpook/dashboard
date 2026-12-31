package switcher

import (
	"dashboard/data"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestWorkspaceSelection(t *testing.T) {
	list := workspaceList{sections: []data.Section{
		{List: []data.Workspace{{Id: "1", Title: "project"}, {Id: "2", Title: "project"}}},
		{},
		{List: []data.Workspace{{Id: "3", Title: "school"}}},
	}}
	assertSelected := func(id string) {
		t.Helper()
		got, ok := list.Selected()
		if !ok || got.Id != id {
			t.Fatalf("Selected() = %v, %v; want workspace %s", got, ok, id)
		}
	}
	list.Filter("")
	assertSelected("1")
	list.Move(-1)
	assertSelected("1")
	list.Move(2)
	assertSelected("3")
	list.Move(1)
	assertSelected("3")
	list.Move(-1)
	assertSelected("2")
	list.Filter("project")
	visible := list.Visible()
	if len(visible) != 1 || len(visible[0].List) != 2 || visible[0].List[0].Id == visible[0].List[1].Id {
		t.Fatalf("expected both same-title workspaces, got %v", visible)
	}
	assertSelected(visible[0].List[0].Id)
	list.Move(1)
	assertSelected(visible[0].List[1].Id)
	list.Filter("zzzz")
	list.Move(1)
	if _, ok := list.Selected(); ok || len(list.Visible()) != 0 {
		t.Fatal("expected no selection or visible sections after filtering out all workspaces")
	}
	list.Filter("school")
	assertSelected("3")
}

func TestEnterWithoutSelection(t *testing.T) {
	m := New([]data.Section{{List: []data.Workspace{{Id: "1", Title: "project"}}}}, nil, 70, 30)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 70, Height: 30})
	m, _ = m.Update(tea.KeyPressMsg{Code: 'z', Text: "z"})
	if _, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd != nil {
		t.Fatal("Enter should do nothing when there are no matching workspaces")
	}
}
