package main

var _ = addFixes(map[string][]fix{
	"073_uv_buffer":        {{`buf.SetCell(1, 0, &uv.Cell{Content: "u"`, `buf.SetCell(0, 1, &uv.Cell{Content: "u"`}},
	"074_uv_wide_cells":    {{"x += 1", "x += c.Width"}},
	"075_uv_style":         {{"Attrs: uv.AttrBold & uv.AttrItalic", "Attrs: uv.AttrBold | uv.AttrItalic"}},
	"076_uv_styled_string": {{"ss.Bounds().Dx(), 1)", "ss.Bounds().Dx(), ss.Height())"}},
	"077_uv_geometry":      {{"uv.Rect(2, 1, 10, 3)", "uv.Rect(2, 1, 8, 2)"}},
	"078_uv_layout": {
		{"Assign(&header, &body, ???)", "Assign(&header, &body, &footer)"},
		{"layout.Vertical(layout.Len(5)", "layout.Horizontal(layout.Len(5)"},
	},
	"079_uv_borders": {
		{
			"\tuv.RoundedBorder().Style(uv.Style{Fg: lipgloss.Color(\"#FF5FD2\")}).Draw(scr, area)",
			"\tborder := uv.RoundedBorder().Style(uv.Style{Fg: lipgloss.Color(\"#FF5FD2\")})\n\tborder.Draw(scr, area)",
		},
		{"inner := area\n", "inner := area.Inset(1)\n"},
	},
	"080_uv_keys": {
		{"Mod: ???", "Mod: uv.ModCtrl"},
		{`"ctrl-c"`, `"ctrl+c"`},
	},
	"081_uv_context": {{"\t// ??? the pen is still at (0, 0). Move it to the start of row 2.\n", "\tctx.MoveTo(0, 2)\n"}},
	"082_uv_dashboard": {
		{`ctx.DrawString("bubblings dashboard", 0, 0)`, `ctx.DrawString("bubblings dashboard", title.Min.X, title.Min.Y)`},
		{"Draw(scr, ???)", "Draw(scr, right)"},
	},
})
