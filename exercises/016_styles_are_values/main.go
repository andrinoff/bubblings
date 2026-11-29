// Remember exercise 003? Structs are values, and methods with a value
// receiver work on a copy. A lipgloss.Style is exactly that kind of value.
// Every setter returns a NEW style and leaves the old one alone:
//
//	base := lipgloss.NewStyle().Bold(true)
//	big := base.Padding(1, 4)   // base still has no padding!
//
// That's what makes styles so pleasant to share. Build one base style, then
// make variations of it, and none of them can mess up the others. Plain
// assignment makes a copy too:
//
//	warning := base             // a copy, safe to change
//	warning = warning.Foreground(lipgloss.Yellow)
//
// The flip side: if you call a setter and ignore what it returns, nothing
// happens at all. The compiler won't warn you, either.
//
// There's one more way to share rules: Inherit. a.Inherit(b) copies every
// rule that b has set and a hasn't, into a NEW style:
//
//	title := lipgloss.NewStyle().Underline(true).Inherit(base)
//	// title is underlined AND bold
//
// Rules a already has win, and padding and margins are never inherited.
//
// Two things are broken below. The alert card should have a double border,
// and the footer should look like a card too. Fix it so it prints:
//
//	╭──────────────────────────╮
//	│ 3 new bubbles arrived    │
//	╰──────────────────────────╯
//	╔══════════════════════════╗
//	║ 1 bubble popped!         ║
//	╚══════════════════════════╝
//	╭──────────────────────────╮
//	│that's all for today      │
//	╰──────────────────────────╯
package main

import "charm.land/lipgloss/v2"

func main() {
	card := lipgloss.NewStyle().
		Width(28).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4"))

	alert := card
	alert = alert.BorderForeground(lipgloss.Color("#FF5F87"))
	alert.Border(lipgloss.DoubleBorder())

	// The footer has its own italic look. Use Inherit so it gets everything
	// else (width, border, colors) from card. Notice it will NOT get the
	// padding, since Inherit skips padding and margins.
	footer := lipgloss.NewStyle().Italic(true).Faint(true)

	lipgloss.Println(card.Render("3 new bubbles arrived"))
	lipgloss.Println(alert.Render("1 bubble popped!"))
	lipgloss.Println(footer.Render("that's all for today"))
}
