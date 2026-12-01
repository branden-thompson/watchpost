package mapview

// map_legend_test.go — 0.18.0 W1.17 (the legend, D-44), W1.12 (the exposure
// disclosure, FR-9.4) and W3.8 (the clear path, FR-3.9) in the window.

import (
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

func legendDash(t *testing.T, cfg hostConfig) host {
	t.Helper()
	hooks := Hooks{}
	if cfg.Map != nil {
		hooks = *cfg.Map
	}
	hooks.MapFeed = boxFeed(-117.6, -117.1, false)
	cfg.Map = &hooks
	cfg.MapDescription = "off"
	d := mapHost(t, cfg)
	d, _ = pressKey(d, "g")
	return feedAndSettle(t, d)
}

// TestTheLegendBoxIsRetired is 0.18.0 D-103: the map says everything the legend
// box did - the colour rows under it, the severity digits on the outlines -
// so the box is gone: no chip, no Help row. L, freed by it, is the
// Propagation mode's layer now (0.19.0 D-155).
func TestTheLegendBoxIsRetired(t *testing.T) {
	d := openMap(t, hostConfig{}, 133, 44)
	if act, bound := d.mapModel.mapKeys.Lookup("L"); bound && act != actMapLayer {
		t.Errorf("L is bound to %s in the map window; it is the Propagation layer's (D-155)", act)
	}
	if strings.Contains(ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())), "Legend") {
		t.Error("the chips still offer the legend")
	}
	for _, r := range MapHelpRows(d.mapModel.mapKeys, false) {
		if strings.Contains(r.Help, "Legend") {
			t.Errorf("Help still lists %q", r.Help)
		}
	}
}

// TestClearMapDataEmptiesTheLiveMapAndAsksTheApp is 0.18.0 W3.8 with W9.5 folded:
// the action purges the window's live map through the library and asks the
// app for everything else, then says what went. That Settings' row runs it
// and shows what it says is TestClearMapDataIsSettingsAndSaysWhatWent's
// (0.19.6 D-83).
func TestClearMapDataEmptiesTheLiveMapAndAsksTheApp(t *testing.T) {
	asked := 0
	d := legendDash(t, hostConfig{Map: &Hooks{ClearMapData: func() MapCleared { asked++; return MapCleared{Files: 7, Zones: 3} }}})
	calls := &[]string{}
	d.mapModel.mapPane.calls = calls
	d, _ = pressKey(d, "esc")
	mm, cmd, w := d.mapModel.ClearData()
	if cmd == nil {
		t.Fatal("Clear map data asked nothing of the app")
	}
	d = d.withMap(mm, w)
	if !strings.Contains(strings.Join(*calls, " "), "Purge") {
		t.Errorf("the live map was not purged: %v", *calls)
	}
	d, _ = d.Update(cmd())
	if asked != 1 {
		t.Errorf("the app was asked %d times", asked)
	}
	if !strings.Contains(d.note, "Cleared: 7 tile files and 3 zone outlines") {
		t.Errorf("the map does not say what clearing removed (D-237): %q", d.note)
	}
}
