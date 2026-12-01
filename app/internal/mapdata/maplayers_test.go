package mapdata

// maplayers_test.go — 0.18.0 W1.13 (FR-9.3, FR-3.8): the map's registry of
// layers and sources, and W1.14's estimate (FR-9.2) read from it.

import (
	"github.com/branden-thompson/watchpost/platform/httpx"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/branden-thompson/watchpost/domains/radar"
	"github.com/branden-thompson/watchpost/domains/temperature"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/geo"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// withLayer registers a layer for one test and takes it off after.
func withLayer(t *testing.T, l mapLayer) {
	t.Helper()
	was := len(mapLayers)
	registerMapLayer(l)
	t.Cleanup(func() { mapLayers = mapLayers[:was] })
}

// TestAFakeLayerPlugsInWithoutEditingTheOthers is 0.18.0 W1.13's architectural test
// (0.18.0 FR-9.3): a layer that registers itself reaches the window's Settings and
// the estimate, and nothing else was edited to let it in.
func TestAFakeLayerPlugsInWithoutEditingTheOthers(t *testing.T) {
	withLayer(t, mapLayer{key: "fake", label: "Fake layer", on: true,
		cost: func(mapInputs) (int64, int) { return 1_500_000, 30 }})
	cfg := filledBy(&Feeds{mu: &sync.Mutex{}}, config.Config{})
	var keys []string
	for _, l := range cfg.MapLayers {
		keys = append(keys, l.Key)
	}
	if strings.Join(keys, ",") != "alert,fire,buoys,tides,quake,radar,rain,temperature,feels,wind,uv,air,waves,fake" {
		t.Fatalf("the window is handed layers %v, want alert, fire, buoys, tides, quake, radar, rain, temperature, feels, wind, uv, air, waves, then fake", keys)
	}
	all := func(string) bool { return true }
	with := cfg.Map.MapCost(mapview.MapAsk{Snap: &snapshot.Snapshot{}}, all)
	if with.Bytes != 1_500_000 || with.Requests != 30 {
		t.Errorf("the fake layer's cost is not in the estimate: %+v", with)
	}
	if off := cfg.Map.MapCost(mapview.MapAsk{Snap: &snapshot.Snapshot{}}, func(k string) bool { return k != "fake" }); off.Requests != 0 {
		t.Errorf("a layer switched off is still counted: %+v", off)
	}
}

// TestALayerKeyIsRegisteredOnce: two members may not share a key, which is
// what the window switches overlays by.
func TestALayerKeyIsRegisteredOnce(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a second layer called alert was registered")
		}
	}()
	withLayer(t, mapLayer{key: alertLayerKey, label: "Again"})
}

// TestEveryRegisteredSourceIsOnTheClosedList is 0.18.0 FR-3.8 against the registry:
// the sources that registered are exactly the closed list's hosts.
func TestEveryRegisteredSourceIsOnTheClosedList(t *testing.T) {
	closed := map[string]bool{"tiles.openfreemap.org": true, "mesonet.agron.iastate.edu": true, "opengeo.ncep.noaa.gov": true, // 0.18.0 FR-3.8's table
		"graphical.weather.gov": true, "api.open-meteo.com": true, // 0.18.0 D-93: the temperature's two
		"marine-api.open-meteo.com": true,                            // 0.18.0 D-125: the waves beyond NDFD
		"services3.arcgis.com":      true, "www.ospo.noaa.gov": true, // 0.18.0 D-121: fire
		"earthquake.usgs.gov": true,                                        // 0.18.0 D-122: quakes
		"www.ndbc.noaa.gov":   true, "api.tidesandcurrents.noaa.gov": true, // 0.18.0 D-127, D-128: the sea's stations
		"files.airnowtech.org": true,                                 // 0.18.0 D-138: air quality
		"data.epa.gov":         true,                                 // 0.18.0 D-167: UV's cold start
		"api.weather.gov":      true,                                 // the alerts and zones, already the app's
		"lgdc.uml.edu":         true, "services.swpc.noaa.gov": true} // 0.19.0 FR-4.3, D-113: the Propagation mode's, go-ionomaps' own hosts
	if len(mapSources) == 0 {
		t.Fatal("no source registered")
	}
	for _, s := range mapSources {
		if !closed[httpx.HostOf(s.address)] {
			t.Errorf("%s (%s) registered and is not on the closed list", s.name, s.address)
		}
	}
	for name, base := range radar.Hosts() { // W8: the radar's sources, held to the same table
		if !closed[httpx.HostOf(base)] || !strings.HasPrefix(base, "https://") {
			t.Errorf("%s (%s) is not on the closed list, over https", name, base)
		}
	}
	for name, base := range temperature.Hosts() { // W10: the temperature's, held to it too
		if !closed[httpx.HostOf(base)] || !strings.HasPrefix(base, "https://") {
			t.Errorf("%s (%s) is not on the closed list, over https", name, base)
		}
	}
	for _, s := range mapSourceList() { // every host the Status window names: a new one joins the list first
		if !closed[s.Host] {
			t.Errorf("the map contacts %s (%s), which is not on the closed list", s.Host, s.Name)
		}
	}
}

