// Welcome to the capstone! You've learned Lip Gloss, Bubble Tea, Bubbles
// and Ultraviolet one piece at a time. Now let's put them together and build
// a real app from scratch: "bubble todo", a little todo list for your
// terminal.
//
// We'll grow it over eight exercises. Each one is the same app, a bit
// further along, with one new feature that is broken:
//
//	083  the data model and a View      <- you are here
//	084  moving a cursor, ticking todos off
//	085  adding todos with a text input
//	086  deleting and editing
//	087  key bindings and a help line
//	088  a layout that fits the window
//	089  saving in the background
//	090  filters, and the finish line
//
// Every Bubble Tea app starts with the same question: what does my program
// need to remember? That's the model. For a todo list, it's a list of todos,
// and each todo is some text plus whether it's finished:
//
//	type todo struct {
//	    text string
//	    done bool
//	}
//
// Then View turns the model into something to look at. It never changes
// anything, it just reads the model and draws it. Here we build the screen
// line by line with a strings.Builder and wrap the result for Bubble Tea:
//
//	var b strings.Builder
//	b.WriteString("hello\n")
//	return tea.NewView(b.String())
//
// Remember: in Bubble Tea v2, View returns a tea.View, not a plain string.
//
// The todo struct below forgot to remember whether a todo is done, and View
// forgot to wrap its string. Fix both and the app should show:
//
//	 bubble todo
//
//	  [x] buy oolong tea
//	  [ ] learn Bubble Tea
//	  [ ] blow some bubbles
//
//	1 of 3 done • q quit
package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	pink  = lipgloss.Color("#FF5FD2")
	cream = lipgloss.Color("#FFFDF5")
	grey  = lipgloss.Color("#767676")

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(cream).Background(pink).Padding(0, 1)
	doneStyle  = lipgloss.NewStyle().Foreground(grey).Strikethrough(true)
	helpStyle  = lipgloss.NewStyle().Foreground(grey)
)

type todo struct {
	text string
	// ??? a todo also needs to remember whether it is finished.
}

type model struct {
	todos []todo
}

func initialModel() model {
	return model{todos: []todo{
		{text: "buy oolong tea", done: true},
		{text: "learn Bubble Tea"},
		{text: "blow some bubbles"},
	}}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	var b strings.Builder
	b.WriteString(titleStyle.Render("bubble todo") + "\n\n")

	finished := 0
	for _, t := range m.todos {
		if t.done {
			finished++
			b.WriteString("  [x] " + doneStyle.Render(t.text) + "\n")
		} else {
			b.WriteString("  [ ] " + t.text + "\n")
		}
	}

	b.WriteString("\n" + helpStyle.Render(fmt.Sprintf("%d of %d done • q quit", finished, len(m.todos))))
	return b.String()
}

func main() {
	play.Run(initialModel())
}
