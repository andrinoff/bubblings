// Final exercise of the Ultraviolet section: let's put the pieces together
// into a little dashboard. Here's everything you've got in your toolbox:
//
//	uv.NewScreenBuffer(w, h)     a canvas of cells you can draw on
//	uv.RoundedBorder()           a frame, drawn with border.Draw(scr, area)
//	area.Inset(1)                the space inside a frame
//	layout.Vertical(...)         split a rectangle into rows...
//	layout.Horizontal(...)       ...or into columns
//	uv.NewStyledString(s)        Lip Gloss output, turned into cells
//	screen.NewContext(scr)       a pen for drawing text
//
// One new trick: layouts can have PADDING, empty space around the edge
// before anything is split. layout.Pad works like CSS: Pad(1) is 1 on every
// side, Pad(0, 1) is 0 top and bottom, 1 left and right.
//
// And one more: a *uv.Buffer is something you can draw, too! Build a piece
// of the UI in its own little buffer, then stamp it onto the screen:
//
//	piece := uv.NewBuffer(10, 3)
//	// ... draw on piece ...
//	piece.Draw(scr, area)    // copies its cells into area of scr
//
// That's how bigger UIs are composed: every part draws itself into its own
// rectangle, and nobody needs to know where on the screen they ended up.
//
// Two things are wrong: the bar chart has nowhere to go, and the title is
// drawn in the wrong place. The program should print:
//
//	╭──────────────────────────────╮
//	│ bubblings dashboard          │
//	│                              │
//	│ cpu  42%  ███████░░░░░░░░░░░ │
//	│ mem  73%  █████████████░░░░░ │
//	│ disk 12%  ██░░░░░░░░░░░░░░░░ │
//	╰──────────────────────────────╯
package main

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/ultraviolet/layout"
	"github.com/charmbracelet/ultraviolet/screen"
)

type stat struct {
	name    string
	percent int
}

var stats = []stat{{"cpu", 42}, {"mem", 73}, {"disk", 12}}

var (
	pink   = lipgloss.Color("#FF5FD2")
	purple = lipgloss.Color("#7D56F4")
	green  = lipgloss.Color("#04B575")
	gray   = lipgloss.Color("#3C3C3C")
)

// barChart builds the bars in a buffer of their own, one row per stat.
func barChart(width int) *uv.Buffer {
	buf := uv.NewBuffer(width, len(stats))
	full := &uv.Cell{Content: "█", Width: 1, Style: uv.Style{Fg: green}}
	empty := &uv.Cell{Content: "░", Width: 1, Style: uv.Style{Fg: gray}}
	for y, s := range stats {
		filled := s.percent * width / 100
		buf.FillArea(full, uv.Rect(0, y, filled, 1))
		buf.FillArea(empty, uv.Rect(filled, y, width-filled, 1))
	}
	return buf
}

// labels renders the stat names and numbers with Lip Gloss.
func labels() string {
	name := lipgloss.NewStyle().Foreground(purple)
	value := lipgloss.NewStyle().Bold(true)
	var lines []string
	for _, s := range stats {
		lines = append(lines, name.Render(fmt.Sprintf("%-4s", s.name))+" "+value.Render(fmt.Sprintf("%d%%", s.percent)))
	}
	return strings.Join(lines, "\n")
}

func main() {
	scr := uv.NewScreenBuffer(32, 7)
	area := scr.Bounds()

	border := uv.RoundedBorder().Style(uv.Style{Fg: pink})
	border.Draw(scr, area)

	var title, body uv.Rectangle
	layout.Vertical(layout.Len(2), layout.Fill(1)).
		WithPadding(layout.Pad(0, 1)).
		Split(area.Inset(1)).
		Assign(&title, &body)

	var left, right uv.Rectangle
	layout.Horizontal(layout.Len(10), layout.Fill(1)).
		Split(body).
		Assign(&left, &right)

	ctx := screen.NewContext(scr)
	ctx.SetForeground(pink)
	ctx.SetBold(true)
	// Draw the title at the top left corner of the title area.
	ctx.DrawString("bubblings dashboard", 0, 0)

	uv.NewStyledString(labels()).Draw(scr, left)
	barChart(right.Dx()).Draw(scr, ???)

	fmt.Println(scr.Render())
}
