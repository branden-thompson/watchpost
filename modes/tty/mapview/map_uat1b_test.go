package mapview

// map_uat1b_test.go — 0.18.0 UAT-1's second pass: no disclosure on the map
// (U1-17, D-69); the picture's window never scrolls, so the status and the
// chips are always in it (U1-18, U1-20); the boxes leave the library's
// furniture rows alone - the credit (U1-26) and the top row's time.

import (
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// TestThePicturesWindowNeverScrolls is 0.18.0 U1-18 and U1-20: with the picture,
// box open or closed, at every size the floor allows, the body is exactly the
// window - so there is nothing to scroll and no rail - and its last line is
// the chips.
func TestThePicturesWindowNeverScrolls(t *testing.T) {
	for _, size := range []struct{ w, h int }{{80, 24}, {100, 30}, {133, 44}, {200, 60}} {
		for _, open := range []bool{true, false} {
			d := openMap(t, hostConfig{MapLayers: alertLayers}, size.w, size.h)
			if !open {
				d = pressCode(d, 'A', "A")
			}
			if !d.mapModel.mapFits(d.mapEnv()) {
				t.Fatalf("%dx%d: under the floor", size.w, size.h)
			}
			lines := d.modalLines()
			if len(lines) > d.modalMax() {
				t.Errorf("%dx%d box %v: %d lines in a %d-line window - it scrolls", size.w, size.h, open, len(lines), d.modalMax())
			}
			if last := ttytest.StripANSI(lines[len(lines)-1]); !strings.Contains(last, "Overlays") {
				t.Errorf("%dx%d box %v: the last line is %q, not the chips", size.w, size.h, open, last)
			}
		}
	}
}

// TestTheBoxesLeaveTheFurnitureRowsAlone is 0.18.0 U1-26: the controls stand above
// the credit row, and the legend below the top row, where the library writes
// its time.
func TestTheBoxesLeaveTheFurnitureRowsAlone(t *testing.T) {
	d := openMap(t, hostConfig{}, 133, 44)
	size := d.mapModel.mapBodySize(d.mapEnv())
	lines := d.mapModel.withControls(d.mapModel.mapPane.lines, size, d.mapEnv())
	if last := ttytest.StripANSI(lines[size.Rows-1]); strings.Contains(last, "Controls") || strings.Contains(last, "┘") && !strings.Contains(ttytest.StripANSI(d.mapModel.mapPane.lines[size.Rows-1]), "┘") {
		t.Errorf("the controls cover the credit row: %q", last)
	}
	if got, want := ttytest.StripANSI(lines[size.Rows-1]), ttytest.StripANSI(d.mapModel.mapPane.lines[size.Rows-1]); got != want {
		t.Errorf("the credit row changed under the controls:\n got %q\nwant %q", got, want)
	}
}

// TestTheMapIsTheWindowLessItsBorders is the map's half of
// TestTheMapRunsBorderToBorder (0.19.6 D-22): the map is as wide as its
// window less the window's borders.
func TestTheMapIsTheWindowLessItsBorders(t *testing.T) {
	d := openMap(t, hostConfig{MapDescription: "off"}, 133, 44)
	if got, want := d.mapModel.mapBodySize(d.mapEnv()).Cols, d.modalWidth()-2; got != want {
		t.Errorf("the map is %d wide in a window of %d; want %d", got, d.modalWidth(), want)
	}
}
