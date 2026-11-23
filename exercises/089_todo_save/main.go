// Bubble todo, part 7 of 8: saving in the background.
//
// So far: a full todo app that fills the window. But close it and your todos
// are gone. Let's add "s" to save them.
//
// Saving takes time (disks, networks, ...), and Update must never wait for
// anything slow, or the whole app freezes. That's what commands are for. A
// tea.Cmd is a function that Bubble Tea runs in the background for you;
// whatever it returns comes back to Update as a message:
//
//	type savedMsg struct{ count int }
//
//	func save(todos []todo) tea.Cmd {
//	    return func() tea.Msg {
//	        // ... the slow part ...
//	        return savedMsg{count: len(todos)}
//	    }
//	}
//
// Hand the command to Bubble Tea, don't call it yourself:
//
//	return m, save(m.todos)     // Bubble Tea runs it later, in the background
//	return m, save(m.todos)()   // runs it right now, and isn't even a tea.Cmd
//
// If the compiler says "need type assertion", don't add one: drop the ()
// instead.
//
// While saving, a spinner shows in the header. When savedMsg arrives, Update
// has to remember the save is over, or the spinner keeps spinning forever.
//
// Both steps are broken below. After pressing "down space s", the header
// should say:
//
//	bubble todo    2 of 3 done   ✓ saved 3 todos
//
// (Our save only pretends to be slow and doesn't touch your disk. Writing
// the todos to a real file is a fun exercise for after the course!)
package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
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
	Up, Down, Toggle, Add, Edit, Delete, Save, Help, Quit key.Binding
	Submit, Cancel                                        key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Add, k.Toggle, k.Save, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Up, k.Down, k.Toggle}, {k.Add, k.Edit, k.Delete}, {k.Save, k.Help, k.Quit}}
}

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Toggle: key.NewBinding(key.WithKeys("space", "enter"), key.WithHelp("space", "toggle")),
	Add:    key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
	Edit:   key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
	Delete: key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
	Save:   key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "save")),
	Help:   key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "toggle help")),
	Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	Submit: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "submit")),
	Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
}

type todo struct {
	text string
	done bool
}

type savedMsg struct{ count int }

func save(todos []todo) tea.Cmd {
	todos = slices.Clone(todos)
	return func() tea.Msg {
		time.Sleep(300 * time.Millisecond)
		return savedMsg{count: len(todos)}
	}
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
	spinner       spinner.Model
	saving        bool
	status        string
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
		input:   input,
		keys:    keys,
		help:    help.New(),
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(cursorStyle)),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(msg.Width)
		m.input.SetWidth(msg.Width - 8)
		return m, nil
	case spinner.TickMsg:
		if !m.saving {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case savedMsg:
		m.status = fmt.Sprintf("✓ saved %d todos", msg.count)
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
	case key.Matches(k, m.keys.Save):
		m.saving = true
		return m, tea.Batch(m.spinner.Tick, save(m.todos)())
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
		m.status = "● unsaved changes"
	case key.Matches(k, m.keys.Delete):
		m.todos = slices.Delete(m.todos, m.cursor, m.cursor+1)
		m.cursor = max(0, min(m.cursor, len(m.todos)-1))
		m.status = "● unsaved changes"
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
			m.status = "● unsaved changes"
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

	status := m.status
	if m.saving {
		status = m.spinner.View() + " saving…"
	}
	header := titleStyle.Render("bubble todo") + statusStyle.Render(fmt.Sprintf("   %d of %d done   %s", finished, len(m.todos), status))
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
