// Sometimes a value could be one of many types. Go stores those in an
// interface, and "any" is the interface that every type satisfies.
//
// To find out what is really inside, use a type switch:
//
//     switch v := value.(type) {
//     case int:
//         // here v is an int
//     case string:
//         // here v is a string
//     }
//
// Notice the "v :=" part. It creates a new variable that has the concrete
// type in each case. Without it, value is still just an "any" and you can't
// get at its fields.
//
// Bubble Tea sends your program messages (key presses, window resizes,
// timer ticks...) as values of type tea.Msg, which is just "any". Every
// Update function you write will start with a type switch like this one.
//
// Fix describe so the program prints:
//
//     you pressed q
//     the window is now 80x24
//     tick tock
package main

import "fmt"

type keyPress struct {
	key string
}

type resize struct {
	width, height int
}

type tick struct{}

func describe(msg any) string {
	switch msg.(type) {
	case keyPress:
		return "you pressed " + msg.key
	case resize:
		return fmt.Sprintf("the window is now %dx%d", msg.width, msg.height)
	case tick:
		return "tick tock"
	}
	return "I don't know this message"
}

func main() {
	fmt.Println(describe(keyPress{key: "q"}))
	fmt.Println(describe(resize{width: 80, height: 24}))
	fmt.Println(describe(tick{}))
}
