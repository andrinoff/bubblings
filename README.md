# bubblings

Welcome to bubblings! This project contains small broken programs. By fixing
them, you'll learn how to build terminal user interfaces in Go with the
[Charm](https://charm.land) libraries:

It's inspired by [Ziglings](https://codeberg.org/ziglings/exercises) and
[Rustlings](https://github.com/rust-lang/rustlings): read the comments, read the
error, fix the program, repeat.

## Getting started

You need [Go](https://go.dev/dl/) (this uses the minimum required version of
Charm ecosystem). Then:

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

Your progress is saved in `.progress.txt`, so `go run .` doesn't compile what's
already compiled.

## Contributing

Every exercise has a matching fix in the `fixes_*_test.go` files. The tests make
sure each exercise is broken as shipped and that the fix produces the expected
output:

```sh
go test . ./play
```

(`go test ./...` won't work: it would try to build the broken exercises.)

CI runs them against the pinned library versions and, every week, against the
latest releases, so upstream changes are caught before they confuse learners.
