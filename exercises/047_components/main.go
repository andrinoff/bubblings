// As programs grow, one giant model gets messy. The Bubble Tea way is to
// split the UI into smaller "components", each with its own little model,
// Update and View, and let a parent model hold them:
//
//	type model struct {
//	    sugar stepper
//	    milk  stepper
//	}
//
// Bubble Tea only talks to the parent. So the parent passes messages down
// to its children, keeps the updated children it gets back (003 again!),
// and builds its View out of theirs:
//
//	m.sugar, cmd = m.sugar.Update(msg)
//	...
//	return lipgloss.JoinHorizontal(lipgloss.Top, m.sugar.View(), m.milk.View())
//
// Notice that the children's Update returns a stepper, not a tea.Model.
// Components don't need to be full tea.Models. The parent knows their
// exact type, so it gets the exact type back. (The components you'll meet
// in the Bubbles library work exactly like this.)
//
// The parent forwards each message to every child that might care, and
// each child decides for itself whether to react. Here, only the focused
// stepper responds to the arrow keys.
//
// The milk stepper never changes, no matter what you press. Bubblings
// presses up, up, tab, up, up, up. The program should show:
//
//	╭─────────╮╭─────────╮
//	│ Sugar   ││ Milk    │
//	│ 2       ││ 3       │
//	╰─────────╯╰─────────╯
//
//	↑/↓: change • tab: switch • q: quit
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#585858")).
			Padding(0, 1).
			Width(11)
	focusedBoxStyle = boxStyle.BorderForeground(lipgloss.Color("#FF5FD2"))
	valueStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD75F"))
	helpStyle       = lipgloss.NewStyle().Faint(true)
)

// stepper is a tiny component: a number you can change with the arrows.
type stepper struct {
	label   string
	value   int
	focused bool
}

func (s stepper) Update(msg tea.Msg) (stepper, tea.Cmd) {
	if !s.focused {
		return s, nil
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "up":
			s.value++
		case "down":
			s.value = max(s.value-1, 0)
		}
	}
	return s, nil
}

func (s stepper) View() string {
	style := boxStyle
	if s.focused {
		style = focusedBoxStyle
	}
	return style.Render(s.label + "\n" + valueStyle.Render(fmt.Sprint(s.value)))
}

type model struct {
	sugar stepper
	milk  stepper
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.sugar.focused = !m.sugar.focused
			m.milk.focused = !m.milk.focused
			return m, nil
		}
	}

	var sugarCmd, milkCmd tea.Cmd
	m.sugar, sugarCmd = m.sugar.Update(msg)
	// ??? the milk never hears a thing
	return m, tea.Batch(sugarCmd, milkCmd)
}

func (m model) View() tea.View {
	boxes := lipgloss.JoinHorizontal(lipgloss.Top, m.sugar.View(), m.milk.View())
	return tea.NewView(boxes + "\n\n" + helpStyle.Render("↑/↓: change • tab: switch • q: quit"))
}

func main() {
	play.Run(model{
		sugar: stepper{label: "Sugar", focused: true},
		milk:  stepper{label: "Milk"},
	})
}
