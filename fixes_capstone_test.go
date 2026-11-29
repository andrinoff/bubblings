package main

var _ = addFixes(map[string][]fix{
	"083_todo_model": {
		{"\t// ??? a todo also needs to remember whether it is finished.\n", "\tdone bool\n"},
		{"return b.String()", "return tea.NewView(b.String())"},
	},
	"084_todo_cursor": {
		{"m.cursor < len(m.todos)", "m.cursor < len(m.todos)-1"},
		{"t := m.todos[m.cursor]\n\t\t\tt.done = !t.done", "m.todos[m.cursor].done = !m.todos[m.cursor].done"},
	},
	"085_todo_add": {
		{"m.mode = typing\n\t\t\treturn m, nil", "m.mode = typing\n\t\t\tcmd := m.input.Focus()\n\t\t\treturn m, cmd"},
		{"\tm.input.Update(msg)", "\tm.input, cmd = m.input.Update(msg)"},
	},
	"086_todo_edit": {
		{"min(m.cursor, len(m.todos))", "min(m.cursor, len(m.todos)-1)"},
		{"m.todos[m.cursor] = todo{text: text}", "m.todos[m.cursor].text = text"},
	},
	"087_todo_keys": {
		{"// ??? help.KeyMap needs one more method.", "func (k keyMap) FullHelp() [][]key.Binding {\n\treturn [][]key.Binding{{k.Up, k.Down, k.Toggle}, {k.Add, k.Edit, k.Delete}, {k.Help, k.Quit}}\n}"},
		{`key.WithKeys(" ", "enter")`, `key.WithKeys("space", "enter")`},
	},
	"088_todo_layout": {
		{"func (m model) resize(w, h int) {\n", "func (m *model) resize(w, h int) {\n"},
	},
	"089_todo_save": {
		{"tea.Batch(m.spinner.Tick, save(m.todos)())", "tea.Batch(m.spinner.Tick, save(m.todos))"},
		{"case savedMsg:\n", "case savedMsg:\n\t\tm.saving = false\n"},
	},
	"090_todo_finale": {
		{"case filterActive:\n\t\treturn t.done", "case filterActive:\n\t\treturn !t.done"},
		{"(m.filter + 1) % 2", "(m.filter + 1) % 3"},
	},
})
