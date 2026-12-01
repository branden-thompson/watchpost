package mapview

// map_station_test.go — 0.19.0 W7 (FR-2.1, FR-2.3, FR-2.4; D-195, D-196):
// the Broadcaster's map, by the UI mode's map role - on the station, its
// service area always drawn, its tower marked, no place keys, its words.

import (
	"math"
	"slices"
	"strings"
	"testing"

	tuimaps "github.com/branden-thompson/go-tuimaps"
	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	"github.com/branden-thompson/watchpost/platform/term"
	"github.com/branden-thompson/watchpost/platform/units"
)

// bonsall is the station's transmitter in these tests: inland of the
// selected place, Oceanside, so the two are told apart.
var bonsall = snapshot.LocationRef{Label: "Bonsall, CA", Lat: 33.28, Lon: -117.23}

// stationMap is the map opened on the Broadcaster, the transmitter and a
// 100-mile service radius set unless the config sets its own.
func stationMap(t *testing.T, cfg hostConfig) host {
	t.Helper()
	if cfg.Transmitter == nil {
		tx := bonsall
		cfg.Transmitter = &tx
	}
	if cfg.ServiceRadiusMi == 0 {
		cfg.ServiceRadiusMi = 100
	}
	d := mapHost(t, cfg)
	d.surface = frame.SurfaceBroadcaster
	d, _ = pressKey(d, "g")
	return feedAndSettle(t, d)
}

// near reports whether the map's centre is within a hundredth of a degree of
// a place.
func near(d host, lat, lon float64) bool {
	c, _ := d.mapModel.mapPane.m.Centre()
	return math.Abs(c.Lat-lat) < 0.01 && math.Abs(c.Lon-lon) < 0.01
}

// serviceArea checks the service area and the tower are handed in: a zone of
// the service radius around the station, held by the library, the tower
// marked.
func serviceArea(t *testing.T, mode string, d host, lat, lon, mi float64) {
	t.Helper()
	o, ok := d.mapModel.mapPane.zoneGiven[serviceAreaID]
	if !ok || len(o.Features) != 1 {
		t.Fatalf("%s: no service area handed in", mode)
	}
	if f := o.Features[0]; f.Kind != tuimaps.Circle || f.Role != tuimaps.Zone || f.RadiusKm != mi*units.KmPerMile || f.Centre != (tuimaps.LonLat{Lon: lon, Lat: lat}) {
		t.Errorf("%s: the service area is %+v; a zone of %.0f mi around the tower", mode, f, mi)
	}
	if !slices.Contains(d.mapModel.mapPane.m.Overlays(), serviceAreaID) {
		t.Errorf("%s: the library does not hold the service area", mode)
	}
	if !slices.ContainsFunc(d.mapModel.mapPane.m.Places(), func(p tuimaps.Place) bool { return p.ID == towerPlaceID }) {
		t.Errorf("%s: the tower is not marked", mode)
	}
}

// TestTheServiceAreaIsSaid is 0.19.0 FR-2.4 (D-195, FR-3.1): without the picture the
// words say the circle is the station's service area, its radius and its
// tower - not its colour, which the map draws only where it draws colour
// (AX-12); Observer's say nothing of one.
func TestTheServiceAreaIsSaid(t *testing.T) {
	words := strings.Join(MapModel.describeLinesAll(envOf(stationMap(t, hostConfig{}))), " ")
	if !strings.Contains(words, "The circle around Bonsall, CA is the station's service area: ") || strings.Contains(words, "red") {
		t.Errorf("the words do not say the service area: %q", words)
	}
	if obs := strings.Join(MapModel.describeLinesAll(envOf(openMap(t, hostConfig{ServiceRadiusMi: 100}, 133, 44))), " "); strings.Contains(obs, "service area") {
		t.Errorf("Observer's words speak of a service area: %q", obs)
	}
}

