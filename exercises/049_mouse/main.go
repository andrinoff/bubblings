// Terminals can report the mouse too! It's off by default, because a
// program that grabs the mouse stops you from selecting text the usual way.
// You switch it on in the View (it's one of those tea.View fields from 036):
//
//	v := tea.NewView(s)
//	v.MouseMode = tea.MouseModeCellMotion   // clicks, releases, wheel, drags
//
// (tea.MouseModeAllMotion also reports every movement, even with no button
// held down. tea.MouseModeNone, the default, turns it all off.)
//
// Then clicks arrive in Update as a tea.MouseClickMsg:
//
//	case tea.MouseClickMsg:
//	    if msg.Button == tea.MouseLeft {
//	        // msg.X is the column, msg.Y is the row
//	    }
//
// X and Y count cells, starting at 0 in the top left corner of the
// terminal window. In the alt screen (remember 036?) your View starts
// there too, so the first line of your View is row 0, the second is row 1,
// and so on. That's why this program uses the alt screen.
// To find out what was clicked, compare them with where you drew things.
//
// Two things are wrong here: the mouse is never switched on, and the
// clicks miss the cups. Bubblings clicks the first cup, then the second
// one twice, then the third. Each cup is 3 cells wide, with 1 cell of space
// between cups. The program should show:
//
//	Click a cup to fill it:
//
//	[~] [ ] [~]
//
//	2 of 3 cups filled • q: quit
package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	fullStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#D7875F"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

// The row the cups are drawn on. The title is line 1, then a blank line,
// then the cups.
const cupRow = 3

type model struct {
	cups [3]bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft && msg.Y == cupRow {
			// Each cup takes 3 cells plus 1 cell of space.
			i := msg.X / 4
			if i < len(m.cups) && msg.X%4 < 3 {
				m.cups[i] = !m.cups[i]
			}
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var cups []string
	filled := 0
	for _, full := range m.cups {
		if full {
			cups = append(cups, fullStyle.Render("[~]"))
			filled++
		} else {
			cups = append(cups, "[ ]")
		}
	}
	s := titleStyle.Render("Click a cup to fill it:") + "\n\n"
	s += strings.Join(cups, " ") + "\n\n"
	s += helpStyle.Render(fmt.Sprintf("%d of %d cups filled • q: quit", filled, len(m.cups)))

	v := tea.NewView(s)
	v.AltScreen = true
	v.MouseMode = ???
	return v
}

func main() {
	play.Run(model{})
}
