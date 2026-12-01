package frame

// pick.go — the selection's one owner (0.19.6 design MS-2): the ingredients
// the focus is resolved from, and the place it resolves to, for the
// Dashboard and the map alike.

import "github.com/branden-thompson/watchpost/platform/snapshot"

// Pick is what the selection is resolved from (0.19.6 design MS-2): the
// ingredients, not the answer, so the place is built only where it is asked
// for, as the Dashboard builds it.
type Pick struct {
	Snap, Recent *snapshot.Snapshot
	Lookup       *snapshot.LocationRef
	Selected     int
}

// PriorityRows is the PRIORITY table's row count.
func (p Pick) PriorityRows() int {
	if p.Snap == nil {
		return 0
	}
	return len(p.Snap.Locations)
}

// RecentList is the drawn RECENT list from the selection's ingredients.
func (p Pick) RecentList() []snapshot.Location {
	var out []snapshot.Location
	if p.Lookup != nil && p.LookupRow() < 0 {
		r := *p.Lookup
		out = append(out, snapshot.Location{Label: r.Label, Tag: r.Tag, Zip: r.Zip, Lat: r.Lat, Lon: r.Lon, TZ: r.TZ})
	}
	if p.Recent != nil {
		out = append(out, p.Recent.Locations...)
	}
	return out
}

// Location resolves the focus index across both tables, from the
// selection's ingredients.
func (p Pick) Location() *snapshot.Location {
	np := p.PriorityRows()
	if p.Selected < np {
		return &p.Snap.Locations[p.Selected]
	}
	// The drawn list, which already carries the pending lookup at its top — so
	// Details reads the same record the table is showing, rather than each
	// building its own idea of what the focus is on.
	rec := p.RecentList()
	if i := p.Selected - np; i >= 0 && i < len(rec) {
		return &rec[i]
	}
	return nil
}

// LookupRow is that row from the selection's ingredients.
func (p Pick) LookupRow() int {
	if p.Lookup == nil || p.Recent == nil {
		return -1
	}
	for i, l := range p.Recent.Locations {
		if SameLocation(RefOf(l), *p.Lookup) {
			return i
		}
	}
	return -1
}

// SameLocation: the identity the lists dedupe on, snapshot.PlaceID's.
func SameLocation(a, b snapshot.LocationRef) bool {
	return snapshot.PlaceID(a) == snapshot.PlaceID(b)
}
