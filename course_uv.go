package main

var uvExercises = []Exercise{
	{
		Name:   "073_uv_buffer",
		Output: "hello\nuv",
		Hint:   "SetCell takes x (the column) first, then y (the row). The \"u\" belongs in column 0 of row 1.",
	},
	{
		Name:   "074_uv_wide_cells",
		Output: "猫猫猫|\nabcdef|\n\"猫\" is 2 cells wide\n\"a\" is 1 cell wide",
		Hint:   "After drawing a cell, move x forward by that cell's Width, not by 1, so the next cell doesn't land on the second half of a wide one.",
	},
	{
		Name:   "075_uv_style",
		Output: " ultraviolet\nbold: true\nitalic: true",
		Hint:   "Attributes are bit flags: combine them with | (or), not & (and). uv.AttrBold & uv.AttrItalic is 0.",
	},
	{
		Name:   "076_uv_styled_string",
		Output: "  ╭──────────╮\n  │ uv rocks │\n  ╰──────────╯\nthe cell at (4,2) is \"u\"",
		Hint:   "The area is only one row tall, so everything below the top border is cut off. Make it as tall as the badge: ss.Height().",
	},
	{
		Name:   "077_uv_geometry",
		Output: "............\n..        ..\n..  hole  ..\n............\nthe hole is 8x2\n(5,2) is in the hole: true\n(10,2) is in the hole: false",
		Hint:   "uv.Rect takes x, y, WIDTH and HEIGHT. The hole should be uv.Rect(2, 1, 8, 2).",
	},
	{
		Name:   "078_uv_layout",
		Output: "HHHHHHHHHHHHHHHHHHHH\nsssss...............\nsssss...............\nsssss...............\nFFFFFFFFFFFFFFFFFFFF",
		Hint:   "Assign needs a pointer for the third rectangle too (&footer). And pieces that sit side by side come from layout.Horizontal, not layout.Vertical.",
	},
	{
		Name:   "079_uv_borders",
		Output: "╭──────────────╮\n│ inside a box │\n╰──────────────╯",
		Hint:   "Store the styled border in a variable (border := ...) and call border.Draw on it. Then draw the text into area.Inset(1), the space inside the frame.",
	},
	{
		Name:   "080_uv_keys",
		Output: "q        keystroke=q        quit\nctrl+c   keystroke=ctrl+c   quit\nenter    keystroke=enter\nA        keystroke=shift+a\nspace    keystroke=space",
		Hint:   "The second key needs the uv.ModCtrl modifier. Key names join keys with a plus sign: \"ctrl+c\", not \"ctrl-c\".",
	},
	{
		Name:   "081_uv_context",
		Output: "  ULTRAVIOLET\n\ncells: 155\nthis line is too long and wraps\n around",
		Hint:   "fmt.Fprintln writes wherever the pen is, and it starts at (0, 0). Call ctx.MoveTo(0, 2) before writing the stats.",
	},
	{
		Name:   "082_uv_dashboard",
		Output: "╭──────────────────────────────╮\n│ bubblings dashboard          │\n│                              │\n│ cpu  42%  ███████░░░░░░░░░░░ │\n│ mem  73%  █████████████░░░░░ │\n│ disk 12%  ██░░░░░░░░░░░░░░░░ │\n╰──────────────────────────────╯",
		Hint:   "The bar chart belongs in the right rectangle. And (0, 0) is the corner of the whole screen: draw the title at title.Min.X, title.Min.Y instead.",
	},
}
