package bridge

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sessions.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadGroupsByDirNewestFirst(t *testing.T) {
	p := write(t, `{"version":1,"sessions":{
	  "proj:a":{"sessionId":"s1","project":"a","cwd":"/p/a","label":"#general","kind":"channel","status":"idle","updated":"2026-12-18T10:00:00Z"},
	  "thread:9":{"sessionId":"s2","project":"a","cwd":"/p/a/","label":"fix login","kind":"thread","status":"running","updated":"2026-12-18T11:00:00Z"},
	  "proj:b":{"sessionId":"s3","project":"b","cwd":"/p/b","label":"#general","kind":"channel","status":"idle","updated":"2026-12-18T09:00:00Z"}}}`)
	got := Load(p)
	if len(got["/p/a"]) != 2 || got["/p/a"][0].SessionID != "s2" || got["/p/a"][1].SessionID != "s1" {
		t.Fatalf("order/grouping wrong: %+v", got["/p/a"])
	}
	if got["/p/a"][0].Status != "running" || len(got["/p/b"]) != 1 {
		t.Fatalf("unexpected: %+v", got)
	}
}

func TestLoadMissingCorruptAndUnknownVersionAreEmpty(t *testing.T) {
	if Load(filepath.Join(t.TempDir(), "nope.json")) != nil {
		t.Fatal("missing file should read as none")
	}
	for _, body := range []string{`{nope`, `{"version":2,"sessions":{"k":{"sessionId":"s","cwd":"/p"}}}`, `{"k":"old-format"}`} {
		if Load(write(t, body)) != nil {
			t.Fatalf("expected none for %s", body)
		}
	}
}

func TestLoadRejectsUnsafeEntries(t *testing.T) {
	p := write(t, `{"version":1,"sessions":{
	  "a":{"sessionId":"--dangerously-skip-permissions","cwd":"/p/a","label":"x","status":"idle"},
	  "b":{"sessionId":"ok-1","cwd":"relative/dir","label":"x","status":"idle"},
	  "c":{"sessionId":"a b","cwd":"/p/c","label":"x","status":"idle"},
	  "d":{"sessionId":"good-2","cwd":"/p/d","label":"x\u001b[31mred","status":"weird"}}}`)
	got := Load(p)
	if len(got) != 1 || len(got["/p/d"]) != 1 {
		t.Fatalf("only the safe entry should survive: %+v", got)
	}
	s := got["/p/d"][0]
	if s.Status != "idle" || s.Label != "x [31mred" {
		t.Fatalf("status/label not normalised: %+v", s)
	}
}

func TestFindByNameOrID(t *testing.T) {
	all := Load(write(t, `{"version":1,"sessions":{
	  "a":{"name":"alpha-1","sessionId":"sid-1","cwd":"/p/a","status":"idle"},
	  "b":{"name":"BadName!","sessionId":"sid-2","cwd":"/p/b","status":"idle"}}}`))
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
