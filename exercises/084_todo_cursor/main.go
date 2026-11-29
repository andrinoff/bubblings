// Bubble todo, part 2 of 8: moving around and ticking things off.
//
// So far: a todo struct, a model holding a list of them, and a View that
// draws the list. Now we want a cursor. The model only needs one more number,
// the index of the selected todo:
//
//	type model struct {
//	    todos  []todo
//	    cursor int
//	}
//
// Up and down change the cursor, and space or enter flips the selected
// todo's done flag. There are two things to be careful about.
//
// First, the cursor must stay inside the list. With 3 todos the valid
// indexes are 0, 1 and 2, so the last one is len(m.todos)-1, not
// len(m.todos). Step past the end and m.todos[m.cursor] crashes the program
// with "index out of range".
//
// Second, in Go, assigning a struct copies it:
//
//	t := m.todos[m.cursor]   // t is a copy
//	t.done = true            // changes the copy, the list never sees it
//
// To change the todo inside the slice, change it in place:
//
//	m.todos[m.cursor].done = true
//
// Both mistakes are in Update below. After pressing
// "down space down down space", the app should show:
//
//	 bubble todo
//
//	  [x] buy oolong tea
//	  [x] learn Bubble Tea
//	> [x] blow some bubbles
//
//	3 of 3 done • ↑/↓ move • space toggle • q quit
package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	pink  = lipgloss.Color("#FF5FD2")
	cream = lipgloss.Color("#FFFDF5")
	grey  = lipgloss.Color("#767676")

	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(cream).Background(pink).Padding(0, 1)
	cursorStyle   = lipgloss.NewStyle().Foreground(pink).Bold(true)
	selectedStyle = lipgloss.NewStyle().Foreground(pink)
	doneStyle     = lipgloss.NewStyle().Foreground(grey).Strikethrough(true)
	helpStyle     = lipgloss.NewStyle().Foreground(grey)
)

type todo struct {
	text string
	done bool
}

type model struct {
	todos  []todo
	cursor int
}

func initialModel() model {
	return model{todos: []todo{
		{text: "buy oolong tea", done: true},
		{text: "learn Bubble Tea"},
		{text: "blow some bubbles"},
	}}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.todos) {
				m.cursor++
			}
		case "space", "enter":
			t := m.todos[m.cursor]
			t.done = !t.done
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var b strings.Builder
	b.WriteString(titleStyle.Render("bubble todo") + "\n\n")

	finished := 0
	for i, t := range m.todos {
		cursor, text := "  ", t.text
		if i == m.cursor {
			cursor, text = cursorStyle.Render("> "), selectedStyle.Render(text)
		}
		check := "[ ] "
		if t.done {
			finished++
			check, text = "[x] ", doneStyle.Render(t.text)
		}
		b.WriteString(cursor + check + text + "\n")
	}

	help := fmt.Sprintf("%d of %d done • ↑/↓ move • space toggle • q quit", finished, len(m.todos))
	b.WriteString("\n" + helpStyle.Render(help))
	return tea.NewView(b.String())
}

func main() {
	play.Run(initialModel())
}
