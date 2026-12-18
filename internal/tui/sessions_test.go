package tui

import (
	"strings"
	"testing"

	"github.com/muesli/termenv"
)

func withSessions() Model {
	m := model(2, "default", termenv.Ascii) // terminal, projects, .claude, alpha, ML
	m.opts.Sessions = map[string][]SessionRow{
		"/p/alpha": {
			{ID: "sid-b", Name: "alpha-2", Label: "fix login", Running: true},
			{ID: "sid-a", Name: "alpha-1", Label: "#general"},
		},
		"/h/.claude": {{ID: "should-not-show", Name: "root-1"}}, // the config entry: only projects and the root show sessions
	}
	return m
}

func TestSessionRowsRenderUnderTheirProject(t *testing.T) {
	v := withSessions().View()
	for _, want := range []string{"alpha-2", "fix login", "running", "alpha-1", "#general", "idle"} {
		if !strings.Contains(v, want) {
			t.Errorf("view missing %q:\n%s", want, v)
		}
	}
	if strings.Contains(v, "root-1") {
		t.Error("sessions under non-project entries must not render")
	}
	if strings.Index(v, "alpha-2") < strings.Index(v, " alpha") || strings.Index(v, "alpha-2") > strings.Index(v, "ML") {
		t.Errorf("sessions must sit between their project and the next:\n%s", v)
	}
}

func TestNoSessionsLeavesMenuUnchanged(t *testing.T) {
	a := model(3, "default", termenv.Ascii).View()
	m := model(3, "default", termenv.Ascii)
	m.opts.Sessions = map[string][]SessionRow{}
	if b := m.View(); a != b {
		t.Fatalf("empty Sessions changed the view:\n%s\n---\n%s", a, b)
	}
}

func TestArrowsWalkThroughSessionsAndEnterAttaches(t *testing.T) {
	m := withSessions()
	// rows: 0 terminal 1 projects 2 .claude 3 alpha 4 alpha-2 5 alpha-1 6 ML
	m, _ = send(t, m, "down", "down", "down", "down") // cursor on alpha-2
	m, _ = send(t, m, "enter")
	r := m.Result()
	if r.Action != ActSession || r.Session != "sid-b" || r.Entry.Dir != "/p/alpha" {
		t.Fatalf("got %+v", r)
	}
	m = withSessions()
	m, _ = send(t, m, "down", "down", "down", "down", "down", "enter") // alpha-1
	if r := m.Result(); r.Action != ActSession || r.Session != "sid-a" {
		t.Fatalf("got %+v", r)
	}
}

func TestEnterOnProjectRowStillLaunchesProject(t *testing.T) {
	m, _ := send(t, withSessions(), "down", "down", "down", "enter")
	if r := m.Result(); r.Action != ActSelect || r.Entry.Dir != "/p/alpha" || r.Session != "" {
		t.Fatalf("got %+v", r)
	}
}

func TestNumbersStillAddressProjectsNotSessions(t *testing.T) {
	m, _ := send(t, withSessions(), "5") // 5 = ML, though the session rows sit above it
	if r := m.Result(); r.Action != ActSelect || r.Entry.Dir != "/p/ML" {
		t.Fatalf("got %+v", r)
	}
	m, _ = send(t, withSessions(), "4") // alpha
	if r := m.Result(); r.Entry.Dir != "/p/alpha" || r.Action != ActSelect {
		t.Fatalf("got %+v", r)
	}
}

func TestCursorStopsAtLastRowIncludingSessions(t *testing.T) {
	m, _ := send(t, withSessions(), "down", "down", "down", "down", "down", "down", "down", "down", "down")
	if got := len(m.rows()); m.cursor != got-1 {
		t.Fatalf("cursor %d, rows %d", m.cursor, got)
	}
}

func TestRootEntryShowsSessionsButTerminalDoesNot(t *testing.T) {
	m := model(1, "default", termenv.Ascii) // terminal(/p), projects(/p), .claude, alpha
	m.opts.Sessions = map[string][]SessionRow{"/p": {{ID: "root-sid", Name: "projects", Label: "#general"}}}
	v := m.View()
	if strings.Count(v, "└ discord") != 1 {
		t.Fatalf("exactly one session row, under the root entry (not under 'terminal' too):\n%s", v)
	}
	// rows: 0 terminal, 1 projects(root), 2 its session
	m, _ = send(t, m, "down", "down", "enter")
	r := m.Result()
	if r.Action != ActSession || r.Session != "root-sid" || r.Entry.Kind != KindRoot {
		t.Fatalf("got %+v", r)
	}
}
