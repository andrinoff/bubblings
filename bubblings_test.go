package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A fix turns a broken exercise into a working one by replacing Old, which
// must appear exactly once in the exercise, with New.
type fix struct{ Old, New string }

var fixes = map[string][]fix{}

func addFixes(m map[string][]fix) bool {
	for k, v := range m {
		if _, dup := fixes[k]; dup {
			panic("duplicate fixes for " + k)
		}
		fixes[k] = v
	}
	return true
}

// TestExercises makes sure every exercise is broken as shipped, and that
// fixing it produces exactly the expected output with the current versions
// of the libraries.
func TestExercises(t *testing.T) {
	for _, e := range all() {
		t.Run(e.Name, func(t *testing.T) {
			t.Parallel()
			fx, ok := fixes[e.Name]
			if !ok {
				t.Fatal("no fix for this exercise")
			}

			if r := Check(context.Background(), e, ""); r.Passed() {
				t.Error("exercise passes before it is fixed")
			}

			src, err := os.ReadFile(e.File())
			if err != nil {
				t.Fatal(err)
			}
			fixed := string(src)
			for _, f := range fx {
				if n := strings.Count(fixed, f.Old); n != 1 {
					t.Fatalf("fix %q appears %d times, want once", f.Old, n)
				}
				fixed = strings.Replace(fixed, f.Old, f.New, 1)
			}

			dir := t.TempDir()
			fixedPath := filepath.Join(dir, "main.go")
			if err := os.WriteFile(fixedPath, []byte(fixed), 0o644); err != nil {
				t.Fatal(err)
			}
			abs, err := filepath.Abs(e.File())
			if err != nil {
				t.Fatal(err)
			}
			overlay, err := json.Marshal(map[string]map[string]string{"Replace": {abs: fixedPath}})
			if err != nil {
				t.Fatal(err)
			}
			overlayPath := filepath.Join(dir, "overlay.json")
			if err := os.WriteFile(overlayPath, overlay, 0o644); err != nil {
				t.Fatal(err)
			}

			r := Check(context.Background(), e, overlayPath)
			switch r.Stage {
			case "":
			case "output":
				t.Fatalf("fixed exercise printed:\n%s\n\nwant:\n%s", Normalize(r.Output), Normalize(e.Output))
			default:
				t.Fatalf("fixed exercise failed to %s:\n%s", r.Stage, r.Log)
			}
		})
	}
}

// TestNumbering makes sure exercises are numbered 001, 002, ... without gaps
// and that every exercise directory is registered.
func TestNumbering(t *testing.T) {
	exs := all()
	names := map[string]bool{}
	for i, e := range exs {
		if want := fmt.Sprintf("%03d_", i+1); !strings.HasPrefix(e.Name, want) {
			t.Errorf("exercise %d is named %s, want prefix %s", i+1, e.Name, want)
		}
		if _, err := os.Stat(e.File()); err != nil {
			t.Error(err)
		}
		if strings.TrimSpace(e.Hint) == "" {
			t.Errorf("%s has no hint", e.Name)
		}
		names[e.Name] = true
	}
	dirs, err := os.ReadDir("exercises")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		if !names[d.Name()] {
			t.Errorf("exercises/%s is not registered", d.Name())
		}
	}
	for name := range fixes {
		if !names[name] {
			t.Errorf("fix for unknown exercise %s", name)
		}
	}
}
