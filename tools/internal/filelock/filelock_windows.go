//go:build windows

package filelock

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// lock is LockFileEx's exclusive lock on the file's first byte,
// LOCKFILE_FAIL_IMMEDIATELY unless it waits.
func lock(f *os.File, wait bool) error {
	how := uint32(windows.LOCKFILE_EXCLUSIVE_LOCK)
	if !wait {
		how |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	return windows.LockFileEx(windows.Handle(f.Fd()), how, 0, 1, 0, new(windows.Overlapped))
}

// unlock is UnlockFileEx on the byte lock took.
func unlock(f *os.File) error {
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, new(windows.Overlapped))
}

// held is whether a lock that did not wait failed because another holds it.
func held(err error) bool { return errors.Is(err, windows.ERROR_LOCK_VIOLATION) }
