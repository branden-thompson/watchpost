# Changelog

All notable changes to Watchpost CLI. The format follows Keep a Changelog; versions follow SemVer.

## [Unreleased]

### Security
- **The module floor is Go 1.26.11,** the first on the Go 1.26 line with GO-2026-6859 fixed, the race on
  request headers in `net/http`'s `MaxBytesReader` that 0.19.5's build already carried the fix for. A
  build from source at the old floor, 1.26.10, carried it: `govulncheck` finds it reachable through the
  radio's streams. Every gate now also runs `govulncheck` under the floor's toolchain
  (`make vuln-floor`), so a floor below a standard-library fix fails the build.
- **On Windows, the seen store and the radio diagnostic are the user's alone.** Windows has no file
  mode bits, so the 0600 these files were written with gave others read access there; each is now
  given an access list that grants the user full control and no one else anything, as Unix's 0600
  does.

### Fixed
- **The Status window no longer shows a map host OK while it is failing.** A host whose last failure
  and last answer carried the same clock time read OK; it now reads FAIL. Windows' coarse clock gave
  the two one time whenever a host answered and failed in one burst, as map tiles do.

## [0.19.5] — 2026-11-11

### Security
- **Built with Go 1.27.4,** which fixes a crash from a race on request headers in `net/http`'s
  `MaxBytesReader` (GO-2026-6859). `govulncheck` finds it reachable through the radio's streams. No
  other change: the module's floor stays Go 1.26.10.

### Fixed
- **Backspace erases a whole letter in the Line-Up Request window,** as in every other text field:
  erasing after a letter such as "ñ" left half of it behind.
- **Space and tab work in the Line-Up Request window.** Space ticks or unticks the focused report and
  switches between PRIORITIZE and a numbered slot, and still types a space into the location; tab moves
  to the next field from any report row instead of staying on the reports.
- **The Broadcaster console wears the units and clock Settings,** as Observer does: the location pool's
  temperatures and distances follow °F/°C, and the masthead's "Updated:" time and every card's
  "DATA PULLED" time follow the 12-hour, 24-hour or military clock. A change made with the console up
  shows at once.
- **Observer fits the terminal down to 80×24.** With a full watchlist on a short terminal, the bottom
  rows (the footer's keys among them) fell off the screen. The priority table now shows as many
  favourites as fit, at least three, and scrolls with the focus beside the same scroll marks RECENT
  uses. An empty watchlist's message is counted in the height too.

### Changed
- **Every spoken temperature names Celsius under metric.** The marine report's water temperature said a
  bare "degrees" where current conditions said "degrees Celsius"; both say "degrees Celsius" now, and a
  bare "degrees" under imperial.
- **A correspondent introduces itself by its first name:** a macOS voice listed as "Eddy (English (US))"
  says "This is Eddy" and shows "Eddy" on the marquee.
- **Re-running Setup keeps a place unless it is the same place by the app's one rule** — the same ZIP,
  or for a place without one the same coordinates to four decimals — as the watchlist and RECENT decide.
- **The Broadcaster console's card boxes draw their top border as the masthead does:** two rule marks
  before the card's name and after its grade badge, and on a narrow card the name and then the badge
  stay in the border for as long as they fit, where they used to give way early.
- **An unknown `[radio] mode` stops Watchpost at start** and names the key and its two words, as `cast`
  and the tones' `mode` already did, instead of being read as Synth.
- **In Settings, `p` previews a voice only on a voice row.** It used to play the default voice on Theme,
  the two HISTORY pickers and the two RELAY REPLAY rows, where nothing on screen offered it.
- **Settings → Watchpost UI → Reduce motion names its arrows:** its chips read "←→ Motion", as every
  other picker's say what its arrows change.
- **The two RELAY REPLAY rows' chips name their own change,** "←→ Rotation" and "←→ Language", where
  they offered "←→ Voice  p Preview", a voice and a preview neither row has.

### Performance
- **Each beat of the interface allocates about half the memory it did, or less:** an idle Observer
  frame from about 173 KB to 76 KB, the radio playing from 170 KB to 68 KB, and the console from 310 KB
  to 122 KB. The ticker's marquee and the console's frame are no longer copied whole each frame, the
  app's model is no longer copied into an interface at each step a message takes, measuring styled text
  no longer copies it, the radio player is drawn only in the layout shown, and the ticker's tape, both
  mastheads, the console's running order and its railed tables are worked out again only when what they
  show changes. A ticker step allocates 3 times instead of
  68. What is drawn is byte for byte the same.
- **A weather update that changed nothing shown no longer redraws the tables:** the frame after it costs
  about 82 KB, from about 424 KB.
- **A weather publish copies a tenth of what it did:** the snapshot shares each forecast's hours instead
  of copying them twice, about 76 KB a publish of 25 locations, from about 1 MB.
- **The ticker's seen store is written only when it has changed,** instead of every two minutes.

## [0.19.3] — 2026-11-03

### Fixed
- **A screen reader can follow focus everywhere,** the Propagation mode among it: the terminal cursor
  stands on the focused row, a field's caret, or a window's first words, on both surfaces, as a steady
  mark that does not blink. While the terminal has focus, the cell it stands on is lightly tinted with the
  colour of what is drawn there, which keeps its colour; while it does not, the cursor is a block in that
  colour.
  Help and the mode's words no longer say it cannot.

### Added
- **Help says the map is drawn in braille,** and what to do if the font has none: choose one that has
  braille, or run with `--ascii`. Help also keys the digit along an alert's outline, and a badge under
  the map keys each digit drawn.

- **Reduce motion,** one switch in Settings (*Watchpost UI*) that stills everything moving on its own:
  the map's loops and the forecast do not play, the ticker shows one item at a time, the visualiser's
  bars are not drawn, the loading dots and the radio line hold still, and a pressed chip stays marked
  until the next key.
- **The map's playback speed** is a Setting: 1000 to 200 ms a frame for the radar's loop and the
  forecast's steps, 500 by default; the two fastest say they pass the flash limit.

### Changed
- **Settings is one column on every tab,** so a screen reader or line reader hears one setting a line;
  the map's settings are two tabs, Maps and Map Layers.
- **The radar's loop plays at 500 ms a frame by default,** where it played at one second; the Playback
  speed row sets it.
- **The Description says what each layer drawn shows at the place,** after the alerts: the
  temperature there, the radar's echo and the nearest heavier one, which way the heavier rain moves,
  the nearest quake or fire. Without the picture, the loop's line, the status and the region beyond an
  edge are said as text too.
- **The map's words are the Description,** wherever they are named: its box, its chip (which says
  On or Off), Help and Settings. A description too long for its box ends by naming where the whole text
  is; the region row says which region is shown.
- **Under the Monochrome theme the map draws without colour** when its colour depth is Automatic.

## [0.19.2] — 2026-11-01

### Changed
- **The Propagation mode's whole-world map pans faster,** about 40 % less work a frame: go-tuiMaps
  v0.3.2 draws a frame at 400 × 110 in 13 ms on a 4-core x86 machine, where v0.3.1 took 21, so a pan
  keeps up with a 60 Hz terminal there. What is drawn is unchanged.
- **The screen reader's focus in the Propagation mode is now promised for 0.19.3,** not 0.19.2: this
  release carries the faster map alone. Help and the mode's words say 0.19.3.

## [0.19.1] — 2026-11-01

### Fixed
- **Status no longer says a source failed when watchpost gave up the request itself.** The basemap's
  row, `tiles.openfreemap.org`, could read FAIL after a quick zoom or pan while the map drew whole: the
  map cancels the tiles a view no longer needs, and each cancel was counted as the host failing. A
  request watchpost gives up - a view moved on, a newer ask, a window closed - now counts as a try and
  nothing more, on every row; one that runs out of time is still a failure. In watchpost since 0.18.0.
- **The map asks for the basemap's TileJSON once when it opens,** not four times. go-tuiMaps v0.3.1
  reads a source's TileJSON in one of the map's work loops while the others wait for its answer.

### Changed
- **The screen reader's focus in the Propagation mode is now promised for 0.19.2,** not 0.19.1: this
  patch carries the Status fix alone. Help and the mode's words say 0.19.2.

## [0.19.0] — 2026-10-31

