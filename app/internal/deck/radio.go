// radio.go — the radio deck: it tunes a location to the NOAA Weather Radio
// stream that carries it, tells the schedule when no live stream does so the
// station reads it instead, and carries the player's status, the bed's duck
// and restore, and the radio debug log back to the dashboard.

package deck

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/app/internal/runshare"
	"github.com/branden-thompson/watchpost/domains/radio/cast"
	"github.com/branden-thompson/watchpost/domains/radio/player"
	"github.com/branden-thompson/watchpost/domains/radio/spectrum"
	"github.com/branden-thompson/watchpost/domains/radio/stream"
	"github.com/branden-thompson/watchpost/domains/radio/synth"
	"github.com/branden-thompson/watchpost/domains/weather/nws"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/platform/httpx"
	"github.com/branden-thompson/watchpost/platform/lineup"
	"github.com/branden-thompson/watchpost/platform/private"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/report"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// radioDeck is the dashboard's Radio hook (B4, watchpost-cli architecture §5): resolves
// a location to its NWR transmitter (county SAME from the cached NWS point
// → vendored table → relay directories), tunes the pure-Go player, and
// streams status back to the UI. Everything here runs on tea cmd
// goroutines — never the update loop.
type radioDeck struct {
	program  *tea.Program
	nws      *nws.Provider
	resolver *stream.Resolver
	engine   *player.Engine
	composer synth.Composer // the broadcast\'s spoken text from the script library (0.13.0); zero value = the built-in scripts
	products *synth.Products
	units    render.Units
	// clockPref is the listener's clock, LIVE (Settings changes it while a cycle
	// is composing). It reaches the broadcast because MILITARY changes how a
	// callsign is read, not only how a time is written.
	clockPref *atomic.Int32
	voiceDir  string             // Piper install dir (Linux/Windows)
	analyzer  *spectrum.Analyzer // visualizer bands from the engine's tap (UAT 92)
	vizBuf    []float64          // one analysis window, reused per frame

	// voiceFor picks who performs a MAIN-TRACK read, and it is a
	// field so the reader can be driven end to end on any host (0.16.0 F-95, P-1).
	//
	// WITH ONLY A FAKE `read` SEAM, the real path — arm a session, start the
	// engine, come home Finished — has no test at all, and a defect that kills every
	// card one millisecond after it is asked for goes unseen. The real path cannot
	// be driven without a voice, and the host's voice is `say` on macOS and a 63 MB
	// Piper install elsewhere: neither belongs in a unit test, and skipping the test
	// on hosts without one is a gate that does not run.
	//
	// Nil is the station's own voice, which is every production path. It is the
	// same shape `clipBudget` already has in the engine, and for the same stated
	// reason: a path nobody can drive is a path nobody has watched fail.
	voiceFor func() (synth.Voice, error)

	// abandonRead ends the read on the air when its audio stops making
	// progress (0.14.0 FR-9). Set where the arbiter is built, because the deck is
	// constructed first and the arbiter takes it as its voice; nil in tests
	// and in the pathless build.
	abandonRead func(why string) bool

	// air reports whether the MONITOR — the operator's own listening — may reach
	// the engine (0.16.0 D-74). Nil in tests and in the pathless build, where there is
	// no station to take the air and the deck has always been the operator's.
	air func() bool

	persistMode func(tty.RadioMode) error                      // saves the [m] pick (UAT 97); nil in tests
	fire        func(snapshot.LocationRef) synth.FireReport    // the location's fire report for the broadcast (UAT 114); nil = skipped
	seismic     func(snapshot.LocationRef) synth.SeismicReport // the location's seismic report for the broadcast (P4); nil = skipped
	marine      func(snapshot.LocationRef) synth.MarineReport  // the location's coastal block for the maritime report (0.14.0); nil = skipped
	warn        func(snapshot.Warning)                         // a fresh relay-directory failure becomes a radio_unavailable warning (Q1); nil in tests
	dirDown     map[string]bool                                // relays already warned about, so an outage warns once (guarded by mu)
	mountURLs   []string                                       // the tune list in order, so a fault can offer what has not been tried (MVS-D-76)
	mountOwner  map[string]stream.Station                      // the current tune list: mount URL → its station, so the label follows the mount that plays (guarded by mu)

	// cast is who reads what, on this host: the config, the memoised
	// resolutions and problems, and the session's unattended-install budget.
	// Guarded by mu; replaced wholesale so a reader sees a consistent view.
	cast castState

	installMu sync.Mutex // serializes Piper voice installs across concurrent callers (breaking audio + tune) — 0.12.0 P4

	// limiter bounds how many voice renders run at once — ONE per process,
	// here, because "how many say/piper are alive" is a property of the
	// machine, not of a call site (0.14.0 FR-12). Every voice the deck hands out is
	// wrapped by it; nothing else in app calls Say directly.
	limiter *synth.Limiter

	// tuneMu makes "check the epoch, then start the engine" one step, and
	// Stop's "bump the epoch, then halt" another: without it a
	// Stop landing between the check and engine.Start leaves audio playing.
	// Held only around those tails — never across resolving or a voice install.
	tuneMu sync.Mutex

	mu      sync.Mutex
	station string // label of the station being played
	detail  string
	mode    string // "live" | "synth" | "read" | "" — "read" is a main-track card on the engine (0.16.0 F-91)
	ref     snapshot.LocationRef
	gen     uint64         // tune epoch (red-team 0.9.0 C-3): Tune and Stop bump it; a slow Tune that lost the race must not start playback
	repeat  tty.RepeatMode // [r] Off | One | Watchlist (UAT 83/93)
	// relayDwell is the Settings window's rotation choice; zero = unset.
	relayDwell time.Duration
	// relayLang is the Settings window's language preference; "" = unset.
	relayLang string
	pref      tty.RadioMode          // [m] Synth | Nearest Relay (UAT 97) — the source the user asked for
	queue     []snapshot.LocationRef // Watchlist mode's order (the favourites, from the dashboard)
	// emit hands the Director the bed's facts (T3.2b). The dwell is the
	// Director's, and this deck only reports what it alone can see.
	emit func(lineup.Event)

	// note is where the Voice chooser's status line goes, and it is a SEAM for the
	// same reason `emit` is: the deck must be able to say something with no running
	// program, and a test must be able to hear it. Nil means the program, which is
	// production — see voiceNote.
	note func(string)

	source liveSource // the running synthesized broadcast, if any (livesource.go)
	// read is the main-track card the engine is carrying, and the channel its
	// reader is waiting on (0.16.0 F-91). Nil whenever the engine is on the bed.
	read    *readSession
	voiceID string   // chosen correspondent (UAT 84); "" = the platform default
	voices  []string // available correspondents, listed once in the background (UAT 85)
}

// newRadioDeck wires the player. A resolver failure (a broken vendored
// table) is a build bug: surfaced, and the hook stays nil (controls inert).
func newRadioDeck(p *tea.Program, client *httpx.Client, provider *nws.Provider, units render.Units) *radioDeck {
	dir, err := httpx.New(directoryClientConfig()) // the directory's own client: plain http allowed (0.18.0 D-276)
	if err != nil {
		return nil
	}
	r, err := stream.NewResolver(stream.NewDirectory(dir, "", ""))
	if err != nil {
		return nil
	}
	d := &radioDeck{program: p, nws: provider, resolver: r, units: units, products: synth.NewProducts(client, ""), voiceDir: VoiceDir(), limiter: synth.NewLimiter(renderSlots(), synth.ReservedSlots)}
	d.engine, err = player.New(&player.OtoOutput{}, runshare.UserAgent, d.onStatus)
	if err != nil {
		return nil
	}
	d.engine.OnSilence(d.onSilence)
	d.engine.OnClipSpent(d.onClipSpent)
	d.engine.Trace(radioDebugLog)
	d.analyzer, err = spectrum.New(player.OutputRate)
	if err != nil {
		return nil
	}
	d.vizBuf = make([]float64, spectrum.FFTSize)
	go d.listVoices() // `say -v ?` takes seconds: never on a key press, never on a render (UAT 85)
	return d
}

