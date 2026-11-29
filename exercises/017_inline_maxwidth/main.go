// Sometimes you don't control the text you're styling: user names, chat
// messages, file names. They might be huge, or have newlines in them, and
// they'll wreck your carefully planned layout. Lip Gloss has three tools
// for squeezing text into a space no matter what:
//
//	Inline(true)   forces everything onto ONE line: newlines become
//	               spaces, and padding, margins and borders are skipped.
//	MaxWidth(n)    cuts every line off after n cells.
//	MaxHeight(n)   keeps only the first n lines.
//
// Compare MaxWidth with Width. Width(n) makes the block exactly n wide, and
// if the text is too long it WRAPS onto more lines, so the block grows
// taller. MaxWidth(n) never adds lines: whatever doesn't fit is chopped off.
// Use Width when you want a neat paragraph, MaxWidth when you have exactly
// one row of space, like a list of chat previews or a status bar.
//
// These three are meant to be applied right before rendering, so they're
// often added on the spot:
//
//	lipgloss.Println(style.Inline(true).MaxWidth(10).Render(userInput))
//
// The chat previews below should be one line each, cut off at 24 cells.
// Fix the preview style so the program prints:
//
//	gopher: has anyone seen
//	ferris: hi!
//	charm: this message is t
//	--- inbox ---
//	3 new messages
//	from gopher
//	from ferris
package main

import "charm.land/lipgloss/v2"

func main() {
	messages := []string{
		"gopher: has anyone seen\nmy monocle?",
		"ferris: hi!",
		"charm: this message is too long to fit",
	}

	preview := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFA0E0")).
		Width(24) // ??? we want ONE line per message, at most 24 cells wide

	for _, m := range messages {
		lipgloss.Println(preview.Render(m))
	}

	// MaxHeight only keeps the first lines. Great for "the rest is hidden".
	inbox := lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).MaxHeight(3)
	lipgloss.Println("--- inbox ---")
	lipgloss.Println(inbox.Render("3 new messages\nfrom gopher\nfrom ferris\nfrom charm"))
}
