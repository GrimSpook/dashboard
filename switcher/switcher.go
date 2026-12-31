package switcher

import (
	"dashboard/data"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type previewData struct {
	id     string
	data   string
	branch string
	diff   string
}

type Model struct {
	input           textinput.Model
	workspaces      workspaceList
	openWorkspaces  []data.Workspace
	previewData     []previewData
	width           int
	height          int
	styles          *Styles
	viewport        viewport.Model
	previewViewport viewport.Model
	ready           bool
}

var (
	borderColorLight = lipgloss.Color("#808080")
	borderColorDark  = lipgloss.Color("#505050")

	TitleColor = lipgloss.Color("#ffffff")

	sectionTitleStyle = lipgloss.NewStyle().
				Foreground(borderColorDark).
				PaddingRight(1)

	mutedStyle = lipgloss.NewStyle().Foreground(borderColorDark)

	mutedTitleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

	titleStyle = func() lipgloss.Style {
		b := lipgloss.NormalBorder()
		b.Right = "├"
		return lipgloss.NewStyle().BorderStyle(b).Padding(0, 1).BorderForeground(borderColorLight)
	}()

	infoStyle = func() lipgloss.Style {
		b := lipgloss.NormalBorder()
		b.Left = "┤"
		return titleStyle.BorderStyle(b).Foreground(lipgloss.Color("7"))
	}()

	inline = func() lipgloss.Style {
		b := lipgloss.NormalBorder()
		b.Right = "├"
		b.Left = "┤"
		return titleStyle.BorderStyle(b).Foreground(lipgloss.Color("7"))
	}()

	lineStyle = lipgloss.NewStyle().Foreground(borderColorDark)

	pathStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

func New(sections []data.Section, openWorkspaces []data.Workspace, width int, height int) Model {

	i := textinput.New()
	i.Placeholder = ""
	i.SetVirtualCursor(true)
	i.Focus()
	i.CharLimit = 156
	i.SetWidth(20)
	// i.Prompt = "❯ "
	i.Prompt = ""

	m := Model{
		openWorkspaces: openWorkspaces,
		input:          i,
		workspaces:     workspaceList{sections: sections},
		width:          width,
		height:         height,
		styles:         DefaultStyles(width+1, height),
	}

	m.workspaces.Filter("")

	return m
}

func (m *Model) SetHeight(height int) {
	m.height = height
}

func (m *Model) SetWidth(width int) {
	m.width = width
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m *Model) setSize(msgWidth, msgHeight int) {

	headerHeight := lipgloss.Height(m.headerView())
	// footerHeight := lipgloss.Height(m.preview())
	verticalMarginHeight := headerHeight

	previewHeaderHeight := lipgloss.Height(m.previewHeader())
	previewFooterHeight := lipgloss.Height(m.previewFooter())

	previewVerticalMarginHeight := previewHeaderHeight + previewFooterHeight

	widthOffset := 2
	heightOffset := 2
	width := (msgWidth - widthOffset)
	height := (msgHeight - verticalMarginHeight - heightOffset)

	previewWidth := (msgWidth - (widthOffset + 3)) / 2
	previewHeight := (msgHeight - previewVerticalMarginHeight - heightOffset)

	m.input.SetWidth(width - 1)

	if !m.ready {

		m.previewViewport = viewport.New(viewport.WithWidth(previewWidth), viewport.WithHeight(previewHeight))
		m.previewViewport.YPosition = previewHeaderHeight

		m.viewport = viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))
		m.viewport.YPosition = headerHeight

		m.viewport.SetContent(m.listView())

		m.previewViewport.SetContent(m.previewContent())

		m.ready = true

	} else {
		m.viewport.SetWidth(width)
		m.viewport.SetHeight(height)

		m.previewViewport.SetWidth(previewWidth)
		m.previewViewport.SetHeight(previewHeight)

		m.previewViewport.SetContent(m.previewContent())

		m.viewport.SetContent(m.listView())

		m.width = width
		m.height = height
	}

}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.setSize(msg.Width, msg.Height)

	case tea.KeyPressMsg:
		switch msg.String() {

		case "up":
			m.workspaces.Move(-1)
			m.refreshList()

		case "down":
			m.workspaces.Move(1)
			m.refreshList()

		case "enter":
			if selected, ok := m.workspaces.Selected(); ok {
				enc := setUserVar(selected.Path)
				fmt.Print(enc)
				time.Sleep(500 * time.Millisecond)
				return m, tea.Quit
			}

		case "esc":
			return m, tea.Quit

		default:
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)

			m.workspaces.Filter(m.input.Value())
			m.refreshList()

			return m, cmd
		}
	}

	var cmd tea.Cmd
	return m, cmd
}

func setUserVar(value string) string {
	key := "go-cli"

	encoded := base64.StdEncoding.EncodeToString([]byte(value))

	escape := fmt.Sprintf("\033]1337;SetUserVar=%s=%s\007", key, encoded)

	return escape
}

func (m *Model) refreshList() {
	m.viewport.SetContent(m.listView())
	m.scrollToSelected()
}

