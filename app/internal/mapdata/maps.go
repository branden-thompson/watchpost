package mapdata

// maps.go — the Observer's map, built at the composition root (0.18.0).
//
// THE MAP IS BUILT HERE AND HANDED TO THE WINDOW, which builds it on the
// listener's g (0.18.0 FR-3.2): nothing is constructed, nothing is fetched and no
// zone outline is seeded before the listener asks for a map. The source is
// the closed list's one basemap (0.18.0 FR-3.8), fetched by the library as
// watchpost and confined by it to that host (HR-6, HR-10); the embedded tiles
// are always passed, so a national view draws offline (0.18.0 FR-3.1).

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"

	tuimaps "github.com/branden-thompson/go-tuimaps"
	"github.com/branden-thompson/go-tuimaps/assets"

	"github.com/branden-thompson/watchpost/app/internal/runshare"
	"github.com/branden-thompson/watchpost/domains/temperature"
	"github.com/branden-thompson/watchpost/domains/weather/nws/zones"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/httpx"
)

// The closed list's basemap (0.18.0 FR-3.8), registered (W1.13). A custom source is
// a later ruling with its own rules and credit (0.18.0 D-31).
func init() {
	registerMapSource(mapSource{name: "OpenFreeMap", address: "https://tiles.openfreemap.org/planet"})
}

const (
	// mapDiskBytes caps the tile cache on disk (0.18.0 FR-3.5).
	mapDiskBytes = 256 << 20
	// mapMemoryBytes holds the largest view the window draws with room to
	// spare (0.18.0 FR-3.6): go-tuiMaps measured about 800 KB for a 200x60 view.
	mapMemoryBytes = 4 << 20
	// mapMaxAge is the tiles' stated retention (0.18.0 FR-3.9), kept by the library
	// on disk (HR-8, go-tuiMaps L9.2).
	mapMaxAge = 7 * 24 * time.Hour
	// httpCacheBytes is the existing HTTP cache's cap, which the stated total
	// covers too.
	httpCacheBytes = httpx.DiskCacheBytes
	// statedCacheBytes is the one total the listener is told (0.18.0 FR-3.5): the
	// tiles, the web cache and the temperature client's disk (0.18.0 D-219). Radar
	// keeps nothing on disk.
	statedCacheBytes = mapDiskBytes + httpCacheBytes + temperature.CacheBytes
)

// mapHTTPDir is where the temperature client keeps what it fetched (0.18.0 D-219):
// the OS cache directory, beside the tiles.
func mapHTTPDir() string { return runshare.UserCacheSubdir("map-http") }

// newTempClient is the temperature client, keeping its answers at mapHTTPDir.
func newTempClient(userAgent string) (*httpx.Client, error) {
	return temperature.NewClient(userAgent, mapHTTPDir())
}

// mapBuilder builds the window's maps. It holds what outlives one map: the
// memory cache, and whether the zone outlines were seeded.
type mapBuilder struct {
	version   string
	cacheDir  string
	transport http.RoundTripper // nil: the library's own; the tests answer in memory
	seed      func()            // seeds the zone outlines, on the first map only
	once      sync.Once
	sharedErr error
	shared    *tuimaps.Shared
}

func newMapBuilder(version, cacheDir string, transport http.RoundTripper, seed func()) *mapBuilder {
	return &mapBuilder{version: version, cacheDir: cacheDir, transport: transport, seed: seed}
}

// newProductionMapBuilder is the builder the station runs: the OS cache
// directory and the library's own transport.
func newProductionMapBuilder(version string, tiles *tileCounter, seed func()) *mapBuilder {
	return newMapBuilder(version, runshare.UserCacheSubdir("map"), tiles.transport(libraryTransport()), seed)
}

