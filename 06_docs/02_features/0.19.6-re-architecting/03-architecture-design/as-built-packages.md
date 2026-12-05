---
title: "0.19.6 re-architecting — AS BUILT: the packages of modes/tty and app"
date: 2026-11-22
phase: BUILD
sev: SEV-0
authority: HUM LEAD
status: "LIVE — B0–B9: B9, the closing sweep and the REVIEW inputs, moves no package, so the layout is the one B8 closed on. Each batch's build log entry says what it moved."
---

# As built: the packages of modes/tty and app

**This page is kept in step with the code, batch by batch:** `TestTheAsBuiltMapIsKeptInStep` holds the batch it names to the build log's newest, not each symbol it names to the code, so a reader checks a named symbol against its file (red team DQ-7). The build log
(`04-development/build-log.md`) says what each batch moved, and the atlas draws from the diagram
below (`go run ./tools/atlas`). The layout the release ends at is the plan's (`architecture.md`),
which this page replaces batch by batch (package map §9).

## The packages, and what imports what

Each solid arrow is an import by non-test code; each dotted one, an import by tests alone. An
internal package sits under the tree that owns it, so only that tree's packages can import it.
`ttytest` and `apptest` are test support, which `make lint-imports` keeps to test files.

```mermaid
flowchart TB
  CMD["cmd/watchpost — the binary"] --> APP
  APP["app — the composition root: the pipelines, the station, the diagnostics"] --> TTY
  TTY["modes/tty — the Router and the Observer (Dashboard),<br/>with the console's card window and request window,<br/>and its side of the map's seam (observer_map.go)"] --> CONSOLE
  TTY --> FRAME
  TTY --> CONTROLS
  TTY --> MAPVIEW
  APP -- "the console's messages" --> CONSOLE
  APP --> RUN
  APP --> DECK
  APP --> MAPDATA
  DECK["app/internal/deck — the shared deck, whole: New(Config) and its ten steps,<br/>the ticker, the radio player, the arbiter and MasterControl, the bed,<br/>the Director's schedule, its executors and the pump (0.19.6 B6)"] --> RUN
  DECK --> TTY
  DECK -- "the console's messages" --> CONSOLE
  MAPDATA["app/internal/mapdata — the map data, whole: New(Config) and its eleven methods,<br/>the map's builders, layers and feeds, the history recorder,<br/>the frame recorder and the timing log (0.19.6 B7)"] --> RUN
  MAPDATA --> TTY
  MAPDATA --> MAPVIEW
  MAPVIEW["modes/tty/mapview — the map window: its model (Model), the Env it is lent<br/>and the Want it answers, its modes, layers, Settings rows and Overlays menu,<br/>its hooks (0.19.6 D-25; B4, B8)"] --> FRAME
  MAPVIEW --> CONTROLS
  RUN["app/internal/runshare — what one run shares: the user agent, the cache directories,<br/>the preference save, EveryTick, the locked copy, the request counts (0.19.6 B5)"]
  CONSOLE["modes/tty/console — the Broadcaster console: New(Opening),<br/>the messages Scoped names, the Mirror, the getters (0.19.6 B3)"] --> FRAME
  FRAME["modes/tty/internal/frame — what both surfaces and the map draw the same way:<br/>the masthead, the location row, the cursor, the shimmer's tick,<br/>the memo counters, the text helpers (0.19.6 B2); the window's chrome,<br/>a source's chip, the selection, the surface on screen (B8)"]
  CONTROLS["modes/tty/internal/controls — the 0.18.0 D-147 controls Settings and the map's<br/>Overlays menu draw: the marks, the ←→ chips and their blink,<br/>the picker's wrap, a notice's tone (0.19.6 D-25, B8)"] --> FRAME
  TTYT["modes/tty/internal/ttytest — test support: Main, the memo guards' engine<br/>(PerturbEach, Field), the helpers and the fixtures the tree's tests share,<br/>the command runner (0.19.6 B0, B2, B3, B8)"]
  APPT["app/internal/apptest — test support: Main and the run's own directories,<br/>the pure helpers and the race pair the tree's tests share (0.19.6 B0, B5)"]
  TTYT -. "imported by modes/tty's tests" .-> TTY
  TTYT -. "and by frame's" .-> FRAME
  TTYT -. "and by the console's" .-> CONSOLE
  TTYT -. "and by the map's" .-> MAPVIEW
  APP -. "app's tests import the map" .-> MAPVIEW
  DECK -. "and the deck's" .-> MAPVIEW
  APPT -. "imported by app's tests" .-> APP
  APPT -. "and by the deck's" .-> DECK
  APPT -. "and by the map data's" .-> MAPDATA
  APPT --> RUN
```

