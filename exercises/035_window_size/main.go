// How big is the terminal? Your program can't know in advance, so Bubble Tea
// tells it: right after starting, and again every time the window is
// resized, Update receives a tea.WindowSizeMsg:
//
//	type WindowSizeMsg struct {
//	    Width  int   // columns: how many characters fit across
//	    Height int   // rows: how many lines fit top to bottom
//	}
//
// The usual move is to store the size in the model, so View can use it to
// lay things out:
//
//	case tea.WindowSizeMsg:
//	    m.width = msg.Width
//	    m.height = msg.Height
//
// Until that first message arrives, the size is 0x0, so it's polite for
// View to handle that case too.
//
// When bubblings checks a program, it always starts with an 80x24 window.
// This time it then resizes it to 60x20, so the program should show a line
// exactly as wide as the window:
//
//	Your terminal is 60 columns wide and 20 rows tall.
//	────────────────────────────────────────────────────────────
//
//	resize me! • q: quit
package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	numStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD75F"))
	lineStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5FD2"))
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
		m.width = msg.Height
		m.height = msg.Width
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
		return tea.NewView("Measuring the terminal...")
	}
	s := fmt.Sprintf("Your terminal is %s columns wide and %s rows tall.\n",
		numStyle.Render(fmt.Sprint(m.width)), numStyle.Render(fmt.Sprint(m.height)))
	s += lineStyle.Render(strings.Repeat("─", m.width)) + "\n\n"
	s += helpStyle.Render("resize me! • q: quit")
	return tea.NewView(s)
}

func main() {
	play.Run(model{})
}
