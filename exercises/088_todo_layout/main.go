// Bubble todo, part 6 of 8: a layout that fits the window.
//
// So far: a full todo list with key bindings and generated help. But it
// just dumps lines at the top of the terminal. Real apps fill the window,
// and stay tidy when it's resized.
//
// Bubble Tea tells you the window size with a tea.WindowSizeMsg, once at the
// start and again on every resize. Save it in the model, then let View build
// the layout from it. Lip Gloss does the heavy lifting: in v2, Width and
// Height include the border and padding, so a box with Width(m.width) is
// exactly as wide as the window:
//
//	box := boxStyle.Width(m.width).Height(m.height - 2).Render(list)
//	screen := lipgloss.JoinVertical(lipgloss.Left, header, box, footer)
//
// Here, saving the size is done by a little helper method, and that's where
// the trouble is. Methods get a COPY of the value they're called on, unless
// the receiver is a pointer:
//
//	func (m model) resize(w, h int)  { m.width = w }  // changes a copy
//	func (m *model) resize(w, h int) { m.width = w }  // changes m itself
//
// Our resize changes a copy, so the model never learns how big the window
// is. After resizing the window to 50x14, the app should fill it exactly:
//
//	 bubble todo    1 of 3 done
//	╭────────────────────────────────────────────────╮
//	│   [x] buy oolong tea                           │
//	│ > [ ] learn Bubble Tea                         │
//	│   [ ] blow some bubbles                        │
//	│                                                │
//	│                                                │
//	│                                                │
//	│                                                │
//	│                                                │
//	│                                                │
//	│                                                │
//	╰────────────────────────────────────────────────╯
//	a add • space toggle • ? toggle help • q quit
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
	boxStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(pink).Padding(0, 1)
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

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Up, k.Down, k.Toggle}, {k.Add, k.Edit, k.Delete}, {k.Help, k.Quit}}
}

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Toggle: key.NewBinding(key.WithKeys("space", "enter"), key.WithHelp("space", "toggle")),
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
	todos         []todo
	cursor        int
	mode          mode
	input         textinput.Model
	keys          keyMap
	help          help.Model
	width, height int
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

func (m model) resize(w, h int) {
	m.width, m.height = w, h
	m.help.SetWidth(w)
	m.input.SetWidth(w - 8)
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.resize(size.Width, size.Height)
		return m, nil
	}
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
	var list strings.Builder
	if len(m.todos) == 0 {
		list.WriteString(statusStyle.Render("nothing to do! press a to add a todo.") + "\n")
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
		list.WriteString(cursor + check + text + "\n")
	}

	footer := m.help.View(m.keys)
	if m.mode != browsing {
		list.WriteString("\n" + m.input.View())
		footer = m.help.ShortHelpView([]key.Binding{m.keys.Submit, m.keys.Cancel})
	}

	header := titleStyle.Render("bubble todo") + statusStyle.Render(fmt.Sprintf("   %d of %d done", finished, len(m.todos)))
	box := boxStyle.
		Width(m.width).
		Height(m.height - lipgloss.Height(header) - lipgloss.Height(footer)).
		Render(strings.TrimSuffix(list.String(), "\n"))

	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, header, box, footer))
	v.AltScreen = true
	return v
}

func main() {
	play.Run(initialModel())
}
