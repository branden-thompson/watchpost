package mapview

// map_night_test.go — 0.19.0 D-199: Day / night, a map detail option in the
// weather modes, one night overlay the map works out for every mode.

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// TestDayNightIsAMapDetailOption is 0.19.0 D-199: off by default in the weather
// modes; switched on from the Overlays menu, the night is handed in for the
// moment shown, held by the library and said; in Radar mode it follows the
// clock; it stays on as the detail level changes, leaves the level its own,
// and goes when switched off.
func TestDayNightIsAMapDetailOption(t *testing.T) {
	d := menuMap(t)
	if d.mapModel.detailOn(nightDetailKey) || len(d.mapModel.mapPane.nightGiven) != 0 || slices.Contains(d.mapModel.mapPane.m.Overlays(), mapNightID) {
		t.Fatal("Day / night is on, or the night drawn, before it was switched on")
	}
	level := d.mapModel.detailLevelShown()
	d = menuKey(t, at(t, d, nightDetailKey), "space")
	night, ok := d.mapModel.mapPane.nightGiven[mapNightID]
	if want, _ := d.mapModel.nightWanted(d.mapEnv()); !d.mapModel.detailOn(nightDetailKey) || !ok || !night.Valid.Equal(want) {
		t.Fatalf("switched on, the night handed in is %v (%v); the moment shown's, %v", night.Valid, ok, want)
	}
	if !slices.Contains(d.mapModel.mapPane.m.Overlays(), mapNightID) {
		t.Error("the library does not hold the night")
	}
	if !strings.Contains(strings.Join(d.mapModel.describeLinesAll(d.mapEnv()), " "), "The night side is shaded and its edge dotted") {
		t.Error("the words do not say the night")
	}
	if d.mapModel.detailLevelShown() != level {
		t.Errorf("Day / night on makes the level read %q; it is no level's", d.mapModel.detailLevelShown())
	}
	d.mapModel.mapPane.menuOn = false
	if d = pressMap(t, d, "R"); d.mapModel.mapMode(d.mapEnv()) != modeRadar {
		t.Fatal("control: R did not enter Radar mode")
	}
	if !d.mapModel.mapPane.nightGiven[mapNightID].Valid.Equal(d.now().UTC().Truncate(nightStep)) {
		t.Error("in Radar mode the night is not the clock's")
	}
	later := d.now().Add(2 * nightStep)
	d.now = func() time.Time { return later }
	m, _ := d.Update(hostIdle{})
	if d = m; !d.mapModel.mapPane.nightGiven[mapNightID].Valid.Equal(later.UTC().Truncate(nightStep)) {
		t.Error("the night does not follow the clock in Radar mode")
	}
	if d.mapModel = d.mapModel.cycleDetailLevel(true, d.mapEnv()); !d.mapModel.detailOn(nightDetailKey) || len(d.mapModel.mapPane.nightGiven) != 1 {
		t.Error("a new detail level turned Day / night off")
	}
	d = menuKey(t, at(t, d, nightDetailKey), "space")
	if len(d.mapModel.mapPane.nightGiven) != 0 || slices.Contains(d.mapModel.mapPane.m.Overlays(), mapNightID) {
		t.Error("switched off, the night is still drawn")
	}
}

// TestTheNightIsForTheStepShown is 0.19.0 D-199 in Forecast mode: the night is for
// the middle of the step shown, not the clock.
func TestTheNightIsForTheStepShown(t *testing.T) {
	var asks []MapAsk
	d := openTempMap(t, false, &asks)
	if d.mapModel.mapMode(d.mapEnv()) != modeForecast {
		t.Fatal("control: the map is not in Forecast mode")
	}
	d.mapModel.mapDetailChoice = layerChoiceKey(map[string]bool{nightDetailKey: true})
	steps := d.mapModel.forecastSteps(d.mapEnv())
	if len(steps) < 2 {
		t.Fatal("control: one step only")
	}
	d.mapModel.mapPane.fcStep = 1
	sp := steps[1].Span
	at, on := d.mapModel.nightWanted(d.mapEnv())
	if want := sp.From.Add(sp.Until.Sub(sp.From) / 2).UTC().Truncate(nightStep); !on || !at.Equal(want) {
		t.Errorf("the night is for %v (%v); the step shown's middle is %v", at, on, want)
	}
}

