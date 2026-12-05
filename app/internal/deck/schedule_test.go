package deck

import (
	"context"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/app/internal/runshare"
	"github.com/branden-thompson/watchpost/domains/globalfeed"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/modes/tty/console"
	"github.com/branden-thompson/watchpost/platform/lineup"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	"strconv"
	"sync"
)

// scheduleUnderTest starts a schedule over a silent arbiter and returns it with
// a count of everything the band was told.
func scheduleUnderTest(t *testing.T, ctx context.Context) (*schedule, *atomic.Int64) {
	t.Helper()
	var band atomic.Int64
	nar := testArbiter(nil, func(tea.Msg) { band.Add(1) })
	tick := &tickerDeck{muted: &atomic.Bool{}, seen: loadSeen(t.TempDir(), time.Hour), alerts: newAlertStore()}
	s := startSchedule(ctx, nar, nil, func() render.Clock { return render.Clock12 }, nil, nil, nil, nil, tick, nil, bedSeams{})
	if s == nil {
		t.Fatal("the schedule refused to start over a valid arbiter")
	}
	return s, &band
}

// T3.2a's WHOLE CLAIM: the schedule runs and a listener notices nothing.
//
// With no arrival, the Lineup is empty, `settle` has nothing to promote and no
// effect is produced — so the executors are never reached and the band is never
// written. Asserted rather than assumed, because "it changes nothing" is exactly
// the kind of claim that is believed without being checked.
func TestTheRunningScheduleTouchesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s, band := scheduleUnderTest(t, ctx)

	// Ticks are what it does today, so drive several rather than waiting on the
	// real one-second cadence: the point is that MANY ticks still produce
	// nothing, not that one does.
	for i := 0; i < 50; i++ {
		s.pump.send(ctx, lineup.Tick{Now: time.Now().Add(time.Duration(i) * time.Minute)})
	}
	s.stop()

	if got := band.Load(); got != 0 {
		t.Errorf("the schedule wrote to the band %d times while driving nothing — "+
			"T3.2a's claim is that a listener notices nothing", got)
	}
	// THE INSTRUMENT MUST BE ABLE TO COUNT, or "zero" means nothing. A counter
	// wired to the wrong place reports a perfect silence it cannot hear.
	band.Add(1)
	if band.Load() != 1 {
		t.Fatal("the band counter does not count; the zero above proved nothing")
	}
}

// A SCHEDULE'S WHOLE LIFE LEAVES NO GOROUTINE BEHIND.
//
// WHAT THIS DOES AND DOES NOT PIN, stated because the difference matters. It
// measures that nothing is LEAKED across start-to-stop. It does NOT pin that
// `stop` waits for the tick goroutine specifically: removing that wait leaves
// this green, checked by removing it. The wait is still right — the tick
// goroutine sends to the pump, and a sender outliving what it writes to is the
// shape the Linux race gate fails on — but it is not
// OBSERVABLE here, because `pump.send` already gives up on cancellation, so the
// goroutine returns promptly either way. Claiming this test pins the ordering
// would be claiming coverage that does not exist.
func TestAScheduleLeavesNoGoroutineBehind(t *testing.T) {
	settle := func() int {
		for i := 0; i < 50; i++ {
			runtime.GC()
			time.Sleep(2 * time.Millisecond)
		}
		return runtime.NumGoroutine()
	}
	before := settle()

	// NO EXTERNAL CANCEL — `stop` must be the only thing that shuts this down.
	// Cancelling the context here would let the goroutines exit on that instead,
	// so the count returns to baseline no matter what `stop` does — green with
	// `stop` gutted entirely,
	// which is a leak detector that cannot detect a leak.
	s, _ := scheduleUnderTest(t, context.Background())
	s.pump.send(context.Background(), lineup.Tick{Now: time.Now()})
	s.stop()

	if after := settle(); after > before {
		t.Errorf("goroutines went from %d to %d across a schedule's whole life — "+
			"something the schedule started was never waited for", before, after)
	}
}

