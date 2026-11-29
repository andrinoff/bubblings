// Package play runs a Bubble Tea model for bubblings.
//
// When you run an exercise yourself (go run ./exercises/...), play.Run starts
// a real, interactive Bubble Tea program, exactly like:
//
//	tea.NewProgram(model).Run()
//
// When bubblings checks your work, it sets the BUBBLINGS_KEYS environment
// variable instead. play.Run then "presses" those keys for you, without a
// terminal, and prints the final View so it can be compared with the
// expected output.
package play

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// The size reported to models in a WindowSizeMsg during a check.
const (
	Width  = 80
	Height = 24
)

const (
	roundTimeout = 500 * time.Millisecond
	maxRounds    = 5
)

// Run runs the model. See the package documentation for details.
func Run(m tea.Model) {
	script, checking := os.LookupEnv("BUBBLINGS_KEYS")
	if !checking {
		if _, err := tea.NewProgram(m).Run(); err != nil {
			fmt.Fprintln(os.Stderr, "Oh no:", err)
			os.Exit(1)
		}
		return
	}
	steps, err := Parse(script)
	if err != nil {
		fmt.Fprintln(os.Stderr, "bubblings:", err)
		os.Exit(1)
	}
	fmt.Println(Simulate(m, steps).View().Content)
}

// Simulate feeds the model a WindowSizeMsg and then each step, running the
// commands that come back after every step. It returns the final model.
//
// Commands run concurrently in rounds. A command that takes longer than
// roundTimeout is dropped, and at most maxRounds rounds run per step. This
// keeps endless timers (spinners, blinking cursors) from running forever.
func Simulate(m tea.Model, steps [][]tea.Msg) tea.Model {
	s := &sim{model: m}
	s.pending = append(s.pending, m.Init())
	if s.send(tea.WindowSizeMsg{Width: Width, Height: Height}) {
		return s.model
	}
	if s.settle() {
		return s.model
	}
	for _, step := range steps {
		for _, msg := range step {
			if s.send(msg) {
				return s.model
			}
		}
		if s.settle() {
			return s.model
		}
	}
	return s.model
}

type sim struct {
	model   tea.Model
	pending []tea.Cmd
}

// send delivers a message and reports whether the program quit.
func (s *sim) send(msg tea.Msg) bool {
	if msg == nil {
		return false
	}
	if _, ok := msg.(tea.QuitMsg); ok {
		return true
	}
	if cmds, ok := cmdList(msg); ok {
		s.pending = append(s.pending, cmds...)
		return false
	}
	var cmd tea.Cmd
	s.model, cmd = s.model.Update(msg)
	s.pending = append(s.pending, cmd)
	return false
}

func (s *sim) settle() bool {
	for range maxRounds {
		cmds := s.pending
		s.pending = nil
		var results []chan tea.Msg
		for _, cmd := range cmds {
			if cmd == nil {
				continue
			}
			ch := make(chan tea.Msg, 1)
			go func() { ch <- cmd() }()
			results = append(results, ch)
		}
		if len(results) == 0 {
			return false
		}
		deadline := time.After(roundTimeout)
		expired := false
		msgs := make([]tea.Msg, len(results))
		for i, ch := range results {
			if !expired {
				select {
				case msgs[i] = <-ch:
					continue
				case <-deadline:
					expired = true
				}
			}
			select {
			case msgs[i] = <-ch:
			default:
			}
		}
		for _, msg := range msgs {
			if s.send(msg) {
				return true
			}
		}
	}
	return false
}

// cmdList unpacks tea.Batch and tea.Sequence messages.
func cmdList(msg tea.Msg) ([]tea.Cmd, bool) {
	v := reflect.ValueOf(msg)
	if v.Kind() != reflect.Slice || v.Type().Elem() != reflect.TypeFor[tea.Cmd]() {
		return nil, false
	}
	cmds := make([]tea.Cmd, v.Len())
	for i := range cmds {
		cmds[i] = v.Index(i).Interface().(tea.Cmd)
	}
	return cmds, true
}

var namedKeys = map[string]rune{
	"up":        tea.KeyUp,
	"down":      tea.KeyDown,
	"left":      tea.KeyLeft,
	"right":     tea.KeyRight,
	"enter":     tea.KeyEnter,
	"esc":       tea.KeyEscape,
	"tab":       tea.KeyTab,
	"backspace": tea.KeyBackspace,
	"delete":    tea.KeyDelete,
	"home":      tea.KeyHome,
	"end":       tea.KeyEnd,
	"pgup":      tea.KeyPgUp,
	"pgdown":    tea.KeyPgDown,
	"space":     tea.KeySpace,
}

// Parse turns a script into steps. Words are separated by spaces:
//
//	q, up, enter, space, ctrl+c, shift+tab   a single key press
//	type:hello                               type each letter of "hello"
//	paste:hello                              paste "hello"
//	click:3,1                                left mouse click at x=3, y=1
//	size:40x10                               resize the window to 40x10
func Parse(script string) ([][]tea.Msg, error) {
	var steps [][]tea.Msg
	for word := range strings.FieldsSeq(script) {
		kind, arg, _ := strings.Cut(word, ":")
		switch kind {
		case "type":
			var step []tea.Msg
			for _, r := range arg {
				step = append(step, tea.KeyPressMsg{Code: r, Text: string(r)})
			}
			steps = append(steps, step)
		case "paste":
			steps = append(steps, []tea.Msg{tea.PasteMsg{Content: arg}})
		case "click":
			x, y, err := pair(arg, ",")
			if err != nil {
				return nil, fmt.Errorf("bad click %q: %w", word, err)
			}
			steps = append(steps, []tea.Msg{tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}})
		case "size":
			w, h, err := pair(arg, "x")
			if err != nil {
				return nil, fmt.Errorf("bad size %q: %w", word, err)
			}
			steps = append(steps, []tea.Msg{tea.WindowSizeMsg{Width: w, Height: h}})
		default:
			k, err := parseKey(word)
			if err != nil {
				return nil, err
			}
			steps = append(steps, []tea.Msg{k})
		}
	}
	return steps, nil
}

func pair(s, sep string) (int, int, error) {
	a, b, ok := strings.Cut(s, sep)
	if !ok {
		return 0, 0, fmt.Errorf("missing %q", sep)
	}
	x, err := strconv.Atoi(a)
	if err != nil {
		return 0, 0, err
	}
	y, err := strconv.Atoi(b)
	return x, y, err
}

func parseKey(word string) (tea.KeyPressMsg, error) {
	var k tea.KeyPressMsg
	parts := strings.Split(word, "+")
	name := parts[len(parts)-1]
	for _, mod := range parts[:len(parts)-1] {
		switch mod {
		case "ctrl":
			k.Mod |= tea.ModCtrl
		case "alt":
			k.Mod |= tea.ModAlt
		case "shift":
			k.Mod |= tea.ModShift
		default:
			return k, fmt.Errorf("unknown modifier %q in %q", mod, word)
		}
	}
	if code, ok := namedKeys[name]; ok {
		k.Code = code
		if code == tea.KeySpace && k.Mod == 0 {
			k.Text = " "
		}
		return k, nil
	}
	r := []rune(name)
	if len(r) != 1 {
		return k, fmt.Errorf("unknown key %q", word)
	}
	k.Code = r[0]
	if k.Mod == 0 {
		k.Text = name
	}
	return k, nil
}
