// Hex colors are great, but not every terminal can show 16 million colors.
// Older terminals only know 256 colors, and the oldest only 16. Lip Gloss
// lets you use those palettes directly, too.
//
// The 16 basic "ANSI" colors have names. They're constants in lipgloss:
//
//	lipgloss.Black, lipgloss.Red, lipgloss.Green, lipgloss.Yellow,
//	lipgloss.Blue, lipgloss.Magenta, lipgloss.Cyan, lipgloss.White,
//	...and a Bright version of each, like lipgloss.BrightRed.
//
// What they actually look like is up to the user's terminal theme. That's
// a feature: basic colors always fit in with the user's setup.
//
// The 256-color palette has no names, just numbers from 0 to 255. Pass the
// number to lipgloss.Color, as a STRING, the same function you used for hex:
//
//	lipgloss.Color("201")       // a vivid pink from the 256-color palette
//	lipgloss.Color("#FF5FD2")   // a "true color" hex value
//
// Every color, whatever palette it comes from, is a color.Color. So all of
// them work with Foreground, and also with Background, which paints the
// cells behind the text:
//
//	lipgloss.NewStyle().Foreground(lipgloss.Black).Background(lipgloss.Yellow)
//
// And when you print with lipgloss.Println, fancy colors are automatically
// converted to the closest color the terminal can actually show.
//
// This color swatch doesn't compile. Fix it so it prints:
//
//	palette:  red   magenta   201   33
package main

import "charm.land/lipgloss/v2"

func main() {
	chip := lipgloss.NewStyle().Foreground(lipgloss.BrightWhite).Bold(true)

	// Two of the 16 named basic colors...
	red := chip.Background(lipgloss.Red)
	magenta := chip.Background(lipgloss.Pink)

	// ...and two numbered colors from the 256-color palette.
	pink := chip.Background(lipgloss.Color(201))
	blue := chip.Background(lipgloss.Color("33"))

	lipgloss.Println(
		"palette:",
		red.Render(" red "),
		magenta.Render(" magenta "),
		pink.Render(" 201 "),
		blue.Render(" 33 "),
	)
}