### Added
- **The Propagation mode** (`P` on the map): HF radio conditions over the whole world - the highest
  usable frequency over 3,000 km (MUF(3000)) or the F2 layer's critical frequency (foF2), from NOAA's
  GloTEC and GIRO's ionosondes over a climatology, computed by go-ionomaps v0.1.0. Beside the map, the
  bands usable near the place and on the path to each continent and to a place found (`/`); your
  frequency's reach (`F`), its skip zone and the limit that stops it; the hours ahead (`shift+→`), each
  labelled typical; the bands chart (`B`), which says how often its answers agreed with what WSPR heard;
  and words for every answer. Answers are for a 100 W voice
  circuit with simple antennas.
- **The Broadcaster's own map** (`g` on the console): centred on the transmitter, the service radius
  drawn in every mode, with its own Propagation mode answering for the map's centre from the station.
- **Day and night on the map**, as a map detail: the night side shaded and the terminator dotted.
- **Settings:** the near-vertical radius, the receiver's noise, how often the Propagation mode refreshes
  (hourly by default),
  what it draws with no station readings, whether GIRO's stations are asked at all, and the map's colour
  depth (automatic by default).

### Changed
- The map's library is go-tuiMaps v0.3.0: fields over water, the MUF and foF2 presets, the terminator,
  and a default colour depth that follows the terminal.
- Nothing is fetched for the Propagation mode until it is opened. GIRO is asked in one burst an hour at
  most and its throttle is kept across restarts (`propagation-throttle.json`: times, NOAA's solar flux mean,
  the stations' codes and the rotation's place, never a GIRO reading); GIRO records the
  address it is asked from, and its data is for non-commercial use.
- **With the map open, `B`, `L`, `U`, `F` and `/` are the map's keys** (the bands chart, the layer,
  refresh now, a frequency, find): `B` no longer swaps to the Broadcaster console from the map, and
  outside the Propagation mode it does nothing there. `ctrl+b` still swaps.
- **The module floor is Go 1.26.10**, the first on the Go 1.26 line with GO-2026-6809 fixed; 0.18.2 already
  builds with Go 1.27.3.

### Known
- **GIRO's ionosondes are asked in turn each hour, and a station that gives no data is passed by.** One
  that misses three asks in a row is asked every 6 hours until it returns, and is no longer counted
  among the stations that gave no data. When fewer than half the
  stations have reported in the last 3 hours, or the newest reading is older than that, the status says
  first that the map is a best approximation, to be relied on warily:
  - GIRO going quiet is said that way once its newest reading is 3 hours old; when it answers again,
    most stations are read that hour, the rest within 6 hours.
  - A station that answers slower than 15 seconds is never read.
  - With 39 or more stations not flagged - the normal state - a flagged station comes back one an hour.
  - A reply carrying only an old reading counts as data; the notice says its age.
- **The Propagation mode in a Broadcaster's use costs more than its target.** Over 48 hours on one
  machine, with the mode in use against the map never opened, it added 1.3 % of one core and 62.5 MB of
  memory (medians), against at most 1 % and 25 MB; its downloads, 13 MB an hour, are within the 19
  allowed. Measured on an earlier build of this release at the every-10-minutes refresh, then the
  default (Hourly measured 2.66 MB an hour against 3.3), with other work on the machine at times.
- **A screen reader cannot yet follow focus in the Propagation mode.** Help and the mode's words say so;
  0.19.3 fixes it.
- **The answers agree with what was heard on the air only a little better than a typical day alone.**
  Graded against WSPR reports over six days, half open and half not: from a station to its own area 54%
  against the typical day's 52% (57% against 55% on 160 m to 30 m; from 20 m up a station's own area is
  never reached, and scores 50% either way); from a place to the continents 68% against 64%. Both fall
  short of the aim of 5 points over a typical day; no accuracy floor rides on them. The bands chart says
  the figures. Scored on six quiet days (solar flux 105 to 109, no geomagnetic storm), before the
  north-west Pacific's change below.
- **Over the north-west tropical Pacific the map starts from a typical day, corrected by GIRO's
  stations:** NOAA's GloTEC was measured worse there. Elsewhere far from any station, an answer is about
  as good as typical, or worse, and says so.
- **The map open costs about 3.5% of one core and 40 to 50 MB of memory over the map never opened**, in
  any mode (one 48-hour run, one machine); the Propagation mode adds nothing measurable to the map open
  in Forecast mode.
- **Panning the globe at 800 by 220 takes 25 to 27 ms a frame**, against 16 ms at 400 by 110 (where it
  takes 7 ms): on a very large terminal the map lags a frame or two while it pans.

### Fixed
- **A first run keeps the default location chosen in Setup when it is closed with esc.** The choice was
  dropped and nothing saved, and every later change - a place looked up, a setting - then failed with an
  internal error. Any change made before a location is saved is now kept too.
- **A service that stops answering no longer holds the location list.** When NASA FIRMS's API accepted
  requests and never answered, each request held a place among the requests in flight for 30 seconds,
  and the RECENT/SEARCHED rows waited behind them, loading, for over a minute. A service that does not
  answer in time is now passed over for 20 seconds, as one that refuses the connection already was, and
  no one service holds more than half of the requests in flight. The same wait is in 0.18.2.
- **The weather history holds less in memory.** It held every hour's recorded document, a growth of a
  few megabytes a day for an instance's first days of running; it now holds each hour's issue time, and
  the days a map's replay reads within 8 MB. The same growth is in 0.18.1 and 0.18.2. Run beside 0.18.2 for 3
  days, idle, the fixed build's held flat - at most 0.7 MB a day, against 0.18.2's 8 to 9.

## [0.18.2] — 2026-10-22

### Security
- **Built with Go 1.27.3,** whose certificate checks distrust compromised intermediate certificates
  (GO-2026-6809, `crypto/x509`). Watchpost reaches those checks through the radio's TLS streams. No
  other change: the module's floor stays Go 1.26.9.

## [0.18.1] — 2026-10-10

### Fixed
- **The heaviest rain totals are drawn.** In Forecast mode a day's rain and snow total of 2 inches
  (50.8 mm) or more drew nothing: those areas showed the basemap alone, while the legend still listed
  both of the heaviest classes. go-tuiMaps v0.2.1 draws every class in its own colour (issue #28).
- **Built with Go 1.27.2,** which fixes an HTTP/2 crash in the standard library (GO-2026-6617) that the
  map's fetcher could reach. The module's floor is Go 1.26.9; the Go 1.25 line has no fix.

### Changed
- `THIRD_PARTY_LICENSES.md` carries each module's NOTICE as well as its licence, as Apache-2.0 asks:
  yaml/v3's NOTICE was missing.

## [0.18.0] — 2026-10-05

### Added
- **A map.** `g` opens the map of the focused location's region, drawn by go-tuiMaps v0.2.0. It never
  shows more than that one region: the contiguous US, Alaska, Hawaii, the US Caribbean, American
  Samoa, or Guam and the Northern Marianas. It pans, zooms, steps between your locations (`[` `]`) and
  jumps between regions (`1`–`6`). The README's *Map* section lists every key.
- **Two modes.** Radar mode plays the last two hours of radar as a loop (MRMS, or IEM for the lower
  48), with the hours ahead from the HRRR model. Forecast mode (`R`) steps through now and the days
  ahead.
- **Layers.** The alert areas, by the severe window's categories; temperature and feels-like; wind
  and gusts; rain and snow; UV; air quality; wave height; fire perimeters and hotspots; earthquakes;
  buoys; and tide stations. They are switched in the Overlays menu (`O`) or in Settings. A badge names
  each layer drawn and its source.
- **The map in words.** The Area Alerts box (`A`) says which alerts cover the place, which come near
  it, and every other alert in view. Settings can put the description in place of the picture, where
  the Overlays menu is then drawn as text too. Until the alerts for the view are in, the map says
  "Alerts for the map are loading."; if they cannot be asked, it says so - never that none is there.
  The alerts come first: the other layers follow, each with its own time limit.
- **A font without braille is remedied by `--ascii`.** The picture is drawn in braille. Under
  `--ascii` the window gives the description in its place.
- **A cost warning.** The map and Settings warn when the layers switched on would fetch more than
  3 MB or 25 requests in one refresh. Settings also warns when a metered source (Open-Meteo) is chosen.
- **A history recorder.** While watchpost runs, in any mode, it records the station's region every
  hour: NDFD's forecast, AirNow's national file and the USGS feed. It also records the region the map
  last showed, the cities the map read UV for, and - for the places you watch - the NWS's observations
  and alerts, buoys, tides, and the fire and earthquake feeds. The map draws past hours from the record
  when a source does not answer. Settings' *Data* tab sets how long it is kept (hourly detail, and
  trends), shows its size, and clears it. When several copies run, each hour is fetched once.