// Spectrum is the visualizer feed (UAT 92): the latest window of whatever
// plays — relay or synthesized — as band levels. The one hook that runs on
// the update loop: it is called on the 50 ms visualizer tick and does one
// 2048-point FFT (~20 µs, one allocation — BenchmarkBands), so the loop
// never waits on audio.
func (d *radioDeck) Spectrum() []float64 {
	n := d.engine.Samples(d.vizBuf)
	return d.analyzer.Bands(d.vizBuf[:n])
}

// Tune implements tty.Radio: the USER picking a location.
//
// IT DOES NOT LIFT THE ALERT DUCK, even though a deliberate tune could be read
// as "play this station now". ALERTS ALWAYS HAVE PRIORITY: everything else queues
// behind them or plays under them. A listener who tunes while a warning is
// being read gets the station they asked for, ducked, and hears it come up when
// the alert finishes — which is the same thing the broadcast does.
//
// The duck has exactly ONE owner, the arbiter, which ducks when a sequence
// takes the air and restores when nothing is waiting or suspended. Nothing else
// touches it but a user STOP, where there is no broadcast left to duck.
//
// That single owner is the point. If this method lifted the duck and the
// unexported one did not, the distinction would be carried by a capital letter,
// and a caller such as the Watchlist advance could call the wrong one. A rule
// that lives in the case of an identifier is a rule waiting to be missed.
func (d *radioDeck) Tune(ref snapshot.LocationRef) {
	// THE MONITOR'S OWN TUNE, AND IT STOPS AT THE CONSOLE (0.16.0 D-91). The lower-case
	// `tune` stays open because the DIRECTOR uses it — `tuneTo`, the Tune effect,
	// already gated upstream by `advancesMonitor()`. Guarding the shared half
	// would break the bed's rotation, which is why the guard is here.
	if !d.monitorHasTheAir() {
		return
	}
	d.tune(ref)
}

// tune resolves, then plays the first relayed station — or the synthesized
// broadcast when nothing relays this location (B4 step 2: 89 % of
// transmitters). The automatic paths call it directly (no duck lift).
func (d *radioDeck) tune(ref snapshot.LocationRef) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	d.mu.Lock()
	d.ref = ref
	d.gen++
	gen, pref := d.gen, d.pref
	d.mu.Unlock()
	// THE PROGRAMME IS RUNNING, AND THE DIRECTOR HAS TO BE TOLD — HERE, where
	// the listener asked for a location, and NOT wherever the audio happens to
	// begin.
	//
	// IT DOES NOT RIDE ON setMode's TRANSITION EDGE, which would make "the
	// programme is running" a side effect of the DECK changing mode. On the
	// synthesised path setMode is reached only from startSynth, and the merged
	// station does not call startSynth — so the first need would arrive at a
	// Director still Stopped, advances(MainTrack) would refuse the card, no mode
	// would ever change, and the Director would never be powered: a permanently
	// silent station with a permanently empty lineup and no fault raised, because
	// nothing fails and nothing is ever admitted.
	//
	// START AND STOP ARE REPORTED ALIKE. Stop is reported from Stop, where the
	// listener acts. Start is reported from here, for the same reason and in the
	// same terms — and BEFORE the relay/synth fork, so which medium wins cannot
	// change whether the station is on.
	//
	// A REPEATED TUNE IS NOT A SECOND START: onPowered no-ops when the power is
	// already what it is asked for, which is why this needs no transition edge
	// of its own to guard it.
	// THE MONITOR'S OWN POWER, NOT THE STATION'S (0.16.0 D-74). With one field for both,
	// listening in Observer would put the CONSOLE on the air and `ctrl+o` would be
	// refused after a round trip (0.16.0 D-69's root). The operator tuning something to
	// listen to says nothing about whether their station is broadcasting.
	d.tell(lineup.Monitored{Running: true})
	same := stream.SAMEFromUGC(d.nws.CountyUGC(ctx, ref))
	stations, statuses := d.resolver.ResolveWithStatus(ctx, ref.Lat, ref.Lon, same)
	d.noteDirectories(statuses)
	// UAT 78/97: Synth is the default — a neighbour's broadcast is a
	// neighbour's forecast. [m] Nearest Relay asks for the live station
	// instead: the covering transmitter when relayed, else the nearest
	// relayed one; none in reach still means Synth, with the reason.
	st, live := stream.Station{}, false
	if pref == tty.ModeRelay {
		st, live = chooseNearest(stations, d.watchlistLang())
	}
	if !live {
		d.needsRead(ref, d.synthReason(same, ref, stations), gen)
		return
	}
	// The tune list spans every candidate station in the resolver's order
	// (Q1): a directory lists sources that may not be connected (a 404),
	// and a transmitter can be "relayed" by a dead weatherUSA mount alone —
	// the engine must fall through to the next live station.
	d.tuneMu.Lock()
	defer d.tuneMu.Unlock()
	if !d.epoch(gen) {
		return // stopped or re-tuned while resolving: this tune is stale
	}
	d.startStation(st, stations)
}

// startStation points the engine at one resolved station, with the rest of the
// candidates behind it to fall through to.
//
// SHARED BY BOTH CALLERS (0.16.0 D-117). The station's BED tunes a relay too, and it
// must not do it through `tuneCallsign` — which searches the list the
// LISTENER's last tune left behind and silently returns when the callsign is
// not in it. The console offers relays from the embedded table, so tuning them
// through Observer's resolution would agree only by coincidence.
//
// THE CALLER HOLDS `tuneMu`. Both callers resolve first and commit here, so the
// lock discipline is stated once rather than inferred at two sites.
func (d *radioDeck) startStation(st stream.Station, rest []stream.Station) {
	if len(st.Mounts) == 0 {
		return // nothing to play: a station with no mount is not a relay
	}
	urls, owners := tuneList(rest, st)
	// THE TUNE LIST IS RECORDED FIRST, and it is what a caller can see afterwards:
	// `tuneCallsign` READS this list and `startStation` WRITES it, which is the
	// difference between the two paths a test can observe. Without that the bed
	// tuning through the wrong one is invisible (mAK1).
	d.mu.Lock()
	d.mountOwner, d.mountURLs = owners, urls
	d.mu.Unlock()
	d.setMode("live", d.label(st), st.Mounts[0].Relay)
	// A BUILD WITH NO AUDIO PATH STILL RECORDS WHAT IT WOULD HAVE TUNED. `engine`
	// is nil "in tests and in the pathless build" (radioDeck), and the tune list
	// above is a fact about the station either way.
	if d.engine == nil {
		return
	}
	d.engine.Start(urls, st.Callsign+" "+st.Site) // the dwell arms when the relay reports Playing (onStatus)
}

// resolveAt is the relay resolution at an arbitrary point — Observer's own, asked
// somewhere other than where the listener is standing (0.16.0 D-117).
//
// THE STATION'S BED NEEDS IT because a broadcaster's transmitter is not the
// listener's location, and the question "which relays actually stream near HERE"
// has to be asked about the station's epicentre or the answer is about the wrong
// place. The covering-transmitter preference comes along: it is what makes a
// relay the RIGHT one rather than merely the nearest.
func (d *radioDeck) resolveAt(ctx context.Context, ref snapshot.LocationRef) []stream.Station {
	if d == nil || d.resolver == nil {
		return nil
	}
	same := stream.SAMEFromUGC(d.nws.CountyUGC(ctx, ref))
	stations, statuses := d.resolver.ResolveWithStatus(ctx, ref.Lat, ref.Lon, same)
	d.noteDirectories(statuses)
	return stations
}

