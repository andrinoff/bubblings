package main

var lipglossExercises = []Exercise{
	{
		Name:   "007_first_style",
		Output: "Hello, Lip Gloss!",
		Hint:   "Render styles the text you pass to it, and right now it's given nothing. Pass the greeting to Render.",
	},
	{
		Name:   "008_text_attributes",
		Output: "bold italic underline strikethrough faint\nbold? true strikethrough? true",
		Hint:   "Every attribute setter takes a bool: true turns it on, false turns it off. Check what Bold and Strikethrough are given.",
	},
	{
		Name:   "009_colors",
		Output: "strawberry\ngrape\nmint",
		Hint:   "Foreground wants a color.Color, not a string. Look at how mint turns its hex string into a color.",
	},
	{
		Name:   "010_ansi_colors",
		Output: "palette:  red   magenta   201   33",
		Hint:   "There's no lipgloss.Pink: the 16 named colors are Black, Red, Green, Yellow, Blue, Magenta, Cyan and White (plus Bright versions). And lipgloss.Color always takes a string, even for numbers.",
	},
	{
		Name: "011_padding",
		Output: `
before


........BOBA........


after`,
		Hint: "With two numbers, Padding is (top and bottom, left and right), in that order.",
	},
	{
		Name:   "012_margin",
		Output: "...**taro**...\n...**mango**...",
		Hint:   "The second Padding call overwrites the first. Space outside the colored block is set with Margin, which takes the same arguments.",
	},
	{
		Name: "013_width_align",
		Output: `
────────────────────────
    Classic Milk Tea

      Brown Sugar

   Matcha Strawberry`,
		Hint: "Align can only move text around inside extra room. Give the button a Width of 24 so there's room to center in.",
	},
	{
		Name: "014_borders",
		Output: `
╭────────────╮
│  rounded   │
╰────────────╯
╔════════════╗
║   double   ║
╚════════════╝
┏━━━━━━━━━━━━┓
┃   thick    ┃
┗━━━━━━━━━━━━┛`,
		Hint: "lipgloss.RoundedBorder is a function. Border wants the Border it returns, so call it with (). The double one is already right.",
	},
	{
		Name: "015_border_sides",
		Output: `
Proverb of the day
══════════════════
┃ Don't communicate by sharing memory,
┃ share memory by communicating.`,
		Hint: "With four bools, the sides go clockwise from the top: top, right, bottom, left. The heading wants only the bottom, the quote only the left.",
	},
	{
		Name: "016_styles_are_values",
		Output: `
╭──────────────────────────╮
│ 3 new bubbles arrived    │
╰──────────────────────────╯
╔══════════════════════════╗
║ 1 bubble popped!         ║
╚══════════════════════════╝
╭──────────────────────────╮
│that's all for today      │
╰──────────────────────────╯`,
		Hint: "Setters return a new style, so keep the result: alert = alert.Border(...). Then make footer pick up card's rules with Inherit(card).",
	},
	{
		Name:   "017_inline_maxwidth",
		Output: "gopher: has anyone seen\nferris: hi!\ncharm: this message is t\n--- inbox ---\n3 new messages\nfrom gopher\nfrom ferris",
		Hint:   "Width wraps long text onto more lines. Use Inline(true) to squash it onto one line, and MaxWidth(24) to cut it off instead of wrapping.",
	},
	{
		Name: "018_word_wrap",
		Output: `
╭────────────────────────────╮
│                            │
│  Bubble tea was invented   │
│  in Taiwan in the 1980s.   │
│  The bubbles are tapioca   │
│  pearls, and they are      │
│  delightful.               │
│                            │
╰────────────────────────────╯`,
		Hint: "In Lip Gloss v2, Width already includes the padding and the border. A card that's 30 cells wide is just Width(30).",
	},
	{
		Name: "019_measuring",
		Output: `
バブルティー bubble tea
~~~~~~~~~~~~~~~~~~~~~~~
┌───────────┐
│ 3 flavors │
│ 2 sizes   │
└───────────┘
the card is 13x4`,
		Hint: "len counts bytes, including the invisible color codes. Measure the title with lipgloss.Width, and the card with lipgloss.Size.",
	},
	{
		Name: "020_join_horizontal",
		Output: `
         ██
      ██ ██
   ██ ██ ██
██ ██ ██ ██
██ ██ ██ ██
Mo Tu We Th`,
		Hint: "The first argument of JoinHorizontal decides which edges line up. Bars should line up at the bottom.",
	},
	{
		Name: "021_join_vertical",
		Output: `
╭──────────────────╮
│ BUBBLE TEA HOUSE │
╰──────────────────╯
  1x taro, 2x mango
     total: $13
    ~ thank you ~`,
		Hint: "Adding multi-line strings with + glues each block onto the last line of the previous one. Stack them with lipgloss.JoinVertical(lipgloss.Center, ...) instead.",
	},
	{
		Name: "022_place",
		Output: `
· · · · · · · · · · · · · · · · · · · ·
· · · · · · · · · · · · · · · · · · · ·
· · · · · · · · · · · · · · · · · · · ·
· · · · · · · ·╭───────╮· · · · · · · ·
· · · · · · · ·│ moon! │· · · · · · · ·
· · · · · · · ·╰───────╯· · · · · · · ·
· · · · · · · · · · · · · · · · · · · ·
· · · · · · · · · · · · · · · · · · · ·
· · · · · · · · · · · · · · · · · · · ·
                     made with Lip Gloss`,
		Hint: "Place's third and fourth arguments are the horizontal and vertical positions. To be in the middle both ways, use lipgloss.Center for both.",
	},
	{
		Name: "023_table",
		Output: `
╭─────────────┬───────────┬───────╮
│   Flavor    │ Sweetness │ Price │
├─────────────┼───────────┼───────┤
│ Taro        │ 50%       │ $5.50 │
│ Brown Sugar │ 100%      │ $6.00 │
│ Matcha      │ 30%       │ $5.75 │
╰─────────────┴───────────┴───────╯`,
		Hint: "Row 0 is the first row of data, not the header. The header's row number is the constant table.HeaderRow.",
	},
	{
		Name: "024_list",
		Output: `
  I. Milk teas
     → classic
     → taro
 II. Fruit teas
     → passion fruit
     → lychee
III. Toppings`,
		Hint: "An enumerator must be a func(items list.Items, index int) string. Give arrow that signature, even though it doesn't use its arguments.",
	},
	{
		Name: "025_tree",
		Output: `
bubblings
├── exercises
│   ├── 001_hello
│   ├── 002_imports
│   ╰── 003_values
├── go.mod
╰── main.go`,
		Hint: "Strings passed to the same Child call are all siblings. Make a branch with tree.Root(\"exercises\").Child(...) and pass that as a child instead.",
	},
	{
		Name: "026_layers",
		Output: `
· · · · · · · · · · · · · · · · · ·
· ╭──────────────╮· · · · · · · · ·
· │ chat         │· · · · · · · · ·
· │ hi!   ╭──────────────────╮· · ·
· │ how ar│ new message!     │· · ·
· ╰───────│ from: gopher     │· · ·
· · · · · ╰──────────────────╯· · ·
· · · · · · · · · · · · · · · · · ·
top layer at (12, 4): alert`,
		Hint: "Layers with a bigger Z are drawn on top. Give the alert a Z higher than the chat's.",
	},
}
