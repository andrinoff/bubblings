// Bubble todo, part 3 of 8: adding todos.
//
// So far: a list of todos, a cursor, and space to tick them off. Now let's
// let people write their own todos with the textinput component from
// Bubbles.
//
// That gives our app two modes. While browsing, keys like q and space are
// commands. While typing, they're just letters, so every key has to go to
// the text input instead:
//
//	type mode int
//
//	const (
//	    browsing mode = iota
//	    typing
//	)
//
// Two things make a textinput work, and you've seen both before.
//
// First, it has to be focused. A blurred textinput ignores every key you
// send it. Focus() returns a command (it starts the cursor blinking), so
// hand that command back to Bubble Tea:
//
//	cmd := m.input.Focus()
//	return m, cmd
//
// (Why two lines? Focus changes m.input through a pointer. Go doesn't
// promise whether "return m, m.input.Focus()" copies m before or after
// Focus runs, so call it first, then return.)
//
// Second, like every Bubbles component, its Update returns the NEW
// textinput. If you don't store it, the letters you typed are thrown away:
//
//	m.input, cmd = m.input.Update(msg)
//
// Both are broken below. Fixing only one of them changes nothing you can
// see: an unfocused input ignores keys, and an input whose Update result
// you throw away forgets them. You need both. After pressing "a", typing "water the plants" and
// pressing enter, the app should show:
//
//	 bubble todo
//
//	  [x] buy oolong tea
//	  [ ] learn Bubble Tea
//	> [ ] water the plants
//
//	1 of 3 done • a add • space toggle • q quit
package main

import (
	"fmt"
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
	typing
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
		},
		input: input,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.mode == typing {
		return m.updateTyping(msg)
	}
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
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
		case "a":
			m.mode = typing
			return m, nil
		}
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
			if text := strings.TrimSpace(m.input.Value()); text != "" {
				m.todos = append(m.todos, todo{text: text})
				m.cursor = len(m.todos) - 1
			}
			return m.stopTyping(), nil
		}
	}

	var cmd tea.Cmd
	m.input.Update(msg)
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

	if m.mode == typing {
		b.WriteString("\n" + m.input.View() + "\n")
		b.WriteString("\n" + helpStyle.Render("enter save • esc cancel"))
	} else {
		help := fmt.Sprintf("%d of %d done • a add • space toggle • q quit", finished, len(m.todos))
		b.WriteString("\n" + helpStyle.Render(help))
	}
	return tea.NewView(b.String())
}

func main() {
	play.Run(initialModel())
}
