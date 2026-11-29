package main

var _ = addFixes(map[string][]fix{
	"001_hello":       {{"func mian()", "func main()"}},
	"002_imports":     {{`"os"`, `"strings"`}},
	"003_values":      {{"\tc.increment()\n\tc.increment()\n", "\tc = c.increment()\n\tc = c.increment()\n"}},
	"004_interfaces":  {{"// ??? square needs one more method here.", "func (s square) Name() string { return \"square\" }"}},
	"005_type_switch": {{"switch msg.(type)", "switch msg := msg.(type)"}},
	"006_functions":   {{"Cmd = fetchWeather()", "Cmd = fetchWeather"}},
})
