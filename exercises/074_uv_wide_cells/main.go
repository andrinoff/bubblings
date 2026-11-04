// Not every character is the same size in a terminal. Most letters take one
// column, but many characters, like Chinese, Japanese and Korean ones, and
// most emoji, take TWO:
//
//	cat|     <- 3 letters, 3 columns, then the bar
//	猫|      <- 1 character, 2 columns, then the bar
//
// That's why every uv.Cell has a Width next to its Content. A wide cell sits
// in its column and also covers the next one. Ultraviolet marks the covered
// column with an empty placeholder cell, so the grid still lines up.
//
// You rarely have to work out widths by hand. uv.NewCell measures the
// character for you, using a "width method" (ansi.WcWidth is the classic
// one, the same rules the terminal itself uses):
//
//	c := uv.NewCell(ansi.WcWidth, "猫")
//	c.Width   // 2
//
// The catch: when you draw a string cell by cell, the next cell has to go
// AFTER the whole previous cell, not just one column over. If you put a cell
// on top of the second half of a wide character, Ultraviolet has no choice
// but to erase the wide character (half a 猫 is not a thing).
//
// The draw function below moves one column at a time, no matter how wide
// each cell is. The two rows should line up, and the program should print:
//
//	猫猫猫|
//	abcdef|
//	"猫" is 2 cells wide
//	"a" is 1 cell wide
package main

import (
	"fmt"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// draw puts s on the buffer, starting at column x of row y.
func draw(buf *uv.Buffer, x, y int, s string) {
	for _, r := range s {
		c := uv.NewCell(ansi.WcWidth, string(r))
		buf.SetCell(x, y, c)
		x += 1
	}
}

func main() {
	buf := uv.NewBuffer(7, 2)
	draw(buf, 0, 0, "猫猫猫|")
	draw(buf, 0, 1, "abcdef|")
	fmt.Println(buf.String())

	for _, s := range []string{"猫", "a"} {
		c := uv.NewCell(ansi.WcWidth, s)
		if c.Width == 1 {
			fmt.Printf("%q is 1 cell wide\n", s)
		} else {
			fmt.Printf("%q is %d cells wide\n", s, c.Width)
		}
	}
}
