package app

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ericfaris/anycli-launcher/v4/internal/config"
	"github.com/ericfaris/anycli-launcher/v4/internal/tui"
)

// bridgeState writes a version-1 state file with the given sessions
// (name, id, project dir, label, status) and points the harness at it.
func (h *harness) bridgeState(rows ...[5]string) {
	h.t.Helper()
	var parts []string
	for i, r := range rows {
		parts = append(parts, fmt.Sprintf(`"k%d":{"name":%q,"sessionId":%q,"project":"p","cwd":%q,"label":%q,"kind":"channel","status":%q,"updated":"2026-12-18T10:0%d:00Z"}`,
			i, r[0], r[1], r[2], r[3], r[4], i))
	}
	p := filepath.Join(h.t.TempDir(), "sessions.json")
	body := `{"version":1,"sessions":{` + strings.Join(parts, ",") + `}}`
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		h.t.Fatal(err)
	}
	h.env.BridgePath = p
}

func TestMenuGetsSessionsOnlyForListedProjects(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha", "beta")
	alpha := filepath.Join(h.root, "alpha")
	h.bridgeState(
		[5]string{"alpha-1", "sid-1", alpha, "#general", "idle"},
		[5]string{"ghost-1", "sid-2", filepath.Join(h.root, "ghost"), "#general", "idle"}, // not a project here
	)
	h.run()
	got := h.menuOpts[0].Sessions
	want := map[string][]tui.SessionRow{alpha: {{ID: "sid-1", Name: "alpha-1", Label: "#general"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestMenuWithoutStateFileHasNoSessions(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	h.env.BridgePath = filepath.Join(h.home, "nope.json")
	h.run()
	if len(h.menuOpts[0].Sessions) != 0 {
		t.Fatalf("expected none, got %+v", h.menuOpts[0].Sessions)
	}
}

func TestMenuSessionPickAttachesByID(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	alpha := filepath.Join(h.root, "alpha")
	h.bridgeState([5]string{"alpha-1", "ca27ac2f-5525", alpha, "#general", "idle"})
	h.menu = []tui.Result{{Action: tui.ActSession, Entry: tui.Entry{Kind: tui.KindProject, Label: "alpha", Dir: alpha}, Session: "ca27ac2f-5525"}}
	if code := h.run(); code != 0 {
		t.Fatalf("exit %d: %s", code, h.err)
	}
	r := h.launcher.reqs[0]
	if r.Dir != alpha || r.Name != "claude" || len(r.Args) < 2 || r.Args[0] != "--resume" || r.Args[1] != "ca27ac2f-5525" {
		t.Fatalf("bad launch: %+v", r)
	}
	if !r.Resume {
		t.Error("an attach is a resume")
	}
}

func TestSessionCommandLaunchesByNameAndKeepsDefaultFlags(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	h.writeConfig(func(c *config.Config) { c.DefaultFlags = "--model opus" })
	alpha := filepath.Join(h.root, "alpha")
	h.bridgeState([5]string{"alpha-3", "sid-3", alpha, "fix login", "idle"})
	if code := h.run("session", "ALPHA-3"); code != 0 { // names are case-insensitive
		t.Fatalf("exit %d: %s", code, h.err)
	}
	r := h.launcher.reqs[0]
	if !reflect.DeepEqual(r.Args, []string{"--resume", "sid-3", "--model", "opus"}) || r.Dir != alpha {
		t.Fatalf("bad launch: %+v", r)
	}
	if r.Session != "alpha_discord" {
		t.Errorf("multiplexer session %q must not collide with the project's own", r.Session)
	}
}

func TestSessionCommandListsAndExplainsEmpty(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	alpha := filepath.Join(h.root, "alpha")
	h.bridgeState([5]string{"alpha-1", "s1", alpha, "#general", "idle"}, [5]string{"alpha-2", "s2", alpha, "fix login", "running"})
	if h.run("session") != 0 {
		t.Fatal(h.err)
	}
	out := h.out.String()
	// newest first
	if !strings.Contains(out, "alpha-2") || !strings.Contains(out, "running") || strings.Index(out, "alpha-2") > strings.Index(out, "alpha-1") {
		t.Fatalf("listing wrong:\n%s", out)
	}
	h.env.BridgePath = filepath.Join(h.home, "none.json")
	if h.run("session") != 0 || !strings.Contains(h.out.String(), "no Discord sessions") {
		t.Fatalf("empty case: %q", h.out.String())
	}
}

func TestSessionCommandFailuresAreClear(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	alpha := filepath.Join(h.root, "alpha")
	h.bridgeState(
		[5]string{"alpha-1", "s1", alpha, "#general", "idle"},
		[5]string{"gone-1", "s2", filepath.Join(h.root, "gone"), "#general", "idle"},
	)
	if h.run("session", "nope-9") == 0 || !strings.Contains(h.err.String(), "no Discord session") {
		t.Errorf("unknown name: %q", h.err)
	}
	if h.run("session", "gone-1") == 0 || !strings.Contains(h.err.String(), "isn't a project here") {
		t.Errorf("session outside projects: %q", h.err)
	}
	if len(h.launcher.reqs) != 0 {
		t.Error("nothing should have launched")
	}
}

func TestAttachRefusedForCLIWithoutByIDResume(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	h.writeConfig(func(c *config.Config) { c.CLI = "codex" })
	h.onPath["codex"] = true
	alpha := filepath.Join(h.root, "alpha")
	h.bridgeState([5]string{"alpha-1", "s1", alpha, "#general", "idle"})
	if h.run("session", "alpha-1") == 0 || !strings.Contains(h.err.String(), "can't resume a specific session") {
		t.Fatalf("got %q", h.err)
	}
	if len(h.launcher.reqs) != 0 {
		t.Error("must not launch a fresh codex session pretending to attach")
	}
}

func TestProjectNamedSessionStillWinsOverTheCommand(t *testing.T) {
	h := newHarness(t)
	h.mkproj("session")
	h.run("session")
	if len(h.launcher.reqs) != 1 || filepath.Base(h.launcher.reqs[0].Dir) != "session" {
		t.Fatalf("a project called session must launch (v3 parity): %+v", h.launcher.reqs)
	}
}

func TestMenuGetsRootSessionsAndAttachesInTheRoot(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	h.bridgeState([5]string{"projects", "root-sid", h.root, "#general", "idle"})
	h.menu = []tui.Result{{Action: tui.ActSession, Entry: tui.Entry{Kind: tui.KindRoot, Label: "projects", Dir: h.root}, Session: "root-sid"}}
	if code := h.run(); code != 0 {
		t.Fatalf("exit %d: %s", code, h.err)
	}
	rows := h.menuOpts[0].Sessions[h.root]
	if len(rows) != 1 || rows[0].ID != "root-sid" || rows[0].Name != "projects" {
		t.Fatalf("root sessions not passed to the menu: %+v", h.menuOpts[0].Sessions)
	}
	r := h.launcher.reqs[0]
	if r.Dir != h.root || r.Args[0] != "--resume" || r.Args[1] != "root-sid" {
		t.Fatalf("bad launch: %+v", r)
	}
	if r.Session != "projects_discord" {
		t.Errorf("multiplexer session %q", r.Session)
	}
}

func TestSessionCommandAttachesRootByName(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	h.bridgeState([5]string{"projects", "root-sid", h.root, "#general", "idle"})
	if code := h.run("session", "projects"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.err)
	}
	if r := h.launcher.reqs[0]; r.Dir != h.root || r.Args[1] != "root-sid" {
		t.Fatalf("bad launch: %+v", r)
	}
}

func TestAttachNeverReusesTheProjectsOwnMultiplexerSession(t *testing.T) {
	h := newHarness(t)
	h.mkproj("alpha")
	alpha := filepath.Join(h.root, "alpha")
	// The daemon names a session after its project, so the name alone can't keep these apart.
	h.bridgeState([5]string{"alpha", "sid-a", alpha, "#general", "idle"})
	if h.run("session", "alpha") != 0 {
		t.Fatal(h.err)
	}
	if got := h.launcher.reqs[0].Session; got != "alpha_discord" {
		t.Fatalf("session %q would collide with the project's own tmux session", got)
	}
}
