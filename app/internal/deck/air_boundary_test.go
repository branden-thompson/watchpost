package deck

// air_boundary_test.go — the closed set, and the behaviour behind it (0.16.0 D-91).
//
// THE PROPERTY: every seam a surface can reach this package through is
// CLASSIFIED for what it can do to the air, and every seam classified as the
// monitor's is actually REFUSED while the console holds it.
//
// TWO HALVES, BECAUSE MEMBERSHIP IS NOT BEHAVIOUR. A test that asserts
// `monitorHasTheAir()`, the PREDICATE, and never that the audio is actually
// skipped lets plant `y4` — "the deck plays while the console owns the air" —
// survive (0.16.0 D-74). A completeness gate alone has exactly that gap.

import (
	"context"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/domains/radio/cast"
	"github.com/branden-thompson/watchpost/domains/radio/synth"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// spySource is a liveSource that records the two things which reach a broadcast
// IN FLIGHT — which is the whole of what the air guard is about.
//
// IT LIVES HERE, NOT IN THE DOMAIN. Every `ForTest` export in the tree is in
// `platform/`, and a domain does not learn that this package has tests. `app`
// declares what it needs from a source (livesource.go), so `app` can also say
// what a fake one does.
type spySource struct {
	loops   []bool
	recasts int
}

func (s *spySource) Loop(on bool) { s.loops = append(s.loops, on) }
func (s *spySource) Recast()      { s.recasts++ }

// The rest is inert: the guard is about the two above, and a fake that did more
// would be claiming to model a Source rather than to observe two calls.
func (s *spySource) SetResolver(func(cast.Role) (synth.Voice, error)) {}
func (s *spySource) SetHandoffLine(func(from, to string) string)      {}
func (s *spySource) Invalidate()                                      {}
func (s *spySource) Err() error                                       { return nil }
func (s *spySource) Rate() int                                        { return 22050 }
func (s *spySource) Cached() (int, int)                               { return 0, 0 }
func (s *spySource) Open(context.Context) io.Reader                   { return nil }

// airReach is what a member of the surface-to-app boundary can do to the air.
type airReach int

const (
	// airNone cannot change what is audible. Settings that are recorded, queries,
	// and anything whose effect lands at the NEXT render rather than this one.
	airNone airReach = iota

	// airMonitor is the OPERATOR'S OWN LISTENING, and it is refused while the
	// console holds the air. This is the bucket the ruling is about.
	airMonitor

	// airProgramme is the STATION's own, and it must work on the console —
	// guarding it would break the surface it belongs to.
	airProgramme

	// airShared reaches the air from either surface, deliberately.
	airShared

	// airGatedDownstream reaches the air and already asks, further in. Recorded
	// rather than re-guarded: a second check would be a second carrier.
	airGatedDownstream

	// airDeclares is the boundary member that MOVES the air. It cannot be gated
	// on the air without making the air unreachable.
	airDeclares

	// numAirReaches bounds the set; it is not itself a reach.
	numAirReaches
)

// airMember is one member of the boundary and why it is classified as it is.
type airMember struct {
	reach airReach
	why   string
}

// airBoundary is EVERY func seam of `tty.Config` and EVERY method of `tty.Radio`
// — the whole boundary between a surface and this package — with what each can
// do to the air.
//
// IT IS A CLOSED SET AND THE GATE PROVES IT (air_boundary_test.go): a seam added
// to `tty.Config` with no row here FAILS, and a row naming a seam that no longer
// exists fails too. It is `reachabilityBaseline`'s shape: derived from the code
// rather than kept by hand, because a hand-written list rots.
//
// MEMBERSHIP IS NOT BEHAVIOUR. A row saying `airMonitor` is a claim that the seam
// is REFUSED while the console holds the air, and the gate cannot see that by
// reflection — so every `airMonitor` row has a behaviour test beside it. A test
// that asserts the PREDICATE and never that the audio is actually skipped lets
// plant `y4` survive (0.16.0 D-74).
var airBoundary = map[string]airMember{
	// --- tty.Radio: the monitor's control surface -------------------------
	"Radio.Tune":      {airMonitor, "the operator tunes their own listening; the Director's rotation uses the lower-case `tune`"},
	"Radio.Stop":      {airMonitor, "the operator stops listening; the swap's own silencing uses `stopMonitor`"},
	"Radio.SetRepeat": {airMonitor, "`src.Loop` reaches whatever is running, and per BD-9 that is the CARD during a main-track read"},
	"Radio.SetMode":   {airMonitor, "a mode change re-tunes what is playing"},
	"Radio.SetVolume": {airShared, "HUM LEAD 2026-09-12: \"one volume setting for the app\" — the Router already mirrors it to both surfaces"},

	// --- tty.Config: reaches the air --------------------------------------
	"SetVoice":       {airMonitor, "a saved root is a cast change, and a recast is applied to the LIVE source"},
	"SetCast":        {airMonitor, "`src.Recast()` — its own comment says \"the listener is waiting to hear it\", and on the console the listener is the AUDIENCE"},
	"PreviewVoice":   {airMonitor, "an audition mixed over the output; on the console that output is the station's. See the note in air_boundary_test.go — this one has a UX consequence"},
	"SetRelayDwell":  {airMonitor, "re-sends the repeat mode so the Director hears the new dwell, and that reaches `src.Loop`"},
	"NarrateEvent":   {airMonitor, "the [w] window's [space]: an operator-initiated read that ducks the broadcast. NOT the hazard rail, which is exempt from air ownership by D-74"},
	"EndEventRead":   {airMonitor, "stops the read NarrateEvent started; paired with it, and a stop that outlived its start would leave the window's mark on a read nobody can end"},
	"ReadReport":     {airGatedDownstream, "goes through `needsRead`, which asks `monitorHasTheAir()` — the one entry that already did"},
	"StepBedRelay":   {airNone, "the console's own bed selector (D-90): it chooses and keeps a relay, and plays nothing (D-215)"},
	"ToggleBedRelay": {airProgramme, "the console's play key for its bed (D-215); the console refuses it while the programme has the air (D-216), and it starts nothing over a card being read"},
	"TuneRelay":      {airProgramme, "the relay-fault window's pick. HUM LEAD 2026-09-12 ruled it must stay usable and be routed correctly — F-101, stage C"},
	"OnSurface":      {airDeclares, "`takeTheAir` — this is the thing that MOVES the air, so it cannot be gated on it"},
	// THE OPERATOR'S REQUEST (R4). It reaches the AIR eventually — a scheduled
	// card is read — but it reaches it the way every other card does: through
	// the running order, in its turn, and never ahead of a hazard. The Director
	// decides when; this only says WHAT and WHERE.
	//
	// AND IT DOES NOT INTERRUPT. `Insert` puts a card in the running order and
	// the rail still outranks the main track by construction, so a request made
	// during a hazard read waits exactly as a rotation card would.
	"RequestCard": {airProgramme, "schedules a card the Director reads in its turn; the rail still outranks the main track, so it cannot cut a hazard short"},
	// A LOOKUP ANSWERS A QUESTION AND CHANGES NOTHING. It resolves what the
	// operator typed against the station's pool; no card, no tune, no cue.
	"LocateInRadius": {airNone, "a query answered from the pool, the offline index and the geocoder; it writes nothing and reaches no output (D-130)"},

	"InjectAlert": {airShared, "feeds the hazard RAIL, which D-74 exempts from air ownership deliberately: hazards read in either mode"},

	// --- tty.Config: cannot reach the air ---------------------------------
	"SetTones":       {airNone, "deliberately NOT a recast — the in-tree standard: \"[M] must be instant and must not disturb a broadcast in flight\""},
	"SetRelayLang":   {airNone, "writes a field; takes effect on the NEXT tune, deliberately, so a language change does not cut a sentence"},
	"SetAlertRadius": {airNone, "a filter bound; the rail re-scopes without touching the engine"},
	"HistoryCost":    {airNone, "a measure of the history's disk, read for the Data tab's question (D-231); it writes nothing and reaches no output"},

	// THE STATION'S OWN TWO (0.16.0 D-115). Both persist, re-derive the pool and publish
	// the new area — and none of those three reaches the engine. What they change
	// is what the Producer may OFFER on the next cycle, which is a decision about
	// the next card rather than about the one on the air.
	//
	// A NARROWING CAN STRAND A SCHEDULED CARD outside the new region, and that is
	// the schedule's business rather than the air's: `refence` re-tests the rail
	// and refuses to mark a card that is already reading, precisely so a hazard is
	// never cut off mid-sentence. Recorded here because it is the one way these
	// two could be mistaken for air-touching.
	// THE OPERATOR'S TWO ACTS ON A CARD (0.16.0 D-118). Both are DECLARATIONS to the
	// schedule, and the schedule decides what they mean for the air.
	//
	// `airProgramme` RATHER THAN `airNone`, and the distinction is real: dropping
	// the card that is about to be read changes what goes out next, and moving one
	// to position two changes which card that is. They are the console's own
	// controls over the console's own running order, so guarding them on the air
	// would break the control they belong to — the same argument the bed selector
	// carries.
	//
	// A CARD ON THE AIR IS ALREADY EXCLUDED, twice: the window does not offer the
	// keys for one (`Manageable`), and the Director refuses to disturb a reading
	// card whatever it is told.
	"MoveCard": {airProgramme, "the console reorders its own running order; the schedule decides, and a reading card is refused"},
	"DropCard": {airProgramme, "the console discards from its own running order; same seam, and the same refusal for a reading card"},

	"SetTransmitter":     {airNone, "writes the epicentre and re-derives the pool; the Producer's offer changes, the engine does not"},
	"SetServiceRadius":   {airNone, "writes the reach and re-derives the pool; same seam, the other half of the same derivation"},
	"SetTheme":           {airNone, "colour"},
	"SetUI":              {airNone, "display preferences"},
	"Setup":              {airNone, "persists the default location and the FIRMS key, and keys the live provider"},
	"Commit":             {airNone, "persists the watchlist and re-stations; publishes the area, touches no engine"},
	"Resolve":            {airNone, "a location lookup"},
	"FindPlace":          {airNone, "0.19.0 FR-1.10: the Propagation mode's lookup anywhere; the place found is never kept and nothing on the air reads it"},
	"PlaceNear":          {airNone, "0.19.0 AX-1: names the Propagation mode's centre from the embedded city table; it reads nothing the air does and sends nothing"},
	"Suggest":            {airNone, "a search"},
	"Hydrate":            {airNone, "an hourly forecast fetch for a RECENT row"},
	"Voices":             {airNone, "lists what is installed"},
	"VoiceInstalled":     {airNone, "a query"},
	"Spectrum":           {airNone, "reads the visualiser tap"},
	"PropagationUpdate":  {airNone, "0.19.0 W4.1: asks go-ionomaps for the Propagation mode's fields over its own client; nothing on the air reads them"},
	"SavePropagationAck": {airNone, "0.19.0 A-9: writes the acknowledgement's version seen to the file; nothing on the air reads it"},
	"SaveRadio":          {airNone, "D-214: writes the radio panel's kept volume, repeat and visualizer to the file; the player is told by its own seams"},
	"FIRMSKey":           {airNone, "a key hint for the Settings window"},
	"Stats":              {airNone, "the [S] counters"},
	"MapFeed":            {airNone, "0.18.0: turns the snapshot's alerts into map overlays; it reaches the zone store and no audio"},
	"MapRadar":           {airNone, "0.18.0 W8: fetches radar frames for the map through the radar client; it reaches no audio"},
	"MapTemperature":     {airNone, "0.18.0 W10: fetches temperatures for the map through the temperature client; it reaches no audio"},
	"MapProblem":         {airNone, "0.18.0 D-124: keeps the map's problems for the diagnostic dump; it reaches no audio"},
	"MapClosed":          {airNone, "0.18.0 D-162: lets the zone store's memory go when the map closes; it reaches no audio"},
	"Timed":              {airNone, "0.18.0 W14 (D-154): the timing instrument's intervals, kept for /debug/counters and nil unless WATCHPOST_DEBUG_TIMING=1; it reaches no audio"},
	"FrameTimed":         {airNone, "0.19.6 D-77: the same instrument's ear for the Router's frames, a key's time to its frame and the frame rate, from the same value as Timed; it reaches no audio"},
	"MapFrame":           {airNone, "0.18.0 D-198: the map's frame recorder, appending drawn frames to a debug file; nil unless WATCHPOST_DEBUG_MAPFRAMES names one; it reaches no audio"},
	"ClearMapData":       {airNone, "0.18.0: empties the map's tile files and zone outlines; it reaches no audio"},
	"MapDisk":            {airNone, "PF-4: names the live map's tile directory again after a clear; it reaches no audio"},
	"SetHistory":         {airNone, "W18: writes the local history's retention and applies it to the store; it reaches no audio"},
	"ClearHistory":       {airNone, "W18: empties the local history's store; it reaches no audio"},
	"HistoryUsage":       {airNone, "W18: reads the store's size and place for the Data tab; it reaches no audio"},
	"MapAreaName":        {airNone, "UAT-1 D-64: names the map's view from the city index; it reaches no audio"},
	"MapCost":            {airNone, "0.18.0: arithmetic over the snapshot's alerts and the layer registry; it fetches nothing and reaches no audio"},
	"NewMap":             {airNone, "0.18.0: builds a map for the window to draw; it reaches no audio, and with no source named, nothing at all"},
}

// TestEverySurfaceSeamIsClassifiedForTheAir is the completeness half, and it
// ratchets BOTH ways: a seam with no row fails, and a row naming a seam that no
// longer exists fails too.
//
// DERIVED, NEVER LISTED. A list of seams maintained by hand rots as seams are
// added; reading them by reflection is `reachabilityBaseline`'s shape, and it
// cannot fall behind the code.
func TestEverySurfaceSeamIsClassifiedForTheAir(t *testing.T) {
	seen := map[string]bool{}

	// Every FUNC field of tty.Config. Data cannot reach the air: a `string` or a
	// `bool` is read by whoever asks for it and does nothing on its own.
	cfg := reflect.TypeOf(tty.Config{})
	for i := range cfg.NumField() {
		f := cfg.Field(i)
		if f.Type.Kind() != reflect.Func || f.PkgPath != "" {
			continue
		}
		seen[f.Name] = true
		if _, ok := airBoundary[f.Name]; !ok {
			t.Errorf("tty.Config.%s is a seam into this package and nothing says what it can do to "+
				"the air: classify it in airBoundary, with a reason.  A seam nobody classified is how "+
				"nineteen paths came to have one guard between them (D-91)", f.Name)
		}
	}

	// And every FUNC field of mapview.Hooks, the map's, which Config.Map carries
	// (0.19.6 D-77).
	hooks := reflect.TypeOf(mapview.Hooks{})
	for i := range hooks.NumField() {
		f := hooks.Field(i)
		if f.Type.Kind() != reflect.Func {
			continue
		}
		seen[f.Name] = true
		if _, ok := airBoundary[f.Name]; !ok {
			t.Errorf("mapview.Hooks.%s is a seam into this package and has no airBoundary row", f.Name)
		}
	}

	// And every method of tty.Radio — the monitor's control surface, and the
	// other half of the boundary.
	radio := reflect.TypeOf((*tty.Radio)(nil)).Elem()
	for i := range radio.NumMethod() {
		name := "Radio." + radio.Method(i).Name
		seen[name] = true
		if _, ok := airBoundary[name]; !ok {
			t.Errorf("tty.Radio.%s is a seam into this package and has no airBoundary row",
				radio.Method(i).Name)
		}
	}

	for name, m := range airBoundary {
		if !seen[name] {
			t.Errorf("airBoundary has a row for %q, which is no longer a seam — delete it, or the "+
				"table describes a boundary that has moved (%s)", name, m.why)
		}
		if m.reach < 0 || m.reach >= numAirReaches {
			t.Errorf("%q carries reach %d, which is not one of the declared kinds", name, m.reach)
		}
		if m.why == "" {
			t.Errorf("%q is classified with no reason: a classification nobody can check is a "+
				"silencer, not a decision", name)
		}
	}
}

// --- the behaviour half -------------------------------------------------

// deckOnTheConsole is a deck whose air has been taken by the console, with a
// live source in it — the state every guard below is about.
func deckOnTheConsole(t *testing.T, console bool) (*radioDeck, *spySource) {
	t.Helper()
	src := &spySource{}
	d := &radioDeck{source: src, air: func() bool { return !console }}
	if d.monitorHasTheAir() == console {
		t.Fatalf("the fixture's air is the wrong way round; this test would measure nothing")
	}
	return d, src
}

// REPEAT ON THE CONSOLE'S AIR. Observer's repeat mode reaches `src.Loop`, and
// `d.source` during a main-track read IS the Broadcaster's card (BD-9) — so,
// unguarded, the card on the air loops and the line-up never advances.
func TestObserversRepeatModeCannotLoopTheCardOnTheAir(t *testing.T) {
	d, src := deckOnTheConsole(t, true)
	d.SetRepeat(tty.RepeatOne, nil)
	if len(src.loops) != 0 {
		t.Errorf("Observer's repeat mode reached the programme's own source (%v): the card on the air "+
			"would read for ever and the line-up would never advance", src.loops)
	}
	// AND IT STILL APPLIES ON OBSERVER, or the guard has broken the setting
	// rather than scoped it.
	d, src = deckOnTheConsole(t, false)
	d.SetRepeat(tty.RepeatOne, nil)
	if len(src.loops) != 1 || !src.loops[0] {
		t.Errorf("the guard refused the monitor's own repeat mode on the monitor's own air: %v", src.loops)
	}
}

// A HARD RECAST OF THE CARD ON THE AIR is Observer reaching through the Settings
// window to change what the station is saying mid-sentence.
func TestObserversCastChangeCannotRecastTheCardOnTheAir(t *testing.T) {
	d, src := deckOnTheConsole(t, true)
	d.setCast(cast.Config{Root: "Samantha"})
	if src.recasts != 0 {
		t.Errorf("a cast save hard-recast the card on the air %d time(s): Observer reaching through "+
			"the Settings window to change what the station is saying mid-sentence", src.recasts)
	}
	d, src = deckOnTheConsole(t, false)
	d.setCast(cast.Config{Root: "Samantha"})
	if src.recasts != 1 {
		t.Errorf("the guard refused the monitor's own recast on the monitor's own air: %d", src.recasts)
	}
}

// THE SWAP'S SILENCING IS NOT RE-TESTED HERE, DELIBERATELY.
//
// `air_test.go`'s "taking the air to the console did not stop the monitor" already
// owns that property, drives it through `takeTheAir`, and fails if the guard on
// `Stop` refuses the swap's own silencing. A second assertion here would be a
// weaker copy of it.

// AND THE MONITOR'S OWN TUNE STOPS AT THE CONSOLE (mZ4).
//
// `tune`'s FIRST act is to take the location and bump the generation, before any
// audio is reached — so a deck whose `ref` and `gen` have not moved is a deck that
// did not tune. Asserting the guard's PREDICATE instead lets a mutant survive
// here, as 0.16.0 D-74's `y4` did.
func TestTheMonitorsTuneStopsAtTheConsole(t *testing.T) {
	d, _ := deckOnTheConsole(t, true)
	before := d.gen

	d.Tune(snapshot.LocationRef{Label: "Oceanside, CA"})

	if d.ref.Label != "" || d.gen != before {
		t.Errorf("Observer's tune reached the engine while the console held the air: ref=%q gen %d->%d",
			d.ref.Label, before, d.gen)
	}
}

// THE OBSERVER HALF IS NOT ASSERTED HERE, and that is deliberate: `tune` resolves
// against a live NWS provider, so a bare deck cannot run it — the unguarded path
// panics on the nil provider before it reaches any audio. The existing tune tests
// own "the monitor can still tune on its own air"; what THIS owns is that it
// cannot on the console's.
//
// THE MUTANT IS STILL CAUGHT EITHER WAY (mZ4): removing the guard sends this
// fixture straight into that nil provider, and the harness calls a crash CAUGHT.

// AND SO DOES THE VOICE AUDITION (mZ6).
//
// THE GUARD RETURNS BEFORE ANYTHING ELSE CAN HAPPEN, and a nil composer is how
// that is measured: unguarded, `PreviewVoice` reaches `d.composer.SamplePCM` and
// panics on it. Guarded, it returns cleanly. The panic IS the observation — the
// harness calls a crash CAUGHT — and it needs no engine, no voice and no install.
func TestTheVoiceAuditionStopsAtTheConsole(t *testing.T) {
	d, _ := deckOnTheConsole(t, true)
	var notes []string
	d.note = func(s string) { notes = append(notes, s) }

	d.PreviewVoice("Samantha")

	// THE GUARD RETURNS BEFORE ANY WORK. Unguarded, the very next thing is a real
	// synthesis — `SayVoice.Say` shells out — and then `engine.Audition` on a nil
	// engine. Either would be seconds of audio or a crash in a unit test, so the
	// note is the observation: it is the ONLY thing a refused preview does.
	if len(notes) != 1 || !strings.Contains(notes[0], "unavailable") {
		t.Errorf("a voice preview was not refused while the console held the air; notes=%v\n"+
			"an audition is mixed over the output, and on the console that output is the station's",
			notes)
	}
}
