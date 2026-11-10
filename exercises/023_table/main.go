// Lining up rows and columns by hand is tedious, so Lip Gloss comes with a
// table package: charm.land/lipgloss/v2/table. You give it headers and rows,
// and it works out the column widths and draws the borders.
//
//	t := table.New().
//	    Border(lipgloss.RoundedBorder()).
//	    Headers("Name", "Age").
//	    Row("Kini", "4").
//	    Row("Eli", "1")
//	lipgloss.Println(t)
//
// Note that a table is a *table.Table (a pointer), not a value like Style,
// and that you print the table itself: it has a String method.
//
// To style the cells, you give the table a StyleFunc. The table calls it
// once for every cell, with that cell's row and column, and uses the style
// you return:
//
//	t.StyleFunc(func(row, col int) lipgloss.Style {
//	    if col == 0 {
//	        return nameStyle
//	    }
//	    return otherStyle
//	})
//
// Rows are counted from 0, starting at the first row of DATA. The header is
// not row 0. It has its own special row number: the constant
// table.HeaderRow, which is -1. (Watch out, even some docs get this wrong!)
//
// This menu wants a centered, bold header, but the styles landed on the
// wrong row. Fix it so it prints:
//
//	╭─────────────┬───────────┬───────╮
//	│   Flavor    │ Sweetness │ Price │
//	├─────────────┼───────────┼───────┤
//	│ Taro        │ 50%       │ $5.50 │
//	│ Brown Sugar │ 100%      │ $6.00 │
//	│ Matcha      │ 30%       │ $5.75 │
//	╰─────────────┴───────────┴───────╯
package main

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
)

func main() {
	pink := lipgloss.Color("#FF5FD2")
	purple := lipgloss.Color("#7D56F4")

	header := lipgloss.NewStyle().Foreground(pink).Bold(true).Padding(0, 1).Align(lipgloss.Center)
	cell := lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFDF5")).Padding(0, 1)
	zebra := cell.Foreground(lipgloss.Color("#C9B6FF"))

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(purple)).
		Headers("Flavor", "Sweetness", "Price").
		Row("Taro", "50%", "$5.50").
		Row("Brown Sugar", "100%", "$6.00").
		Row("Matcha", "30%", "$5.75").
		StyleFunc(func(row, col int) lipgloss.Style {
			switch {
			case row == 0:
				return header
			case row%2 == 0:
				return cell
			default:
				return zebra
			}
		})

	lipgloss.Println(t)
}