// tuneResolved points the engine at a station the caller already resolved.
//
// IT TAKES THE TUNE LOCK AND BUMPS THE EPOCH, because it is a tune like any
// other: a bed cut while a listener's tune is still resolving must not be
// overtaken by it.
func (d *radioDeck) tuneResolved(st stream.Station, rest []stream.Station) {
	if d == nil {
		return
	}
	d.tuneMu.Lock()
	defer d.tuneMu.Unlock()
	d.startStation(st, rest)
}

// tuneList flattens the candidate stations' mounts in order and remembers
// which station each mount belongs to, so the label can follow the mount
// that actually plays.
func tuneList(stations []stream.Station, first stream.Station) ([]string, map[string]stream.Station) {
	var urls []string
	owners := map[string]stream.Station{}
	add := func(st stream.Station) {
		for _, m := range st.Mounts { // bounded by the station's mounts (P10-02)
			if _, seen := owners[m.URL]; seen {
				continue
			}
			urls = append(urls, m.URL)
			owners[m.URL] = st
		}
	}
	// THE CHOSEN STATION LEADS, and it is not always the resolver's first.
	//
	// The engine starts at urls[0] while the deck is labelled with the station
	// chooseNearest picked, and the language preference may pick a co-located
	// station further down the order. Without the chosen station leading, the deck
	// would name the transmitter the listener asked for while the audio came from
	// the one beside it — the label and the sound disagreeing, silently.
	add(first)
	for _, st := range stations { // bounded by the candidate list (P10-02)
		add(st)
	}
	return urls, owners
}

// onSilence raises the fault window: the mount being played is up and
// broadcasting nothing (MVS-D-76).
//
// The candidates it offers are the OTHER stations on this tune list — the ones
// the engine has not tried — because offering the listener the mount that just
// went silent is offering them the fault again. They arrive already in the
// engine's own fall-through order, so "Recommended" is what it would have
// reached next anyway.
func (d *radioDeck) onSilence(mount, _ string) {
	radioDebugLog("relay:silent:" + mount)
	d.send(tty.RelaySilentMsg{Candidates: d.silentCandidates(mount)})
}

// onClipSpent says so when a read's watcher gave up on it (0.14.0 FR-9): the player was
// still claiming to play after ten minutes of AIR time and was closed from under
// it — a read that neither finished nor errored.
//
// IT IS NOT THE RELAY-FAULT WINDOW. That window offers other stations, which is
// the right answer for a mount broadcasting silence and no answer at all for a
// read: there is no other station to switch to, and the broadcast itself is
// fine. This is the station's own detail line, where every other "could not
// read" already goes.
//
// THE LISTENER IS TOLD WHAT HAPPENED, not what it means. Ten minutes of audio
// that never ended has one honest description and no diagnosis this code can
// offer.
func (d *radioDeck) onClipSpent() {
	radioDebugLog("read:clip:spent")
	// THE READ GOES WITH THE CLIP (0.14.0 FR-9). The sequence is still running: it
	// slept the line's computed length minutes ago and has been issuing further
	// lines over a player that has now been closed from under it. Cancelling
	// unwinds it onto the path a cut-short read already takes — the schedule
	// advances and the bed comes back up — instead of leaving the arbiter
	// occupied and the broadcast ducked under nothing.
	//
	// THE LISTENER IS TOLD ONLY IF THEY WERE HEARING IT. abandonRead reports
	// whether there was a read on the air; a spent clip from a read that has
	// already ended is a diagnostic, not something to put on the detail line.
	if d.abandonRead != nil && !d.abandonRead("clip-spent") {
		return
	}
	d.setDetail("a read did not finish and was ended")
}

// silentCandidates is what to offer instead of the mount that went quiet: every
// OTHER station on the tune list, once each, in the engine's own order.
func (d *radioDeck) silentCandidates(mount string) []tty.RelayCandidate {
	d.mu.Lock()
	owners, urls := d.mountOwner, append([]string(nil), d.mountURLs...)
	d.mu.Unlock()
	dead, ok := owners[mount]
	if !ok {
		return nil // a mount from a tune that has already been replaced
	}
	seen := map[string]bool{dead.Callsign: true}
	var out []tty.RelayCandidate
	for _, url := range urls { // bounded by the tune list (P10-02)
		st, known := owners[url]
		if !known || seen[st.Callsign] {
			continue
		}
		seen[st.Callsign] = true
		out = append(out, tty.RelayCandidate{Label: d.label(st), Key: st.Callsign})
	}
	return out
}

// followMount re-labels the deck when the engine has moved on to another
// station's mount (a candidate earlier in the list was refused). Returns
// the label now in force. Callers hold no lock.
func (d *radioDeck) followMount(mount string) {
	if mount == "" {
		return
	}
	d.mu.Lock()
	owner, ok := d.mountOwner[mount]
	current := d.station
	d.mu.Unlock()
	if !ok || d.label(owner) == current {
		return
	}
	relay := ""
	for _, m := range owner.Mounts {
		if m.URL == mount {
			relay = m.Relay
		}
	}
	d.setMode("live", d.label(owner), relay)
}

// send hands the UI a message, or drops it when there is no program to hand it
// to.
//
// THE ONE WRITER, so the nil guard is carried once rather than at each call
// site. Nil is a deck with no surface:
// the pathless build, and every unit test that drives the status callback
// without standing a program up. A never-run program's Send BLOCKS (severe_test
// records the measurement), so the guard is what makes the status path
// drivable at all — and P-1 is that a seam a test cannot drive is not a covered
// seam.
func (d *radioDeck) send(msg tea.Msg) {
	if d.program == nil {
		return
	}
	d.program.Send(msg)
}

// epoch reports whether gen is still the current tune (no Stop or newer
// Tune since it began).
func (d *radioDeck) epoch(gen uint64) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.gen == gen
}

// noteDirectories turns a relay directory's first failure into one
// radio_unavailable warning (Q1, DISCOVER LR-1: an unreachable directory must
// be visible) and re-arms when the relay recovers, so an outage is said once.
func (d *radioDeck) noteDirectories(statuses []stream.Status) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.dirDown == nil {
		d.dirDown = map[string]bool{}
	}
	for _, st := range statuses {
		switch {
		case st.Err == nil:
			delete(d.dirDown, st.Relay)
		case !d.dirDown[st.Relay]:
			d.dirDown[st.Relay] = true
			if d.warn != nil {
				d.warn(snapshot.Warning{Code: snapshot.WarnRadioUnavailable, Provider: st.Relay,
					Message: fmt.Sprintf("relay directory %s unreachable — its transmitters are not offered until it answers: %v", st.Relay, st.Err)})
			}
		}
	}
}

// SetMode implements tty.Radio (UAT 97): [m] picks the source; a playing
// location re-tunes under the new mode at once.
func (d *radioDeck) SetMode(mode tty.RadioMode) {
	// THE PICK IS STILL SAVED; THE RE-TUNE IS WHAT STOPS (0.16.0 D-91). Refusing the
	// whole call would lose a preference the operator set, and the preference is
	// not the part that reaches the air.
	air := d.monitorHasTheAir()
	d.mu.Lock()
	d.pref = mode
	ref, playing, persist := d.ref, d.mode != "", d.persistMode
	d.mu.Unlock()
	if persist != nil {
		_ = persist(mode) // a failed save is not a playback failure; the pick still applies for this run
	}
	if air && playing && d.engine.Status().State != player.Stopped {
		go d.tune(ref) // Watchlist advance is automatic — stays ducked under a takeover
	}
}

