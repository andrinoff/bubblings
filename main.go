package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

const banner = `
 _           _     _     _ _
| |__  _   _| |__ | |__ | (_)_ __   __ _ ___
| '_ \| | | | '_ \| '_ \| | | '_ \ / _' / __|
| |_) | |_| | |_) | |_) | | | | | | (_| \__ \
|_.__/ \__,_|_.__/|_.__/|_|_|_| |_|\__, |___/
                                   |___/

    "Look out! Broken bubbles below!"
`

const progressFile = ".progress.txt"

var (
	red    = lipgloss.NewStyle().Foreground(lipgloss.Red).Bold(true)
	green  = lipgloss.NewStyle().Foreground(lipgloss.Green).Bold(true)
	yellow = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	pink   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5FD2")).Bold(true)
	faint  = lipgloss.NewStyle().Faint(true)
)

// Exercise describes one exercise and how to check it.
type Exercise struct {
	// Name is the directory under exercises/, like "001_hello".
	Name string
	// Output is what the fixed program must print. ANSI colors and
	// trailing spaces are ignored when comparing.
	Output string
	// Keys is the script the play package uses to drive Bubble Tea
	// programs. See play.Parse.
	Keys string
	// Hint is shown when the exercise fails.
	Hint string
}

func (e Exercise) Number() int {
	n, _ := strconv.Atoi(e.Name[:3])
	return n
}

func (e Exercise) Dir() string  { return filepath.Join("exercises", e.Name) }
func (e Exercise) File() string { return filepath.Join(e.Dir(), "main.go") }

// all returns every exercise, in order.
func all() []Exercise {
	exs := slices.Concat(
		basics,
		lipglossExercises,
		teaExercises,
		bubblesExercises,
		uvExercises,
		capstoneExercises,
	)
	slices.SortFunc(exs, func(a, b Exercise) int { return strings.Compare(a.Name, b.Name) })
	return exs
}

// Result is the outcome of checking an exercise.
type Result struct {
	// Stage is where it failed: "compile", "run" or "output". Empty when
	// the exercise passed.
	Stage string
	// Log is the compiler or runtime error output.
	Log string
	// Output is what the program printed, with colors.
	Output string
}

func (r Result) Passed() bool { return r.Stage == "" }

// Check compiles and runs an exercise. overlay, if not empty, is passed to
// go build -overlay so tests can swap in fixed sources.
func Check(ctx context.Context, e Exercise, overlay string) Result {
	tmp, err := os.MkdirTemp("", "bubblings-")
	if err != nil {
		return Result{Stage: "compile", Log: err.Error()}
	}
	defer os.RemoveAll(tmp)

	bin := filepath.Join(tmp, "exercise")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	args := []string{"build", "-o", bin}
	if overlay != "" {
		args = append(args, "-overlay", overlay)
	}
	args = append(args, "./"+filepath.ToSlash(e.Dir()))
	build := exec.CommandContext(ctx, "go", args...)
	if log, err := build.CombinedOutput(); err != nil {
		if len(log) == 0 {
			log = []byte(err.Error())
		}
		return Result{Stage: "compile", Log: string(log)}
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	run := exec.CommandContext(ctx, bin)
	run.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "NO_COLOR=")
	}), "BUBBLINGS_KEYS="+e.Keys, "CLICOLOR_FORCE=1", "COLORTERM=truecolor", "TERM=xterm-256color")
	var stdout, stderr bytes.Buffer
	run.Stdout, run.Stderr = &stdout, &stderr
	if err := run.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = errors.New("the program ran for too long and was stopped")
		}
		return Result{Stage: "run", Log: stderr.String() + err.Error(), Output: stdout.String()}
	}
	r := Result{Output: stdout.String(), Log: stderr.String()}
	if Normalize(r.Output) != Normalize(e.Output) {
		r.Stage = "output"
	}
	return r
}

// Normalize removes what we do not compare: colors, trailing spaces and
// surrounding blank lines.
func Normalize(s string) string {
	s = strings.ReplaceAll(ansi.Strip(s), "\r\n", "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

func main() {
	only := flag.Int("n", 0, "check only exercise `N`")
	start := flag.Int("s", 0, "start at exercise `N`")
	flag.Parse()

	out := colorprofile.NewWriter(os.Stdout, os.Environ())
	exs := all()

	want := max(*only, *start)
	if want == 0 {
		last := readProgress()
		i := slices.IndexFunc(exs, func(e Exercise) bool { return e.Number() > last })
		if i < 0 {
			fmt.Fprintln(out, done())
			return
		}
		want = exs[i].Number()
	}
	from := slices.IndexFunc(exs, func(e Exercise) bool { return e.Number() == want })
	if from < 0 {
		fmt.Fprintf(out, "%s there is no exercise %d\n", red.Render("Oops:"), want)
		os.Exit(1)
	}

	fmt.Fprintln(out, pink.Render(banner))
	for _, e := range exs[from:] {
		if !run(out, e) {
			return
		}
		if *only != 0 {
			return
		}
		writeProgress(e.Number())
	}
	fmt.Fprintln(out, done())
}

func run(out io.Writer, e Exercise) bool {
	fmt.Fprintf(out, "%s %s\n", faint.Render("Checking:"), e.Name)
	r := Check(context.Background(), e, "")
	if r.Passed() {
		fmt.Fprintf(out, "%s\n\n%s\n\n", green.Render("PASSED:"), strings.TrimRight(r.Output, "\n"))
		if src, err := os.ReadFile(e.File()); err == nil && bytes.Contains(src, []byte("play.Run(")) {
			fmt.Fprintf(out, "%s go run ./%s\n\n", yellow.Render("Try it yourself:"), filepath.ToSlash(e.Dir()))
		}
		return true
	}

	switch r.Stage {
	case "compile":
		fmt.Fprintf(out, "\n%s\n\n%s\n", red.Render("Compile error:"), strings.TrimSpace(r.Log))
	case "run":
		fmt.Fprintf(out, "\n%s\n\n%s\n", red.Render("The program crashed:"), strings.TrimSpace(r.Log))
	case "output":
		fmt.Fprintf(out, "\n%s\n%s\n%s\n%s\n%s\n",
			red.Render("========= expected this output: =========="),
			Normalize(e.Output),
			red.Render("========= but found: ====================="),
			Normalize(r.Output),
			red.Render("=========================================="))
		if log := strings.TrimSpace(r.Log); log != "" {
			fmt.Fprintf(out, "%s\n%s\n", faint.Render("It also printed this to stderr:"), log)
		}
	}
	if e.Hint != "" {
		fmt.Fprintf(out, "\n%s %s\n", yellow.Render("Bubblings hint:"), e.Hint)
	}
	fmt.Fprintf(out, "\nEdit %s and run this again.\n", filepath.ToSlash(e.File()))
	fmt.Fprintf(out, "To check only this exercise, use this command:\n    go run . -n %d\n", e.Number())
	return false
}

func done() string {
	return green.Render(`
            You've completed every exercise in bubblings!
                  Now go blow some bubbles of your own.
`)
}

func readProgress() int {
	b, err := os.ReadFile(progressFile)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

func writeProgress(n int) {
	_ = os.WriteFile(progressFile, []byte(strconv.Itoa(n)+"\n"), 0o644)
}
