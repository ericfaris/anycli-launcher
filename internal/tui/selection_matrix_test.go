package tui

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/muesli/termenv"

	"github.com/ericfaris/anycli-launcher/v4/internal/clis"
)

// TestSelectionMatrix walks every list size (0..9 projects, so 3..12
// entries) and every selectable position, and checks the full result of each
// way to choose it: a bare number, r/p/x prefixed numbers in both cases, and
// cursor + Enter. The expectation is computed from the spec (1-based
// position; prefixes only on projects), not from the implementation.
func TestSelectionMatrix(t *testing.T) {
	for np := 0; np <= 9; np++ {
		es := entries(np)
		total := len(es)
		m := model(np, "default", termenv.Ascii)
		for n := 1; n <= total; n++ {
			e := es[n-1]
			digits := strconv.Itoa(n)
			// A number that is a prefix of another valid one (1 with 10+
			// entries) waits for Enter; any other commits on the last digit.
			keys := func(prefix string) []string {
				ks := []string{}
				if prefix != "" {
					ks = append(ks, prefix)
				}
				for _, d := range digits {
					ks = append(ks, string(d))
				}
				if n*10 <= total {
					ks = append(ks, "enter")
				}
				return ks
			}

			t.Run(fmt.Sprintf("n=%d/entry=%d/bare", total, n), func(t *testing.T) {
				r, _ := send(t, m, keys("")...)
				if !r.done || r.Result().Action != ActSelect || r.Result().Entry != e || r.Result().Mode != clis.Fresh {
					t.Fatalf("keys %v: %+v", keys(""), r.Result())
				}
			})

			t.Run(fmt.Sprintf("n=%d/entry=%d/cursor", total, n), func(t *testing.T) {
				ks := make([]string, 0, n)
				for i := 1; i < n; i++ {
					ks = append(ks, "down")
				}
				// Vim keys too.
				ks = append(ks, "enter")
				r, _ := send(t, m, ks...)
				if !r.done || r.Result().Action != ActSelect || r.Result().Entry != e {
					t.Fatalf("%+v", r.Result())
				}
				vk := make([]string, 0, n)
				for i := 1; i < n; i++ {
					vk = append(vk, "j")
				}
				vk = append(vk, "enter")
				r, _ = send(t, m, vk...)
				// "j" starts a filter when typed first on an empty prompt? It
				// is a motion key, so it must move, never filter.
				if !r.done || r.Result().Entry != e || r.filtering {
					t.Fatalf("j-motion: %+v filtering=%v", r.Result(), r.filtering)
				}
			})

			for _, pfx := range []string{"r", "R", "p", "P", "x", "X"} {
				t.Run(fmt.Sprintf("n=%d/entry=%d/%s", total, n, pfx), func(t *testing.T) {
					r, _ := send(t, m, keys(pfx)...)
					if e.Kind != KindProject {
						if r.done || !strings.Contains(r.status, "needs a project number") {
							t.Fatalf("fixed entry must reject prefix: done=%v status=%q", r.done, r.status)
						}
						return
					}
					if !r.done || r.Result().Entry != e {
						t.Fatalf("%+v", r.Result())
					}
					switch strings.ToLower(pfx) {
					case "r":
						if r.Result().Action != ActSelect || r.Result().Mode != clis.Resume {
							t.Fatalf("%+v", r.Result())
						}
					case "p":
						if r.Result().Action != ActSelect || r.Result().Mode != clis.Picker {
							t.Fatalf("%+v", r.Result())
						}
					case "x":
						if r.Result().Action != ActRemove || r.Result().Mode != clis.Fresh {
							t.Fatalf("%+v", r.Result())
						}
					}
				})
			}
		}

		// Out-of-range numbers never select and never leave stale input. A
		// first digit that can't start a longer valid number commits at once
		// (so "12" with 3 entries selects entry 1: the 2 is a new keystroke).
		for d := total + 1; d <= 9; d++ {
			r, _ := send(t, m, strconv.Itoa(d))
			if r.done || r.input != "" || r.status != fmt.Sprintf("no entry %d", d) {
				t.Errorf("n=%d digit=%d: done=%v input=%q status=%q", total, d, r.done, r.input, r.status)
			}
		}
		if total >= 10 {
			for bad := total + 1; bad <= 19; bad++ {
				r, _ := send(t, m, "1", strconv.Itoa(bad-10))
				if r.done || r.input != "" || r.status != fmt.Sprintf("no entry %d", bad) {
					t.Errorf("n=%d bad=%d: done=%v input=%q status=%q", total, bad, r.done, r.input, r.status)
				}
			}
		}
	}
}

