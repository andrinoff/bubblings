// Ultraviolet doesn't only draw; it also reads your keyboard. When you
// press a key, the terminal sends some bytes, and Ultraviolet decodes them
// into a uv.KeyPressEvent, which is a uv.Key:
//
//	type Key struct {
//		Text string    // the text it types, if any: "a", "A", "?"
//		Mod  KeyMod    // modifiers: uv.ModCtrl, uv.ModAlt, uv.ModShift...
//		Code rune      // the key itself: 'a', uv.KeyEnter, uv.KeyUp...
//		...
//	}
//
// Sound familiar? It should! Bubble Tea's key messages are the very same
// thing. tea.Msg is just another name for uv.Event, and tea.KeyPressMsg has
// exactly the same fields as uv.KeyPressEvent; Bubble Tea converts one into
// the other and hands it to your Update:
//
//	var msg tea.Msg = tea.KeyPressMsg(ev)   // ev is a uv.KeyPressEvent
//
// A Key can describe itself in two ways:
//
//	k.Keystroke()  // always the keys you pressed: "ctrl+c", "shift+a", "enter"
//	k.String()     // the text it typed if there is any ("A"), else Keystroke()
//	               // (a space is "space", not " ")
//
// In Bubble Tea you usually switch on msg.String(). A uv.Key also has
// MatchString, which checks it against those names. Keys pressed together
// are joined with a "+", modifiers first:
//
//	k.MatchString("q", "ctrl+c")   // true for q OR ctrl+c
//
// Since both types have the same fields, you can turn a tea.KeyPressMsg
// straight back into a uv.Key with a conversion: uv.Key(msg).
//
// We build a few keys by hand (no keyboard needed) and check which ones
// should quit the program. The ctrl+c key is missing its modifier, and the
// quit check doesn't quite speak the right language. It should print:
//
//	q        keystroke=q        quit
//	ctrl+c   keystroke=ctrl+c   quit
//	enter    keystroke=enter
//	A        keystroke=shift+a
//	space    keystroke=space
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	uv "github.com/charmbracelet/ultraviolet"
)

var quitStyle = lipgloss.NewStyle().Foreground(tone.Coral).Bold(true)

func main() {
	keys := []uv.Key{
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: ???},
		{Code: uv.KeyEnter},
		{Code: 'a', Text: "A", Mod: uv.ModShift},
		{Code: uv.KeySpace, Text: " "},
	}

	for _, k := range keys {
		// This is what Bubble Tea would hand to your Update function.
		var msg tea.Msg = tea.KeyPressMsg(uv.KeyPressEvent(k))

		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			line := fmt.Sprintf("%-8s keystroke=%-8s", msg.String(), msg.Keystroke())
			if uv.Key(msg).MatchString("q", "ctrl-c") {
				line += " " + quitStyle.Render("quit")
			}
			fmt.Println(line)
		}
	}
}
