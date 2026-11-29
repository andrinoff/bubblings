// What if your content is taller than the screen? Put it in a viewport: a
// window onto a long piece of text that the user can scroll.
//
//	vp := viewport.New(viewport.WithWidth(40), viewport.WithHeight(10))
//	vp.SetContent(longText)
//
// The viewport only ever shows Height lines, starting at its scroll
// position. Pass it your messages and it scrolls with the usual pager keys
// (↑/k, ↓/j, pgup/b, pgdown/space/f, u and d for half pages):
//
//	m.vp, cmd = m.vp.Update(msg)
//
// It also tells you where you are, which is handy for a status line:
//
//	vp.ScrollPercent() // 0.0 at the top, 1.0 at the bottom
//	vp.AtBottom()      // true when the last line is visible
//
// You can resize it later with SetWidth and SetHeight, for example when a
// tea.WindowSizeMsg arrives. A viewport without a size is 0×0 and shows
// nothing at all!
//
// Our lyrics viewer is blank, and the keys don't scroll it. Give it a size
// of 40×4, and pass it the messages your Update doesn't handle. Bubblings
// presses down, down, j, so it should show:
//
//	♪ Bubble Song
//	╭──────────────────────────────────────────╮
//	│ floating up like in a dream              │
//	│ when the bubbles start to rise           │
//	│ and they're floating past your eyes      │
//	│ don't you try to catch them all          │
//	╰──────────────────────────────────────────╯
//	 38% • ↑/↓: scroll • q: quit
package main

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5FD2"))
	boxStyle   = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#5F5FFF")).
			Padding(0, 1)
	helpStyle = lipgloss.NewStyle().Faint(true)
)

var lyrics = []string{
	"pop, pop, pop goes the tea",
	"boba bubbles, one, two, three",
	"in the terminal they gleam",
	"floating up like in a dream",
	"when the bubbles start to rise",
	"and they're floating past your eyes",
	"don't you try to catch them all",
	"some are big and some are small",
	"pop, pop, pop goes the tea",
	"bubble tea for you and me",
	"press q when the song is done",
	"thanks for singing, everyone!",
}

type model struct {
	vp viewport.Model
}

func newModel() model {
	vp := viewport.New() // ??? 40 wide, 4 high
	vp.SetContent(strings.Join(lyrics, "\n"))
	return model{vp: vp}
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
	// ??? let the viewport handle everything else
	return m, nil
}

func (m model) View() tea.View {
	status := fmt.Sprintf("%3.f%%", m.vp.ScrollPercent()*100)
	return tea.NewView(titleStyle.Render("♪ Bubble Song") + "\n" +
		boxStyle.Render(m.vp.View()) + "\n" +
		helpStyle.Render(status+" • ↑/↓: scroll • q: quit"))
}

func main() {
	play.Run(newModel())
}