// TestSelectionKeysOnEmptyAndEdgeLists covers the degenerate menus: no
// entries at all (Enter and digits must not panic or select).
func TestSelectionKeysOnEmptyAndEdgeLists(t *testing.T) {
	m := New(Options{Version: "4.0.0", CLI: "claude", Theme: NewTheme("default", renderer(termenv.Ascii))})
	for _, ks := range [][]string{{"enter"}, {"1"}, {"1", "enter"}, {"r", "1"}, {"x", "1"}, {"down", "enter"}, {"up", "enter"}} {
		r, _ := send(t, m, ks...)
		if r.done && r.Result().Action == ActSelect {
			t.Errorf("%v selected from an empty list: %+v", ks, r.Result())
		}
	}
	// The command keys still work on an empty list.
	for key, want := range map[string]Action{"q": ActQuit, "Q": ActQuit, "n": ActNew, "N": ActNew, "c": ActConfig, "C": ActConfig, "esc": ActQuit, "ctrl+c": ActQuit} {
		r, _ := send(t, m, key)
		if !r.done || r.Result().Action != want {
			t.Errorf("%q: %+v", key, r.Result())
		}
	}
}

// TestPrefixThenCommandKeyIsNotACommand: a pending r/p/x must swallow the
// command letters (q n c w ?) rather than quit, add a project, and so on; a
// letter after the prefix turns it into a filter for a project name.
func TestPrefixThenCommandKeyIsNotACommand(t *testing.T) {
	m := model(3, "default", termenv.Ascii)
	for _, pfx := range []string{"r", "p", "x"} {
		for _, k := range []string{"q", "n", "c", "?", "/"} {
			r, _ := send(t, m, pfx, k)
			if r.done {
				t.Errorf("%s then %s must not finish: %+v", pfx, k, r.Result())
			}
		}
		for _, k := range []string{"q", "n", "c", "w"} {
			r, _ := send(t, m, pfx, k)
			if !r.filtering || r.filter != pfx+k {
				t.Errorf("%s then %s: want filter %q, got filtering=%v filter=%q", pfx, k, pfx+k, r.filtering, r.filter)
			}
		}
	}
}

// TestEveryLetterOnEmptyPromptIsDefined: each ASCII letter on the empty
// prompt does exactly one documented thing; none is dropped or panics.
func TestEveryLetterOnEmptyPromptIsDefined(t *testing.T) {
	m := model(3, "default", termenv.Ascii)
	commands := map[string]string{
		"q": "quit", "n": "new", "c": "config", "r": "prefix", "p": "prefix", "x": "prefix",
		"j": "down", "k": "up", "w": "running",
	}
	for c := 'a'; c <= 'z'; c++ {
		for _, k := range []string{string(c), strings.ToUpper(string(c))} {
			r, _ := send(t, m, k)
			what := commands[strings.ToLower(k)]
			switch what {
			case "quit":
				if !r.done || r.Result().Action != ActQuit {
					t.Errorf("%s: %+v", k, r.Result())
				}
			case "new":
				if !r.done || r.Result().Action != ActNew {
					t.Errorf("%s: %+v", k, r.Result())
				}
			case "config":
				if !r.done || r.Result().Action != ActConfig {
					t.Errorf("%s: %+v", k, r.Result())
				}
			case "prefix":
				if r.done || r.input != strings.ToLower(k) {
					t.Errorf("%s: input=%q done=%v", k, r.input, r.done)
				}
			case "down", "up":
				if k != strings.ToLower(k) {
					// Only lowercase j/k move; J/K start a project-name filter.
					if !r.filtering || r.filter != k {
						t.Errorf("%s: want filter, got %+v", k, r)
					}
					continue
				}
				if r.done || r.filtering || r.input != "" {
					t.Errorf("%s: should only move the cursor", k)
				}
			case "running":
				if lower := strings.ToLower(k); lower == "w" && k == "w" && !r.running {
					t.Errorf("w: should open the running view")
				}
			default:
				if !r.filtering || r.filter != k {
					t.Errorf("%s: want filter %q, got filtering=%v filter=%q", k, k, r.filtering, r.filter)
				}
			}
		}
	}
}
