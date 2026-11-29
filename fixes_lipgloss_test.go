package main

var _ = addFixes(map[string][]fix{
	"007_first_style":     {{"style.Render()", `style.Render("Hello, Lip Gloss!")`}},
	"008_text_attributes": {{".Bold()", ".Bold(true)"}, {".Strikethrough(false)", ".Strikethrough(true)"}},
	"009_colors": {
		{`Foreground("#FF5F87")`, `Foreground(lipgloss.Color("#FF5F87"))`},
		{`Foreground("#AF87FF")`, `Foreground(lipgloss.Color("#AF87FF"))`},
	},
	"010_ansi_colors": {{"lipgloss.Pink", "lipgloss.Magenta"}, {"lipgloss.Color(201)", `lipgloss.Color("201")`}},
	"011_padding":     {{"Padding(8, 2)", "Padding(2, 8)"}},
	"012_margin":      {{"Padding(0, 3)", "Margin(0, 3)"}},
	"013_width_align": {{"Align(lipgloss.Center) // ??? center inside what?", "Width(24).\n\t\tAlign(lipgloss.Center)"}},
	"014_borders": {
		{"Border(lipgloss.RoundedBorder)", "Border(lipgloss.RoundedBorder())"},
		{"Border(lipgloss.ThickBorder)", "Border(lipgloss.ThickBorder())"},
	},
	"015_border_sides": {
		{"DoubleBorder(), true, false, false, false)", "DoubleBorder(), false, false, true, false)"},
		{"ThickBorder(), false, true, false, false)", "ThickBorder(), false, false, false, true)"},
	},
	"016_styles_are_values": {
		{"\talert.Border(", "\talert = alert.Border("},
		{"NewStyle().Italic(true).Faint(true)", "NewStyle().Italic(true).Faint(true).Inherit(card)"},
	},
	"017_inline_maxwidth": {{"Width(24) // ???", "Inline(true).MaxWidth(24) //"}},
	"018_word_wrap":       {{"Width(24) // 24 for the text. Border and padding get added on top, right?", "Width(30)"}},
	"019_measuring": {
		{"len(title)", "lipgloss.Width(title)"},
		{"w := len(card)\n\th := strings.Count(card, \"\\n\")", "w, h := lipgloss.Size(card)"},
	},
	"020_join_horizontal": {{"JoinHorizontal(lipgloss.Top, bars...)", "JoinHorizontal(lipgloss.Bottom, bars...)"}},
	"021_join_vertical":   {{"header + order + footer", "lipgloss.JoinVertical(lipgloss.Center, header, order, footer)"}},
	"022_place":           {{"lipgloss.Left, lipgloss.Top, moon", "lipgloss.Center, lipgloss.Center, moon"}},
	"023_table":           {{"case row == 0:", "case row == table.HeaderRow:"}},
	"024_list":            {{"func arrow(index int) string", "func arrow(items list.Items, index int) string"}},
	"025_tree": {{
		`"exercises", "001_hello", "002_imports", "003_values",`,
		`tree.Root("exercises").Child("001_hello", "002_imports", "003_values"),`,
	}},
	"026_layers": {{`ID("alert").X(10).Y(3).Z(1)`, `ID("alert").X(10).Y(3).Z(3)`}},
})
