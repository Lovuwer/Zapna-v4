//go:build windows

package databasemigrate

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Windows file mode bits do not represent the ACL contract. Directory and
// symlink checks remain enforced by prepareEvidenceTarget; LockFileEx provides
// the Windows custody boundary. Exact 0700 is a Unix/container contract.
func validateEvidenceAttemptPermissions(os.FileMode) bool { return true }

// Windows does not support syncing an open directory through os.File.Sync.
// The temporary file is flushed before the atomic link, so there is no
// directory fsync operation to perform on this platform.
func syncEvidenceDirectory(string) error { return nil }

func acquireEvidenceAttemptLock(attemptDirectory string) (func(), error) {
	lockPath := filepath.Join(attemptDirectory, ".evidence.lock")
	lock, err := os.OpenFile(lockPath, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lock.Chmod(0o600); err != nil {
		_ = lock.Close()
		return nil, err
	}
	overlapped := new(windows.Overlapped)
	flags := uint32(windows.LOCKFILE_EXCLUSIVE_LOCK | windows.LOCKFILE_FAIL_IMMEDIATELY)
	if err := windows.LockFileEx(windows.Handle(lock.Fd()), flags, 0, 1, 0, overlapped); err != nil {
		_ = lock.Close()
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) || errors.Is(err, windows.ERROR_IO_PENDING) {
			return nil, errors.New("evidence attempt is locked")
		}
		return nil, err
	}
	closed := false
	release := func() {
		if closed {
			return
		}
		closed = true
		_ = windows.UnlockFileEx(windows.Handle(lock.Fd()), 0, 1, 0, overlapped)
		_ = lock.Close()
	}
	return release, nil
}
