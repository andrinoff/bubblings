// Welcome to Bubble Tea! Every Bubble Tea program is built around a "model":
// a value that holds the program's state, plus three methods. Bubble Tea
// spells them out as an interface:
//
//	type Model interface {
//	    Init() tea.Cmd
//	    Update(tea.Msg) (tea.Model, tea.Cmd)
//	    View() tea.View
//	}
//
// Here's what each one is for:
//
//	Init    called once, when the program starts. It can return a command
//	        to run (more on commands soon). Returning nil means "nothing".
//	Update  called with every message: a key press, a window resize, a
//	        timer going off... It returns the NEW model (remember 003!).
//	View    turns the model into what you see on the screen. Bubble Tea
//	        calls it again after every Update.
//
// That's the whole loop: Init, then Update, View, Update, View... forever,
// until the program quits.
//
// Remember 004? A type only satisfies an interface if it has ALL of the
// interface's methods. kettle below has Init and Update, but the compiler
// won't let us use it as a tea.Model yet.
//
// In main we play the part of Bubble Tea and run the loop by hand. Give
// kettle a View method that returns:
//
//	tea.NewView(fmt.Sprintf("kettle: %d°C", k.temp))
//
// The program should then print:
//
//	kettle: 20°C
//	kettle: 50°C
//	kettle: 80°C
//	kettle: 100°C
package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

type kettle struct {
	temp int
}

func (k kettle) Init() tea.Cmd {
	return nil
}

func (k kettle) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg == "heat" {
		k.temp = min(k.temp+30, 100)
	}
	return k, nil
}

// ??? kettle needs one more method here.

func main() {
	var m tea.Model = kettle{temp: 20}
	m.Init()
	fmt.Println(m.View().Content)

	for range 3 {
		m, _ = m.Update("heat")
		fmt.Println(m.View().Content)
	}
}
