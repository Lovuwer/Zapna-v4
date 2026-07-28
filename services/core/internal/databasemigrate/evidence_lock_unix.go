//go:build aix || darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package databasemigrate

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// validateEvidenceAttemptPermissions enforces the Unix/container evidence
// directory contract. Windows mode bits are not interpreted as ACLs; the
// Windows implementation deliberately accepts the platform's reported mode.
func validateEvidenceAttemptPermissions(mode os.FileMode) bool {
	return mode.Perm() == 0o700 && mode&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) == 0
}

func syncEvidenceDirectory(directory string) error {
	directoryHandle, err := os.Open(directory) // #nosec G304 -- directory is the validated private evidence attempt directory and is opened only for fsync.
	if err != nil {
		return err
	}
	defer directoryHandle.Close()
	return directoryHandle.Sync()
}

func acquireEvidenceAttemptLock(attemptDirectory string) (func(), error) {
	lockPath := filepath.Join(attemptDirectory, ".evidence.lock")
	lock, err := os.OpenFile(lockPath, os.O_RDWR|os.O_CREATE, 0o600) // #nosec G304 -- lockPath uses a fixed filename under the validated private attempt directory.
	if err != nil {
		return nil, err
	}
	if err := lock.Chmod(0o600); err != nil {
		_ = lock.Close()
		return nil, err
	}
	if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = lock.Close()
		if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN) {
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
		_ = unix.Flock(int(lock.Fd()), unix.LOCK_UN)
		_ = lock.Close()
	}
	return release, nil
}
