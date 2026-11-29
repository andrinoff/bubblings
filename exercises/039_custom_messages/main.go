// In 038 the command returned a plain string. That works... until a second
// command also returns a string. Now Update gets a string and has no idea
// who sent it or what it means.
//
// The fix is to give every kind of message its own type. They cost one
// line each:
//
//	type orderReadyMsg struct {
//	    number int
//	    drink  string
//	}
//
//	type tipMsg int
//
// A command returns one of them, and the type switch in Update tells them
// apart for free. Inside each case, msg has that exact type, fields and
// all. The convention is to end message type names with "Msg", just like
// Bubble Tea's own tea.KeyPressMsg and tea.WindowSizeMsg.
//
// Someone half-converted this program to a custom message type and forgot
// the switch. Fix it so that after bubblings presses "o" you see:
//
//	Order #7: matcha latte is ready!
//
//	o: order • q: quit
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var (
	readyStyle = lipgloss.NewStyle().Bold(true).Foreground(tone.Julep)
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type orderReadyMsg struct {
	number int
	drink  string
}

func brewOrder() tea.Msg {
	return orderReadyMsg{number: 7, drink: "matcha latte"}
}

type model struct {
	brewing bool
	ready   orderReadyMsg
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "o":
			m.brewing = true
			return m, brewOrder
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case string:
		m.brewing = false
		m.ready = msg
	}
	return m, nil
}

func (m model) View() tea.View {
	s := "What can I get you?"
	if m.brewing {
		s = "Brewing your order..."
	}
	if m.ready.number != 0 {
		s = readyStyle.Render(fmt.Sprintf("Order #%d: %s is ready!", m.ready.number, m.ready.drink))
	}
	return tea.NewView(s + "\n\n" + helpStyle.Render("o: order • q: quit"))
}

func main() {
	play.Run(model{})
}
