// dashboard.go — RunDashboard wires the live program: config locations →
// providers → the tiered scheduler → published snapshots, streamed into the
// terminal program. With WATCHPOST_DEBUG_TIMING=1 the time from start to the
// first fully populated snapshot is logged to stderr on exit.

package app

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/app/internal/deck"
	"github.com/branden-thompson/watchpost/app/internal/run"
	"github.com/branden-thompson/watchpost/domains/airquality"
	"github.com/branden-thompson/watchpost/domains/fire"
	"github.com/branden-thompson/watchpost/domains/fire/firms"
	"github.com/branden-thompson/watchpost/domains/fire/hms"
	"github.com/branden-thompson/watchpost/domains/fire/wfigs"
	"github.com/branden-thompson/watchpost/domains/locations"
	"github.com/branden-thompson/watchpost/domains/locations/geodata"
	"github.com/branden-thompson/watchpost/domains/marine/coops"
	"github.com/branden-thompson/watchpost/domains/marine/ndbc"
	"github.com/branden-thompson/watchpost/domains/radar"
	"github.com/branden-thompson/watchpost/domains/radio/synth"
	"github.com/branden-thompson/watchpost/domains/weather/nws"
	"github.com/branden-thompson/watchpost/domains/weather/nws/zones"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/modes/tty/console"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/history"
	"github.com/branden-thompson/watchpost/platform/httpx"
	"github.com/branden-thompson/watchpost/platform/invariant"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	"github.com/branden-thompson/watchpost/platform/term"
)

// Options are the dashboard's launch switches.
type Options struct {
	OpenSetup bool // open the Setup window at once (`watchpost setup`); it also opens itself on a first run or an empty watchlist (UAT 100)
	ASCII     bool // --ascii: row marks and legend in their ASCII forms (A11-10)
}

// newLivePipelines is the run's pipelines over its clients and providers:
// the marine, fire and seismic feeds, the map's own quake and air-quality
// feeds, and the radar and temperature clients, each over its own client - a
// client that cannot be built is no radar or temperature, and the map says
// none answered (W8, W10).
func newLivePipelines(ctx context.Context, cfg config.Config, client *httpx.Client, provider *nws.Provider,
	tides *coops.Provider, tidesClient *httpx.Client, fireProvs []snapshot.Provider, firmsProv *firms.Provider) *livePipelines {
	// The shapes of the zones an alert names. It shares the client, so the
	// disk cache, the declared freshness and the conditional refresh are the
	// ones already in place (MG-11, MG-13). Seeded by the first map, once the
	// watched places are known.
	zoneShapes := zones.New(client, "")
	lp := &livePipelines{ctx: ctx, provider: provider, timings: newTimingLog(),
		providerFamilies: newProviderFamilies(client, provider, tides, fireProvs, cfg),
		firms:            firmsProv, rules: fireRules(cfg.Fire),
		clients: []*httpx.Client{client, tidesClient}, weather: provider, tides: tides,
		zoneShapes: zoneShapes, areaAlerts: provider.AlertsInAreas, // 0.18.0 D-66
		mapQuakes: newMapQuakes(client, ""),   // 0.18.0 D-122: the map's own quake feeds
		airnow:    airquality.New(client, "")} // 0.18.0 D-138: AirNow's one national file
	if rs, rc, err := overClient(radar.NewClient, run.UserAgent, radarSourcesOver); err == nil {
		lp.radar, lp.mapClients = rs, append(lp.mapClients, rc)
	}
	if ts, tc, err := overClient(newTempClient, run.UserAgent, tempSourcesOver); err == nil {
		lp.temp, lp.mapClients = ts, append(lp.mapClients, tc)
	}
	return lp
}

// RunDashboard starts the live TUI. Returns after the user quits.
func RunDashboard(version string, opt Options) error {
	start := time.Now()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	refs := refsFromConfig(cfg.Locations)
	openSetup := opt.OpenSetup || cfg.FirstRun || len(refs) == 0
	// MaxRetries 1 (quality pass Q1, plan §2.3): the scheduler already
	// rehydrates at 10/20/40 s, so this client keeps one retry for the
	// sub-second heal of a blip; the per-host memo bounds an outage. The
	// rest of the policy lives in newDataClient (Q5: one owner).
	client, err := newDataClient(1)
	if err != nil {
		return err
	}
	provider := nws.New(client, "")

	keyOverrides := toKeyMap(cfg.Keys)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopSay, swept, unswept := sayChildren(run.UserCacheSubdir("say-children"), synth.SystemProcs{}) // orphans ended, this run's children held and ended at exit (FR-9.1, FR-9.2)
	defer stopSay()

	applyThemes(cfg.Theme) // built-ins + user theme files; persisted choice (UAT 53)
	tides, tidesClient, err := newCoops()
	if err != nil {
		return err
	}
	fireProvs, firmsProv := fireProviders(client, cfg) // B5
	lp := newLivePipelines(ctx, cfg, client, provider, tides, tidesClient, fireProvs, firmsProv)
	if w := sweptWords(swept, unswept); w != "" {
		lp.problems.note(w) // the diagnostics', never the listener's (D-124, I-3)
	}
	lp.attachMaps(ctx, version, start)
	idx, resolver, resolverErr := loadGeodata(client)
	lp.giveItAStation(cfg, idx, client, provider)
	lp.wireUVCities()
	model, err := tty.NewDashboard(lp.ttyConfig(version, opt, openSetup, cfg, keyOverrides, resolver, resolverErr, firmsProv))
	if err != nil {
		return err // e.g. a '?' rebind in [keys] — actionable from term.Merge
	}
	model, stopRadio := lp.deck.Dress(model) // B4 / UAT 97 / 114 / P4 / 0.14.0
	defer stopRadio()
	p := tea.NewProgram(tty.NewRouter(model)) // THE MODEL IS THE ROUTER (P0, FR-1.1)
	lp.attachDeck(ctx, p, client, cfg.UpdateCheck, version, start)

	firstFullNanos := lp.startPipelines(ctx, p, refs, idx, cfg, start)
	// Cancel BEFORE waiting (red-team 0.9.0 C-2): stopAll waits for every
	// in-flight fetch, and a quit during the launch burst or a slow network
	// would otherwise sit through pacing waits and retries.
	defer func() { cancel(); lp.stopAll() }()

	if err := runProgram(p); err != nil {
		return err
	}
	reportTiming(time.Duration(firstFullNanos.Load()))
	return nil
}