- **MAP STATUS in the Status window.** It lists every host the map can contact, whether each is
  answering, and which hosts opening the map tells what is in view.
- **Clear map data** (Settings, Maps) empties what the map keeps: tiles, radar, temperature, zone
  outlines, the tide predictions for the stations in view and the cities read for UV. A clear that
  leaves something behind gives a count and points to the diagnostics.
- **About credits, one each.** The About window names each source once, grouped by provider, with the
  credit its terms ask for. It opens by saying Watchpost is no substitute for official warnings.

### Changed
- **Settings is in tabs:** Data, Watchpost UI, Watchpost Radio, Broadcaster and Maps, on both
  surfaces. Each tab's notices sit at its foot.
- **The watched places' zone outlines are taken when the map first opens**, not at start-up. Nothing
  is fetched for the map before `g`.
- **Go 1.25.13 is the floor** (`go.mod`), with go-tuiMaps v0.2.0: at 1.25.0, 28 standard-library
  vulnerabilities are reachable (go-tuiMaps D-133).
- **Every data client fetches over https and refuses private addresses** (a proxy you configure
  excepted); the radio relay's directory, plain http by its publisher, has a client of its own.
  CO-OPS requests name watchpost in NOAA's own `application` parameter.
- **The opt-in debug server** (`WATCHPOST_DEBUG_PPROF=1`) answers only loopback requests from no web
  page, and never says a file path.

### Moved to 0.19.0
Each by a ruling recorded in `06_docs/02_features/observer-maps/02-analysis/rulings.md`:

| Requirement | What it asks | Ruling |
|---|---|---|
| FR-1.8 | The window says, outside `--ascii`, that the picture is braille and names the remedy | D-244 |
| FR-5.8 | A motion Setting: off, slow, normal | D-245 |
| FR-5.9 | Loop rates of 1 and 2 frames a second, with a 2-second hold | D-245 |
| FR-9.6 | A loop speed Setting, 200 to 1000 ms | D-245 |
| FR-9.5 | The radar's time step as a Setting | D-246 |
| FR-7.1 | The Monochrome theme drawing the map without colour | D-247 |
| FR-7.2 | A guard refusing colour literals in the map's packages | D-247 |
| FR-7.5 | A test matrix of palette, theme ground and colour depth | D-247 |
| Reduce motion | The library's `ReduceMotion` behind a Setting | D-255 |

0.18.0 plays the loop at a fixed one-second step, five minutes a frame. The loop plays only when you
press `space` and stops on the same key.

### Known
- **An alert none of whose zone outlines could be drawn** is missing from the map's description,
  which can then say no alert covers a place that one does. The station's alert list still names the
  alert (D-250).

## [0.17.0] — 2026-09-21

### Added
- **Weather data now carries where things are.** An alert's own polygon is kept instead of being
  discarded as it arrives, an earthquake keeps its epicentre rather than only a distance and a
  compass word, and the forecast zones an alert names can be resolved to their real outlines.
  **Four alerts in five carry no polygon of their own** — watches and most flood warnings name
  zones instead — so the zone outlines are what make a map of a hazard possible at all.
- Zone outlines are fetched once and kept with their names, and the zones of the places you watch
  are taken at start-up so an alert can be drawn the moment it arrives rather than after a wait.

### Changed
- **The report schema is now `1.1.0-rc`.** Every object refuses unknown fields, so a consumer
  pinned to `1.0.0-rc` will **fail validation**, not merely notice: three fields it does not know
  now arrive. The `1.0.0-rc` schema stays published beside the new one, because its address is one
  somebody may already be validating against.
- **An alert's `area` is a list of areas, not a flat list of outlines.** It gained a level: areas,
  each holding its own outline and any holes in it. A county with a lake is one area of two rings;
  a coast is one area per island. This finalises a release candidate rather than breaking a
  published contract: `1.1.0-rc` has not shipped, and a candidate is allowed to change shape.

### Fixed
- **Alerts that name counties had no area at all.** A zone id says which kind it is, and counties
  live somewhere different from forecast zones; everything was looked up in the one place, so every
  county-based alert came back with nothing. On the day this was fixed that was 47 of 332 live
  alerts — and 45 of those were **Flood Warnings**, which is the warning a map is most wanted for.
- **A zone made of separate islands would have drawn as almost nothing.** Rings were read into one
  flat list, which loses which rings belong to which island — and the thing that draws takes the
  first ring as an outline and every ring after it as a *hole*. Measured on a real Alaskan marine
  zone of thirty-two islands: twenty-eight would not have been drawn at all, three would have been
  punched as holes into the first, and that first one is a 26-position islet covering about one per
  cent of the zone. The same flattening joined unrelated places into one outline when a hazard
  arrived as a MultiPoint.
- A geometry whose areas contain no rings at all is refused, closing at the new level the same hole
  that empty *rings* opened at the level below it.
- **An alert whose area is only partly known now says so.** Some of the ground a warning covers can
  fail to arrive; that used to be indistinguishable from a warning that covers less ground, which is
  the difference between "the edge of this warning is your street" and "we could not fetch your
  county".
- A zone's name is bounded like every other piece of text from outside it, and the number of zone
  outlines one update may ask for is bounded too — without it, a large enough alerts response could
  have spent hours fetching nothing else, including the weather.
- A failure fetching one zone outline can no longer stop the program. The guard for that was written
  in the wrong place and had never once worked.
- **The mutation harness could misread a crash as a survival.** Its own probe signalled completion
  from a `defer`, which runs while a panic unwinds — so the waiting goroutine woke and the test
  binary could exit cleanly before the crash landed, reporting a caught mutation as an escaped one.
  It failed about one Linux run in two while passing on macOS. The error was in the safe direction —
  it understated coverage and never the reverse — but a measuring instrument that answers
  differently on the same input twice is not one to keep.
- `make schema` wrote to a file whose name had the version typed into it, while the test that
  checks it derives that name from the version. The first bump would have written new content into
  the old name and then looked for a file that did not exist.

### Note
- **Nothing draws yet.** This release makes the data ready; the map itself is 0.18.0.

## [0.16.0] — 2026-09-18

### Added
- **The Broadcaster console** — the same radio, run as a *station* rather than listened to as a
  place. `ctrl+b` (or `B`) opens it; `ctrl+o` (or `O`) returns to the Observer. You set a
  **transmitter** and a **service radius**, and the console keeps a **line-up**: a main track of
  location reports for the places inside the radius, in rotation, and a priority track for alerts,
  which always drains first. The station is STOPPED until you start it, then **STANDBY** or **ON
  AIR**, written in words as well as colour; ON AIR means audio is leaving this program, and the
  banner says so — Watchpost does not observe a real transmitter. Every card shows where its words
  came from and when its data last arrived; you can promote, demote and drop cards, request a place
  by name, look up any place in the pool, and cut the main track over to a live relay on the
  **bed**. Nothing is ever shown as taken unless the schedule took it (#10).
- **The station's own settings** — the transmitter (following your default location until you set
  one), the service radius (2–100 miles), and a relay-search radius for the bed that is wider on
  purpose, because relays are sparse.
- **A fault band on the console.** Three cards in a row the station could not perform, or a bed it
  could not tune, are shown ON AIR in the station's own band, with the reason; a read that finishes,
  or STANDBY, clears it. A place that could not be read sits out a cool-off before it is offered
  again, through every door back into the schedule.
- **The pool footer says how many places are in reach** at the service radius, so a three-mile
  station reads as the small station it is rather than a fifty-mile station that is slow.

### Fixed
- **The Request window keeps non-ASCII letters** — typing "Peña" no longer yields "Pea".
- **The station toggle is ignored while a window is open**, so `shift+enter` cannot put the station
  ON AIR behind a Request, Help or About window.
- **The listener's mute is shown on the console** while the station is ON AIR: `[M]` in the Observer
  declines every hazard read, and the console said nothing.
- **The operator's cut-over survives the bed stepping to another relay.** Stepping the relay used to
  resume the main track over the bed the operator had chosen. A relay that falls through to the
  synthesized broadcast releases the cut-over, as before.
- **A tune that lands is no longer reported as a stall** thirty seconds later (a regression the fix
  above introduced, caught in review before release).

