package deck

import (
	"context"
	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/domains/locations"
	"github.com/branden-thompson/watchpost/domains/locations/geodata"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/domains/radio/stream"
	"github.com/branden-thompson/watchpost/modes/tty/console"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/lineup"
	"github.com/branden-thompson/watchpost/platform/units"
)

func bedDeck(t *testing.T) *Deck {
	t.Helper()
	tbl, err := stream.LoadTable()
	if err != nil {
		t.Fatal(err)
	}
	at := bonsallAt()
	dk := &Deck{mu: &sync.Mutex{}, idx: apptest.IndexForTest(t), relayTable: tbl, station: stationSeam(at, config.DefaultServiceRadiusMi)}
	dk.bedRadiusMi = config.DefaultBedRadiusMi
	// THE RESOLVED LIST, SEEDED (0.16.0 D-117). The selector walks what actually STREAMS
	// near the station, and finding that out is a network question the resolver
	// answers — so a unit test supplies the answer and tests what is done with it.
	// The shape is the resolver's own: the embedded table, fenced, with a mount
	// each so nothing is dropped as unplayable.
	near := tbl.Within(at.Lat, at.Lon, config.DefaultBedRadiusMi)
	seeded := make([]stream.Station, 0, len(near))
	for _, n := range near {
		seeded = append(seeded, stream.Station{Transmitter: n.Transmitter, KM: n.KM,
			Mounts: []stream.Mount{{URL: "http://example.invalid/" + n.Callsign}}})
	}
	dk.bedStations = seeded
	return dk
}

// THE SELECTOR WALKS THE STATION'S FENCE, NOT THE LISTENER'S WATCHLIST (0.16.0 D-78).
//
//	"Lone Pine's 'Fresno' relay is completely inappropriate for being the relay"
//	 — HUM LEAD, 2026-09-10
//
// WHAT IT WALKS IS MEASURED: a 100-mile fence around Bonsall reaches eight
// transmitters, which is why the fence is 100 and not the 25-mile service radius
// that would leave this control with one thing to select.
func TestTheBedSelectorWalksTheStationsFence(t *testing.T) {
	dk := bedDeck(t)
	relays := dk.bedRelays()
	if len(relays) < 6 {
		t.Fatalf("the station's fence reaches a real choice; got %d", len(relays))
	}
	// NEAREST FIRST, and all of them inside the fence.
	for _, n := range relays {
		if mi := units.MilesOf(n.KM); mi > config.DefaultBedRadiusMi+0.001 {
			t.Errorf("%s is %.1f mi out and the fence is %v", n.Callsign, mi, config.DefaultBedRadiusMi)
		}
	}
	// AND A STATION WITH NO EPICENTRE HAS NOTHING TO CHOOSE BETWEEN, rather than
	// the whole country.
	bare := &Deck{mu: &sync.Mutex{}, relayTable: dk.relayTable}
	if got := bare.bedRelays(); len(got) != 0 {
		t.Errorf("no transmitter is no region; got %d relays", len(got))
	}
}

// THE ARROWS MOVE THE SELECTION, AND THEY WRAP.
//
// A SELECTOR THAT STOPPED AT THE ENDS would leave the operator pressing a key
// that does nothing and wondering which of the two reasons it was.
func TestSteppingTheBedWrapsBothWays(t *testing.T) {
	dk := bedDeck(t)
	n := len(dk.bedRelays())
	if n < 2 {
		t.Fatalf("the fixture needs somewhere to step; got %d relays", n)
	}
	if cmd := dk.stepBedRelay(-1); cmd != nil {
		cmd()
	}
	if dk.bedPick != n-1 {
		t.Errorf("stepping back from the first wraps to the last; got %d of %d", dk.bedPick, n)
	}
	if cmd := dk.stepBedRelay(1); cmd != nil {
		cmd()
	}
	if dk.bedPick != 0 {
		t.Errorf("and forward from the last wraps to the first; got %d", dk.bedPick)
	}
	// A STATION WITH NO RELAYS IS A NO-OP, never a panic or a negative index.
	bare := &Deck{mu: &sync.Mutex{}, relayTable: dk.relayTable}
	_ = bare.stepBedRelay(1)
	if bare.bedPick != 0 {
		t.Errorf("a fence with nothing in it selects nothing; got %d", bare.bedPick)
	}
}

// THE ROW READS THE WAY THE REFERENCE DRAWS IT.
//
//	[ ← ] KIG78 Coachella CA 162.400 MHz · 41mi from TOWER GPS  [ → ]
func TestTheRelayRowNamesTheTransmitter(t *testing.T) {
	dk := bedDeck(t)
	got := relayLine(dk.bedRelays()[0])
	for _, want := range []string{"MHz", "mi from TOWER GPS"} {
		if !strings.Contains(got, want) {
			t.Errorf("the relay row is missing %q: %q", want, got)
		}
	}
	if strings.HasPrefix(got, " ") || strings.Contains(got, "  ") {
		t.Errorf("the row carries a stray gap: %q", got)
	}
}

