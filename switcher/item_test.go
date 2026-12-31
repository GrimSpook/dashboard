package switcher

import (
	"strings"
	"testing"

	"dashboard/data"

	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestHighlightTitle(t *testing.T) {
	title := "資料 Hub"
	m := New([]data.Section{{List: []data.Workspace{{Title: title}}}}, nil, 32, 10)
	m.workspaces.Filter("料h")
	style := lipgloss.NewStyle().Bold(true).Foreground(m.styles.selectedColor)
	want := "資" + style.Render("料") + " " + style.Render("H") + "ub"
	if got := m.highlightTitle(title); got != want {
		t.Fatalf("highlighted title = %q, want %q", got, want)
	}
	m.workspaces.Filter("")
	if got := m.highlightTitle(title); got != title {
		t.Fatalf("after clearing search, title = %q, want %q", got, title)
	}
}

func TestItemViewRightPadding(t *testing.T) {
	m := New(nil, nil, 32, 10)
	for _, width := range []int{30, 24} {
		m.viewport = viewport.New(viewport.WithWidth(width))
		row := strings.TrimSuffix(m.itemView(data.Workspace{Title: "資料", Added: 2, Removed: 1, Branch: "main"}, false, 8), "\n")
		if !strings.HasSuffix(ansi.Strip(row), "+2 -1 │     main ") || lipgloss.Width(row) != width {
			t.Fatalf("row = %q, want width %d with one space after branch", row, width)
		}
		other := ansi.Strip(m.itemView(data.Workspace{Title: "a long workspace name", Added: 12, Removed: 3, Branch: "feature1"}, false, 8))
		if !strings.HasSuffix(other, "+12 -3 │ feature1 \n") || lipgloss.Width(other) != width {
			t.Fatalf("row = %q, want width %d with aligned changes and branch", other, width)
		}
	}
}
