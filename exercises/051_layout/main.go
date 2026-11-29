// Full-screen apps usually have a header at the top, a footer at the
// bottom, and a main area that stretches to fill whatever space is left.
// That "whatever is left" changes every time the window is resized, so you
// work it out in View from the size you stored (035):
//
//	body height = window height - header height - footer height
//
// Don't guess how tall the header and footer are! Borders, padding and
// wrapped text all add lines, and the moment someone tweaks a style, a
// hard-coded number is wrong. Measure the rendered strings instead:
//
//	lipgloss.Height(s)   how many lines s takes
//	lipgloss.Width(s)    how many cells wide its widest line is
//
// Both ignore colors and other invisible escape codes, so they measure what
// you actually see. (len(s) counts bytes, which is not the same thing at
// all once there are colors or characters like "•" involved.)
//
// This layout is one line too tall: the footer gets pushed off the bottom
// of the screen. Bubblings resizes the window to 40x10, so the program
// should fill exactly 10 lines:
//
//	Bubble Tea Dashboard
//	────────────────────────────────────────
//	╭──────────────────────────────────────╮
//	│                                      │
//	│      This box fills the window.      │
//	│             It's 40x10.              │
//	│                                      │
//	│                                      │
//	╰──────────────────────────────────────╯
//	resize me! • q: quit
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF5FD2")).
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(lipgloss.Color("#5F5FFF"))
	bodyStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#5FD7FF")).
			Align(lipgloss.Center, lipgloss.Center)
	helpStyle = lipgloss.NewStyle().Faint(true)
)

type model struct {
	width, height int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.width == 0 {
		return tea.NewView("Loading...")
	}
	header := headerStyle.Width(m.width).Render("Bubble Tea Dashboard")
	footer := helpStyle.Render("resize me! • q: quit")

	bodyHeight := m.height - 2 // one line for the header, one for the footer
	text := fmt.Sprintf("This box fills the window.\nIt's %dx%d.", m.width, m.height)
	body := bodyStyle.Width(m.width).Height(bodyHeight).Render(text)

	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, header, body, footer))
	v.AltScreen = true
	return v
}

func main() {
	play.Run(model{})
}
