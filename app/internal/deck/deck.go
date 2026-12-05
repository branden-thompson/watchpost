package deck

// deck.go — the shared deck's entry point: what the composition root gives it
// (Config), the constructor, and the ten steps RunDashboard takes it through,
// in the order it takes them today (0.19.6 design AP-1).

import (
	"context"
	"sync"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/app/internal/runshare"
	"github.com/branden-thompson/watchpost/domains/locations/geodata"
	"github.com/branden-thompson/watchpost/domains/radio/script"
	"github.com/branden-thompson/watchpost/domains/radio/stream"
	"github.com/branden-thompson/watchpost/domains/radio/synth"
	"github.com/branden-thompson/watchpost/domains/weather/nws"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/httpx"
	"github.com/branden-thompson/watchpost/platform/invariant"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// Config is what the deck is given by the composition root.
//
// THE STATION IS ASKED, NOT HELD. The root owns where the station transmits
// from, the station's pool and the listener's watchlist; the deck reads each
// through a func the root hands it, so there is one answer to each and it is
// the root's.
type Config struct {
	Mu        *sync.Mutex                            // the root's livePipelines.mu (0.19.6 D-16): the deck's lock is the root's, by pointer
	Loaded    config.Config                          // the configuration RunDashboard loaded
	Client    *httpx.Client                          // the data client
	Provider  *nws.Provider                          // the weather provider
	Index     *geodata.Index                         // the embedded location index
	Watch     func() []snapshot.LocationRef          // the listener's live watchlist
	Pool      func() []snapshot.LocationRef          // what the station's Producer may offer
	Station   func() (snapshot.LocationRef, float64) // the station's transmitter and service radius
	Fire      func(snapshot.LocationRef) synth.FireReport
	Seismic   func(snapshot.LocationRef) synth.SeismicReport
	Marine    func(snapshot.LocationRef) synth.MarineReport
	PersistUI func(tty.UIPrefs) error // Settings' save of the display preferences
}

// Deck is the shared deck, whole: the radio player, the arbiter and
// MasterControl, the bed, the Director's executors and the Producer.
type Deck struct {
	// mu is the root's livePipelines.mu, by pointer (0.19.6 D-16). It guards the
	// bed's fields and the requests, and the ticker once written.
	mu *sync.Mutex

	// program is the root's program, set by Attach and read under mu by the bed.
	program *tea.Program
	player  *radioDeck

	arbiter  *arbiter        // the voice arbiter (app/internal/deck/arbiter.go)
	scripts  *script.Library // the spoken lines (domains/radio/script)
	reader   *eventReader    // [space] in the window
	schedule *schedule       // 0.14.0 T3.2a: the Director, its executors and the pump
	ticker   *tickerDeck     // written once by StartDirector; read under mu, and waited at shutdown so its cache writes settle before teardown
	severe   *severeDeck     // the severe-events index the window lists

	// prefs are the LIVE preferences the ticker reads and Settings changes
	// underneath it; setRadius is the alert radius's persist hook.
	prefs     tickerPrefs
	setRadius func(int)

	// owner is which surface the operator is looking at, and therefore what the
	// alert rail is scoped to (0.16.0 D-73, airscope.go).
	owner airOwner

	// requestedRefs are the locations the OPERATOR asked for that the pool does
	// not hold (0.16.0 D-140). The Composer resolves against pool + these; the
	// Producer still offers the pool alone.
	requestedRefs []snapshot.LocationRef

	// THE STATION'S BED (0.16.0 D-78): the table its fence is measured against, how far
	// that fence reaches, which relay the operator has selected, and whether the
	// bed is carrying as the console last heard.
	relayTable  *stream.Table
	bedRadiusMi float64
	bedPick     int
	bedOn       bool

	// bedStations is what actually STREAMS near the station (0.16.0 D-117): the
	// resolver's answer, fenced to the bed's reach, refreshed when the area
	// moves.
	//
	// THE TABLE ABOVE IS NOT THIS. It lists every NOAA transmitter in the
	// country; being in it says a tower exists, not that anything relays it.
	// A selector walking the table would let the operator pick a callsign
	// nothing streams — which tunes to silence.
	bedStations []stream.Station

	// bedRefresh is how the relays are re-resolved, and it exists so a test can
	// see that a moved station DOES re-resolve (0.16.0 D-117). Nil is the real one.
	bedRefresh func(context.Context)

	// bedRelay is the relay the operator CHOSE, in the words the row shows, and
	// "" until they choose one (0.16.0 F-98, D-90).
	//
	// REMEMBERED AND NOT MERELY PUBLISHED: the SETTLE publishes the same row
	// from the DIRECTOR's bed on every tick, so a relay sent to the console and
	// kept nowhere is overwritten a second later and the row reads "(no relay
	// tuned)" whatever the operator picked. `bedPick` is an INDEX and cannot stand
	// in for this: its zero value is a real relay, so it cannot say "nothing
	// chosen yet".
	bedRelay string

	// bedCall is the callsign of the relay the operator chose - kept in the
	// file (0.18.0 D-214) - which the selection is matched by whenever the relays near
	// the station move, so it follows the relay and not its position.
	bedCall string

	// What the root gives, through Config.
	watch     func() []snapshot.LocationRef
	pool      func() []snapshot.LocationRef
	station   func() (snapshot.LocationRef, float64)
	fire      func(snapshot.LocationRef) synth.FireReport
	seismic   func(snapshot.LocationRef) synth.SeismicReport
	marine    func(snapshot.LocationRef) synth.MarineReport
	persistUI func(tty.UIPrefs) error
	client    *httpx.Client
	provider  *nws.Provider
	idx       *geodata.Index
	loaded    config.Config
}

// New readies the deck before the console's configuration is built: the
// ticker's live preferences, and the bed's table, its fence and the relay the
// operator kept.
//
// AFTER THE STATION, BEFORE THE CONSOLE (0.16.0 D-72). The bed's kept relay is
// matched against the station's region, and the console opens showing both.
func New(c Config) *Deck {
	prefs, setRadius := tickerState(c.Loaded) // the shared mute + alert-radius state and the radius persist hook
	dk := &Deck{mu: c.Mu, prefs: prefs, setRadius: setRadius,
		watch: c.Watch, pool: c.Pool, station: c.Station, fire: c.Fire, seismic: c.Seismic, marine: c.Marine,
		persistUI: c.PersistUI, client: c.Client, provider: c.Provider, idx: c.Index, loaded: c.Loaded}
	// THE BED'S OWN FENCE AND ITS TABLE (0.16.0 D-77/D-78). The table is the embedded
	// transmitter list; a failure to parse it is a station with no relays to
	// choose between, which the selector says for itself.
	if tbl, err := stream.LoadTable(); err == nil {
		dk.relayTable = tbl
	}
	dk.bedRadiusMi = c.Loaded.Broadcaster.BedRadius()
	dk.keepBedRelay(c.Loaded)
	return dk
}

// FillConfig fills the deck's rows of the console's configuration: the
// window's reads, the relay's settings, the alert radius and the display
// save, and the Broadcaster's air, bed and card hooks.
//
// IT RUNS WHILE THE PLAYER IS NIL, as it must: RelayDwell and RelayLang are
// read here, and with no player they answer the environment's default and
// English, which is what the Settings window opens showing.
func (dk *Deck) FillConfig(c *tty.Config) {
	if dk == nil {
		return
	}
	c.NarrateEvent = dk.narrateEvent() // [space] in the severe window; nil without audio, so the chip mutes (R5-B-04)
	c.EndEventRead = dk.endEventRead() // 0.14.0 MVS-D-75: closing the window stops the read
	c.SetAlertRadius = dk.setRadius
	c.RelayDwell, c.SetRelayDwell = dk.relayDwell(), dk.setRelayDwell()
	c.RelayLang, c.SetRelayLang = dk.relayLang(), dk.setRelayLang()
	c.TuneRelay, c.ReadReport = dk.tuneRelay(), dk.readReport()
	c.InjectAlert = dk.injectHook()     // 0.14.0 F-21b: nil in a release build
	c.DebugScenarios = debugScenarios() // and empty with it
	c.SetUI = uiHook(dk.prefs.clock, dk.persistUI)
	// THE AIR FOLLOWS THE SURFACE (0.16.0 D-73): one rail, one fence, moved between
	// the listener's filter and the station's service area.
	c.OnSurface = dk.takeTheAir
	c.StepBedRelay = dk.stepBedRelay     // THE BED'S SELECTOR (0.16.0 D-78), walking the station's fence
	c.ToggleBedRelay = dk.toggleBedRelay // and its play key (0.18.0 D-215)
	// THE OPERATOR'S TWO ACTS ON A CARD (0.16.0 D-118), told to the schedule as
	// events: an action is never shown as taken unless the schedule took it
	// (FR-3.3).
	c.MoveCard, c.DropCard = dk.moveCard, dk.dropCard
	c.RequestCard = dk.requestCard // THE OPERATOR'S REQUEST (R4); the root's lookup validates it
}

// withKeptRadio gives the player and the panel the radio's kept choices
// (0.18.0 D-214): keptRadio's, and the panel's repeat and visualizer with the
// hook that keeps them. The model is the deck's here alone, so hooks.go reads
// none of it (0.19.6 D-129). keptRadio writes to the player, so with none the
// model goes on as it was (0.19.6 D-145).
func withKeptRadio(model tty.Dashboard, player *radioDeck, cfg config.Config) tty.Dashboard {
	if err := invariant.Check(player != nil, "the radio's kept choices need a player to give them to"); err != nil {
		return model
	}
	return model.WithRadioPrefs(keptRadio(player, cfg), saveRadioPrefs)
}

// WireRadio builds the radio player and gives the model its radio, voices and
// cast, returning the model and the player's stop.
//
// No player could be built (no audio): the model goes on without one, and the
// stop does nothing.
func (dk *Deck) WireRadio(model tty.Dashboard) (tty.Dashboard, func()) {
	cfg := dk.loaded
	player := newRadioDeck(nil, dk.client, dk.provider, render.UnitF)
	if player == nil {
		return model, func() {}
	}
	mode := tty.ParseRadioMode(cfg.Radio.Mode)
	player.voiceID, player.pref, player.fire, player.seismic, player.marine = cfg.Voice, mode, dk.fire, dk.seismic, dk.marine
	model = withKeptRadio(model, player, cfg)
	// The whole cast, from the config: setCast validates it against this host
	// OUTSIDE the player's lock and memoises the problems for [S] (P4).
	player.setCast(castLoaded(cfg))
	player.persistMode = saveRadioMode                                                                                                                        // UAT 97: [m] is a saved preference, like the voice
	model = model.WithRadio(player).WithRadioMode(mode).WithSpectrum(player.Spectrum).WithVoices(player.Voices, player.VoiceName(), func(name string) error { // UAT 84 / 92 / 97
		player.SetVoice(name)
		if err := runshare.SavePreference(func(cfg *config.Config) { cfg.Voice = name }); err != nil {
			return err
		}
		// A saved root is a cast change: re-validate and re-resolve from the
		// file, so [S] and the broadcast agree with what is on disk.
		return reloadCast(player)
	}, player.PreviewVoice) // UAT 86
	// The cast reaches the TUI as strings (modes/tty imports no domain): the
	// assignments, the tone state, the class list, and the two save hooks.
	// SetCast re-casts the player — the listener is waiting to hear it. SetTones
	// deliberately does NOT: [M] and the checkboxes must not disturb a
	// broadcast in flight.
	model = model.WithCast(castView(castLoaded(cfg)), toneView(castLoaded(cfg).Tones), toneClasses(),
		func(v tty.CastView) error { return saveCast(player, v) },
		func(t tty.ToneState) error { return saveTones(player, toneFromView(t)) },
		player.Installed)
	dk.player = player
	return model, player.Stop
}

// Attach hands the deck the program and builds the severe index, and tells
// the player who has the air and which clock to read.
//
// THE MODEL IS THE ROUTER (P0, 0.15.0 FR-1.1). Every sender in the deck keeps `p` or
// `p.Send` UNCHANGED and that is correct, not an oversight: a send goes to the
// PROGRAM, and the program delivers to whichever model it holds. `p.Send` is
// not model-scoped, so no sender needs rewiring.
func (dk *Deck) Attach(p *tea.Program) {
	dk.program = p
	dk.severe = newSevereDeck(p.Send)  // the window's index — fed by the ticker cycle and by both publishers' hooks (the snapshot each is about to send)
	dk.severe.radius = dk.prefs.radius // ALERTS - EVENTS scopes the WINDOW too, not only the tape
	if dk.player == nil {
		return // no player could be built (WireRadio): nothing to tell it
	}
	dk.player.program = p
	dk.player.clockPref = dk.prefs.clock // one preference, one holder: the tape and the broadcast read the same value
	// The player learns who has the air (0.16.0 D-74). Wired HERE because the player
	// is attached from here — and from the owner the Router already maintains,
	// so the question has one answer and the player keeps no flag of its own.
	dk.player.air = func() bool { return dk.owner.get() != tty.SurfaceBroadcaster }
}

// StartVoice builds the arbiter and the scripts, and asks for the bed's
// relays.
func (dk *Deck) StartVoice(ctx context.Context) {
	dk.arbiter = dk.buildArbiter(dk.program.Send) // one owner of the voice — the ticker's takeovers and the window's event reads
	dk.scripts = script.New(scriptsDir())         // the spoken lines, by file name; the user's config dir may override them
	if dk.player != nil {
		dk.player.composer = synth.Composer{Scripts: dk.scripts} // the broadcast, the fire and seismic reports and the voice preview speak from the same tree
	}
	// The bed learns what actually streams near the station (0.16.0 D-117). After
	// the player, because it is the player that holds the resolver; on its own
	// goroutine, because it is network work and the dashboard must not wait for
	// it to open.
	go dk.rebed(ctx)
}

// StartDirector starts the event reader, the ticker and the schedule, and
// lets the player report a down relay directory through warn, the priority
// assembler's (nil without a priority pipeline).
func (dk *Deck) StartDirector(ctx context.Context, warn func(snapshot.Warning)) {
	dk.reader = newEventReader(ctx, dk.arbiter, dk.scripts, dk.severe.Row, dk.program.Send) // a read ends with the app (0.13.0 R4-A-08)
	if dk.player != nil {
		dk.reader.status, dk.reader.restore = dk.player.overlay, dk.player.pushStatus
	}
	dk.ticker = startTicker(ctx, dk.program, dk.client, dk.idx, dk.watch, dk.prefs, dk.arbiter, dk.scripts, dk.severe)
	// The rail learns what it is scoped to (0.16.0 D-73). Wired after the player so
	// the closure can close over the deck's own radius — one function, asked by
	// both the fence and the feed's filter.
	// AND THE EFFECTOR LEARNS WHAT THE RAIL IS SCOPED TO (0.16.0 D-75), so the fence
	// can travel with the air and the rail can be re-tested when it moves.
	// Wired after the ticker, because the deck's `fence()` is where a scope
	// becomes a fence — one translation, not two.
	if mc := dk.masterControl(); mc != nil {
		mc.mu.Lock()
		mc.fence = dk.ticker.fence
		// How to silence the programme (0.16.0 F-91). The player owns the broadcast
		// engine; MasterControl owns whether the station is broadcasting at all,
		// and standby has to reach the words that are already going out.
		if dk.player != nil {
			mc.silenceProgramme = dk.player.stopRead
			mc.playBed, mc.stopBed = dk.playBed, dk.stopBed // the bed heard on air and on a cut, stopped on standby (0.18.0 D-215)
		}
		mc.mu.Unlock()
	}
	dk.ticker.setScope(func() airScope {
		return scopeFor(&dk.owner, func() airScope { return listenerScope(dk.prefs.radius, dk.watch) }, dk.station)
	}) // the ticker ties events to the LIVE watchlist (re-homed on every Commit), and feeds the severe index
	// The schedule runs from here, over the SAME arbiter and effector the ticker
	// is given above, and it drives the live alert rail.
	// TWO LISTS, BECAUSE THERE ARE TWO PROGRAMMES (0.16.0 D-72, D-76). The
	// STATION's pool is what its Producer offers and what its Composer resolves
	// against; the LISTENER's watchlist is what the monitor's rotation moves
	// through: the station's seams read the pool, and the cut-over belongs to
	// the monitor.
	dk.schedule = startSchedule(ctx, dk.arbiter, dk.scripts, dk.ticker.clock, dk.player, dk.pool, dk.resolvable, dk.watch, dk.ticker, dk.program.Send,
		bedSeams{note: dk.noteBedCarrying, selected: dk.selectedRelay})
	dk.wireDeckWarnings(warn)
}

// SetLocations feeds the severe index a tier's publish: the snapshot each
// publisher is about to send.
func (dk *Deck) SetLocations(tier int, snap *snapshot.Snapshot) {
	dk.severe.SetLocations(tier, snap)
}

// StationMoved re-fences the rail and re-resolves the bed after the station
// moves.
//
// THE RAIL IS RE-TESTED AGAINST THE NEW FENCE (0.16.0 D-154). The station's service
// area IS the rail's fence on the console, so moving the region moves the
// fence — and everything already admitted was admitted under the old one.
// Without this a narrowing from 100 miles to 25 leaves a 100-mile hazard
// sitting on the rail: `Aired.Fence`'s guard is written for the air, and the
// air does not move when a setting changes.
//
// CALLED AFTER THE STATION IS INSTALLED, NOT BEFORE. The fence is ASKED of the
// scope in force, and the scope in force is the one the root has just
// installed — asking first would re-fence the rail to the region the station
// has left.
//
// SYNCHRONOUS, UNLIKE THE BED. This is an event handed to a pump, not network
// work; the operator waiting on the save is not waiting on it.
func (dk *Deck) StationMoved(ctx context.Context) {
	if dk == nil {
		return
	}
	if mc := dk.masterControl(); mc != nil {
		mc.Refence()
	}
	// The bed re-resolves with the region (0.16.0 D-117). Which relays actually stream
	// is a fact about the station's REGION, so moving the region asks the
	// question again — otherwise the selector goes on offering the relays of the
	// place the station has left.
	//
	// ON ITS OWN GOROUTINE, because this is network work and the caller is a
	// settings save the operator is waiting on.
	if ctx != nil {
		go dk.rebed(ctx)
	}
}

// StopProducer stops the ticker and ends a severe-event read.
//
// THE TICKER IS READ UNDER THE LOCK AND WAITED FOR AFTER IT. Its cycle takes
// the root's lock for the watchlist tie, so waiting for it under the lock
// deadlocks, and q leaves the station running.
func (dk *Deck) StopProducer() {
	if dk == nil {
		return
	}
	dk.mu.Lock()
	ticker := dk.ticker
	dk.mu.Unlock()
	if ticker != nil {
		ticker.stop()
	}
	if dk.reader != nil {
		dk.reader.End() // a [space] read in progress ends with the app, its goroutine waited for (0.13.0 R4-A-08)
	}
}

// StopDirector stops the schedule, LAST, and waits for it. The schedule's
// tick goroutine writes to the pump, so both have an owner here rather than
// being abandoned to the context, where a fire-and-forget goroutine can
// outlive what it writes to and race it.
func (dk *Deck) StopDirector() {
	if dk == nil {
		return
	}
	dk.schedule.stop()
}

// SynthSource is the running synthesized broadcast, for the diagnostics: nil
// when there is no player or a relay is playing.
func (dk *Deck) SynthSource() interface{ Cached() (int, int) } {
	if dk == nil {
		return nil
	}
	return dk.player.synthSource()
}
