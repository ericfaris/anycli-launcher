//go:build windows

package app

// removeBlocker is a no-op on Windows: ACLs and open-file locks aren't
// predictable from a walk, so a failed delete is reported as it happens.
func removeBlocker(dir string) *blockedErr { return nil }
