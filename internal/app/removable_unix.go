//go:build !windows

package app

import (
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"

	"golang.org/x/sys/unix"
)

// removeBlocker reports the first place in dir's tree that would stop a
// delete part-way, or nil when the whole tree can be removed. On Unix an
// entry is unlinked through its parent directory, so only directories need
// checking: every one in the tree must be listable and writable, and dir's
// own parent writable. A symlink project is only unlinked, so only its parent
// counts. Typical blocker: a root-owned bind mount a container created.
func removeBlocker(dir string) *blockedErr {
	parent := filepath.Dir(dir)
	if unix.Access(parent, unix.W_OK|unix.X_OK) != nil {
		return blocked(parent, true)
	}
	st, err := os.Lstat(dir)
	if err != nil || st.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	var found *blockedErr
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			found = blocked(p, false)
			return fs.SkipAll
		}
		if !d.IsDir() {
			return nil
		}
		if unix.Access(p, unix.R_OK|unix.W_OK|unix.X_OK) != nil {
			found = blocked(p, false)
			return fs.SkipAll
		}
		return nil
	})
	return found
}

func blocked(p string, isParent bool) *blockedErr {
	b := &blockedErr{Path: p, Parent: isParent}
	if st, err := os.Stat(p); err == nil {
		if s, ok := st.Sys().(*syscall.Stat_t); ok {
			id := strconv.FormatUint(uint64(s.Uid), 10)
			b.Owner = id
			if u, err := user.LookupId(id); err == nil {
				b.Owner = u.Username
			}
		}
	}
	return b
}
