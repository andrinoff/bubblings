// Padding is empty space added INSIDE a style, around the text. If the
// style has a background color, the padding gets painted too, which is how
// you turn a word into a chunky button or badge.
//
//	lipgloss.NewStyle().Background(purple).Padding(1, 4).Render("tea")
//
// You can set each side on its own with PaddingTop, PaddingRight,
// PaddingBottom and PaddingLeft. But most of the time you'll use the
// Padding shorthand, which works exactly like padding in CSS. What the
// numbers mean depends on how many you pass:
//
//	Padding(2)            // all four sides: 2
//	Padding(1, 4)         // top and bottom: 1, left and right: 4
//	Padding(1, 4, 2)      // top: 1, left and right: 4, bottom: 2
//	Padding(1, 2, 3, 4)   // top, right, bottom, left (clockwise from the top)
//
// Why use more padding on the sides? Because terminal cells are about twice
// as tall as they are wide. Padding(1, 2) looks about even on screen.
//
// Normally padding is made of spaces, which you can't see once colors are
// stripped. So below we use PaddingChar to fill the left and right padding
// with dots, letting you SEE it in the plain text output. (The rows of top
// and bottom padding stay blank, but you can count them.)
//
// The badge below has its padding numbers mixed up. Fix it so it prints:
//
//	before
//
//
//	........BOBA........
//
//
//	after
package main

import "charm.land/lipgloss/v2"

func main() {
	badge := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFDF5")).
		Background(lipgloss.Color("#7D56F4")).
		PaddingChar('.').
		// We want 2 rows above and below the text, and 8 columns on
		// each side of it.
		Padding(8, 2)

	lipgloss.Println("before")
	lipgloss.Println(badge.Render("BOBA"))
	lipgloss.Println("after")
}
