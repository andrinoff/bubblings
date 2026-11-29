// Ultraviolet has borders too, and they work like everything else here:
// cells drawn into a rectangle.
//
//	border := uv.RoundedBorder()    // also NormalBorder, ThickBorder, DoubleBorder...
//	border.Draw(scr, area)          // draws on the EDGE cells of area
//
// A uv.Border is just a struct with one uv.Side per edge and corner, and
// each Side is some Content plus a Style. Border.Style(s) gives you back a
// copy of the border with every side styled:
//
//	pink := uv.RoundedBorder().Style(uv.Style{Fg: lipgloss.Color("#FF5FD2")})
//
// Two Go details trip people up here:
//
//  1. Draw has a POINTER receiver: func (b *Border) Draw(...). Go can only
//     call it on something that has an address, like a variable. The result
//     of a function call doesn't have one, so this won't compile:
//
//     uv.RoundedBorder().Draw(scr, area)   // cannot call pointer method Draw
//
//     Put the border in a variable first, then call Draw on the variable.
//
//  2. The border sits ON the edges of the area, so the space for content is
//     one cell smaller on every side. That's area.Inset(1). Draw content into
//     the whole area instead, and it lands right on top of the border.
//     (StyledString.Draw even clears its area before drawing, so the border
//     would vanish completely!)
//
// The program should print:
//
//	╭──────────────╮
//	│ inside a box │
//	╰──────────────╯
package main

import (
	"fmt"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func main() {
	scr := uv.NewScreenBuffer(16, 3)
	area := scr.Bounds()

	uv.RoundedBorder().Style(uv.Style{Fg: lipgloss.Color("#FF5FD2")}).Draw(scr, area)

	// The content goes inside the border.
	inner := area
	text := lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575")).Render(" inside a box")
	uv.NewStyledString(text).Draw(scr, inner)

	fmt.Println(scr.Render())
}
