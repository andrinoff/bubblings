// Users type the strangest things. A textinput can check the text for you
// every time it changes. Give it a Validate function:
//
//	input.Validate = func(s string) error {
//	    if strings.Contains(s, " ") {
//	        return errors.New("no spaces, please")
//	    }
//	    return nil
//	}
//
// It's called with the whole text after every change. If it returns an
// error, the input keeps the text (so the user can fix it) and stores the
// error in its Err field. When the text is fine again, Err goes back to nil:
//
//	if m.input.Err != nil {
//	    s += "✗ " + m.input.Err.Error()
//	}
//
// Remember the type of Validate: func(string) error. A function with that
// signature can be assigned directly, no need to wrap it:
//
//	input.Validate = checkSpaces
//
// Our age field has a checkAge function, but it has two problems: it lets
// bad input through, and it's never given to the input. Bubblings types
// "4o" (oops, that's the letter o), so it should show:
//
//	How old is your gopher?
//
//	> 4o
//	✗ "4o" is not a number
//
//	enter: submit • esc: quit
package main

import (
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	errStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5F87"))
	okStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5FFF87"))
	helpStyle = lipgloss.NewStyle().Faint(true)
)

func checkAge(s string) error {
	if s == "" {
		return nil
	}
	if _, err := strconv.Atoi(s); err != nil {
		return nil // ??? that's not a number!
	}
	return nil
}

type model struct {
	input textinput.Model
	age   string
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "enter":
			if m.input.Err == nil && m.input.Value() != "" {
				m.age = m.input.Value()
				return m, tea.Quit
			}
			return m, nil
		case "esc", "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	if m.age != "" {
		return tea.NewView(fmt.Sprintf("Your gopher is %s. Happy birthday!", okStyle.Render(m.age)))
	}
	s := "How old is your gopher?\n\n" + m.input.View() + "\n"
	if m.input.Err != nil {
		s += errStyle.Render("✗ " + m.input.Err.Error())
	}
	return tea.NewView(s + "\n\n" + helpStyle.Render("enter: submit • esc: quit"))
}

func main() {
	input := textinput.New()
	input.Placeholder = "in years"
	// ??? give checkAge to the input
	input.Focus()

	play.Run(model{input: input})
}
