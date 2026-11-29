// Bubble todo, part 5 of 8: key bindings and help.
//
// So far: a list you can move through, tick off, add to, edit and delete
// from. That's a lot of keys, and right now they're scattered around Update
// as strings, while the help line is a separate string we have to keep in
// sync by hand. Let's fix that with two Bubbles packages you already know:
// key and help.
//
// A key.Binding holds the keys AND the text that describes them:
//
//	Toggle: key.NewBinding(
//	    key.WithKeys("space", "enter"),
//	    key.WithHelp("space", "toggle"),
//	)
//
// Update asks key.Matches(msg, m.keys.Toggle), which compares the key's
// String() with each key in the binding. In Bubble Tea v2 the space bar's
// String() is "space", not " ", so a binding for " " never matches.
//
// The help component renders any value that implements help.KeyMap:
//
//	type KeyMap interface {
//	    ShortHelp() []key.Binding     // the one-line version
//	    FullHelp() [][]key.Binding    // columns, shown when ShowAll is true
//	}
//
// Our keyMap only has half of that interface, and its Toggle binding is
// listening for the wrong key. After pressing "down space ?", the app should
// show the full help:
//
//	 bubble todo
//
//	  [x] buy oolong tea
//	> [x] learn Bubble Tea
//	  [ ] blow some bubbles
//
//	2 of 3 done
//	↑/k   up        a add       ? toggle help
//	↓/j   down      e edit      q quit
//	space toggle    d delete
package main

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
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
	statusStyle   = lipgloss.NewStyle().Foreground(grey)
)

type keyMap struct {
	Up, Down, Toggle, Add, Edit, Delete, Help, Quit key.Binding
	Submit, Cancel                                  key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Add, k.Toggle, k.Help, k.Quit}
}

// ??? help.KeyMap needs one more method.

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Toggle: key.NewBinding(key.WithKeys(" ", "enter"), key.WithHelp("space", "toggle")),
	Add:    key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
	Edit:   key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
	Delete: key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
	Help:   key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "toggle help")),
	Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	Submit: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "submit")),
	Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
}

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
	keys   keyMap
	help   help.Model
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
		keys:  keys,
		help:  help.New(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.mode != browsing {
		return m.updateTyping(msg)
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch {
	case key.Matches(k, m.keys.Quit):
		return m, tea.Quit
	case key.Matches(k, m.keys.Help):
		m.help.ShowAll = !m.help.ShowAll
	case key.Matches(k, m.keys.Add):
		m.mode = adding
		cmd := m.input.Focus()
		return m, cmd
	case len(m.todos) == 0:
	case key.Matches(k, m.keys.Up):
		m.cursor = max(m.cursor-1, 0)
	case key.Matches(k, m.keys.Down):
		m.cursor = min(m.cursor+1, len(m.todos)-1)
	case key.Matches(k, m.keys.Toggle):
		m.todos[m.cursor].done = !m.todos[m.cursor].done
	case key.Matches(k, m.keys.Delete):
		m.todos = slices.Delete(m.todos, m.cursor, m.cursor+1)
		m.cursor = max(0, min(m.cursor, len(m.todos)-1))
	case key.Matches(k, m.keys.Edit):
		m.mode = editing
		m.input.SetValue(m.todos[m.cursor].text)
		cmd := m.input.Focus()
		return m, cmd
	}
	return m, nil
}

func (m model) updateTyping(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch {
		case k.String() == "ctrl+c":
			return m, tea.Quit
		case key.Matches(k, m.keys.Cancel):
			return m.stopTyping(), nil
		case key.Matches(k, m.keys.Submit):
			text := strings.TrimSpace(m.input.Value())
			switch {
			case text == "":
			case m.mode == editing:
				m.todos[m.cursor].text = text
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
		b.WriteString(statusStyle.Render("  nothing to do! press a to add a todo.") + "\n")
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
		b.WriteString("\n" + m.input.View() + "\n\n")
		b.WriteString(m.help.ShortHelpView([]key.Binding{m.keys.Submit, m.keys.Cancel}))
	} else {
		b.WriteString("\n" + statusStyle.Render(fmt.Sprintf("%d of %d done", finished, len(m.todos))) + "\n")
		b.WriteString(m.help.View(m.keys))
	}
	return tea.NewView(b.String())
}

func main() {
	play.Run(initialModel())
}
