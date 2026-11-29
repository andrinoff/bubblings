// Two more things every list app needs: a size, and a way to find out what
// the user picked.
//
// A list draws itself exactly as big as you tell it to. Usually that's "as
// big as the window", and the window size arrives as a tea.WindowSizeMsg:
//
//	case tea.WindowSizeMsg:
//	    m.list.SetSize(msg.Width, msg.Height)
//
// Need room for something else on the screen? Subtract it. A list that
// never gets a size is 0×0: no title, no items, just a few scraps like
// "5 items".
//
// SelectedItem returns the item under the cursor. It returns a list.Item,
// the interface, so use a type assertion to get your own type back:
//
//	if c, ok := m.list.SelectedItem().(city); ok {
//	    m.choice = c.name
//	}
//
// The type has to be exactly right. If your items are city values, the
// assertion .(*city) fails, ok is false, and nothing happens.
//
// Our travel planner has both problems: the list never gets a size (it
// should fill the window, minus 2 lines for the status bar below it), and
// picking a city does nothing. Bubblings presses down, down, enter, so it
// should show:
//
//	   Where to?
//
//	  5 items
//
//	  Lisbon
//	  tiles, trams and pastéis
//
//	  Tokyo
//	  neon, ramen, bullet trains
//
//	│ Reykjavík
//	│ hot springs and aurora
//
//	  Cape Town
//	  mountains meet the sea
//
//	  Montréal
//	  bagels and bilingual signs
//
//
//
//
//
//	✈ Pack your bags for Reykjavík!
package main

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/andrinoff/bubblings/play"
)

var (
	choiceStyle = lipgloss.NewStyle().Bold(true).Foreground(tone.Lichen)
	helpStyle   = lipgloss.NewStyle().Faint(true)
)

type city struct {
	name, about string
}

func (c city) Title() string       { return c.name }
func (c city) Description() string { return c.about }
func (c city) FilterValue() string { return c.name }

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
		// ??? make the list fill the window, minus 2 lines for the status bar
	case tea.KeyPressMsg:
		if msg.String() == "enter" {
			if c, ok := m.list.SelectedItem().(*city); ok {
				m.choice = c.name
			}
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	status := helpStyle.Render("enter: pick a city • q: quit")
	if m.choice != "" {
		status = choiceStyle.Render("✈ Pack your bags for " + m.choice + "!")
	}
	return tea.NewView(m.list.View() + "\n\n" + status)
}

func main() {
	items := []list.Item{
		city{"Lisbon", "tiles, trams and pastéis"},
		city{"Tokyo", "neon, ramen, bullet trains"},
		city{"Reykjavík", "hot springs and aurora"},
		city{"Cape Town", "mountains meet the sea"},
		city{"Montréal", "bagels and bilingual signs"},
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Where to?"
	l.SetShowHelp(false)
	play.Run(model{list: l})
}
