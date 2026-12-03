//go:build !windows

package private

// OwnerOnly is a file's privacy on Unix: the mode it was written with, 0600,
// so there is nothing more to set (Windows' is in private_windows.go).
func OwnerOnly(path string) error {
	if path == "" {
		return errNoPath
	}
	return nil
}
