// In Go, when you assign a struct or pass it to a function, it gets COPIED.
//
//     a := counter{count: 1}
//     b := a          // b is a brand new copy
//     b.count = 99    // a.count is still 1!
//
// The same happens with methods that have a "value receiver" like
// (c counter) below: the method gets its own copy of c. Changing that copy
// does nothing to the original, so the method has to hand the changed copy
// back to you:
//
//     c = c.increment()
//
// This is not just trivia. Bubble Tea works exactly like this: your model is
// a value, and its Update method returns the new, updated model. Forget to
// keep what it returns and your changes simply vanish.
//
// This program should count to 3. Make it so!
package main

import "fmt"

type counter struct {
	count int
}

func (c counter) increment() counter {
	c.count++
	return c
}

func main() {
	c := counter{}

	c.increment()
	c.increment()
	c = c.increment()

	fmt.Println("count:", c.count)
}
