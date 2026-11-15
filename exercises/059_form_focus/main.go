// Real forms have more than one field. Since a text input only listens
// while it's focused, a form is just a slice of inputs where exactly ONE is
// focused at a time:
//
//	type model struct {
//	    inputs []textinput.Model
//	    focus  int // the index of the focused input
//	}
//
// You can pass every message to every input. The blurred ones ignore it:
//
//	for i := range m.inputs {
//	    m.inputs[i], cmd = m.inputs[i].Update(msg)
//	    cmds = append(cmds, cmd)
//	}
//	return m, tea.Batch(cmds...)
//
// (Notice m.inputs[i] and not a range variable: a range variable is a
// copy, and the updated copy would be thrown away.)
//
// Moving to the next field takes two steps: Blur the field you're leaving,
// then Focus the one you're entering. Focus returns a command that starts
// the cursor blinking there:
//
//	m.inputs[m.focus].Blur()
//	m.focus = (m.focus + 1) % len(m.inputs)
//	return m, m.inputs[m.focus].Focus()
//
// Our sign-up form forgets one of those steps, so after pressing tab, the
// keys land in two fields at once. Bubblings types "Ada", presses tab, types
// "ada@example.com" and presses enter, so it should show:
//
//	✓ Signed up!
//
//	Name:  Ada
//	Email: ada@example.com
package main

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5FFF87"))
	focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5FD2"))
	labelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262"))
	helpStyle    = lipgloss.NewStyle().Faint(true)
)

var labels = []string{"Name: ", "Email:"}

type model struct {
	inputs []textinput.Model
	focus  int
	done   bool
}

func newModel() model {
	m := model{inputs: make([]textinput.Model, len(labels))}
	for i := range m.inputs {
		m.inputs[i] = textinput.New()
		m.inputs[i].Prompt = " "
	}
	m.inputs[0].Placeholder = "Ada Lovelace"
	m.inputs[1].Placeholder = "ada@example.com"
	m.inputs[0].Focus()
	return m
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "tab":
			// ??? leave the current field properly
			m.focus = (m.focus + 1) % len(m.inputs)
			return m, m.inputs[m.focus].Focus()
		case "enter":
			m.done = true
			return m, tea.Quit
		case "esc", "ctrl+c":
			return m, tea.Quit
		}
	}

	cmds := make([]tea.Cmd, len(m.inputs))
	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return m, tea.Batch(cmds...)
}

func (m model) View() tea.View {
	var b strings.Builder
	if m.done {
		b.WriteString(titleStyle.Render("✓ Signed up!") + "\n\n")
		for i, in := range m.inputs {
			b.WriteString(labels[i] + " " + in.Value() + "\n")
		}
		return tea.NewView(b.String())
	}
	b.WriteString("Join the bubble club\n\n")
	for i, in := range m.inputs {
		label := labelStyle.Render(labels[i])
		if i == m.focus {
			label = focusedStyle.Render(labels[i])
		}
		b.WriteString(label + in.View() + "\n")
	}
	b.WriteString("\n" + helpStyle.Render("tab: next field • enter: sign up • esc: quit"))
	return tea.NewView(b.String())
}

func main() {
	play.Run(newModel())
}
