// A progress bar can also animate: instead of jumping from 25% to 50%, it
// glides there on a spring. To get that, let the bar keep track of the
// percentage itself:
//
//	cmd := m.bar.SetPercent(0.5)  // or IncrPercent(0.25), DecrPercent(…)
//	return m, cmd
//
// SetPercent only sets the TARGET. The command it returns starts the
// animation, which works just like the spinner's: the bar receives a
// progress.FrameMsg, moves a little closer to the target, and returns a
// command for the next frame, until it gets there. So the bar needs to see
// every FrameMsg:
//
//	case progress.FrameMsg:
//	    var cmd tea.Cmd
//	    m.bar, cmd = m.bar.Update(msg)
//	    return m, cmd
//
// To draw the animated bar, call View instead of ViewAs. A few more
// helpers:
//
//	m.bar.Percent()      // the target percentage
//	m.bar.IsAnimating()  // false once the bar has reached its target
//
// Our installer sets the percentage, but the bar never moves. Bubblings
// presses space four times and then waits a moment, so it should show:
//
//	Installing bubbles…
//
//	✓ All 4 packages installed!
package main

import (
	"fmt"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	doneStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5FFF87"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

var packages = []string{"key", "help", "spinner", "progress"}

type model struct {
	bar       progress.Model
	installed int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "space":
			if m.installed == len(packages) {
				return m, nil
			}
			m.installed++
			cmd := m.bar.IncrPercent(1.0 / float64(len(packages)))
			return m, cmd
		case "q", "ctrl+c":
			return m, tea.Quit
		}
		// ??? the bar animates with progress.FrameMsg messages
	}
	return m, nil
}

func (m model) View() tea.View {
	s := titleStyle.Render("Installing bubbles…") + "\n\n"
	if m.bar.Percent() == 1 && !m.bar.IsAnimating() {
		return tea.NewView(s + doneStyle.Render(fmt.Sprintf("✓ All %d packages installed!", len(packages))))
	}
	next := "all done"
	if m.installed < len(packages) {
		next = "space: install " + packages[m.installed]
	}
	return tea.NewView(s + m.bar.View() + "\n\n" + helpStyle.Render(next+" • q: quit"))
}

func main() {
	bar := progress.New(progress.WithDefaultBlend(), progress.WithWidth(40))
	play.Run(model{bar: bar})
}
