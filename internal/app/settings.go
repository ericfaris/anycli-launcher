package app

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ericfaris/anycli-launcher/v4/internal/config"
	"github.com/ericfaris/anycli-launcher/v4/internal/tui"
)

// setting is one global option editable from the in-app settings screen.
type setting struct {
	key   string
	label string
	// choices, when set, restricts the value to one of them.
	choices func() []string
	// clearable settings accept "-" to reset to empty.
	clearable bool
}

func settingList() []setting {
	return []setting{
		{key: "projects_dir", label: "Projects directory"},
		{key: "cli", label: "AI CLI"},
		{key: "default_flags", label: "Default flags", clearable: true},
		{key: "sort_order", label: "Sort order", choices: func() []string { return config.SortOrders }},
		{key: "scan_depth", label: "Scan depth", choices: func() []string { return []string{"1", "2"} }},
		{key: "show_git_status", label: "Show git status", choices: func() []string { return []string{"true", "false"} }},
		{key: "theme", label: "Theme", choices: func() []string { return tui.Presets }},
		{key: "backend", label: "Backend", choices: func() []string { return config.Backends }},
		{key: "terminal", label: "Terminal override", clearable: true},
		{key: "worktree_dir", label: "Worktree directory", clearable: true},
	}
}

// settingValue renders the current value of key.
func settingValue(c config.Config, key string) string {
	switch key {
	case "projects_dir":
		return c.ProjectsDir
	case "cli":
		return c.CLI
	case "default_flags":
		return c.DefaultFlags
	case "sort_order":
		return c.SortOrder
	case "scan_depth":
		return strconv.Itoa(c.ScanDepth)
	case "show_git_status":
		return strconv.FormatBool(c.ShowGitStatus)
	case "theme":
		return c.Theme
	case "backend":
		if c.Backend == "" {
			return "auto"
		}
		return c.Backend
	case "terminal":
		return c.Terminal
	case "worktree_dir":
		return c.WorktreeDir
	}
	return ""
}

// applySetting validates val and stores it in c. "-" clears a clearable
// setting. On error c is unchanged.
func applySetting(c *config.Config, key, val string) error {
	val = strings.TrimSpace(val)
	for _, s := range settingList() {
		if s.key != key {
			continue
		}
		if val == "-" && s.clearable {
			val = ""
		} else if val == "" || val == "-" {
			return fmt.Errorf("%s cannot be empty", s.label)
		}
		if s.choices != nil && !contains(s.choices(), val) {
			return fmt.Errorf("%s must be one of: %s", s.label, strings.Join(s.choices(), ", "))
		}
	}
	switch key {
	case "projects_dir":
		c.ProjectsDir = config.Tildify(normalizePath(val))
	case "cli":
		if c.CLI != val {
			c.CLI, c.CLILaunch = val, ""
		}
	case "default_flags":
		c.DefaultFlags = val
	case "sort_order":
		c.SortOrder = val
	case "scan_depth":
		c.ScanDepth, _ = strconv.Atoi(val)
	case "show_git_status":
		c.ShowGitStatus = val == "true"
	case "theme":
		c.Theme = val
	case "backend":
		c.Backend = val
		if val == "auto" {
			c.Backend = ""
		}
	case "terminal":
		c.Terminal = val
	case "worktree_dir":
		c.WorktreeDir = val
	default:
		return fmt.Errorf("unknown setting %q", key)
	}
	return nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// settings is the in-app config screen: pick a number, type a new value,
// and it is saved immediately. Enter or q leaves; e opens the raw file in
// $EDITOR when one is available.
func (a *app) settings() int {
	list := settingList()
	for {
		a.printf("\n  Settings  (%s)\n\n", a.env.ConfigPath)
		for i, s := range list {
			v := settingValue(a.cfg, s.key)
			if v == "" {
				v = "(none)"
			}
			a.printf("   %2d  %-20s %s\n", i+1, s.label, v)
		}
		hint := "  number to change"
		if a.env.Editor != nil {
			hint += ", e to edit the file"
		}
		pick, ok := a.ask(hint + ", Enter to finish: ")
		if !ok {
			return 0
		}
		pick = strings.ToLower(strings.TrimSpace(pick))
		switch {
		case pick == "" || pick == "q":
			return 0
		case pick == "e" && a.env.Editor != nil:
			if err := a.env.Editor(a.env.ConfigPath); err != nil {
				return a.fail(1, err)
			}
			if cfg, _, err := config.Load(a.env.ConfigPath); err == nil {
				a.cfg = cfg
			} else {
				a.printf("  x could not reload config: %v\n", err)
			}
			continue
		}
		n, err := strconv.Atoi(pick)
		if err != nil || n < 1 || n > len(list) {
			a.printf("  x pick a number from 1 to %d\n", len(list))
			continue
		}
		s := list[n-1]
		prompt := fmt.Sprintf("  New %s", strings.ToLower(s.label))
		if s.choices != nil {
			prompt += " (" + strings.Join(s.choices(), "/") + ")"
		} else if s.clearable {
			prompt += " (- to clear)"
		}
		val, ok := a.ask(prompt + ", Enter to keep: ")
		if !ok {
			return 0
		}
		if strings.TrimSpace(val) == "" {
			continue
		}
		next := a.cfg
		if err := applySetting(&next, s.key, val); err != nil {
			a.printf("  x %v\n", err)
			continue
		}
		if s.key == "projects_dir" && !a.ensureDir(config.ExpandHome(next.ProjectsDir)) {
			continue
		}
		if err := config.Save(a.env.ConfigPath, next); err != nil {
			return a.fail(1, err)
		}
		a.cfg, a.cfgExists = next, true
		a.printf("  ok saved\n")
	}
}
