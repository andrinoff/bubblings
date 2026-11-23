// Bubble todo, part 4 of 8: deleting and editing.
//
// So far: a list, a cursor, ticking todos off, and adding new ones with a
// textinput. Now we want "d" to delete the selected todo and "e" to edit it.
//
// Deleting from a slice is one line with the slices package:
//
//	m.todos = slices.Delete(m.todos, m.cursor, m.cursor+1)
//
// But the list just got shorter, and the cursor might now point past the
// end! Delete the last of 3 todos and the cursor still says 2, while the
// only valid indexes left are 0 and 1. The next m.todos[m.cursor] crashes.
// So after every delete, pull the cursor back inside the list. The last
// valid index is len(m.todos)-1 (and if the list is empty, keep it at 0):
//
//	m.cursor = max(0, min(m.cursor, len(m.todos)-1))
//
// Editing reuses the textinput from last time. "e" fills it with the current
// text using SetValue, and enter writes the new text back. Careful though:
// replace only the text. Overwriting the whole todo with todo{text: text}
// also quietly resets done to false!
//
// After pressing "down down d space e space", typing "v2" and pressing
// enter, the app should show:
//
//	 bubble todo
//
//	  [x] buy oolong tea
//	> [x] learn Bubble Tea v2
//
//	2 of 2 done • a add • e edit • d delete • space toggle • q quit
package main

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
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

type mode int

const (
	browsing mode = iota
	adding
	editing
)

type model struct {
	todos  []todo
	cursor int
	mode   mode
	input  textinput.Model
}

func initialModel() model {
	input := textinput.New()
	input.Prompt = "+ "
	input.Placeholder = "what needs doing?"
	return model{
		todos: []todo{
			{text: "buy oolong tea", done: true},
			{text: "learn Bubble Tea"},
			{text: "blow some bubbles"},
		},
		input: input,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.mode != browsing {
		return m.updateTyping(msg)
	}
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "a":
		m.mode = adding
		cmd := m.input.Focus()
		return m, cmd
	}
	if len(m.todos) == 0 {
		return m, nil
	}
	switch key.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.todos)-1 {
			m.cursor++
		}
	case "space", "enter":
		m.todos[m.cursor].done = !m.todos[m.cursor].done
	case "d":
		m.todos = slices.Delete(m.todos, m.cursor, m.cursor+1)
		m.cursor = max(0, min(m.cursor, len(m.todos)))
	case "e":
		m.mode = editing
		m.input.SetValue(m.todos[m.cursor].text)
		cmd := m.input.Focus()
		return m, cmd
	}
	return m, nil
}

func (m model) updateTyping(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			return m.stopTyping(), nil
		case "enter":
			text := strings.TrimSpace(m.input.Value())
			switch {
			case text == "":
			case m.mode == editing:
				m.todos[m.cursor] = todo{text: text}
			default:
				m.todos = append(m.todos, todo{text: text})
				m.cursor = len(m.todos) - 1
			}
			return m.stopTyping(), nil
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) stopTyping() model {
	m.mode = browsing
	m.input.Blur()
	m.input.Reset()
	return m
}

func (m model) View() tea.View {
	var b strings.Builder
	b.WriteString(titleStyle.Render("bubble todo") + "\n\n")

	if len(m.todos) == 0 {
		b.WriteString(helpStyle.Render("  nothing to do! press a to add a todo.") + "\n")
	}
	finished := 0
	for i, t := range m.todos {
		cursor, text := "  ", t.text
		if i == m.cursor && m.mode == browsing {
			cursor, text = cursorStyle.Render("> "), selectedStyle.Render(text)
		}
		check := "[ ] "
		if t.done {
			finished++
			check, text = "[x] ", doneStyle.Render(t.text)
		}
		b.WriteString(cursor + check + text + "\n")
	}

	if m.mode != browsing {
		b.WriteString("\n" + m.input.View() + "\n")
		b.WriteString("\n" + helpStyle.Render("enter save • esc cancel"))
	} else {
		help := fmt.Sprintf("%d of %d done • a add • e edit • d delete • space toggle • q quit", finished, len(m.todos))
		b.WriteString("\n" + helpStyle.Render(help))
	}
	return tea.NewView(b.String())
}

func main() {
	play.Run(initialModel())
}
