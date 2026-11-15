// The table component shows rows and columns, with a cursor that moves
// from row to row. You describe the columns, then hand it the rows:
//
//	columns := []table.Column{
//	    {Title: "Name", Width: 10},
//	    {Title: "Age", Width: 4},
//	}
//	rows := []table.Row{
//	    {"Ada", "36"},   // a Row is just a []string
//	    {"Alan", "41"},
//	}
//	t := table.New(
//	    table.WithColumns(columns),
//	    table.WithRows(rows),
//	    table.WithHeight(5),
//	)
//
// Like a text input, a table only reacts to keys when it's focused. A
// table that isn't focused is just a nice drawing. You can focus it with
// t.Focus(), or right away with the table.WithFocused(true) option.
//
// SelectedRow returns the row under the cursor, so SelectedRow()[0] is the
// first column of that row.
//
// Our space travel agency's table ignores the arrow keys. Bubblings presses
// down three times and then enter, so it should show:
//
//	┌──────────────────────────────┐
//	│ Planet     Moons  Day        │
//	│ Mercury    0      59 days    │
//	│ Venus      0      243 days   │
//	│ Earth      1      24 hours   │
//	│ Mars       2      25 hours   │
//	│ Jupiter    95     10 hours   │
//	└──────────────────────────────┘
//	🚀 Next stop: Mars!
package main

import (
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/andrinoff/bubblings/play"
)

var (
	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#626262"))
	choiceStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFAF5F"))
	helpStyle   = lipgloss.NewStyle().Faint(true)
)

type model struct {
	table  table.Model
	choice string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "enter":
			m.choice = m.table.SelectedRow()[0]
			return m, nil
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	status := helpStyle.Render("↑/↓: move • enter: book a trip • q: quit")
	if m.choice != "" {
		status = choiceStyle.Render("🚀 Next stop: " + m.choice + "!")
	}
	return tea.NewView(boxStyle.Render(m.table.View()) + "\n" + status)
}

func main() {
	columns := []table.Column{
		{Title: "Planet", Width: 9},
		{Title: "Moons", Width: 5},
		{Title: "Day", Width: 10},
	}
	rows := []table.Row{
		{"Mercury", "0", "59 days"},
		{"Venus", "0", "243 days"},
		{"Earth", "1", "24 hours"},
		{"Mars", "2", "25 hours"},
		{"Jupiter", "95", "10 hours"},
		{"Saturn", "274", "11 hours"},
		{"Uranus", "28", "17 hours"},
		{"Neptune", "16", "16 hours"},
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithHeight(6),
		table.WithWidth(30),
		// ??? the table should react to keys right away
	)
	play.Run(model{table: t})
}