### Changed
- **Where your tower's position goes, stated exactly.** It stays in `config.toml`; it goes to the
  National Weather Service in the same forecast request every place you watch makes, and nowhere
  else; the opt-in radio diagnostic names places by their labels and an opaque id, never by
  coordinate — every line, whatever wrote it.
- **The release workflow's time cap is derived from the tree's own bound** (60 minutes) rather than
  guessed; a 20-minute cap would have produced a tag with no release.

### Notes
- **A hyper-local station serves few places.** Around a real index, a three-mile station's pool is
  one place and the console says so; the "zip places" tier never reaches a slot because the nearer
  tier fills the cap first. Recorded for 0.16.5 (F-157).
- **The direct read path ships dormant** behind `WATCHPOST_MAINTRACK`, default off; `startSynth` is
  current. Whether the switch and the direct path retire together is a ruling owed (F-158).

## [0.15.0] — 2026-09-09

### Fixed
- **A location the feed cannot serve stops reading as "still loading."** A row for somewhere the
  weather service has no data for shimmered for ever, and across restarts, because nothing recorded
  that a fetch had been ATTEMPTED. It now says `n/a` — an honest absence rather than a wait. During a
  network outage rows keep shimmering, because "we cannot reach the service" is not the same answer
  as "there is nothing for your area" (#13).
- **Settings now shows what it saved.** Closing the window with `esc` wrote the alert radius and the
  relay language to the config file, but the window re-opened showing the OLD values — and, worse,
  the change could not be undone from the window, because it compared your choice against the stale
  value and decided nothing had changed.
- **Typing over a stored alert radius replaces it.** A field showing `50` that you typed `20` into
  became `5020` — a five-thousand-mile radius, saved silently.
- **The fire report says which ring it is talking about.** Hotspots and named incidents have their
  own radius on screen; on the air they ran together, so "no hotspots within a 16 mile fire ring" was
  followed by a list of fires with nothing saying which ring they belonged to.
- **Six marks that ignored `--ascii`** — the add-window and Settings warnings, the masked key, the
  stored-key ellipsis and dashes, and the provider tick.

### Changed
- **The update check asks once at startup**, not hourly, when `update_check = true`. A long-running
  dashboard will not notice a release published while it was up; acting on the notice needs a restart
  anyway. It also stops the app holding an unbounded poller for a question with one answer per launch.
- **Released binaries no longer embed the path they were built from** (`-trimpath`), on every build
  target.
- **Four voice roles are documented as config-only** — `breaking`, `severe_read`, `standard` and
  `station` have no Settings row, deliberately. The README previously promised the opposite.

### Notes
- Fire and evacuation coverage has a stated boundary: there is no geostationary near-real-time
  detection path, so a fire that ignites after the night satellite pass can be invisible for most of a
  day, and an evacuation ordered by CAL FIRE or a county is not an NWS product and does not appear.
  Adding that source is 0.16.0 work.

## [0.14.2] — 2026-09-07

### Fixed

- **An evacuation order was shown on the marquee as an ordinary warning.**  The Weather Service's
  highest-urgency product — the one that says leave now — reached the band in the Warnings lane, in
  warning colours, beside a thunderstorm warning.  If nothing else occupied the Emergency Orders
  lane, that lane did not render at all.  The window and the spoken read had it right; only the band
  was wrong.  `tickerCategory` translated a feed lane into a marquee lane through a four-arm switch
  with a default, and had no arm for Emergency Orders, so an evacuation order fell through the
  default and was relabelled.  The two types are aliases of one another, so there was never anything
  to translate: the map is now the identity, which removes the arms and the default together.  A
  companion test walks every lane the feed can produce and fails if any of them fails to survive the
  trip to the band, so a lane added later cannot fall through anything.  (#15)

## [0.14.1] — 2026-09-07

### Fixed

- **Looking up a new location showed the previous one until the data arrived.** Look up Miami and the
  last place you looked up was on screen, then swapped out when Miami's data landed. The window that
  draws Details did not know a lookup was pending, and every lookup focuses the same row — so two in a
  row looked identical to it and it redrew neither. A regression of a 0.13.0 fix.
- **Alerts were never spoken on Linux.** The tone sounded, the ticker took over, and no correspondent
  ever read the alert — while the very same voice read the location report perfectly. Watchpost looks
  a Piper voice up by its model key, and the alert path asked for one by its display name instead, so
  every installed voice read as missing. If you are on Linux and 0.14.0 went quiet on you, this is why.

### Changed

- Nothing you can see. Seven operations that were written out more than once — how a voice is found,
  which voices this machine has, the fallback voice, the clock default, the bound on text that arrives
  from a feed, two fire measurements and a location lookup — now have one implementation each. The
  fix above was one of those duplicates going wrong on the platform its copy was never run on, so the
  rest were consolidated rather than left to do it later.

## [0.14.0] — 2026-09-07

### Added

- **A cast of correspondents.** Settings gains a *Watchpost Radio — Correspondents* group: a row for
  each thing you hear — the alerts and takeovers, the location report, the marine report, the fires,
  the quakes — and a voice for each. A row you have not set names the voice it **inherits**, so every
  row says who will actually speak. `p` previews the focused voice, and correspondents hand over by
  name mid-broadcast.
- **Alert tones by class.** Every alert opens with a sound that says what kind it is: warnings and
  significant quakes share the loudest, and watches, advisories, special statements and marine/winter
  storms each have their own. Settings' *Alerts — Tone* group mutes any class; the words always read.
- **A marine report** for coastal locations, between the forecast and the fire report: the
  coastal-waters forecast, the nearest buoy, the tide in force, the next high and low, and the current.
- **A Radio Convention setting** — 12-hour, 24-hour or military — which decides how every time is
  written *and* how it is spoken. Under military the correspondent reads "Sixteen Fifty Hours" and
  spells callsigns in NATO phonetics, with "niner" for nine.
- **Show Units in** and **Show Time in** rows, so the two display preferences you could only set by
  flag are settings that persist.
- **An optional update check.** `update_check = true` asks GitHub, once an hour, whether a newer
  release exists. **Off by default**: left off the app never contacts GitHub. It sends nothing about
  you or your machine, and the `S` window shows the answer beside the uptime.
- **A read order for alerts.** When several alerts arrive at once they are read **most serious,
  closest first** rather than in whatever order the feed listed them, against a limit of five per
  burst. Anything past the limit is **said aloud rather than silently dropped** — "…and 4 other
  alerts, press W in Watchpost" — so a busy day never quietly loses a hazard. Emergency Orders are
  exempt from the limit and always lead.
- **A window when the radio goes quiet.** If a relay stops producing audible audio for five seconds,
  Watchpost says so and offers the next-best relay, an alternate, or a read of its own report. With
  nobody at the keyboard it takes the last of those after ten seconds rather than sitting in silence.
- **Pause and resume a `w` read**, and `esc` to stop one outright.
- **A `ctrl+d` diagnostics window.**
- **STANDBY.** A muted station now *holds* an alert rather than spending it: unmute and you hear what
  arrived, instead of finding it already gone.

### Changed

- **The Setup window is now Settings** — it grew past setup some time ago. `watchpost setup` still
  opens it, and `s` still opens it from the dashboard.
- **The theme chooser is a row in Settings**, not a window of its own. `t` opens Settings with the
  theme picker focused; `←→` preview themes live.
- **`M` opens Settings at the alert tones** rather than muting them outright, so you can change which
  classes sound while the radio is talking.
- **`[M]` now mutes tones only — a listener who muted the alerts in 0.13.0 hears the words again.**
  0.13.0's `[M]` silenced the tone *and* the narration; 0.14.0's silences the tone alone, and the
  words always read. If you had the ticker muted when you upgraded, every class you had silenced
  stays silent — but the alerts themselves are spoken again, which is the behaviour change to know
  about.
- **The `[S]` window is Watchpost Status**: uptime and version on its own row, one line per endpoint
  with its providers and request counters, the pipelines, and an issues table naming what failed, on
  which endpoint, with which HTTP status, and whose fault it looks like.
- **`MARITIME` is `MARINE`** and **`Sig. Quakes` is `Disasters`**, in the windows and on the air. Both
  names were narrower than what they carry.
- **The masthead reads `WATCHPOST Observer`** — the edition this build is. A later version brings a
  Broadcaster edition for running a station.
- Ticker events that stay for days now carry a date, not just a time, and the tape reads in your
  clock and your zone.
- Alert tones and announcements are chosen per lane, and every severe category has a ticker lane.

### Fixed

- **An alert could be missed entirely.** A lane's tape restarted from the left on every rotation, so
  anything past what one 90-second visit could reach was never shown while the count claimed it was.
- **An alert radius now scopes the `w` window too, not just the ticker.** Before, narrowing the
  radius quietened the tape and left the window global, so the two disagreed about the same weather.
  If you set a radius and the window looks emptier than you remember, this is why.
- **Setting an alert radius removed zone-only alerts from the severe window** — many NWS products
  carry no polygon, including watches and most flood warnings, so a tornado warning for your own
  county could vanish when you narrowed the radius.
- **The `[w]` window's Watchlist tab looked like a national view that had missed something.** Warnings
  are nationwide; Advisories and Special Statements come only from the zones of your own locations.
  The line saying so appeared only when the watchlist was *empty* — the one case where a listener
  already knows why the tab is bare. It explains itself with locations set too, so a statement you
  hear elsewhere and cannot find here has its reason on the screen.
- **The event cap kept the newest, not the worst.** On a busy day the most severe alerts were evicted
  by fresher, milder ones, and whole categories disappeared from the rotation while they were live.
- **A location changeover could talk over an alert.** Alerts now take the air unconditionally: a live
  relay dips under them, a spoken report pauses and is heard in full afterwards, and the choice
  follows whatever is actually playing.
- **Muting one alert tone silenced every spoken alert, permanently.** Muting a single class in
  Settings was written to the config in a form an older Watchpost reads as "mute everything", and
  this version then read it back at the next launch as "say nothing at all" — with no way to undo it,
  because the key that once toggled it now opens Settings. If you muted a tone in an earlier 0.14.0
  build, hazards were shown and never spoken from the following launch onward. **The words always
  read; the tone mute silences tones.**
- **Evacuation orders were never spoken.** `Evacuation Immediate` — the Weather Service's
  highest-urgency product, an instruction to leave — appeared on the marquee and in the `w` window and
  was never read aloud, because the national feed was never asked for it. It is now fetched, has its
  own lane, and leads the read.
- **A significant quake outside your radius was silently dropped.** With an alert radius set, a large
  distant earthquake was fenced out before it could reach the read, so the rule that a big enough
  hazard reaches further never took effect. An M7.5 about 120 miles away now reaches a listener whose
  radius is 50; an ordinary one still does not.
- **Alerts issued while Watchpost was closed were never announced.** Every hazard active at launch was
  marked as already-heard, so a warning issued while the app was shut appeared on the tape and was
  never spoken. A genuine first run still starts quietly.
- **An expired alert could be read as current**, with its original expiry time in the sentence, if it
  lapsed between arriving and being read.
- **The "relay is silent" window could appear for no fault** — muting the tones or pressing `esc`
  raised it, which is how a listener learns to dismiss the window that matters.
- **`W` works as well as `w`** for the severe-events window, which is what the spoken alerts tell you
  to press.
- **Saving Settings with `enter` discarded your theme, units and clock.** Both ways out of the window
  now write the same things, one after another rather than at the same time.
- A provider's own error text is cleaned before it is shown, and the update check shows only version
  numbers this app parsed.
- The ticker band names its lane in words, so it is readable without colour, and the Status window's
  table tones are held to WCAG AA on the window they are drawn in.
- Monochrome paints its own modal tile and list focus instead of inheriting a blue one.
- **Previewing a voice in Settings gave no sign it was working.** `p` sent the deck's progress — and
  its reason when a voice failed to load — to a field nothing draws, so on a machine where the voice
  takes seconds to read its model, the key looked dead. The note now appears under the row you pressed
  `p` on, and stays with that row if you move on.
- **Details opened from a lookup was titled "Location"** for the frame or more before the looked-up
  row reached RECENT. It names the place the lookup found, from the first frame.
- Looking up a location shows its row immediately, shimmering, instead of after the data lands.
- A long error wraps instead of being cut off, and a narrow window drops a whole column rather than
  clipping one.

## [0.13.0] — 2026-08-29

A window for the ticker's other half: every active severe weather and disaster event, browsable in
one place, with the full record of each — the complement to 0.12.0's tape, which shows them one at a
time.

### Added
- The **Severe Weather / Disaster Events window** (`w`, or `ctrl+s`): six categories in importance
  order — Warnings · Watches · Advisories · Spec. Statements · Sig. Quakes · Tropical — browsed with
  `←` `→`, the category's events with `↑` `↓` (Declared newest first), `enter` for the full record in
  the Alert Details shape, `esc` back to the table, `esc` `esc` to close. The window is the **union**
  of the global feeds (USGS, NHC, NWS) and the tracked locations' alerts, de-duplicated by the
  event's id, so Advisories and Special Weather Statements come from your watchlist (the national
  query does not carry them) and every warning within reach is listed once. Each category paints the
  window in its fixed tint — red for quakes, orange for warnings, yellow for advisories, a deeper
  amber for watches and an olive for statements, blue for tropical — theme-independent (Monochrome
  keeps its greys); the group header is a distinct tint of the same hue. A **DETECTION** column says
  how an event was established (the warning's SOURCE line — Radar Indicated, Spotter Reported — else
  the alert's certainty; a quake's review status), and DECLARED is the issue time (the onset, when
  later, reads as "Starts" in the record); the table's column ladder gives EXPIRES, then DETECTION,
  then DECLARED as the terminal narrows, and the window's width tops out at 130 columns. A dead source is stated on the category line ("NHC unavailable"), the title
  carries the newest successful fetch, and opening the window within ten minutes of a breaking event
  lands on its category (Warnings otherwise).
- Storm **names** on the ticker tape and in the narration ("Hurricane Dolly has been reported for…").
- `[space]` inside the window **reads the focused event over the radio** — the alert itself (what, where,
  how long, the description and instructions), the panel showing `EVENT · …` while it plays and returning to
  the broadcast afterwards; the ▶ marks the row being read.
- A **narration arbiter** owns the correspondent's voice: a breaking takeover is always first — an event
  read on air is **paused** for it and resumes where it stopped afterwards; reads duck the broadcast and
  queue behind a takeover; the broadcast is ducked once and restored once around any run of them. The
  visualizer follows every narration (an event read, a voice preview) except a takeover, which plays aside.
- **Pronunciation rules as files**: how the correspondent reads time zones ("PDT" → "Pacific Daylight
  Time"), state codes, product abbreviations and the words spelled for the voice live in
  `domains/radio/pronounce/rules/<table>.txt`, one rule per line, read by name.
- **Report scripts as files.** Everything the correspondent says — the location broadcast's lead,
  conditions, alerts and sign-off, the fire and seismic reports inside it, the event read, the breaking
  takeover and the voice preview — lives in `domains/radio/script/scripts/<report>/<part>.txt`, found by
  name, with `global/head.txt` and `tail.txt` inherited by any report without its own; the same tree under
  `<config dir>/scripts/` re-words a phrase. Each report is a self-contained folder. The event read opens
  with the Watchpost notification notice ("not intended for life safety use") and closes with its sign-off.
- The `[S]` status window gauges the severe index (rows against its 500-row cap).
- `WATCHPOST_DEBUG_RADIO` also logs every synthesized segment as it reaches the air and why a cycle ended.

### Changed — the dashboard facelift (HUM LEAD UAT)
- The **header** is a titled box: the masthead and the Updated stamp ride its top rule, the controls and
  the API count share the row inside, and `[S] Status` joins the controls.
- The **alert module** is one row in a box on the Alert Details tint (red for warnings, yellow for
  advisories): count, the event and place in the modal's own dress, Issued and Expires; the body lives
  behind `[A]`. The full layout gains the rows (a 50-row terminal now holds a 21-row window).
- The **radio player** is a box: the station in the head, the spoken line as a marquee band with the
  visualizer inside it, the controls centred; the VOL bar gives before the title on narrow terminals.
- **Help** and **API Status** lay out in two columns when the terminal is wide enough.
- The watchlist's **column titles** are a painted row: each title centred in bold white on a darker tint
  of its group's band, the segments touching across the gutters like the bands above; WX STN and ZIP
  cells centred.
- Every painted text/ground pair is lifted to WCAG AA when a theme loads — the hue kept, the text moved
  toward white or black only as far as 4.5:1 needs; where no text tone can read on every ground it shares
  (bold white on the gold ticker lane) the ground deepens instead. The same pass gates every theme.
- **Watchpost Light**, the thirteenth theme (second in the picker): a light ground, dark text, pale bands,
  tints, lanes and alert tiles, for light terminals. Every theme now paints its own ground whatever the
  terminal reports.
- Under `--ascii` the severe window's header reads plain `EVENT` (a screen reader spells a spread word letter
  by letter), the play mark is `*` (never the pointer's `>`), every remaining mark has its ASCII form
  (`+ x ~ _ . - |`), arrow keys are named in words in every chip, and a muted chip keeps its tone.
- Feeds decode entry by entry: one malformed value skips its own entry, never the whole source.
- An alert's own update replaces it in the tables and `[A]` too, not only in the window.

### Fixed
- Looking up a new location opened Details on the previous top RECENT row until its data arrived; it
  opens on the looked-up location from the first frame, blank until then.
- An alert spanning more than 50 zones never reached a location in the 51st zone or beyond (a 0.12.0
  regression).
- A lone `esc` followed by a key was lost (the terminal fuses the pair as alt+key); every such chord —
  a letter, `enter`, an arrow, a control byte — now reads as `esc` then the key.
- With colour off or under `--ascii` a warning and an advisory read the same; the alert module says its
  class in text.
- A read paused for a breaking takeover was closed by the takeover's own tone on the real audio engine;
  held lines survive and resume where they stopped, with the volume knob as it is.
- The severe index read the very snapshot the dashboard was sorting (a data race); it keeps its own copy.
- A feed name carrying a newline added rows to the frame; the tape is one line, windowed by cells.
- Provider station names, config labels and a hostile alert's text reach the screen as text on every
  surface (Details, the modal titles, the tape, the radio head); a modal title never overflows its window.

### Changed
- The breaking-event narration now ends "Press W in Watchpost for the full report on this event"
  (a burst closes with "For the full report on any of these events, press W in Watchpost.").
- Every alert field — the record, the alert module's headline line and the compact line included —
  passes the terminal-escape boundary before it is drawn; the ticker's seen-store is written `0600`,
  re-tightened on every save, and capped at 20 000 ids.

## [0.12.0] — 2026-08-27

A global event ticker — the world's largest active hazards scroll across the top of the dashboard,
independent of your watchlist, and a breaking one is read aloud over the radio. Three feeds join the
weather picture at the scale of the planet: significant earthquakes (USGS), tropical cyclones (NHC)
and US severe-weather warnings (NWS).

### Added
- A **global event ticker band** at the top of the dashboard: a ticker-tape of active hazards from
  three keyless feeds — significant earthquakes (USGS), tropical cyclones (NHC) and US
  severe/tornado warnings (NWS) — mapped to one event model, deduped and stacked most-recent-first.
  It is a **separate pipeline** from the per-location snapshots: these events belong to no tracked
  location.
- **Category lanes.** The tape rotates through four lanes — Severe Earthquakes, Tropical Cyclones,
  Warnings, Watches — every 90 seconds, each lane's events `•`-separated and scrolling, with their
  issued and expires times; an event drops from the tape the moment it expires. A left indicator
  shows the lane's `[count][glyph]`, in a fixed per-category colour: earthquakes red, warnings
  orange, watches yellow, tropical cyclones blue.
- A **breaking-news takeover.** When a new severe event arrives the ticker switches to its lane and
  shows that one event, centred, holding through its narration (at least 5 seconds); simultaneous
  events queue by severity and are read in turn. The event is **read aloud over the radio** — the
  synth or the live relay ducks for the announcement and returns — with US state codes expanded
  ("ND" → "North Dakota") and the same pronunciation rules as the broadcast.
- A **redesigned Setup window**: settings grouped by concern (Data Access; Severe Weather / Disaster
  Events) with an **Alert Notification Preference** — every severe event, or filtered to within N
  miles of your location. The radius scopes the whole ticker. Grouped questions read white, their
  support text grey, their working status coloured; selection is shown by glyph, not colour alone.
- **Seven Omarchy Quattro themes** — Tokyo Night, Gruvbox, Nord, Catppuccin, Everforest, Kanagawa
  and Osaka Jade — bringing the built-in palette count to twelve, each meeting the AA contrast
  floor, applied live and persisted like the rest.
- USGS, the NHC and the NWS national alerts feed credited in the About window (all keyless, public
  domain).

### Performance
- The HMS fire provider **coalesces and single-flights** its fetches and holds a bounded staleness
  window, and the HTTP cache gained a **large-entry tier** (separate from the small-entry cache) so
  the multi-megabyte HMS archive is no longer re-read from disk on every access. Steady-state
  allocation churn dropped roughly by half and disk reads by three-quarters; the ticker itself adds
  well under a megabyte at rest.

### Security
- The ticker renders **feed text as plain text** — control and escape sequences are stripped before
  anything from an external feed reaches the terminal, so a hostile or compromised feed cannot drive
  the display. A GeoJSON `coordinates` blob is scanned iteratively (no unbounded recursion), and
  feed-supplied type and place fields are length-bounded, so a malformed feed cannot overflow the
  stack or the narration render. Untrusted text never rides in a process argument — the spoken
  narration reaches the voice over stdin or a `0600` temp file.

## [0.11.0] — 2026-08-27

Seismic data — the fourth hazard beside weather, marine and fire. USGS earthquakes near a tracked
location, filtered by a magnitude-graduated distance rule: a small quake shows only if it is close, a
large one from far away, because that is who feels it.

### Added
- A **SEISMIC section in Location Details**: recent nearby earthquakes from the USGS real-time feed,
  largest-magnitude first, each with its magnitude, distance and bearing, depth, age and a
  felt-likelihood label. A circle-family glyph ramp — `○` below feeling, `●` felt, `◉` significant — in
  a violet mark distinct from fire's orange `◆`; `--ascii` reads it `.` `o` `O`. A tsunami or a
  high-level PAGER alert reads in the warning tone. A cold or unavailable feed reads "seismic data
  unavailable"; a feed that answered with nothing reads "no recent seismic activity" — never a false
  "none". The whole list shows (the feed is capped at 20 per location).
- A **row mark on the main table**: the strongest recent quake's felt-band glyph (`○`/`●`/`◉`), one
  glyph, between the play and fire marks.
- A **radio Seismic Activity report** in the synthesized broadcast: the USGS notice, the count, the
  strongest three quakes read with magnitude, distance, depth and age and a spoken felt-likelihood,
  then a pointer to the details view for the rest.
- A **`[seismic]` config section**: `enabled`, `lookback_days` (default 7), `types` (default
  `earthquake`, extendable to blasts/explosions), and the magnitude→radius `radius_bands_mi` rule.
- USGS Earthquake Hazards Program credited in the About window (keyless, public domain).

### Performance
- Earthquakes are regional, so requests are **shared**: a per-location near-field query plus a regional
  query snapped to a fixed grid, so nearby locations collapse onto one request, with a bounded, gauged
  parse memo — the FIRMS-tile precedent. The concentric split (near vs regional) fetches 4–31 KB per box
  where a single wide query would pull ~1 MB of low-magnitude events the rule then discards. The section
  renders only inside the Details modal, so the frame allocation budget is unchanged.

## [0.10.2] — 2026-08-27

UX pass on the dashboard (HUM LEAD UAT) and two follow-up fixes.

### Changed
- The group bands — `L O C A T I O N · T O D A Y · T O M O R R O W · E X T E N D E D` and
  `R E C E N T / S E A R C H E D` — are three rows tall, a band-coloured row above and below the
  label, so they read heavier. They are the last thing to give on a short terminal: the modules
  minimize first, and the bands drop back to one row only when the RECENT window could not
  otherwise keep its three-row floor.
- The header's Updated stamp carries its age — `Updated: 08/27/2026 06:49:44 PDT (2 Minutes Ago)` —
  and reads green while data is fresh, yellow once no fetch has succeeded for more than five
  minutes, grey before the first data. Narrow terminals drop the age before the date, as before.
- The alert module is one header row — the alert count at the left inset, `⚠ EVENT · Location`
  centred, `[A] Details [←] Previous [→] Next` at the right inset — a blank, then the fixed
  three-line body with an 8-column inset (the budget keeps the module from jittering as the terminal
  narrows). Two rows shorter than before; the RECENT window gains them.
- Every floating window's title reads bold white against its tile (a `modal.title` theme token;
  each built-in theme sets its own, all at AA contrast). Location Details keeps its fill rule in the
  panel's tone with the name and the Updated stamp bold white.
- The Help window groups the bindings by feature — NAVIGATE, WATCHLIST, RADIO, DISPLAY, APP — with a
  bold-white header per group; a rebound key stays in its group, and the row-marks legend and the
  chips follow.

### Changed
- The watchlist control row reads, left to right, `[l] Lookup Location  [enter] Details
  [ctrl+a] Favorite  [shift+del] Unfavorite`. Favorite and Unfavorite are a promote/demote pair:
  Favorite lights only on a recent/searched row (it adds that location to the watchlist) and dims
  on a watchlist row; Unfavorite lights only on a watchlist row and dims on a recent one. Lookup,
  on the far left, searches a location into the RECENT list. (Adding a brand-new location is now
  Lookup it, then Favorite it — the old ctrl+a search-straight-to-watchlist is gone.)

### Fixed
- Nearest Relay plays the location you are on in one press. Before, if the radio was already
  playing another location, the first `space` stopped it and only the second tuned the newly
  selected one — which read as "the relay doesn't work here". `space` now plays the focused
  location and stops only when that location is already the one playing.
- `WATCHPOST_DEBUG_RADIO=<file>` appends one line per radio engine state change (time, state,
  mount, error, title) for diagnosing playback.
- The RECENT / SEARCHED table appears at once again: the seeded rows are on screen as soon as the
  dashboard is up (measured 159 ms from launch) and fill in cell by cell under the loading shimmer as
  their data lands, instead of the empty state holding for up to five seconds and the rows landing
  all at once (a side effect of 0.9.6's publish window, which now applies only after the launch burst).

## [0.10.1] — 2026-08-27

### Fixed
- `/debug/counters` now runs a garbage collection before reading the memory rows, as the
  diagnostic dump always did: the 5-minute soak samples are post-GC live-heap readings, the series
  the pass's growth statistic is defined on. Before this the endpoint reported whatever the heap
  held between cycles (found at the start of the 7-day validation soak; the hourly dumps were
  unaffected).

## [0.10.0] — 2026-08-27

Performance & quality pass, batch Q6 (seams).

### Changed
- One floating window at a time, by construction: the dashboard's ten "is this window open"
  flags became a single `modal` value, and a test asserts on the rendered frame — for every
  window and every way of opening one — that at most one is drawn and that `esc` never moves the
  focus. Before this, Help could open over Alerts, About or Status, Remove over Help or Details,
  and a failed voice change reopened the Voice chooser over whatever was open.
- Single owners for shared details: the acreage format, the compass arithmetic behind the three
  word tables (dashboard abbreviations, spoken wind, spoken bearings), the condition vocabulary,
  the two list caps (10 favourites, 50 recent), the control-row footers and wrapped rows. No
  output changes.

## [0.9.8] — 2026-08-26

Performance & quality pass, batch Q5 (network, bytes and fan-out).

### Changed
- Conditional GETs: an expired cache entry that carries `Last-Modified` / `ETag` is offered to the
  server (`If-Modified-Since` first); a `304` renews it without downloading the body. The `S` modal
  and `report --verbose` count the renewals and the bytes they saved.
- NASA FIRMS requests are made per 5° map tile instead of per location: every tracked location
  inside a tile shares one request per satellite source, a location's search box that straddles a
  tile edge fetches every tile it touches (at most four), and the hotspots each location sees are
  unchanged. A tile is parsed once per body change.
- One connection policy for every HTTP client — the data clients, the live-radio stream reader and
  the voice-model downloader — with an idle timeout that outlives a 10-minute refresh cycle, so a
  session is reused instead of a new TLS handshake per host per cycle.
- Tide and current predictions are cached until UTC midnight (they are astronomical and the request
  window is keyed by the UTC date) instead of for an hour; a location's NWS grid resolution is
  redone after a day and dropped when the location leaves the lists; the gridpoint that fills
  TODAY's HIGH/LOW after 6 PM is decoded once per body change instead of once per location.
- `watchpost report` fetches its seven data kinds in parallel: a cold report takes seconds, not tens.

## [0.9.7] — 2026-08-26

Performance & quality pass, batch Q4a (go-studs correctness patches, each a patch beside the kit).

### Changed
- The location tables' colours belong to the theme: column headers, row numbers and attribute
  cells take three new tokens (`table.header`, `table.muted`, `table.name`; defaults are the
  colours the kit painted before, so the default theme looks the same), the `t` chooser restyles
  them (Monochrome no longer shows a purple header; High Contrast, Synthwave '84 and Solarized
  Night carry their own, all ≥ 4.5:1), and `NO_COLOR=1` now silences the whole frame. **One look
  change:** with `TERM` unset or `dumb` the kit used to leave the header and those cells plain
  while the rest of the dashboard was tinted; they now follow the theme like everything else.
  User theme files may set the three tokens.
- The table no longer opens `/dev/tty` on every frame (the kit probed the terminal size on each
  construction and never read it); the size is probed on first use, through `golang.org/x/term`,
  with no platform-specific code.
- Qualified colour composites (`1;38;5;220`, truecolor backgrounds) render as written through the
  kit's `SGR`, which builds each escape in one buffer; user theme values in that form now work.
- `Plain` (the screen-reader and `--json` text) drops U+FE0E/U+FE0F variation selectors, whose
  width terminals disagree on.
- go-studs is carried as the pinned upstream commit plus patches under
  `third_party/go-studs/patches/` (`LOCAL_CHANGES.md` lists them); `scripts/sync-go-studs.sh`
  re-applies them and refuses a drifted checkout.

## [0.9.6] — 2026-08-26

Performance & quality pass, batches Q2–Q3 (structure; the render path on the app side).

### Added
- `--ascii` (also `watchpost setup --ascii`): the row marks and the Help legend in ASCII forms
  (`>` playing, `R` on repeat, `n*` fires, `n!` alerts) — the B6 promise, wired.
- `counters.json` / `/debug/counters` carry `total_alloc` and `mallocs`, so a soak can read the
  allocation rate per phase.

### Changed
- The animation tick runs only while something animates — a loading row, a volume blink, the
  radio marquee (when the visualizer is off), the `S` modal or Location Details. An idle dashboard
  renders nothing between events.
- The two location tables are rendered once per input change and reused on every tick, marquee
  and visualizer frame between, and the frame is finished in one pass: a steady frame at 133×44
  allocates 546 times and 62 KB (was 10,044 and 436 KB) and takes ~100 µs (was ~660). The frame's geometry (compact mode, module heights, the RECENT
  window) is resolved once per frame instead of about eight times.
- The RECENT pipeline publishes at most once per five seconds (was once per 50 ms window): a
  tier tick across the fifty seeded locations is one snapshot, not ~47. Scheduler tiers fire on a
  fixed grid from start, so their phases no longer drift apart with their own fetch times.
- The HMS fire archive is parsed by a streaming, hand-decoded walk: ~88 ms / 33 MB / 605k
  allocations per 27.5k placemarks (was 104 ms / 75 MB / 1.05 M), with the inflated file never
  held in memory; satellite and method names are shared strings.
- The WFIGS incident layer is decoded once per body change (was once per location fetch).
- The embedded location index is loaded once at launch (was twice); a cached text body is
  handed to its parser without a copy (read-only by contract, pinned in every consumer).
- Source layout: the five largest files split by responsibility (`modes/tty/dashboard.go` 3,386
  lines → 14 files; `platform/render`, `app`, `domains/weather/nws`, `platform/snapshot`
  likewise); `docs/where-things-happen.md` is the map, checked by a test.

## [0.9.5] — 2026-08-26

Performance & quality pass, batches Q0–Q1 (instrumentation; the weatherUSA relay defect; a bounded
disk cache; one retry layer with a per-host failure memo).

### Added
- Diagnostics for long-running sessions: the `S` modal lists request counters per host since
  launch (attempts, network bodies, cache and negative-cache hits, bytes) and the publish counters
  per pipeline; `kill -USR1 <pid>` (macOS/Linux) or `GET /debug/dump` on the opt-in
  `WATCHPOST_DEBUG_PPROF=1` server writes a profile set with `counters.json` under the cache
  directory's `profiles/` (a minute apart at most, newest twelve kept); `/debug/counters` serves
  the same counters live; `watchpost report <loc> --verbose` appends the counters per host.
- Build gates: `go mod tidy -diff`, `go mod verify` and `govulncheck` in `make verify`; frame
  allocation pins in `make alloc-budget`; wall-clock benchmarks in `make quality-bench`.
- Redirect policy: every HTTP client (data and relay audio) follows at most three redirects and only
  to the same scheme and host; anything else is refused with the reason.

### Fixed
- Nearest Relay: the weatherUSA relay directory is reachable again. Its server only speaks a TLS key
  exchange Go removed in 1.22, so the directory and its ~120 mounts were silently missing from every
  Go build since; the directory and mounts are now fetched over plain HTTP — which is what the relay
  serves its audio on anyway (relay policy; the mounts were always `http://…/NWR/*.mp3`). A relay
  directory that stops answering is now said once in the `S` modal (`radio_unavailable`) instead
  of contributing nothing in silence, and is asked again at most every 5 minutes.
- Disk cache: it no longer grows without bound. Short-lived products (observations, alerts) are
  never written to disk; expired files are swept at launch and daily (24 h grace for entries a
  conditional GET could renew); orphaned files from the pre-0.9 format are removed; the directory
  is capped at 256 MB, oldest first. The sweep only ever touches files it wrote, never follows
  symlinks, and refuses to run outside a `watchpost` cache directory.

### Security
- Release binaries are built with Go 1.27.0. Releases 0.9.0–0.9.4 were built by CI with Go 1.25.0,
  whose standard library (`net/http`, `crypto/tls`, `net/url`, `encoding/xml`) has advisories fixed
  since (GO-2026-6088/6089/6090/6218); `govulncheck` now runs on every build and fails it on a known
  reachable vulnerability. Upgrade.

### Changed
- Retries: the dashboard's HTTP clients make one retry per request (the scheduler already re-tries
  at 10/20/40 s), and a host that stops answering is avoided for 20 s on the background lane — the
  favourites' lane and alerts always try, so a single failing station can never delay them. A
  server's `Retry-After` is honoured (clamped to 5 minutes). During a provider outage the app now
  makes a few hundred attempts an hour instead of ~23,000.

