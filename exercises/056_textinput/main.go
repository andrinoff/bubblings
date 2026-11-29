// Time for a real component: textinput, a one-line text field with a
// cursor, just like the ones on the web.
//
// Using a Bubbles component always looks the same. The component is a model
// of its own, so you keep it as a field in YOUR model:
//
//	type model struct {
//	    input textinput.Model
//	}
//
// You create it with New, and you give it a turn in your Update by passing
// messages along and keeping what comes back:
//
//	var cmd tea.Cmd
//	m.input, cmd = m.input.Update(msg)
//	return m, cmd
//
// And you show it by calling its View inside yours.
//
// A text input only listens to the keyboard when it has focus. That's how
// one screen can have several inputs without every key landing in all of
// them:
//
//	input := textinput.New()
//	input.Focus()
//
// Focus changes the input it's called on, so call it before you hand the
// input to your model, or on m.input inside Update. (It also returns a
// command that starts the cursor blinking. Our Init starts the blinking
// with textinput.Blink instead, so we can ignore it here.)
//
// When the user is done, Value returns what they typed.
//
// Our greeter can't hear anything. The input is never focused, and Update
// never passes messages along. Fix both. Bubblings types "Gopher" and
// presses enter, so it should show:
//
//	Hello, Gopher! 👋
package main

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(tone.Cheeky)
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type model struct {
	input textinput.Model
	name  string
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "enter":
			m.name = m.input.Value()
			return m, tea.Quit
		case "esc", "ctrl+c":
			return m, tea.Quit
		}
	}
	// ??? let the text input handle every other message
	return m, nil
}

func (m model) View() tea.View {
	if m.name != "" {
		return tea.NewView("Hello, " + titleStyle.Render(m.name) + "! 👋")
	}
	return tea.NewView("What's your name?\n\n" + m.input.View() + "\n\n" + helpStyle.Render("enter: say hi • esc: quit"))
}

func main() {
	input := textinput.New()
	// ??? the input needs focus to receive keys

	play.Run(model{input: input})
}
