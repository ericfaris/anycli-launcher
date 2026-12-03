//go:build !windows

package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Regression: a root-owned folder a container created inside a project
// (pops/data) made 'ac remove' delete everything else and then fail, leaving
// a half-deleted project. The tree is now checked before the prompt.

func skipIfRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root bypasses permission bits")
	}
}

// lock chmods p and restores 0755 at cleanup so TempDir can delete it.
func lock(t *testing.T, p string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(p, 0o755) })
}

func TestRemoveBlockedTreeRemovesNothing(t *testing.T) {
	skipIfRoot(t)
	for name, mode := range map[string]os.FileMode{
		"read-only dir":  0o555,
		"unreadable dir": 0o333,
		"no-search dir":  0o666,
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			h.mkproj("app")
			app := filepath.Join(h.root, "app")
			os.WriteFile(filepath.Join(app, "main.go"), []byte("x"), 0o644)
			data := filepath.Join(app, "deep", "data")
			os.MkdirAll(data, 0o755)
			os.WriteFile(filepath.Join(data, "db"), []byte("x"), 0o644)
			lock(t, data, mode)

			h.input("y\n")
			if code := h.run("remove", "app"); code != 1 {
				t.Fatalf("code %d, want 1", code)
			}
			if _, err := os.Stat(filepath.Join(app, "main.go")); err != nil {
				t.Fatal("files outside the blocked dir were deleted")
			}
			msg := h.err.String()
			for _, want := range []string{"deep/data", "not writable", "Nothing was removed", "sudo rm -rf"} {
				if !strings.Contains(msg, want) {
					t.Errorf("stderr missing %q: %s", want, msg)
				}
			}
			if strings.Contains(h.out.String(), "Delete this folder") {
				t.Error("must refuse before asking for confirmation")
			}
		})
	}
}

func TestRemoveBlockedParentRemovesNothing(t *testing.T) {
	skipIfRoot(t)
	h := newHarness(t)
	h.mkproj("app")
	lock(t, h.root, 0o555)
	h.input("y\n")
	if code := h.run("remove", "app"); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	if _, err := os.Stat(filepath.Join(h.root, "app")); err != nil {
		t.Fatal("project was deleted")
	}
	if !strings.Contains(h.err.String(), "its parent") {
		t.Errorf("stderr: %s", h.err.String())
	}
}

// A symlink project is only unlinked: a locked dir inside its target must
// not block it (and the target must survive, as before).
func TestRemoveSymlinkIgnoresLockedTarget(t *testing.T) {
	skipIfRoot(t)
	h := newHarness(t)
	target := filepath.Join(h.home, "real-code")
	locked := filepath.Join(target, "data")
	os.MkdirAll(locked, 0o755)
	lock(t, locked, 0o555)
	symlinkOrSkip(t, target, filepath.Join(h.root, "linked"))
	h.input("y\n")
	if code := h.run("remove", "linked"); code != 0 {
		t.Fatalf("code %d: %s", code, h.err.String())
	}
	if _, err := os.Stat(locked); err != nil {
		t.Fatal("symlink target was touched")
	}
}

func TestRemoveBlocker(t *testing.T) {
	skipIfRoot(t)
	dir := filepath.Join(t.TempDir(), "p")
	os.MkdirAll(filepath.Join(dir, "a", "b"), 0o755)
	os.WriteFile(filepath.Join(dir, "a", "ro.txt"), []byte("x"), 0o444) // file modes don't matter on Unix
	if b := removeBlocker(dir); b != nil {
		t.Fatalf("writable tree blocked: %v", b)
	}
	lock(t, filepath.Join(dir, "a", "b"), 0o555)
	b := removeBlocker(dir)
	if b == nil || b.Path != filepath.Join(dir, "a", "b") || b.Parent {
		t.Fatalf("got %+v", b)
	}
	if b.Owner == "" {
		t.Error("owner should be filled in")
	}
	// It must still delete once unlocked: the check isn't stricter than RemoveAll.
	os.Chmod(filepath.Join(dir, "a", "b"), 0o755)
	if err := removeDir(dir); err != nil {
		t.Fatal(err)
	}
}
