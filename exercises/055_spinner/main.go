// A spinner tells the user "I'm working on it". The spinner package gives
// you one, with lots of styles to pick from:
//
//	s := spinner.New(spinner.WithSpinner(spinner.Dot))
//
// A spinner is an animation, and in Bubble Tea animations are made of
// messages. The spinner shows one frame at a time. Each time it receives a
// spinner.TickMsg, it moves to the next frame and returns a command that
// sends the NEXT TickMsg a moment later. It's a little loop:
//
//	TickMsg -> spinner.Update -> next frame + "tick again soon" command
//	    ^                                            |
//	    +--------------------------------------------+
//
// Two things keep that loop going, and both are your job.
//
// First, something has to send the very first tick. That's what the
// spinner's Tick method is for. It's a tea.Cmd, so return it from Init:
//
//	func (m model) Init() tea.Cmd { return m.spinner.Tick }
//
// Second, every TickMsg has to reach the spinner, and the command it returns
// has to go back to Bubble Tea, or the loop stops after one frame:
//
//	case spinner.TickMsg:
//	    var cmd tea.Cmd
//	    m.spinner, cmd = m.spinner.Update(msg)
//	    return m, cmd
//
// Our spinner shows the phases of the moon, and our app waits for the full
// moon. But the moon never moves. Fix both parts of the loop. The program
// should end with:
//
//	🌕 The moon is full. Time to howl!
package main

import (
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	textStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#B2B2B2"))
	doneStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD75F"))
)

type model struct {
	spinner spinner.Model
	ticks   int
}

func (m model) Init() tea.Cmd {
	return nil // ??? start the spinner
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case spinner.TickMsg:
		m.spinner, _ = m.spinner.Update(msg)
		m.ticks++
		if m.ticks == 4 {
			// Four ticks after the new moon, the spinner shows its fifth
			// frame: the full moon. We're done!
			return m, tea.Quit
		}
		return m, nil // ??? keep the loop going
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.ticks == 4 {
		return tea.NewView("🌕 " + doneStyle.Render("The moon is full. Time to howl!"))
	}
	return tea.NewView(m.spinner.View() + textStyle.Render(" Waiting for the full moon… (q to give up)"))
}

func main() {
	play.Run(model{spinner: spinner.New(spinner.WithSpinner(spinner.Moon))})
}
