// A menu lets you pick one thing. A checklist lets you pick many. To
// remember which items are checked, a map makes a handy "set":
//
//	selected map[int]bool   // index -> checked?
//
// Checking an item adds it to the set, unchecking removes it:
//
//	m.selected[i] = true      // add
//	delete(m.selected, i)     // remove
//	if m.selected[i] { ... }  // is it in there? (missing keys give false)
//	len(m.selected)           // how many are checked
//
// Careful: setting an entry to false does NOT remove it. len still counts
// it, so to uncheck an item, delete it.
//
// Two things to know about maps in a model:
//
//   - A map must be created before you write to it. A nil map panics on
//     write, which is why main below builds the model with
//     map[int]bool{} instead of leaving it out.
//   - Unlike a struct, a map is NOT copied when the model is copied. Every
//     copy of the model shares the same map. That's fine here, but it's
//     good to know.
//
// Pressing space should TOGGLE the item under the cursor: check it if it's
// unchecked, uncheck it if it's checked. Right now it can only check.
//
// Bubblings packs the Teapot, Cups and Biscuits, then goes back up and
// unpacks the Cups. The program should show:
//
//	Pack for the picnic:
//
//	  [x] Teapot
//	> [ ] Cups
//	  [x] Biscuits
//	  [ ] Blanket
//
//	2 of 4 packed
//
//	↑/↓: move • space: pack/unpack • q: quit
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD75F"))
	checkStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#5FFF87"))
	helpStyle   = lipgloss.NewStyle().Faint(true)
)

type model struct {
	items    []string
	cursor   int
	selected map[int]bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "space":
			// ??? this only ever checks.
			m.selected[m.cursor] = true
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	s := titleStyle.Render("Pack for the picnic:") + "\n\n"
	for i, item := range m.items {
		cursor := "  "
		if i == m.cursor {
			cursor = cursorStyle.Render("> ")
		}
		check := "[ ]"
		if m.selected[i] {
			check = checkStyle.Render("[x]")
		}
		s += cursor + check + " " + item + "\n"
	}
	s += fmt.Sprintf("\n%d of %d packed\n\n", len(m.selected), len(m.items))
	s += helpStyle.Render("↑/↓: move • space: pack/unpack • q: quit")
	return tea.NewView(s)
}

func main() {
	play.Run(model{
		items:    []string{"Teapot", "Cups", "Biscuits", "Blanket"},
		selected: map[int]bool{},
	})
}
