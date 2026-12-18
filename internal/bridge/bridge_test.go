package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// abs makes a path that is absolute on this platform ("/p/a" is not absolute
// on Windows), so the tests mean the same thing everywhere.
func abs(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		panic(err)
	}
	return a
}

type row map[string]any

func write(t *testing.T, sessions map[string]row) string {
	t.Helper()
	return writeRaw(t, mustJSON(t, map[string]any{"version": 1, "sessions": sessions}))
}

func writeRaw(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sessions.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestLoadGroupsByDirNewestFirst(t *testing.T) {
	a, b := abs("/p/a"), abs("/p/b")
	got := Load(write(t, map[string]row{
		"proj:a":   {"sessionId": "s1", "cwd": a, "label": "#general", "status": "idle", "updated": "2026-12-18T10:00:00Z"},
		"thread:9": {"sessionId": "s2", "cwd": a + string(filepath.Separator), "label": "fix login", "status": "running", "updated": "2026-12-18T11:00:00Z"},
		"proj:b":   {"sessionId": "s3", "cwd": b, "label": "#general", "status": "idle", "updated": "2026-12-18T09:00:00Z"},
	}))
	if len(got[a]) != 2 || got[a][0].SessionID != "s2" || got[a][1].SessionID != "s1" {
		t.Fatalf("order/grouping wrong (trailing separator must group with the clean dir): %+v", got)
	}
	if got[a][0].Status != "running" || len(got[b]) != 1 {
		t.Fatalf("unexpected: %+v", got)
	}
}

func TestLoadMissingCorruptAndUnknownVersionAreEmpty(t *testing.T) {
	if Load(filepath.Join(t.TempDir(), "nope.json")) != nil {
		t.Fatal("missing file should read as none")
	}
	for _, body := range []string{
		`{nope`,
		mustJSON(t, map[string]any{"version": 2, "sessions": map[string]row{"k": {"sessionId": "s", "cwd": abs("/p")}}}),
		`{"k":"old-format"}`,
	} {
		if Load(writeRaw(t, body)) != nil {
			t.Fatalf("expected none for %s", body)
		}
	}
}

func TestLoadRejectsUnsafeEntries(t *testing.T) {
	d := abs("/p/d")
	got := Load(write(t, map[string]row{
		"a": {"sessionId": "--dangerously-skip-permissions", "cwd": abs("/p/a"), "label": "x", "status": "idle"},
		"b": {"sessionId": "ok-1", "cwd": "relative/dir", "label": "x", "status": "idle"},
		"c": {"sessionId": "a b", "cwd": abs("/p/c"), "label": "x", "status": "idle"},
		"d": {"sessionId": "good-2", "cwd": d, "label": "x\u001b[31mred", "status": "weird"},
	}))
	if len(got) != 1 || len(got[d]) != 1 {
		t.Fatalf("only the safe entry should survive: %+v", got)
	}
	s := got[d][0]
	if s.Status != "idle" || s.Label != "x [31mred" {
		t.Fatalf("status/label not normalised: %+v", s)
	}
}

func TestFindByNameOrID(t *testing.T) {
	all := Load(write(t, map[string]row{
		"a": {"name": "alpha-1", "sessionId": "sid-1", "cwd": abs("/p/a"), "status": "idle"},
		"b": {"name": "BadName!", "sessionId": "sid-2", "cwd": abs("/p/b"), "status": "idle"},
	}))
	if s, ok := Find(all, "ALPHA-1"); !ok || s.SessionID != "sid-1" {
		t.Fatal("name lookup is case-insensitive")
	}
	if s, ok := Find(all, "sid-1"); !ok || s.Name != "alpha-1" {
		t.Fatal("id lookup")
	}
	if _, ok := Find(all, "BadName!"); ok {
		t.Fatal("an invalid name must be blanked, not matchable")
	}
	if s, ok := Find(all, "sid-2"); !ok || s.Name != "" {
		t.Fatalf("invalid name blanked but session still reachable by id: %+v", s)
	}
	if _, ok := Find(all, ""); ok {
		t.Fatal("empty query matches nothing")
	}
}
