package mapview

// map_quake_test.go — 0.18.0 D-122 at the window: the quakes the map draws
// are a Setting - M2.5+ or M1.0+, the past week or the past day - and the
// ask carries it, with the listener's clock for the quakes' times.

import (
	"context"
	"strings"
	"testing"
	"time"

	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/platform/render"
)

// TestRefusalsGoToTheDiagnostics is 0.18.0 UAT-2 U2-29 and D-124: overlays the
// library refuses are ours to fix, not the listener's - a note each ran the
// notes past the map and hid it. None is said under the map; the
// diagnostics are told once a layer, by its name.
func TestRefusalsGoToTheDiagnostics(t *testing.T) {
	var problems []string
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false), MapProblem: func(p string) { problems = append(problems, p) }},
		MapLayers: []MapLayer{{Key: AlertLayer, Label: "Alert areas", On: true}, {Key: "quake", Label: "Earthquakes", On: true}}})
	d, _ = pressKey(d, "g")
	var bad []tuimaps.Overlay
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		bad = append(bad, tuimaps.Overlay{ID: "quake/" + id, Valid: time.Now(), Keeps: 8 * 24 * time.Hour,
			Features: []tuimaps.Feature{{Kind: tuimaps.Circle, Centre: tuimaps.LonLat{Lon: -117.3, Lat: 33.3}, RadiusDots: 4, Role: tuimaps.QuakeDay}}})
	}
	d.mapModel = d.mapModel.setFeed(MapFeed{Overlays: bad}, d.mapEnv())
	for _, n := range d.mapModel.mapPane.notes {
		if strings.Contains(n, "could not") || strings.Contains(n, "tuimaps") {
			t.Errorf("a refusal was said under the map: %q", n)
		}
	}
	if len(problems) != 1 || !strings.HasPrefix(problems[0], "Earthquakes: 5 not drawn") {
		t.Errorf("the diagnostics were told %q; want one line, Earthquakes: 5 not drawn", problems)
	}
}

// TestTheAppsProblemsReachTheDiagnostics is 0.18.0 D-124: what the app could not
// fetch and no Setting fixes arrives as a problem, and the window hands it
// on to the diagnostics, never under the map.
func TestTheAppsProblemsReachTheDiagnostics(t *testing.T) {
	var asks []MapAsk
	var problems []string
	d := openTempMap(t, true, &asks)
	ownHooks(&d).MapProblem = func(p string) { problems = append(problems, p) }
	m := d
	m.mapModel, _ = d.mapModel.applyMapTemp(mapTempMsg{temp: MapTemperature{Problems: []string{"Temperature: Open-Meteo did not answer"}}, anchor: d.mapModel.tempAnchor(d.mapEnv())}, d.mapEnv())
	d = m
	m = d
	m.mapModel, _ = d.mapModel.applyMapRadar(mapRadarMsg{radar: MapRadar{Problems: []string{"Radar ahead: HRRR did not answer"}}, region: d.mapModel.mapPane.region.Name}, d.mapEnv())
	d = m
	if strings.Join(problems, "|") != "Temperature: Open-Meteo did not answer|Radar ahead: HRRR did not answer" {
		t.Errorf("the diagnostics were told %q", problems)
	}
	for _, n := range d.mapModel.tempNotes(d.mapEnv()) {
		if strings.Contains(n, "did not answer") {
			t.Errorf("a problem was said under the map: %q", n)
		}
	}
}

