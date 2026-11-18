# bubblings

Welcome to bubblings! This project contains small broken programs. By fixing
them, you'll learn how to build terminal user interfaces in Go with the
[Charm](https://charm.land) libraries:

- **Lip Gloss**: styles, colors, borders and layout
- **Bubble Tea**: the framework for interactive terminal programs
- **Bubbles**: ready-made components like text inputs, lists and spinners
- **Ultraviolet**: the low-level cell and screen library under Bubble Tea

It's inspired by [Ziglings](https://codeberg.org/ziglings/exercises) and
[Rustlings](https://github.com/rust-lang/rustlings): read the comments, read
the error, fix the program, repeat.

## Getting started

You need [Go](https://go.dev/dl/) (see `go.mod` for the version). Then:

```sh
git clone https://github.com/andrinoff/bubblings
cd bubblings
go run .
```

bubblings checks the exercises in order and stops at the first broken one:

```
Checking: 001_hello

Compile error:

runtime.main_main·f: function main is undeclared in the main package

Bubblings hint: DON'T PANIC! ...

Edit exercises/001_hello/main.go and run this again.
```

Open that file, read the comments, fix it, and run `go run .` again. When an
exercise passes you'll see what your program printed. Interactive programs can
also be played with directly:

```sh
go run ./exercises/028_first_program
```

Your progress is saved in `.progress.txt`, so `go run .` picks up where you
left off.

| Command          | What it does                     |
| ---------------- | -------------------------------- |
| `go run .`       | Continue where you left off      |
| `go run . -n 12` | Check only exercise 12           |
| `go run . -s 12` | Start (or restart) at exercise 12 |

Your editor's Go support will show errors in the exercises right away. That's
expected: they're broken on purpose!

## How checking works

Each exercise must print an exact output. Colors and trailing spaces are
ignored when comparing, but you'll still see them in color.

Bubble Tea exercises call `play.Run(model)`. When you run them yourself, that
is just `tea.NewProgram(model).Run()`. When bubblings checks them, it presses a
few scripted keys for you without a terminal and compares the final view.

## Contributing

Every exercise has a matching fix in the `fixes_*_test.go` files. The tests
make sure each exercise is broken as shipped and that the fix produces the
expected output:

```sh
go test . ./play
```

(`go test ./...` won't work: it would try to build the broken exercises.)

CI runs them against the pinned library versions and, every week, against the
latest releases, so upstream changes are caught before they confuse learners.