// liveDwell is how long Watchlist stays on a live relay before moving on (UAT
// 93): a relay never ends, so one NWR cycle (~5 min) is the "broadcast" we let
// it finish. The deck does not count it — it only says what the number is,
// and the Director keeps the deadline.
const liveDwell = 5 * time.Minute

// watchlistDwell is how long the watchlist rotation stays on a station: the
// Settings window's choice when the listener made one this run, else
// WATCHPOST_WATCHLIST_DWELL, else liveDwell.
//
// The environment variable is for testing the rotation without waiting five
// minutes a station (HUM LEAD, UAT 2026-09-04). It takes a Go duration ("30s",
// "2m"). Anything unparseable or non-positive is the default rather than an
// error: a mistyped variable should not silently stop the rotation, which is
// exactly the failure this exists to help find.
//
// The Settings window's choice lives ON THE DECK (d.relayDwell), not in a
// package variable. A package-level override is the same setting reachable from
// every test in the package at once, and its own pin would have to save and
// restore the global to avoid leaking into the next test. State that needs a
// t.Cleanup to be safe is state in the wrong place. Zero means nothing has been
// set this run and the environment or the default answers instead.
func (d *radioDeck) watchlistDwell() time.Duration {
	d.mu.Lock()
	set := d.relayDwell
	d.mu.Unlock()
	if set > 0 {
		return set // the listener set it in Settings this run
	}
	return envWatchlistDwell()
}

// watchlistLang is the language preference the tie-break uses. English until a
// listener says otherwise: the app's own voice is English, so it is the answer
// that surprises fewest people — not a judgement about which is better.
func (d *radioDeck) watchlistLang() string {
	d.mu.Lock()
	set := d.relayLang
	d.mu.Unlock()
	if set != "" {
		return set
	}
	return stream.LangEnglish
}

// envWatchlistDwell is the half that has no deck: the variable and the default.
func envWatchlistDwell() time.Duration {
	v := os.Getenv("WATCHPOST_WATCHLIST_DWELL")
	if v == "" {
		return liveDwell
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		radioDebugLog("watchlist-dwell:ignored:" + v)
		return liveDwell
	}
	return d
}

// tell hands the Director a fact about the bed. Nil until the schedule is wired,
// and on a station with no audio it stays nil — silent rather than a panic on
// the one path that has no deck at all.
func (d *radioDeck) tell(ev lineup.Event) {
	tellUnder(&d.mu, &d.emit, ev)
}

// synthReason explains the Synth default: the unrelayed covering
// transmitter, plus the nearest live broadcast when there is one.
func (d *radioDeck) synthReason(same string, ref snapshot.LocationRef, stations []stream.Station) string {
	reason := d.unrelayedLabel(same, ref)
	if len(stations) > 0 {
		o := render.Opts{Units: d.units}
		km := stations[0].KM
		reason += fmt.Sprintf(" · nearest live: %s %s %s", stations[0].Callsign, stations[0].Site, strings.TrimSpace(o.Distance(&km)))
	}
	return reason
}

// needsRead is THE ONE SEAM at which a location becomes a synthesised read,
// and the merge's whole surface area (0.16.0 P3).
//
// THREE SITES REACH IT: the ordinary tune when nothing live carries this
// location, the relay that failed while playing, and the relay that went
// silent. They are three different facts with one consequence — nobody is
// carrying this location, so the station must read it — and that consequence
// is what the schedule owns, so none of them starts audio itself.
//
// THE DECK REPORTS, THE DIRECTOR DECIDES (T3.2b), which is the rule the
// neighbouring dwell case already states. What travels is the fact; whether it
// becomes a card, where it sits, and whether it is read twice are the
// Director's, and it answers all three from the schedule it holds.
//
// THE STALENESS CHECK GUARDS THE REPORT, not just the audio. startSynth drops
// a fallback that arrives after the listener stopped or re-tuned; without the
// same check here, that stale fallback would still queue a card — the listener
// would have stopped the station and been read to anyway. The guard inside
// startSynth stays: it has its own callers, and startSynth is INSTRUCT — it
// stays where it is — until the P3(d) ruling (0.19.5 F-158) says otherwise (REVIEW
// 2026-09-17, ruling 4).
func (d *radioDeck) needsRead(ref snapshot.LocationRef, why string, gen uint64) {
	stage, fresh := mainTrack(), d.epoch(gen)
	// THE DARK RUN'S ONLY INSTRUMENT (0.16.0 P3).  The whole point of the dark
	// stage is that the producer's decisions can be compared against the live
	// path's, and neither is visible without this: the live path logs its
	// engine transitions and its segments, and nothing else logs the need that
	// produced them.
	//
	// RECORDED BEFORE THE STALENESS CHECK, AND CARRYING ITS ANSWER.  A need
	// dropped as stale is exactly the kind of thing the comparison is looking
	// for — "the live path started a read here and the producer did not" has
	// two possible causes, and this is what tells them apart.  Built only when
	// the diagnostic is on, because the concatenation is pure cost otherwise
	// (the shape radioDebugOn exists for).
	if radioDebugOn() {
		d.debugLog(needsReadLine(stage, fresh, ref, why))
	}
	if !fresh {
		return // the listener stopped, or moved on: this need is about a location nobody is on
	}
	if stage.reports() {
		// THE HEADLINE IS THE LOCATION'S OWN NAME. A card is showable from the
		// moment it exists (0.14.0 DR-7), and at this point there is nothing else true
		// about it: its words are composed at standby, minutes later.
		d.tell(lineup.NeedsRead{Ref: string(snapshot.Key(ref)), Headline: ref.Label})
	}
	// AND IT PLAYS IT ONLY WHILE THE MONITOR HAS THE AIR (0.16.0 D-74).
	//
	// WITHOUT THIS THE OPERATOR HEARS BOTH. The deck's own rotation and the
	// station's line-up reach the one engine, so with the station running the
	// operator would hear the line-up they scheduled and the watchlist they had
	// been listening to underneath it — "audio in Broadcaster is still pulling
	// audio from Observer."
	//
	// IT REPORTS EITHER WAY. The need is a FACT — nobody is carrying this
	// location — and the Director is entitled to it whoever is on the air; what
	// the air decides is who PERFORMS. That separation is the same one
	// `needsRead`'s own header states: the deck reports, the Director decides.
	if !d.monitorHasTheAir() {
		return
	}
	// THE DECK PLAYS IT, in every stage: 0.16.0 D-33 rules that the programme is not a
	// narration — a chosen read replaces the bed rather than speaking over it.
	// What the schedule owns is WHEN this happens, not what performs it (BD-9: a
	// report's speak is the engine Source adapter).
	d.startSynth(ref, why, gen)
}

