// Package app is the composition root: the one place that wires domains,
// platform and the live surfaces together. cmd/watchpost stays thin: it
// parses the command line and calls in here. cmd/watchpost imports no domain
// and not the live surface (modes/tty); beside app, it imports only the
// one-shot report's renderer (modes/report), the schema generator
// (pkg/schema) and four platform helpers (snapshot, httpx, invariant, term).
// app itself imports the domains and modes/tty: it is where they meet.
//
// What app builds and runs: the PRIORITY and RECENT pipelines that publish
// the snapshot; the station's place, reach and pool; the shared deck
// (app/internal/deck), which holds the ticker, the producer of breaking
// alerts, the radio player both surfaces read through, the arbiter, the one
// owner of the correspondent's voice, MasterControl, which gates the player
// from the air, and the Director's schedule, its executors and the pump; and
// the map data (app/internal/mapdata), which holds the map's builders, layers
// and feeds and the history recorder. The program's shape is
// docs/architecture.md, and the air-and-deck picture as built is
// 06_docs/02_features/0.16.0-broadcaster-ui/03-architecture-design/as-built-air-and-deck.md.
//
// The files, by what they own. TestEveryFileIsInItsPackagesMap holds every
// non-test file in this package to a row.
//
//	`app.go`, `dashboard.go`, `refs.go`,         the one-shot report, RunDashboard's wiring, location
//	`resolve.go`, `setup.go`, `themes.go`,       refs and the resolver, Setup's save, themes,
//	`hangup.go`, `release.go`, `saychildren.go`  shutdown, the release check and say's children
//	`pipelines.go`                               the pipelines and the publisher
//	`fire.go`, `marine.go`, `seismic.go`,        the providers' wiring by family, and where each
//	`endpoints.go`, `credits.go`                 provider talks and how it is credited
//	`pool.go`                                    the station's place, reach and pool
//	`debug.go`, `dump*`, `stats.go`              diagnostics: the debug server, the dump, the counters
package app
