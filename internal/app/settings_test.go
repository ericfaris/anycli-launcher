package app

import (
	"strings"
	"testing"

	"github.com/ericfaris/anycli-launcher/v4/internal/config"
)

func TestApplySetting(t *testing.T) {
	ok := []struct{ key, val string }{
		{"cli", "aider"}, {"default_flags", "--x"}, {"default_flags", "-"},
		{"sort_order", "recent"}, {"scan_depth", "2"}, {"show_git_status", "true"},
		{"theme", "dusk"}, {"backend", "tmux"}, {"backend", "auto"}, {"terminal", "-"},
	}
	for _, c := range ok {
		cfg := config.Default()
		if err := applySetting(&cfg, c.key, c.val); err != nil {
			t.Errorf("%s=%s: %v", c.key, c.val, err)
		}
	}
	bad := []struct{ key, val string }{
		{"sort_order", "random"}, {"scan_depth", "3"}, {"theme", "neon"},
		{"backend", "screen"}, {"cli", "-"}, {"cli", ""}, {"nope", "x"},
	}
	for _, c := range bad {
		cfg := config.Default()
		before := cfg
		if err := applySetting(&cfg, c.key, c.val); err == nil {
			t.Errorf("%s=%s should fail", c.key, c.val)
		}
		if cfg.CLI != before.CLI || cfg.Theme != before.Theme || cfg.SortOrder != before.SortOrder {
			t.Errorf("%s=%s mutated config on error", c.key, c.val)
		}
	}
	cfg := config.Default()
	cfg.CLI, cfg.CLILaunch = "claude", "claude --x"
	applySetting(&cfg, "cli", "aider")
	if cfg.CLILaunch != "" {
		t.Error("changing cli must reset cli_launch")
	}
	applySetting(&cfg, "backend", "tmux")
	applySetting(&cfg, "backend", "auto")
	if cfg.Backend != "" {
		t.Error("auto should store empty backend")
	}
}

func TestSettingsScreenSaves(t *testing.T) {
	h := newHarness(t)
	h.env.IsTTY = true
	// theme is #7 -> dusk; bad value rejected; then finish.
	h.input("7\nneon\n7\ndusk\n\n")
	if h.run("config") != 0 {
		t.Fatal(h.err.String())
	}
	if !strings.Contains(h.out.String(), "must be one of") {
		t.Fatal("invalid theme should be rejected:\n" + h.out.String())
	}
	cfg, _, err := config.Load(h.cfgPath)
	if err != nil || cfg.Theme != "dusk" {
		t.Fatalf("theme not saved: %v %q", err, cfg.Theme)
	}
}

func TestSettingsEditorOptionOnlyWithEditor(t *testing.T) {
	h := newHarness(t)
	h.env.IsTTY = true
	h.input("\n")
	h.run("config")
	if strings.Contains(h.out.String(), "e to edit") {
		t.Fatal("editor hint shown without an editor")
	}
	h = newHarness(t)
	h.env.IsTTY = true
	var edited string
	h.env.Editor = func(p string) error { edited = p; return nil }
	h.input("e\n\n")
	h.run("config")
	if edited != h.cfgPath {
		t.Fatal("e should open the editor")
	}
}
