// Time for some geometry. Ultraviolet doesn't invent its own shapes; it uses
// the ones from Go's standard "image" package:
//
//	uv.Position  is an image.Point       {X, Y}
//	uv.Rectangle is an image.Rectangle   {Min, Max Point}
//
// and gives you two shortcuts to make them:
//
//	uv.Pos(3, 1)          // column 3, row 1
//	uv.Rect(2, 1, 8, 2)   // starts at column 2, row 1; 8 wide, 2 tall
//
// Careful: uv.Rect takes a WIDTH and a HEIGHT, not a second corner! Inside,
// it stores Min = (2,1) and Max = (2+8, 1+2) = (10,3). Max is "one past the
// end", so the rectangle covers columns 2..9 and rows 1..2.
//
// Because they're the standard types, you get a lot of handy methods for
// free:
//
//	r.Dx(), r.Dy()     // width and height
//	pos.In(r)          // is the point inside the rectangle?
//	r.Inset(1)         // the same rectangle, 1 cell smaller on every side
//	buf.Bounds()       // the rectangle covering the whole buffer
//
// Buffers use rectangles to work on whole areas at once:
//
//	buf.Fill(cell)              // every cell becomes a copy of cell
//	buf.FillArea(cell, area)    // only the cells inside area
//	buf.ClearArea(area)         // blank the cells inside area
//
// We fill a buffer with dots, then cut a "hole" that starts at column 2,
// row 1 and is 8 wide and 2 tall. Someone thought uv.Rect wanted the corner
// on the other side. The program should print:
//
//	............
//	..        ..
//	..  hole  ..
//	............
//	the hole is 8x2
//	(5,2) is in the hole: true
//	(10,2) is in the hole: false
package main

import (
	"fmt"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func main() {
	buf := uv.NewBuffer(12, 4)

	dot := &uv.Cell{Content: ".", Width: 1, Style: uv.Style{Fg: lipgloss.Color("#7D56F4")}}
	buf.Fill(dot)

	// From (2,1) to (10,3).
	hole := uv.Rect(2, 1, 10, 3)
	buf.ClearArea(hole)

	// Write "hole" two cells into the hole, on its last row.
	for i, r := range "hole" {
		x := hole.Min.X + 2 + i
		y := hole.Max.Y - 1
		buf.SetCell(x, y, &uv.Cell{Content: string(r), Width: 1, Style: uv.Style{Fg: lipgloss.Color("#FF5FD2")}})
	}

	fmt.Println(buf.Render())
	fmt.Printf("the hole is %dx%d\n", hole.Dx(), hole.Dy())
	for _, p := range []uv.Position{uv.Pos(5, 2), uv.Pos(10, 2)} {
		fmt.Printf("(%d,%d) is in the hole: %v\n", p.X, p.Y, p.In(hole))
	}
}