// closeOnExit closes Observer's map in the model the program ended with
// (0.18.0 W2.6, FR-8.2): its commands cancelled and joined, the map let go.
func closeOnExit(final tea.Model) {
	if c, ok := final.(interface{ CloseMap() }); ok {
		c.CloseMap()
	}
}

// runProgram runs the terminal program and turns its failure into one the
// listener can act on.
//
// EXTRACTED AT THE STATEMENT CEILING (P10-04, D-159), the same remedy
// `tickerState` applies: RunDashboard stays within its statement budget rather
// than the rule being exempted.
//
// THE TRANSLATION IS THE POINT, not the call. A terminal library's "open
// /dev/tty: device not configured" names a dependency the listener did not
// choose and no step they can take; the sentence below names the step.
func runProgram(p *tea.Program) error {
	final, err := p.Run()
	closeOnExit(final) // 0.18.0 W2.6: the map's workers joined, the map let go
	if err == nil {
		return nil
	}
	// AN ACTIONABLE ERROR, NOT THE TERMINAL LIBRARY'S (VALIDATE red team).
	// Piping or redirecting stdin makes the library report "bubbletea: error
	// opening TTY: … open /dev/tty: device not configured", which names a
	// dependency the listener did not choose and no step they can take.
	// Watchpost is a full-screen program: without a terminal it has nothing
	// to draw on, and the fix is to run it in one.
	if strings.Contains(err.Error(), "TTY") || strings.Contains(err.Error(), "/dev/tty") {
		return fmt.Errorf("watchpost needs a terminal to draw in, and this one has no TTY " +
			"(stdin looks piped or redirected). Run `watchpost` directly in a terminal window; " +
			"for a one-shot text report that needs no terminal, use `watchpost report`")
	}
	return fmt.Errorf("dashboard failed: %w", err)
}

// giveItAStation settles everything the console needs to exist BEFORE it is
// built (D-72).
//
// EXTRACTED AT THE STATEMENT CEILING (P10-04, D-159), and it is a phase rather
// than a grab-bag: every line here answers "where is this station, and what can
// it reach", which is the one question `ttyConfig` reads out a moment later.
//
// IT CANNOT BE PUBLISHED INSTEAD. The console opens showing where the station
// transmits from; the program's loop does not start until `p.Run()`, and a Send
// before then blocks for ever. So it has to be TRUE by now, not announced later.
//
// THE DECK IS READIED HERE, AFTER THE STATION: its bed's kept relay is matched
// against the station's region, and it reads the station, the pool and the
// watchlist through the root's own methods.
func (lp *livePipelines) giveItAStation(cfg config.Config, idx *geodata.Index, client *httpx.Client, provider *nws.Provider) {
	lp.unknownKeys = append([]string(nil), cfg.Unknown...)
	lp.idx = idx
	lp.setStation(stationFrom(cfg))
	lp.deck = deck.New(deck.Config{Mu: &lp.mu, Loaded: cfg, Client: client, Provider: provider, Index: idx,
		Watch: lp.currentWatch, Pool: lp.producer(), Station: lp.stationReach,
		Fire: lp.fireFor, Seismic: lp.seismicFor, Marine: lp.marineFor, PersistUI: setUIHook})
}

// loadGeodata loads the embedded location index ONCE and builds the resolver
// that shares it.
//
// ONE CONCERN (Q3, L1-F21/L4-F5): the resolver and the
// seed list read the same index, and loading it twice would be two answers to
// where a place is. Extracted at the statement ceiling (P10-04, D-159).
//
// A FAILED LOAD IS NOT A FAILED START. The index's error travels INTO the
// resolver rather than out of here — the app runs without it, and the surfaces
// that need a place say so themselves.
func loadGeodata(client *httpx.Client) (*geodata.Index, *locations.Resolver, error) {
	idx, idxErr := geodata.Load()
	r, err := newResolver(client, idx, idxErr) // one resolver serves Resolve and Suggest
	return idx, r, err
}