// build makes a map at the window's size: the library moves only a map that
// has a size, so the window's first view can be placed at once. The first
// build seeds the zone outlines (0.18.0 FR-3.2).
func (b *mapBuilder) build(size tuimaps.Size) (*tuimaps.Map, error) {
	b.once.Do(func() {
		b.shared, b.sharedErr = tuimaps.NewShared(mapMemoryBytes)
		if b.seed != nil {
			b.seed()
		}
	})
	if b.sharedErr != nil {
		return nil, b.sharedErr
	}
	m, err := tuimaps.New(tuimaps.WithSize(size.Cols, size.Rows), tuimaps.Embed(assets.Tile, assets.MaxZoom), tuimaps.SharedCaches(b.shared))
	if err != nil {
		return nil, err
	}
	for _, step := range []func() error{
		func() error {
			return m.SetFetchOptions(tuimaps.FetchOptions{UserAgent: "watchpost/" + b.version, Transport: b.transport})
		},
		func() error { return b.disk(m) },
		func() error { return m.SetCacheMaxAge(mapMaxAge) },
		func() error { return m.SetImageBudget(radarImageBudget) }, // W8.3b: the loop's frames, decoded
		func() error { return m.Source(mapSources[0].address) },    // the window sets nearby from its Setting (0.18.0 W1.11)
	} {
		if err := step(); err != nil {
			m.Close()
			return nil, err
		}
	}
	return m, nil
}

// disk names the tile cache on disk for a map: the builder's directory, at
// its cap.
func (b *mapBuilder) disk(m *tuimaps.Map) error { return m.CacheRoot(b.cacheDir, mapDiskBytes) }

// newMap is the window's map constructor, or nil when the station has no
// builder, which the window says. Maps switched off in Settings is the
// window's own check (0.18.0 FR-1.6), before it calls this.
func (fd *Feeds) newMap() func(tuimaps.Size) (*tuimaps.Map, error) {
	if fd == nil || fd.maps == nil {
		return nil
	}
	return fd.maps.build
}

// seedOnFirstMap is the builder's seed: the watched places' zone outlines,
// taken when the listener first opens a map and never before (0.18.0 FR-3.2, D-25).
func (fd *Feeds) seedOnFirstMap(ctx context.Context) func() {
	return func() { fd.seedZoneShapes(ctx, fd.watch()) }
}

// clearMapData empties everything the map keeps on this computer that the
// window's live map cannot reach itself (0.18.0 W3.8 with W9.5 folded): the
// tile cache on disk, through the library's own Purge on a map that names no
// source and seeds nothing, so clearing never fetches; the zone outlines the
// store holds; the HTTP cache's copies of them; CO-OPS's tide predictions;
// and the history's UV readings by city (D-269). The window purges its live
// map's memory itself, its disk cache let go while this runs (0.18.0 PF-4). Every
// error is kept, joined, so the window can count them (IS-M8).
func (fd *Feeds) clearMapData() mapview.MapCleared {
	var out mapview.MapCleared
	if fd.maps != nil {
		m, err := tuimaps.New()
		if err == nil {
			if err = fd.maps.disk(m); err == nil {
				var rep tuimaps.PurgeReport
				rep, err = m.Purge()
				out.Files = rep.Removed
			}
			m.Close()
		}
		out.Err = err
	}
	for _, c := range fd.mapClients { // the map's web caches, memory and disk (0.18.0 D-219, P10-02)
		n, err := c.ForgetPrefix("")
		out.Files += n
		out.Err = errors.Join(out.Err, err)
	}
	if fd.temp != nil { // the land Open-Meteo Marine was found to answer nothing for (0.18.0 D-218)
		n, err := fd.temp.land.forget()
		out.Files += n
		out.Err = errors.Join(out.Err, err)
	}
	if fd.zoneShapes != nil {
		out.Zones = fd.zoneShapes.Forget()
		n, err := fd.zoneShapes.ForgetCached()
		out.Zones += n
		out.Err = errors.Join(out.Err, err)
	}
	fd.forgetTidesAndUVCities(&out)
	return out
}

