package mapview

// map_prefs_test.go — the Maps tab's default scale (0.18.0 W1.11, W4.3, FR-2.3),
// the nearby distance (W9.2 folded, FR-7.4), the layers the registry names
// (W1.11, W1.13, FR-9.3) and the cost warning (W1.14, FR-9.2).

import (
	"context"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// alertLayers is the registry as the app hands it today: one layer.
var alertLayers = []MapLayer{{Key: "alert", Label: "Alert areas", On: true}}

// TestTheDefaultScaleOpensTheMapAsChosen is 0.18.0 W4.3 (FR-2.3): the map opens at
// the chosen scale - the region, a state, a county - on every open, while the
// region's bound holds whatever is chosen.
func TestTheDefaultScaleOpensTheMapAsChosen(t *testing.T) {
	zoomAt := func(scale string) float64 {
		d := mapHost(t, hostConfig{MapScale: scale})
		d, _ = pressKey(d, "g")
		_, z := d.mapModel.mapPane.m.Centre()
		return z
	}
	region, state, county := zoomAt("region"), zoomAt("state"), zoomAt("county")
	if !(region < state && state < county) {
		t.Errorf("region %v, state %v, county %v: want each closer than the last", region, state, county)
	}
	if def := zoomAt(""); def != state {
		t.Errorf("an empty file opens at %v, want the state scale %v", def, state)
	}
	d := mapHost(t, hostConfig{MapScale: "county"})
	d, _ = pressKey(d, "g")
	d = pressCode(d, '-', "-")
	d, _ = pressKey(d, "g")
	d, _ = pressKey(d, "g")
	if _, z := d.mapModel.mapPane.m.Centre(); z != county {
		t.Errorf("reopened at %v, want the chosen scale %v again", z, county)
	}
}

// TestNearbyReadsInTheStationsUnits: the distance is named in the units the
// description speaks.
func TestNearbyReadsInTheStationsUnits(t *testing.T) {
	d := mapHost(t, hostConfig{}) // the default 15 km, as Settings opens on it
	d.units = render.UnitC
	if got := d.mapModel.nearbyLabel(d.mapEnv()); got != "15 km" {
		t.Errorf("in Celsius nearby reads %q, want 15 km", got)
	}
	d.units = render.UnitF
	if got := d.mapModel.nearbyLabel(d.mapEnv()); got != "9 miles (15 km)" {
		t.Errorf("in Fahrenheit nearby reads %q", got)
	}
	if k := mapNearbyByKm(7); k != mapNearbyDefaultKm {
		t.Errorf("a distance not on the list reads as %d, want the default", k)
	}
}

// TestTheNearbySettingReachesTheDescription is 0.18.0 W9.2's "nearby" test: an edge
// about 12 km off stops short of the place at the default - M1's 15 km, where
// the library's own 10 would say it lies to one side - and lies to one side
// at 5 km.
func TestTheNearbySettingReachesTheDescription(t *testing.T) {
	for _, c := range []struct {
		km   int
		want string
	}{{0, "Wind Warning in effect for nearby"}, {5, "Wind Warning in effect for the area it covers"}} {
		d := mapHost(t, hostConfig{ASCII: true, MapNearbyKm: c.km, Map: &Hooks{MapFeed: boxFeed(-117.25, -117.0, false)}})
		s := ttytest.PlacedSnap()
		s.Locations[0].Alerts = []snapshot.Alert{{ID: "w1", Event: "Wind Warning", Severity: "Severe", Expires: windExpires}}
		m, _ := d.Update(hostSnapshot{Snap: s})
		d = m
		d, _ = pressKey(d, "g")
		d = feedAndSettle(t, d)
		if out := unwrapped(windowText(d)); !strings.Contains(out, c.want) {
			t.Errorf("nearby %d km: want %q:\n%s", c.km, c.want, out)
		}
	}
}

// TestALayerSwitchedOffIsNotDrawn is 0.18.0 W1.11's layers (FR-9.1, R-9.2): a layer
// off draws none of its overlays - they are keyed by the layer's name - and
// the description says the layer is off rather than that nothing is there.
func TestALayerSwitchedOffIsNotDrawn(t *testing.T) {
	d := mapHost(t, hostConfig{MapLayers: alertLayers, MapLayerChoice: map[string]bool{"alert": false}, Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)}})
	calls := &[]string{}
	d.mapModel.mapPane.calls = calls
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	d = pressCode(d, 'A', "A") // the Description box, closed on open (0.18.0 D-87)
	for _, c := range *calls {
		if c == "Set" {
			t.Fatal("an overlay of a layer switched off was drawn")
		}
	}
	if text := ttytest.StripANSI(strings.Join(d.mapModel.mapBodyLines(d.mapEnv()), "\n")); !strings.Contains(text, "Alert areas are switched off") {
		t.Errorf("the description does not say the alert areas are off:\n%s", text)
	}
	on := mapHost(t, hostConfig{MapLayers: alertLayers, Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)}})
	on, _ = pressKey(on, "g")
	on = feedAndSettle(t, on)
	if len(on.mapModel.mapPane.given) != 1 {
		t.Errorf("with the layer on %d overlays are shown, want 1", len(on.mapModel.mapPane.given))
	}
}