// A SCHEDULE WITHOUT AN ARBITER DOES NOT START, and does not panic.
//
// There is nothing to perform through, so the honest answer is no schedule —
// and `stop` on that nil must be safe, because stopAll calls it unconditionally
// on a station that never had audio.
func TestNoArbiterMeansNoSchedule(t *testing.T) {
	tick := &tickerDeck{muted: &atomic.Bool{}, seen: loadSeen(t.TempDir(), time.Hour), alerts: newAlertStore()}
	if s := startSchedule(context.Background(), nil, nil, func() render.Clock { return render.Clock12 }, nil, nil, nil, nil, tick, nil, bedSeams{}); s != nil {
		t.Error("a schedule was built with nothing to perform through")
	}
	// No Producer means no schedule either. The rail would have nothing to
	// read, and a schedule that cannot receive an arrival is a station that
	// silently never sounds a hazard.
	nar := testArbiter(nil, func(tea.Msg) {})
	if s := startSchedule(context.Background(), nar, nil, func() render.Clock { return render.Clock12 }, nil, nil, nil, nil, nil, nil, bedSeams{}); s != nil {
		t.Error("a schedule was built with no producer to hear from")
	}
	var none *schedule
	none.stop() // must not panic: stopAll calls this on an audio-less station
}

// EveryTick RUNS ON THE INTERVAL AND STOPS WITH THE CONTEXT.
//
// It carries the single P10-02 exemption for every poller, so it is worth more
// than any one of them: a defect here is a defect in every poller at once.
func TestEveryTickRunsUntilTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var runs atomic.Int64
	done := make(chan struct{})
	go func() {
		defer close(done)
		runshare.EveryTick(ctx, time.Millisecond, func(time.Time) { runs.Add(1) })
	}()
	for deadline := time.Now().Add(2 * time.Second); runs.Load() < 3; {
		if time.Now().After(deadline) {
			t.Fatalf("EveryTick ran %d times in two seconds on a 1 ms interval", runs.Load())
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("EveryTick did not return when the context ended — every poller built on it leaks")
	}
	after := runs.Load()
	time.Sleep(20 * time.Millisecond)
	if got := runs.Load(); got != after {
		t.Errorf("EveryTick ran %d more times after returning", got-after)
	}
}

// A NON-POSITIVE INTERVAL IS REFUSED, not spun on.
//
// A zero interval would make this a busy loop burning a core for the life of the
// station — and time.NewTicker panics on it outright, which would take the app
// down from a config value.
func TestEveryTickRefusesANonPositiveInterval(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Second} {
		done := make(chan struct{})
		go func() {
			defer close(done)
			runshare.EveryTick(context.Background(), d, func(time.Time) {
				t.Errorf("EveryTick(%v) ran its function", d)
			})
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatalf("EveryTick(%v) did not return", d)
		}
	}
}

// THE DIRECTOR'S TUNE NEVER LIFTS THE ALERT DUCK (T3.2b, 0.14.0 PD-1).
//
// Every tune the Director asks for is AUTOMATIC — a dwell elapsed, a cycle
// ended — and nobody pressed anything. Lifting the dip on an automatic
// transition brings the next location's report in at full volume over a
// breaking alert still reading. The duck has one owner (T2.3), and this asserts
// the absorb keeps it.
func TestTheDirectorsTuneLeavesTheDuckAlone(t *testing.T) {
	v := &scriptVoice{dur: time.Millisecond}
	nar := testArbiter(v, nil)
	nar.mc.giveWay() // an alert is reading: the bed is down
	if !nar.mc.givenWay() {
		t.Fatal("the fixture did not dip the bed, so this proves nothing")
	}

	var tuned []string
	x := newExecutors(executors{
		voice: nar, clock: func() render.Clock { return render.Clock12 }, now: time.Now,
		mc: nar.mc, audible: func() bool { return true },
		alert:     func(string) (globalfeed.Event, bool) { return globalfeed.Event{}, false },
		mark:      func(string) {},
		readAloud: func(string) bool { return false },
		muted:     func() bool { return false },
		report:    func(lineup.Effect, string) {},
		cutTo:     func(ref string) { tuned = append(tuned, ref) },
	})
	if x == nil {
		t.Fatal("the executors refused to build with every seam supplied")
	}

	x.run(context.Background(), lineup.Tune{Ref: "somewhere"})

	if len(tuned) != 1 || tuned[0] != "somewhere" {
		t.Fatalf("the tune did not reach the bed: %v", tuned)
	}
	if !nar.mc.givenWay() {
		t.Error("the Director's tune lifted the alert duck; the next location would come in at full " +
			"volume over an alert that is still reading")
	}
}

