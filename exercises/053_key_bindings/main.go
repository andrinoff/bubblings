// Welcome to Bubbles! Bubbles is a box of ready-made components for Bubble
// Tea: text inputs, lists, tables, spinners and more. They all live in the
// charm.land/bubbles/v2 module, one package per component.
//
// Let's start with the smallest one, the key package. Until now you have
// matched keys by comparing strings:
//
//	switch msg.String() {
//	case "up", "k":
//
// That works, but the keys end up scattered all over Update, and the help
// text at the bottom of the screen has to be kept in sync by hand. A
// key.Binding keeps the keys for an action together with the help text that
// describes it:
//
//	jump := key.NewBinding(
//	    key.WithKeys("space", "j"),  // the keys that trigger it
//	    key.WithHelp("space", "jump"), // how to describe it to humans
//	)
//
// key.Matches tells you whether a key press belongs to a binding:
//
//	case tea.KeyPressMsg:
//	    if key.Matches(msg, jump) { ... }
//
// And the help text is there for your View: jump.Help().Key is "space" and
// jump.Help().Desc is "jump". One binding drives both what the program does
// and what it says it does.
//
// Every Bubbles component that reacts to keys has a KeyMap built from bindings
// exactly like these, so you can rebind any of them.
//
// Our bubble counter has help text for "more", but no keys, so nothing can
// ever match it. It should react to "up" and "k". Bubblings presses up, k,
// up, down, q, so it should show:
//
//	🫧 bubbles: 2
//
//	↑/k more • ↓/j less • q quit
package main

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	countStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	keyStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#909090"))
	descStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#5C5C5C"))
)

type keyMap struct {
	More key.Binding
	Less key.Binding
	Quit key.Binding
}

var keys = keyMap{
	More: key.NewBinding(
		key.WithKeys(), // ??? which keys should mean "more"?
		key.WithHelp("↑/k", "more"),
	),
	Less: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "less"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
}

type model struct {
	count int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, keys.More):
			m.count++
		case key.Matches(msg, keys.Less):
			m.count--
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var help []string
	for _, b := range []key.Binding{keys.More, keys.Less, keys.Quit} {
		help = append(help, keyStyle.Render(b.Help().Key)+" "+descStyle.Render(b.Help().Desc))
	}
	s := "🫧 bubbles: " + countStyle.Render(fmt.Sprint(m.count)) + "\n\n"
	return tea.NewView(s + strings.Join(help, descStyle.Render(" • ")))
}

func main() {
	play.Run(model{})
}
