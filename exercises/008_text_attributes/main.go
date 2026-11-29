// Terminals can do more than just color. Most of them also understand a
// handful of text "attributes", and Lip Gloss has a setter for each one:
//
//	lipgloss.NewStyle().Bold(true)           // thick letters
//	lipgloss.NewStyle().Italic(true)         // slanted letters
//	lipgloss.NewStyle().Underline(true)      // a line under the text
//	lipgloss.NewStyle().Strikethrough(true)  // a line through the text
//	lipgloss.NewStyle().Faint(true)          // dimmed, for less important text
//
// Notice that every one of them takes a bool. That's on purpose: it lets
// you turn an attribute off again, or decide at runtime:
//
//	style = style.Bold(isSelected)
//
// Every setter also has a matching getter, so you can ask a style what it
// will do. GetBold returns true if the style is bold, and so on.
//
// Some terminals ignore some attributes (italic and faint are the usual
// suspects), so don't build a UI that NEEDS them to make sense.
//
// Two of the styles below are broken. Fix them so the program prints:
//
//	bold italic underline strikethrough faint
//	bold? true strikethrough? true
package main

import (
	"charm.land/lipgloss/v2"
	"charm.land/tone"
)

func main() {
	bold := lipgloss.NewStyle().Foreground(tone.Cheeky).Bold()
	italic := lipgloss.NewStyle().Foreground(tone.Blush).Italic(true)
	underline := lipgloss.NewStyle().Foreground(tone.Mauve).Underline(true)
	strike := lipgloss.NewStyle().Foreground(tone.Charple).Strikethrough(false)
	faint := lipgloss.NewStyle().Foreground(tone.Anchovy).Faint(true)

	lipgloss.Println(
		bold.Render("bold"),
		italic.Render("italic"),
		underline.Render("underline"),
		strike.Render("strikethrough"),
		faint.Render("faint"),
	)

	// Getters let you ask a style about itself.
	lipgloss.Println("bold?", bold.GetBold(), "strikethrough?", strike.GetStrikethrough())
}