// startPipelines launches the priority, recent, and ticker pipelines and marks
// the FIRMS status, returning the CAS-guarded first-full-snapshot timer the
// caller reports on exit (extracted so RunDashboard stays within the P10-04
// statement budget).
func (lp *livePipelines) startPipelines(ctx context.Context, p *tea.Program, refs []snapshot.LocationRef, idx *geodata.Index, cfg config.Config, start time.Time) *atomic.Int64 {
	firstFullNanos := &atomic.Int64{} // written by concurrent tier publishes, so atomic
	// The favourites ride the client's priority lane (UAT 64): their
	// requests never queue behind the seed pipeline's launch burst.
	lp.mu.Lock()
	lp.priority = startPriority(httpx.WithPriority(ctx), p, lp.providers(), refs, func(snap *snapshot.Snapshot) {
		// M1: CAS records only the first fully-populated publish.
		if fullyPopulated(snap) {
			firstFullNanos.CompareAndSwap(0, int64(time.Since(start)))
		}
		lp.deck.SetLocations(0, snap)
	}, lp.recordFragment)
	// UAT 48: 50 most-recent; UAT 96: the saved stack comes back on top, the seeds fill below.
	// THE STATION'S POOL RIDES THE RECENT PIPELINE (D-99). The console's pool table
	// needs enough weather to decide on a location, and this is the machinery that
	// already fetches a bounded set at a slow cadence — see withPool.
	//
	// `lp.poolRefs` DIRECTLY, not `currentPool()`: the lock is held here.
	recentRefs := withPool(restoreRecent(refsFromConfig(cfg.Recent), refs, seedRecent(idx, refs, tty.RecentCap), tty.RecentCap), lp.poolRefs, refs)
	lp.recent = startRecent(ctx, p, lp.providers(), recentRefs, func(snap *snapshot.Snapshot) { lp.deck.SetLocations(1, snap) }) // the tty owns the caps (Q6, L3-F11)
	lp.mu.Unlock()
	lp.markFIRMS()    // unkeyed FIRMS reads "off" in the API status, not "ok" (UAT 100)
	lp.setWatch(refs) // seed the live watchlist the ticker ties events to
	lp.deck.StartVoice(ctx)
	lp.startHistory(ctx, tty.HistoryRetention{Hours: cfg.HistoryHours, Trends: cfg.HistoryTrends}) // W18.3b: recorded whenever watchpost runs, in any mode (D-172), kept as the Data tab chose (D-175)
	lp.deck.StartDirector(ctx, lp.priorityWarn())
	return firstFullNanos
}

// priorityWarn is the priority assembler's warn, for the deck's down relay
// directory (Q1, PR-9); nil without a priority pipeline.
func (lp *livePipelines) priorityWarn() func(snapshot.Warning) {
	if lp.priority == nil {
		return nil
	}
	return lp.priority.asm.Warn
}

// ttyConfig assembles the dashboard config from the wired pipelines and the
// launch switches: the hook set the TTY reads.
func (lp *livePipelines) ttyConfig(version string, opt Options, openSetup bool, cfg config.Config, keyOverrides term.KeyMap, resolver *locations.Resolver, resolverErr error, firmsProv *firms.Provider) tty.Config {
	c := tty.Config{
		Version: version, KeyOverrides: keyOverrides, ASCII: opt.ASCII,
		Stats:         lp.ttyStats,                                                              // [S] REQUESTS / DUMPS rows (quality pass Q0)
		AlertRadiusMi: cfg.TickerRadiusMi,                                                       // the Setup window's Alert Notification Preference
		History:       tty.HistoryRetention{Hours: cfg.HistoryHours, Trends: cfg.HistoryTrends}, // W18: the Data tab's HISTORY (D-175, D-177)
		SetHistory:    lp.setHistory,
		ClearHistory:  lp.clearHistory,
		HistoryUsage:  lp.historyUsage,
		HistoryCost:   lp.historyCost, // a longer retention says what it costs (D-231)
		Resolve:       resolveHook(resolver, resolverErr),
		Suggest:       suggestHook(resolver),
		Setup:         lp.setup, // persist the default location + FIRMS key; key the live provider (UAT 100)
		OpenSetup:     openSetup,
		FirstRun:      cfg.FirstRun,      // the first-run Setup's esc keeps the location chosen (0.19.0 D-336)
		FIRMSKey:      firmsProv.KeyHint, // the Setup window shows a stored key is there (UAT 111)
		Commit:        lp.commit,         // persist watchlist + reconcile both pipelines (UAT 26/69)
		SetTheme:      setThemeHook,
		Units:         cfg.Units,
		Clock:         cfg.Clock,
		ReduceMotion:  cfg.ReduceMotion,              // 0.19.0 D-360
		Hydrate:       lp.hydrate,                    // hourly forecast on demand for RECENT rows (UAT 72)
		CreditGroups:  creditGroups(),                // About's data sets, a group a provider, each source once (W21)
		AboutWarnings: aboutWarnings(),               // About's warnings, the life-safety pointer last (W21, D-229)
		FireBoldMW:    fireRules(cfg.Fire).BoldFRPMW, // B5: one owner for the emphasis threshold — the [fire] rules
		// ONE OWNER FOR THE TWO RINGS: the detail states each ring beside the
		// list it admits, so the window and the spoken report agree on how far
		// either looked.
		FireRadiusKm:         fireRules(cfg.Fire).RadiusKm,
		FireIncidentRadiusKm: fireRules(cfg.Fire).IncidentRadiusKm,
		SeismicDays:          seismicRules(cfg.Seismic).LookbackDays, // one owner for the lookback window — the [seismic] rules
	}
	lp.deck.FillConfig(&c)
	lp.stationConfig(&c, cfg, resolver)
	// THE MAP'S HOOKS, HELD ONCE (0.19.6 A-31, D-77): kept by value here, in
	// the run's own long-lived state, so handing them out allocates nothing;
	// the finder is the resolver's, beside Resolve and Suggest. One ear times
	// both the Router's frames and the map's picture.
	hooks := lp.mapConfig(&c, cfg)
	hooks.FindPlace = findHook(resolver, resolverErr) // 0.19.0 FR-1.10: the Propagation mode's finder
	lp.mapHooks = hooks
	c.Map, c.FrameTimed = &lp.mapHooks, hooks.Timed
	return c
}

