// Padding is space INSIDE a style. Margin is space OUTSIDE of it.
//
// Think of a framed picture on a wall. The padding is the mat between the
// picture and the frame: it's part of the picture, and it shares its
// background color. The margin is the empty wall around the frame: it keeps
// other things away, and it's not painted.
//
//	lipgloss.NewStyle().
//	    Background(purple).
//	    Padding(0, 2).   // purple space around the text
//	    Margin(0, 3)     // plain, uncolored space around all of that
//
// Margin uses the same CSS-like shorthand as Padding: Margin(1),
// Margin(1, 3), Margin(1, 3, 2), Margin(1, 2, 3, 4). And there are
// MarginTop, MarginRight, MarginBottom and MarginLeft for single sides.
//
// The difference really shows once you add a background color or (soon) a
// border: padding grows the box, margin moves the box.
//
// To make the invisible visible, this program fills the padding with '*'
// and the margin with '.'. But it set the padding twice by mistake, and has
// no margin at all. Fix it so it prints:
//
//	...**taro**...
//	...**mango**...
package main

import "charm.land/lipgloss/v2"

func main() {
	flavor := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFDF5")).
		Background(lipgloss.Color("#AD58B4")).
		PaddingChar('*').
		MarginChar('.').
		Padding(0, 2).
		Padding(0, 3) // this one should go OUTSIDE the colored part

	lipgloss.Println(flavor.Render("taro"))
	lipgloss.Println(flavor.Render("mango"))
}
