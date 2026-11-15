package main

var bubblesExercises = []Exercise{
	{
		Name: "053_key_bindings",
		Output: `
🫧 bubbles: 2

↑/k more • ↓/j less • q quit
`,
		Keys: "up k up down q",
		Hint: "The More binding has no keys. Give it key.WithKeys(\"up\", \"k\").",
	},
	{
		Name: "054_help",
		Output: `
  vanilla
> matcha
  taro

↑/k up      ? toggle help
↓/j down    q quit
`,
		Keys: "down ?",
		Hint: "Add func (k keyMap) FullHelp() [][]key.Binding returning two columns: {k.Up, k.Down} and {k.Help, k.Quit}.",
	},
	{
		Name:   "055_spinner",
		Output: "🌕 The moon is full. Time to howl!",
		Hint:   "Init should return m.spinner.Tick, and the TickMsg case must return the command that m.spinner.Update gives back.",
	},
	{
		Name:   "056_textinput",
		Output: "Hello, Gopher! 👋",
		Keys:   "type:Gopher enter",
		Hint:   "Call input.Focus() in main, and at the end of Update pass msg to the input: m.input, cmd = m.input.Update(msg).",
	},
	{
		Name: "057_textinput_options",
		Output: `
🔒 Secret club

Password: ••••••••
8/8

enter: knock knock • esc: quit
`,
		Keys: "type:bubbletea123",
		Hint: "Set input.CharLimit = 8 and input.EchoMode = textinput.EchoPassword in main.",
	},
	{
		Name: "058_textinput_validate",
		Output: `
How old is your gopher?

> 4o
✗ "4o" is not a number

enter: submit • esc: quit
`,
		Keys: "type:4o",
		Hint: "checkAge should return fmt.Errorf(\"%q is not a number\", s) when Atoi fails, and main must set input.Validate = checkAge.",
	},
	{
		Name: "059_form_focus",
		Output: `
✓ Signed up!

Name:  Ada
Email: ada@example.com
`,
		Keys: "type:Ada tab type:ada@example.com enter",
		Hint: "Before moving m.focus, call m.inputs[m.focus].Blur() so the field you leave stops listening.",
	},
	{
		Name: "060_textarea",
		Output: `
📝 Saved a note with 3 lines:

Roses
are
red
`,
		Keys: "type:Roses enter type:are enter type:red ctrl+s",
		Hint: "The app saves on enter, so the textarea never gets to insert a new line. Save on ctrl+s instead.",
	},
	{
		Name: "061_viewport",
		Output: `
♪ Bubble Song
╭──────────────────────────────────────────╮
│ floating up like in a dream              │
│ when the bubbles start to rise           │
│ and they're floating past your eyes      │
│ don't you try to catch them all          │
╰──────────────────────────────────────────╯
 38% • ↑/↓: scroll • q: quit
`,
		Keys: "down down j",
		Hint: "Create the viewport with viewport.WithWidth(40) and viewport.WithHeight(4), and end Update with m.vp, cmd = m.vp.Update(msg).",
	},
	{
		Name: "062_progress",
		Output: `
Chores
  ✓ make tea
  ✓ feed the gopher
    water the plants
    fix the bug
    take a nap

██████████░░░░░░░░░░░░░░░  40%
enter: done • q: quit
`,
		Keys: "enter enter",
		Hint: "m.done / len(chores) is integer division, so 2/5 is 0. Convert both to float64 before dividing.",
	},
	{
		Name: "063_progress_animated",
		Output: `
Installing bubbles…

✓ All 4 packages installed!
`,
		Keys: "space space space space x x x x x x x x x x x x",
		Hint: "Add a case progress.FrameMsg to Update that passes the message to m.bar.Update and returns the command it gives back.",
	},
	{
		Name: "064_paginator",
		Output: `
🧋 Menu

  lychee
  passion fruit

○○•
←/→: page • q: quit
`,
		Keys: "right right",
		Hint: "In newModel, call p.SetTotalPages(len(menu)) so the paginator knows there are 3 pages.",
	},
	{
		Name: "065_list",
		Output: `
   Teas

  4 items

  Earl Grey
  black, bergamot

│ Sencha
│ green, grassy

  Oolong
  half green, half black

  Rooibos
  red, sweet, no caffeine




  ↑/k up • ↓/j down • / filter • q quit • ? more
`,
		Keys: "down",
		Hint: "A list.Item needs a FilterValue() string method. Add one to drink that returns d.name.",
	},
	{
		Name: "066_list_select",
		Output: `
   Where to?

  5 items

  Lisbon
  tiles, trams and pastéis

  Tokyo
  neon, ramen, bullet trains

│ Reykjavík
│ hot springs and aurora

  Cape Town
  mountains meet the sea

  Montréal
  bagels and bilingual signs





✈ Pack your bags for Reykjavík!
`,
		Keys: "down down enter",
		Hint: "Call m.list.SetSize(msg.Width, msg.Height-2) on a WindowSizeMsg, and assert SelectedItem() to city, not *city.",
	},
	{
		Name:   "067_list_filter",
		Output: "🍊 You picked Kumquat!",
		Keys:   "/ type:quat enter down enter",
		Hint:   "Before handling q and enter, check m.list.FilterState(). If it's list.Filtering, break so the keys go to the list.",
	},
	{
		Name: "068_table",
		Output: `
┌──────────────────────────────┐
│ Planet     Moons  Day        │
│ Mercury    0      59 days    │
│ Venus      0      243 days   │
│ Earth      1      24 hours   │
│ Mars       2      25 hours   │
│ Jupiter    95     10 hours   │
└──────────────────────────────┘
🚀 Next stop: Mars!
`,
		Keys: "down down down enter",
		Hint: "A table ignores keys until it's focused. Add table.WithFocused(true) to the options in main.",
	},
	{
		Name:   "069_timer",
		Output: "🍵 Your tea is ready!",
		Keys:   "x x x x x x x",
		Hint:   "Init should return m.timer.Init(). Then add a case timer.TimeoutMsg to Update that sets m.done = true and returns tea.Quit.",
	},
	{
		Name: "070_stopwatch",
		Output: `
⏱  0s

running • space: start/stop • r: reset • q: quit
`,
		Keys: "space",
		Hint: "m.sw.Toggle() only builds a command. Return it from Update so Bubble Tea runs it: return m, m.sw.Toggle().",
	},
	{
		Name: "071_tree",
		Output: `
  ▼ bubblings
  ├──▶ exercises
→ ├──▼ play
  │  ├──play.go
  │  └──play_test.go
  ├──go.mod
  └──main.go

↓/j down • ↑/k up • ⏎ toggle • ? more
`,
		Keys: "down down enter",
		Hint: "Replace the three strings \"play\", \"play.go\" and \"play_test.go\" with one branch: tree.Root(\"play\").Child(\"play.go\", \"play_test.go\").Close().",
	},
	{
		Name: "072_catalog",
		Output: `
   Charm libraries

  “gloss” 1 item • 6 filtered

│ Lip Gloss
│ style definitions for nice terminal layouts














Lip Gloss: style definitions for nice terminal layouts

↑/k up • ↓/j down • / filter • enter open • q quit
`,
		Keys: "/ type:gloss enter enter",
		Hint: "Only key presses reach the list, so it never gets its list.FilterMatchesMsg. Move the m.list.Update call out of the KeyPressMsg case, to the end of Update.",
	},
}
