package mapview

// map_describe_test.go — 0.18.0 W1.4 with W9.2 folded in (D-60): the text
// description, built from the library's Report joined to watchpost's own
// alerts (FR-7.4, D-26, D-29, D-55), in the words M1 asks about.

import (
	"context"
	"strings"
	"testing"
	"time"

	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	zones "github.com/branden-thompson/watchpost/platform/tz"
)

var windExpires = time.Date(2026, 8, 24, 7, 0, 0, 0, time.UTC)

// boxFeed is one Severe alert over a box of longitudes around Oceanside's
// latitude; the snapshot carries the same alert, as watchpost holds it.
func boxFeed(west, east float64, inMissing bool) func(context.Context, MapAsk) MapFeed {
	return func(context.Context, MapAsk) MapFeed {
		ring := []tuimaps.LonLat{{Lon: west, Lat: 33.0}, {Lon: east, Lat: 33.0}, {Lon: east, Lat: 33.4}, {Lon: west, Lat: 33.4}, {Lon: west, Lat: 33.0}}
		f := MapFeed{Overlays: []tuimaps.Overlay{{ID: "alert/w1", Valid: time.Date(2026, 8, 24, 1, 0, 0, 0, time.UTC), Keeps: 6 * time.Hour,
			Features: []tuimaps.Feature{{Kind: tuimaps.Polygon, Rings: [][]tuimaps.LonLat{ring}, Role: tuimaps.AlertSevere,
				Label: "Wind Warning", Severity: tuimaps.SeveritySevere, Expires: windExpires, ID: "w1"}}}}}
		if inMissing {
			f.InMissing = map[string]bool{"w1": true}
		}
		return f
	}
}

// describedDash opens the map under --ascii on Oceanside with one alert, and
// returns what the window says.
func describedDash(t *testing.T, feed func(context.Context, MapAsk) MapFeed) string {
	t.Helper()
	return describedIn(t, feed, render.UnitC)
}

// describedIn is describedDash in a unit system.
func describedIn(t *testing.T, feed func(context.Context, MapAsk) MapFeed, units render.Units) string {
	t.Helper()
	d := mapHost(t, hostConfig{ASCII: true, Map: &Hooks{MapFeed: feed}})
	d.units = units
	s := ttytest.PlacedSnap()
	s.Locations[0].TZ = "America/Los_Angeles"
	s.Locations[0].Alerts = []snapshot.Alert{{ID: "w1", Event: "Wind Warning", Severity: "Severe", Expires: windExpires,
		AreaDesc: "San Diego County Coastal Areas; Orange County Coastal Areas; Los Angeles County Beaches"}}
	m, _ := d.Update(hostSnapshot{Snap: s})
	d = m
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	return unwrapped(windowText(d))
}

// unwrapped is the window's words as one run: each line's text between the
// window's borders, joined by spaces, so a test reads a sentence however it
// wrapped.
func unwrapped(frame string) string {
	var words []string
	for _, l := range strings.Split(frame, "\n") {
		if i, j := strings.Index(l, "│"), strings.LastIndex(l, "│"); i >= 0 && j > i {
			l = l[i+len("│") : j]
		}
		words = append(words, strings.Fields(l)...)
	}
	return strings.Join(words, " ")
}

// TestTheDescriptionSaysWhatCoversThePlace is 0.18.0 W1.4 (FR-7.4, FR-1.7): under
// --ascii the window says, in words, which alert covers the place, how
// severe, how far its edge is and which way, and until when - and never a
// coordinate, a glyph that does not speak, or "you" (FR-7.3, D-29).
func TestTheDescriptionSaysWhatCoversThePlace(t *testing.T) {
	out := describedDash(t, boxFeed(-117.6, -117.1, false))
	for _, want := range []string{"Oceanside, CA - Currently:", "Wind Warning in effect for this area until"} {
		if !strings.Contains(out, want) {
			t.Errorf("the description does not say %q:\n%s", want, out)
		}
	}
	lower := strings.ToLower(out)
	for _, never := range []string{" you ", " your ", "33.2", "117.38", "·", "⠀"} {
		if strings.Contains(lower, never) {
			t.Errorf("the description carries %q:\n%s", never, out)
		}
	}
}

