// textarea is textinput's big sibling: a multi-line editor with line
// numbers, scrolling and word wrapping. Its API will look familiar:
//
//	ta := textarea.New()
//	ta.Placeholder = "Once upon a time…"
//	ta.ShowLineNumbers = false
//	ta.SetWidth(40)
//	ta.SetHeight(5)
//	ta.Focus()
//
// Pass it messages in Update, show its View, and read the text with
// Value(). Lines are separated by "\n".
//
// There's one thing to watch out for when you put a component inside your
// app: who gets which key? Your Update sees every key first. If it handles a
// key and returns, the component never sees it. In a textinput, enter has
// no job, so apps happily use it for "submit". In a textarea, enter starts
// a new line, so if your app grabs enter, nobody can ever write a second
// line.
//
// That's why editors use another key to save, like ctrl+s. The help line of
// our note app says so, but the code grabs enter instead. Bubblings types
// "Roses", enter, "are", enter, "red" and presses ctrl+s, so it should show:
//
//	📝 Saved a note with 3 lines:
//
//	Roses
//	are
//	red
package main

import (
	"fmt"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD75F"))
	noteStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#87D7FF"))
	helpStyle  = lipgloss.NewStyle().Faint(true)
)

type model struct {
	note  textarea.Model
	saved bool
}

func (m model) Init() tea.Cmd {
	return textarea.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "enter":
			// Save the note.
			m.saved = true
			return m, tea.Quit
		case "esc", "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.note, cmd = m.note.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	if m.saved {
		title := fmt.Sprintf("📝 Saved a note with %d lines:", m.note.LineCount())
		return tea.NewView(titleStyle.Render(title) + "\n\n" + noteStyle.Render(m.note.Value()))
	}
	return tea.NewView(titleStyle.Render("📝 New note") + "\n\n" + m.note.View() + "\n\n" + helpStyle.Render("ctrl+s: save • esc: quit"))
}

func main() {
	note := textarea.New()
	note.Placeholder = "Write something nice…"
	note.SetWidth(40)
	note.SetHeight(5)
	note.Focus()

	play.Run(model{note: note})
}
