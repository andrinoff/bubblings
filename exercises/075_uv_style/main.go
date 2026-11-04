// So far our cells have been plain. Every uv.Cell also has a Style, and
// uv.Style is about as low level as styling gets:
//
//	type Style struct {
//		Fg             color.Color   // text color
//		Bg             color.Color   // background color
//		UnderlineColor color.Color
//		Underline      Underline     // uv.UnderlineSingle, uv.UnderlineCurly...
//		Attrs          uint8         // bold, italic, faint... as bit flags
//	}
//
// Any color.Color works for Fg and Bg, so lipgloss.Color("#FF5FD2") is fine.
//
// Attrs is the interesting one. It's a single number where each attribute is
// one bit:
//
//	uv.AttrBold    = 1   // 0000 0001
//	uv.AttrFaint   = 2   // 0000 0010
//	uv.AttrItalic  = 4   // 0000 0100
//	...
//
// To turn on several attributes, you combine the bits with | ("or"). To check
// whether one is on, you mask it with & ("and"):
//
//	attrs := uv.AttrBold | uv.AttrItalic   // 0000 0101: both on
//	attrs&uv.AttrBold != 0                 // true, bold is on
//
// Mix them up and you get uv.AttrBold & uv.AttrItalic, which is 0000 0000:
// no attributes at all!
//
// To see the colors, print the buffer with buf.Render() instead of
// buf.String(). Render writes the ANSI escape codes for each cell's style.
//
// Our banner should be bold AND italic. The program should print (with
// colors, which bubblings ignores when checking):
//
//	 ultraviolet
//	bold: true
//	italic: true
package main

import (
	"fmt"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func main() {
	style := uv.Style{
		Fg:    lipgloss.Color("#FFFDF5"),
		Bg:    lipgloss.Color("#7D56F4"),
		Attrs: uv.AttrBold & uv.AttrItalic,
	}

	text := " ultraviolet "
	buf := uv.NewBuffer(len(text), 1)
	for x, r := range text {
		buf.SetCell(x, 0, &uv.Cell{Content: string(r), Width: 1, Style: style})
	}

	fmt.Println(buf.Render())
	fmt.Println("bold:", style.Attrs&uv.AttrBold != 0)
	fmt.Println("italic:", style.Attrs&uv.AttrItalic != 0)
}