// A TUNE THAT NAMES NOTHING IS DECLINED, not guessed at.
func TestATuneWithNoLocationIsDeclined(t *testing.T) {
	nar := testArbiter(&scriptVoice{dur: time.Millisecond}, nil)
	var declined int
	var tuned int
	x := newExecutors(executors{
		voice: nar, clock: func() render.Clock { return render.Clock12 }, now: time.Now,
		mc: nar.mc, audible: func() bool { return true },
		alert:     func(string) (globalfeed.Event, bool) { return globalfeed.Event{}, false },
		mark:      func(string) {},
		readAloud: func(string) bool { return false },
		muted:     func() bool { return false },
		report:    func(lineup.Effect, string) { declined++ },
		cutTo:     func(string) { tuned++ },
	})
	x.run(context.Background(), lineup.Tune{})
	if tuned != 0 {
		t.Error("a tune naming no location reached the bed")
	}
	if declined != 1 {
		t.Errorf("a tune naming no location was not reported as declined (%d)", declined)
	}
}

// TestTheProducersReachTheSchedule — the wiring, asserted where it lives.
//
// 0.14.0 D-12: A PIN STARTS WHERE THE HUMAN STARTS. Every other test in this package
// builds its own Director and executors and drives them directly, so all of them
// stay green if startSchedule never connects the real producers — and the
// station would then run with a rail nothing ever reaches, reading no hazard at
// all, silently. That is the inert-Settings-row defect with a much worse blast
// radius, so it is pinned against the wiring function itself.
func TestTheProducersReachTheSchedule(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	nar := testArbiter(nil, func(tea.Msg) {})
	// A voiceless station falls back to breakingHold (5 s) per part, and this
	// test is about the WIRE, not the pacing.
	nar.sleep = func(ctx context.Context, _ time.Duration) bool { return ctx.Err() == nil }
	tick := &tickerDeck{muted: &atomic.Bool{}, seen: loadSeen(t.TempDir(), time.Hour), alerts: newAlertStore()}
	deck := &radioDeck{}
	s := startSchedule(ctx, nar, nil, func() render.Clock { return render.Clock12 }, deck, nil, nil, nil, tick, nil, bedSeams{})
	if s == nil {
		t.Fatal("the schedule refused to start over a valid arbiter and producer")
	}
	defer s.stop()

	tick.mu.Lock()
	toTicker := tick.emit
	tick.mu.Unlock()
	if toTicker == nil {
		t.Error("the ticker has nowhere to send its arrivals; the alert rail would never read a hazard")
	}
	deck.mu.Lock()
	toDeck := deck.emit
	deck.mu.Unlock()
	if toDeck == nil {
		t.Error("the deck has nowhere to report the bed; the Watchlist advance would silently stop")
	}

	// An arrival actually reaches the read.
	//
	// ASSERTING ONLY THAT emit IS NON-NIL IS NOT ENOUGH: `schedule.carry`'s body
	// could be replaced with `_ = ev` — every producer event dropped, the rail
	// dead, no hazard ever read — with the whole app package still green. A
	// NON-NIL POINTER TO A NO-OP IS THE SAME SILENCE as missing wiring, which is
	// 0.14.0 D-12 one layer further out.
	//
	// Driven from the PRODUCER, so the assertion covers the whole wire:
	// startTakeover -> carry -> pump -> Director -> build -> compose -> speak,
	// and the mark at the end of it is the producer's own store closing the
	// loop. Nothing short of the full path can turn that flag true.
	ev := globalfeed.Event{ID: "rt1", Source: "NWS", Class: globalfeed.ClassSevereWx,
		Type: "Tornado Warning", Location: "Bonsall, CA", Severity: globalfeed.SevRed,
		At: time.Now().Add(-time.Minute), Until: time.Now().Add(time.Hour)}
	tick.startTakeover([]globalfeed.Event{ev})
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		if tick.seen.set()[ev.ID] {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Error("an arrival never reached the read: the producer offered it, and nothing in the schedule acted on it")
}

// 0.16.0 D-54: THE PRODUCTION WIRING, DRIVEN — tests that set the seams by hand cannot
// see it.
//
// The unit tests for the top-off set `x.propose` themselves and pass
// `Settings{Depth: 2}` themselves, so deleting BOTH production wirings —
// `propose: proposeFrom(watch)` and `Depth: tty.MainTrackSlots` — changes no
// assertion there. That is P-1's stubbed seam.
//
// So this drives `startSchedule` itself and watches what the CONSOLE is
// published, which is the only path an operator will ever see.
func TestTheScheduleTopsTheLineUpOffToTheConsolesWindow(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// MORE LOCATIONS THAN SLOTS, deliberately: it pins the depth as a CEILING
	// rather than "however many the listener happens to watch".
	var refs []snapshot.LocationRef
	for i := 0; i < console.MainTrackSlots+4; i++ {
		refs = append(refs, snapshot.LocationRef{
			Label: "Town " + strconv.Itoa(i) + ", CA", Zip: "9200" + strconv.Itoa(i%10),
			Lat: 33 + float64(i)/100, Lon: -117 - float64(i)/100, TZ: "America/Los_Angeles"})
	}

	// THE DEEPEST LINE-UP EVER PUBLISHED, not the latest one.
	//
	// A POLL OF `last` WOULD MEASURE THE WRONG THING. This runs with a NIL DECK,
	// so every card fails to compose the moment it is built, and 0.16.0 D-67's cool-off
	// keeps a routed failure from being re-admitted at pump speed — so the track
	// drains, and a poll that caught ten cards in flight would be measuring
	// churn, not the top-off.
	//
	// Its SUBJECT is the top-off — that the Director fills the console's window
	// when the producer offers — and that happens once, at the first publish
	// after the programme starts. So the peak is what to watch, and watching it
	// at the publish rather than by polling also removes the race a poll carries.
	var mu sync.Mutex
	var last lineup.Lineup
	deepest := 0
	publish := func(m tea.Msg) {
		lm, ok := m.(console.LineupMsg)
		if !ok {
			return
		}
		mu.Lock()
		last = lm.Lineup
		deepest = max(deepest, len(lm.Lineup.Projection(lineup.MainTrack)))
		mu.Unlock()
	}
	nar := testArbiter(nil, func(tea.Msg) {})
	tick := &tickerDeck{muted: &atomic.Bool{}, seen: loadSeen(t.TempDir(), time.Hour), alerts: newAlertStore()}
	s := startSchedule(ctx, nar, nil, func() render.Clock { return render.Clock12 }, nil,
		func() []snapshot.LocationRef { return refs }, func() []snapshot.LocationRef { return refs },
		func() []snapshot.LocationRef { return refs }, tick, publish, bedSeams{})
	if s == nil {
		t.Fatal("the schedule refused to start")
	}

	// Starting the programme is what lets the track advance (0.14.0 DR-3), and the
	// publish that follows is what asks the producer.
	s.carry(lineup.Aired{To: lineup.AirProgramme}) // the console holds the air (0.16.0 D-74)
	s.carry(lineup.Powered{To: lineup.Running})

	deadline := time.Now().Add(10 * time.Second)
	var got int
	for time.Now().Before(deadline) {
		mu.Lock()
		got = deepest
		mu.Unlock()
		if got >= console.MainTrackSlots {
			break
		}
		runtime.Gosched()
		time.Sleep(5 * time.Millisecond)
	}
	if got != console.MainTrackSlots {
		t.Fatalf("the line-up published to the console held %d cards at its deepest; the console draws %d slots and the Director fills them",
			got, console.MainTrackSlots)
	}

	// It never goes past it. The chain is Publish -> Offered -> fill ->
	// Publish, so a depth that never satisfies would spin for ever and the
	// line-up would run away.
	//
	// THE DEPTH IS A CEILING, NOT A FIXED LEVEL: the station is LIVE here, so
	// cards take the air and leave, and the count sits at nine as often as ten
	// while the top-off refills behind them. Asserting equality would race the
	// programme the test is watching.
	deadline = time.Now().Add(250 * time.Millisecond)
	for time.Now().Before(deadline) {
		mu.Lock()
		after := len(last.Projection(lineup.MainTrack))
		mu.Unlock()
		if after > console.MainTrackSlots {
			t.Fatalf("the line-up ran past the console's window: %d", after)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// A PROPOSAL AND A ROTATION READ ARE ONE CARD, NOT TWO.
//
// `ReadID` is a pure function of the ref, and that IS the no-double-speak
// mechanism (0.16.0 FR-2.5) — but only while BOTH paths key a location the same way.
// Proposals keyed by Label instead of `snapshot.Key` would read a place twice:
// once because the producer offered it, once because the deck reported it
// needed reading.
func TestAProposalAndARotationReadShareOneIdentity(t *testing.T) {
	ref := snapshot.LocationRef{Label: "Oceanside, CA", Zip: "92057", Lat: 33.1959, Lon: -117.3795, TZ: "America/Los_Angeles"}
	ps := proposeFrom(func() []snapshot.LocationRef { return []snapshot.LocationRef{ref} })()
	if len(ps) != 1 {
		t.Fatalf("one watched location is one proposal; got %d", len(ps))
	}

	d := lineup.New(lineup.Settings{Max: 5, Depth: 4}, execNow)
	d, _ = d.Step(lineup.Aired{To: lineup.AirProgramme}) // the console holds the air (0.16.0 D-74)
	d, _ = d.Step(lineup.Powered{To: lineup.Running})
	d, _ = d.Step(lineup.Offered{Proposals: ps})
	if n := len(d.Lineup().Projection(lineup.MainTrack)); n != 1 {
		t.Fatalf("the offer must be taken; got %d cards", n)
	}

	// The deck now reports the SAME location needs a read, keyed its own way.
	d, _ = d.Step(lineup.NeedsRead{Ref: string(snapshot.Key(ref)), Headline: ref.Label})

	if n := len(d.Lineup().Projection(lineup.MainTrack)); n != 1 {
		t.Errorf("a location offered and then reported is ONE card; the schedule holds %d, so it would be read twice", n)
	}
}

// THE OPERATOR'S FIRST JOURNEY, end to end: arrive at an empty console, press
// the control, and watch the line-up fill.
//
// IT IS THE FIRST THING ANYONE DOES. The console opens on a STOPPED station
// showing "(nothing scheduled)", which is CORRECT — 0.14.0 DR-3 makes admission a
// promise to read, so a stopped programme must not accumulate a rotation nobody
// can drop. But "correct and empty" is indistinguishable from "broken and
// empty" from the operator's chair, so this proves which one it is.
//
// IT DRIVES THE REAL CONTROL, `mastercontrol.GoOnAir`, which is what the
// console's SHIFT+ENTER reaches — not `carry(Powered{...})` directly, because
// that would skip the very wiring the journey depends on.
func TestGoingOnAirFillsAnEmptyLineUp(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var refs []snapshot.LocationRef
	for i := 0; i < console.MainTrackSlots; i++ {
		refs = append(refs, snapshot.LocationRef{
			Label: "Town " + strconv.Itoa(i) + ", CA", Zip: "9210" + strconv.Itoa(i%10),
			Lat: 33 + float64(i)/100, Lon: -117 - float64(i)/100, TZ: "America/Los_Angeles"})
	}
	// THE DEEPEST EVER PUBLISHED, for the reason the top-off test states: the deck
	// is nil, so every card fails to compose, and without 0.16.0 D-67's bound the
	// failures refill the track fast enough that a poll always catches ten.
	var mu sync.Mutex
	var last lineup.Lineup
	deepest := 0
	publish := func(m tea.Msg) {
		if lm, ok := m.(console.LineupMsg); ok {
			mu.Lock()
			last = lm.Lineup
			deepest = max(deepest, len(lm.Lineup.Projection(lineup.MainTrack)))
			mu.Unlock()
		}
	}
	nar := testArbiter(nil, func(tea.Msg) {})
	tick := &tickerDeck{muted: &atomic.Bool{}, seen: loadSeen(t.TempDir(), time.Hour), alerts: newAlertStore()}
	s := startSchedule(ctx, nar, nil, func() render.Clock { return render.Clock12 }, nil,
		func() []snapshot.LocationRef { return refs }, func() []snapshot.LocationRef { return refs },
		func() []snapshot.LocationRef { return refs }, tick, publish, bedSeams{})
	if s == nil {
		t.Fatal("the schedule refused to start")
	}
	nar.mc.mu.Lock()
	nar.mc.carry = s.carry
	nar.mc.mu.Unlock()

	// THE CONSOLE OPENS EMPTY, and that is the state being left.
	mu.Lock()
	held := len(last.Projection(lineup.MainTrack))
	mu.Unlock()
	if held != 0 {
		t.Fatalf("a stopped station schedules nothing; it held %d", held)
	}

	// SHIFT+ENTER, through the control the console actually calls.
	nar.mc.GoOnAir()

	deadline := time.Now().Add(10 * time.Second)
	var got int
	for time.Now().Before(deadline) {
		mu.Lock()
		got = deepest
		mu.Unlock()
		if got >= console.MainTrackSlots {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got != console.MainTrackSlots {
		t.Errorf("going ON AIR must fill the line-up the console draws; it reached %d of %d",
			got, console.MainTrackSlots)
	}
}

// The pool fills the console's window, end to end.
//
// THE PROPERTY IS 0.16.0 F-82's, MEASURED: `ReadID` is a pure function of the ref and
// the lineup refuses a duplicate identity, so the schedule can never be deeper
// than the number of DISTINCT places its producer offers. The listener's
// watchlist offers three; the station's pool offers twenty-five, and the console
// draws ten.
//
// IT DRIVES `startSchedule` ITSELF, through the pool seam the deck's wiring
// passes it — the 0.16.0 D-54 shape, because a unit test that hands the Director its
// own proposals proves nothing about what the station will actually offer.
func TestTheStationsPoolFillsTheConsolesWindow(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dk := &Deck{mu: &sync.Mutex{}, pool: bonsallPool(apptest.IndexForTest(t)), watch: func() []snapshot.LocationRef { return nil }}

	var mu sync.Mutex
	deepest := 0
	publish := func(m tea.Msg) {
		if lm, ok := m.(console.LineupMsg); ok {
			mu.Lock()
			deepest = max(deepest, len(lm.Lineup.Projection(lineup.MainTrack)))
			mu.Unlock()
		}
	}
	nar := testArbiter(nil, func(tea.Msg) {})
	tick := &tickerDeck{muted: &atomic.Bool{}, seen: loadSeen(t.TempDir(), time.Hour), alerts: newAlertStore()}
	s := startSchedule(ctx, nar, nil, func() render.Clock { return render.Clock12 }, nil,
		dk.pool, dk.resolvable, dk.watch, tick, publish, bedSeams{})
	if s == nil {
		t.Fatal("the schedule refused to start")
	}
	s.carry(lineup.Aired{To: lineup.AirProgramme}) // the console holds the air (0.16.0 D-74)
	s.carry(lineup.Powered{To: lineup.Running})

	deadline := time.Now().Add(10 * time.Second)
	got := 0
	for time.Now().Before(deadline) {
		mu.Lock()
		got = deepest
		mu.Unlock()
		if got >= console.MainTrackSlots {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got != console.MainTrackSlots {
		t.Errorf("the station's pool fills the console's %d slots; it reached %d", console.MainTrackSlots, got)
	}
}

// THE MONITOR'S ROTATION RESOLVES AGAINST THE LISTENER'S WATCHLIST (0.16.0 D-76).
//
// `propose` and `compose` read the station's pool, because a Director
// scheduling a location its own Composer cannot resolve gets it benched by
// 0.16.0 D-67's cool-off. `cutTo` does NOT: it serves `advanceBed` — the operator's own
// rotation, moving through their own watchlist. Built from the pool, a watched
// location outside it stops resolving, and the tune dies as
// `schedule:tune-unknown` with nothing said.
func TestTheCutOverResolvesAgainstTheWatchlistNotThePool(t *testing.T) {
	// A LISTENER WATCHING SOMEWHERE THE STATION DOES NOT REACH — the HUM LEAD's
	// own case: Lone Pine, listened to from a station in Bonsall.
	lonePine := snapshot.LocationRef{Label: "Lone Pine, CA", Lat: 36.6060, Lon: -118.0640}
	bishop := snapshot.LocationRef{Label: "Bishop, CA", Lat: 37.3614, Lon: -118.3951}
	watch := func() []snapshot.LocationRef { return []snapshot.LocationRef{bishop, lonePine} }

	pool := bonsallPool(apptest.IndexForTest(t))

	// THE FIXTURE IS ASSERTED FIRST: Lone Pine really is outside the station's
	// pool, so resolving it can only come from the watchlist.
	for _, r := range pool() {
		if r.Label == lonePine.Label {
			t.Fatal("the fixture's location is inside the pool; it pins nothing")
		}
	}
	if _, ok := refFor(pool, string(snapshot.Key(lonePine))); ok {
		t.Fatal("the pool must not resolve it, or this test proves nothing")
	}
	if _, ok := refFor(watch, string(snapshot.Key(lonePine))); !ok {
		t.Fatal("the monitor's rotation resolves a watched location against the WATCHLIST")
	}

	// The wiring uses the right one, driven through `startSchedule` itself.
	//
	// THE ASSERTIONS ABOVE ARE NOT ENOUGH. They compare the two lists and prove
	// nothing about which one `cutTo` is built from — so swapping the wiring to the
	// pool survives them. The same shape as the pool seam's: a call site cannot be
	// asserted, so the test has to drive it.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	t.Setenv("WATCHPOST_MAINTRACK", "dark") // so a tune the deck accepts reports it
	deck, _ := offlineDeck(t)
	deck.pref = tty.ModeSynth
	tick := &tickerDeck{muted: &atomic.Bool{}, seen: loadSeen(t.TempDir(), time.Hour), alerts: newAlertStore()}
	s := startSchedule(ctx, testArbiter(nil, func(tea.Msg) {}), nil,
		func() render.Clock { return render.Clock12 }, deck, pool, pool, watch, tick, func(tea.Msg) {}, bedSeams{})
	if s == nil {
		t.Fatal("the schedule refused to start")
	}
	// OBSERVED AT THE DECK, after the schedule has wired itself: a tune that
	// RESOLVED reports the need it found, and a tune that did not resolve
	// reports nothing at all (`schedule:tune-unknown`, silently — which is
	// exactly how a wrong wiring hides).
	var mu sync.Mutex
	var tuned []string
	deck.mu.Lock()
	deck.emit = func(ev lineup.Event) {
		if n, ok := ev.(lineup.NeedsRead); ok {
			mu.Lock()
			tuned = append(tuned, n.Ref)
			mu.Unlock()
		}
	}
	deck.mu.Unlock()
	// THE MONITOR ASKS FOR THE WATCHED LOCATION, which only the watchlist holds.
	// A ROTATION OF TWO, so there is somewhere to move ON to: the bed advances
	// from Bishop to Lone Pine, and only the watchlist can resolve either.
	s.carry(lineup.Programme{
		Watchlist: []string{string(snapshot.Key(bishop)), string(snapshot.Key(lonePine))},
		Dwell:     time.Minute,
	})
	s.carry(lineup.Monitored{Running: true})
	s.carry(lineup.Tuned{Ref: string(snapshot.Key(bishop)), Live: true})
	s.carry(lineup.Ended{})

	deadline := time.Now().Add(5 * time.Second)
	want := string(snapshot.Key(lonePine))
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(tuned)
		mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	mu.Lock()
	got := append([]string(nil), tuned...)
	mu.Unlock()
	if len(got) == 0 || got[0] != want {
		t.Errorf("the cut-over never reached the watched location; the deck was asked for %v, want %q", got, want)
	}
}
