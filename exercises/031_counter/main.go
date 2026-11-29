// Let's build the "hello world" of Bubble Tea: a counter.
//
// Here's the thing to remember from 003: Update has a value receiver, so it
// works on its own COPY of the model. Bubble Tea only ever sees the model
// that Update returns:
//
//	func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
//	    m.count++        // changes Update's copy...
//	    return m, nil    // ...and hands that copy back. Good!
//	}
//
// The same goes for helper methods. If a helper has a value receiver and
// returns a changed model, you have to keep what it returns:
//
//	m = m.add(1)
//
// Otherwise the change happens to a copy of a copy, and then it's gone.
//
// This counter is stuck at zero. Bubblings presses up, up, up, down, so it
// should show:
//
//	Count: 2
//
//	↑/↓: count • q: quit
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var (
	countStyle = lipgloss.NewStyle().Bold(true).Foreground(tone.Julep)
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type model struct {
	count int
}

func (m model) add(n int) model {
	m.count += n
	return m
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up":
			m.add(1)
		case "down":
			m.add(-1)
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	s := fmt.Sprintf("Count: %s\n\n", countStyle.Render(fmt.Sprint(m.count)))
	return tea.NewView(s + helpStyle.Render("↑/↓: count • q: quit"))
}

func main() {
	play.Run(model{})
}