// stationConfig is the Broadcaster's station rows: the lookup that validates
// the operator's request, and the station's place and reach. The air, the bed
// and the acts on a card are the deck's rows (Deck.FillConfig).
func (lp *livePipelines) stationConfig(c *tty.Config, cfg config.Config, resolver *locations.Resolver) {
	// THE LOOKUP THAT VALIDATES THE OPERATOR'S REQUEST (R4).
	c.LocateInRadius = lp.locateInRadius(resolver)
	// WHERE THE STATION TRANSMITS FROM AND HOW FAR (D-72, D-93), and the two
	// Settings that derive it (D-115): the console draws and writes them, the
	// app persists and re-derives. Later changes arrive as a message; this is
	// what the console opens with.
	c.Transmitter, c.SetTransmitter = transmitterOf(cfg), lp.setTransmitter
	c.ServiceRadiusMi, c.SetServiceRadius = int(cfg.Broadcaster.ServiceRadius()), lp.setServiceRadius
	// THE BOUNDS TRAVEL WITH THE VALUE THEY BOUND (D-124): `platform/config`
	// owns both numbers alone.
	c.ServiceRadiusMinMi, c.ServiceRadiusMaxMi = config.MinServiceRadiusMi, config.MaxServiceRadiusMi
	c.StationArea = console.StationAreaMsg{
		Transmitter: lp.currentStation().transmitter,
		RadiusMi:    lp.currentStation().radiusMi,
		Pool:        lp.currentPool(),
	}
}

