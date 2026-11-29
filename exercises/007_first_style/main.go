// Welcome to Lip Gloss! Lip Gloss is the library Charm apps use to make
// terminal text pretty: colors, bold text, padding, borders, layouts...
//
// Everything in Lip Gloss starts with a Style. A style is a list of rules,
// like a tiny bit of CSS, that you build up by chaining method calls:
//
//	style := lipgloss.NewStyle().
//	    Bold(true).
//	    Foreground(tone.Cheeky)
//
// (tone.Cheeky is a pink from CharmTone, Charm's own color palette, in the
// charm.land/tone package. You'll learn all about colors in 009.)
//
// A style doesn't print anything on its own. To use it, you hand some text
// to its Render method, and it gives you back a NEW string with all the
// styling baked in, as invisible ANSI escape codes wrapped around the text:
//
//	pretty := style.Render("hi!")   // "\x1b[1;38;2;...mhi!\x1b[m"
//
// Finally, print it with lipgloss.Println instead of fmt.Println. It works
// the same, but it also checks what the terminal can do and gently
// "downsamples" colors that it can't show, so your app looks right in every
// terminal, even ancient ones.
//
// This program builds a style but forgets to give it any text. Fix it so it
// prints:
//
//	Hello, Lip Gloss!
package main

import (
	"charm.land/lipgloss/v2"
	"charm.land/tone"
)

func main() {
	style := lipgloss.NewStyle().
		Bold(true).
		Foreground(tone.Cheeky)

	// Render returns the styled version of the text you give it.
	// What text are we giving it here?
	greeting := style.Render()

	lipgloss.Println(greeting)
}
