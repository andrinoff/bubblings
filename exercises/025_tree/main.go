// Trees show things that contain other things: folders and files, teams and
// people, a menu and its submenus. charm.land/lipgloss/v2/tree draws them,
// connecting lines and all.
//
// A tree has a root, and children:
//
//	t := tree.Root("menu").
//	    Child("tea", "coffee")
//
//	menu
//	├── tea
//	└── coffee
//
// Children can be plain strings, which become leaves, or other trees, which
// become branches. To make a branch, build a whole tree with its own root
// and pass THAT as a child:
//
//	tree.Root("menu").Child(
//	    tree.Root("tea").Child("green", "black"),
//	    "coffee",
//	)
//
//	menu
//	├── tea
//	│   ├── green
//	│   └── black
//	└── coffee
//
// If you pass all the strings to a single Child call, they're all siblings
// at the same level. The tree can't guess that "001_hello" belongs inside
// "exercises"; you have to nest it.
//
// Like lists, trees have Enumerator, EnumeratorStyle, ItemStyle and
// RootStyle. tree.RoundedEnumerator gives the last branch a soft corner.
//
// The exercises below should be INSIDE the exercises folder. Fix the tree
// so it prints:
//
//	bubblings
//	├── exercises
//	│   ├── 001_hello
//	│   ├── 002_imports
//	│   ╰── 003_values
//	├── go.mod
//	╰── main.go
package main

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/tree"
)

func main() {
	folder := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5FD2")).Bold(true)
	branch := lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).PaddingRight(1)

	t := tree.Root("bubblings").
		Child(
			"exercises", "001_hello", "002_imports", "003_values",
			"go.mod",
			"main.go",
		).
		Enumerator(tree.RoundedEnumerator).
		EnumeratorStyle(branch).
		IndenterStyle(branch).
		RootStyle(folder)

	lipgloss.Println(t)
}
