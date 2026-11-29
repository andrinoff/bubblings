// Time to run a real Bubble Tea program!
//
// Normally you start one like this:
//
//	p := tea.NewProgram(model{})
//	p.Run()
//
// tea.NewProgram takes over the terminal, calls Init, and then loops: wait
// for a message, call Update, call View, draw the result. It keeps going
// until something tells it to quit.
//
// In bubblings we write play.Run(model{}) instead. It's a tiny wrapper with
// a secret:
//
//   - When YOU run the exercise (go run ./exercises/028_first_program), it
//     does exactly what tea.NewProgram(model{}).Run() does. A real,
//     interactive program.
//   - When bubblings CHECKS the exercise, there's no one at the keyboard.
//     So play.Run pretends: it calls Init, sends a window size, "presses"
//     a few scripted keys, and then prints whatever your View returns.
//
// Speaking of View: it doesn't return a plain string. It returns a tea.View,
// a struct that holds the screen content plus some settings for the
// terminal (we'll meet those soon). The easiest way to make one is:
//
//	tea.NewView("some text")
//
// The View below won't compile. Fix it so the program shows:
//
//	Hello from Bubble Tea!
//
//	q: quit
//
// (The quit key is already handled for you. We'll see how it works in the
// very next exercise.)
package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(tone.Cheeky)
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type model struct{}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "q" {
		return m, tea.Quit
	}
	return m, nil
}

func (m model) View() tea.View {
	s := titleStyle.Render("Hello from Bubble Tea!") + "\n\n" + helpStyle.Render("q: quit")
	return s
}

func main() {
	play.Run(model{})
}
