package mapview

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// menuOn opens the Overlays menu with its cursor on a row, by key.
func menuOn(t *testing.T, d host, key string) host {
	t.Helper()
	if !d.mapModel.mapPane.menuOn {
		d = pressMap(t, d, "O")
	}
	i := slices.IndexFunc(d.mapModel.overlayRows(d.mapEnv()), func(r overlayRow) bool { return r.key == key })
	if i < 0 {
		t.Fatalf("the menu has no %q row: %+v", key, d.mapModel.overlayRows(d.mapEnv()))
	}
	d.mapModel.mapPane.menuAt = i
	return d
}

// TestTheOverlaysMenuOffersThePropagationMode is 0.19.0 D-158: the tints carry a
// Radio Propagation row; space on it is P, and space on it chosen leaves
// for the weather mode it came from, as P does.
func TestTheOverlaysMenuOffersThePropagationMode(t *testing.T) {
	d := propDash(t, &seam{answer: PropagationResult{Err: errors.New("offline")}}, true)
	from := d.mapModel.mapMode(d.mapEnv())
	d = pressMap(t, menuOn(t, d, propagationRowKey), "space")
	if d.mapModel.mapMode(d.mapEnv()) != modePropagation || !d.mapModel.tintChosen(propagationRowKey, d.mapEnv()) {
		t.Fatalf("space on Radio Propagation gave mode %d, chosen %v", d.mapModel.mapMode(d.mapEnv()), d.mapModel.tintChosen(propagationRowKey, d.mapEnv()))
	}
	if r := d.mapModel.overlayRows(d.mapEnv())[d.mapModel.mapPane.menuAt]; r.key != propagationRowKey {
		t.Errorf("the cursor moved to %q", r.key)
	}
	if d = pressMap(t, menuOn(t, d, propagationRowKey), "space"); d.mapModel.mapMode(d.mapEnv()) != from {
		t.Errorf("space on the chosen row gave mode %d; want %d again", d.mapModel.mapMode(d.mapEnv()), from)
	}
}

// TestAWeatherTintLeavesThePropagationMode is 0.19.0 D-158: a weather tint chosen
// in the Propagation mode returns to the weather mode it came from with that
// tint drawn - chosen, never cleared, even when it was on before.
func TestAWeatherTintLeavesThePropagationMode(t *testing.T) {
	var asks []MapAsk
	d := openTempMap(t, false, &asks) // Forecast mode, temperature on
	ownHooks(&d).PropagationUpdate = (&seam{answer: PropagationResult{Err: errors.New("offline")}}).update
	d.mapModel.ackSeen = propAckVersion
	d = pressMap(t, d, "P")
	for _, c := range []struct{ key string }{{TemperatureLayer}, {UVLayer}} {
		e := pressMap(t, menuOn(t, d, c.key), "space")
		if e.mapModel.mapMode(e.mapEnv()) != modeForecast || !e.mapModel.tintChosen(c.key, e.mapEnv()) {
			t.Errorf("%s from the Propagation mode gave mode %d, chosen %v; want Forecast with it drawn", c.key, e.mapModel.mapMode(e.mapEnv()), e.mapModel.tintChosen(c.key, e.mapEnv()))
		}
	}
}

// TestTheMenuInThePropagationModeShowsTintsAndDetail is 0.19.0 D-159: in the
// Propagation mode the menu is the tints and MAP DETAILS; the weather groups
// return in the weather modes, their ticks kept.
func TestTheMenuInThePropagationModeShowsTintsAndDetail(t *testing.T) {
	d := screenDash(t, "with", false)
	d.mapModel.ackSeen = propAckVersion
	weather, choice := len(d.mapModel.overlayRows(d.mapEnv())), d.mapModel.mapLayerChoice
	d = pressMap(t, d, "P")
	for _, r := range d.mapModel.overlayRows(d.mapEnv()) {
		if r.kind != menuRadio && r.kind != menuPreset && r.kind != menuDetail {
			t.Errorf("the Propagation mode's menu has a %d row, %q", r.kind, r.key)
		}
	}
	if d = pressMap(t, d, "P"); len(d.mapModel.overlayRows(d.mapEnv())) != weather || d.mapModel.mapLayerChoice != choice {
		t.Errorf("back in the weather mode the menu has %d rows of %d, choices %q of %q", len(d.mapModel.overlayRows(d.mapEnv())), weather, d.mapModel.mapLayerChoice, choice)
	}
}

// TestThePropagationRowIsTheFourthOverlay is 0.19.0 D-161 and D-162: in both modes
// the menu has one OVERLAYS heading and one MAP DETAIL heading, and Radio
// Propagation is the OVERLAYS group's fourth row, after the three tints.
func TestThePropagationRowIsTheFourthOverlay(t *testing.T) {
	d := screenDash(t, "with", false)
	ownHooks(&d).PropagationUpdate = (&seam{answer: PropagationResult{Err: errors.New("offline")}}).update
	d.mapModel.ackSeen = propAckVersion
	for _, mode := range []string{"weather", "propagation"} {
		if mode == "propagation" {
			d = pressMap(t, d, "P")
		}
		var lines []string
		for _, l := range d.mapModel.overlaysBox(d.mapEnv()) {
			lines = append(lines, strings.Trim(ttytest.StripANSI(l), "│ "))
		}
		if n := strings.Count(strings.Join(lines, "\n"), "\nMAP DETAIL\n"); n != 1 {
			t.Errorf("%s: %d MAP DETAIL headings; want one:\n%s", mode, n, strings.Join(lines, "\n"))
		}
		at := slices.Index(lines, "OVERLAYS")
		if at < 0 || at+4 >= len(lines) || !strings.HasSuffix(lines[at+4], "Radio Propagation") || !strings.HasSuffix(lines[at+3], "Air Quality") {
			t.Errorf("%s: Radio Propagation is not the fourth row under OVERLAYS:\n%s", mode, strings.Join(lines, "\n"))
		}
		if n := strings.Count(strings.Join(lines, "\n"), "\nOVERLAYS\n"); n != 1 {
			t.Errorf("%s: %d OVERLAYS headings; want one", mode, n)
		}
	}
}
