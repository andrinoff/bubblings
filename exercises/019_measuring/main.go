// To lay things out, you constantly need to know how big a piece of text
// is. Your first instinct might be len(s). Don't! len counts BYTES, and
// that's wrong in several ways for terminal text:
//
//   - Many characters take more than one byte. "é" is 2 bytes, and the
//     Japanese "バ" is 3 bytes.
//   - Some characters are "wide": they take up TWO cells on screen. Most
//     Chinese, Japanese and Korean characters and most emoji are wide.
//   - Styled text is full of invisible ANSI escape codes, and len counts
//     every byte of those too.
//
// For example:
//
//	s := "バブル"            // "bubble" in Japanese
//	len(s)                  // 9 bytes
//	lipgloss.Width(s)       // 6 cells: what you actually see
//
// So Lip Gloss gives you functions that measure what you SEE:
//
//	lipgloss.Width(s)    // cells in the widest line
//	lipgloss.Height(s)   // number of lines
//	lipgloss.Size(s)     // both at once: w, h := lipgloss.Size(s)
//
// They ignore escape codes and know which characters are wide. Use them
// whenever you're doing layout math. Reach for len only when you really
// want bytes.
//
// This program draws a title with an underline exactly as wide as the
// title, then reports the size of a little card. Fix the two measurements
// so it prints:
//
//	バブルティー bubble tea
//	~~~~~~~~~~~~~~~~~~~~~~~
//	┌───────────┐
//	│ 3 flavors │
//	│ 2 sizes   │
//	└───────────┘
//	the card is 13x4
package main

import (
	"strings"

	"charm.land/lipgloss/v2"
)

func main() {
	pink := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5FD2")).Bold(true)
	purple := lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4"))

	title := pink.Render("バブルティー bubble tea")
	underline := purple.Render(strings.Repeat("~", len(title)))

	lipgloss.Println(title)
	lipgloss.Println(underline)

	card := lipgloss.NewStyle().
		Padding(0, 1).
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Render("3 flavors\n2 sizes")

	w := len(card)
	h := strings.Count(card, "\n")

	lipgloss.Println(card)
	lipgloss.Printf("the card is %dx%d\n", w, h)
}
