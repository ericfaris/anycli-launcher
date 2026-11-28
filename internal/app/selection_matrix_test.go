package app

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ericfaris/anycli-launcher/v4/internal/clis"
	"github.com/ericfaris/anycli-launcher/v4/internal/config"
	"github.com/ericfaris/anycli-launcher/v4/internal/tui"
)

// wantArgs is the spec for a fresh/resume/picker launch with no flags and no
// prompt: launch subcommand, then the mode's args (or nothing, with a note,
// when the CLI has none).
func wantArgs(p clis.Profile, mode clis.Mode) []string {
	args := append([]string{}, p.Launch...)
	switch mode {
	case clis.Resume:
		args = append(args, p.Resume...)
	case clis.Picker:
		args = append(args, p.Picker...)
	}
	return args
}

// TestMenuSelectionMatrix picks a project from the menu with every mode and
// every built-in CLI and checks the exact request the backend receives.
func TestMenuSelectionMatrix(t *testing.T) {
	for _, prof := range clis.Profiles {
		for _, mode := range []clis.Mode{clis.Fresh, clis.Resume, clis.Picker} {
			t.Run(fmt.Sprintf("%s/%s", prof.Name, mode), func(t *testing.T) {
				h := newHarness(t)
				h.onPath[prof.Name] = true
				h.mkproj("alpha")
				h.writeConfig(func(c *config.Config) { c.CLI = prof.Name })
				dir := filepath.Join(h.root, "alpha")
				h.menu = []tui.Result{{Action: tui.ActSelect, Mode: mode, Entry: tui.Entry{Kind: tui.KindProject, Label: "alpha", Dir: dir}}}
				if code := h.run(); code != 0 {
					t.Fatalf("exit %d: %s", code, h.err.String())
				}
				if len(h.launcher.reqs) != 1 {
					t.Fatalf("launches %d", len(h.launcher.reqs))
				}
				r := h.launcher.reqs[0]
				want := wantArgs(prof, mode)
				if r.Dir != dir || r.Name != prof.Name || r.Resume != (mode != clis.Fresh) || r.Session != "alpha" ||
					!reflect.DeepEqual(append([]string{}, r.Args...), append([]string{}, want...)) {
					t.Fatalf("got %+v want args %q", r, want)
				}
				if mode != clis.Fresh && len(prof.Resume) == 0 && mode == clis.Resume && !strings.Contains(h.err.String(), "no session resume support") {
					t.Fatalf("missing unsupported-mode note: %q", h.err.String())
				}
				if h.cdTarget() != dir {
					t.Fatalf("cd target %q", h.cdTarget())
				}
			})
		}
	}
}

// TestMenuEntryKinds: every non-project entry kind and every other action.
func TestMenuEntryKinds(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	cfgDir := filepath.Join(h.home, ".claude")

	// Terminal: cd only, no CLI.
	h.menu = []tui.Result{{Action: tui.ActSelect, Entry: tui.Entry{Kind: tui.KindTerminal, Label: "terminal", Dir: h.root}}}
	if code := h.run(); code != 0 || len(h.launcher.reqs) != 0 || h.cdTarget() != h.root {
		t.Fatalf("terminal: code=%d reqs=%d cd=%q", code, len(h.launcher.reqs), h.cdTarget())
	}
	// Root and config shortcuts launch the CLI in their dir, with their base
	// name as the session.
	for _, k := range []struct {
		kind tui.Kind
		dir  string
	}{{tui.KindRoot, h.root}, {tui.KindConfig, cfgDir}} {
		h.launcher.reqs = nil
		h.menu = []tui.Result{{Action: tui.ActSelect, Entry: tui.Entry{Kind: k.kind, Dir: k.dir}}}
		if code := h.run(); code != 0 || len(h.launcher.reqs) != 1 {
			t.Fatalf("kind %v: code=%d reqs=%d %s", k.kind, code, len(h.launcher.reqs), h.err.String())
		}
		if r := h.launcher.reqs[0]; r.Dir != k.dir || r.Session != filepath.Base(k.dir) || r.Name != "claude" {
			t.Fatalf("kind %v: %+v", k.kind, r)
		}
	}
	// A project entry whose directory vanished fails cleanly, launches nothing.
	h.launcher.reqs = nil
	h.menu = []tui.Result{{Action: tui.ActSelect, Entry: tui.Entry{Kind: tui.KindProject, Label: "ghost", Dir: filepath.Join(h.root, "ghost")}}}
	if code := h.run(); code == 0 || len(h.launcher.reqs) != 0 {
		t.Fatalf("ghost: code=%d reqs=%d", code, len(h.launcher.reqs))
	}
	// Quit launches nothing and exits 0.
	h.menu = []tui.Result{{Action: tui.ActQuit}}
	if code := h.run(); code != 0 || len(h.launcher.reqs) != 0 {
		t.Fatalf("quit: %d", code)
	}
}

// TestDirectCommandForms: every way to name a project and mode on the
// command line yields the same request as the matching menu choice.
func TestDirectCommandForms(t *testing.T) {
	cases := []struct {
		args []string
		mode clis.Mode
	}{
		{[]string{"alpha"}, clis.Fresh},
		{[]string{"alpha", "-r"}, clis.Resume},
		{[]string{"alpha", "--resume"}, clis.Resume},
		{[]string{"-r", "alpha"}, clis.Resume},
		{[]string{"resume", "alpha"}, clis.Resume},
		{[]string{"alpha", "--resume-picker"}, clis.Picker},
		{[]string{"--resume-picker", "alpha"}, clis.Picker},
		{[]string{"pick", "alpha"}, clis.Picker},
	}
	claude, _ := clis.Lookup("claude")
	for _, c := range cases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			h := newHarness(t)
			h.mkproj("alpha")
			if code := h.run(c.args...); code != 0 {
				t.Fatalf("exit %d: %s", code, h.err.String())
			}
			if len(h.launcher.reqs) != 1 {
				t.Fatalf("launches %d", len(h.launcher.reqs))
			}
			r := h.launcher.reqs[0]
			if r.Resume != (c.mode != clis.Fresh) || !reflect.DeepEqual(append([]string{}, r.Args...), append([]string{}, wantArgs(claude, c.mode)...)) {
				t.Fatalf("got %+v", r)
			}
		})
	}
	// Mode flags with no project are a usage error, never a menu launch.
	for _, a := range []string{"-r", "--resume", "--resume-picker"} {
		h := newHarness(t)
		if code := h.run(a); code != 2 || len(h.launcher.reqs) != 0 {
			t.Errorf("%s alone: code=%d", a, code)
		}
	}
}

// TestPerProjectCLIOverride: a project's cli beats the global one, for every
// profile pair that differs.
func TestPerProjectCLIOverride(t *testing.T) {
	for _, glob := range clis.Profiles {
		for _, proj := range clis.Profiles {
			if glob.Name == proj.Name {
				continue
			}
			h := newHarness(t)
			h.onPath[glob.Name], h.onPath[proj.Name] = true, true
			h.mkproj("alpha", "beta")
			h.writeConfig(func(c *config.Config) {
				c.CLI = glob.Name
				c.Projects = map[string]config.Project{"alpha": {CLI: proj.Name}}
			})
			h.run("alpha")
			h.run("beta")
			if len(h.launcher.reqs) != 2 || h.launcher.reqs[0].Name != proj.Name || h.launcher.reqs[1].Name != glob.Name {
				t.Fatalf("glob=%s proj=%s: %+v", glob.Name, proj.Name, h.launcher.reqs)
			}
		}
	}
}
