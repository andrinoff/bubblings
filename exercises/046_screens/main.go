// Real programs have more than one screen: a welcome page, a menu, a
// result. An easy way to manage that is a "state machine": the model
// remembers which screen it's on, and both Update and View switch on it.
//
// Go doesn't have an enum keyword, but it has iota. Inside a const block,
// iota counts up from 0, one per line, and lines without a value repeat
// the one above:
//
//	type screen int
//
//	const (
//	    first  screen = iota  // 0
//	    second                // 1
//	    third                 // 2
//	)
//
// Now remember that Go fills new values with zeros. model{} has screen 0,
// so the FIRST constant in the list is where every program starts. Order
// matters!
//
//	switch m.screen {
//	case welcome:  ...
//	case choosing: ...
//	}
//
// This shop skips straight to serving a tea that nobody ordered. Bubblings
// presses enter (at the welcome screen), down, enter (choosing a tea). The
// program should end up showing:
//
//	Here's your Oolong. Enjoy!
//
//	r: order again • q: quit
package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD75F"))
	helpStyle     = lipgloss.NewStyle().Faint(true)
)

type screen int

const (
	served screen = iota
	welcome
	choosing
)

var teas = []string{"Sencha", "Oolong", "Chai"}

type model struct {
	screen screen
	cursor int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	if key.String() == "q" || key.String() == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.screen {
	case welcome:
		if key.String() == "enter" {
			m.screen = choosing
		}
	case choosing:
		switch key.String() {
		case "up", "k":
			m.cursor = max(m.cursor-1, 0)
		case "down", "j":
			m.cursor = min(m.cursor+1, len(teas)-1)
		case "enter":
			m.screen = served
		}
	case served:
		if key.String() == "r" {
			m.screen = welcome
			m.cursor = 0
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var s, help string
	switch m.screen {
	case welcome:
		s = titleStyle.Render("Welcome to the Bubble Tea shop!")
		help = "enter: start • q: quit"
	case choosing:
		s = titleStyle.Render("What will it be?") + "\n"
		for i, t := range teas {
			if i == m.cursor {
				s += "\n" + selectedStyle.Render("> "+t)
			} else {
				s += "\n  " + t
			}
		}
		help = "↑/↓: move • enter: order • q: quit"
	case served:
		s = "Here's your " + selectedStyle.Render(teas[m.cursor]) + ". Enjoy!"
		help = "r: order again • q: quit"
	}
	return tea.NewView(s + "\n\n" + helpStyle.Render(help))
}

func main() {
	play.Run(model{})
}