// mapConfig is the map window's Settings (0.18.0), written into c, and its
// hooks, returned as one keyed literal (0.19.6 A-31, D-77), all but the
// finder, which ttyConfig adds from the resolver.
func (lp *livePipelines) mapConfig(c *tty.Config, cfg config.Config) tty.Hooks {
	c.MapSources = mapSourceList()                     // 0.18.0 W1.12, D-75: what the map contacts, for the Status window (FR-9.4)
	c.MapRetention = mapRetention()                    // 0.18.0 W3.8 (FR-3.9)
	c.Maps = cfg.Maps                                  // 0.18.0 W1.10
	c.MapDescription = cfg.MapDescription              // 0.18.0 W1.10
	c.MapScale = cfg.MapScale                          // 0.18.0 W1.11, W4.3
	c.MapNearbyKm = cfg.MapNearbyKm                    // 0.18.0 W1.11, W9.2
	c.MapRadarSource = cfg.MapRadarSource              // D-83: the lower 48's radar
	c.MapTempSource = cfg.MapTemperatureSource         // D-93, D-190: the map's temperature
	c.MapRainDetail = cfg.MapRainDetail                // D-192: the rain's density past NDFD's reach
	c.MapUVCities = cfg.MapUVCities                    // D-202: how many cities UV asks EPA for
	c.MapPropRadius = cfg.MapPropagationRadiusKm       // 0.19.0 D-100: the Propagation mode's near-vertical radius
	c.MapPropNoise = cfg.MapPropagationNoise           // 0.19.0 D-187: the reference circuit's noise
	c.MapPropRefresh = cfg.MapPropagationRefresh       // 0.19.0 D-120: how often an open mode asks again
	c.MapPropNoReadings = cfg.MapPropagationNoReadings // 0.19.0 D-105: while no station readings are held
	c.MapPropStations = cfg.MapPropagationStations     // 0.19.0 D-214: whether GIRO is asked for stations
	c.MapColourDepth = cfg.MapColourDepth              // 0.19.0 D-207: the map's colour depth
	c.MapPlaybackMs = cfg.MapPlaybackMs                // 0.19.0 D-361: the playback speed
	c.NoColor = os.Getenv("NO_COLOR") != ""            // and NO_COLOR, which means none whatever is chosen
	c.MapRadarAhead = cfg.MapRadarAheadHours           // D-114: the radar loop's hours ahead
	c.MapQuakeFeed = cfg.MapQuakeFeed                  // D-122: the quakes the map draws
	c.MapLayerChoice = cfg.MapLayers                   // 0.18.0 W1.11
	c.MapLayers = windowLayers()                       // 0.18.0 W1.13: the registry's layers
	c.MapDetailChoice = cfg.MapDetail                  // UAT-1 D-65: the map's detail
	c.MapDetailLevel = cfg.MapDetailLevel              // UAT-1 D-67: its level
	c.PropagationAck = cfg.PropagationAck              // 0.19.0 A-9: the acknowledgement's wording last seen
	return tty.Hooks{
		NewMap:             lp.newMap(),                                       // the map window builds it on the first g (FR-3.2)
		MapFeed:            lp.mapFeed,                                        // the alerts it draws (FR-4.1)
		MapRadar:           lp.mapRadar,                                       // 0.18.0 W8: the radar it draws
		MapTemperature:     lp.mapTemperature,                                 // 0.18.0 W10: the temperature it draws
		ClearMapData:       lp.clearMapData,                                   // 0.18.0 W3.8: Settings' Clear map data
		MapDisk:            lp.mapDisk(),                                      // PF-4: the live map names its disk cache again after a clear
		MapCost:            lp.mapCost,                                        // 0.18.0 W1.14: the registry's estimate
		MapAreaName:        mapAreaNamer(lp.idx),                              // UAT-1 D-64: the title names what is in view
		PlaceNear:          placeNamer(lp.idx),                                // 0.19.0 AX-1: the Propagation mode's centre named anywhere
		PropagationUpdate:  lp.propagationUpdate,                              // 0.19.0 W4.1: the Propagation mode's update, its one owner (D-131)
		SavePropagationAck: savePropagationAck,                                // and kept once closed (D-81)
		Timed:              lp.timings.hook(),                                 // W14's instrument: nil unless WATCHPOST_DEBUG_TIMING=1
		MapFrame:           newFrameLog().hook(),                              // D-198's recorder: nil unless WATCHPOST_DEBUG_MAPFRAMES names a file
		MapFrameText:       os.Getenv("WATCHPOST_DEBUG_MAPFRAMES_TEXT") != "", // the recorder keeps each frame's text too
		MapProblem:         lp.problems.note,                                  // D-124: the diagnostics', never the listener's
		MapClosed:          lp.mapClosed,                                      // D-162: the zone store's memory goes when the map closes
	}
}

// savePropagationAck keeps the version of the acknowledgement seen (0.19.0
// A-9).
func savePropagationAck(version int) error {
	return run.SavePreference(func(cfg *config.Config) { cfg.PropagationAck = version })
}

// attachMaps readies the map's side of the run: the diagnostics, the tiles'
// counters and the map builder, whose first map seeds the zones (0.18.0
// FR-3.2).
func (lp *livePipelines) attachMaps(ctx context.Context, version string, start time.Time) {
	lp.attachDiagnostics(ctx, start)
	lp.tiles = &tileCounter{}
	lp.maps = newProductionMapBuilder(version, lp.tiles, lp.seedOnFirstMap(ctx))
}

// wireUVCities gives UV's markers the largest cities in view, from the index
// the station was given (D-167, D-186); with no temperature client, none.
func (lp *livePipelines) wireUVCities() {
	if lp.temp == nil || lp.temp.uvCities == nil {
		return
	}
	lp.temp.uvCities.cities = citiesFrom(func() *geodata.Index { return lp.idx })
}

// attachDeck takes ownership of the player and starts what rides with it: the
// live clock the broadcast reads, this run's launch time, and the hourly
// "is there a newer Watchpost?" check (0.14.0, release.go).
//
// One step because it is one moment — the deck exists, so everything that needs
// it can be wired — and because RunDashboard is at the safety gate's statement
// ceiling and each of these on its own line is a line it does not have.
func (lp *livePipelines) attachDeck(ctx context.Context, p *tea.Program, client *httpx.Client, updateCheck bool, version string, start time.Time) {
	lp.program = p
	lp.started, lp.release = start, newReleaseWatch(version, updateCheck)
	lp.release.start(ctx, client)
	lp.deck.Attach(p)
}

// attachDiagnostics builds the dump and its triggers (quality pass Q0):
// SIGUSR1 on Unix, and the opt-in loopback server everywhere.
func (lp *livePipelines) attachDiagnostics(ctx context.Context, start time.Time) {
	lp.dump = newDumper(run.UserCacheSubdir("profiles"), start, lp.sources, lp.ttyStats)
	startDumpTrigger(ctx, lp.dump)
	startDebugProfiles(lp.dump)
}

// currentWatch is the live watchlist the ticker ties events to (D5) and centres
// the radius filter on — a fresh slice per Commit, so a read is a stable
// snapshot even if the set changes mid-cycle.
func (lp *livePipelines) currentWatch() []snapshot.LocationRef {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	return lp.watchRefs
}

// setWatch replaces the live watchlist (launch + every Commit).
func (lp *livePipelines) setWatch(refs []snapshot.LocationRef) {
	lp.mu.Lock()
	lp.watchRefs = append([]snapshot.LocationRef(nil), refs...)
	lp.mu.Unlock()
}

