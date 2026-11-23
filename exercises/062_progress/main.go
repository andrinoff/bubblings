// The progress package draws progress bars. The simplest way to use one is
// as a pure drawing tool: you work out the percentage yourself and ask the
// bar to draw it.
//
//	bar := progress.New(progress.WithWidth(30), progress.WithFillCharacters('█', '░'))
//	bar.ViewAs(0.25) // "██████░░░░░░░░░░░░░░░░░░░  25%"
//
// The percentage is a float64 between 0.0 (empty) and 1.0 (full), and the
// width includes the number at the end. There are options to change the
// look, like colors and the characters used:
//
//	progress.WithColors(lipgloss.Color("#FF5FD2"), lipgloss.Color("#5FD7FF"))
//	progress.WithFillCharacters('█', '░')
//	progress.WithoutPercentage()
//
// Our chore tracker always shows 0%, even after two chores are done. Look
// closely at how it computes the percentage. In Go, dividing two ints gives
// an int, and the remainder is thrown away: 2/5 is 0, not 0.4. Converting
// the result to float64 afterwards is too late. Convert before dividing.
//
// Bubblings presses enter twice, so it should show:
//
//	Chores
//	  ✓ make tea
//	  ✓ feed the gopher
//	    water the plants
//	    fix the bug
//	    take a nap
//
//	██████████░░░░░░░░░░░░░░░  40%
//	enter: done • q: quit
package main

import (
	"strings"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	doneStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#5FFF87"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

var chores = []string{"make tea", "feed the gopher", "water the plants", "fix the bug", "take a nap"}

type model struct {
	done int
	bar  progress.Model
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "enter", "space":
			m.done = min(m.done+1, len(chores))
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Chores") + "\n")
	for i, c := range chores {
		if i < m.done {
			b.WriteString(doneStyle.Render("  ✓ "+c) + "\n")
		} else {
			b.WriteString("    " + c + "\n")
		}
	}

	percent := float64(m.done / len(chores))

	b.WriteString("\n" + m.bar.ViewAs(percent) + "\n")
	b.WriteString(helpStyle.Render("enter: done • q: quit"))
	return tea.NewView(b.String())
}

func main() {
	bar := progress.New(
		progress.WithWidth(30),
		progress.WithColors(lipgloss.Color("#FF5FD2"), lipgloss.Color("#5FD7FF")),
		progress.WithFillCharacters(progress.DefaultFullCharFullBlock, progress.DefaultEmptyCharBlock),
	)
	play.Run(model{bar: bar})
}
