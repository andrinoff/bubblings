// Every message reaches Update as a tea.Msg, which (just like in 005) can be
// anything at all. A type switch tells you what you actually got:
//
//	switch msg := msg.(type) {
//	case tea.KeyPressMsg:
//	    // a key was pressed
//	case tea.WindowSizeMsg:
//	    // the terminal was resized
//	}
//
// Bubble Tea v2 has two kinds of key messages:
//
//	tea.KeyPressMsg     a key went down. This is the one you want, nearly
//	                    always.
//	tea.KeyReleaseMsg   a key came back up. Most terminals never send these
//	                    unless you specially ask for them, so a program
//	                    that waits for them waits forever.
//
// (There's also tea.KeyMsg, an interface that matches both.)
//
// This program is supposed to show the last key you pressed, but it seems
// deaf. Bubblings presses "h", "i" and "space", so it should show:
//
//	You pressed: space
//	Keys so far: 3
//
//	q: quit
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var (
	keyStyle  = lipgloss.NewStyle().Bold(true).Foreground(tone.Mustard)
	helpStyle = lipgloss.NewStyle().Faint(true)
)

type model struct {
	last  string
	count int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyReleaseMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		m.last = msg.String()
		m.count++
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.count == 0 {
		return tea.NewView("Press any key!\n\n" + helpStyle.Render("q: quit"))
	}
	s := fmt.Sprintf("You pressed: %s\nKeys so far: %d\n\n", keyStyle.Render(m.last), m.count)
	return tea.NewView(s + helpStyle.Render("q: quit"))
}

func main() {
	play.Run(model{})
}