// startSynth voices the location's NWS products (watchpost-cli architecture §5 Synth):
// the voice is the built-in `say` on macOS, Piper elsewhere — installed on
// first use with progress shown in the player (HUM LEAD: first-run install).
func (d *radioDeck) startSynth(ref snapshot.LocationRef, why string, gen uint64) {
	if !d.epoch(gen) {
		return // a stale fallback (a relay that failed after the user stopped) must not relabel anything
	}
	d.setMode("synth", "Watchpost Synth · "+ref.Label, why)
	voice, err := d.voice() // may install Piper (minutes): never under tuneMu
	d.tuneMu.Lock()
	defer d.tuneMu.Unlock()
	if !d.epoch(gen) {
		return // stopped while the voice was being found/installed
	}
	if err != nil {
		d.setMode("synth", "Watchpost Synth · "+ref.Label, err.Error())
		d.engine.Fail(err.Error()) // the reason, in the player (F2)
		return
	}
	// The sign-off names whichever voice reaches it (UAT 94: the voice may change mid-cycle).
	src, err := synth.NewSource(voice, func(ctx context.Context) ([]synth.Segment, error) {
		// THE ROTATION READS THE WHOLE REPORT. Nobody chose a subset here — this
		// is Watchlist's own cycle, not an operator's request — and `Everything`
		// says that rather than leaving a zero Set to mean it by accident.
		return d.segments(ctx, ref, synth.VoiceToken, report.Everything())
	},
		func(seg synth.Segment, spoken time.Duration) {
			d.debugLog(fmt.Sprintf("segment key=%q spoken=%s", seg.Key, spoken.Round(time.Millisecond))) // WATCHPOST_DEBUG_RADIO: which segment the stream reached (UAT 2026-08-28: a cycle that ended before its tail)
			d.setDetailTimed(seg.Text, spoken)
		})
	if err != nil {
		d.engine.Fail(err.Error())
		return
	}
	// The cast: who reads each role, and how correspondents introduce
	// themselves. Both are installed BEFORE the source starts, so the very
	// first segment already resolves through the cast rather than through the
	// root voice the Source was constructed with.
	src.SetResolver(func(role cast.Role) (synth.Voice, error) {
		v, _, err := d.resolveVoice(role)
		return v, err
	})
	src.SetHandoffLine(d.composer.HandoffLine)
	d.mu.Lock()
	src.Loop(d.repeat == tty.RepeatOne) // Watchlist ends the cycle too — then advances (UAT 93)
	d.source = src
	d.mu.Unlock()
	d.engine.StartSource("Watchpost Synth ("+voice.Name()+")", src.Rate(), src.Open)
}

// segments composes the spoken report for one location, carrying ONLY the kinds
// `want` names (R2, HUM LEAD 2026-09-14).
//
// THE OBSERVATION AND THE ALERTS ARE NOT SELECTABLE and are fetched every time;
// the office's PRODUCTS are, and are gathered only under `report.NWS`. A reader
// who takes "observation, alerts and products" as one unconditional list plans
// against a contract this function does not have.
//
// EACH SOURCE IS GATHERED ONLY IF IT WAS ASKED FOR, and that is all a subset
// report needs: `synth.Compose` is already conditional on every one of them —
// the products loop over an empty slice, and marine, fire and seismic each sit
// behind `if len(...) > 0` with comments saying "skipped without fire data". So
// a subset report needs no composition rule of its own, only the discipline not
// to FETCH what nobody asked for.
//
// A FIRE-ONLY REQUEST MUST READ AS A REPORT rather than a broken forecast,
// because NWS is the backbone every other source hangs off. On the standard
// fixture: full 7 segments, NWS-only 5, FIRE-only 6, nothing-chosen 4.
//
// THE FOUR THAT REMAIN WHEN NOTHING IS CHOSEN ARE THE FRAME — the station lead,
// the current conditions and the tail. They are not one of the kinds and are not
// selectable: they say WHO is broadcasting, WHERE, and WHEN, which a report
// without is not a report. Recorded rather than assumed, in case the HUM LEAD
// wants conditions to belong to NWS instead.
func (d *radioDeck) segments(ctx context.Context, ref snapshot.LocationRef, voiceName string, want report.Set) ([]synth.Segment, error) {
	asm := snapshot.NewAssembler([]snapshot.LocationRef{ref}, []string{d.nws.ID()})
	// A FAILED ALERTS FETCH IS CARRIED, NOT DISCARDED (0.16.0 FR-8.10).
	//
	// Both fetches leave the snapshot short on failure, and for the observation
	// that is recoverable — the report reads without current conditions and the
	// listener can hear that something is missing. For ALERTS it is not: an empty
	// list reads exactly like a quiet day, so a 502 becomes a report that sounds
	// complete and names no hazard. The provider chips cannot correct it either,
	// because they are fed by the pipeline's cycle and not by this read.
	var hazardsUnavailable bool
	for _, kind := range []snapshot.FetchKind{snapshot.KindObs, snapshot.KindAlerts} {
		frag, err := d.nws.Fetch(ctx, snapshot.FetchReq{Kind: kind, Locations: []snapshot.LocationRef{ref}})
		if err != nil {
			if kind == snapshot.KindAlerts {
				hazardsUnavailable = true
			}
			continue
		}
		asm.Apply(frag, nil) // a read-driven fetch, not the cycle that answers the row (see pipelines.go)
	}
	snap := asm.Snapshot()
	if len(snap.Locations) == 0 {
		return nil, fmt.Errorf("no location")
	}
	office := d.nws.Office(ctx, ref)
	zone, county := d.nws.ForecastZone(ctx, ref), d.nws.CountyUGC(ctx, ref)
	var products []synth.Product
	if want.Has(report.NWS) {
		products, _ = d.products.Latest(ctx, office) // a product outage still leaves the observation and alerts to read
		for i := range products {
			products[i].Text = synth.FilterUGC(products[i].Text, zone, county) // this location's blocks only (UAT 81)
		}
	}
	now := time.Now()
	if z, err := time.LoadLocation(ref.TZ); err == nil && ref.TZ != "" {
		now = now.In(z)
	}
	var fire synth.FireReport
	if want.Has(report.Fire) && d.fire != nil {
		fire = d.fire(ref)
	}
	var seismic synth.SeismicReport
	if want.Has(report.Seismic) && d.seismic != nil {
		seismic = d.seismic(ref)
	}
	var maritime synth.MarineReport
	if want.Has(report.Marine) && d.marine != nil {
		maritime = d.marine(ref)
		// THE COASTAL FORECAST COMES OUT OF THE NWS PRODUCTS, so a MARINE report
		// without NWS carries the buoys and no forecast text. That is correct
		// rather than a gap: the operator asked for marine and not for the
		// forecast, and `products` is empty here precisely because they did not.
		maritime.Forecast = synth.CoastalForecast(products, zone)
	}
	return d.composer.Compose(snap.Locations[0], products, now, d.units == render.UnitF, voiceName, d.stationFor(county, ref), synth.Reports{Fire: fire, Seismic: seismic, Maritime: maritime, HazardsUnavailable: hazardsUnavailable}, d.clock()), nil
}

// stationFor names the NWR transmitter the lead points listeners to (UAT
// 112): the one covering the county, else the nearest; none when the table
// is missing.
func (d *radioDeck) stationFor(countyUGC string, ref snapshot.LocationRef) synth.Station {
	if d.resolver == nil {
		return synth.Station{}
	}
	var tx *stream.Transmitter
	for _, c := range d.resolver.CoveringTransmitters(stream.SAMEFromUGC(countyUGC)) {
		tx = c
		break
	}
	if tx == nil {
		tx = d.resolver.NearestTransmitter(ref.Lat, ref.Lon)
	}
	if tx == nil {
		return synth.Station{}
	}
	return synth.Station{Callsign: tx.Callsign, Site: tx.Site, State: tx.State, FreqMHz: tx.FreqMHz}
}

// Stop implements tty.Radio.
func (d *radioDeck) Stop() {
	// THE OPERATOR STOPPED LISTENING, and on the console there is nothing of
	// theirs to stop (0.16.0 D-91). `silenceMonitor` calls `stopMonitor` instead — it
	// runs AFTER `owner` has moved to the console, so a guard here would refuse
	// the very silencing the swap exists to perform.
	if !d.monitorHasTheAir() {
		return
	}
	d.stopMonitor()
}

