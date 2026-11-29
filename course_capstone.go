package main

var capstoneExercises = []Exercise{
	{
		Name: "083_todo_model",
		Output: `
 bubble todo

  [x] buy oolong tea
  [ ] learn Bubble Tea
  [ ] blow some bubbles

1 of 3 done • q quit`,
		Keys: "",
		Hint: "Add a done bool field to the todo struct, and wrap View's string with tea.NewView(...) before returning it.",
	},
	{
		Name: "084_todo_cursor",
		Output: `
 bubble todo

  [x] buy oolong tea
  [x] learn Bubble Tea
> [x] blow some bubbles

3 of 3 done • ↑/↓ move • space toggle • q quit`,
		Keys: "down space down down space",
		Hint: "The last valid cursor is len(m.todos)-1, and toggling must change m.todos[m.cursor].done itself, not a copy of the todo.",
	},
	{
		Name: "085_todo_add",
		Output: `
 bubble todo

  [x] buy oolong tea
  [ ] learn Bubble Tea
> [ ] water the plants

1 of 3 done • a add • space toggle • q quit`,
		Keys: "a type:water space type:the space type:plants enter",
		Hint: "When \"a\" is pressed, return the command from m.input.Focus() instead of nil, and store what the textinput's Update gives back: m.input, cmd = m.input.Update(msg).",
	},
	{
		Name: "086_todo_edit",
		Output: `
 bubble todo

  [x] buy oolong tea
> [x] learn Bubble Tea v2

2 of 2 done • a add • e edit • d delete • space toggle • q quit`,
		Keys: "down down d space e space type:v2 enter",
		Hint: "After deleting, clamp the cursor to len(m.todos)-1. When saving an edit, set only m.todos[m.cursor].text so done is kept.",
	},
	{
		Name: "087_todo_keys",
		Output: `
 bubble todo

  [x] buy oolong tea
> [x] learn Bubble Tea
  [ ] blow some bubbles

2 of 3 done
↑/k   up        a add       ? toggle help
↓/j   down      e edit      q quit
space toggle    d delete`,
		Keys: "down space ?",
		Hint: "Give keyMap a FullHelp() [][]key.Binding method (look at the expected columns), and bind Toggle to \"space\" instead of \" \".",
	},
	{
		Name: "088_todo_layout",
		Output: `
 bubble todo    1 of 3 done
╭────────────────────────────────────────────────╮
│   [x] buy oolong tea                           │
│ > [ ] learn Bubble Tea                         │
│   [ ] blow some bubbles                        │
│                                                │
│                                                │
│                                                │
│                                                │
│                                                │
│                                                │
│                                                │
╰────────────────────────────────────────────────╯
a add • space toggle • ? toggle help • q quit`,
		Keys: "down size:50x14",
		Hint: "resize has a value receiver, so it only changes a copy of the model. Make it func (m *model) resize.",
	},
	{
		Name: "089_todo_save",
		Output: `
 bubble todo    2 of 3 done   ✓ saved 3 todos
╭──────────────────────────────────────────────────────────╮
│   [x] buy oolong tea                                     │
│ > [x] learn Bubble Tea                                   │
│   [ ] blow some bubbles                                  │
│                                                          │
│                                                          │
│                                                          │
│                                                          │
│                                                          │
╰──────────────────────────────────────────────────────────╯
a add • space toggle • s save • ? toggle help • q quit`,
		Keys: "size:60x12 down space s",
		Hint: "Pass save(m.todos) to tea.Batch without calling it (no trailing ()), and set m.saving = false when the savedMsg arrives.",
	},
	{
		Name: "090_todo_finale",
		Output: `
 bubble todo    3 of 3 done   ✓ saved 3 todos
╭──────────────────────────────────────────────────────────────────────────────╮
│ ○ All  ○ Active  ● Done                                                      │
│                                                                              │
│ > [x] buy oolong tea                                                         │
│   [x] learn Bubble Tea                                                       │
│   [x] finish bubblings                                                       │
│                                                                              │
│ ★ All done! You built a real app, and finished bubblings! ★                  │
│   Now go blow some bubbles of your own.                                      │
│                                                                              │
│                                                                              │
│                                                                              │
│                                                                              │
╰──────────────────────────────────────────────────────────────────────────────╯
a add • space toggle • tab filter • s save • ? toggle help • q quit`,
		Keys: "size:80x16 tab space space tab s",
		Hint: "The Active filter should keep todos that are NOT done, and there are 3 filters, so tab should cycle with % 3.",
	},
}
