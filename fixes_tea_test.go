package main

var _ = addFixes(map[string][]fix{
	"027_model": {{
		"// ??? kettle needs one more method here.",
		"func (k kettle) View() tea.View {\n\treturn tea.NewView(fmt.Sprintf(\"kettle: %d°C\", k.temp))\n}",
	}},
	"028_first_program": {{"\treturn s\n", "\treturn tea.NewView(s)\n"}},
	"029_quit":          {{"tea.Quit()", "tea.Quit"}},
	"030_key_press":     {{"case tea.KeyReleaseMsg:", "case tea.KeyPressMsg:"}},
	"031_counter": {
		{"\t\t\tm.add(1)", "\t\t\tm = m.add(1)"},
		{"\t\t\tm.add(-1)", "\t\t\tm = m.add(-1)"},
	},
	"032_key_names": {
		{`"spacebar"`, `"space"`},
		{`"Up"`, `"up"`},
		{`"return"`, `"enter"`},
	},
	"033_menu": {{"m.cursor < len(m.items) {", "m.cursor < len(m.items)-1 {"}},
	"034_checklist": {{
		"\t\t\t// ??? this only ever checks.\n\t\t\tm.selected[m.cursor] = true\n",
		"\t\t\tif m.selected[m.cursor] {\n\t\t\t\tdelete(m.selected, m.cursor)\n\t\t\t} else {\n\t\t\t\tm.selected[m.cursor] = true\n\t\t\t}\n",
	}},
	"035_window_size": {{
		"\t\tm.width = msg.Height\n\t\tm.height = msg.Width\n",
		"\t\tm.width = msg.Width\n\t\tm.height = msg.Height\n",
	}},
	"036_view_fields": {{
		"\t// ??? Run in the alt screen, and call the window \"Teapot\".\n",
		"\tv.AltScreen = true\n\tv.WindowTitle = \"Teapot\"\n",
	}},
	"037_styled_view":     {{"\t\t\tstyle.\n", "\t\t\tstyle = style.\n"}},
	"038_commands":        {{"func crackCookie() string {", "func crackCookie() tea.Msg {"}},
	"039_custom_messages": {{"\tcase string:", "\tcase orderReadyMsg:"}},
	"040_errors":          {{"return err // ???", "return errMsg{err}"}},
	"041_init_command":    {{"return nil // ??? start loading the menu right away", "return loadMenu"}},
	"042_batch":           {{"\treturn checkKettle\n", "\treturn tea.Batch(checkKettle, checkCups, checkLeaves)\n"}},
	"043_sequence":        {{"tea.Sequence(boil, steep, tea.Quit, pour)", "tea.Sequence(boil, steep, pour, tea.Quit)"}},
	"044_tick":            {{"func teaReady() tea.Msg {", "func teaReady(time.Time) tea.Msg {"}},
	"045_tick_loop":       {{"// ??? keep the countdown going\n\t\treturn m, nil", "return m, tick()"}},
	"046_screens": {{
		"\tserved screen = iota\n\twelcome\n\tchoosing\n",
		"\twelcome screen = iota\n\tchoosing\n\tserved\n",
	}},
	"047_components": {{
		"\t// ??? the milk never hears a thing\n",
		"\tm.milk, milkCmd = m.milk.Update(msg)\n",
	}},
	"048_paste": {{
		"\t// ??? pasted text arrives here as a tea.PasteMsg\n",
		"\tcase tea.PasteMsg:\n\t\tm.note += msg.Content\n",
	}},
	"049_mouse": {
		{"v.MouseMode = ???", "v.MouseMode = tea.MouseModeCellMotion"},
		{
			"The title is line 1, then a blank line,\n// then the cups.\nconst cupRow = 3",
			"The title is row 0, then a blank row 1,\n// then the cups.\nconst cupRow = 2",
		},
	},
	"050_modifiers": {{"switch key.String() {", "switch key.Code {"}},
	"051_layout": {{
		"m.height - 2 // one line for the header, one for the footer",
		"m.height - lipgloss.Height(header) - lipgloss.Height(footer)",
	}},
	"052_shopping_list": {{
		"\t\t\t\tm.items = slices.Delete(m.items, m.cursor, m.cursor+1)\n",
		"\t\t\t\tm.items = slices.Delete(m.items, m.cursor, m.cursor+1)\n\t\t\t\tm.cursor = max(min(m.cursor, len(m.items)-1), 0)\n",
	}},
})