// coopsRatePerSec paces CO-OPS on its own token bucket (UAT 64) so tide
// traffic never competes with NWS/NDBC for slots, and stays polite: 30
// concurrent prediction calls were answered 200 in probing, while repeated
// station-list downloads drew 403s. The 60-location launch fires ~150 tide
// calls once (memoized per station afterwards) — ~30 s at 5/s; the
// priority batch reserves its slots up front and lands in seconds.
const coopsRatePerSec = 5

// newCoops builds the tides provider on its paced client (shared by the
// dashboard and report modes — single owner of the pacing knob). The
// client is returned too, so its request counters can be read.
func newCoops() (*coops.Provider, *httpx.Client, error) {
	c, err := httpx.New(coopsClientConfig())
	if err != nil {
		return nil, nil, err
	}
	return coops.New(c, ""), c, nil
}

// coopsClientConfig is the CO-OPS client's configuration, named so a test
// holds it: https only, and no dial to a private address but the proxy the
// environment names (D-270).
func coopsClientConfig() httpx.Config {
	return httpx.Config{UserAgent: run.UserAgent, RatePerSec: coopsRatePerSec, MaxRetries: 1, CacheDir: run.CacheDir(),
		RefusePrivate: true, HTTPSOnly: true}
}

// newAssembler registers every provider with its attribution line — the
// weather provider is the reference; marine providers are secondaries.
func newAssembler(refs []snapshot.LocationRef, providers []snapshot.Provider) *snapshot.Assembler {
	ids := make([]string, 0, len(providers))
	for _, pr := range providers {
		ids = append(ids, pr.ID())
	}
	asm := snapshot.NewAssembler(refs, ids)
	for _, pr := range providers {
		switch pr.ID() {
		case "nws":
			asm.SetAttribution(pr.ID(), "reference", nws.Attribution)
		case "nws-marine":
			asm.SetAttribution(pr.ID(), "secondary", nws.Attribution)
		case "ndbc":
			asm.SetAttribution(pr.ID(), "secondary", ndbc.Attribution)
		case "coops", "coops-obs":
			asm.SetAttribution(pr.ID(), "secondary", coops.Attribution)
		case "hms":
			asm.SetAttribution(pr.ID(), "secondary", hms.Attribution)
		case "wfigs":
			asm.SetAttribution(pr.ID(), "secondary", wfigs.Attribution)
		case "firms":
			asm.SetAttribution(pr.ID(), "secondary", firms.Attribution)
		}
	}
	return asm
}

// livePipelines reconciles the running pipelines when the watchlist
// changes (UAT 26, incremental per UAT 69): persist, then add/remove
// exactly the changed locations — a lookup is one location's requests,
// never a rebuild. Serialized — commits arrive from tea cmd goroutines.
type livePipelines struct {
	mu  sync.Mutex
	ctx context.Context

	// started is this run's launch, for [S]'s uptime; release is the hourly
	// "is there a newer Watchpost?" check (0.14.0).
	started time.Time
	release *releaseWatch

	// unknownKeys are the [radio.*] keys the config carried that this build
	// does not know (NFR-5). They are PRESERVED on save by platform/config;
	// this is only the reporting half, for [S].
	unknownKeys []string

	zoneShapes *zones.Store  // the outlines an alert's zones name (0.17.0)
	radar      *radarSources // 0.18.0 W8: the map's radar sources, over their own hardened client
	temp       *tempSources  // 0.18.0 W10: the map's temperature sources, over theirs
	// tempAnswers keeps a whole temperature answer for its hour (W14 P-16).
	tempAnswers lazyMemo[tempKey, tempCore]
	// airGrids keeps each box's air quality grid for its file's hour (W14 P-19).
	airGrids airGrids
	history  *history.Store // W18.3b: what the sources said, recorded (D-166)
	usage    usageCache     // its size as the Data tab says it, kept a while (U2-48)
	// lastMapRegion is the region the map last asked temperature for: the
	// history records it beside the station's (D-172).
	lastMapRegion atomic.Value
	maps          *mapBuilder // builds the window's maps; nil builds none
	program       *tea.Program
	provider      snapshot.Provider
	providerFamilies
	firms       *firms.Provider // the keyed one, so the Setup window can turn it on without a relaunch (UAT 100)
	rules       fire.Rules      // the [fire] rings, for the broadcast's fire report (UAT 114)
	priority    *pipeline
	recent      *recentPipeline
	mapQuakes   *mapQuakes           // 0.18.0 D-122: the map's quake feeds, the listener's choice
	airnow      *airquality.Provider // 0.18.0 D-138: AirNow's reporting areas, for the map's air quality
	mapClients  []*httpx.Client      // 0.18.0 D-150: the radar's and the temperature's, counted for MAP STATUS
	tiles       *tileCounter         // 0.18.0 D-150: the basemap's tile fetches, counted
	problems    mapProblems          // 0.18.0 D-124: what went wrong with the map that the listener cannot act on
	propagation propagationHolder    // 0.19.0 W4.1: the one go-ionomaps object, made on the first update
	timings     *timingLog           // W14's timing instrument (D-154): nil unless WATCHPOST_DEBUG_TIMING=1
	// mapHooks is the map's hooks, built once at launch, before the program
	// runs, and never written after: the Dashboard holds a pointer to it
	// (0.19.6 A-31, D-77).
	mapHooks tty.Hooks

	watchRefs []snapshot.LocationRef // the live watchlist the ticker ties events to; updated on Commit

	// THE STATION'S OWN WORLD (D-72, pool.go). `watchRefs` is the LISTENER's;
	// these are the Broadcaster's — where it transmits from, how far it reaches,
	// and the locations its Producer may offer. Two lists for two surfaces, so
	// the station can schedule more than the listener happens to watch.
	idx      *geodata.Index
	station  stationArea
	poolRefs []snapshot.LocationRef

	// Diagnostics (quality pass Q0): the clients whose counters the [S]
	// modal sums, the typed providers whose memos the dump gauges, the
	// deck, and the dumper itself.
	clients []*httpx.Client
	weather *nws.Provider
	// areaAlerts asks the service for the alerts of areas by code, and
	// areaMemo remembers its last answer (0.18.0 D-66, "Alerts in view").
	areaAlerts func(ctx context.Context, areas []string) ([]snapshot.Alert, error)
	areaMemo   lazyMemo[string, []snapshot.Alert]
	// areasOf remembers the last view's area codes: the estimate asks for
	// them on the UI goroutine at every answer, and a view's codes take 25
	// scans of every town (REVIEW PF-7).
	areasOf lastViewAreas
	tides   *coops.Provider
	deck    *deck.Deck // the shared deck, whole (deck.go)
	dump    *dumper
}

