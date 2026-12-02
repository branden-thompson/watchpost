package filelock

import (
	"os"
	"path/filepath"
	"testing"
)

// TestASecondOpenWaitsForTheFirst is 0.19.6 D-116's lock on each platform: a
// file locked through one open file cannot be locked through another until
// the first lets it go, and is free again after. Seen failing with TryLock
// reporting every lock as taken.
func TestASecondOpenWaitsForTheFirst(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	open := func() *os.File {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() }) // the test's own file; closing releases any lock left
		return f
	}
	first, second := open(), open()
	if err := Lock(first); err != nil {
		t.Fatal(err)
	}
	if ok, err := TryLock(second); ok || err != nil {
		t.Fatalf("the second open took a held lock (%v, %v); want it refused", ok, err)
	}
	if err := Unlock(first); err != nil {
		t.Fatal(err)
	}
	if ok, err := TryLock(second); !ok || err != nil {
		t.Fatalf("the second open could not take a free lock (%v, %v)", ok, err)
	}
}
