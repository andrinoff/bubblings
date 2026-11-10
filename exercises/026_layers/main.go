// Joining and placing are great for layouts where blocks sit NEXT to each
// other. But what about things that sit ON TOP of each other, like a popup
// over the rest of your app, or overlapping windows? For that, Lip Gloss
// has layers.
//
// A Layer is a rendered string with a position:
//
//	lipgloss.NewLayer(popup).X(10).Y(3).Z(1)
//
// X and Y are how many cells from the left and top it starts. Z is its
// height in the stack: layers with a bigger Z are drawn later, so they
// cover the ones below. Think of sheets of paper on a desk.
//
// A Compositor collects layers and flattens them into one picture:
//
//	comp := lipgloss.NewCompositor(background, popup)
//	lipgloss.Println(comp.Render())
//
// Under the hood it draws each layer, from the lowest Z to the highest,
// onto a Canvas: a grid of terminal cells. Later layers overwrite the cells
// of earlier ones, colors and all. (You can use a lipgloss.NewCanvas
// yourself if you want to draw cell by cell.)
//
// Layers can also have IDs, and the compositor can tell you which layer is
// at a given cell with Hit(x, y). That's how you'd find out what the user
// clicked on.
//
// The alert below is supposed to pop up IN FRONT of the chat window, but
// it's stuck behind it. Fix the stacking so the program prints:
//
//	· · · · · · · · · · · · · · · · · ·
//	· ╭──────────────╮· · · · · · · · ·
//	· │ chat         │· · · · · · · · ·
//	· │ hi!   ╭──────────────────╮· · ·
//	· │ how ar│ new message!     │· · ·
//	· ╰───────│ from: gopher     │· · ·
//	· · · · · ╰──────────────────╯· · ·
//	· · · · · · · · · · · · · · · · · ·
//	top layer at (12, 4): alert
package main

import (
	"strings"

	"charm.land/lipgloss/v2"
)

func main() {
	dots := lipgloss.NewStyle().Foreground(lipgloss.Color("#5A4A8A"))
	row := strings.TrimSpace(strings.Repeat("· ", 18))
	desk := dots.Render(strings.TrimSuffix(strings.Repeat(row+"\n", 8), "\n"))

	window := lipgloss.NewStyle().
		Width(16).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4"))

	chat := window.Render("chat\nhi!\nhow are you?")
	alert := window.
		Width(20).
		Foreground(lipgloss.Color("#FFFDF5")).
		Background(lipgloss.Color("#AD58B4")).
		BorderForeground(lipgloss.Color("#FF5FD2")).
		Render("new message!\nfrom: gopher")

	comp := lipgloss.NewCompositor(
		lipgloss.NewLayer(desk).ID("desk").Z(0),
		lipgloss.NewLayer(chat).ID("chat").X(2).Y(1).Z(2),
		lipgloss.NewLayer(alert).ID("alert").X(10).Y(3).Z(1),
	)

	lipgloss.Println(comp.Render())

	// Hit tells you which layer is on top at a cell. Handy for mouse clicks.
	lipgloss.Printf("top layer at (12, 4): %s\n", comp.Hit(12, 4).ID())
}