## [0.9.4] — 2026-08-25

### Changed
- Location Details: the FIRE rows use the same `◆` mark as the watchlist (was `▲`). README gains
  screenshots rendered from the dashboard with live data.

## [0.9.3] — 2026-08-25

### Fixed
- Narration reads road and highway abbreviations as words — "SWY S-2" is "State Highway S-2",
  "Palomar Mountain Rd." is "Road", "I-15" is "Interstate 15", "US-101" is "U S 101" (voice only;
  the marquee keeps the product text).

## [0.9.2] — 2026-08-25

### Fixed
- Voice chooser (Linux/Windows): the wait between `p` and the first sound is explained in the
  window — `preparing Amy…`, then `installing Amy voice… 40% (25 MB)` while a voice downloads,
  `loading Amy…` while Piper reads the model (a few seconds on every run), cleared when the sound
  starts. Preview timeout 60 s.

## [0.9.1] — 2026-08-25

### Added
- **Linux/Windows voice profiles**: `V` lists a curated Piper catalogue — Lessac, Amy, Ryan, Joe
  (US), Alan, Alba (GB), medium quality, pinned SHA-256s from rhasspy/piper-voices v1.0.0. A voice
  you have not used yet downloads on first use (~63 MB) with progress in the player; the preview
  (`p`) does the same. The chooser used to show only the one voice that happened to be installed
  (Arch/CachyOS validation, UAT 118).