func (m Model) View() string {
	var wrapper string

	if !m.ready {

		wrapper = "\n init..."

	} else {

		WorkspaceBorderStyle := Border(
			WithWidth(m.viewport.Width()),
			WithHeight(m.viewport.Height()),
			WithTitleColor(TitleColor),
			WithTitle("Workspaces"),
		)

		// previewBorderStyle := Border(
		// 	WithWidth(m.previewViewport.Width()),
		// 	WithHeight(m.previewViewport.Height()),
		// 	WithTitleColor(TitleColor),
		// 	WithTitle("Preview"),
		// )

		left := lipgloss.JoinVertical(lipgloss.Left, m.headerView(), WorkspaceBorderStyle.Render(m.viewport.View()))

		// wrapper = lipgloss.JoinHorizontal(lipgloss.Left, left, previewBorderStyle.Render(m.previewView()))
		wrapper = lipgloss.JoinHorizontal(lipgloss.Left, left)

	}

	return m.styles.view.Render(wrapper)
}

func (m Model) headerView() string {

	InputBorderStyle := Border(
		WithWidth(m.input.Width()+1),
		WithTitle("Search"),
		WithTitleColor(TitleColor),
	)

	return lipgloss.JoinHorizontal(lipgloss.Center, InputBorderStyle.Render(m.input.View()))
}

func (m *Model) listView() string {
	var s strings.Builder

	selected, ok := m.workspaces.Selected()
	sections := m.workspaces.Visible()
	branchWidth := 0
	for _, section := range sections {
		for _, workspace := range section.List {
			branchWidth = max(branchWidth, lipgloss.Width(workspace.Branch))
		}
	}
	branchWidth = min(branchWidth, m.viewport.Width()/2)
	for _, section := range sections {

		icon := section.Icon + " "

		sh := m.sectionHeader(icon + section.Title)

		s.WriteString(sh)
		s.WriteString("\n")

		for j, workspace := range section.List {

			itemStr := m.itemView(workspace, ok && selected.Id == workspace.Id, branchWidth)

			// l := "├─ "
			l := ""

			newline := ""
			if len(section.List)-1 == j {
				// l = "└─ "
				l = ""
				newline = "\n"
			}

			s.WriteString(mutedStyle.Render(l))
			s.WriteString(itemStr)
			s.WriteString(newline)

		}
	}
	return s.String()
}

func (m Model) sectionHeader(title string) string {

	text := sectionTitleStyle.Render("" + title)
	width := m.viewport.Width()

	length := lipgloss.Width(text)
	rem := max(0, width-length)

	sep := mutedStyle.Render(strings.Repeat(BorderSideThin.Horizontal, rem))
	text = text + "" + sep

	return text + ""
}

func (m Model) highlightTitle(title string) string {
	matches := m.workspaces.matches[title]
	if len(matches) == 0 {
		return title
	}

	style := lipgloss.NewStyle().Bold(true).Foreground(m.styles.selectedColor)
	var highlighted strings.Builder
	for offset, char := range title {
		if slices.Contains(matches, offset) {
			highlighted.WriteString(style.Render(string(char)))
		} else {
			highlighted.WriteRune(char)
		}
	}
	return highlighted.String()
}

func (m Model) itemView(workspace data.Workspace, selected bool, branchWidth int) string {

	cursor := mutedStyle.Render("┃ ")
	if selected {
		cursor = m.styles.listItem.Foreground(m.styles.selectedColor).Render("┃ ")
	}

	width := m.viewport.Width()
	style := m.styles.listItem.Width(width).PaddingRight(1)
	left := cursor + m.highlightTitle(workspace.Title)
	var details []string
	if workspace.Added > 0 {
		details = append(details, lipgloss.NewStyle().Foreground(lipgloss.Color("#8AA58A")).Render(fmt.Sprintf("+%d", workspace.Added)))
	}
	if workspace.Removed > 0 {
		details = append(details, lipgloss.NewStyle().Foreground(lipgloss.Color("#FF605A")).Render(fmt.Sprintf("-%d", workspace.Removed)))
	}
	right := strings.Join(details, " ")
	if branchWidth > 0 && (right != "" || workspace.Branch != "") {
		separator := "   "
		if right != "" && workspace.Branch != "" {
			separator = mutedStyle.Render(" │ ")
		}
		branch := ansi.Truncate(workspace.Branch, branchWidth, "…")
		right += separator + lipgloss.NewStyle().Width(branchWidth).Align(lipgloss.Right).Foreground(lipgloss.Color("#8AA58A")).Render(branch)
	}
	if right != "" {
		available := width - style.GetHorizontalFrameSize() - lipgloss.Width(right)
		left = ansi.Truncate(left, max(0, available-1), "…")
		gap := max(1, available-lipgloss.Width(left))
		left += strings.Repeat(" ", gap) + right
	}

	if selected {
		style = style.Background(lipgloss.Color("#30343A"))
		background := lipgloss.NewStyle().Background(lipgloss.Color("#30343A")).Render(" ")
		prefix, _, _ := strings.Cut(background, " ")
		left = strings.ReplaceAll(left, "\x1b[m", "\x1b[m"+prefix)
	}
	return style.Render(left) + "\n"
}
