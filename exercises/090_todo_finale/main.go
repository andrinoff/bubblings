// Bubble todo, part 8 of 8: filters, and the finish line!
//
// So far: a todo app with a cursor, adding, editing, deleting, key bindings,
// generated help, a layout that fills the window and background saving.
// Time for the final touch: tabs to filter the list.
//
//	○ All  ● Active  ○ Done
//
// tab cycles through the filters. The model gets a filter field, and a small
// method decides which todos it keeps:
//
//	func (f filter) keep(t todo) bool
//
// Now the cursor moves through the VISIBLE todos, not all of them, so
// visible() returns the indexes of the todos that pass the filter, and
// m.todos[m.visible()[m.cursor]] is the selected one. Tick a todo off while
// looking at "Active" and it vanishes from the list, so Update clamps the
// cursor after every key, just like you did after deleting.
//
// Cycling uses the remainder operator, which wraps around to 0:
//
//	(f + 1) % 3   // 0 -> 1 -> 2 -> 0 -> ...
//
// Two lines of the filter logic are wrong: one filter keeps the wrong todos,
// and tab never reaches the last tab. After pressing "tab space space tab s",
// every todo is done, and the app should look like this:
//
//	 bubble todo    3 of 3 done   ✓ saved 3 todos
//	╭──────────────────────────────────────────────────────────────────────────────╮
//	│ ○ All  ○ Active  ● Done                                                      │
//	│                                                                              │
//	│ > [x] buy oolong tea                                                         │
//	│   [x] learn Bubble Tea                                                       │
//	│   [x] finish bubblings                                                       │
//	│                                                                              │
//	│ ★ All done! You built a real app, and finished bubblings! ★                  │
//	│   Now go blow some bubbles of your own.                                      │
//	...
//
// That's the whole course. Run it, play with it, and then go build
// something of your own. Congratulations!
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
	tabStyle      = lipgloss.NewStyle().Foreground(grey).MarginRight(2)
	activeTab     = tabStyle.Foreground(pink).Bold(true)
	yayStyle      = lipgloss.NewStyle().Foreground(pink).Bold(true)
)

type keyMap struct {
	Up, Down, Toggle, Add, Edit, Delete, Filter, Save, Help, Quit key.Binding
	Submit, Cancel                                                key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Add, k.Toggle, k.Filter, k.Save, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Up, k.Down, k.Toggle}, {k.Add, k.Edit, k.Delete}, {k.Filter, k.Save}, {k.Help, k.Quit}}
}

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Toggle: key.NewBinding(key.WithKeys("space", "enter"), key.WithHelp("space", "toggle")),
	Add:    key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
	Edit:   key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
	Delete: key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
	Filter: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "filter")),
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

type filter int

const (
	filterAll filter = iota
	filterActive
	filterDone
)

var filterNames = []string{"All", "Active", "Done"}

func (f filter) keep(t todo) bool {
	switch f {
	case filterActive:
		return t.done
	case filterDone:
		return t.done
	}
	return true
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
	filter        filter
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
			{text: "finish bubblings"},
		},
		input:   input,
		keys:    keys,
		help:    help.New(),
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(cursorStyle)),
	}
}

// visible returns the indexes of the todos that pass the current filter.
func (m model) visible() []int {
	var idx []int
	for i, t := range m.todos {
		if m.filter.keep(t) {
			idx = append(idx, i)
		}
	}
	return idx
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
		m.saving = false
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
	vis := m.visible()
	switch {
	case key.Matches(k, m.keys.Quit):
		return m, tea.Quit
	case key.Matches(k, m.keys.Help):
		m.help.ShowAll = !m.help.ShowAll
	case key.Matches(k, m.keys.Filter):
		m.filter = (m.filter + 1) % 2
	case key.Matches(k, m.keys.Save):
		m.saving = true
		return m, tea.Batch(m.spinner.Tick, save(m.todos))
	case key.Matches(k, m.keys.Add):
		m.mode = adding
		cmd := m.input.Focus()
		return m, cmd
	case len(vis) == 0:
	case key.Matches(k, m.keys.Up):
		m.cursor--
	case key.Matches(k, m.keys.Down):
		m.cursor++
	case key.Matches(k, m.keys.Toggle):
		m.todos[vis[m.cursor]].done = !m.todos[vis[m.cursor]].done
		m.status = "● unsaved changes"
	case key.Matches(k, m.keys.Delete):
		m.todos = slices.Delete(m.todos, vis[m.cursor], vis[m.cursor]+1)
		m.status = "● unsaved changes"
	case key.Matches(k, m.keys.Edit):
		m.mode = editing
		m.input.SetValue(m.todos[vis[m.cursor]].text)
		cmd := m.input.Focus()
		return m, cmd
	}
	m.cursor = max(0, min(m.cursor, len(m.visible())-1))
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
				m.todos[m.visible()[m.cursor]].text = text
			default:
				m.todos = append(m.todos, todo{text: text})
				m.filter, m.cursor = filterAll, len(m.todos)-1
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
	var tabs []string
	for f, name := range filterNames {
		if filter(f) == m.filter {
			tabs = append(tabs, activeTab.Render("● "+name))
		} else {
			tabs = append(tabs, tabStyle.Render("○ "+name))
		}
	}
	var list strings.Builder
	list.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, tabs...) + "\n\n")

	vis := m.visible()
	if len(vis) == 0 {
		list.WriteString(statusStyle.Render("nothing here! press a to add a todo.") + "\n")
	}
	for i, idx := range vis {
		t := m.todos[idx]
		cursor, text := "  ", t.text
		if i == m.cursor && m.mode == browsing {
			cursor, text = cursorStyle.Render("> "), selectedStyle.Render(text)
		}
		check := "[ ] "
		if t.done {
			check, text = "[x] ", doneStyle.Render(t.text)
		}
		list.WriteString(cursor + check + text + "\n")
	}

	finished := 0
	for _, t := range m.todos {
		if t.done {
			finished++
		}
	}
	if finished > 0 && finished == len(m.todos) {
		list.WriteString("\n" + yayStyle.Render("★ All done! You built a real app, and finished bubblings! ★") + "\n")
		list.WriteString(statusStyle.Render("  Now go blow some bubbles of your own.") + "\n")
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
