// Package filelock is the tools' exclusive lock on a file, the one the gate's
// tree lock and the gate oracle's record take: flock on Unix and LockFileEx on
// Windows, so the tools build and hold on every released platform (0.19.6
// D-116). A lock belongs to the open file it was taken on, and closing the file
// releases it.
package filelock

import "os"

// Lock takes f's lock, waiting while another open file holds it.
func Lock(f *os.File) error { return lock(f, true) }

// TryLock takes f's lock if no other open file holds it: false, with no error,
// when one does.
func TryLock(f *os.File) (bool, error) {
	err := lock(f, false)
	if held(err) {
		return false, nil
	}
	return err == nil, err
}

// Unlock lets f's lock go.
func Unlock(f *os.File) error { return unlock(f) }