// TestThePropagationModeAlwaysDrawsTheNight is 0.19.0 D-174 kept by D-199: the
// Propagation mode draws the night whatever the switch, and its menu offers
// no switch for it.
func TestThePropagationModeAlwaysDrawsTheNight(t *testing.T) {
	d, _ := drawnDash(t)
	if d.mapModel.detailOn(nightDetailKey) || len(d.mapModel.mapPane.nightGiven) != 1 {
		t.Fatalf("the Propagation mode draws %d nights with Day / night off; one", len(d.mapModel.mapPane.nightGiven))
	}
	for _, r := range d.mapModel.overlayRows(d.mapEnv()) {
		if r.key == nightDetailKey {
			t.Error("the Propagation mode's menu offers a Day / night switch: it is always drawn there")
		}
	}
}

// TestTheTerminatorIsDrawnForTheFieldsTime is 0.19.0 W3.1 (D-174): in the
// Propagation mode the night is drawn for the field's own time, not the
// clock's, however long the field is held; an hour ahead, for the middle of
// that hour.
func TestTheTerminatorIsDrawnForTheFieldsTime(t *testing.T) {
	d, _ := drawnDash(t)
	later := drawnAt.Add(50 * time.Minute)
	d.now = func() time.Time { return later }
	m, _ := d.Update(hostIdle{})
	d = m
	if got := d.mapModel.mapPane.nightGiven[mapNightID].Valid; !got.Equal(drawnAt.Truncate(nightStep)) {
		t.Errorf("a field made at %v, the clock at %v: the night is drawn for %v", drawnAt, later, got)
	}
	next := drawnAt.Add(40 * time.Minute)
	m, _ = d.Update(propUpdatedMsg{gen: d.mapModel.mapPane.propGen, res: PropagationResult{Snapshot: ttytest.PropSnapAt(next, 18)}})
	if d = m; !d.mapModel.mapPane.nightGiven[mapNightID].Valid.Equal(next) {
		t.Errorf("a field made at %v: the night is drawn for %v", next, d.mapModel.mapPane.nightGiven[mapNightID].Valid)
	}
	d = stepAhead(t, d, "shift+right")
	if got, want := d.mapModel.mapPane.nightGiven[mapNightID].Valid, next.Add(time.Hour).Truncate(time.Hour); !got.Equal(want) { // the hour shown starts on the hour (go-ionomaps A-23)
		t.Errorf("an hour ahead the night is drawn for %v; the start of the hour, %v, the moment its field and words are for", got, want)
	}
}

// TestALayerAddsItsSentence is 0.19.0 FR-3.3 (AX-C, N-9): a layer's sentence is
// said in each of the four cases the alerts' words return early from - the
// alerts switched off, the alerts never asked, the selected place out of
// view, and no selected place at all.
func TestALayerAddsItsSentence(t *testing.T) {
	on := menuKey(t, at(t, menuMap(t), nightDetailKey), "space")
	on.mapModel.mapPane.menuOn = false
	const night = "The night side is shaded and its edge dotted"
	says := func(d host) bool {
		return strings.Contains(strings.Join(d.mapModel.describeLinesAll(d.mapEnv()), " "), night)
	}
	if !says(on) {
		t.Fatal("control: the night is not said with everything in place")
	}
	off := on
	off.cfg.MapLayers = slices.Clone(on.cfg.MapLayers)
	for i := range off.cfg.MapLayers {
		if off.cfg.MapLayers[i].Key == AlertLayer {
			off.cfg.MapLayers[i].On = false
		}
	}
	off.mapModel.mapLayerChoice = ""
	unasked := on
	unasked.mapModel.mapPane.lanes[laneAlerts] = feedLane{} // an array: the copy is its own
	away := on
	for range 12 {
		away = pressMap(t, away, "right")
	}
	nowhere := on
	nowhere.selected = 1 << 20
	for _, c := range []struct {
		name    string
		d       host
		control func(host) bool
	}{
		{"the alerts switched off", off, func(d host) bool {
			return slices.Contains(d.mapModel.describeLinesAll(d.mapEnv()), alertLayerOffText)
		}},
		{"the alerts never asked", unasked, func(d host) bool {
			return slices.Contains(d.mapModel.describeLinesAll(d.mapEnv()), mapAlertsLoadingText)
		}},
		{"the place out of view", away, func(d host) bool {
			loc := d.mapModel.mapPlace(d.mapEnv())
			return loc != nil && !d.mapModel.viewBox(d.mapModel.mapBodySize(d.mapEnv())).Contains(loc.Lat, loc.Lon)
		}},
		{"no selected place", nowhere, func(d host) bool { return d.mapModel.mapPlace(d.mapEnv()) == nil }},
	} {
		if !c.control(c.d) {
			t.Errorf("%s: control: the case is not in force", c.name)
			continue
		}
		if !says(c.d) {
			t.Errorf("%s: the night's sentence is not said: %q", c.name, c.d.mapModel.describeLinesAll(c.d.mapEnv()))
		}
	}
}
