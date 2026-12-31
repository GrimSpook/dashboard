package main

import (
	"dashboard/data"
	"dashboard/switcher"
	"log"

	tea "charm.land/bubbletea/v2"
)

type Model struct {
	switcher switcher.Model
}

func initModel() Model {

	snapshot, err := data.DiscoverWorkspaces()
	if err != nil {
		log.Printf("workspace discovery: %v", err)
	}

	sw := switcher.New(snapshot.Sections, snapshot.Open, 70, 30)

	return Model{switcher: sw}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.switcher.SetHeight(size.Height)
		m.switcher.SetWidth(size.Width)
	}

	var cmd tea.Cmd
	m.switcher, cmd = m.switcher.Update(msg)
	return m, cmd
}

func (m Model) View() tea.View {

	v := tea.NewView(m.switcher.View())
	v.AltScreen = true
	return v
}
