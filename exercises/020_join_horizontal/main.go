// So far we've styled one block at a time. Real UIs put blocks side by side
// and on top of each other. That's what the Join functions are for.
//
// You can't put two multi-line blocks side by side with +. Gluing strings
// together only joins the last line of the first to the first line of the
// second. JoinHorizontal does it properly, line by line:
//
//	lipgloss.JoinHorizontal(lipgloss.Top, left, middle, right)
//
// When the blocks have different heights, the first argument decides how
// they line up. It's a Position, from 0.0 to 1.0, just like Align:
//
//	lipgloss.Top      // 0.0: line up the top edges
//	lipgloss.Center   // 0.5: line up the middles
//	lipgloss.Bottom   // 1.0: line up the bottom edges
//
// Shorter blocks are filled out with spaces, so the result is always a
// neat rectangle.
//
// This bar chart of bubble tea sales has its bars hanging from the ceiling
// like stalactites. Bar charts stand on the ground! Fix it so it prints:
//
//	         ██
//	      ██ ██
//	   ██ ██ ██
//	██ ██ ██ ██
//	██ ██ ██ ██
//	Mo Tu We Th
package main

import (
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/tone"
)

func main() {
	sales := []int{2, 3, 4, 5}
	days := []string{"Mo", "Tu", "We", "Th"}
	colors := []tone.Key{tone.Charple, tone.Urchin, tone.Macaron, tone.Cheeky}

	var bars []string
	for i, n := range sales {
		bar := lipgloss.NewStyle().
			Foreground(colors[i]).
			MarginRight(1).
			Render(strings.TrimSuffix(strings.Repeat("██\n", n), "\n"))
		bars = append(bars, bar)
	}

	lipgloss.Println(lipgloss.JoinHorizontal(lipgloss.Top, bars...))
	lipgloss.Println(strings.Join(days, " "))
}
