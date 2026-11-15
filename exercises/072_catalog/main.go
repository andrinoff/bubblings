// Time to put the pieces together: a searchable catalog of Charm libraries,
// made of a list, a help bar and some key bindings of our own.
//
// When an app is built from components, Update is mostly plumbing. Each
// message has to reach every component that might care about it. That's
// easy to get wrong in a subtle way: it's tempting to think "components
// react to keys, so I'll pass them the keys". But components also talk to
// THEMSELVES through messages. You've seen it with spinner ticks and
// progress frames. The list does it too: when you type a filter, it
// computes the matches in a command, and the result comes back as a
// list.FilterMatchesMsg. If that message never reaches the list, the
// filter never changes what's shown.
//
// So the safe rule is: handle the messages you care about, and pass
// EVERYTHING else to your components:
//
//	switch msg := msg.(type) {
//	case tea.KeyPressMsg:
//	    // your keys; return early only if you used the key
//	}
//	var cmd tea.Cmd
//	m.list, cmd = m.list.Update(msg)
//	return m, cmd
//
// Our catalog only ever passes key presses to its list. Bubblings presses
// /, types "gloss", presses enter to accept the filter and enter again to
// open the match, so it should show the filtered list, then:
//
//	Lip Gloss: style definitions for nice terminal layouts
//
//	↑/k up • ↓/j down • / filter • enter open • q quit
package main

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	nameStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	infoStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#B2B2B2"))
)

type library struct {
	name, about string
}

func (l library) Title() string       { return l.name }
func (l library) Description() string { return l.about }
func (l library) FilterValue() string { return l.name }

type keyMap struct {
	Up, Down, Filter, Open, Quit key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Filter, k.Open, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

type model struct {
	list   list.Model
	help   help.Model
	keys   keyMap
	opened *library
}

func newModel() model {
	items := []list.Item{
		library{"Bubble Tea", "a framework for terminal apps"},
		library{"Bubbles", "components for Bubble Tea"},
		library{"Lip Gloss", "style definitions for nice terminal layouts"},
		library{"Glamour", "markdown rendering for the terminal"},
		library{"Huh", "forms and prompts"},
		library{"Wish", "SSH apps"},
		library{"Log", "a minimal, colorful logger"},
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Charm libraries"
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()

	lk := list.DefaultKeyMap()
	return model{
		list: l,
		help: help.New(),
		keys: keyMap{
			Up:     lk.CursorUp,
			Down:   lk.CursorDown,
			Filter: lk.Filter,
			Open:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
			Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		},
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height-4)
		m.help.SetWidth(msg.Width)
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.list.FilterState() != list.Filtering {
			switch {
			case key.Matches(msg, m.keys.Quit):
				return m, tea.Quit
			case key.Matches(msg, m.keys.Open):
				if lib, ok := m.list.SelectedItem().(library); ok {
					m.opened = &lib
				}
				return m, nil
			}
		}
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}
	// Everything else isn't for us.
	return m, nil
}

func (m model) View() tea.View {
	info := ""
	if m.opened != nil {
		info = nameStyle.Render(m.opened.name) + infoStyle.Render(": "+m.opened.about)
	}
	return tea.NewView(m.list.View() + "\n" + info + "\n\n" + m.help.View(m.keys))
}

func main() {
	play.Run(newModel())
}
