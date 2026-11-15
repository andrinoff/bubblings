// The tree component shows nested data, like folders and files, and lets
// the user walk through it and open and close branches.
//
// You build the data with nodes. tree.Root makes a node with a value, and
// Child adds children to it. A child can be a plain value (a leaf), or
// another node with children of its own (a branch):
//
//	root := tree.Root("pantry").Child(
//	    tree.Root("fruit").Child("apple", "kiwi"), // a branch
//	    "bread",                                   // a leaf
//	)
//
// Branches start out open. Call Close on one to start it closed:
//
//	tree.Root("fruit").Child("apple", "kiwi").Close()
//
// Then wrap the root in a model with a width and a height, and use it like
// every other component: pass it messages, show its View.
//
//	t := tree.New(root, 40, 9)
//
// It moves with ↑/↓, opens and closes branches with →/← or toggles them
// with enter, and shows its own help line.
//
// Our file browser lists the files of the "play" folder as if they were
// next to it, instead of inside it. Make "play" a closed branch with
// play.go and play_test.go as its children, just like "exercises".
// Bubblings presses down twice and then enter to open "play", so it should
// show:
//
//	  ▼ bubblings
//	  ├──▶ exercises
//	→ ├──▼ play
//	  │  ├──play.go
//	  │  └──play_test.go
//	  ├──go.mod
//	  └──main.go
//
//	↓/j down • ↑/k up • ⏎ toggle • ? more
package main

import (
	"charm.land/bubbles/v2/tree"
	tea "charm.land/bubbletea/v2"
	"github.com/andrinoff/bubblings/play"
)

type model struct {
	tree tree.Model
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.tree, cmd = m.tree.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	return tea.NewView(m.tree.View())
}

func main() {
	root := tree.Root("bubblings").Child(
		tree.Root("exercises").Child("053_key_bindings", "054_help", "055_spinner").Close(),
		"play", // ??? a closed branch, with the two files below inside it
		"play.go",
		"play_test.go",
		"go.mod",
		"main.go",
	)
	play.Run(model{tree: tree.New(root, 40, 9)})
}