// stopMonitor is Stop without the air check: the swap's own silencing, which must
// work precisely when the monitor no longer has the air.
func (d *radioDeck) stopMonitor() {
	d.tuneMu.Lock() // one step with the halt: a Tune tail cannot slip in between (N-3)
	defer d.tuneMu.Unlock()
	d.mu.Lock()
	d.gen++     // any Tune still resolving is stale now (C-3)
	d.mode = "" // and no fallback or Watchlist advance follows a user's stop
	d.mu.Unlock()
	// NOTHING FOLLOWS A STOP, and the Director has to be told: it holds the
	// dwell now, and a schedule that never heard about the stop would move the
	// bed on five minutes later and start the station up again by itself.
	//
	// THE MONITOR'S STOP, NOT THE STATION'S (0.16.0 D-74). The operator stopped
	// LISTENING; the station's power is the console's to declare.
	d.tell(lineup.Monitored{Running: false})
	// NOT Restore(): whether an alert is on the air is the takeover's to say,
	// and it pairs its own. Halt silences the broadcast either way, and a
	// suppression cleared here would let whatever the listener starts next come
	// up over an alert still being read.
	d.engine.Halt()
}

// playing reports whether a relay of this callsign is what the engine plays.
func (d *radioDeck) playing(callsign string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.mode != "live" || len(d.mountURLs) == 0 {
		return false
	}
	return d.mountOwner[d.mountURLs[0]].Callsign == callsign
}

// live reports whether a relay is playing.
func (d *radioDeck) live() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.mode == "live"
}

// reading reports whether a main-track card is being read.
func (d *radioDeck) reading() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.mode == "read"
}

// stopStation stops the station's relay - the console's play key, or standby
// (0.18.0 D-215). The STATION's stop, not the monitor's: the Director is not told the
// operator stopped listening, which `stopMonitor` says (0.16.0 D-74).
func (d *radioDeck) stopStation() {
	d.tuneMu.Lock()
	defer d.tuneMu.Unlock()
	d.mu.Lock()
	d.gen++
	d.mode = ""
	d.mu.Unlock()
	if d.engine != nil {
		d.engine.Halt()
	}
}

// SetVolume implements tty.Radio.
func (d *radioDeck) SetVolume(pct int) { d.engine.Volume(pct) }

// The radioDeck is the arbiter's voice (0.13.0; app/internal/deck/arbiter.go): duck, tone,
// render, play, pause, resume, discard, restore — the arbiter decides who
// speaks and when.

// duck puts an alert on the air over the broadcast.
//
// WHICH WAY the broadcast gives way — a relay dips, a rendered cycle holds — is
// the engine's, because only the engine knows what is playing at each moment and
// the source can change while the alert is still reading. Asking the deck's mode
// here would fix an answer the audio can outlive.
func (d *radioDeck) duck() { d.engine.Suppress() }

// tone sounds the attention tone once, returning its length so the caller
// waits it out before the first line.
//
// It renders FROM CONSTANTS at synth.ToneRate and RESOLVES NO VOICE (0.14.0 FR-9).
// That is the point of the whole tone path: an alert's sound must reach the
// listener while the correspondent who will read it is still being resolved, or
// still downloading. Going through d.voice() could block on a ~63 MB install on
// a fresh Linux host, leaving the alert silent for as long as the download took.
//
// The class picks the tone's preset and count (alertTonePCM); a muted class
// sounds nothing.

// clock is the listener's clock, the 12-hour default when nothing set one (the
// older tests, which build a deck by hand).
func (d *radioDeck) clock() render.Clock {
	return clockFrom(d.clockPref)
}

func (d *radioDeck) tone(class cast.Class) time.Duration {
	if cast.Muted(class, d.tones()) {
		return 0 // the class is muted: no tone. The WORDS always read (MVS-D-26).
	}
	if radioDebugOn() {
		d.debugLog("tone:" + class.Key()) // the live M4 instrument (perf-protocol.md §1 item 2)
	}
	tone := alertTonePCM(class)
	_ = d.engine.PreviewAside(synth.ToneRate, bytes.NewReader(tone)) // the attention tone never drives the bars
	return pcmDuration(tone, synth.ToneRate)
}

// pause holds the line in flight (a read a takeover suspends); resume lets
// it play on from where it stopped.
func (d *radioDeck) pause()  { d.engine.PausePreview() }
func (d *radioDeck) resume() { d.engine.ResumePreview() }

func (d *radioDeck) stop() { d.engine.StopPreview() }

// fault puts what went wrong where the operator reads it, and NOWHERE ELSE
// (0.15.0 FR-9.2; HUM LEAD, 2026-09-08).
//
// NOT SPOKEN, and that is the ruling rather than an omission: an operational
// message over the air is confusing, and the audience can do nothing about it.
// A radio station in this position cuts to "we are experiencing technical
// difficulties" and NOAA Weather Radio names an alternate frequency — both
// infrastructure this app does not have. What it can do is tell the person who
// can act.
func (d *radioDeck) fault(why string) {
	radioDebugLog("read:fault:" + why)
	d.setDetail(why)
}

// discard drops a held line whose sequence ended while it waited.
func (d *radioDeck) discard() { d.engine.DropHeld() }

// render turns a narration line into audio IN THE ROLE'S VOICE, and records on
// the player's detail line WHY it failed when it did — a silent takeover must
// never be unexplained.
//
// It blocks (say/piper ~1 s per line, longer for an event read), so the
// arbiter's sequences run on their own goroutines, off the UI loop. play puts
// a rendered line on the air over the ducked radio; the two are split so a
// line rendered while its sequence is suspended never starts under a takeover.
func (d *radioDeck) render(ctx context.Context, role cast.Role, text string) (clip, bool) {
	v, res, err := d.resolveVoice(role)
	if err != nil {
		d.setDetail(fmt.Sprintf("no voice for %s: %v", role, err))
		return clip{}, false
	}
	pcm, err := synth.AlertNarration(ctx, v, text)
	if err != nil {
		d.setDetail(fmt.Sprintf("%s could not read: %v", res.Spoken, err))
		return clip{}, false
	}
	return clip{text: text, pcm: pcm, rate: v.Rate(), dur: pcmDuration(pcm, v.Rate()), role: role}, true
}

func (d *radioDeck) play(c clip) {
	if c.viz {
		_ = d.engine.Preview(c.rate, bytes.NewReader(c.pcm)) // the bars follow it
		return
	}
	_ = d.engine.PreviewAside(c.rate, bytes.NewReader(c.pcm)) // a takeover: aside, the bars keep to the broadcast
}

// restore lifts BOTH — a hold and a duck — because the mode can change while a
// sequence is on air and the one that was taken is not always the one that is
// given back.
func (d *radioDeck) restore() { d.engine.Restore() }

// overlay shows a narration on the radio panel while it plays — the event
// being read, its script as the paced marquee — without touching the deck's
// own station/detail; pushStatus puts the true state back afterwards.
func (d *radioDeck) overlay(station, short, detail string, spoken time.Duration) {
	st := d.engine.Status()
	d.send(tty.RadioStatusMsg{State: "playing", Station: station, Short: short, Detail: detail, Spoken: spoken, Volume: st.Volume})
}

// pushStatus re-sends the deck's current state (after an overlay).
func (d *radioDeck) pushStatus() {
	d.mu.Lock()
	detail := d.detail
	d.mu.Unlock()
	d.setDetailTimed(detail, 0)
}

