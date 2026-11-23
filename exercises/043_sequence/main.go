// tea.Batch runs commands all at once, in no particular order. Sometimes
// order matters: you can't steep the tea before the water boils. For that
// there's tea.Sequence:
//
//	return m, tea.Sequence(first, second, third)
//
// Sequence runs the first command and waits for it to finish. Only then
// does it start the second, and so on, so their messages reach Update in
// that order.
//
// tea.Quit is a command too, so it can go in a sequence. That's the
// classic way to finish some work and THEN quit:
//
//	return m, tea.Sequence(saveFile, tea.Quit)
//
// With tea.Batch, the program might quit before the file is saved! But be
// careful where you put it: once tea.Quit runs, the program is over, and
// anything after it in the sequence never happens.
//
// Somebody quits a little too early here. Bubblings presses enter, and the
// program should end with:
//
//	Making tea:
//	  1. boil the water
//	  2. steep the leaves
//	  3. pour a cup
//
//	Enjoy!
package main

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	stepStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#5FD7FF"))
	doneStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5FFF87"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type stepMsg string

// step makes a command that takes a moment, then reports what it did.
func step(what string) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(100 * time.Millisecond)
		return stepMsg(what)
	}
}

var (
	boil  = step("boil the water")
	steep = step("steep the leaves")
	pour  = step("pour a cup")
)

type model struct {
	log []string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case stepMsg:
		m.log = append(m.log, string(msg))
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			return m, tea.Sequence(boil, steep, tea.Quit, pour)
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if len(m.log) == 0 {
		return tea.NewView("Ready to make tea?\n\n" + helpStyle.Render("enter: make tea • q: quit"))
	}
	s := titleStyle.Render("Making tea:") + "\n"
	for i, line := range m.log {
		s += stepStyle.Render(fmt.Sprintf("  %d. ", i+1)) + line + "\n"
	}
	if len(m.log) == 3 {
		s += "\n" + doneStyle.Render("Enjoy!")
	}
	return tea.NewView(s)
}

func main() {
	play.Run(model{})
}
