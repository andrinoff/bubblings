// Press / in a list and you can type to filter it. The list does fuzzy
// matching on each item's FilterValue, so "quat" finds "Kumquat" and
// "Loquat". Enter accepts the filter, esc clears it.
//
// While the user is typing a filter, every key belongs to the filter. That
// causes a classic bug: your app's own shortcuts still fire. If your Update
// quits on "q", then typing "quince" into the filter quits the app!
//
// The list can tell you what it's doing with FilterState:
//
//	list.Unfiltered    // no filter
//	list.Filtering     // the user is typing a filter right now
//	list.FilterApplied // a filter is set, and the user is browsing again
//
// So only handle your own keys when the user isn't typing a filter:
//
//	case tea.KeyPressMsg:
//	    if m.list.FilterState() != list.Filtering {
//	        // your shortcuts here
//	    }
//
// Our fruit picker forgets to check. Bubblings presses /, types "quat",
// presses enter to accept the filter, then down and enter to pick the
// second match, so it should show:
//
//	🍊 You picked Kumquat!
package main

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var choiceStyle = lipgloss.NewStyle().Bold(true).Foreground(tone.Tang)

type fruit struct {
	name, about string
}

func (f fruit) Title() string       { return f.name }
func (f fruit) Description() string { return f.about }
func (f fruit) FilterValue() string { return f.name }

type model struct {
	list   list.Model
	choice string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		// ??? these are only shortcuts when the user isn't typing a filter
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "enter":
			if f, ok := m.list.SelectedItem().(fruit); ok {
				m.choice = f.name
				return m, tea.Quit
			}
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	if m.choice != "" {
		return tea.NewView(choiceStyle.Render("🍊 You picked " + m.choice + "!"))
	}
	return tea.NewView(m.list.View())
}

func main() {
	items := []list.Item{
		fruit{"Apple", "crunchy and classic"},
		fruit{"Kumquat", "eat it, peel and all"},
		fruit{"Mango", "the king of fruits"},
		fruit{"Quince", "too hard to eat raw"},
		fruit{"Loquat", "small, sweet and tangy"},
		fruit{"Durian", "smells like trouble"},
		fruit{"Persimmon", "wait until it's soft"},
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Fruit stand"
	l.DisableQuitKeybindings()
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "pick")),
			key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		}
	}
	play.Run(model{list: l})
}
