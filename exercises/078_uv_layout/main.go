// Working out every rectangle by hand gets old fast: "the sidebar is 6
// wide, so the main area starts at 6 and is width-6 wide, unless the window
// is..." The layout package does that arithmetic for you.
//
//	import "github.com/charmbracelet/ultraviolet/layout"
//
// You describe how big each piece should be with CONSTRAINTS:
//
//	layout.Len(3)       // exactly 3 cells
//	layout.Fill(1)      // whatever is left over
//	layout.Percent(50)  // half of the space
//	layout.Min(10), layout.Max(10), layout.Ratio{Num: 1, Den: 3}...
//
// then pick a direction and split a rectangle:
//
//	layout.Vertical(...)    // pieces stacked top to bottom
//	layout.Horizontal(...)  // pieces side by side, left to right
//
// Split gives you back one rectangle per constraint, in order. Assign is a
// neat way to put them straight into variables:
//
//	var top, rest uv.Rectangle
//	layout.Vertical(layout.Len(1), layout.Fill(1)).
//		Split(area).
//		Assign(&top, &rest)
//
// And since every piece is just a uv.Rectangle, you can split the pieces
// again. That's how you build any screen: split, then split the parts.
//
// We want a header row, a footer row, and between them a sidebar 5 cells
// wide next to the main area. Two things are off. The program should print:
//
//	HHHHHHHHHHHHHHHHHHHH
//	sssss...............
//	sssss...............
//	sssss...............
//	FFFFFFFFFFFFFFFFFFFF
package main

import (
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/ultraviolet/layout"
)

// paint fills area with the letter s on a colored background.
func paint(buf *uv.Buffer, area uv.Rectangle, s string, bg color.Color) {
	cell := &uv.Cell{Content: s, Width: 1, Style: uv.Style{Fg: lipgloss.Color("#FFFDF5"), Bg: bg}}
	buf.FillArea(cell, area)
}

func main() {
	buf := uv.NewBuffer(20, 5)

	var header, body, footer uv.Rectangle
	layout.Vertical(layout.Len(1), layout.Fill(1), layout.Len(1)).
		Split(buf.Bounds()).
		Assign(&header, &body, ???)

	// The sidebar and the main area sit side by side.
	var sidebar, content uv.Rectangle
	layout.Vertical(layout.Len(5), layout.Fill(1)).
		Split(body).
		Assign(&sidebar, &content)

	paint(buf, header, "H", lipgloss.Color("#7D56F4"))
	paint(buf, sidebar, "s", lipgloss.Color("#04B575"))
	paint(buf, content, ".", lipgloss.Color("#3C3C3C"))
	paint(buf, footer, "F", lipgloss.Color("#FF5FD2"))

	fmt.Println(buf.Render())
}