// TestEveryOverlayBelongsToARegisteredLayer: the window switches an overlay
// by the key before its id's slash, so every overlay the feed makes must
// carry a registered layer's key.
func TestEveryOverlayBelongsToARegisteredLayer(t *testing.T) {
	_, feed := feedFor(t, "03-two-alerts-harlan", nil)
	if len(feed.Overlays) == 0 {
		t.Fatal("the scenario drew nothing")
	}
	keys := map[string]bool{}
	for _, l := range mapLayers {
		keys[l.key] = true
	}
	for _, o := range feed.Overlays {
		key, _, ok := strings.Cut(o.ID, "/")
		if !ok || !keys[key] {
			t.Errorf("overlay %q belongs to no registered layer", o.ID)
		}
	}
}

// TestTheAlertLayersCostIsItsZones is 0.18.0 W1.14's estimate for the alert areas:
// every zone the alerts name, once, as if none were held - an alert that
// brought its own polygon costs nothing - at the measured size of a zone.
func TestTheAlertLayersCostIsItsZones(t *testing.T) {
	snap := &snapshot.Snapshot{Locations: []snapshot.Location{
		{Alerts: []snapshot.Alert{{ID: "a", Event: "Wind Warning", AffectedZones: []string{"CAZ043", "CAZ048"}}, {ID: "b", Event: "Wind Advisory", AffectedZones: []string{"CAZ048", "CAZ050"}},
			{ID: "f", Event: "Hydrologic Outlook", AffectedZones: []string{"CAZ777", "CAZ778"}}}}, // a forecast: not drawn, so not fetched (0.18.0 D-80)
		{Alerts: []snapshot.Alert{{ID: "a", Event: "Wind Warning", AffectedZones: []string{"CAZ043", "CAZ048"}},
			{ID: "c", Event: "Flood Warning", AffectedZones: []string{"CAZ099"}, Area: geo.Shape{{{{Lon: -117, Lat: 33}, {Lon: -116, Lat: 33}, {Lon: -116, Lat: 34}, {Lon: -117, Lat: 33}}}}}}},
	}}
	bytes, requests := alertLayerCost(mapInputs{snap: snap})
	if requests != 3 || bytes != 3*zoneShapeBytes {
		t.Errorf("the alert areas cost %d bytes in %d requests; want three zones", bytes, requests)
	}
	if b, r := alertLayerCost(mapInputs{}); b != 0 || r != 0 {
		t.Errorf("no snapshot costs %d, %d", b, r)
	}
}

// TestTheEstimateIsReachedFromProduction: the window's estimate is the
// registry's, handed from the composition root.
func TestTheEstimateIsReachedFromProduction(t *testing.T) {
	cfg := filledBy(&Feeds{mu: &sync.Mutex{}}, config.Config{})
	if cfg.Map.MapCost == nil || len(cfg.MapLayers) == 0 {
		t.Fatal("the window is handed no layers or no estimate")
	}
	if got := cfg.Map.MapCost(mapview.MapAsk{}, func(string) bool { return true }); got != (mapview.MapCost{}) {
		t.Errorf("no snapshot is estimated at %+v", got)
	}
}

// TestTheEstimateCountsTheOverlaysChosen is 0.18.0 D-149: radar, the mode, is not
// counted; an alert's zones are counted only while its category is checked.
func TestTheEstimateCountsTheOverlaysChosen(t *testing.T) {
	warning := snapshot.Alert{ID: "w", Event: "Tornado Warning", AffectedZones: []string{"CAZ001", "CAZ002"}}
	in := mapInputs{snap: &snapshot.Snapshot{Locations: []snapshot.Location{{Alerts: []snapshot.Alert{warning}}}},
		region: geo.RegionContiguous, view: mapview.MapView{W: -125, S: 24, E: -66, N: 50}}
	only := func(keys ...string) func(string) bool {
		return func(k string) bool { return slices.Contains(keys, k) }
	}
	if c := refreshCost(in, only(mapview.RadarLayer)); c.Requests != 0 || c.Bytes != 0 {
		t.Errorf("radar alone is estimated %+v; the mode is not an overlay chosen", c)
	}
	on := refreshCost(in, only(alertLayerKey, mapview.AlertCategorySwitch("warnings")))
	off := refreshCost(in, only(alertLayerKey))
	if on.Requests != 2 || off.Requests != 0 {
		t.Errorf("the warning's two zones: %d requests with Warnings checked, %d without; want 2, then 0", on.Requests, off.Requests)
	}
}
