// Lots of programs need to wait: a timer, an animation frame, a "saved!"
// message that disappears after a moment. Bubble Tea's tool for that is
// tea.Tick:
//
//	func Tick(d time.Duration, fn func(time.Time) Msg) Cmd
//
// Read that signature slowly. Tick takes:
//
//	d    how long to wait
//	fn   a function that turns the moment the timer fired into a message
//
// and gives you back a command. When the time is up, Bubble Tea calls fn
// with the current time, and the message it returns goes to Update:
//
//	type doneMsg struct{}
//
//	return m, tea.Tick(time.Second, func(t time.Time) tea.Msg {
//	    return doneMsg{}
//	})
//
// You don't have to use the time. You do have to accept it, because fn must
// match that function type exactly (just like a tea.Cmd in 038). If you
// don't need a parameter, you can leave its name out: func(time.Time).
//
// Steeping only takes 80 milliseconds in bubblings (we're in a hurry).
// Bubblings presses "s" and waits, so you should see:
//
//	Your tea is ready!
//
//	s: steep • q: quit
package main

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	waitStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD75F"))
	readyStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5FFF87"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type readyMsg struct{}

func teaReady() tea.Msg {
	return readyMsg{}
}

type model struct {
	status string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case readyMsg:
		m.status = readyStyle.Render("Your tea is ready!")
	case tea.KeyPressMsg:
		switch msg.String() {
		case "s":
			m.status = waitStyle.Render("Steeping...")
			return m, tea.Tick(80*time.Millisecond, teaReady)
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	s := m.status
	if s == "" {
		s = "Fancy a cup?"
	}
	return tea.NewView(s + "\n\n" + helpStyle.Render("s: steep • q: quit"))
}

func main() {
	play.Run(model{})
}
