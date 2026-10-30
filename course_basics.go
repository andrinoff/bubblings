package main

var basics = []Exercise{
	{
		Name:   "001_hello",
		Output: "Hello, bubblings!",
		Hint:   "DON'T PANIC! The compiler can't find a function called 'main'. Look at how the function below is spelled.",
	},
	{
		Name:   "002_imports",
		Output: "BUBBLE TEA\n~~~~~~~~~~",
		Hint:   "There are two errors: one package is imported but never used, and another is used but never imported.",
	},
	{
		Name:   "003_values",
		Output: "count: 3",
		Hint:   "increment returns the new counter. Two of the calls throw that result away.",
	},
	{
		Name:   "004_interfaces",
		Output: "square has an area of 9.0",
		Hint:   "Write a method like Area, but called Name, that returns the string \"square\".",
	},
	{
		Name:   "005_type_switch",
		Output: "you pressed q\nthe window is now 80x24\ntick tock",
		Hint:   "Give the switch a variable: switch msg := msg.(type). Inside each case, msg then has that case's type.",
	},
	{
		Name:   "006_functions",
		Output: "the weather is sunny\nhello, gopher",
		Hint:   "fetchWeather() calls the function and gives you a Msg. To store the function itself, leave off the ().",
	},
}
