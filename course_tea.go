package main

var teaExercises = []Exercise{
	{
		Name:   "027_model",
		Output: "kettle: 20°C\nkettle: 50°C\nkettle: 80°C\nkettle: 100°C",
		Hint:   "Add func (k kettle) View() tea.View that returns tea.NewView(fmt.Sprintf(\"kettle: %d°C\", k.temp)).",
	},
	{
		Name:   "028_first_program",
		Output: "Hello from Bubble Tea!\n\nq: quit",
		Hint:   "View must return a tea.View, not a string. Wrap the string: return tea.NewView(s).",
	},
	{
		Name:   "029_quit",
		Output: "You blew 3 bubbles. Bye!",
		Keys:   "a b c q",
		Hint:   "Update returns a command, which is a function. Hand over tea.Quit itself instead of calling it with ().",
	},
	{
		Name:   "030_key_press",
		Output: "You pressed: space\nKeys so far: 3\n\nq: quit",
		Keys:   "h i space",
		Hint:   "Terminals send a tea.KeyPressMsg when a key goes down. Nobody is sending tea.KeyReleaseMsg here.",
	},
	{
		Name:   "031_counter",
		Output: "Count: 2\n\n↑/↓: count • q: quit",
		Keys:   "up up up down",
		Hint:   "m.add returns the changed model, and the result is thrown away. Keep it: m = m.add(1).",
	},
	{
		Name:   "032_key_names",
		Output: "Kettle: on\nTemperature: 90°C\nPoured a cup at 90°C!\n\nspace: on/off • ↑/↓: temperature • enter: pour • q: quit",
		Keys:   "space up up enter",
		Hint:   "msg.String() calls those keys \"space\", \"up\" and \"enter\". Fix the three case labels that don't match.",
	},
	{
		Name:   "033_menu",
		Output: "Good choice: Black tea!",
		Keys:   "down down down down up enter",
		Hint:   "The last index of a slice is len(items)-1. Only move down while the cursor is below that.",
	},
	{
		Name:   "034_checklist",
		Output: "Pack for the picnic:\n\n  [x] Teapot\n> [ ] Cups\n  [x] Biscuits\n  [ ] Blanket\n\n2 of 4 packed\n\n↑/↓: move • space: pack/unpack • q: quit",
		Keys:   "space down space down space up space",
		Hint:   "Setting an entry to false leaves it in the map, and len still counts it. If m.selected[m.cursor] is already true, delete(m.selected, m.cursor). Otherwise set it to true.",
	},
	{
		Name:   "035_window_size",
		Output: "Your terminal is 60 columns wide and 20 rows tall.\n────────────────────────────────────────────────────────────\n\nresize me! • q: quit",
		Keys:   "size:60x20",
		Hint:   "Width is the number of columns and Height the number of rows. Check which goes where in the tea.WindowSizeMsg case.",
	},
	{
		Name:   "036_view_fields",
		Output: "content:      I'm a little teapot, short and stout.\nalt screen:   true\nwindow title: Teapot",
		Hint:   "Before returning v, set v.AltScreen = true and v.WindowTitle = \"Teapot\".",
	},
	{
		Name:   "037_styled_view",
		Output: "╭──────────────╮\n│ Today's teas │\n│              │\n│   Sencha     │\n│ │ Earl Grey  │\n│   Rooibos    │\n╰──────────────╯\n\n↑/↓: move • q: quit",
		Keys:   "down",
		Hint:   "Style methods return a new style instead of changing the old one. Assign the result: style = style.PaddingLeft(1)...",
	},
	{
		Name:   "038_commands",
		Output: "Your fortune: You will write many beautiful TUIs.\n\nf: crack a cookie • q: quit",
		Keys:   "f",
		Hint:   "A tea.Cmd is a func() tea.Msg. Change crackCookie's return type from string to tea.Msg.",
	},
	{
		Name:   "039_custom_messages",
		Output: "Order #7: matcha latte is ready!\n\no: order • q: quit",
		Keys:   "o",
		Hint:   "brewOrder returns an orderReadyMsg, not a string. Change the case in the type switch to match.",
	},
	{
		Name:   "040_errors",
		Output: "Oh no: the kettle is empty\n\nb: boil • q: quit",
		Keys:   "b",
		Hint:   "Update only catches errMsg. Wrap the error before returning it: return errMsg{err}.",
	},
	{
		Name:   "041_init_command",
		Output: "Today's menu:\n  • Sencha\n  • Genmaicha\n  • Hojicha\n\nq: quit",
		Hint:   "Init can return a command that Bubble Tea runs at startup. Return loadMenu instead of nil.",
	},
	{
		Name:   "042_batch",
		Output: "Getting ready for tea time:\n  ✓ kettle\n  ✓ cups\n  ✓ leaves\n\nAll set! • q: quit",
		Hint:   "Return tea.Batch(checkKettle, checkCups, checkLeaves) from Init so all three checks run.",
	},
	{
		Name:   "043_sequence",
		Output: "Making tea:\n  1. boil the water\n  2. steep the leaves\n  3. pour a cup\n\nEnjoy!",
		Keys:   "enter",
		Hint:   "Nothing in a sequence runs after tea.Quit. Move tea.Quit to the end, after pour.",
	},
	{
		Name:   "044_tick",
		Output: "Your tea is ready!\n\ns: steep • q: quit",
		Keys:   "s",
		Hint:   "tea.Tick wants a func(time.Time) tea.Msg. Give teaReady a time.Time parameter.",
	},
	{
		Name:   "045_tick_loop",
		Output: "Liftoff! The teapot is in orbit.",
		Hint:   "A tick only fires once. When a tickMsg arrives and there's more to count, return tick() to arm the next one.",
	},
	{
		Name:   "046_screens",
		Output: "Here's your Oolong. Enjoy!\n\nr: order again • q: quit",
		Keys:   "enter down enter",
		Hint:   "model{} starts on screen 0, which is the first constant in the iota block. Put welcome first.",
	},
	{
		Name:   "047_components",
		Output: "╭─────────╮╭─────────╮\n│ Sugar   ││ Milk    │\n│ 2       ││ 3       │\n╰─────────╯╰─────────╯\n\n↑/↓: change • tab: switch • q: quit",
		Keys:   "up up tab up up up",
		Hint:   "The parent must pass the message to the milk stepper too: m.milk, milkCmd = m.milk.Update(msg).",
	},
	{
		Name:   "048_paste",
		Output: "Your note:\nHi everyone!_\n\ntype or paste • backspace: delete • esc: quit",
		Keys:   "type:Hi space paste:everyone!",
		Hint:   "Add a case tea.PasteMsg to the type switch and append msg.Content to the note.",
	},
	{
		Name:   "049_mouse",
		Output: "Click a cup to fill it:\n\n[~] [ ] [~]\n\n2 of 3 cups filled • q: quit",
		Keys:   "click:1,2 click:5,2 click:5,2 click:9,2",
		Hint:   "Set v.MouseMode = tea.MouseModeCellMotion. Rows count from 0, so the title is row 0 and the cups are on row 2.",
	},
	{
		Name:   "050_modifiers",
		Output: "Volume 61\n████████████░░░░░░░░\n\n←/→: ±1 • shift+←/→: ±10 • q: quit",
		Keys:   "right right shift+right left",
		Hint:   "tea.KeyRight is a key code, not a string. Switch on key.Code, which is the same for right and shift+right.",
	},
	{
		Name:   "051_layout",
		Output: "Bubble Tea Dashboard\n────────────────────────────────────────\n╭──────────────────────────────────────╮\n│                                      │\n│      This box fills the window.      │\n│             It's 40x10.              │\n│                                      │\n│                                      │\n╰──────────────────────────────────────╯\nresize me! • q: quit",
		Keys:   "size:40x10",
		Hint:   "The header has a border, so it's 2 lines. Subtract lipgloss.Height(header) and lipgloss.Height(footer) instead of a guess.",
	},
	{
		Name:   "052_shopping_list",
		Output: "Off to the shop! Still to buy: Matcha, Honey",
		Keys:   "down down down space d space q",
		Hint:   "After deleting, clamp the cursor: m.cursor = max(min(m.cursor, len(m.items)-1), 0).",
	},
}
