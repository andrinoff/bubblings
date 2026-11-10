// By default, a style is exactly as wide as its text. Width changes that:
// it makes the block a fixed number of cells wide, no matter how long the
// text is. That's how you get things to line up, like rows in a menu or
// buttons of the same size.
//
//	lipgloss.NewStyle().Width(20).Render("hi")   // "hi" + 18 spaces
//
// Once the block is wider than its text, there's room left over, and Align
// decides where the text sits in that room:
//
//	lipgloss.Left     // the default
//	lipgloss.Center
//	lipgloss.Right
//
// These are lipgloss.Position values. A Position is really just a number
// from 0.0 (left) to 1.0 (right), so Center is 0.5. You could even use 0.25.
//
// Here's the catch: Align only moves text around inside the room it has.
// With no Width, a single line has no extra room at all, so Align does
// nothing. (In a multi-line block, Align lines up the shorter lines against
// the longest one.)
//
// (MarginBottom(1) adds an empty line under each button, to space them out.)
//
// This menu wants every item centered in a 24-cell-wide button, but it
// never says how wide a button is. Fix it so it prints:
//
//	────────────────────────
//	    Classic Milk Tea
//
//	      Brown Sugar
//
//	   Matcha Strawberry
package main

import (
	"strings"

	"charm.land/lipgloss/v2"
)

func main() {
	button := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFDF5")).
		Background(lipgloss.Color("#FF5F87")).
		MarginBottom(1).
		Align(lipgloss.Center) // ??? center inside what?

	// A ruler, 24 cells wide, so you can see where the middle is.
	lipgloss.Println(strings.Repeat("─", 24))

	for _, item := range []string{"Classic Milk Tea", "Brown Sugar", "Matcha Strawberry"} {
		lipgloss.Println(button.Render(item))
	}
}
