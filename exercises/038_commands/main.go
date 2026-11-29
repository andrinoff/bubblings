// Update must be quick: Bubble Tea waits for it before it can draw the
// screen again. So what about slow things, like reading a file, calling a
// web API or waiting for a timer? You don't do them in Update. You hand
// them to Bubble Tea as a COMMAND:
//
//	type Cmd func() Msg
//
// A command is a function (hello again, 006) that does some work and
// returns a message describing the result. Bubble Tea runs it in the
// background and, when it finishes, sends that message to Update like any
// other message.
//
//	func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
//	    ...
//	    case "f":
//	        return m, crackCookie   // the function, not crackCookie()!
//	    ...
//	    case string:                // later: crackCookie's result arrives
//	        m.fortune = msg
//	}
//
// You've already used one command: tea.Quit. This time you'll write one.
// For a function to be a tea.Cmd it must match the type EXACTLY: no
// arguments, and it returns a tea.Msg. "Returns a string" isn't close
// enough, even though a string is a perfectly good message.
//
// Fix crackCookie so it's a real command. Bubblings presses "f", so the
// program should show:
//
//	Your fortune: You will write many beautiful TUIs.
//
//	f: crack a cookie • q: quit
package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var (
	fortuneStyle = lipgloss.NewStyle().Italic(true).Foreground(tone.Mustard)
	helpStyle    = lipgloss.NewStyle().Faint(true)
)

func crackCookie() string {
	return "You will write many beautiful TUIs."
}

type model struct {
	fortune string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "f":
			m.fortune = "cracking..."
			return m, crackCookie
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case string:
		m.fortune = msg
	}
	return m, nil
}

func (m model) View() tea.View {
	s := "Press f for a fortune cookie."
	if m.fortune != "" {
		s = "Your fortune: " + fortuneStyle.Render(m.fortune)
	}
	return tea.NewView(s + "\n\n" + helpStyle.Render("f: crack a cookie • q: quit"))
}

func main() {
	play.Run(model{})
}
