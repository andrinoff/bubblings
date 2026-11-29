// Go code lives in packages. To use code from another package, you have to
// import it at the top of your file:
//
//     import (
//         "fmt"
//         "strings"
//     )
//
// Go is strict about imports in BOTH directions:
//
//     1. Using a package you didn't import is an error ("undefined").
//     2. Importing a package you don't use is ALSO an error!
//
// That second rule keeps programs tidy, and it will bite you all the time
// while you work through bubblings. Now you'll know what it means.
//
// This program has both problems. Fix the imports so it prints:
//
//     BUBBLE TEA
//     ~~~~~~~~~~
package main

import (
	"fmt"
	"os"
)

func main() {
	name := "bubble tea"

	// strings.ToUpper returns an upper-cased copy of a string.
	fmt.Println(strings.ToUpper(name))

	// strings.Repeat glues a string to itself n times.
	fmt.Println(strings.Repeat("~", len(name)))
}
