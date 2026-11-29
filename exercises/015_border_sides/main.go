// A border doesn't have to go all the way around. Border takes a border
// style and then, optionally, which sides to draw, as bools. They follow the
// same clockwise shorthand you learned for Padding and Margin:
//
//	Border(b)                            // all four sides
//	Border(b, true, false)               // top and bottom only
//	Border(b, false, true, false, false) // top, RIGHT, bottom, left
//
// You can also flip sides one at a time with BorderTop, BorderRight,
// BorderBottom and BorderLeft. A side-only border is a great way to make a
// heading underline, a divider, or a "quote" bar down the left of a block.
//
// Borders get their own colors, separate from the text:
//
//	BorderForeground(pink)                // every side
//	BorderForeground(pink, purple)        // top/bottom, left/right
//	BorderLeftForeground(pink)            // just one side
//
// Without BorderForeground, the border uses the terminal's default text
// color. It does NOT pick up the style's Foreground.
//
// The heading below should be underlined, and the quote should have a bar
// down its left side only. Fix the sides so it prints:
//
//	Proverb of the day
//	══════════════════
//	┃ Don't communicate by sharing memory,
//	┃ share memory by communicating.
package main

import "charm.land/lipgloss/v2"

func main() {
	heading := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF5FD2")).
		Border(lipgloss.DoubleBorder(), true, false, false, false).
		BorderForeground(lipgloss.Color("#7D56F4"))

	quote := lipgloss.NewStyle().
		Italic(true).
		Foreground(lipgloss.Color("#FFFDF5")).
		PaddingLeft(1).
		Border(lipgloss.ThickBorder(), false, true, false, false).
		BorderForeground(lipgloss.Color("#FF5FD2"))

	lipgloss.Println(heading.Render("Proverb of the day"))
	lipgloss.Println(quote.Render("Don't communicate by sharing memory,\nshare memory by communicating."))
}