// AND THE TWO PUBLISHERS AGREE ABOUT WHETHER THE BED IS CARRYING.
//
// The Director publishes it and the selector publishes it, and a selector that
// GUESSED would flicker the row between them. It is recorded from the Director,
// never decided here.
func TestTheSelectorReportsWhatTheDirectorSaidAboutCarrying(t *testing.T) {
	dk := bedDeck(t)
	if dk.bedCarrying() {
		t.Error("a station that has been told nothing is not carrying")
	}
	dk.noteBedCarrying(true)
	if !dk.bedCarrying() {
		t.Error("what the Director said is what the selector reports")
	}
}

// THE OPERATOR'S CHOICE STICKS (0.16.0 F-98, D-90).
//
// The row names the relay the operator chose and keeps naming it, so the operator
// can be sure which bed relay is selected.
//
// THE MECHANISM: two publishers of BedMsg. `stepBedRelay` sends the relay it
// tuned; the SETTLE sends `describeBed(v.Bed)` — the DIRECTOR's bed ref, a
// watchlist LOCATION key the station's relay selector never touches — and a
// settle happens on every tick. A settle that ignores the operator overwrites the
// selection with "" about a second after every keypress.
//
// It is the same two-publisher problem `noteBedCarrying` solves for `Carrying`,
// solved here for the relay itself.
func TestTheOperatorsRelayChoiceSurvivesTheNextSettle(t *testing.T) {
	dk := bedDeck(t)
	if cmd := dk.stepBedRelay(1); cmd != nil {
		cmd()
	}
	chose := dk.selectedRelay()
	if chose == "" {
		t.Fatalf("the fixture selected nothing, so this test cannot fail")
	}

	// THE SETTLE, WITH THE DIRECTOR'S BED UNTUNED — which is the ordinary state of
	// a station whose operator is choosing a relay before going on the air.
	var got []console.BedMsg
	b := newBench(t, &scriptVoice{})
	b.x.publish = func(m tea.Msg) {
		if bm, ok := m.(console.BedMsg); ok {
			got = append(got, bm)
		}
	}
	b.x.bedLabel = func(string) string { return "" }
	b.x.selected = dk.selectedRelay
	b.x.run(context.Background(), lineup.Publish{})

	if len(got) != 1 {
		t.Fatalf("a settle tells the console about the bed exactly once; got %d", len(got))
	}
	if got[0].Relay != chose {
		t.Errorf("the settle overwrote the operator's choice:\n  chose:     %q\n  published: %q\n"+
			"a row that reverts a second after every keypress gives the operator no way to know "+
			"which relay they have", chose, got[0].Relay)
	}
}

// A STATION NOBODY HAS TOUCHED HAS CHOSEN NOTHING, and says so (mY4).
//
// `bedPick` CANNOT STAND IN FOR THE CHOICE, which is the whole reason `bedRelay`
// exists: an index's zero value is a REAL relay, so a selector that reported
// `relays[bedPick]` would name the nearest transmitter as though the operator had
// picked it — claiming a tune that never happened, on the row whose entire job is
// to say which relay the station is on.
//
// THE STUB IN THE TEST BELOW CANNOT CATCH THIS. It hands `describeBed` a
// `func() string { return "" }`, which asserts the FALLBACK and says nothing about
// whether the real implementation returns "".
func TestAStationNobodyHasTouchedHasChosenNoRelay(t *testing.T) {
	dk := bedDeck(t)
	if len(dk.bedRelays()) == 0 {
		t.Fatalf("the fixture reaches no relays, so there is nothing to wrongly report")
	}
	if got := dk.selectedRelay(); got != "" {
		t.Errorf("an untouched station reports %q as the operator's choice; nothing has been tuned, "+
			"and bedPick's zero value is a real relay rather than an absent one", got)
	}
	// AND THE FIRST KEYPRESS IS WHAT MAKES IT AN ANSWER.
	if cmd := dk.stepBedRelay(1); cmd != nil {
		cmd()
	}
	if got := dk.selectedRelay(); got == "" {
		t.Errorf("the operator stepped the selector and it still reports no choice")
	}
}

// AND A STATION WHOSE OPERATOR HAS CHOSEN NOTHING STILL NAMES THE DIRECTOR'S BED.
//
// The fallback is not dead code: until the operator touches the selector, what the
// bed is carrying is the monitor's rotation, and that is the only honest answer.
func TestAnUnchosenRelayLeavesTheDirectorsBedOnTheRow(t *testing.T) {
	var got []console.BedMsg
	b := newBench(t, &scriptVoice{})
	b.x.publish = func(m tea.Msg) {
		if bm, ok := m.(console.BedMsg); ok {
			got = append(got, bm)
		}
	}
	b.x.bedLabel = func(string) string { return "OCEANSIDE, CA" }
	b.x.selected = func() string { return "" }
	b.x.run(context.Background(), lineup.Publish{Bed: lineup.BedState{Ref: "oceanside"}})

	if len(got) != 1 || got[0].Relay != "OCEANSIDE, CA" {
		t.Errorf("with no operator choice the row names what the Director's bed is carrying; got %+v", got)
	}
}

