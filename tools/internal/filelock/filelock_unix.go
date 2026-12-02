//go:build !windows

package filelock

import (
	"errors"
	"os"
	"syscall"
)

// lock is flock's exclusive lock, LOCK_NB unless it waits.
func lock(f *os.File, wait bool) error {
	how := syscall.LOCK_EX
	if !wait {
		how |= syscall.LOCK_NB
	}
	return syscall.Flock(int(f.Fd()), how)
}

// unlock is flock's LOCK_UN.
func unlock(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }

// held is whether a lock that did not wait failed because another holds it.
func held(err error) bool { return errors.Is(err, syscall.EWOULDBLOCK) }