// pcmDuration is the playback length of 16-bit LE stereo PCM at rate (4 bytes a
// frame); resampling preserves it, so it is the true on-air duration.
func pcmDuration(pcm []byte, rate int) time.Duration {
	if rate <= 0 {
		return 0
	}
	frames := len(pcm) / 4
	return time.Duration(frames) * time.Second / time.Duration(rate)
}

// label: "KEC49 Monterey CA 162.550 MHz · 78 mi (nearest relayed)".
func (d *radioDeck) label(st stream.Station) string {
	o := render.Opts{Units: d.units}
	km := st.KM
	s := fmt.Sprintf("%s %s %s %s MHz · %s", st.Callsign, st.Site, st.State, st.FreqMHz, strings.TrimSpace(o.Distance(&km)))
	if !st.Covering {
		s += " (nearest relayed)"
	}
	return s
}

// unrelayedLabel names the covering transmitter nobody relays, so the
// row explains itself: "KEC62 San Diego — not relayed".
func (d *radioDeck) unrelayedLabel(same string, ref snapshot.LocationRef) string {
	for _, tx := range d.resolver.CoveringTransmitters(same) {
		return fmt.Sprintf("%s %s %s %s MHz — not relayed", tx.Callsign, tx.Site, tx.State, tx.FreqMHz)
	}
	return ref.Label + " — no NWR relay in reach"
}

func (d *radioDeck) setMode(mode, station, detail string) {
	// THE POWER IS NOT REPORTED FROM HERE. Sending Powered{Running} on the
	// transition out of an empty mode would make "the programme is running" a fact
	// about the DECK's mode string rather than about the listener. `tune` reports it,
	// where the listener asks for a location and before the relay/synth fork —
	// so a station whose audio is owned by the schedule still starts.
	d.mu.Lock()
	defer d.mu.Unlock()
	d.mode, d.station, d.detail = mode, station, detail
}

// setDetail updates the detail line and pushes it to the UI at once
// (install progress, the sentence being narrated).
func (d *radioDeck) setDetail(detail string) { d.setDetailTimed(detail, 0) }

// setDetailTimed also carries how long the line will be spoken, so the
// marquee can pace itself to the voice (UAT 83).
func (d *radioDeck) setDetailTimed(detail string, spoken time.Duration) {
	d.mu.Lock()
	d.detail = detail
	station, mode, ref, st := d.station, d.mode, d.ref, d.engine.Status()
	d.mu.Unlock()
	d.send(tty.RadioStatusMsg{State: string(st.State), Station: station, Detail: detail, Spoken: spoken, Volume: st.Volume, Live: mode == "live", Location: snapshot.Key(ref)})
}

// onStatus forwards engine status to the dashboard; a relay that fails
// outright falls back to the synthesized broadcast (§5: Live → Synth).
func (d *radioDeck) onStatus(st player.Status) {
	d.logStatus(st)         // WATCHPOST_DEBUG_RADIO: the transitions, for a relay that plays nothing (follow-up 0.14.0 F-2)
	d.followMount(st.Mount) // a later candidate's mount is playing: the label says which (Q1)
	d.mu.Lock()
	station, detail, mode, ref, src, gen, rd := d.station, d.detail, d.mode, d.ref, d.source, d.gen, d.read
	d.mu.Unlock()
	state := st.State
	if st.Title != "" {
		detail = st.Title
	}
	if st.Err != "" && st.State == player.Failed {
		detail = st.Err
	}
	ended, voiceErr := d.cycleEnded(st, src)
	if voiceErr != "" {
		// The stream ended because the voice could not render, not because
		// the broadcast finished (C-4/F3): say so, and never advance on it.
		state, detail = player.Failed, voiceErr+" — check your correspondents in Settings, or reinstall the voice"
	}
	if state == player.Stopped {
		station = "" // the row falls back to the focused location's name
	}
	d.send(tty.RadioStatusMsg{State: string(state), Station: station, Detail: detail, Volume: st.Volume, Live: mode == "live", Location: snapshot.Key(ref)})
	// Off the engine goroutine (it is finishing this very status): Halt
	// inside Tune waits for it. Nothing follows a user's Stop (mode == "").
	if st.State == player.Failed && mode == "live" {
		go d.needsRead(ref, "relay unavailable — "+st.Err, gen)
	}
	// THE DECK REPORTS, THE DIRECTOR DECIDES (T3.2b). A time.AfterFunc here — a
	// five-minute timer the deck arms, and a queue it advances when it fires — would put
	// the decision in the deck. These are two facts the deck is the only thing able to
	// observe: that a synthesised cycle ran to its end, and where the bed landed
	// and when it actually started playing. Whether either moves the rotation on
	// is the Director's, and it is a pure function of those facts, the
	// listener's settings and the clock.
	//
	// WATCHLIST IS NOT ASKED HERE. The Director holds the rotation and a zero
	// dwell is how "not Watchlist" reaches it, so reporting the fact
	// unconditionally is right and filtering it here would be a second copy of
	// the rule.
	// A MAIN-TRACK READ IS NOT THE BED MOVING (0.16.0 F-91). The engine reports the
	// same three transitions for both, and told about them the Director would
	// start the monitor's dwell against a card — `Tuned` says the bed landed
	// somewhere, and `Ended` moves the rotation on from it. What a read's end
	// means is that the Speak effect can come home, and that goes to the
	// executor waiting on it rather than to the schedule.
	if mode == "read" {
		noteRead(rd, st, ended)
		return
	}
	if ended && mode != "" {
		d.tell(lineup.Ended{})
	}
	if st.State == player.Playing {
		// THE DWELL STARTS FROM HERE, which is why this is reported at Playing
		// rather than when the tune was asked for: a resolve and a connect can
		// take seconds, and charging those to the listener's turn would cut
		// every one short by however slow the network was that time.
		d.tell(lineup.Tuned{Ref: string(snapshot.Key(ref)), Live: mode == "live"})
	}
}

// cycleEnded reads a Stopped status: ended is a synth cycle that played to
// its sign-off; voiceErr is the voice's own failure when the stream ended
// because a segment could not render (then ended is false — never an
// advance on it). The diagnostic log records which it was.
func (d *radioDeck) cycleEnded(st player.Status, src liveSource) (ended bool, voiceErr string) {
	if st.State != player.Stopped || st.Title != player.EndedTitle || src == nil {
		return st.State == player.Stopped && st.Title == player.EndedTitle, ""
	}
	if err := src.Err(); err != nil {
		voiceErr = err.Error()
	}
	d.debugLog(fmt.Sprintf("cycle-end source-err=%q", voiceErr))
	return voiceErr == "", voiceErr
}

// logStatus appends one line per engine status to the WATCHPOST_DEBUG_RADIO
// log: the state, the mount, the error and the title — what "nothing after
// 90 seconds" needs to become a cause. Never a secret: mounts are public URLs.
func (d *radioDeck) logStatus(st player.Status) {
	d.debugLog(fmt.Sprintf("%-12s mount=%q err=%q title=%q vol=%d", st.State, st.Mount, st.Err, st.Title, st.Volume))
}

// needsReadLine is the diagnostic's record of one need. IT NAMES THE PLACE,
// NEVER THE PAIR (0.16.0 FR-9.4): the label, and an opaque id so that two places with
// one label (geodata holds 138 such pairs) stay two places in the dark-vs-live
// comparison the line exists for.
func needsReadLine(stage mainTrackStage, fresh bool, ref snapshot.LocationRef, why string) string {
	place := ref.Label
	if place == "" {
		place = ref.Zip
	}
	return fmt.Sprintf("needs-read stage=%s fresh=%t place=%q id=%s why=%s", stage, fresh, place, snapshot.Opaque(snapshot.Key(ref)), why)
}

