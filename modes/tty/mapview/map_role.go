package mapview

import (
	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// mapPlaceKind is whose place a UI mode's map is on (0.19.0 D-195).
type mapPlaceKind uint8

// The kinds. The zero value is unruled: a UI mode added later (Analyst,
// 0.19.0 D-27) must say which it is, and TestEveryUIModeHasAMapRole fails until it
// does.
const (
	mapPlaceUnruled mapPlaceKind = iota
	mapOnSelected                // the selected place: the listener's
	mapOnStation                 // the station's: the transmitter set in Settings
)

// mapRole is how a UI mode uses the map (0.19.0 D-193, D-195): whose place it is
// on; whether the station's service area is drawn, the tower marked and the
// near-vertical answers given to the service radius (FR-2.3); whether [ and ]
// step through the places; and its Propagation role.
type mapRole struct {
	place     mapPlaceKind
	zone      bool
	placeKeys bool
	prop      propRole
}

// mapRoles are each UI mode's. Observer is on the selected place, steps
// through the places and explores from the map's centre; the Broadcaster is
// on its station, its service area always drawn, and answers from the
// station, the centre a target.
var mapRoles = [frame.NumSurfaces]mapRole{
	frame.SurfaceObserver:    {place: mapOnSelected, placeKeys: true, prop: propRole{origin: propFromCentre}},
	frame.SurfaceBroadcaster: {place: mapOnStation, zone: true, prop: propRole{origin: propFromStation, target: true}},
}

// mapRole is the UI mode on screen's role; an unruled one is Observer's.
func (mm MapModel) mapRole(e MapEnv) mapRole {
	if e.Surface < 0 || e.Surface >= frame.NumSurfaces || mapRoles[e.Surface].place == mapPlaceUnruled {
		return mapRoles[frame.SurfaceObserver]
	}
	return mapRoles[e.Surface]
}

// propRole is the UI mode on screen's Propagation role (0.19.0 D-193).
func (mm MapModel) propRole(e MapEnv) propRole { return mm.mapRole(e).prop }

// mapPlace is the place the map is on (0.19.0 D-195): the selected place, or the
// station's; nil with none.
func (mm MapModel) mapPlace(e MapEnv) *snapshot.Location {
	if mm.mapRole(e).place == mapOnStation {
		return mm.stationPlace(e)
	}
	return e.Pick.Location()
}

// noTransmitter reports whether no transmitter is set: the selected place
// stands in for the station (0.19.0 D-193).
func (mm MapModel) noTransmitter(e MapEnv) bool {
	t := e.Station.Transmitter
	return t == nil || (t.Lat == 0 && t.Lon == 0)
}

// stationPlace is the station's place (0.19.0 D-193, D-195): the transmitter set in
// Settings - the watchlist's own record where one is at its place, so its
// alerts come with it - or, with none set, the selected place, standing in;
// nil with neither.
func (mm MapModel) stationPlace(e MapEnv) *snapshot.Location {
	if mm.noTransmitter(e) {
		return e.Pick.Location()
	}
	t := e.Station.Transmitter
	if e.Pick.Snap != nil {
		for i := range e.Pick.Snap.Locations {
			if l := &e.Pick.Snap.Locations[i]; l.Lat == t.Lat && l.Lon == t.Lon {
				return l
			}
		}
	}
	return &snapshot.Location{Label: t.Label, Tag: t.Tag, Zip: t.Zip, Lat: t.Lat, Lon: t.Lon, TZ: t.TZ}
}
