// The list component is the big one: a scrollable, paginated, filterable
// list with a title, a status bar and help, all built in. It's what you see
// in lots of Charm apps.
//
// A list holds list.Item values. list.Item is a tiny interface:
//
//	type Item interface {
//	    FilterValue() string // the text the filter searches in
//	}
//
// How each item is drawn is up to a "delegate". The default delegate draws
// a title and a description, so it wants items with two more methods:
//
//	Title() string
//	Description() string
//
// Put it together:
//
//	items := []list.Item{drink{"Earl Grey", "black, bergamot"}, …}
//	l := list.New(items, list.NewDefaultDelegate(), width, height)
//	l.Title = "Teas"
//
// Then, as usual, pass the list your messages and show its View. It
// already knows ↑/↓, pages, / for filtering, ? for help and q to quit.
//
// Our drink type has a title and a description, but it doesn't satisfy
// list.Item yet. Drinks should be found by their name. Bubblings presses
// down, so it should show:
//
//	   Teas
//
//	  4 items
//
//	  Earl Grey
//	  black, bergamot
//
//	│ Sencha
//	│ green, grassy
//
//	  Oolong
//	  half green, half black
//
//	  Rooibos
//	  red, sweet, no caffeine
//
//
//
//
//	  ↑/k up • ↓/j down • / filter • q quit • ? more
package main

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/andrinoff/bubblings/play"
)

type drink struct {
	name, notes string
}

func (d drink) Title() string       { return d.name }
func (d drink) Description() string { return d.notes }

// ??? drink needs one more method to be a list.Item

type model struct {
	list list.Model
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	return tea.NewView(m.list.View())
}

func main() {
	items := []list.Item{
		drink{"Earl Grey", "black, bergamot"},
		drink{"Sencha", "green, grassy"},
		drink{"Oolong", "half green, half black"},
		drink{"Rooibos", "red, sweet, no caffeine"},
	}
	l := list.New(items, list.NewDefaultDelegate(), 40, 20)
	l.Title = "Teas"
	play.Run(model{list: l})
}
