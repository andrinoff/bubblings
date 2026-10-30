// An interface is a list of methods. Any type that has ALL of those methods
// satisfies the interface automatically. There is no "implements" keyword:
//
//     type Shape interface {
//         Area() float64
//         Name() string
//     }
//
// If a type has only some of the methods, it is not a Shape, and the
// compiler will tell you exactly which method is missing.
//
// Why do we care? Every Bubble Tea program is built around an interface
// called tea.Model, with three methods: Init, Update and View. You'll be
// implementing it very soon.
//
// Our square only knows its Area. Give it a Name method that returns
// "square" so it can be described. The program should print:
//
//     square has an area of 9.0
package main

import "fmt"

type Shape interface {
	Area() float64
	Name() string
}

type square struct {
	side float64
}

func (s square) Area() float64 {
	return s.side * s.side
}

// ??? square needs one more method here.

func describe(s Shape) {
	fmt.Printf("%s has an area of %.1f\n", s.Name(), s.Area())
}

func main() {
	describe(square{side: 3})
}