// AN UNDRAWN ALERT AREA IS THE DIAGNOSTICS' ALONE (0.18.0 D-124, D-240; the HUM
// LEAD's screenshot, 2026-10-03: "Gale Warning: Clarence Strait could not be
// drawn" five times under the map while panning). Nothing the listener can do
// about it, so nothing under the map and nothing in the Status window's notes;
// the diagnostics hear each words once while the feed carries them, however
// many alerts share them, and again only after they went and came back.
func TestAnUndrawnAreaIsTheDiagnosticsAlone(t *testing.T) {
	var problems []string
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false), MapProblem: func(p string) { problems = append(problems, p) }},
		MapLayers: []MapLayer{{Key: AlertLayer, Label: "Alert areas", On: true}}})
	d, _ = pressKey(d, "g")
	gale := "Gale Warning: Clarence Strait could not be drawn (0 of 1 zones shown). Guajome Park, CA does not lie in it."
	feed := MapFeed{Undrawn: []string{gale, gale, gale, gale, gale}}
	d.mapModel = d.mapModel.setFeed(feed, d.mapEnv())
	for _, n := range d.mapModel.mapNotesNow(d.mapEnv()) {
		if strings.Contains(n, "could not be drawn") {
			t.Errorf("an undrawn area was said to the listener: %q", n)
		}
	}
	d.mapModel = d.mapModel.setFeed(feed, d.mapEnv())
	if len(problems) != 1 || problems[0] != gale {
		t.Errorf("the diagnostics were told %q; want the words once", problems)
	}
	d.mapModel = d.mapModel.setFeed(MapFeed{}, d.mapEnv())
	d.mapModel.setFeed(feed, d.mapEnv())
	if len(problems) != 2 {
		t.Errorf("words that went and came back were told %d times in all; want twice", len(problems))
	}
}

// THE UNDRAWN WORDS FOLLOW THE ALERT LAYER (0.18.0 D-240): the feed the window is
// handed keeps them while the alert areas are on, and drops them with the
// areas' other words when they are off.
func TestTheUndrawnWordsFollowTheAlertLayer(t *testing.T) {
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)},
		MapLayers: []MapLayer{{Key: AlertLayer, Label: "Alert areas", On: true}}})
	feed := MapFeed{Undrawn: []string{"Gale Warning: Clarence Strait could not be drawn"}}
	if got := d.mapModel.feedForLayers(feed, d.mapEnv()).Undrawn; len(got) != 1 {
		t.Errorf("with the alert areas on, the undrawn words are %q", got)
	}
	off := mapHost(t, hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)},
		MapLayers: []MapLayer{{Key: AlertLayer, Label: "Alert areas", On: false}}})
	if got := off.mapModel.feedForLayers(feed, off.mapEnv()).Undrawn; len(got) != 0 {
		t.Errorf("with the alert areas off, the undrawn words are %q", got)
	}
}

// A LIBRARY WARNING IS THE DIAGNOSTICS' (0.18.0 D-124, go-tuiMaps D-104): every
// warning but a failed tile - which drives the window's own offline note -
// is handed to the diagnostics with its kind and count, never said under the
// map.
func TestALibraryWarningReachesTheDiagnostics(t *testing.T) {
	if got := warningText(tuimaps.Warning{Kind: tuimaps.NearImageColours, Count: 3}); got != "Map warning: near-image-colours (3 times)" {
		t.Errorf("a near-colour warning reads %q", got)
	}
	if got := warningText(tuimaps.Warning{Kind: tuimaps.TableFallback, Count: 1}); got != "Map warning: table-fallback" {
		t.Errorf("a single warning reads %q", got)
	}
}

// The wiring: a frame drawn with two overlays whose ids differ only by case
// makes the library warn near-duplicate-id, and the warning reaches the
// diagnostics.
func TestAFramesWarningsReachTheDiagnostics(t *testing.T) {
	var problems []string
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false), MapProblem: func(p string) { problems = append(problems, p) }},
		MapLayers: []MapLayer{{Key: AlertLayer, Label: "Alert areas", On: true}, {Key: "quake", Label: "Earthquakes", On: true}}})
	d, _ = pressKey(d, "g")
	point := func(id string) tuimaps.Overlay {
		return tuimaps.Overlay{ID: id, Valid: time.Now(), Keeps: time.Hour,
			Features: []tuimaps.Feature{{Kind: tuimaps.Point, Rings: [][]tuimaps.LonLat{{{Lon: -117.3, Lat: 33.3}}}, Role: tuimaps.QuakeDay}}}
	}
	d.mapModel.setFeed(MapFeed{Overlays: []tuimaps.Overlay{point("quake/near"), point("quake/Near")}}, d.mapEnv())
	for _, p := range problems {
		if strings.HasPrefix(p, "Map warning: near-duplicate-id") {
			return
		}
	}
	t.Errorf("the library's near-duplicate-id warning did not reach the diagnostics: %q", problems)
}

