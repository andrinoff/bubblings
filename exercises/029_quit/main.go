// A program that never ends is no fun. To stop a Bubble Tea program, Update
// returns the special command tea.Quit:
//
//	return m, tea.Quit
//
// Remember 006? A command is a FUNCTION that Bubble Tea calls later. tea.Quit
// is exactly that: a function which, when Bubble Tea calls it, hands back
// the "please quit" message. So you hand over tea.Quit itself, without the
// parentheses. Calling it yourself just gives you a message, and that's not
// what Update is supposed to return.
//
// Before returning tea.Quit, it's nice to remember that we're quitting, so
// the last View can say goodbye. Bubble Tea draws the View one final time
// when the program ends.
//
// Fix the quit key. Bubblings will press "a", "b", "c" and then "q", so the
// program should end with:
//
//	You blew 3 bubbles. Bye!
package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	bubbleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#5FD7FF"))
	byeStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	helpStyle   = lipgloss.NewStyle().Faint(true)
)

type model struct {
	bubbles  int
	quitting bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if key.String() == "q" || key.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit()
		}
		m.bubbles++
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.quitting {
		return tea.NewView(byeStyle.Render(fmt.Sprintf("You blew %d bubbles. Bye!", m.bubbles)))
	}
	bubbles := bubbleStyle.Render(strings.Repeat("o ", m.bubbles))
	return tea.NewView(bubbles + "\n\n" + helpStyle.Render("any key: blow a bubble • q: quit"))
}

func main() {
	play.Run(model{})
}
