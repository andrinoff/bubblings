// Oh no! This program is supposed to say hello, but it won't even compile.
//
// Welcome to bubblings! Every exercise here is a small, broken Go program.
// Your job is to read the comments, find what's wrong, and fix it. Run
//
//     go run .
//
// from the top of the repository and bubblings will check your work, show
// you what your program printed, and move on to the next exercise.
//
// Along the way you'll learn to build terminal user interfaces with the
// Charm libraries:
//
//     Lip Gloss    - styles, colors, borders and layout
//     Bubble Tea   - the framework that runs interactive programs
//     Bubbles      - ready made components: text inputs, lists, spinners...
//     Ultraviolet  - the low level cell and screen library underneath
//
// But first, the basics. Every Go program starts running in a function
// called "main", inside a package called "main". Look closely below...
// something about that function is not quite right.
//
// (Hint: if you're stuck, read the compiler error. It's usually trying very
// hard to tell you what's wrong!)
package main

import "fmt"

func mian() {
	fmt.Println("Hello, bubblings!")
}
