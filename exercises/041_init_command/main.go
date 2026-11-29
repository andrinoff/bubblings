// We've been returning nil from Init this whole time. But Init returns a
// tea.Cmd, and it's the perfect place to start work the program needs
// right away: load a file, fetch some data, start a timer.
//
//	func (m model) Init() tea.Cmd {
//	    return loadMenu
//	}
//
// Bubble Tea calls Init once at startup and runs whatever command it gets
// back. Meanwhile View is already on screen, so show something friendly
// (like "Loading...") until the result arrives in Update.
//
// Notice Init only returns a command. It doesn't return a model, so it
// can't change the model itself. Results always come back through Update.
//
// This program shows the loading message forever, because nobody ever
// starts loading. Bubblings doesn't press any keys this time. It should
// show:
//
//	Today's menu:
//	  • Sencha
//	  • Genmaicha
//	  • Hojicha
//
//	q: quit
package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	bulletStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#5FFF87"))
	helpStyle   = lipgloss.NewStyle().Faint(true)
)

type menuMsg []string

func loadMenu() tea.Msg {
	return menuMsg{"Sencha", "Genmaicha", "Hojicha"}
}

type model struct {
	menu []string
}

func (m model) Init() tea.Cmd {
	return nil // ??? start loading the menu right away
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case menuMsg:
		m.menu = msg
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.menu == nil {
		return tea.NewView("Loading the menu...\n\n" + helpStyle.Render("q: quit"))
	}
	s := titleStyle.Render("Today's menu:") + "\n"
	for _, item := range m.menu {
		s += bulletStyle.Render("  • ") + item + "\n"
	}
	return tea.NewView(s + "\n" + helpStyle.Render("q: quit"))
}

func main() {
	play.Run(model{})
}
