// Welcome to the basement! Lip Gloss, Bubble Tea and Bubbles all stand on
// top of a library called Ultraviolet (we import it as "uv"). It's the part
// that actually thinks about your terminal as a grid of little boxes.
//
// Each little box is a CELL. A cell holds one character (plus a style, which
// we'll get to soon). A BUFFER is a rectangle of cells, kept in memory:
//
//	buf := uv.NewBuffer(5, 2)   // 5 cells wide, 2 cells tall
//
//	  x→ 0 1 2 3 4
//	y 0  . . . . .
//	↓ 1  . . . . .
//
// A new buffer is full of blank cells. To put something on it, you set a
// cell at a position. x is the COLUMN (left to right), y is the ROW (top to
// bottom), both starting at 0:
//
//	buf.SetCell(4, 1, &uv.Cell{Content: "!", Width: 1})   // bottom right
//
// When you're done drawing, buf.String() turns the whole grid back into
// plain text, one line per row. (Later we'll use buf.Render(), which keeps
// the colors too.)
//
// This is exactly what Bubble Tea does with your View() every frame: it draws
// it into a buffer of cells, compares it with the previous frame, and only
// sends the cells that changed to the terminal.
//
// Our buffer should say "hello" on the first row and "uv" on the second, but
// one of the cells landed in the wrong spot. It should print:
//
//	hello
//	uv
package main

import (
	"fmt"

	uv "github.com/charmbracelet/ultraviolet"
)

func main() {
	buf := uv.NewBuffer(5, 2)

	// One cell per letter, moving one column to the right each time.
	for x, r := range "hello" {
		buf.SetCell(x, 0, &uv.Cell{Content: string(r), Width: 1})
	}

	// The second row: "u" in the first column, "v" in the second.
	buf.SetCell(1, 0, &uv.Cell{Content: "u", Width: 1})
	buf.SetCell(1, 1, &uv.Cell{Content: "v", Width: 1})

	fmt.Println(buf.String())
}
