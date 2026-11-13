// Inside the tea.KeyPressMsg case, how do you tell which key it was? The
// easiest way is msg.String(), which gives you a short, readable name:
//
//	"a", "Z", "?"               printable keys are just themselves
//	"enter", "esc", "tab"       special keys have names
//	"up", "down", "left"        so do the arrow keys
//	"space"                     yes, the space bar has a name too
//	"ctrl+c", "alt+x"           modifiers come first, joined with "+"
//	"shift+tab"
//
// So a typical Update looks like:
//
//	case tea.KeyPressMsg:
//	    switch msg.String() {
//	    case "q", "ctrl+c":
//	        return m, tea.Quit
//	    case "enter":
//	        ...
//	    }
//
// The names must match EXACTLY, and Go won't warn you about a typo: a case
// with the wrong name simply never runs.
//
// Three of the key names below are wrong. Bubblings presses space, up, up,
// enter, so the program should end up showing:
//
//	Kettle: on
//	Temperature: 90°C
//	Poured a cup at 90°C!
//
//	space: on/off • ↑/↓: temperature • enter: pour • q: quit
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	onStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5FFF87"))
	offStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5F87"))
	tempStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD75F"))
	helpStyle = lipgloss.NewStyle().Faint(true)
)

type model struct {
	on     bool
	temp   int
	status string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "spacebar":
			m.on = !m.on
		case "Up":
			m.temp = min(m.temp+10, 100)
		case "down":
			m.temp = max(m.temp-10, 40)
		case "return":
			if m.on {
				m.status = fmt.Sprintf("Poured a cup at %d°C!", m.temp)
			} else {
				m.status = "Turn the kettle on first."
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	state := offStyle.Render("off")
	if m.on {
		state = onStyle.Render("on")
	}
	s := "Kettle: " + state + "\n"
	s += "Temperature: " + tempStyle.Render(fmt.Sprintf("%d°C", m.temp)) + "\n"
	s += m.status + "\n\n"
	s += helpStyle.Render("space: on/off • ↑/↓: temperature • enter: pour • q: quit")
	return tea.NewView(s)
}

func main() {
	play.Run(model{temp: 70})
}
