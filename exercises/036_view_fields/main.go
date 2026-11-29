// So far our Views have only held text. But tea.View is a struct, and the
// text (Content) is just one of its fields. The others describe how the
// terminal should behave while your program runs. A few useful ones:
//
//	AltScreen    true = take over the whole window, like vim or htop do.
//	             When the program quits, your old terminal comes back
//	             untouched.
//	WindowTitle  the title shown in the terminal's tab or title bar.
//	MouseMode    whether to receive mouse events (we'll use it in 049).
//
// You set them on the view before returning it:
//
//	func (m model) View() tea.View {
//	    v := tea.NewView("hello")
//	    v.AltScreen = true
//	    return v
//	}
//
// This is "declarative": every time View runs, it describes how things
// should be right now, and Bubble Tea works out what to change. Want to
// leave the alt screen? Just return a view with AltScreen = false.
//
// This program isn't interactive. main calls View once and prints the
// fields, so we can see what Bubble Tea would see. Make the view run full
// window and set the title to "Teapot":
//
//	content:      I'm a little teapot, short and stout.
//	alt screen:   true
//	window title: Teapot
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

type model struct{}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m model) View() tea.View {
	v := tea.NewView("I'm a little teapot, short and stout.")
	// ??? Run in the alt screen, and call the window "Teapot".
	return v
}

func main() {
	v := model{}.View()
	fmt.Println("content:     ", v.Content)
	fmt.Println("alt screen:  ", v.AltScreen)
	fmt.Println("window title:", v.WindowTitle)
}
