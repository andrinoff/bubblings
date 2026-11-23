// Init and Update can only return ONE command. So what if you need to start
// several things at once?
//
//	return tea.Batch(checkKettle, checkCups, checkLeaves)    // from Init
//	return m, tea.Batch(saveFile, showToast)                 // from Update
//
// tea.Batch bundles any number of commands into a single command. Bubble Tea
// runs them all at the same time, and each one's message arrives in Update
// whenever it's done. Because they run at the same time, there's no telling
// which finishes first, so don't count on any order.
//
// (tea.Batch happily skips nil commands too, which is handy when some of
// your commands are optional.)
//
// Tea time needs three checks, but Init only starts one of them. Batch them
// all. Bubblings doesn't press any keys. You should see:
//
//	Getting ready for tea time:
//	  ✓ kettle
//	  ✓ cups
//	  ✓ leaves
//
//	All set! • q: quit
package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	doneStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#5FFF87"))
	waitStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD75F"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type checkedMsg string

func checkKettle() tea.Msg { return checkedMsg("kettle") }
func checkCups() tea.Msg   { return checkedMsg("cups") }
func checkLeaves() tea.Msg { return checkedMsg("leaves") }

var things = []string{"kettle", "cups", "leaves"}

type model struct {
	done map[string]bool
}

func (m model) Init() tea.Cmd {
	// ??? Only one of the three checks ever starts.
	return checkKettle
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case checkedMsg:
		m.done[string(msg)] = true
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	s := titleStyle.Render("Getting ready for tea time:") + "\n"
	for _, t := range things {
		if m.done[t] {
			s += doneStyle.Render("  ✓ ") + t + "\n"
		} else {
			s += waitStyle.Render("  … ") + t + "\n"
		}
	}
	status := "Checking..."
	if len(m.done) == len(things) {
		status = "All set!"
	}
	return tea.NewView(s + "\n" + status + helpStyle.Render(" • q: quit"))
}

func main() {
	play.Run(model{done: map[string]bool{}})
}
