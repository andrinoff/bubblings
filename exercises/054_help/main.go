// Writing the help line by hand, like in the last exercise, gets old fast.
// The help package does it for you. All it needs is something that
// satisfies the help.KeyMap interface:
//
//	type KeyMap interface {
//	    ShortHelp() []key.Binding   // the one-line help
//	    FullHelp() [][]key.Binding  // the big help, in columns
//	}
//
// ShortHelp returns a flat list of bindings. FullHelp returns a list of
// columns, and each column is a list of bindings:
//
//	func (k keyMap) FullHelp() [][]key.Binding {
//	    return [][]key.Binding{
//	        {k.Left, k.Right}, // first column
//	        {k.Quit},          // second column
//	    }
//	}
//
// Then you keep a help.Model in your model and render it with your keys:
//
//	h := help.New()
//	h.View(keys)   // "← left • → right • q quit"
//
// Set h.ShowAll to true and View renders FullHelp instead. Lots of apps
// toggle it with "?".
//
// Our flavor picker's keyMap has a ShortHelp, but it's missing FullHelp, so
// it isn't a help.KeyMap yet. Add FullHelp with two columns: up and down in
// the first, help and quit in the second. Bubblings presses down and then ?,
// so it should show:
//
//	  vanilla
//	> matcha
//	  taro
//
//	↑/k up      ? toggle help
//	↓/j down    q quit
package main

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(tone.Cheeky)

type keyMap struct {
	Up   key.Binding
	Down key.Binding
	Help key.Binding
	Quit key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

// ??? keyMap needs a FullHelp method too.

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
}

var flavors = []string{"vanilla", "matcha", "taro"}

type model struct {
	cursor int
	help   help.Model
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, keys.Up):
			m.cursor = max(m.cursor-1, 0)
		case key.Matches(msg, keys.Down):
			m.cursor = min(m.cursor+1, len(flavors)-1)
		case key.Matches(msg, keys.Help):
			m.help.ShowAll = !m.help.ShowAll
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var b strings.Builder
	for i, f := range flavors {
		if i == m.cursor {
			b.WriteString(selectedStyle.Render("> "+f) + "\n")
		} else {
			b.WriteString("  " + f + "\n")
		}
	}
	return tea.NewView(b.String() + "\n" + m.help.View(keys))
}

func main() {
	play.Run(model{help: help.New()})
}