// fireFor is the radio deck's fire hook (UAT 114): the location's fire
// state from whichever pipeline carries it (favourites first), with the
// rings and the contributing feeds. Not Known → the report is skipped.
func (lp *livePipelines) fireFor(ref snapshot.LocationRef) synth.FireReport {
	for _, asm := range lp.assemblers() {
		if fs, lat, lon, ok := asm.FireFor(ref); ok { // the narrow read: no snapshot clone per cycle (REVIEW C2)
			return fireReportOf(fs, lat, lon, lp.rules, asm.ProviderStatus(lp.firms.ID()) == snapshot.ProviderOK)
		}
	}
	return synth.FireReport{}
}

// seismicFor is the radio deck's seismic hook (P4): the location's recent
// quakes from whichever pipeline carries it (favourites first). No state → the
// report is skipped.
func (lp *livePipelines) seismicFor(ref snapshot.LocationRef) synth.SeismicReport {
	for _, asm := range lp.assemblers() {
		if ss, lat, lon, ok := asm.SeismicFor(ref); ok { // the narrow read: no snapshot clone per cycle (REVIEW C2)
			return seismicReportOf(ss, lat, lon)
		}
	}
	return synth.SeismicReport{}
}

// markFIRMS mirrors the FIRMS key state into both assemblers' status rows.
func (lp *livePipelines) markFIRMS() {
	if lp.firms == nil {
		return
	}
	off := !lp.firms.Enabled()
	for _, asm := range lp.assemblers() {
		_ = asm.SetInactive(lp.firms.ID(), off)
	}
}

// assemblers are the pipelines' assemblers that exist, favourites first: an
// empty RECENT list starts a pipeline with none (W14, C-6).
func (lp *livePipelines) assemblers() []*snapshot.Assembler {
	var out []*snapshot.Assembler
	if lp.priority != nil && lp.priority.asm != nil {
		out = append(out, lp.priority.asm)
	}
	if lp.recent != nil && lp.recent.asm != nil {
		out = append(out, lp.recent.asm)
	}
	return out
}

// setup is the Setup window's finish (UAT 100): persist, then key the live
// FIRMS provider so fire data upgrades without a relaunch. The watchlist
// itself follows through the Commit hook (the window calls both, in order).
func (lp *livePipelines) setup(def snapshot.LocationRef, firmsKey string) error {
	if err := applySetup(def, firmsKey); err != nil {
		return err
	}
	if firmsKey != "" && lp.firms != nil {
		if err := lp.firms.SetKey(firmsKey); err != nil {
			return err
		}
		lp.markFIRMS()
	}
	return nil
}

// providers is the full provider set: weather reference + marine, fire and
// seismic secondaries.
func (lp *livePipelines) providers() []snapshot.Provider {
	return lp.all(lp.provider) // the families' one order, shared with the one-shot report
}

// providerFamilies is every data provider the station fetches from besides
// the weather provider, by family. newProviderFamilies is the one place they
// are built: the live pipelines and the one-shot report both take theirs from
// it, and so does TestEveryProviderHasAnEndpoint, so a provider added there is
// fetched by both and held to an endpoint. A family added here also needs its
// line in all.
type providerFamilies struct {
	marine  []snapshot.Provider // nws-marine + ndbc + coops (UAT 29 / 61 / 72)
	fire    []snapshot.Provider // hms + wfigs + firms (B5)
	seismic []snapshot.Provider // usgs
}

