// Lists are everywhere in terminal apps, and charm.land/lipgloss/v2/list
// draws them for you:
//
//	l := list.New("Milk tea", "Fruit tea", "Slush")
//	lipgloss.Println(l)
//
//	• Milk tea
//	• Fruit tea
//	• Slush
//
// The "•" is called the enumerator. You can swap it for one of the
// built-ins, list.Bullet, list.Dash, list.Asterisk, list.Arabic (1. 2. 3.),
// list.Alphabet (A. B. C.) or list.Roman (I. II. III.):
//
//	l.Enumerator(list.Roman)
//
// Notice that we pass list.Roman without calling it. An enumerator is a
// FUNCTION (remember exercise 006?) and the list calls it once for every
// item, passing in all the items and the index of the one being drawn:
//
//	type Enumerator func(items list.Items, index int) string
//
// So making your own enumerator is just writing a function with exactly
// that signature. The index starts at 0, and you can return anything:
//
//	func stars(_ list.Items, i int) string { return strings.Repeat("*", i+1) }
//
// To nest lists, put a list inside a list. Each list keeps its own
// enumerator and styles. The list also lines the enumerators up for you, so
// "II." and "III." end up nicely right-aligned.
//
// The "arrow" enumerator below doesn't have the right shape to be an
// enumerator. Fix it so the program prints:
//
//	  I. Milk teas
//	     → classic
//	     → taro
//	 II. Fruit teas
//	     → passion fruit
//	     → lychee
//	III. Toppings
package main

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/list"
)

func arrow(index int) string {
	return "→"
}

func main() {
	// A custom EnumeratorStyle replaces the default one, which had a space
	// after the enumerator. So we add that space back with PaddingRight.
	pink := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5FD2")).PaddingRight(1)
	purple := lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).PaddingRight(1)

	milk := list.New("classic", "taro").Enumerator(arrow).EnumeratorStyle(pink)
	fruit := list.New("passion fruit", "lychee").Enumerator(arrow).EnumeratorStyle(pink)

	menu := list.New(
		"Milk teas", milk,
		"Fruit teas", fruit,
		"Toppings",
	).
		Enumerator(list.Roman).
		EnumeratorStyle(purple).
		// The Indenter is what goes in front of nested items. Five cells
		// (four spaces plus the default padding of one) tucks them neatly
		// under their parent's text.
		Indenter(func(list.Items, int) string { return "    " }).
		ItemStyle(lipgloss.NewStyle().Bold(true))

	lipgloss.Println(menu)
}