// TestTheCostWarningsThresholds is 0.18.0 W1.14 (FR-9.2, D-43): at 2 MB and 40
// requests nothing is said; one byte or one request more and the station
// says so, in the HUM LEAD's words (D-82), the first sentence in bold.
func TestTheCostWarningsThresholds(t *testing.T) {
	for _, c := range []struct {
		cost MapCost
		want string
	}{
		{MapCost{Bytes: 1_000_000, Requests: 10}, ""},
		{MapCost{Bytes: 3_000_000, Requests: 25}, ""}, // 0.18.0 D-149's floor
		{MapCost{Bytes: 3_000_001, Requests: 25}, "Map may experience performance issues at this zoom level. Est. 3.0MB / 25 Requests | Adjust layers/zoom to improve experience."},
		{MapCost{Bytes: 2_200_000, Requests: 211}, "Map may experience performance issues at this zoom level. Est. 2.2MB / 211 Requests | Adjust layers/zoom to improve experience."},
	} {
		head, detail := costWarningParts(c.cost)
		if got := strings.TrimSpace(head + " " + detail); got != c.want {
			t.Errorf("%+v: got %q, want %q", c.cost, got, c.want)
		}
	}
}

// TestTheAlertLayersNotesGoWithIt: with the alert areas off, the notes that
// speak for them are not printed either.
func TestTheAlertLayersNotesGoWithIt(t *testing.T) {
	noted := func(ctx context.Context, ask MapAsk) MapFeed {
		f := boxFeed(-117.6, -117.1, true)(ctx, ask)
		f.Notes = []string{"Wind Warning is drawn from 2 of its 3 zones."}
		return f
	}
	d := mapHost(t, hostConfig{MapLayers: alertLayers, MapLayerChoice: map[string]bool{"alert": false}, Map: &Hooks{MapFeed: noted}})
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	if len(d.mapModel.mapPane.notes) != 0 || len(d.mapModel.mapPane.inMissing) != 0 {
		t.Errorf("with the alert areas off the window keeps notes %v and missing %v", d.mapModel.mapPane.notes, d.mapModel.mapPane.inMissing)
	}
}

// TestAnAlertInViewIsDescribedInFull: an alert the station does not hold -
// one of the view's (0.18.0 D-66) - is described with its own name and the time it
// ends, from the feed.
func TestAnAlertInViewIsDescribedInFull(t *testing.T) {
	feed := func(ctx context.Context, ask MapAsk) MapFeed {
		f := boxFeed(-117.6, -117.1, false)(ctx, ask)
		f.InView = []snapshot.Alert{{ID: "w1", Event: "Tornado Warning", Severity: "Extreme", Expires: windExpires}}
		return f
	}
	d := mapHost(t, hostConfig{ASCII: true, Map: &Hooks{MapFeed: feed}})
	s := ttytest.PlacedSnap()
	s.Locations[0].TZ = "America/Los_Angeles"
	m, _ := d.Update(hostSnapshot{Snap: s})
	d = m
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	out := unwrapped(windowText(d))
	if !strings.Contains(out, "Tornado Warning in effect for this area until") {
		t.Errorf("the alert in view is not described in full:\n%s", out)
	}
}

// TestTheWarningWaitsForTheOverlaysChosen is 0.18.0 D-149's floor: 3 MB or 25
// requests of the overlays chosen, and not before.
func TestTheWarningWaitsForTheOverlaysChosen(t *testing.T) {
	for c, want := range map[MapCost]bool{{Bytes: 2_900_000, Requests: 24}: false, {Bytes: 3_000_000, Requests: 25}: false,
		{Bytes: 3_000_001, Requests: 1}: true, {Bytes: 100, Requests: 26}: true} {
		if head, _ := costWarningParts(c); (head != "") != want {
			t.Errorf("%+v warns %v; want %v", c, head != "", want)
		}
	}
}

// TestTheCostWarningShowsBesideTheLayersAndOnTheMap: over the threshold, the
// words are under the map; that Settings' notices carry them too is
// TestSettingsWarnsOfTheLayersCost's (0.19.6 D-22).
func TestTheCostWarningShowsBesideTheLayersAndOnTheMap(t *testing.T) {
	cost := func(_ MapAsk, on func(string) bool) MapCost {
		if on("alert") {
			return MapCost{Bytes: 5_000_000, Requests: 515}
		}
		return MapCost{}
	}
	d := mapHost(t, hostConfig{MapLayers: alertLayers, Map: &Hooks{MapCost: cost, MapFeed: boxFeed(-117.6, -117.1, false)}})
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	if text := ttytest.StripANSI(strings.Join(d.mapModel.mapBodyLines(d.mapEnv()), "\n")); !strings.Contains(text, "Est. 5.0MB / 515 Requests") {
		t.Errorf("the map does not warn:\n%s", text)
	}
}

// TestTheEstimateIsAskedWhereItCanChange: Settings' asking it reaches the
// map's estimate, and so does the map's new data; that opening Settings asks
// it is TestOpeningSettingsAsksTheEstimate's (0.19.6 D-22).
func TestTheEstimateIsAskedWhereItCanChange(t *testing.T) {
	cost := func(ask MapAsk, _ func(string) bool) MapCost {
		s, n := ask.Snap, 0
		if s != nil && len(s.Locations) > 0 {
			n = len(s.Locations[0].Alerts)
		}
		return MapCost{Requests: 100 * n}
	}
	d := mapHost(t, hostConfig{MapLayers: alertLayers, Map: &Hooks{MapCost: cost, MapFeed: boxFeed(-117.6, -117.1, false)}})
	d.mapModel = d.mapModel.RefreshCost(d.mapEnv()) // Settings opened
	if d.mapModel.mapCost.Requests == 0 {
		t.Error("Settings' ask did not reach the estimate")
	}
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	was := d.mapModel.mapCost.Requests
	s := ttytest.PlacedSnap()
	s.Locations[0].Alerts = append(s.Locations[0].Alerts, snapshot.Alert{ID: "x"}, snapshot.Alert{ID: "y"})
	m, _ := d.Update(hostSnapshot{Snap: s})
	d = feedAndSettle(t, m)
	if d.mapModel.mapCost.Requests == was {
		t.Errorf("new data left the estimate at %d requests", was)
	}
}