// newProviderFamilies builds every family on the data client. fire is
// fireProviders' answer, which the caller keeps for its FIRMS handle.
func newProviderFamilies(client *httpx.Client, provider *nws.Provider, tides *coops.Provider, fire []snapshot.Provider, cfg config.Config) providerFamilies {
	return providerFamilies{
		marine:  []snapshot.Provider{nws.NewMarine(provider), ndbc.New(client, ""), tides, coops.NewObs(tides)},
		fire:    fire,
		seismic: seismicProviders(client, cfg),
	}
}

// all is the weather provider and then every family, in the order both
// fetch paths ask them.
func (f providerFamilies) all(weather snapshot.Provider) []snapshot.Provider {
	out := append([]snapshot.Provider{weather}, f.marine...)
	out = append(out, f.fire...)
	return append(out, f.seismic...)
}

func (lp *livePipelines) stopAll() {
	lp.mu.Lock()
	priority, recent := lp.priority, lp.recent
	lp.mu.Unlock()
	// EVERY PIPELINE IS DRAINED AFTER RELEASING THE LOCK. A priority fetch
	// that lands records itself in the history, which takes lp.mu, and the
	// ticker's cycle takes it for the watchlist tie: waiting for either under
	// the lock deadlocks, and q leaves the station running.
	if priority != nil {
		priority.stop()
	}
	recent.stop()
	lp.deck.StopProducer()
	lp.propagation.settle(settleBound) // an update in flight keeps GIRO's throttle state before the app ends (D-213)
	lp.deck.StopDirector()             // LAST, and waited for
}

func (lp *livePipelines) commit(watch, recent []snapshot.LocationRef) error {
	// THE STATION'S POOL IS DERIVED BEFORE THE LOCK, not inside it: the scan
	// reads only the embedded tables and its argument, and `lp.mu` is held for
	// the rest of this function (D-72, pool.go).
	nextStation, nextPool, restation := lp.reStation(watch)
	if lp.weather != nil {
		// THE GRID CACHE FOLLOWS EVERY PLACE THE APP FETCHES (Q5, L4-F7, W14
		// P-13): the watchlist, the recent list and the station's pool - the
		// pool as it will stand after this commit.
		pool := nextPool
		if !restation {
			pool = lp.currentPool()
		}
		lp.weather.Retain(append(append(append([]snapshot.LocationRef(nil), watch...), recent...), pool...))
	}
	// PUBLISHED AFTER THE LOCK IS RELEASED, which is what this defer buys:
	// deferred first, it runs LAST, and `tea.Program.Send` must never be called
	// while `lp.mu` is held — the program's own handlers reach back into these
	// pipelines.
	var told *tea.Program
	defer func() {
		if told != nil {
			publishArea(told.Send, nextStation, nextPool)
		}
	}()
	lp.mu.Lock()
	defer lp.mu.Unlock()
	if err := invariant.Check(len(watch) <= 10, "watchlist cap is 10 (R-4)"); err != nil {
		return err
	}
	// LOCK ORDER: lp.mu -> config's. Held in that order here and nowhere in the
	// reverse, and the edit below must never reach config.Load or config.Save —
	// the config mutex is not reentrant. reloadCast's bare Load is the one to
	// keep out of any edit closure.
	if err := config.Mutate(func(cfg *config.Config) error {
		cfg.Locations = configLocations(watch)
		cfg.Recent = configLocations(recent) // UAT 96: the RECENT stack survives a restart
		return nil
	}); err != nil {
		return err
	}
	// UAT 69: incremental — only the changed locations move; nothing that
	// is already loaded re-requests, and the regular cadences continue.
	if lp.priority != nil {
		lp.priority.update(watch)
	}
	lp.watchRefs = append([]snapshot.LocationRef(nil), watch...) // re-home the ticker's tie to the new watchlist (under lp.mu, already held)
	// The station follows only if it was borrowing (D-72). A station
	// with a transmitter of its own does not move because the listener changed
	// what they are watching — that is the split.
	//
	// IT MOVES BEFORE THE PIPELINE IS RECONCILED, because the pipeline's
	// list is the recent locations AND the pool: reconciling first would fetch the
	// old station's candidates and then evict them a line later.
	if restation {
		lp.station, lp.poolRefs = nextStation, nextPool
		// TOLD, NOT LEFT TO BE NOTICED. The console draws the transmitter and
		// the radius and holds neither; a pool that moved without saying so
		// would leave it naming the region the station just left.
		told = lp.program // read under the lock; sent above, after it
	}
	// THE POOL IS PART OF THE LIST ON EVERY COMMIT, NOT JUST AT THE SEED
	// (D-112): reconciled against the listener's list alone, `SetLocations`
	// would stop the pool's schedulers and drop its data. A moved station's
	// new pool is what is fetched, as it is what is published. Watched places
	// stay the priority pipeline's (D-208).
	if lp.recent != nil {
		lp.recent.update(withPool(recent, lp.poolRefs, watch))
	}
	return nil
}

// hydrate is the dashboard's Hydrate hook.
func (lp *livePipelines) hydrate(ref snapshot.LocationRef) { lp.recent.hydrateHourly(ref) }
