// A stopwatch counts up. The stopwatch component keeps track of the
// elapsed time and ticks to keep its View fresh:
//
//	sw := stopwatch.New()                                         // ticks every second
//	sw := stopwatch.New(stopwatch.WithInterval(time.Millisecond)) // for a fancy one
//
// You control it with commands, not by changing it directly:
//
//	sw.Start()  // returns a tea.Cmd that starts it
//	sw.Stop()   // returns a tea.Cmd that stops it
//	sw.Toggle() // Start or Stop, whichever makes sense
//	sw.Reset()  // back to zero
//
// Why commands? The stopwatch's ticks are messages that it sends to
// itself, and starting and stopping are messages too. Calling Start does
// NOTHING on its own: it only builds the command. Bubble Tea has to run
// that command, which means you have to return it from Update:
//
//	return m, m.sw.Toggle()
//
// The messages it produces then come back through your Update, and you pass
// them on with m.sw.Update(msg) as usual. sw.Running() tells you whether
// it's going, and sw.Elapsed() how long it's been running.
//
// Our breath-holding stopwatch doesn't start when you press space.
// Bubblings presses space once, so it should show:
//
//	⏱  0s
//
//	running • space: start/stop • r: reset • q: quit
package main

import (
	"charm.land/bubbles/v2/stopwatch"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var (
	timeStyle = lipgloss.NewStyle().Bold(true).Foreground(tone.Lichen)
	helpStyle = lipgloss.NewStyle().Faint(true)
)

type model struct {
	sw stopwatch.Model
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "space":
			m.sw.Toggle()
			return m, nil
		case "r":
			return m, m.sw.Reset()
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.sw, cmd = m.sw.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	state := "paused"
	if m.sw.Running() {
		state = "running"
	}
	return tea.NewView("⏱  " + timeStyle.Render(m.sw.View()) + "\n\n" +
		helpStyle.Render(state+" • space: start/stop • r: reset • q: quit"))
}

func main() {
	play.Run(model{sw: stopwatch.New()})
}