// debugLog appends one timestamped line to the file named by
// WATCHPOST_DEBUG_RADIO (diagnostic, opt-in, off by default): engine
// statuses, the synth's segments as they reach the air, and why a cycle
// ended. The one writer for the radio diagnostic.
func (d *radioDeck) debugLog(line string) { radioDebugLog(line) }

// radioDebugLog is the package-level form. The ticker writes the `breaking:`
// entry of the M4 live instrument (perf-protocol.md §1 item 2) and has no deck,
// so the body lives here and the deck method delegates — one writer, two
// callers, rather than two implementations of the same file format.
func radioDebugLog(line string) {
	if path := radioDebugPath(); path != "" {
		writeRadioDebug(path, line)
	}
}

// radioDebugOn reports whether the diagnostic is enabled, so a caller on a
// latency-sensitive path can skip BUILDING its line.
//
// It matters: the takeover path's entry log is one string concatenation, and
// the diagnostic is off by default, so building it unasked is pure cost on the
// one path M4 measures.
func radioDebugOn() bool { return os.Getenv(radioDebugEnv) != "" }

const (
	radioDebugEnv = "WATCHPOST_DEBUG_RADIO"

	// radioDebugMax is the size one log may reach before it is rotated. A 24/7
	// process writing three to ten lines per event needs a ceiling, and eight
	// mebibytes is days of them.
	radioDebugMax = 8 << 20

	// radioDebugNameMax bounds the name the environment may choose.
	radioDebugNameMax = 32
)

// radioDebugName is the file name the environment asked for, and "" when what
// it asked for is not a name.
//
// A NAME, NOT A PATH (0.15.0 FR-9.2). A path the writer appends to would put an
// unvalidated append-anywhere file write one environment variable away on a
// process that runs all day. The variable picks WHICH log under the cache root,
// which is the only part of the decision a caller has any business making.
// Anything else falls back to the default name rather than failing, because a
// diagnostic that refuses to start is a diagnostic nobody collects.
//
// The rule is debugAddr's, one file down: the environment may choose the
// harmless half of the decision and nothing else.
func radioDebugName(v string) string {
	if v == "" || v == "1" || len(v) > radioDebugNameMax {
		return "radio"
	}
	for _, r := range v { // bounded by the name (P10-02)
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return "radio" // a separator, an upper case, a dot: not a name
		}
	}
	return v
}

// radioDebugPath is where the diagnostic goes, or "" when it is off:
// <OS cache dir>/watchpost/debug/<name>.log.
//
// UNDER THE CACHE ROOT, with the other things this app writes and deletes
// freely. "" when the OS gives no cache directory, which turns the diagnostic
// off rather than guessing at a location.
func radioDebugPath() string {
	v, ok := os.LookupEnv(radioDebugEnv)
	if !ok || v == "" {
		return ""
	}
	dir := runshare.UserCacheSubdir("debug")
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, radioDebugName(v)+".log")
}

// writeRadioDebug appends one timestamped line, rotating the log once it has
// grown past its ceiling.
//
// ONE GENERATION. The previous log is kept as .1 and the one before it is
// dropped: a diagnostic is read while the thing it describes is still fresh,
// and keeping more is disk nobody asked for on a process that runs all day.
//
// 0600 ON BOTH THE FILE AND THE DIRECTORY, and on Windows, which has no mode
// bits, a DACL granting the user alone (0.19.6 D-120). It carries station
// names, mount URLs and the listener's own locations.
func writeRadioDebug(path, line string) {
	// NO LINE CARRIES A POSITION (0.16.0 FR-9.4). Card IDs, tune refs and the
	// Director's trace are keyed by the coordinate pair, and the transmitter is
	// a pool member: the ONE writer rewrites every pair to an opaque, stable
	// name, so the file never names where the operator is whatever a caller
	// composed. TestTheRadioDiagnosticFileCarriesNoCoordinates reads the file.
	line = snapshot.ReplaceKeys(line, snapshot.Opaque)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	if fi, err := os.Stat(path); err == nil && fi.Size() >= radioDebugMax {
		_ = os.Rename(path, path+".1") // best effort: a failed rotation must not stop the log
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_ = private.OwnerOnly(path) // Windows has no mode bits: its DACL is the user's alone (0.19.6 D-120)
	_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().UTC().Format(time.RFC3339Nano), line)
}

// tuneCallsign plays one named transmitter from the current tune list.
//
// It plays only mounts ALREADY RESOLVED for this location: the window offers
// what the resolver found, so answering it is choosing among those rather than
// starting a new search. Its own mounts lead, and the rest follow, so a station
// the listener picked that is itself dead still falls through.
func (d *radioDeck) tuneCallsign(callsign string) {
	d.mu.Lock()
	owners, urls := d.mountOwner, append([]string(nil), d.mountURLs...)
	d.mu.Unlock()
	var lead, rest []string
	for _, u := range urls { // bounded by the tune list (P10-02)
		if st, ok := owners[u]; ok && st.Callsign == callsign {
			lead = append(lead, u)
			continue
		}
		rest = append(rest, u)
	}
	if len(lead) == 0 {
		return // it is not on this list any more; the tune moved on
	}
	d.setMode("live", d.label(owners[lead[0]]), owners[lead[0]].Mounts[0].Relay)
	d.engine.Start(append(lead, rest...), callsign)
}

// readSynth falls through to the synthesized report for the current location —
// the relay-fault window's default when nobody answers it (MVS-D-76).
func (d *radioDeck) readSynth() {
	d.mu.Lock()
	ref, gen := d.ref, d.gen
	d.mu.Unlock()
	d.needsRead(ref, "the relay was silent", gen)
}

// alertTonePCM is a class's attention signal, whole.
//
// A class sounds its ratified preset (MVS-D-26) — and sounds it a ratified
// NUMBER OF TIMES (#18). An evacuation order is three dual tones where a
// warning is one, so a listener with no screen hears how many and knows what
// kind of thing is coming before a word is spoken.
func alertTonePCM(class cast.Class) []byte {
	one := synth.AlertTone(synth.PresetByName(cast.ToneName(class)), synth.ToneRate)
	n := cast.ToneRepeats(class)
	if n <= 1 || len(one) == 0 {
		return one
	}
	out := make([]byte, 0, len(one)*n)
	for range n { // bounded by the class's ratified count (P10-02)
		out = append(out, one...)
	}
	return out
}

// monitorHasTheAir reports whether the OPERATOR'S OWN listening may reach the
// engine (0.16.0 D-74).
//
// ASKED OF THE EFFECTOR, which is the one thing that declares the air. A flag of
// the deck's own would be a second carrier of the same question, and two
// carriers of one rule is the shape that lets them disagree.
//
// A DECK WITH NO EFFECTOR PLAYS, which is the older tests and the pathless
// build: the air is a thing a STATION has, and a deck with no station to take it
// has always been the operator's alone.
func (d *radioDeck) monitorHasTheAir() bool {
	if d == nil || d.air == nil {
		return true
	}
	return d.air()
}

// synthSource is the running synthesized broadcast, nil when the deck is
// absent or a relay is playing.
func (d *radioDeck) synthSource() interface{ Cached() (int, int) } {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.source == nil {
		return nil
	}
	return d.source
}

// directoryClientConfig is the radio relay directory's client (0.18.0 D-276): http
// allowed - weatherUSA's directory is plain http (domains/radio/stream) - and
// a private address refused, the proxy the environment names excepted.
func directoryClientConfig() httpx.Config {
	return httpx.Config{UserAgent: runshare.UserAgent, RatePerSec: 30, MaxRetries: 1, CacheDir: runshare.CacheDir(), RefusePrivate: true}
}
