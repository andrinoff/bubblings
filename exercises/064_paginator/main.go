// When a list is too long for one screen, you can split it into pages. The
// paginator component does the bookkeeping: which page you're on, how many
// pages there are, and which slice of your items belongs on this page.
//
//	p := paginator.New(paginator.WithPerPage(4))
//	p.SetTotalPages(len(items)) // 10 items, 4 per page: 3 pages
//
// It doesn't draw your items, it only tells you which ones to draw:
//
//	start, end := p.GetSliceBounds(len(items))
//	for _, it := range items[start:end] { … }
//
// Its View draws the page indicator. Type picks the style:
//
//	p.Type = paginator.Arabic // "2/3" (the default)
//	p.Type = paginator.Dots   // "○•○"
//
// Pass it your key presses and it flips pages with ←/h and →/l.
//
// Note that SetTotalPages takes the number of ITEMS, not pages, and works
// out the pages for you. Our menu never calls it, so the paginator thinks
// everything fits on one page and refuses to go further. Bubblings presses
// right twice, so it should show:
//
//	🧋 Menu
//
//	  lychee
//	  passion fruit
//
//	○○•
//	←/→: page • q: quit
package main

import (
	"strings"

	"charm.land/bubbles/v2/paginator"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

var menu = []string{
	"classic milk tea", "taro", "matcha", "brown sugar",
	"jasmine", "mango", "strawberry", "thai tea",
	"lychee", "passion fruit",
}

type model struct {
	pages paginator.Model
}

func newModel() model {
	p := paginator.New(paginator.WithPerPage(4))
	p.Type = paginator.Dots
	p.ActiveDot = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5FD2")).Render("•")
	p.InactiveDot = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262")).Render("○")
	// ??? tell the paginator how many items there are
	return model{pages: p}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.pages, cmd = m.pages.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	var b strings.Builder
	b.WriteString(titleStyle.Render("🧋 Menu") + "\n\n")
	start, end := m.pages.GetSliceBounds(len(menu))
	for _, item := range menu[start:end] {
		b.WriteString("  " + item + "\n")
	}
	b.WriteString("\n" + m.pages.View() + "\n")
	b.WriteString(helpStyle.Render("←/→: page • q: quit"))
	return tea.NewView(b.String())
}

func main() {
	play.Run(newModel())
}