// A REFUSED ALERT UPDATE KEEPS THE AREA DRAWN (0.18.0 D-257): an alert already on
// the map whose next overlay the library refuses stays drawn, as a refused
// radar loop or temperature grid does (U2-14), and the refusal goes to the
// diagnostics.
func TestARefusedAlertUpdateKeepsTheAreaDrawn(t *testing.T) {
	var problems []string
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false), MapProblem: func(p string) { problems = append(problems, p) }},
		MapLayers: []MapLayer{{Key: AlertLayer, Label: "Alert areas", On: true}}})
	d, _ = pressKey(d, "g")
	d.mapModel = d.mapModel.setFeed(boxFeed(-117.6, -117.1, false)(context.Background(), MapAsk{}), d.mapEnv())
	if _, ok := d.mapModel.mapPane.given["alert/w1"]; !ok || len(d.mapModel.mapPane.m.Overlays()) == 0 {
		t.Fatal("the alert was not drawn: this measures nothing")
	}
	d.mapModel = d.mapModel.setFeed(MapFeed{Overlays: []tuimaps.Overlay{{ID: "alert/w1"}}}, d.mapEnv()) // no valid time, no feature: refused
	if _, ok := d.mapModel.mapPane.given["alert/w1"]; !ok || len(d.mapModel.mapPane.m.Overlays()) == 0 {
		t.Error("a refused update took the drawn alert off the map")
	}
	if len(problems) != 1 || !strings.HasPrefix(problems[0], "Alert areas: 1 not drawn") {
		t.Errorf("the diagnostics were told %q; want the refusal once", problems)
	}
}

// TestABoundTheLibraryRefusesGoesToTheDiagnostics is 0.18.0 D-124 for the region's
// bound: the library refusing it is ours to fix, so the diagnostics are told,
// never the listener.
func TestABoundTheLibraryRefusesGoesToTheDiagnostics(t *testing.T) {
	var problems []string
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false), MapProblem: func(p string) { problems = append(problems, p) }}})
	d, _ = pressKey(d, "g")
	d.mapModel.mapPane.region.S, d.mapModel.mapPane.region.N = d.mapModel.mapPane.region.N, d.mapModel.mapPane.region.S // south above north: no box
	problems = nil
	d.mapModel.boundMap(d.mapEnv())
	if len(problems) != 1 || !strings.HasPrefix(problems[0], "Map bound:") {
		t.Errorf("the diagnostics were told %q; want the refused bound once", problems)
	}
}

// TestTheQuakesReachTheAsk is the map's half of TestTheQuakesAreASetting
// (0.19.6 D-22): the file's word opens as chosen, a word not offered as the
// default, and the ask carries the feed's name and the listener's clock.
func TestTheQuakesReachTheAsk(t *testing.T) {
	for _, c := range []struct{ saved, feed string }{{"1.0_day", "1.0_day"}, {"", "2.5_week"}, {"all_month", "2.5_week"}} { // bounded (P10-02)
		d := mapHost(t, hostConfig{MapQuakeFeed: c.saved})
		if d.mapModel.mapQuakeFeed != c.feed || d.mapModel.mapAsk(d.mapEnv()).QuakeFeed != c.feed {
			t.Errorf("saved %q: opens at %q; want %q, in the ask", c.saved, d.mapModel.mapQuakeFeed, c.feed)
		}
	}
	d := mapHost(t, hostConfig{})
	d.clockFmt = render.ClockByKey("24h")
	if d.mapModel.mapAsk(d.mapEnv()).Clock != render.ClockByKey("24h") {
		t.Error("the ask does not carry the listener's clock")
	}
}
