// Setting cells by hand is fine for a dot or two, but for text you want a
// pen. The screen package has one:
//
//	import "github.com/charmbracelet/ultraviolet/screen"
//
//	ctx := screen.NewContext(scr)    // scr is any uv.Screen
//
// A Context remembers a STYLE and a POSITION, like a pen that remembers its
// ink color and where it is on the paper.
//
//	ctx.SetForeground(lipgloss.Color("#FF5FD2"))   // change the ink
//	ctx.SetBold(true)
//	ctx.DrawString("hi", 3, 0)    // draw at column 3, row 0 (cut off at the edge)
//
// DrawString always says exactly where to draw. But a Context is also an
// io.Writer! That means fmt.Fprintf, fmt.Fprintln and friends can write into
// it, and they draw wherever the pen currently is. The pen then moves along,
// and wraps around to the next row at the edge, just like a terminal:
//
//	ctx.MoveTo(0, 2)                  // put the pen at column 0, row 2
//	fmt.Fprintf(ctx, "%d items", 3)   // draws "3 items" there
//
// A new Context's pen starts at (0, 0). Our program draws a title on row 0
// with DrawString, then writes the stats with fmt.Fprintln starting on row
// 2, but the stats come out over the title. It should print:
//
//	  ULTRAVIOLET
//
//	cells: 155
//	this line is too long and wraps
//	 around
package main

import (
	"fmt"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/ultraviolet/screen"
)

func main() {
	scr := uv.NewScreenBuffer(31, 5)
	ctx := screen.NewContext(scr)

	ctx.SetForeground(lipgloss.Color("#FF5FD2"))
	ctx.SetBold(true)
	ctx.DrawString("ULTRAVIOLET", 2, 0)

	ctx.SetForeground(lipgloss.Color("#04B575"))
	ctx.SetBold(false)
	// ??? the pen is still at (0, 0). Move it to the start of row 2.
	fmt.Fprintln(ctx, "cells:", scr.Width()*scr.Height())
	fmt.Fprint(ctx, "this line is too long and wraps around")

	fmt.Println(scr.Render())
}