### Fixed
- Release job: a darwin-only test expectation, `lint-watermark` on a tag checkout, and the
  type-ahead budget under the race detector (CI-only; the v0.9.0 release itself is unaffected).

## [0.9.0] — 2026-08-25 — first public release (pre-1.0)

The first tagged build: everything from B0 (scaffold) through B5 (fire), driven UX-first through
116 UAT sessions. Details per session live in `06_docs/02_features/watchpost-cli/04-development/`.

### Added
- **Dashboard** (`watchpost`): 10-favourite watchlist + a 50-deep RECENT / SEARCHED stack, both
  persisted; per-row NOW / TODAY / TOMORROW / EXTENDED with harmonized NWS observations, hourly
  forecasts on demand, alert banner with severity ordering, sun times, `WX STN` + distance,
  location detail modal (`enter`) with marine/tides where within reach of the coast, alert details
  (`A`), lookup (`l`), add/remove (`ctrl+a` / `shift+delete`), theme chooser (`t`, live + persisted),
  help (`?`), About with data credits (`a`), API status (`S`), compact layouts for short terminals.
- **Marine**: NDBC buoys (5-day observations), CO-OPS tide predictions, water levels and currents,
  NWS coastal-waters forecast; inland locations degrade quietly.
- **Radio** (NOAA Weather Radio): Live relays (wxradio.org / weatherUSA, MP3, ICY metadata, stall
  watchdog, mount failover) and a **synthesized broadcast** of the location's own NWS products
  (HWO / SPS / NOW / ZFP, UGC-filtered to the location's zone and county) read by the macOS System
  Voice or a Piper voice on Linux/Windows (SHA-256-pinned installer). Controls: `space` play/stop,
  `+`/`-` volume, `r` Repeat: Off | One | Watchlist, `m` Mode: Synth | Nearest Relay, `v`
  visualizer (CLIAmp-style bars, 3 rows / 1 row), `V` voice chooser with preview, `T` size.
  Voice changes hand over mid-broadcast at the same spot with a hand-over line. The lead points
  listeners to the live NWR transmitter (callsign, site, frequency — read digit by digit) and a
  **Fire and Hotspot report** follows the forecast when fire data is known: hotspots inside the
  fire ring, the strongest one, named fires with size / age / containment, and nearby fires beyond
  the ring.
- **Fire** (B5): every location watches for wildfire like it watches for alerts — a counted orange
  `◆` row mark (bold when a hotspot burns at ≥ 50 MW) and a FIRE section in the detail modal: satellite hotspots
  within 25 km (bearing, distance, MW, satellite, age), NIFC WFIGS incidents within 50 km (acres,
  % contained), the Red Flag / Fire Weather alert. Sources: NOAA HMS (keyless, analyst-curated,
  10-minute refresh), WFIGS (keyless), NASA FIRMS VIIRS (optional free MAP_KEY, stored by
  the Setup window). Thresholds in `[fire]`; the report and `--json` carry the same data.
- **Setup window** (`s`, and by itself on a first run or `watchpost setup`): the default location
  with type-ahead and the optional NASA FIRMS key (paste it, or leave it empty for the default data
  set) — one form over the dashboard, `tab` between the questions; the key takes effect without a
  relaunch, the window shows a stored key's last four characters and whether FIRMS accepts it, and
  an unkeyed FIRMS reads `off` in the API status.
- **Themes**: Watchpost (default), High Contrast, Monochrome, Solarized Night, Synthwave '84 — each
  with its own title gradient; user token files in `<config>/themes/`. Empty states for the
  watchlist and the RECENT list; the masthead counts API health (`✔ ⚠ ✘`) and centres the stamp.
- **One-shot report** (`watchpost report <city|zip|lat,lon>`, `--json` with a published schema
  via `watchpost schema`), **setup** (`watchpost setup`), `--version`.
- **Platform**: tiered fetch scheduler with retry-before-cadence and incremental watchlist
  updates; token-bucket HTTP client with a priority lane, memory + disk cache honouring server
  cache headers, singleflight, bounded disk reads; pure-Go audio (oto) and MP3 decode; embedded
  NWR transmitter table (1,035 sites) and city/zip geodata; semantic theme tokens.
- **Release**: `scripts/install.sh` (`curl -fsSL … | sh`, SHA-256 verified, PATH guidance),
  `make release-matrix` (darwin/linux × amd64/arm64, windows/amd64, CGO off), `make install-test`
  (local end-to-end installer test with a tamper control), GitHub Actions release on `v*` tags.

### Known limitations (tracked for 1.0)
- Alert-interrupt tone (WAT) and the Live silence detector are not implemented.
- Windows: builds, untested end to end (audio, Piper, terminal glyphs).
- Great Lakes water levels and inland lakes (Tahoe) are not in the marine module.
- Linux end-to-end validation (audio device, Piper install, terminal fonts) is the 0.9.0 → 1.0 gate.