// TestTheNearVerticalAnswersUseTheServiceRadius is 0.19.0 FR-2.3 (D-195): on the
// Broadcaster the near-vertical answers are to the service radius, said so;
// on Observer to the Setting's, NVIS's.
func TestTheNearVerticalAnswersUseTheServiceRadius(t *testing.T) {
	d := stationDash(t)
	tx := bonsall
	d.cfg.Transmitter, d.cfg.ServiceRadiusMi = &tx, 100
	d = workChart(t, withModel(d, d.mapModel.renderMap(d.mapEnv())))
	if k := d.mapModel.mapPane.propChart.key.radiusKm; k != 161 {
		t.Errorf("the Broadcaster's chart answers to %.0f km; the service radius is 161", k)
	}
	if block := strings.Join(d.mapModel.propBlock(d.mapModel.scrubW(d.mapEnv()), d.mapEnv()), "\n"); !strings.Contains(ttytest.StripANSI(block), "Local, to ~161 km (service area): ") {
		t.Errorf("the block does not say the service radius:\n%s", ttytest.StripANSI(block))
	}
	chart := chartDash(t)
	if block := ttytest.StripANSI(strings.Join(chart.mapModel.propBlock(80, chart.mapEnv()), "\n")); !strings.Contains(block, "km (NVIS): ") {
		t.Errorf("Observer's block does not answer to the NVIS radius:\n%s", block)
	}
}

// TestTheStationIsTheWatchlistsOwnRecord is 0.19.0 D-195: a transmitter at a
// watched place is that place's own record, so its alerts and conditions
// come with it; one elsewhere is the place Settings gave.
func TestTheStationIsTheWatchlistsOwnRecord(t *testing.T) {
	d := mapHost(t, hostConfig{})
	d.surface = frame.SurfaceBroadcaster
	own := d.snap.Locations[0]
	d.cfg.Transmitter = &snapshot.LocationRef{Label: "the station", Lat: own.Lat, Lon: own.Lon}
	if got := d.mapModel.stationPlace(d.mapEnv()); got != &d.snap.Locations[0] || d.mapModel.noTransmitter(d.mapEnv()) {
		t.Errorf("a transmitter at %s is %+v, not the watchlist's record", own.Label, got)
	}
	tx := bonsall
	d.cfg.Transmitter = &tx
	if got := d.mapModel.stationPlace(d.mapEnv()); got == nil || got.Label != bonsall.Label || d.mapModel.noTransmitter(d.mapEnv()) {
		t.Errorf("a transmitter elsewhere is %+v; the place Settings gave", got)
	}
	d.cfg.Transmitter = nil
	if got := d.mapModel.stationPlace(d.mapEnv()); got != d.selectedLocation() || !d.mapModel.noTransmitter(d.mapEnv()) {
		t.Errorf("with no transmitter the station is %+v; the selected place, standing in", got)
	}
}

// TestTheServiceAreaIsAlwaysDrawn is 0.19.0 FR-2.1 (D-195): on the Broadcaster the
// service area and the tower are drawn in Radar mode, in Forecast mode and in
// the Propagation mode, and follow a new radius saved in Settings; Observer's
// map has neither. That Settings' save reaches the open map is
// TestASavedRadiusReachesTheOpenMap's (0.19.6 D-22).
func TestTheServiceAreaIsAlwaysDrawn(t *testing.T) {
	d := stationMap(t, hostConfig{})
	serviceArea(t, "radar", d, bonsall.Lat, bonsall.Lon, 100)
	serviceArea(t, "forecast", pressMap(t, d, "R"), bonsall.Lat, bonsall.Lon, 100)
	prop := chartDash(t) // the Propagation mode, opened on Observer, then swapped to the console
	tx := bonsall
	prop.cfg.Transmitter, prop.cfg.ServiceRadiusMi, prop.surface = &tx, 100, frame.SurfaceBroadcaster
	prop.mapModel = prop.mapModel.renderMap(prop.mapEnv())
	serviceArea(t, "propagation", prop, bonsall.Lat, bonsall.Lon, 100)
	if !near(prop, bonsall.Lat, bonsall.Lon) {
		t.Error("a swap to the console with the map open leaves the map off the station")
	}
	d.cfg.ServiceRadiusMi = 60 // saved in Settings
	d.mapModel = d.mapModel.StationMoved(d.mapEnv())
	serviceArea(t, "saved", d, bonsall.Lat, bonsall.Lon, 60)
	obs := openMap(t, hostConfig{ServiceRadiusMi: 100}, 133, 44)
	if len(obs.mapModel.mapPane.zoneGiven) != 0 || slices.ContainsFunc(obs.mapModel.mapPane.m.Places(), func(p tuimaps.Place) bool { return p.ID == towerPlaceID }) {
		t.Error("Observer's map draws the station's service area or tower")
	}
}

