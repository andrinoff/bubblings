// Time for color! Foreground sets the color of the text itself:
//
//	style := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5FD2"))
//
// The easiest way to pick a color is a hex code, just like on the web:
// "#RRGGBB", where each pair is how much red, green and blue to mix, from
// 00 (none) to FF (all of it). "#FF5FD2" is lots of red, a little green and
// lots of blue: a hot pink.
//
// Here's the important bit. In Lip Gloss v2, a color is NOT a string. It's a
// color.Color, the same interface the standard library's image/color package
// uses. lipgloss.Color is a function that reads your hex string and returns a
// color.Color:
//
//	var pink color.Color = lipgloss.Color("#FF5FD2")
//
// So this does not compile, because a string is not a color.Color:
//
//	lipgloss.NewStyle().Foreground("#FF5FD2")   // compile error!
//
// That strictness is a good thing: since any color.Color works, you can
// build colors with math, blend them, or pass in colors from other Go
// libraries. (Careful: if lipgloss.Color can't understand your string, it
// quietly gives you "no color" rather than crashing.)
//
// Fix the colors so the program compiles and prints:
//
//	strawberry
//	grape
//	mint
package main

import "charm.land/lipgloss/v2"

func main() {
	strawberry := lipgloss.NewStyle().Foreground("#FF5F87")
	grape := lipgloss.NewStyle().Foreground("#AF87FF")
	mint := lipgloss.NewStyle().Foreground(lipgloss.Color("#5FFFAF"))

	lipgloss.Println(strawberry.Render("strawberry"))
	lipgloss.Println(grape.Render("grape"))
	lipgloss.Println(mint.Render("mint"))
}
