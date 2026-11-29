// Commands do the risky stuff: files, networks, other programs. Things go
// wrong. A command can't return an error to Update directly. All it can
// return is a message, so the error has to travel AS a message.
//
// The common Bubble Tea pattern is a small wrapper type:
//
//	type errMsg struct{ err error }
//
//	func (e errMsg) Error() string { return e.err.Error() }
//
// The command wraps any error it runs into:
//
//	if err != nil {
//	    return errMsg{err}
//	}
//
// and Update catches it with case errMsg, keeps it in the model, and View
// shows it to the user.
//
// Why wrap it at all? Because the type switch matches on the exact type.
// A bare error from os or errors.New has some other type, sails past
// case errMsg, and quietly disappears.
//
// The kettle is empty, but this program keeps "boiling" forever. Make sure
// the error reaches Update. Bubblings presses "b", so you should see:
//
//	Oh no: the kettle is empty
//
//	b: boil • q: quit
package main

import (
	"errors"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	errStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5F87"))
	okStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5FFF87"))
	helpStyle = lipgloss.NewStyle().Faint(true)
)

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

type boiledMsg struct{}

func checkKettle() error {
	return errors.New("the kettle is empty")
}

func boilWater() tea.Msg {
	if err := checkKettle(); err != nil {
		return err // ???
	}
	return boiledMsg{}
}

type model struct {
	status string
	err    error
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "b":
			m.status = "Boiling..."
			m.err = nil
			return m, boilWater
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case boiledMsg:
		m.status = okStyle.Render("The water is boiling!")
	case errMsg:
		m.err = msg
	}
	return m, nil
}

func (m model) View() tea.View {
	s := m.status
	if s == "" {
		s = "Ready when you are."
	}
	if m.err != nil {
		s = errStyle.Render("Oh no: " + m.err.Error())
	}
	return tea.NewView(s + "\n\n" + helpStyle.Render("b: boil • q: quit"))
}

func main() {
	play.Run(model{})
}