// TestTheBroadcastersMapOffersNoPlaceKeys is 0.19.0 FR-2.4 (D-195): on the
// Broadcaster [ and ] do not move the map off the station, the controls box
// says what the red ring is in their place and the keys Help lists leave them
// out; Observer's map steps through its places. That Help draws so is
// TestTheBroadcastersHelpListsNoPlaceKeys's (0.19.6 D-22).
func TestTheBroadcastersMapOffersNoPlaceKeys(t *testing.T) {
	two := ttytest.PlacedSnap()
	two.Locations = append(two.Locations, snapshot.Location{Label: "Escondido, CA", Zip: "92025", Lat: 33.12, Lon: -117.09})
	open := func(surface frame.Surface) host {
		tx := bonsall
		d := mapHost(t, hostConfig{Transmitter: &tx, ServiceRadiusMi: 100})
		d, _ = d.Update(hostSnapshot{Snap: two})
		d.surface = surface
		d, _ = pressKey(d, "g")
		return feedAndSettle(t, d)
	}
	bc := open(frame.SurfaceBroadcaster)
	moved := pressMap(t, bc, "]")
	if moved.selected != bc.selected || !near(moved, bonsall.Lat, bonsall.Lon) {
		t.Error("] on the Broadcaster's map moved it off the station")
	}
	if box := ttytest.StripANSI(strings.Join(bc.mapModel.controlsBox(bc.mapEnv()), "\n")); strings.Contains(box, "place") || !strings.Contains(box, "red: service") {
		t.Errorf("the Broadcaster's controls box offers the place keys, or does not say the red ring:\n%s", box)
	}
	keys := term.KeyMap{}
	bc.mapModel.KeysInto(keys, bc.mapEnv()) // the keys Help lists on the Broadcaster (0.19.0 D-195)
	for _, r := range MapHelpRows(keys, false) {
		if r.Keys == "" && r.Help == "" {
			t.Error("the Broadcaster's Help lists an empty row for keys it does not bind")
		}
		if strings.Contains(r.Help, "Next Location") {
			t.Errorf("the Broadcaster's Help lists the place keys: %+v", r)
		}
	}
	obs := open(frame.SurfaceObserver)
	if stepped := pressMap(t, obs, "]"); stepped.selected == obs.selected {
		t.Error("control: ] on Observer's map does not step to the next place, so this proves nothing")
	}
	if box := ttytest.StripANSI(strings.Join(obs.mapModel.controlsBox(obs.mapEnv()), "\n")); !strings.Contains(box, "place") {
		t.Errorf("Observer's controls box does not offer the place keys:\n%s", box)
	}
}

// TestInsteadOfTheMapIsShared is 0.19.0 FR-2.3 (D-121): the description's Setting
// is drawn and applied on the console as on Observer: "Instead of the map"
// chosen there gives the console's map the words in its place. That the
// Setting is drawn on the console is TestTheDescriptionSettingIsOnTheConsole's
// (0.19.6 D-22).
func TestInsteadOfTheMapIsShared(t *testing.T) {
	d := stationMap(t, hostConfig{MapDescription: "instead"})
	if d.mapModel.mapDesc != mapDescInstead {
		t.Fatalf("the console's map does not hold the shared Setting: %v", d.mapModel.mapDesc)
	}
	if d.mapModel.mapPicture(d.mapEnv()) {
		t.Error("with \"Instead of the map\" chosen the console's map still draws its picture")
	}
}