// TestTheDescriptionSpeaksM1sWords is 0.18.0 W1.4 against M1's rule in D-74's words:
// an alert whose edge is within 15 km is in effect for nearby areas, named as
// the Weather Service names them; one farther, for those areas; one whose
// missing zone holds the place, for this area, its outline not drawn.
func TestTheDescriptionSpeaksM1sWords(t *testing.T) {
	for _, c := range []struct {
		name       string
		west, east float64
		missing    bool
		want       string
	}{
		{"an edge 7 km off", -117.30, -117.0, false, "in effect for nearby San Diego County coastal areas and Orange County coastal areas until"},
		{"an edge 60 km off", -116.7, -116.4, false, "in effect for San Diego County coastal areas and Orange County coastal areas until"},
		{"the place in a missing zone", -116.7, -116.4, true, "in effect for this area; its outline could not be drawn"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out := describedDash(t, boxFeed(c.west, c.east, c.missing))
			if !strings.Contains(out, c.want) {
				t.Errorf("want %q:\n%s", c.want, out)
			}
			if strings.Contains(out, "kilometres") || strings.Contains(out, "miles to the") {
				t.Errorf("the distance and bearing are still said (D-74):\n%s", out)
			}
		})
	}
}

// TestNoAlertIsAStatedState is 0.18.0 W1.4: with no alert on the map the description
// says so, rather than saying nothing.
func TestNoAlertIsAStatedState(t *testing.T) {
	out := describedDash(t, func(context.Context, MapAsk) MapFeed { return MapFeed{} })
	if !strings.Contains(out, "No alert on the map covers or comes near Oceanside, CA.") {
		t.Errorf("an empty map is not stated:\n%s", out)
	}
}

// TestTheDescriptionFollowsTheUnits is 0.18.0 W1.4 with the station's units: a
// listener in Fahrenheit hears miles and Fahrenheit, one in Celsius
// kilometres and Celsius.
func TestTheDescriptionFollowsTheUnits(t *testing.T) {
	if f := describedIn(t, boxFeed(-117.30, -117.0, false), render.UnitF); !strings.Contains(f, "°F") {
		t.Errorf("in Fahrenheit the description says:\n%s", f)
	}
	if c := describedIn(t, boxFeed(-117.30, -117.0, false), render.UnitC); !strings.Contains(c, "°C") {
		t.Errorf("in Celsius the description says:\n%s", c)
	}
}

// TestAUnitChangeRedrawsTheDescription is 0.18.0 D-45's units row (W2.3): switching
// units with the map open redraws it, so the description's distances follow.
func TestAUnitChangeRedrawsTheDescription(t *testing.T) {
	d := mapHost(t, hostConfig{ASCII: true, Map: &Hooks{MapFeed: boxFeed(-117.30, -117.0, false)}})
	d.units = render.UnitF
	s := ttytest.PlacedSnap()
	s.Locations[0].Alerts = []snapshot.Alert{{ID: "w1", Event: "Wind Warning", Severity: "Severe", Expires: windExpires}}
	m, _ := d.Update(hostSnapshot{Snap: s})
	d = m
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	d = pressCode(d, 'c', "c")
	if out := windowText(d); !strings.Contains(out, "°C") {
		t.Errorf("after c the description still says:\n%s", out)
	}
}

// TestTheAreasAreTheServicesOwnFirstTwo is 0.18.0 D-74's name source: the alert's
// own area description, its first two places joined by "and", the generic
// words in lower case so they read inside a sentence.
func TestTheAreasAreTheServicesOwnFirstTwo(t *testing.T) {
	got := areasInWords("Orange County Coastal Areas; San Diego County Coastal Areas; San Diego County Valleys")
	if want := "Orange County coastal areas and San Diego County coastal areas"; got != want {
		t.Errorf("the areas read %q, want %q", got, want)
	}
	if got := areasInWords(" ; "); got != "" {
		t.Errorf("an empty description reads %q", got)
	}
}

// TestAPlacesTimeIsReadThroughTheZoneCache is W14's P-8: the description
// names an alert's end in the place's own time, once an alert sentence, and
// on the View path - through platform/tz's memo, never a zoneinfo read each
// time (B3 UAT 74's rule). A zone nothing else uses must land in the memo.
func TestAPlacesTimeIsReadThroughTheZoneCache(t *testing.T) {
	d := mapHost(t, hostConfig{})
	before := zones.Cached()
	at := time.Date(2026, 8, 24, 20, 0, 0, 0, time.UTC)
	got := d.mapModel.untilWords(snapshot.Location{TZ: "Pacific/Chatham"}, at, d.mapEnv())
	if zones.Cached() != before+1 {
		t.Errorf("the place's zone was not read through the memo (held %d, then %d)", before, zones.Cached())
	}
	if !strings.Contains(got, "on Tuesday") {
		t.Errorf("8 pm UTC on a Monday is Tuesday morning in Chatham; said %q", got)
	}
	if got := d.mapModel.untilWords(snapshot.Location{}, at, d.mapEnv()); !strings.Contains(got, "on Monday") {
		t.Errorf("a place with no zone keeps the time as given; said %q", got)
	}
}
