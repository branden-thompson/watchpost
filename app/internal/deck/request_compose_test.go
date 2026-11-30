package deck

// request_compose_test.go — a location the operator may REQUEST must be a
// location the Composer can RESOLVE.
//
// 0.16.0 D-130 WIDENS THE LOOKUP PAST THE 25-SLOT POOL, and the Composer has to be
// widened with it. The hyper-local case, Rainbow CA, is inside the service
// radius and in neither the city nor the zip table. A `composeFor(deck, pool)`
// that resolves a card's Subject against the pool alone errors on a
// requested out-of-pool ref; the Director then declines it, and
// `Failed{Routed:true}` reads as deliberate and self-healing — so nothing is
// surfaced and the card vanishes after the window has closed as though it were
// scheduled.
//
// THAT IS 0.16.0 FR-3.3's NAMED TRAP VERBATIM: "an action must never be shown as taken
// unless the schedule took it."

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/report"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

func TestARequestedOutOfPoolLocationCanStillBeComposed(t *testing.T) {
	vista := snapshot.LocationRef{Label: "Vista, CA", Zip: "92084", Lat: 33.2, Lon: -117.24}
	// Rainbow is the HUM LEAD's own example: 14.7 mi from Oceanside, inside the
	// 25-mile radius, and absent from the pool.
	rainbow := snapshot.LocationRef{Label: "Rainbow, CA", Tag: "RAINBOW", Lat: 33.41031, Lon: -117.14781}

	dk := &Deck{mu: &sync.Mutex{}, pool: func() []snapshot.LocationRef { return []snapshot.LocationRef{vista} }}

	if _, ok := refFor(dk.pool, string(snapshot.Key(rainbow))); ok {
		t.Fatal("fixture: Rainbow must NOT be in the pool, or this test proves nothing")
	}

	dk.rememberRequested(rainbow)

	if _, ok := refFor(dk.resolvable, string(snapshot.Key(rainbow))); !ok {
		t.Error("a location the operator requested cannot be resolved by the Composer: " +
			"the card is minted, the window closes as if scheduled, the build fails and " +
			"Failed{Routed:true} swallows it — the operator is shown an action nothing took")
	}
	// AND THE POOL IS STILL THERE. Widening must not replace.
	if _, ok := refFor(dk.resolvable, string(snapshot.Key(vista))); !ok {
		t.Error("the pool's own locations stopped resolving")
	}
}

// AND THE PRODUCER IS NOT WIDENED WITH IT (0.16.0 D-72, D-40). What the Director may
// be OFFERED is the station's pool; what the Composer must be able to RESOLVE
// also includes what the operator asked for. Merging the two would let the
// Producer propose a location the station never chose.
func TestRememberingARequestDoesNotWidenWhatTheProducerOffers(t *testing.T) {
	vista := snapshot.LocationRef{Label: "Vista, CA", Zip: "92084", Lat: 33.2, Lon: -117.24}
	rainbow := snapshot.LocationRef{Label: "Rainbow, CA", Tag: "RAINBOW", Lat: 33.41031, Lon: -117.14781}

	dk := &Deck{mu: &sync.Mutex{}, pool: func() []snapshot.LocationRef { return []snapshot.LocationRef{vista} }}
	dk.rememberRequested(rainbow)

	for _, r := range dk.pool() {
		if r.Label == rainbow.Label {
			t.Error("the Producer may now offer a location the station's pool never held")
		}
	}
}

