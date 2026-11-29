// Align and the Join functions position text relative to OTHER text. But
// sometimes you want to put something in a specific spot inside a space of
// a known size, like centering a dialog in the middle of the terminal.
// That's lipgloss.Place:
//
//	lipgloss.Place(width, height, hPos, vPos, content)
//
// It returns a block exactly width x height cells big, with your content
// sitting at the given horizontal and vertical Position inside it:
//
//	lipgloss.Place(80, 24, lipgloss.Center, lipgloss.Center, dialog)
//
// In a real app, width and height come from the terminal size (Bubble Tea
// tells you about it), so your dialog stays centered when the window is
// resized.
//
// If you only care about one direction, use PlaceHorizontal(width, pos,
// content) or PlaceVertical(height, pos, content).
//
// The empty space is normally plain spaces, but you can fill it with
// whatever you like using options at the end:
//
//	lipgloss.Place(40, 9, lipgloss.Center, lipgloss.Center, dialog,
//	    lipgloss.WithWhitespaceChars("·"),
//	    lipgloss.WithWhitespaceStyle(faintStyle))
//
// Fix the Place call so the little moon floats right in the middle of
// the night sky. It should print:
//
//	· · · · · · · · · · · · · · · · · · · ·
//	· · · · · · · · · · · · · · · · · · · ·
//	· · · · · · · · · · · · · · · · · · · ·
//	· · · · · · · ·╭───────╮· · · · · · · ·
//	· · · · · · · ·│ moon! │· · · · · · · ·
//	· · · · · · · ·╰───────╯· · · · · · · ·
//	· · · · · · · · · · · · · · · · · · · ·
//	· · · · · · · · · · · · · · · · · · · ·
//	· · · · · · · · · · · · · · · · · · · ·
//	                     made with Lip Gloss
package main

import "charm.land/lipgloss/v2"

func main() {
	moon := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FDFF8C")).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FDFF8C")).
		Render("moon!")

	stars := lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4"))

	// ??? These two positions put the moon in the corner, not the middle.
	sky := lipgloss.Place(40, 9, lipgloss.Left, lipgloss.Top, moon,
		lipgloss.WithWhitespaceChars("· "),
		lipgloss.WithWhitespaceStyle(stars),
	)
	lipgloss.Println(sky)

	// PlaceHorizontal only moves things sideways.
	signature := lipgloss.NewStyle().Faint(true).Render("made with Lip Gloss")
	lipgloss.Println(lipgloss.PlaceHorizontal(40, lipgloss.Right, signature))
}
