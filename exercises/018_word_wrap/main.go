// Set a Width, and Lip Gloss word-wraps your text for you: it breaks lines
// at spaces so no line is wider than the space available. Long paragraphs
// become neat columns, without you counting a single character.
//
//	lipgloss.NewStyle().Width(10).Render("the quick brown fox")
//
//	the quick
//	brown fox
//
// Now the important part, which changed in Lip Gloss v2. Width is the width
// of the WHOLE block: the text, plus the padding, plus the border. (Only
// margins are added on top.) Like CSS's "box-sizing: border-box". So in
//
//	lipgloss.NewStyle().Width(20).Padding(0, 2).Border(lipgloss.NormalBorder())
//
// the box is 20 cells wide on screen, and the text wraps at
// 20 - 2 (border) - 4 (padding) = 14 cells.
//
// That's very handy: if your terminal is 80 columns wide, Width(80) fills
// it exactly, whatever padding and borders you add later.
//
// Someone wrote this card thinking Width only counts the text, and added
// the border and padding on top. The card should be exactly 30 cells wide.
// Fix it so it prints:
//
//	╭────────────────────────────╮
//	│                            │
//	│  Bubble tea was invented   │
//	│  in Taiwan in the 1980s.   │
//	│  The bubbles are tapioca   │
//	│  pearls, and they are      │
//	│  delightful.               │
//	│                            │
//	╰────────────────────────────╯
package main

import "charm.land/lipgloss/v2"

func main() {
	card := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFDF5")).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FF5FD2")).
		Width(24) // 24 for the text. Border and padding get added on top, right?

	fact := "Bubble tea was invented in Taiwan in the 1980s. " +
		"The bubbles are tapioca pearls, and they are delightful."

	lipgloss.Println(card.Render(fact))
}
