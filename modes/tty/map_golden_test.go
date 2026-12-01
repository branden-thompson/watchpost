package tty

// map_golden_test.go — 0.18.0 W2.8 (FR-8.5): the map window's goldens at 80,
// 120 and 133 columns, each carrying the width invariant.

import (
	"path/filepath"
	"testing"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// mapGolden checks a frame against its golden under testdata, re-captured
// with -update-golden, the package's own flag (0.19.6 A-33).
func mapGolden(t *testing.T, name, got string) {
	t.Helper()
	ttytest.CheckGolden(t, filepath.Join("testdata", name), got, *updateGolden)
}
