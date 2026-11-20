// A View's Content is just a string, so everything you learned about Lip Gloss works
// in Bubble Tea too. Build the pieces, style them, glue them together:
//
//	title := titleStyle.Render("Menu")
//	body := lipgloss.JoinVertical(lipgloss.Left, lines...)
//	return tea.NewView(cardStyle.Render(title + "\n" + body))
//
// A common pattern is to start from a base style and tweak it for special
// cases, like the selected item. But remember: a Lip Gloss style is a VALUE,
// and its methods don't change it. They return a NEW style, just like the
// helper in 031:
//
//	style := itemStyle
//	style.Bold(true)          // makes a bold copy... and throws it away
//	style = style.Bold(true)  // keeps the bold copy
//
// This is a little tea menu. The selected tea should get a pink bar on its
// left. Bubblings presses down once, so you should see:
//
//	╭──────────────╮
//	│ Today's teas │
//	│              │
//	│   Sencha     │
//	│ │ Earl Grey  │
//	│   Rooibos    │
//	╰──────────────╯
//
//	↑/↓: move • q: quit
package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	pink       = lipgloss.Color("#FF5FD2")
	titleStyle = lipgloss.NewStyle().Bold(true).MarginBottom(1)
	itemStyle  = lipgloss.NewStyle().PaddingLeft(2)
	cardStyle  = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#5F5FFF")).
			Padding(0, 1)
	helpStyle = lipgloss.NewStyle().Faint(true)
)

type model struct {
	teas   []string
	cursor int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			m.cursor = max(m.cursor-1, 0)
		case "down", "j":
			m.cursor = min(m.cursor+1, len(m.teas)-1)
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	lines := []string{titleStyle.Render("Today's teas")}
	for i, t := range m.teas {
		style := itemStyle
		if i == m.cursor {
			style.
				PaddingLeft(1).
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(pink).
				Foreground(pink)
		}
		lines = append(lines, style.Render(t))
	}
	card := cardStyle.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
	return tea.NewView(card + "\n\n" + helpStyle.Render("↑/↓: move • q: quit"))
}

func main() {
	play.Run(model{teas: []string{"Sencha", "Earl Grey", "Rooibos"}})
}