// AND THE SAME REQUEST TWICE DOES NOT GROW THE LIST. The operator re-requesting
// a location is ordinary; an unbounded list behind it is not (P10-02).
func TestARepeatedRequestIsRememberedOnce(t *testing.T) {
	rainbow := snapshot.LocationRef{Label: "Rainbow, CA", Tag: "RAINBOW", Lat: 33.41031, Lon: -117.14781}
	dk := &Deck{mu: &sync.Mutex{}, pool: func() []snapshot.LocationRef { return nil }}
	for range 5 {
		dk.rememberRequested(rainbow)
	}
	var n int
	for _, r := range dk.resolvable() {
		if r.Label == rainbow.Label {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the same request is held %d times, want 1", n)
	}
}

// AND requestCard REMEMBERS, which is the wiring that makes the rest true.
func TestRequestCardRemembersWhatItAsksFor(t *testing.T) {
	rainbow := snapshot.LocationRef{Label: "Rainbow, CA", Tag: "RAINBOW", Lat: 33.41031, Lon: -117.14781}
	dk := &Deck{mu: &sync.Mutex{}, pool: func() []snapshot.LocationRef { return nil }}
	dk.requestCard(rainbow, report.Everything(), 3) // no arbiter: the remembering must not depend on one

	if _, ok := refFor(dk.resolvable, string(snapshot.Key(rainbow))); !ok {
		t.Error("requestCard did not record the ref it asked the Director to schedule")
	}
}

// The schedule's own Composer uses it — the wiring, not just the set.
//
// THE TESTS ABOVE EXERCISE `resolvable` DIRECTLY and never ask what the
// schedule is handed, so reverting `compose: composeFor(deck, resolvable)` back
// to `pool` would leave every one of them green. A fix nothing drives is a fix
// that can be undone silently — pool_test.go's own `cutTo` wiring test guards
// the same way.
//
// A REAL DECK, BECAUSE A NIL ONE CANNOT TELL THE WIRINGS APART. `composeFor`
// refuses a nil deck BEFORE it resolves, so both wirings return "no audio deck"
// and the assertion would pass on either — which the control below catches.
func TestTheSchedulesComposerResolvesARequestedLocation(t *testing.T) {
	vista := snapshot.LocationRef{Label: "Vista, CA", Zip: "92084", Lat: 33.2, Lon: -117.24}
	rainbow := snapshot.LocationRef{Label: "Rainbow, CA", Tag: "RAINBOW", Lat: 33.41031, Lon: -117.14781}

	dk := &Deck{mu: &sync.Mutex{}, pool: func() []snapshot.LocationRef { return []snapshot.LocationRef{vista} },
		watch: func() []snapshot.LocationRef { return nil }}
	dk.rememberRequested(rainbow)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	deck, _ := offlineDeck(t)
	tick := &tickerDeck{muted: &atomic.Bool{}, seen: loadSeen(t.TempDir(), time.Hour), alerts: newAlertStore()}
	s := startSchedule(ctx, testArbiter(nil, func(tea.Msg) {}), nil,
		func() render.Clock { return render.Clock12 }, deck,
		dk.pool, dk.resolvable, dk.watch, tick, func(tea.Msg) {}, bedSeams{})
	if s == nil {
		t.Fatal("the schedule refused to start")
	}

	_, err := s.executors.compose(ctx, string(snapshot.Key(rainbow)), report.Everything())
	if err != nil && strings.Contains(err.Error(), "no watched location") {
		t.Errorf("the schedule's composer cannot resolve a requested location: %v — "+
			"the card builds to nothing, the decline is routed, and the operator is shown "+
			"an action nothing took (FR-3.3)", err)
	}

	// THE CONTROL: the pool-only wiring must fail, or the assertion above is
	// true of any wiring at all.
	poolOnly := composeFor(deck, dk.pool)
	if _, err := poolOnly(ctx, string(snapshot.Key(rainbow)), report.Everything()); err == nil ||
		!strings.Contains(err.Error(), "no watched location") {
		t.Errorf("the pool-only composer resolved a location the pool does not hold (%v); "+
			"this control is what proves the check above discriminates", err)
	}
}

// THE CAP EVICTS, AND ONLY PAST ITS OWN BOUND (0.16.0 D-152).
//
// THE TWO ENDS ARE OPPOSITE ENDS: this cap drops the OLDEST REMEMBERED while
// `Insert` sheds the LAST VISIBLE, and with the window's default slot those are
// not the same element. So the constant is sized to put eviction out of reach
// within a session rather than to track the schedule, and this pins both
// halves.
func TestTheRequestedListIsBoundedAndKeepsARealSessionsWorth(t *testing.T) {
	dk := &Deck{mu: &sync.Mutex{}, pool: func() []snapshot.LocationRef { return nil }}
	// A SESSION'S WORTH stays resolvable — the number an operator could plausibly
	// request before anything is forgotten.
	for i := range requestedCap {
		dk.rememberRequested(snapshot.LocationRef{
			Label: "Place " + string(rune('A'+i%26)) + string(rune('0'+i/26)),
			Lat:   33.0 + float64(i)/1000, Lon: -117.0 - float64(i)/1000,
		})
	}
	if got := len(dk.resolvable()); got != requestedCap {
		t.Fatalf("held %d of %d requested refs", got, requestedCap)
	}
	// AND IT IS BOUNDED: one past the cap evicts exactly one (P10-02).
	dk.rememberRequested(snapshot.LocationRef{Label: "One More", Lat: 34, Lon: -118})
	if got := len(dk.resolvable()); got != requestedCap {
		t.Errorf("the list grew to %d; it is bounded at %d", got, requestedCap)
	}
	if _, ok := refFor(dk.resolvable, string(snapshot.Key(snapshot.LocationRef{Label: "One More", Lat: 34, Lon: -118}))); !ok {
		t.Error("the newest request was evicted instead of the oldest")
	}
}
