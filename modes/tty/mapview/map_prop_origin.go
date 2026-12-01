package mapview

import (
	"fmt"
	"math"

	ionomaps "github.com/branden-thompson/go-ionomaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/propanswers"
)

// propOriginKind is where a UI mode's Propagation answers come from (0.19.0 D-193).
type propOriginKind uint8

// The kinds. The zero value is unruled: each UI mode's row in mapRoles
// (0.19.0 D-195) says which it is, and TestEveryUIModeHasAMapRole fails until it
// does.
const (
	propOriginUnruled propOriginKind = iota
	propFromCentre                   // the map's centre, as it pans: exploring
	propFromStation                  // the station's: the centre is a target
)

// propRole is how a UI mode uses the Propagation mode (0.19.0 D-193): its origin,
// and whether the map's centre is answered as a target from it. It is a part
// of the UI mode's map role (mapRoles).
type propRole struct {
	origin propOriginKind
	target bool
}

// propPlace is the Propagation mode's origin (0.19.0 D-193), worked out in Update
// with the map's title and read by the frame: where it is and its name.
type propPlace struct {
	at      ionomaps.LatLon
	name    string
	country string // ISO 3166, when known: the words say a place abroad by its country (0.19.0 D-231)
	ok      bool
}

// propOriginNow is the origin for the UI mode on screen, in Update: the
// map's centre and its name (propCentreName), or the transmitter and its label, or
// the selected place, its name saying it stands in for a transmitter; not
// ok with nothing to answer from.
func (mm MapModel) propOriginNow(e MapEnv) propPlace {
	if mm.propRole(e).origin == propFromStation {
		station := mm.stationPlace(e)
		switch {
		case station == nil:
			return propPlace{}
		case mm.noTransmitter(e):
			return propPlace{at: ionomaps.LatLon{Lat: station.Lat, Lon: station.Lon}, name: station.Label + " " + frame.NoTransmitter, ok: true}
		}
		return propPlace{at: ionomaps.LatLon{Lat: station.Lat, Lon: station.Lon}, name: e.Station.Transmitter.Label, country: e.Station.Transmitter.Country, ok: true}
	}
	loc := e.Pick.Location()
	if c, ok := mm.propCentreAt(); ok {
		name, country := mm.propCentreNamed(c)
		return propPlace{at: c, name: name, country: country, ok: true}
	}
	if loc == nil {
		return propPlace{}
	}
	return propPlace{at: ionomaps.LatLon{Lat: loc.Lat, Lon: loc.Lon}, name: loc.Label, ok: true} // no map yet: the selected place
}

// propCentreName names the centre answered, anywhere on the globe (0.19.0 D-193,
// BUILD red team AX-1): the place found while the centre rests on it, else
// the town nearest it, else its coordinates.
func (mm MapModel) propCentreName(c ionomaps.LatLon) string {
	name, _ := mm.propCentreNamed(c)
	return name
}

// propCentreNamed is propCentreName with the named place's country, when
// known (0.19.0 D-231).
func (mm MapModel) propCentreNamed(c ionomaps.LatLon) (name, country string) {
	if f := mm.mapPane.propFound; f != nil && propStepped(f.Lat, f.Lon) == c {
		return f.Label, f.Country
	}
	if mm.mapHooks.PlaceNear != nil {
		if town, cc := mm.mapHooks.PlaceNear(c.Lat, c.Lon); town != "" {
			return "near " + town, cc
		}
	}
	return latLonText(c), ""
}

// latLonText is a point as the windows write it: "35.5°N 139.5°E".
func latLonText(c ionomaps.LatLon) string {
	ns, ew := "N", "E"
	if c.Lat < 0 {
		ns = "S"
	}
	if c.Lon < 0 {
		ew = "W"
	}
	return fmt.Sprintf("%.1f°%s %.1f°%s", math.Abs(c.Lat), ns, math.Abs(c.Lon), ew)
}

// propTarget is the station's answer for the map's centre (0.19.0 D-193): the
// usable bands from the station and the limits, and how the frequency held
// (D-178) fares on the path - and which way to move it.
func (mm MapModel) propTarget(bands []ionomaps.BandStatus) []string {
	reach := "nothing usable at 100 W"
	switch u := propanswers.Usable(bands); len(u) {
	case 0:
	case 1:
		reach = "usable " + u[0]
	default:
		reach = "usable " + u[0] + "-" + u[len(u)-1]
	}
	out := []string{reach + " · " + propanswers.LimitWords(bands, " MHz")}
	if best := propanswers.BestWords(propanswers.LimitsOf(bands), true); best != "" {
		out = append(out, best) // 0.19.0 D-197
	}
	if f := mm.mapPane.propFreqMHz; f > 0 {
		out = append(out, propanswers.FreqVerdict(f, mm.mapPane.propFreqLabel, propanswers.LimitsOf(bands)))
	}
	return out
}
