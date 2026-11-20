// Menus are everywhere in terminal apps: a list of choices and a cursor
// you move with the arrow keys. The model only needs two things:
//
//	items  []string   the choices
//	cursor int        the index of the highlighted one
//
// Moving the cursor is just cursor++ and cursor--. The tricky part is the
// edges. A slice with 3 items has the indexes 0, 1 and 2, so the cursor
// must never go below 0 or above len(items)-1:
//
//	case "up":
//	    if m.cursor > 0 {
//	        m.cursor--
//	    }
//
// If the cursor slips past the end, m.items[m.cursor] will crash the
// program with an "index out of range" panic. (In this exercise the final
// "up" hides the crash: the cursor just ends up one item too low, so you
// get the wrong drink instead.)
//
// Bubblings presses down four times (more than it should be able to go),
// then up, then enter. The program should end with:
//
//	Good choice: Black tea!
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

type model struct {
	items  []string
	cursor int
	chosen string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items) {
				m.cursor++
			}
		case "enter":
			m.chosen = m.items[m.cursor]
			return m, tea.Quit
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.chosen != "" {
		return tea.NewView(titleStyle.Render("Good choice: " + m.chosen + "!"))
	}
	s := titleStyle.Render("What would you like to drink?") + "\n\n"
	for i, item := range m.items {
		if i == m.cursor {
			s += selectedStyle.Render("> "+item) + "\n"
		} else {
			s += "  " + item + "\n"
		}
	}
	s += "\n" + helpStyle.Render("↑/↓: move • enter: choose • q: quit")
	return tea.NewView(s)
}

func main() {
	play.Run(model{items: []string{"Green tea", "Black tea", "Oolong"}})
}
