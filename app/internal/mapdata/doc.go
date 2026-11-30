// Package mapdata is the map data, whole: the Observer map's builders, its
// layers and the feeds that fill them, the history recorder that keeps what the
// feeds fetched, the station's and the events' records, the frame recorder and
// the timing log (0.19.6 A-20, design AP-2, AP-4).
//
// The composition root builds it with New and takes it through RunDashboard's
// steps in their order: Note for each warning, WireUVCities, RecordFragment on
// every publish, StartHistory, FillConfig, Attach, and at the end
// SettlePropagation. FillStats, PropagationWireBytes, TimingRecords and
// HistoryStore serve the Status window and the diagnostics. It reads the
// station and the listener's watchlist through the funcs Config hands it, and
// its lock is the root's, by pointer (0.19.6 D-16). It imports no package under
// app but the run kit.
//
// The files, by what they own. TestEveryFileIsInItsPackagesMap holds every
// non-test file in this package to a row.
//
//	`feeds.go`                                   the entry point (Feeds, New) and the map's Settings
//	`maps.go`, `maptiles.go`, `mapgeometry.go`,  the map's builder, its tiles, the zones' shapes,
//	`maplayers.go`, `mapnames.go`, `mapinview.go` the layers' registry, the namers and what is in view
//	`mapfeed.go`, `mapproblems.go`               the feed that fills a frame, and its problems
//	`mapradar.go`, `maptemp.go`, `maprain.go`,   the layers' fetchers: radar, temperature, rain,
//	`mapwaves.go`, `mapairuv.go`, `mapfire.go`,  waves, air and UV, fire, marine, quakes and
//	`mapmarine.go`, `mapquakes.go`, `mapprop.go` propagation
//	`history.go`, `stationrecord.go`,            what history records: the station's feeds, the
//	`eventrecord.go`, `uvknown.go`               events and the UV cities known
//	`lazymemo.go`, `framelog.go`, `timing.go`    the memo, the frame recorder and the timing log
package mapdata
