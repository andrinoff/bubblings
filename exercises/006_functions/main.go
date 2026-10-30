// In Go, functions are values. You can store them in variables, pass them
// around and call them later:
//
//     greet := func() string { return "hi" }
//     fmt.Println(greet())   // calls it: prints "hi"
//
// There's a big difference between a function and the RESULT of calling it:
//
//     greet      // the function itself, ready to be called later
//     greet()    // calls it right now, and gives you a string
//
// Bubble Tea uses this idea for "commands". A command is a function that
// returns a message, and Bubble Tea calls it for you, later, in the
// background:
//
//     type Cmd func() Msg
//
// Mixing up a function and its result is one of the most common Bubble Tea
// mistakes, so let's get it out of our system now. The program should print:
//
//     the weather is sunny
//     hello, gopher
package main

import "fmt"

type Msg any

type Cmd func() Msg

func fetchWeather() Msg {
	return "sunny"
}

// A function can also build and return a new function. The returned function
// "remembers" the name it was given. This is called a closure.
func greet(name string) Cmd {
	return func() Msg {
		return "hello, " + name
	}
}

func main() {
	// We want to hand the function over, not call it yet!
	var weather Cmd = fetchWeather()
	var hello Cmd = greet("gopher")

	// Now we call them.
	fmt.Println("the weather is", weather())
	fmt.Println(hello())
}