// A STEP SELECTS AND PLAYS NOTHING; THE PLAY KEY PLAYS THE CHOSEN RELAY (0.18.0 D-215).
// "simply 'tuning' the relay should not start it as the human operator in
// broadcast mode may not intend to 'hear' anything yet": a step moves the
// selection and the row, and the deck is pointed at nothing until the operator
// plays it - then at the chosen relay's own mounts, which a second press stops.
//
// ASSERTED ON THE DECK'S OWN TUNE LIST: `startStation` WRITES `mountURLs`, and
// that is what "the engine is started on the chosen relay's own stream" means.
func TestAStepSelectsAndThePlayKeyPlaysTheChosenRelay(t *testing.T) {
	dk := bedDeck(t)
	relays := dk.bedRelays()
	if len(relays) < 2 {
		t.Fatalf("the fixture needs somewhere to step; got %d relays", len(relays))
	}
	dk.player = &radioDeck{}
	if cmd := dk.stepBedRelay(1); cmd != nil {
		cmd()
	}
	chosen := relays[1]
	if got := dk.selectedRelay(); got != relayLine(chosen) {
		t.Errorf("the row says %q; the operator chose %q", got, relayLine(chosen))
	}
	dk.player.mu.Lock()
	urls := dk.player.mountURLs
	dk.player.mu.Unlock()
	if len(urls) != 0 {
		t.Fatalf("a step tuned %d mounts: choosing a relay must not start it", len(urls))
	}
	if cmd := dk.toggleBedRelay(); cmd != nil {
		cmd()
	}
	dk.player.mu.Lock()
	urls, owners, mode := dk.player.mountURLs, dk.player.mountOwner, dk.player.mode
	dk.player.mu.Unlock()
	if len(urls) == 0 || mode != "live" {
		t.Fatal("the play key tuned nothing: the deck was never pointed at a stream")
	}
	if want := chosen.Mounts[0].URL; urls[0] != want || owners[urls[0]].Callsign != chosen.Callsign {
		t.Errorf("the engine would start on %q (%s); the operator chose %q", urls[0], owners[urls[0]].Callsign, want)
	}
	if cmd := dk.toggleBedRelay(); cmd != nil {
		cmd()
	}
	dk.player.mu.Lock()
	mode = dk.player.mode
	dk.player.mu.Unlock()
	if mode != "" {
		t.Errorf("a second press left the deck %q; want the relay stopped", mode)
	}
}

// AND A FENCE IS A FENCE. The resolver ranks the whole country and stops at a
// candidate COUNT; the bed asks what is within the station's REACH — "Lone
// Pine's 'Fresno' relay is completely inappropriate for being the relay".
func TestTheBedFenceKeepsOutWhatTheResolverWouldOffer(t *testing.T) {
	far := stream.Station{Transmitter: &stream.Transmitter{Callsign: "FAR1"}, KM: 500}
	near := stream.Station{Transmitter: &stream.Transmitter{Callsign: "NEAR1"}, KM: 10}

	got := withinBedFence([]stream.Station{near, far}, 100)
	if len(got) != 1 || got[0].Callsign != "NEAR1" {
		t.Errorf("the fence kept %v; only the near one is inside 100 miles", got)
	}
}

// A MOVED STATION RE-RESOLVES ITS RELAYS (0.16.0 D-117).
//
// WHICH RELAYS ACTUALLY STREAM IS A FACT ABOUT THE STATION'S REGION, so moving
// the region asks the question again. Without this the selector goes on offering
// the relays of the place the station has LEFT — and tuning one of them points
// the transmitter at a stream for somewhere else entirely.
//
// PINNED THROUGH A SEAM, because the real resolve is network work on a goroutine:
// without the seam nothing observes whether it happens, and a resolve that never
// runs passes.
func TestAMovedStationReResolvesItsRelays(t *testing.T) {
	dk := bedDeck(t)
	asked := make(chan struct{}, 4)
	dk.bedRefresh = func(context.Context) { asked <- struct{}{} }

	dk.StationMoved(t.Context())

	select {
	case <-asked:
	case <-time.After(2 * time.Second):
		t.Fatal("the station moved and the bed never asked which relays reach it")
	}
}

// bonsallAt is the station at Bonsall as the root gives it: its own stationFrom
// over apptest.BonsallCfg, the transmitter the deck's Station seam answers.
func bonsallAt() snapshot.LocationRef {
	c := apptest.BonsallCfg
	return snapshot.LocationRef{Label: c.Label, Tag: c.Tag, Zip: c.Zip, Lat: c.Lat, Lon: c.Lon, TZ: c.TZ}
}

// stationSeam is the root's Station seam, answering one transmitter and radius.
func stationSeam(at snapshot.LocationRef, radiusMi float64) func() (snapshot.LocationRef, float64) {
	return func() (snapshot.LocationRef, float64) { return at, radiusMi }
}

// bonsallPool is the root's pool for the station at Bonsall, what its
// producer answers: locations.Pool over the index at the default service
// radius.
func bonsallPool(idx *geodata.Index) func() []snapshot.LocationRef {
	pool := locations.Pool(idx, bonsallAt(), config.DefaultServiceRadiusMi, locations.PoolCap)
	return func() []snapshot.LocationRef { return pool }
}
