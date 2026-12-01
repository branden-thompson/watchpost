package mapview

// map_golden_test.go — 0.18.0 W2.8 (FR-8.5): the map window's goldens at 80,
// 120 and 133 columns, each carrying the width invariant.

import (
	"flag"
	"path/filepath"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// updateGolden re-captures the map's goldens; each package's flag is its
// own (0.19.6 A-33).
var updateGolden = flag.Bool("update-golden", false, "re-capture testdata/map-*.golden")

// mapGolden checks a frame against its golden under testdata, re-captured
// with -update-golden, the package's own flag (0.19.6 A-33).
func mapGolden(t *testing.T, name, got string) {
	t.Helper()
	ttytest.CheckGolden(t, filepath.Join("testdata", name), got, *updateGolden)
}

// TestTheLegendRowGolden is the rows under the map in Radar mode at 133
// columns, the legend first (0.19.6 B8, JN-3): a key added to a mode's legend
// row, or a row under the map moved, moves this golden.
func TestTheLegendRowGolden(t *testing.T) {
	var asked []string
	d := openRadarMap(t, "MRMS", &asked)
	rows := d.mapModel.scrubRows(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv())
	if len(rows) == 0 || !strings.Contains(ttytest.StripANSI(rows[0]), "RADAR LEGEND") {
		t.Fatalf("the rows under the map begin %q; want the radar's legend", ttytest.StripANSI(strings.Join(rows, "\n")))
	}
	mapGolden(t, "map-legend-radar.golden", strings.Join(rows, "\n"))
}
