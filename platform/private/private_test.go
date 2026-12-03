package private

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestAFileIsLeftItsUsersAlone: OwnerOnly leaves a file private on its
// platform, its mode 0600 on Unix and on Windows a protected DACL for the
// user alone (0.19.6 D-120), and refuses no path on every platform.
func TestAFileIsLeftItsUsersAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seen.json")
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := OwnerOnly(path); err != nil {
		t.Fatalf("OwnerOnly: %v", err)
	}
	if err := ownerOnlyHolds(path); err != nil {
		t.Errorf("after OwnerOnly on %s: %v", runtime.GOOS, err)
	}
	if err := OwnerOnly(""); !errors.Is(err, errNoPath) {
		t.Errorf("no path: %v; refused", err)
	}
}
