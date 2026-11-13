// msg.String() is great for matching one exact key combo. But it includes
// the modifiers, so "right" and "shift+right" are different strings. What
// if you want to handle the arrow keys and THEN check for modifiers?
//
// A key press has fields for that:
//
//	msg.Code   the key itself: 'a', tea.KeyEnter, tea.KeyRight...
//	msg.Mod    the modifiers held down: tea.ModShift, tea.ModCtrl, tea.ModAlt
//	msg.Text   the text it types, if any (see 048)
//
// So shift+right has Code tea.KeyRight and Mod tea.ModShift, and plain
// right has Code tea.KeyRight and no Mod at all. Since several modifiers
// can be held at once, Mod is a set of bits. Ask it about one modifier
// with Contains:
//
//	if msg.Mod.Contains(tea.ModShift) { ... }
//
// (There's also msg.Keystroke(). It's like String(), but always spells out
// the modifiers: shift+a gives "shift+a" there, even when String() gives
// "A".)
//
// This volume knob moves 1 step with the arrow keys and 10 steps with
// shift held down. The switch compares the wrong things. Bubblings presses
// right, right, shift+right, left, starting from 50. You should see:
//
//	Volume 61
//	████████████░░░░░░░░
//
//	←/→: ±1 • shift+←/→: ±10 • q: quit
package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	labelStyle = lipgloss.NewStyle().Bold(true)
	barStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5FD2"))
	emptyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#444444"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type model struct {
	volume int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	if key.String() == "q" || key.String() == "ctrl+c" {
		return m, tea.Quit
	}

	step := 1
	if key.Mod.Contains(tea.ModShift) {
		step = 10
	}
	switch key.String() {
	case tea.KeyRight:
		m.volume = min(m.volume+step, 100)
	case tea.KeyLeft:
		m.volume = max(m.volume-step, 0)
	}
	return m, nil
}

func (m model) View() tea.View {
	full := m.volume / 5
	bar := barStyle.Render(strings.Repeat("█", full)) + emptyStyle.Render(strings.Repeat("░", 20-full))
	s := labelStyle.Render(fmt.Sprintf("Volume %d", m.volume)) + "\n" + bar
	return tea.NewView(s + "\n\n" + helpStyle.Render("←/→: ±1 • shift+←/→: ±10 • q: quit"))
}

func main() {
	play.Run(model{volume: 50})
}