## What reads what

- **The console reads no Router or Observer state.** The Router opens it with `New(Opening)` and
  reaches it through the messages `Scoped` names, `SetMirror`, `SetListenerMuted`, `WithSnapshot`,
  `WithRecent` and its getters; `modes/tty` imports it, so the compiler refuses the other direction.
  The Observer's window for a console card stays in the root, `card_window.go`, drawing what the
  console hands it.
- **The map reads the Observer only through its Env.** `Dashboard.mapEnv` builds a `mapview.Env`
  for each call, plain values and the clock, and the model answers with a `Want` that
  `Dashboard.applyMapWant` applies; the root's adapters (`observer_map.go`) are the one place the two
  meet. The model holds the map's hooks once, as `Config.Map` handed them in. The root reaches the
  map only through its exported entry points (`map_api.go`, `map_model.go`, `map_memo.go`), its
  Settings rows the map's own (`Row`, the row table's `mapRow` column, 0.19.6 D-25); `modes/tty`
  imports `mapview`, so the compiler refuses the other direction. The map's tests run it on a test
  host of their own (`map_host_test.go`, 0.19.6 D-109), and the root's tests drive a `Dashboard`
  through the map's entry points; `app`'s map data and its tests name the map's types through
  `mapview`.
- **The controls read nothing of either surface.** `controls` draws from its parameters and
  `platform/render`, and reads a model's clock through the kit; the root and the map import it.
- **The kit reads no surface's model.** `frame` takes what it draws as parameters, from the
  published snapshot (`platform/snapshot`) and the drawing layer (`platform/render`); both surfaces
  import it, so the compiler refuses the other direction. Its declared inputs are in its `doc.go`.
- **The deck reads the root only through its Config.** `deck.New` takes the root's lock by pointer
  and seven funcs: the station, its pool and the listener's watchlist; the fire, seismic and marine
  reports for a place; and `PersistUI`, Settings' save of the display preferences (red team DQ-6).
  The root reaches the deck
  through `New`, its ten methods, `CastBlock` and `VoiceDir`, the tier `TestTheDecksExportedSurfaceIsHeld`
  holds. It imports nothing under `app` but `runshare`, and never the map data (`make lint-imports`).
  The root's two calls whose effect only a running app shows, `StationMoved` and `Attach`, are held
  by `TestTheRootTellsTheDeckWhenTheStationMovesAndAttaches` (0.19.6 D-95, D-96).
- **The map data reads the root only through its Config.** `mapdata.New` takes the root's lock by
  pointer and two funcs for the station and the listener's watchlist, with the root's client, its
  weather, tides, fire and marine providers and the fire rules; the root reaches it through `New` and
  its eleven methods, the list `06_docs/graph/exported-mapdata.txt` holds. It imports nothing under
  `app` but `runshare`, and never the deck (`make lint-imports`). The root's sections under the shared
  lock are followed into it, as into the deck, by `TestNoSectionUnderTheSharedLockTakesItOrLeavesItsPackage`
  (0.19.6 A-78).
- **The run's helpers hold no state and import nothing under `app`.** `runshare` serves the root, the
  deck and the map data; `apptest` reads its user agent from it.
- **Each package's files are mapped in its `doc.go`**, and `TestEveryFileIsInItsPackagesMap` holds
  every non-test file to a row.
- **Every package with tests under a tree calls that tree's `Main`** from its `TestMain`
  (`TestEveryPackageUnderTheTwoTreesCarriesItsParentsTestMain`), so a package a batch creates
  stands on the same ground as the one it came from.
