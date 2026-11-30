package app

// sharedlock_deadlock_test.go — the paths that take livePipelines' mutex,
// run together, all finish.
//
// The static check (sharedlock_test.go) reads the sections; this runs them.
// commit, the bed's hooks, the fragment hook and the transmitter's re-station
// all take lp.mu, the deck's by pointer, and stopAll drains the pipelines
// after releasing it. Run
// together, a section that takes the lock again, or a quit that waits under
// it, is a goroutine that never returns, and this test names it with every
// goroutine's stack rather than leaving it to go test's thirty-minute timeout.

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/app/internal/deck"
	"github.com/branden-thompson/watchpost/app/internal/mapdata"
	"github.com/branden-thompson/watchpost/domains/locations/geodata"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/platform/sched"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// offlineProvider answers every fetch at once with nothing, so a scheduler
// cycles and its fragment hook runs without a network.
type offlineProvider struct{}

func (offlineProvider) ID() string        { return "nws" }
func (offlineProvider) Domains() []string { return []string{"weather", "alerts"} }
func (offlineProvider) Fetch(_ context.Context, req snapshot.FetchReq) (snapshot.Fragment, error) {
	return snapshot.Fragment{Provider: "nws", Kind: req.Kind, PerLocation: map[snapshot.LocationKey]snapshot.PartialData{}, FetchedAt: time.Now()}, nil
}

// TestCommitAndStopAllFinishUnderTheSharedLock is 0.19.6 D-16 and design
// AP-3.6. A station that follows the watchlist re-stations on every other
// commit, while the console steps and plays the bed through the deck's rows,
// the fragment hook takes the history store and the transmitter moves; then
// stopAll. A step that does not finish inside the bound of the last one fails
// the test with every goroutine's stack. Seen failing under the vetted mutants
// mDL1 (a second lock in commit's section) and mDL2 (the deck's StopProducer
// called in it). The seeded bed's own acts are the deck's half,
// TestTheBedAndTheStationMoveFinishUnderTheSharedLock (0.19.6 D-97).
func TestCommitAndStopAllFinishUnderTheSharedLock(t *testing.T) {
	lp := poolPipes(t, nil)
	idx, err := geodata.Load()
	if err != nil {
		t.Fatal(err)
	}
	lp.idx = idx
	here := snapshot.LocationRef{Label: "Oceanside, CA", Zip: "92057", Lat: 33.24, Lon: -117.29}
	there := snapshot.LocationRef{Label: "Boise, ID", Zip: "83702", Lat: 43.62, Lon: -116.2}
	lp.station = stationArea{transmitter: here, radiusMi: 25, followsDefault: true}
	lp.deck = deck.New(deck.Config{Mu: &lp.mu, Watch: lp.currentWatch, Pool: lp.producer(), Station: lp.stationReach})
	lp.maps = mapdata.New(mapdata.Config{Mu: &lp.mu, Watch: lp.currentWatch, Station: lp.stationReach})
	var rows tty.Config
	lp.deck.FillConfig(&rows)
	providers := []snapshot.Provider{offlineProvider{}}
	refs := []snapshot.LocationRef{here}
	s, err := sched.New(sched.Config{Clock: sched.RealClock{}, Assembler: newAssembler(refs, providers), Locations: refs,
		Providers: providers, Tiers: priorityTiers(), OnFragment: lp.maps.RecordFragment})
	if err != nil {
		t.Fatal(err)
	}
	s.Start(context.Background())
	lp.priority = &pipeline{asm: newAssembler(refs, providers), s: s, pub: &publisher{run: func() *snapshot.Snapshot { return nil }}}

	paths := []func(i int){
		func(i int) {
			watch := []snapshot.LocationRef{here}
			if i%2 == 1 {
				watch = []snapshot.LocationRef{there}
			}
			_ = lp.commit(watch, nil)
		},
		func(int) {
			if cmd := rows.StepBedRelay(1); cmd != nil {
				cmd()
			}
			if cmd := rows.ToggleBedRelay(); cmd != nil {
				cmd()
			}
		},
		func(int) {
			lp.maps.RecordFragment(snapshot.Fragment{Provider: "nws", PerLocation: map[snapshot.LocationKey]snapshot.PartialData{}}, refs)
		},
		func(i int) {
			to := here
			if i%2 == 1 {
				to = there
			}
			lp.setTransmitter(to)
		},
	}
	var wg sync.WaitGroup
	var steps atomic.Int64
	for _, path := range paths { // the four paths (P10-02)
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range apptest.DeadlockIterations {
				path(i)
				steps.Add(1)
			}
		}()
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		lp.stopAll()
		close(done)
	}()
	apptest.WatchStalls(t, done, &steps, int64(apptest.DeadlockIterations*len(paths)), apptest.DeadlockBound*apptest.RaceSlowdown)
}
