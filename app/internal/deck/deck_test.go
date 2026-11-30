package deck

// The deck's entry point (deck.go): each step as the root takes it.

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/platform/lineup"
)

// Moving the station's region re-scopes the rail (0.16.0 D-154).
//
// THE TRIGGER `Aired` DOES NOT SERVE. The fence travels with the air, but that
// is not the whole of it: the operator who narrows the service radius in
// Settings moves no air at all, so a fence assigned only behind the air-moved
// guard lets a hundred-mile hazard survive a narrowing to twenty-five.
//
// IT IS CHECKED HERE RATHER THAN ON THE DIRECTOR because the Director's half is
// covered (`TestTheRailIsReScopedWhenTheServiceAreaNarrows...`) and this is the
// other half: the WIRING, and the fence it asks for. A handler nothing calls is
// the defect, not the fix; the root's call into it is held by
// TestTheRootTellsTheDeckWhenTheStationMovesAndAttaches (0.19.6 D-95).
func TestMovingTheStationsRegionTellsTheDirectorTheNewFence(t *testing.T) {
	var told []lineup.Event
	nar := testArbiter(nil, func(tea.Msg) {})
	nar.mc.mu.Lock()
	nar.mc.carry = func(ev lineup.Event) { told = append(told, ev) }
	// THE DECK'S OWN TRANSLATION, stubbed to the radius the region now has.
	nar.mc.fence = func() lineup.Fence {
		return lineup.Fence{RadiusMi: 25, Lat: 33.2881, Lon: -117.2256, HasOrigin: true}
	}
	nar.mc.mu.Unlock()

	dk := &Deck{mu: &sync.Mutex{}, arbiter: nar}
	dk.StationMoved(t.Context())

	var refenced *lineup.Refenced
	for i := range told {
		if r, ok := told[i].(lineup.Refenced); ok {
			refenced = &r
		}
	}
	if refenced == nil {
		t.Fatalf("the region moved and the rail was never re-scoped; told %v", told)
	}
	if !refenced.Fence.InForce() || refenced.Fence.RadiusMi != 25 {
		t.Errorf("the rail was re-scoped to %+v, want the region's own 25-mile fence", refenced.Fence)
	}
	// The air is not touched. Routing this through `HandAir` would work and
	// would also SILENCE THE PROGRAMME on the way past — a card cut off
	// mid-sentence because the operator changed a setting.
	for i := range told {
		if a, ok := told[i].(lineup.Aired); ok {
			t.Errorf("changing a setting handed the air to %v", a.To)
		}
	}
}

// TestTheBedAndTheStationMoveFinishUnderTheSharedLock is the deck's half of
// TestCommitAndStopAllFinishUnderTheSharedLock (0.19.6 D-97): a seeded bed
// steps, reads and notes its relay while the station moves and its relays
// re-resolve, then the producer stops, all under the one mutex the root lends
// the deck. A step that does not finish inside the bound of the last one fails
// the test with every goroutine's stack.
func TestTheBedAndTheStationMoveFinishUnderTheSharedLock(t *testing.T) {
	apptest.WithConfigFile(t) // a step's command keeps the relay in the file (0.18.0 D-214)
	dk := bedDeck(t)
	seeded := dk.bedRelays()
	var rebeds sync.WaitGroup
	dk.bedRefresh = func(context.Context) { // the resolver's answer, as the seam gives it (0.16.0 D-117)
		defer rebeds.Done()
		dk.setBedStations(seeded)
	}
	paths := []func(i int){
		func(i int) {
			if cmd := dk.stepBedRelay(1); cmd != nil {
				cmd()
			}
			_, _ = dk.selectedRelay(), dk.bedCarrying()
			dk.noteBedCarrying(i%2 == 0)
		},
		func(int) {
			rebeds.Add(1)
			dk.StationMoved(t.Context())
		},
	}
	var wg sync.WaitGroup
	var steps atomic.Int64
	for _, path := range paths { // the two paths (P10-02)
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
		rebeds.Wait()
		dk.StopProducer()
		close(done)
	}()
	apptest.WatchStalls(t, done, &steps, int64(apptest.DeadlockIterations*len(paths)), apptest.DeadlockBound*apptest.RaceSlowdown)
}
