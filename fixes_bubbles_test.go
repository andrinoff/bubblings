package main

var _ = addFixes(map[string][]fix{
	"053_key_bindings": {{`key.WithKeys(), // ??? which keys should mean "more"?`, `key.WithKeys("up", "k"),`}},
	"054_help":         {{"// ??? keyMap needs a FullHelp method too.", "func (k keyMap) FullHelp() [][]key.Binding {\n\treturn [][]key.Binding{{k.Up, k.Down}, {k.Help, k.Quit}}\n}"}},
	"055_spinner": {
		{"return nil // ??? start the spinner", "return m.spinner.Tick"},
		{"m.spinner, _ = m.spinner.Update(msg)", "var cmd tea.Cmd\n\t\tm.spinner, cmd = m.spinner.Update(msg)"},
		{"return m, nil // ??? keep the loop going", "return m, cmd"},
	},
	"056_textinput": {
		{"// ??? the input needs focus to receive keys", "input.Focus()"},
		{"// ??? let the text input handle every other message\n\treturn m, nil", "var cmd tea.Cmd\n\tm.input, cmd = m.input.Update(msg)\n\treturn m, cmd"},
	},
	"057_textinput_options": {{"// ??? limit the input to 8 characters, and hide them", "input.CharLimit = 8\n\tinput.EchoMode = textinput.EchoPassword"}},
	"058_textinput_validate": {
		{"return nil // ??? that's not a number!", "return fmt.Errorf(\"%q is not a number\", s)"},
		{"// ??? give checkAge to the input", "input.Validate = checkAge"},
	},
	"059_form_focus": {{"// ??? leave the current field properly", "m.inputs[m.focus].Blur()"}},
	"060_textarea":   {{`case "enter":`, `case "ctrl+s":`}},
	"061_viewport": {
		{"viewport.New() // ??? 40 wide, 4 high", "viewport.New(viewport.WithWidth(40), viewport.WithHeight(4))"},
		{"// ??? let the viewport handle everything else\n\treturn m, nil", "var cmd tea.Cmd\n\tm.vp, cmd = m.vp.Update(msg)\n\treturn m, cmd"},
	},
	"062_progress":          {{"float64(m.done / len(chores))", "float64(m.done) / float64(len(chores))"}},
	"063_progress_animated": {{"\t\t// ??? the bar animates with progress.FrameMsg messages\n", "\tcase progress.FrameMsg:\n\t\tvar cmd tea.Cmd\n\t\tm.bar, cmd = m.bar.Update(msg)\n\t\treturn m, cmd\n"}},
	"064_paginator":         {{"// ??? tell the paginator how many items there are", "p.SetTotalPages(len(menu))"}},
	"065_list":              {{"// ??? drink needs one more method to be a list.Item", "func (d drink) FilterValue() string { return d.name }"}},
	"066_list_select": {
		{"// ??? make the list fill the window, minus 2 lines for the status bar", "m.list.SetSize(msg.Width, msg.Height-2)"},
		{"m.list.SelectedItem().(*city)", "m.list.SelectedItem().(city)"},
	},
	"067_list_filter": {{"// ??? these are only shortcuts when the user isn't typing a filter", "if m.list.FilterState() == list.Filtering {\n\t\t\tbreak\n\t\t}"}},
	"068_table":       {{"// ??? the table should react to keys right away", "table.WithFocused(true),"}},
	"069_timer": {
		{"return nil // ??? start the timer", "return m.timer.Init()"},
		{"\t\t// ??? notice when the time is up\n", "\tcase timer.TimeoutMsg:\n\t\tm.done = true\n\t\treturn m, tea.Quit\n"},
	},
	"070_stopwatch": {{"m.sw.Toggle()\n\t\t\treturn m, nil", "return m, m.sw.Toggle()"}},
	"071_tree":      {{"\"play\", // ??? a closed branch, with the two files below inside it\n\t\t\"play.go\",\n\t\t\"play_test.go\",", "tree.Root(\"play\").Child(\"play.go\", \"play_test.go\").Close(),"}},
	"072_catalog":   {{"\t\tvar cmd tea.Cmd\n\t\tm.list, cmd = m.list.Update(msg)\n\t\treturn m, cmd\n\t}\n\t// Everything else isn't for us.\n\treturn m, nil", "\t}\n\tvar cmd tea.Cmd\n\tm.list, cmd = m.list.Update(msg)\n\treturn m, cmd"}},
})
