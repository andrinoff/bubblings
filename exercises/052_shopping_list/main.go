// Time to put it all together! This is a small but complete Bubble Tea
// app: a shopping list for your next tea run. Look how much of it you
// already know:
//
//   - Init returns a command that loads the list (041), which arrives as
//     a custom message (039).
//   - Update switches on the message type (030) and key names (032),
//     moves a cursor with bounds checks (033) and toggles items (034).
//   - Deleting an item shows a short status message, and a tea.Tick
//     clears it again a moment later (044).
//   - q quits, but View says goodbye first (029).
//   - Lip Gloss makes it pretty (037).
//
// There's one last bug, and it's a classic. Deleting the last item in the
// list leaves the cursor pointing past the end of the slice, and the next
// space or d crashes the program. Whenever the list shrinks, the cursor has
// to stay inside it (and must not go below 0 when the list becomes empty).
//
// Bubblings moves to "Oat milk", marks it bought, deletes it, marks
// "Lemons" bought and quits. The program should say:
//
//	Off to the shop! Still to buy: Matcha, Honey
package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2")).MarginBottom(1)
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD75F"))
	boughtStyle = lipgloss.NewStyle().Strikethrough(true).Faint(true)
	statusStyle = lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color("#5FD7FF"))
	helpStyle   = lipgloss.NewStyle().Faint(true)
	byeStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#5FFF87"))
)

type item struct {
	name   string
	bought bool
}

type listLoadedMsg []item

type clearStatusMsg struct{}

func loadList() tea.Msg {
	return listLoadedMsg{{name: "Matcha"}, {name: "Honey"}, {name: "Lemons"}, {name: "Oat milk"}}
}

func clearStatusSoon() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		return clearStatusMsg{}
	})
}

type model struct {
	items    []item
	loaded   bool
	cursor   int
	status   string
	quitting bool
}

func (m model) Init() tea.Cmd {
	return loadList
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case listLoadedMsg:
		m.items = msg
		m.loaded = true
	case clearStatusMsg:
		m.status = ""
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "space":
			if len(m.items) > 0 {
				m.items[m.cursor].bought = !m.items[m.cursor].bought
			}
		case "d":
			if len(m.items) > 0 {
				name := m.items[m.cursor].name
				m.items = slices.Delete(m.items, m.cursor, m.cursor+1)
				m.status = "Removed " + name
				return m, clearStatusSoon()
			}
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.quitting {
		var left []string
		for _, it := range m.items {
			if !it.bought {
				left = append(left, it.name)
			}
		}
		if len(left) == 0 {
			return tea.NewView(byeStyle.Render("Nothing left to buy. Enjoy your tea!"))
		}
		return tea.NewView(byeStyle.Render("Off to the shop! Still to buy: " + strings.Join(left, ", ")))
	}
	if !m.loaded {
		return tea.NewView("Loading your list...")
	}

	s := titleStyle.Render("Shopping list") + "\n"
	bought := 0
	for i, it := range m.items {
		cursor := "  "
		if i == m.cursor {
			cursor = cursorStyle.Render("> ")
		}
		name := it.name
		check := "[ ] "
		if it.bought {
			name = boughtStyle.Render(name)
			check = "[x] "
			bought++
		}
		s += cursor + check + name + "\n"
	}
	if len(m.items) == 0 {
		s += "  (empty)\n"
	}
	s += fmt.Sprintf("\n%d of %d bought  %s\n\n", bought, len(m.items), statusStyle.Render(m.status))
	s += helpStyle.Render("↑/↓: move • space: bought • d: delete • q: quit")
	return tea.NewView(s)
}

func main() {
	play.Run(model{})
}
