// Setting cells one at a time is great for understanding, but nobody wants
// to style a whole UI that way. You already know a much nicer way to make
// pretty text: Lip Gloss! Lip Gloss gives you a string full of ANSI escape
// codes. Ultraviolet can read those codes and turn the string back into
// cells, each with the right uv.Style. That's a uv.StyledString:
//
//	ss := uv.NewStyledString(lipglossOutput)
//	ss.Draw(scr, area)   // decode it into cells, inside area
//
// Two things to know:
//
//  1. Draw wants a uv.Screen, not a plain *uv.Buffer. A Screen is anything
//     that can hold cells AND knows how to measure character widths.
//     uv.NewScreenBuffer(w, h) gives you an in-memory one. It has the same
//     String() and Render() you already know.
//
//  2. Draw only draws inside area. Anything outside is cut off, so the area
//     must be big enough. uv.Rect(x, y, width, height) makes one, and the
//     StyledString can tell you its own size: ss.Bounds() is a rectangle
//     exactly as big as the text, and ss.Height() is how many lines it has.
//
// We want to draw a little bordered badge two columns in and one row down,
// but only its top edge shows up. The program should print:
//
//	(a blank line, which bubblings ignores)
//	  ╭──────────╮
//	  │ uv rocks │
//	  ╰──────────╯
//	the cell at (4,2) is "u"
package main

import (
	"fmt"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func main() {
	badge := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF5FD2")).
		Foreground(lipgloss.Color("#04B575")).
		Bold(true).
		Padding(0, 1).
		Render("uv rocks")

	ss := uv.NewStyledString(badge)
	scr := uv.NewScreenBuffer(16, 4)

	// Two columns in, one row down, as wide as the badge, and... one row tall?
	area := uv.Rect(2, 1, ss.Bounds().Dx(), 1)
	ss.Draw(scr, area)

	fmt.Println(scr.Render())
	fmt.Printf("the cell at (4,2) is %q\n", scr.CellAt(4, 2).Content)
}
