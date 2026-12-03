//go:build !windows

package deck

import (
	"fmt"
	"os"
)

// ownerOnlyHolds says why path is not private on Unix: its mode must be 0600
// (0.13.0 NFR-13; Windows' check is in private_windows_test.go, 0.19.6 D-120).
func ownerOnlyHolds(path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	if fi.Mode().Perm() != 0o600 {
		return fmt.Errorf("%s is %o, want 0600", path, fi.Mode().Perm())
	}
	return nil
}
