// A textinput has a handful of fields you can set after New to make it fit
// the job:
//
//	input := textinput.New()
//	input.Prompt = "Name: "             // shown before the text ("> " by default)
//	input.Placeholder = "Ada Lovelace" // faint text shown while it's empty
//	input.CharLimit = 20               // stop accepting runes after 20
//	input.SetWidth(10)                 // scroll if the text is wider than 10
//
// And for secrets there's EchoMode:
//
//	input.EchoMode = textinput.EchoPassword // show EchoCharacter instead
//	input.EchoCharacter = '•'               // '*' by default
//
// EchoNormal (the default) shows the text, and EchoNone shows nothing at
// all, like sudo does. Value() still returns the real text either way.
//
// Our secret club's password field shows the password for everyone to
// see, and it accepts as many characters as you like. Passwords here are
// exactly 8 characters: limit the input to 8, and hide what's typed.
// Bubblings types "bubbletea123", so it should show:
//
//	🔒 Secret club
//
//	Password: ••••••••
//	8/8
//
//	enter: knock knock • esc: quit
package main

import (
	"fmt"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD75F"))
	countStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type model struct {
	input textinput.Model
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "enter", "esc", "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	count := fmt.Sprintf("%d/%d", len([]rune(m.input.Value())), m.input.CharLimit)
	return tea.NewView(titleStyle.Render("🔒 Secret club") + "\n\n" + m.input.View() + "\n" + countStyle.Render(count) + "\n\n" + helpStyle.Render("enter: knock knock • esc: quit"))
}

func main() {
	input := textinput.New()
	input.Prompt = "Password: "
	input.Placeholder = "8 characters"
	input.EchoCharacter = '•'
	// ??? limit the input to 8 characters, and hide them
	input.Focus()

	play.Run(model{input: input})
}
