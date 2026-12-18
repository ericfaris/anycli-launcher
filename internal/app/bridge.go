package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"text/tabwriter"

	"github.com/ericfaris/anycli-launcher/v4/internal/bridge"
	"github.com/ericfaris/anycli-launcher/v4/internal/projects"
	"github.com/ericfaris/anycli-launcher/v4/internal/tui"
)

// sessionRows lists Discord-backed sessions under the projects in list,
// keyed by project directory. Sessions whose directory isn't a listed
// project are left out of the menu (ac session still reaches them).
func (a *app) sessionRows(list []projects.Project) map[string][]tui.SessionRow {
	all := bridge.Load(a.env.BridgePath)
	if len(all) == 0 {
		return nil
	}
	out := map[string][]tui.SessionRow{}
	for _, p := range list {
		for _, s := range all[filepath.Clean(p.Dir)] {
			out[p.Dir] = append(out[p.Dir], tui.SessionRow{
				ID: s.SessionID, Name: s.Name, Label: s.Label, Running: s.Status == "running",
			})
		}
	}
	return out
}

// attachSession resumes a Discord-backed session in its project, with the
// project's usual settings and backend. via names the project for tmux.
func (a *app) attachSession(p projects.Project, id, name string) int {
	session := p.Name
	if p.Group != "" {
		session = p.Group + "/" + p.Name
	}
	if name != "" {
		session += "_" + name // never collide with the project's own tmux session
	}
	return a.launchDirWith(p.Dir, session, p.Settings, 0, launchHook{resumeID: id})
}

// cmdSession lists sessions (no argument) or attaches to one by name or id.
func (a *app) cmdSession(args []string) int {
	all := bridge.Load(a.env.BridgePath)
	if len(args) == 0 {
		if len(all) == 0 {
			a.printf("no Discord sessions (%s)\n", a.env.BridgePath)
			return 0
		}
		var flat []bridge.Session
		for _, ss := range all {
			flat = append(flat, ss...)
		}
		sort.Slice(flat, func(i, j int) bool { return flat[i].Updated > flat[j].Updated })
		w := tabwriter.NewWriter(a.env.Stdout, 0, 2, 2, ' ', 0)
		for _, s := range flat {
			name := s.Name
			if name == "" {
				name = s.SessionID
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", name, s.Project, s.Label, s.Status)
		}
		w.Flush()
		return 0
	}
	s, ok := bridge.Find(all, args[0])
	if !ok {
		return a.fail(1, fmt.Errorf("no Discord session %q (see: ac session)", args[0]))
	}
	list := projects.Discover(a.cfg)
	for _, p := range list {
		if filepath.Clean(p.Dir) == filepath.Clean(s.Cwd) {
			return a.attachSession(p, s.SessionID, s.Name)
		}
	}
	return a.fail(1, fmt.Errorf("session %s is in %s, which isn't a project here", args[0], s.Cwd))
}
