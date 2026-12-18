// Package bridge reads the Patchbay daemon's (formerly discord-bridge) session file so the menu
// can list Discord-backed Claude sessions under their projects.
//
// Contract (version 1): see patchbay/docs/STATE.md. The file is
// optional; a missing, unreadable or unknown-version file reads as "no
// sessions" so the menu is unchanged.
package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Session is one Discord-backed Claude session.
type Session struct {
	Key       string `json:"-"`
	Name      string `json:"name"`
	SessionID string `json:"sessionId"`
	Project   string `json:"project"`
	Cwd       string `json:"cwd"`
	Label     string `json:"label"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
	Updated   string `json:"updated"`
}

type file struct {
	Version  int                `json:"version"`
	Sessions map[string]Session `json:"sessions"`
}

// idRe is what a session id may look like; anything else is dropped so a
// hostile or corrupt file can't inject arguments into the CLI's argv.
var idRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// nameRe is the shared handle (the project's name, "crewaudio"). An invalid name is blanked,
// not trusted: it is only ever shown and compared, never run.
var nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,39}$`)

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return ' '
		}
		return r
	}, s)
}

// Load reads path and returns sessions keyed by cleaned project directory.
// Entries with a bad id, a relative cwd or an unknown status are skipped.
func Load(path string) map[string][]Session {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var f file
	if json.Unmarshal(b, &f) != nil || f.Version != 1 {
		return nil
	}
	out := map[string][]Session{}
	for key, s := range f.Sessions {
		if !idRe.MatchString(s.SessionID) || !filepath.IsAbs(s.Cwd) {
			continue
		}
		if s.Status != "running" {
			s.Status = "idle"
		}
		s.Key = key
		if !nameRe.MatchString(s.Name) {
			s.Name = ""
		}
		s.Label = clean(s.Label)
		dir := filepath.Clean(s.Cwd)
		out[dir] = append(out[dir], s)
	}
	for d := range out {
		ss := out[d]
		// Newest first; RFC3339 strings from one writer sort lexically.
		sort.Slice(ss, func(i, j int) bool {
			if ss[i].Updated != ss[j].Updated {
				return ss[i].Updated > ss[j].Updated
			}
			return ss[i].Key < ss[j].Key
		})
	}
	return out
}

// Find returns the session whose name or id equals q (names are lowercase).
func Find(all map[string][]Session, q string) (Session, bool) {
	q = strings.TrimSpace(q)
	for _, ss := range all {
		for _, s := range ss {
			if (s.Name != "" && s.Name == strings.ToLower(q)) || s.SessionID == q {
				return s, true
			}
		}
	}
	return Session{}, false
}

// DefaultPath is where the daemon writes its state (override: $AC_BRIDGE_STATE).
func DefaultPath(home string) string {
	if p := os.Getenv("AC_BRIDGE_STATE"); p != "" {
		return p
	}
	base := filepath.Join(home, ".local", "state")
	if x := os.Getenv("XDG_STATE_HOME"); x != "" {
		base = x
	}
	// Patchbay (the daemon, formerly discord-bridge) writes here.
	current := filepath.Join(base, "patchbay", "sessions.json")
	if _, err := os.Stat(current); err == nil {
		return current
	}
	// Older daemons wrote to discord-bridge; keep reading that until the new file exists.
	legacy := filepath.Join(base, "discord-bridge", "sessions.json")
	if _, err := os.Stat(legacy); err == nil {
		return legacy
	}
	return current
}