// forgetTidesAndUVCities empties the rest of what the map keeps (0.18.0 D-269): the
// CO-OPS client's cached tide predictions, and the history's EPA UV readings
// by city with the cities known from them - each counted with the files.
func (fd *Feeds) forgetTidesAndUVCities(out *mapview.MapCleared) {
	keep := func(n int, err error) {
		out.Files += n
		out.Err = errors.Join(out.Err, err)
	}
	if fd.tides != nil {
		keep(fd.tides.ForgetTides())
	}
	if store := fd.HistoryStore(); store != nil {
		keep(store.ForgetDataset(epaUVCities.Name))
	}
	if fd.temp != nil && fd.temp.uvCities != nil {
		fd.temp.uvCities.known.forget()
	}
}

// mapDisk names a map's disk cache, for the window to name the live map's
// again after a clear (0.18.0 PF-4); nil when the station has no builder.
func (fd *Feeds) mapDisk() func(*tuimaps.Map) error {
	if fd == nil || fd.maps == nil {
		return nil
	}
	return fd.maps.disk
}

// mapSourceList is every service the map contacts, its host and the layers
// it serves - the Status window's MAP STATUS rows (0.18.0 D-150) - built from the
// closed list so it names exactly the hosts contacted (0.18.0 FR-9.4 as D-75 and
// 0.18.0 D-151 amend it: what each is sent is one line under them).
func mapSourceList() []tty.MapSource {
	var out []tty.MapSource
	for _, s := range mapSources {
		out = append(out, tty.MapSource{Name: s.name, Host: httpx.HostOf(s.address), Layers: "basemap", Sent: "tiles"})
	}
	out = append(out, tty.MapSource{Name: "National Weather Service", Host: httpx.HostOf(zones.DefaultBase), Layers: "alert areas", Sent: "states, alert zones, marine areas"})
	out = append(out, radarHosts()...)                                                                  // W8: the radar's two sources
	out = append(out, tempHosts()...)                                                                   // W10: the temperature's two
	out = append(out, fireHosts()...)                                                                   // 0.18.0 D-121: the fire's two
	out = append(out, marineHosts()...)                                                                 // 0.18.0 D-127, D-128: the sea's stations
	out = append(out, airHosts()...)                                                                    // 0.18.0 D-138: AirNow
	out = append(out, propagationHosts()...)                                                            // 0.19.0 FR-4.3: GIRO and NOAA SWPC
	out = append(out, tty.MapSource{Name: "USGS", Host: httpx.HostOf(quakeFeedBase), Layers: "quakes"}) // 0.18.0 D-122
	for i := range out {                                                                                // bounded by the list above (P10-02)
		out[i].Badge = mapBadges[out[i].Name] // the Status window names each by its badge (0.19.0 D-170)
	}
	return out
}

// radarImageBudget is the memory the library may hold the radar's pictures
// in (W8.3b, go-tuiMaps 0.18.0 D-68): 24 MiB (D-88, UAT-2 U2-5) holds the worst case,
// four boxes of 24 frames, where 6 MiB refuses a single close box's two-hour
// loop. Tuning it down is 0.18.0 F-183.
const radarImageBudget = 24 << 20

// mapRetention is how long the map's data is kept, and the one stated total
// (0.18.0 FR-3.5, FR-3.9).
func mapRetention() string {
	return "Map tiles are kept " + strconv.Itoa(int(mapMaxAge.Hours()/24)) + " days; with the web cache, " +
		strconv.Itoa(statedCacheBytes>>20) + " MB in all."
}

// mapBadges are the map's sources' badges, by the name each is listed under
// (0.19.0 D-170): About's chip for the source.
var mapBadges = map[string]string{
	"OpenFreeMap": "OFM", "National Weather Service": "NWS", "USGS": "USGS",
	"NOAA / NCEP (MRMS)": "MRMS", "Iowa Environmental Mesonet": "IEM",
	"NWS NDFD": "NDFD", "Open-Meteo": "O-METEO", "Open-Meteo Marine": "O-METEO",
	"NIFC WFIGS": "NIFC", "NOAA HMS": "HMS", "NOAA NDBC": "NDBC", "NOAA CO-OPS": "CO-OPS",
	"EPA AirNow": "AIRNOW", "EPA Envirofacts": "EPA",
	"NOAA Space Weather Prediction Center": "SWPC", "GIRO": "GIRO",
}
