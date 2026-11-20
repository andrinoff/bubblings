// JoinVertical is JoinHorizontal's sibling: it stacks blocks on top of
// each other.
//
//	lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
//
// "Can't I just glue them together with + and a newline?" Sometimes. But
// blocks often have different widths, and then you need to decide how they
// line up. JoinVertical's first argument is a Position again, this time
// across:
//
//	lipgloss.Left     // 0.0: line up the left edges
//	lipgloss.Center   // 0.5: center each block over the others
//	lipgloss.Right    // 1.0: line up the right edges
//
// And without a newline between them, + doesn't stack anything at all. It
// just sticks the next block onto the end of the last line.
//
// Between JoinHorizontal and JoinVertical you can build almost any layout:
// join a row of blocks horizontally, then stack rows vertically, then put
// that next to a sidebar...
//
// This receipt tries to stack its parts by adding strings together. Use
// JoinVertical, centered, so it prints:
//
//	╭──────────────────╮
//	│ BUBBLE TEA HOUSE │
//	╰──────────────────╯
//	  1x taro, 2x mango
//	     total: $13
//	    ~ thank you ~
package main

import "charm.land/lipgloss/v2"

func main() {
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF5FD2")).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Render("BUBBLE TEA HOUSE")

	// Align centers the lines INSIDE this block. JoinVertical will then
	// center the whole block under the header.
	order := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFDF5")).
		Align(lipgloss.Center).
		Render("1x taro, 2x mango\ntotal: $13")

	footer := lipgloss.NewStyle().
		Italic(true).
		Foreground(lipgloss.Color("#AD58B4")).
		Render("~ thank you ~")

	receipt := header + order + footer

	lipgloss.Println(receipt)
}
