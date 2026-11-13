// tea.Tick fires exactly ONCE. So how do you build a clock, a countdown or
// an animation that ticks over and over? You re-arm it: every time a tick
// message arrives, Update returns a brand new tick command.
//
//	func tick() tea.Cmd {
//	    return tea.Tick(time.Second, func(time.Time) tea.Msg {
//	        return tickMsg{}
//	    })
//	}
//
//	case tickMsg:
//	    m.frame++
//	    return m, tick()   // see you next tick!
//
// To stop the loop, simply don't return another tick. No timers to cancel,
// nothing to clean up: when no tick is waiting, nothing comes back.
//
// This countdown starts in Init, counts 3, 2, 1, and then quits. Except it
// gets stuck after the first tick. Keep it going! Bubblings doesn't press
// any keys. The program should end with:
//
//	Liftoff! The teapot is in orbit.
package main

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	countStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD75F"))
	doneStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type tickMsg struct{}

func tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

type model struct {
	left int
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		m.left--
		if m.left == 0 {
			return m, tea.Quit
		}
		// ??? keep the countdown going
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.left == 0 {
		return tea.NewView(doneStyle.Render("Liftoff! The teapot is in orbit."))
	}
	s := fmt.Sprintf("Teapot launch in %s...", countStyle.Render(fmt.Sprint(m.left)))
	return tea.NewView(s + "\n\n" + helpStyle.Render("q: abort"))
}

func main() {
	play.Run(model{left: 3})
}
