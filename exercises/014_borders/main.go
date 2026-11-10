// Borders draw a frame around a style, using box-drawing characters that
// almost every terminal font has.
//
//	lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Render("hi")
//
//	╭──╮
//	│hi│
//	╰──╯
//
// Lip Gloss comes with a bunch of ready-made borders. Each one is a
// function that returns a lipgloss.Border value:
//
//	lipgloss.NormalBorder()    ┌─┐  plain and clean
//	lipgloss.RoundedBorder()   ╭─╮  soft corners, very Charm
//	lipgloss.ThickBorder()     ┏━┓  bold
//	lipgloss.DoubleBorder()    ╔═╗  fancy
//	lipgloss.BlockBorder()     ███  chunky
//	lipgloss.ASCIIBorder()     +-+  for terminals without Unicode
//	lipgloss.HiddenBorder()    takes up space, but draws nothing
//
// A lipgloss.Border is just a struct of strings (Top, Left, TopLeft...), so
// you can also make your own.
//
// The border goes around the padding, and the margin goes around the
// border. Same box model as CSS: margin > border > padding > text.
//
// This program doesn't compile. Read the error carefully: it's about the
// difference between a function and what the function returns. Fix it so
// it prints:
//
//	╭────────────╮
//	│  rounded   │
//	╰────────────╯
//	╔════════════╗
//	║   double   ║
//	╚════════════╝
//	┏━━━━━━━━━━━━┓
//	┃   thick    ┃
//	┗━━━━━━━━━━━━┛
package main

import "charm.land/lipgloss/v2"

func main() {
	box := lipgloss.NewStyle().
		Width(14).
		Align(lipgloss.Center)

	rounded := box.Border(lipgloss.RoundedBorder).BorderForeground(lipgloss.Color("#FF5FD2"))
	double := box.Border(lipgloss.DoubleBorder()).BorderForeground(lipgloss.Color("#C77DFF"))
	thick := box.Border(lipgloss.ThickBorder).BorderForeground(lipgloss.Color("#7D56F4"))

	lipgloss.Println(rounded.Render("rounded"))
	lipgloss.Println(double.Render("double"))
	lipgloss.Println(thick.Render("thick"))
}
