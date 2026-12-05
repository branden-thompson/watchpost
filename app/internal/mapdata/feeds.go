package mapdata

// feeds.go — the map data's entry point: what the composition root gives it
// (Config), the constructor, and the steps RunDashboard takes it through, in
// the order it takes them (0.19.6 design AP-4).

import (
	"context"
	"os"
	"sync"
	"sync/atomic"

	"github.com/branden-thompson/watchpost/app/internal/runshare"
	"github.com/branden-thompson/watchpost/domains/airquality"
	"github.com/branden-thompson/watchpost/domains/fire"
	"github.com/branden-thompson/watchpost/domains/locations/geodata"
	"github.com/branden-thompson/watchpost/domains/marine/coops"
	"github.com/branden-thompson/watchpost/domains/radar"
	"github.com/branden-thompson/watchpost/domains/weather/nws"
	"github.com/branden-thompson/watchpost/domains/weather/nws/zones"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/history"
	"github.com/branden-thompson/watchpost/platform/httpx"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// Config is what the map data is given by the composition root.
//
// THE STATION AND THE WATCHLIST ARE ASKED, NOT HELD. The root owns both; the
// map data reads each through a func the root hands it, so there is one answer
// to each and it is the root's.
type Config struct {
	Mu      *sync.Mutex                            // the root's livePipelines.mu (0.19.6 D-16): the map data's lock is the root's, by pointer
	Ctx     context.Context                        // RunDashboard's context, for the Propagation mode's updates
	Client  *httpx.Client                          // the data client: the zone shapes, the map's quakes and AirNow ride it
	Weather *nws.Provider                          // the weather provider
	Tides   *coops.Provider                        // the tides provider
	Fire    []snapshot.Provider                    // the fire family
	Marine  []snapshot.Provider                    // the marine family
	Rules   fire.Rules                             // the [fire] rings
	Watch   func() []snapshot.LocationRef          // the listener's live watchlist
	Station func() (snapshot.LocationRef, float64) // the station's transmitter and service radius
}

// Feeds is the map's side of the run: its feeds and memos, the zone shapes,
// the propagation client, the timing instrument and the history store.
type Feeds struct {
	// mu is the root's livePipelines.mu, by pointer (0.19.6 D-16). It guards
	// history.
	mu *sync.Mutex

	zoneShapes *zones.Store  // the outlines an alert's zones name (0.17.0)
	radar      *radarSources // 0.18.0 W8: the map's radar sources, over their own hardened client
	temp       *tempSources  // 0.18.0 W10: the map's temperature sources, over theirs
	// tempAnswers keeps a whole temperature answer for its hour (W14 P-16).
	tempAnswers lazyMemo[tempKey, tempCore]
	// airGrids keeps each box's air quality grid for its file's hour (W14 P-19).
	airGrids airGrids
	history  *history.Store // W18.3b: what the sources said, recorded (0.18.0 D-166); guarded by mu
	usage    usageCache     // its size as the Data tab says it, kept a while (0.18.0 U2-48)
	// lastMapRegion is the region the map last asked temperature for: the
	// history records it beside the station's (0.18.0 D-172).
	lastMapRegion atomic.Value
	maps          *mapBuilder          // builds the window's maps; nil builds none
	mapQuakes     *mapQuakes           // 0.18.0 D-122: the map's quake feeds, the listener's choice
	airnow        *airquality.Provider // 0.18.0 D-138: AirNow's reporting areas, for the map's air quality
	mapClients    []*httpx.Client      // 0.18.0 D-150: the radar's and the temperature's, counted for MAP STATUS
	tiles         *tileCounter         // 0.18.0 D-150: the basemap's tile fetches, counted
	problems      mapProblems          // 0.18.0 D-124: what went wrong with the map that the listener cannot act on
	propagation   propagationHolder    // 0.19.0 W4.1: the one go-ionomaps object, made on the first update
	timings       *timingLog           // W14's timing instrument (0.18.0 D-154): nil unless WATCHPOST_DEBUG_TIMING=1
	// mapHooks is the map's hooks, built once at launch, before the program
	// runs, and never written after: the Dashboard holds a pointer to it
	// (0.19.6 A-31, D-77).
	mapHooks mapview.Hooks
	// areaAlerts asks the service for the alerts of areas by code, and
	// areaMemo remembers its last answer (0.18.0 D-66, "Alerts in view").
	areaAlerts func(ctx context.Context, areas []string) ([]snapshot.Alert, error)
	areaMemo   lazyMemo[string, []snapshot.Alert]
	// areasOf remembers the last view's area codes: the estimate asks for
	// them on the UI goroutine at every answer, and a view's codes take 25
	// scans of every town (REVIEW 0.18.0 PF-7).
	areasOf lastViewAreas

	// What the root gives, through Config; idx through WireUVCities.
	ctx     context.Context
	weather *nws.Provider
	tides   *coops.Provider
	fire    []snapshot.Provider
	marine  []snapshot.Provider
	rules   fire.Rules
	idx     *geodata.Index
	watch   func() []snapshot.LocationRef
	station func() (snapshot.LocationRef, float64)
}

// New builds the map's clients and memos: the zone shapes, the map's own quake
// and air-quality feeds, and the radar and temperature clients, each over its
// own client - a client that cannot be built is no radar or temperature, and
// the map says none answered (W8, W10).
//
// The zone shapes share the data client, so the disk cache, the declared
// freshness and the conditional refresh are the ones already in place (MG-11,
// MG-13). They are seeded by the first map, once the watched places are known.
func New(c Config) *Feeds {
	fd := &Feeds{mu: c.Mu, ctx: c.Ctx, weather: c.Weather, tides: c.Tides, fire: c.Fire, marine: c.Marine, rules: c.Rules,
		watch: c.Watch, station: c.Station, timings: newTimingLog(),
		zoneShapes: zones.New(c.Client, ""), areaAlerts: c.Weather.AlertsInAreas, // 0.18.0 D-66
		mapQuakes: newMapQuakes(c.Client, ""),   // 0.18.0 D-122: the map's own quake feeds
		airnow:    airquality.New(c.Client, "")} // 0.18.0 D-138: AirNow's one national file
	if rs, rc, err := overClient(radar.NewClient, runshare.UserAgent, radarSourcesOver); err == nil {
		fd.radar, fd.mapClients = rs, append(fd.mapClients, rc)
	}
	if ts, tc, err := overClient(newTempClient, runshare.UserAgent, tempSourcesOver); err == nil {
		fd.temp, fd.mapClients = ts, append(fd.mapClients, tc)
	}
	return fd
}

// Attach readies the tiles' counters and the map builder, whose first map
// seeds the zones (0.18.0 FR-3.2).
func (fd *Feeds) Attach(ctx context.Context, version string) {
	fd.tiles = &tileCounter{}
	fd.maps = newProductionMapBuilder(version, fd.tiles, fd.seedOnFirstMap(ctx))
}

// WireUVCities keeps the index the station was given, for the map's namers and
// the alerts in view, and gives UV's markers the largest cities in view from
// it (0.18.0 D-167, D-186); with no temperature client, none.
func (fd *Feeds) WireUVCities(idx *geodata.Index) {
	fd.idx = idx
	if fd.temp == nil || fd.temp.uvCities == nil {
		return
	}
	fd.temp.uvCities.cities = citiesFrom(func() *geodata.Index { return fd.idx })
}

// FillConfig fills the map's and the history's rows of the console's
// configuration, and hands the window the map's hooks, held once here with
// the finder the root gives (0.19.0 FR-1.10). One ear times both the
// Router's frames and the map's picture. With no map data it fills nothing.
func (fd *Feeds) FillConfig(c *tty.Config, cfg config.Config, find func(context.Context, string) (snapshot.LocationRef, error)) {
	if fd == nil {
		return
	}
	c.SetHistory, c.ClearHistory = fd.setHistory, fd.clearHistory
	c.HistoryUsage, c.HistoryCost = fd.historyUsage, fd.historyCost // a longer retention says what it costs (0.18.0 D-231)
	hooks := fd.mapConfig(c, cfg)
	hooks.FindPlace = find
	fd.mapHooks = hooks
	c.Map, c.FrameTimed = &fd.mapHooks, hooks.Timed
}

// mapConfig is the map window's Settings (0.18.0), written into c, and its
// hooks, returned as one keyed literal (0.19.6 A-31, D-77), all but the
// finder, which FillConfig adds from the root's.
func (fd *Feeds) mapConfig(c *tty.Config, cfg config.Config) mapview.Hooks {
	c.MapSources = mapSourceList()                     // 0.18.0 W1.12, D-75: what the map contacts, for the Status window (FR-9.4)
	c.MapRetention = mapRetention()                    // 0.18.0 W3.8 (FR-3.9)
	c.Maps = cfg.Maps                                  // 0.18.0 W1.10
	c.MapDescription = cfg.MapDescription              // 0.18.0 W1.10
	c.MapScale = cfg.MapScale                          // 0.18.0 W1.11, W4.3
	c.MapNearbyKm = cfg.MapNearbyKm                    // 0.18.0 W1.11, W9.2
	c.MapRadarSource = cfg.MapRadarSource              // 0.18.0 D-83: the lower 48's radar
	c.MapTempSource = cfg.MapTemperatureSource         // 0.16.0 D-93, 0.18.0 D-190: the map's temperature
	c.MapRainDetail = cfg.MapRainDetail                // 0.18.0 D-192: the rain's density past NDFD's reach
	c.MapUVCities = cfg.MapUVCities                    // 0.18.0 D-202: how many cities UV asks EPA for
	c.MapPropRadius = cfg.MapPropagationRadiusKm       // 0.19.0 D-100: the Propagation mode's near-vertical radius
	c.MapPropNoise = cfg.MapPropagationNoise           // 0.19.0 D-187: the reference circuit's noise
	c.MapPropRefresh = cfg.MapPropagationRefresh       // 0.19.0 D-120: how often an open mode asks again
	c.MapPropNoReadings = cfg.MapPropagationNoReadings // 0.19.0 D-105: while no station readings are held
	c.MapPropStations = cfg.MapPropagationStations     // 0.19.0 D-214: whether GIRO is asked for stations
	c.MapColourDepth = cfg.MapColourDepth              // 0.19.0 D-207: the map's colour depth
	c.MapPlaybackMs = cfg.MapPlaybackMs                // 0.19.0 D-361: the playback speed
	c.NoColor = os.Getenv("NO_COLOR") != ""            // and NO_COLOR, which means none whatever is chosen
	c.MapRadarAhead = cfg.MapRadarAheadHours           // 0.18.0 D-114: the radar loop's hours ahead
	c.MapQuakeFeed = cfg.MapQuakeFeed                  // 0.18.0 D-122: the quakes the map draws
	c.MapLayerChoice = cfg.MapLayers                   // 0.18.0 W1.11
	c.MapLayers = windowLayers()                       // 0.18.0 W1.13: the registry's layers
	c.MapDetailChoice = cfg.MapDetail                  // UAT-1 0.18.0 D-65: the map's detail
	c.MapDetailLevel = cfg.MapDetailLevel              // UAT-1 0.18.0 D-67: its level
	c.PropagationAck = cfg.PropagationAck              // 0.19.0 A-9: the acknowledgement's wording last seen
	return mapview.Hooks{
		NewMap:             fd.newMap(),                                       // the map window builds it on the first g (0.18.0 FR-3.2)
		MapFeed:            fd.mapFeed,                                        // the alerts it draws (0.18.0 FR-4.1)
		MapRadar:           fd.mapRadar,                                       // 0.18.0 W8: the radar it draws
		MapTemperature:     fd.mapTemperature,                                 // 0.18.0 W10: the temperature it draws
		ClearMapData:       fd.clearMapData,                                   // 0.18.0 W3.8: Settings' Clear map data
		MapDisk:            fd.mapDisk(),                                      // 0.18.0 PF-4: the live map names its disk cache again after a clear
		MapCost:            fd.mapCost,                                        // 0.18.0 W1.14: the registry's estimate
		MapAreaName:        mapAreaNamer(fd.idx),                              // UAT-1 0.18.0 D-64: the title names what is in view
		PlaceNear:          placeNamer(fd.idx),                                // 0.19.0 AX-1: the Propagation mode's centre named anywhere
		PropagationUpdate:  fd.propagationUpdate,                              // 0.19.0 W4.1: the Propagation mode's update, its one owner (D-131)
		SavePropagationAck: savePropagationAck,                                // and kept once closed (0.19.0 D-81)
		Timed:              fd.timings.hook(),                                 // W14's instrument: nil unless WATCHPOST_DEBUG_TIMING=1
		MapFrame:           newFrameLog().hook(),                              // 0.18.0 D-198's recorder: nil unless WATCHPOST_DEBUG_MAPFRAMES names a file
		MapFrameText:       os.Getenv("WATCHPOST_DEBUG_MAPFRAMES_TEXT") != "", // the recorder keeps each frame's text too
		MapProblem:         fd.problems.note,                                  // 0.16.0 D-124: the diagnostics', never the listener's
		MapClosed:          fd.mapClosed,                                      // 0.18.0 D-162: the zone store's memory goes when the map closes
	}
}

// savePropagationAck keeps the version of the acknowledgement seen (0.19.0
// A-9).
func savePropagationAck(version int) error {
	return runshare.SavePreference(func(cfg *config.Config) { cfg.PropagationAck = version })
}

// Note records a problem the listener cannot act on, for the diagnostics
// (0.16.0 D-124, I-3).
func (fd *Feeds) Note(problem string) { fd.problems.note(problem) }

// SettlePropagation waits, bounded, for a propagation update in flight, so it
// keeps GIRO's throttle state before the app ends (0.19.0 D-213).
func (fd *Feeds) SettlePropagation() {
	if fd == nil {
		return
	}
	fd.propagation.settle(settleBound)
}

// FillStats fills the Status window's map rows: the map's own clients'
// counters (0.18.0 D-150) with the propagation client's (0.19.0 D-169), the zone shapes,
// and the problems the listener cannot act on (0.16.0 D-124).
func (fd *Feeds) FillStats(st *tty.Stats) {
	if fd == nil {
		return
	}
	st.MapRequests = httpx.MergeRequestStats(runshare.RequestStatsOf(fd.mapClients), fd.tiles.stats(), fd.propagation.requestStats())
	if fd.zoneShapes != nil {
		z := fd.zoneShapes.Stats()
		st.ZoneShapes = tty.ZoneShapeStats{Fetched: z.Fetched, Failed: z.Failed, Served: z.Served, Held: z.Held}
	}
	st.MapProblems = fd.problems.last()
}

// PropagationWireBytes is what the propagation client has read off the wire,
// for the counters (0.19.0 G1); 0 before the first update makes it.
func (fd *Feeds) PropagationWireBytes() int64 {
	if fd == nil {
		return 0
	}
	return fd.propagation.wireBytes()
}

// TimingRecords is the timing instrument's intervals, for the dump (W14); nil
// unless WATCHPOST_DEBUG_TIMING=1.
func (fd *Feeds) TimingRecords() []TimingRecord {
	if fd == nil {
		return nil
	}
	return fd.timings.last()
}
