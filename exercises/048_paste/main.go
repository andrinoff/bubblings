// What happens when someone pastes text into your program? You might guess
// it arrives as a flood of key presses, one per letter. In Bubble Tea v2 it
// doesn't: modern terminals wrap pasted text in special markers
// ("bracketed paste"), and Bubble Tea hands you the whole thing in ONE
// message:
//
//	type PasteMsg struct {
//	    Content string
//	}
//
// That's good news. You can tell typing apart from pasting, and a pasted
// "q" won't accidentally quit your program. But it also means a program
// that only listens for tea.KeyPressMsg ignores every paste.
//
// (While we're here: for printable keys, msg.Text holds the character the
// user typed, including capitals and spaces. That's what to append when
// building up text. For keys like enter or the arrows, Text is empty.)
//
// This note-taking program can't paste. Bubblings types "Hi", presses
// space, and then pastes "everyone!". It should show:
//
//	Your note:
//	Hi everyone!_
//
//	type or paste • backspace: delete • esc: quit
package main

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD75F"))
	helpStyle   = lipgloss.NewStyle().Faint(true)
)

type model struct {
	note string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "ctrl+c":
			return m, tea.Quit
		case "backspace":
			if r := []rune(m.note); len(r) > 0 {
				m.note = string(r[:len(r)-1])
			}
		default:
			m.note += msg.Text
		}
		// ??? pasted text arrives here as a tea.PasteMsg
	}
	return m, nil
}

func (m model) View() tea.View {
	s := titleStyle.Render("Your note:") + "\n" + m.note + cursorStyle.Render("_")
	return tea.NewView(s + "\n\n" + helpStyle.Render("type or paste • backspace: delete • esc: quit"))
}

func main() {
	play.Run(model{})
}
