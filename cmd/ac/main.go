// Command ac picks a project, cds into it (via the shell shim) and launches
// an AI CLI there. See `ac help`.
package main

import (
	"errors"
	"os"
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ericfaris/anycli-launcher/v4/internal/app"
	"github.com/ericfaris/anycli-launcher/v4/internal/clis"
	"github.com/ericfaris/anycli-launcher/v4/internal/tui"
)

func main() {
	os.Exit(app.Main(os.Args[1:], realEnv()))
}

func realEnv() *app.Env {
	return &app.Env{
		Stdin:   os.Stdin,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		IsTTY:   isTTY(os.Stdin),
		RunMenu: runMenu,
		Editor:  editor(),
	}
}

func isTTY(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func runMenu(o tui.Options) (tui.Result, error) {
	m, err := tea.NewProgram(tui.New(o), tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout)).Run()
	if err != nil {
		return tui.Result{}, err
	}
	res, ok := m.(tui.Model)
	if !ok {
		return tui.Result{}, errors.New("unexpected menu model")
	}
	return res.Result(), nil
}

// editor returns an opener for $VISUAL / $EDITOR, falling back to a common
// editor found on PATH; nil only when nothing usable exists.
func editor() func(string) error {
	return editorFrom(os.Getenv, exec.LookPath, runtime.GOOS)
}

func editorFrom(getenv func(string) string, lookPath func(string) (string, error), goos string) func(string) error {
	ed := getenv("VISUAL")
	if ed == "" {
		ed = getenv("EDITOR")
	}
	argv := clis.SplitArgs(ed)
	if len(argv) == 0 {
		cands := []string{"nano", "vim", "vi"}
		switch goos {
		case "windows":
			cands = []string{"notepad"}
		case "darwin":
			cands = []string{"nano", "vim", "vi"}
		}
		for _, c := range cands {
			if _, err := lookPath(c); err == nil {
				argv = []string{c}
				break
			}
		}
	}
	if len(argv) == 0 {
		return nil
	}
	return func(path string) error {
		cmd := exec.Command(argv[0], append(argv[1:], path)...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		return cmd.Run()
	}
}
