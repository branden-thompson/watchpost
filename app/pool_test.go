package app

import (
	"testing"

	"github.com/branden-thompson/watchpost/app/internal/apptest"

	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// THE SCHEDULE IS FED BY THE STATION'S POOL, NOT THE LISTENER'S WATCHLIST.
//
// THE RULING (HUM LEAD, 2026-09-10): "the Observer watchlist is its lineup, and
// a different rolling window / stack / list needs to serve as Broadcaster
// Location Pool for producers to create the lineup."
//
// IT ASKS THE FUNCTION THE WIRING USES. `startSchedule` takes three seams that
// all read one list, and a wiring no test drives is a defect nothing catches —
// so the choice lives in `producer()` and this is what asserts it.
func TestTheProducerOffersTheStationsPoolNotTheWatchlist(t *testing.T) {
	lp := &livePipelines{idx: apptest.IndexForTest(t)}
	// A WATCHLIST DELIBERATELY NOWHERE NEAR THE STATION. If the schedule were
	// fed by it, every name below would come back.
	lp.setWatch([]snapshot.LocationRef{
		{Label: "Anchorage, AK", Lat: 61.2181, Lon: -149.9003},
		{Label: "Miami, FL", Lat: 25.7617, Lon: -80.1918},
	})
	lp.setStation(stationFrom(config.Config{Locations: []config.Location{apptest.BonsallCfg}}))

	got := lp.producer()()
	if len(got) < 10 {
		t.Fatalf("the pool fills the console's ten slots; got %d", len(got))
	}
	for _, r := range got {
		if r.Label == "Anchorage, AK" || r.Label == "Miami, FL" {
			t.Errorf("the listener's watchlist reached the station's pool: %q", r.Label)
		}
	}
	if got[0].Label != apptest.BonsallCfg.Label {
		t.Errorf("the station reads where it transmits from first; got %q", got[0].Label)
	}
	// AND THE TWO LISTS ARE GENUINELY DIFFERENT THINGS.
	if len(lp.currentWatch()) != 2 {
		t.Errorf("the listener still has their own watchlist; got %d", len(lp.currentWatch()))
	}
}

// A BORROWED EPICENTRE FOLLOWS THE LISTENER; A CHOSEN ONE DOES NOT.
//
// THE FALLBACK IS WHAT MAKES THE SPLIT FREE for an install that exists today —
// and it is also what would make a station silently wander if nothing re-derived
// the pool when the default location moved.
func TestTheStationFollowsTheDefaultOnlyWhileItIsBorrowingIt(t *testing.T) {
	moved := []snapshot.LocationRef{{Label: "Reno, NV", Lat: 39.5296, Lon: -119.8138}}

	borrowing := &livePipelines{idx: apptest.IndexForTest(t)}
	borrowing.setStation(stationFrom(config.Config{Locations: []config.Location{apptest.BonsallCfg}}))
	next, pool, ok := borrowing.reStation(moved)
	if !ok {
		t.Fatal("a borrowed epicentre moves with the listener's default location")
	}
	if next.transmitter.Label != "Reno, NV" || len(pool) == 0 || pool[0].Label != "Reno, NV" {
		t.Errorf("and the pool is re-derived around it; got %q / %d", next.transmitter.Label, len(pool))
	}

	own := &livePipelines{idx: apptest.IndexForTest(t)}
	own.setStation(stationFrom(config.Config{
		Locations:   []config.Location{{Label: "Vista, CA", Lat: 33.2, Lon: -117.24}},
		Broadcaster: config.Broadcaster{Transmitter: apptest.BonsallCfg},
	}))
	if _, _, ok := own.reStation(moved); ok {
		t.Error("a station with its own transmitter does not move because the listener did")
	}
}

// AND A STATION WITH NOWHERE TO TRANSMIT FROM OFFERS NOTHING, rather than the
// whole country.
func TestAStationWithNoEpicentreOffersNothing(t *testing.T) {
	lp := &livePipelines{idx: apptest.IndexForTest(t)}
	lp.setStation(stationFrom(config.Config{}))
	if got := lp.producer()(); len(got) != 0 {
		t.Errorf("no transmitter is no region; got %d", len(got))
	}
}
