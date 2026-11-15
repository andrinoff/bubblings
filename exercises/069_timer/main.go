// The timer component counts down. You give it a duration, and it ticks
// until it reaches zero:
//
//	t := timer.New(30*time.Second)                                    // ticks every second
//	t := timer.New(5*time.Second, timer.WithInterval(100*time.Millisecond)) // ticks faster
//
// Like the spinner, it runs on messages. Its Init method returns the first
// tick, so return that from your Init (or Batch it with your other
// commands):
//
//	func (m model) Init() tea.Cmd { return m.timer.Init() }
//
// Then forward its timer.TickMsg messages, and keep the command that comes
// back, so it can schedule the next tick. t.View() shows the time left,
// like "4.2s".
//
// When the time is up, the timer sends one more message: timer.TimeoutMsg.
// That's your cue to do something:
//
//	case timer.TimeoutMsg:
//	    m.done = true
//
// (There's also Start, Stop and Toggle for pausing, and Timedout() to ask
// whether it's finished.)
//
// Our tea timer never starts, and even if it did, nobody would notice when
// it's done. Bubblings waits for the timer to finish, so it should show:
//
//	🍵 Your tea is ready!
package main

import (
	"time"

	"charm.land/bubbles/v2/timer"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	timeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#87D787"))
	doneStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD75F"))
	helpStyle = lipgloss.NewStyle().Faint(true)
)

type model struct {
	timer timer.Model
	done  bool
}

func (m model) Init() tea.Cmd {
	return nil // ??? start the timer
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case timer.TickMsg:
		var cmd tea.Cmd
		m.timer, cmd = m.timer.Update(msg)
		return m, cmd
		// ??? notice when the time is up
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.done {
		return tea.NewView(doneStyle.Render("🍵 Your tea is ready!"))
	}
	return tea.NewView("Steeping… " + timeStyle.Render(m.timer.View()) + " left\n\n" + helpStyle.Render("q: quit"))
}

func main() {
	t := timer.New(2*time.Second, timer.WithInterval(100*time.Millisecond))
	play.Run(model{timer: t})
}
