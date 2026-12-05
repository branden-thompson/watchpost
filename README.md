# Watchpost

[![Release](https://img.shields.io/github/v/release/branden-thompson/watchpost?label=release)](https://github.com/branden-thompson/watchpost/releases/latest)
[![CI](https://github.com/branden-thompson/watchpost/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/branden-thompson/watchpost/actions/workflows/ci.yml)
[![Release build](https://github.com/branden-thompson/watchpost/actions/workflows/release.yml/badge.svg)](https://github.com/branden-thompson/watchpost/actions/workflows/release.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/branden-thompson/watchpost?label=go)](go.mod)
[![Platforms](https://img.shields.io/badge/platforms-macOS%20%7C%20Linux%20%7C%20Windows-555)](https://github.com/branden-thompson/watchpost/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/branden-thompson/watchpost/total?label=downloads)](https://github.com/branden-thompson/watchpost/releases)
[![Licence](https://img.shields.io/github/license/branden-thompson/watchpost?label=licence)](LICENSE)

A live weather station that lives in your terminal.

## Install

macOS and Linux — one line, then run it:

```sh
curl -fsSL https://raw.githubusercontent.com/branden-thompson/watchpost/main/scripts/install.sh | sh
watchpost
```

Windows: download `watchpost-windows-amd64.exe` from the
[Releases](https://github.com/branden-thompson/watchpost/releases) page and run it. On the first run
the Settings window asks for a default location and the station is on the air. Details, requirements and the by-hand
install are under [Get it running](#get-it-running).

## What it is

Your places on one screen — what it is like there
right now, today and the week ahead, every active alert, the tide and the sea for a place on the coast,
wildfire and earthquakes in reach — with NOAA Weather Radio playing the real broadcast where a
transmitter is streamed, and a correspondent reading each location's own forecast aloud where it is
not. Up top, a ticker scrolls the world's largest active hazards, and a breaking one is read over the
radio. Press `w` and every active warning, watch, advisory, quake and storm is one window away.

Why a terminal? It opens in about a second, idles under a hundred megabytes with fifty places on watch
where a browser tab with one weather site runs to several times that, never shows an ad, never asks
you to log in, works over SSH and on the oldest laptop you own, and every control is a single key. It reads the same public sources the websites do —
the National Weather Service, NOAA's buoys and tide stations, the USGS, the NHC, NASA and NOAA fire
detections — straight from the source.

## What it looks like

Real data, 133×44, the default theme unless noted (0.14.0).

![The dashboard with a breaking event across the band: the masthead box, the takeover in place of the global event ticker, the radio player, the alert module for the focused location, and the watchlist with fire (◆), quake (○ ● ◉) and alert (⚠) marks](docs/img/dashboard.png)

![A breaking event: the tape hands over to the takeover — read aloud over the radio — and `w` opens the window on its category, the event as row 001](docs/img/breaking.gif)

![The Severe Weather / Disaster Events window, category by category: Emergency Orders, Warnings, Watches, Advisories, Special Weather Statements, Disasters, Marine and Forecasts — each in its own tint, with DETECTION, DECLARED and EXPIRES](docs/img/severe.gif)

![The Alert Details modal paging through a location's alerts: a Coastal Flood Advisory then a High Surf Advisory for Vista, CA, each in full](docs/img/alert-details.gif)

![The radio goes quiet and says so: the relay stopped producing audible audio, so Watchpost names the problem in plain words and offers the next-best relay, an alternate, or a read of its own report — and takes the last of those itself if nobody is at the keyboard](docs/img/relay-fault.png)

![The radio on air in Synth mode: the station lead, then the forecast read line by line in the marquee band, the visualizer inside it](docs/img/radio.gif)

![The Settings window, shown as one window before Settings had tabs: the default location, the NASA FIRMS key, theme, units, the radio's clock and the Alert Notification Preference (all severe events, or within N miles of the default location) in one column, beside the alert tones, the radio's correspondents and RELAY REPLAY](docs/img/setup.png)

![Settings' theme picker cycling twelve of the thirteen built-in palettes live — Watchpost Light, Catppuccin, Everforest, Gruvbox, High Contrast, Kanagawa, Monochrome, Nord, Osaka Jade, Solarized Night, Synthwave '84, Tokyo Night — the whole frame repainting on each; add your own as a JSON file](docs/img/themes.gif)

![Location Details for Oceanside, CA: currently, today, the forecast, MARINE with the buoy and the tide, the FIRE section with the named incidents in reach, the SEISMIC section with the week's quakes, and the alert in full](docs/img/details-fire.png)

![Watchpost Status: uptime and version, every endpoint's health and request counters, the pipelines, and the issues with what failed and whose fault it looks like](docs/img/status.png)

![The Broadcaster console: the station banner, the UP NEXT card beside the alert takeover slot, the scheduled line-up of location reports by distance, and the location pool with each place's weather](docs/img/broadcaster.png)

## Get it running

The one-line install at the top of this page covers macOS and Linux (Intel or Apple silicon / amd64 or
arm64). It downloads the right build for your machine, checks it against the release's published checksums,
puts it in `~/.local/bin` (or `/usr/local/bin` when that is the better place) and tells you the one
thing left to do, if any. Windows: download `watchpost-windows-amd64.exe` from the
[Releases](https://github.com/branden-thompson/watchpost/releases) page. You can always install by
hand instead: download the binary and `checksums.txt`, verify, `chmod +x`, put it on your PATH.

You need a terminal with a UTF-8 locale and a font that has the block and arrow characters — any
modern terminal does (not the bare Linux console). The window wants at least 80 columns by 24 rows;
give it more and it uses all of it. On Linux the binary needs glibc (not Alpine/musl), and the radio voice
needs `libstdc++6` and a sound system (PulseAudio/PipeWire or ALSA).

![The same dashboard in three window sizes: the columns give way in a fixed order — the extended days, then the station columns, then tomorrow — so a small terminal still shows what matters](docs/img/responsive.gif)

Then:

```sh
watchpost
```

On the first run the Settings window opens over the dashboard on its Data tab, which asks three things
(and holds the HISTORY rows below them):
the default location (start typing a city or ZIP; the list narrows as you type), an optional NASA
FIRMS key for satellite fire detections minutes old (leave it empty — the built-in fire sources need
no key), and whether the radio should announce every severe event nationwide or only those within a
distance of the default location. `↑↓` move between the questions and `tab` between the window's tabs;
`enter` saves, and on the first run `esc` keeps a location chosen too. Press `s` to come back to it any time.

**Your correspondents.** Settings' *Watchpost Radio — Correspondents* group gives the station a cast: a
row for each thing you hear — the alerts and takeovers, the location report, the marine report, the fires,
the quakes — and a voice for each. A row you have not set names the voice it inherits, so every row says
who will actually speak, and `p` previews the focused one. When correspondents change mid-broadcast they hand over by name
— *"This is Rishi, taking over for Samantha."* Press `V` to jump straight to that group.

The voices themselves need nothing on macOS — the correspondents are the system's own. On Linux and
Windows the voice (Piper) installs itself the first time you tune in; picking one you have not used yet
downloads it (about 63 MB, verified) with progress shown in the player. A voice downloads the first time something
actually needs it, never at launch, and only one download runs at a time — so a config naming several
correspondents fetches them as each one is first heard, not all at once.

**Alert tones.** Every alert opens with a sound that says what KIND of alert is coming, before a word is
spoken: warnings and significant quakes share the loudest, and watches, advisories, special statements
and tropical/winter storms each have their own. Settings' *Alerts — Tone* group mutes any class you like,
and `M` opens Settings there so you can change them while the radio is talking. The words always
read: muting a class silences its tone, never its announcement.

**A marine report.** Coastal locations gain a spoken sea report between the forecast and the fire
report: the coastal-waters forecast, the nearest buoy, the tide in force, the next high and low, and the
tidal current.

![Location Details showing the MARINE section: how long ago the buoy reported, the conditions, the water temperature with the buoy and its distance, the swell and its period, the tide in force with the station that measured it, and the next high and next low](docs/img/maritime.png)

## Every day

| Key | Does |
|-----|------|
| `↑` `↓` | move between locations (your favourites, then RECENT / SEARCHED) |
| `enter` | the location in full: hourly, the week, marine and tides, fire, quakes, the alerts |
| `A` / `←` `→` | the focused location's alerts, one at a time |
| `w` | **Severe Weather / Disaster Events** — every active event, by category (`←` `→`), event (`↑` `↓`); `enter` opens the record, `space` reads it aloud, `esc` backs out |
| `g` | the **Map** of the focused location's region — radar, alert areas and the weather layers; `g` or `esc` closes it (its own keys are under [Map](#map)) |
| `l` | look up any city or ZIP — it joins the top of RECENT and stays there |
| `ctrl+a` / `shift+delete` | make the focused location a favourite (up to 10) / remove it |
| `space` `+` `-` | radio: play or pause the focused location · volume up (`=` too) and down |
| `r` `m` | Repeat: Off · One · Watchlist (each favourite in turn) · Mode: Synth (your forecast, read aloud) or Nearest Relay (the live station) |
| `v` `V` | the visualizer · your correspondents (opens Settings) |
| `M` | open Settings at the alert TONES, where each class can be muted (the words always read; the tape keeps scrolling) |
| `f` `c` | Fahrenheit / Celsius |
| `t` | the colour theme — thirteen built in, **Watchpost Light** for a light terminal |
| `s` `a` `S` `?` `q` | Settings · About and data credits · the status of every data source · help · quit (`ctrl+c` too) |
| `ctrl+d` | Diagnostics — including a test alert, marked as one everywhere (see the Broadcaster's keys) |
| `ctrl+b` / `B` · `ctrl+o` / `O` | the **Broadcaster** console for your station · back to the Observer (refused while the station is ON AIR — go to STANDBY first) |

(`ctrl+s` also opens the severe window — unless your shell or tmux has it reserved for flow control,
which is why `w` is the key to remember.)

![The Help window: every key, grouped — navigate, radio, watchlist, display, ticker, app — in two columns when the terminal is wide enough](docs/img/help.png)

## Severe events

`w` opens the Severe Weather / Disaster Events window: every active event in eight categories —
Emergency · Warnings · Watches · Advisories · Spec. Statements · Disasters · Marine · Forecasts —
each painting the window in its own colour. **Emergency** is where an evacuation order lands, and it
leads the window. It combines the national feeds (USGS significant quakes, NHC tropical cyclones,
the NWS severe-warning feed) with the alerts of every place on your watchlist, one row per event; an
alert a newer message from the same office has replaced is dropped everywhere it would show. Each row
tells you the EVENT, its LOCATION, how it was **detected** (a warning's own source line — Radar
Indicated, Spotter Reported, Law Enforcement — or the alert's certainty; a quake's review status),
when it was **declared** (the time it was issued; an alert that starts later says so in its record)
and when it **expires**. `enter` opens the full record; `space` has the correspondent read it over
the radio; `esc` backs out; `esc` `esc` closes. Open the window within ten minutes of a breaking event
and it lands on that event's category. A source that is down is named on the category line ("NHC
unavailable") — never a silently empty list.

![space reads the focused event: the player's head names it (EVENT · Severe Thunderstorm Warning · Lewis and Clark, MT), the notification report scrolls through the marquee, and the row wears the ▶](docs/img/event-read.png)

## Map

`g` opens the map of the focused location's region, and `g` or `esc` closes it. Its weather modes never
show more than one region: the contiguous US, Alaska, Hawaii, the US Caribbean, American Samoa, or Guam
and the Northern Marianas. A place outside all of them gets a sentence saying so, and no weather map;
the Propagation mode, below, opens there, since it draws the whole world.

**What it shows.** A basemap with the alert areas in view, coloured by severity. On top of that, the
map runs in one of three modes:

- **Radar mode** (the default) plays the last two hours of radar as a loop. It can add the hours ahead
  from the HRRR model.
- **Forecast mode** (`R` switches) steps through now and the days ahead.
- **Propagation mode** (`P`) draws HF radio conditions over the whole world: the highest usable
  frequency over 3,000 km (MUF(3000)) or the F2 layer's critical frequency (foF2), from NOAA's GloTEC
  and GIRO's ionosondes over a climatology (go-ionomaps). Beside the map: the bands usable near the
  place and on the path to each continent, and to a place found with `/`; your frequency's reach (`F`),
  with its skip zone and the limit that stops it; the hours ahead, each labelled typical; and the
  words for every answer. `B` opens the chart of the bands now and through a typical day. The answers
  are for a 100 W voice circuit with simple antennas.

Real data, 0.19.0.

![Radar mode over the contiguous US, the loop playing: MRMS's observed frames at 08:39, 09:04 and 09:29, the newest at 09:49, then HRRR's forecast for 10:30, the badge changing from MRMS to HRRR; the timeline runs from 07:54 observed to 12:45 forecast, the rain moving over the West, the southern Plains and Iowa](docs/img/map-radar.gif)

![Zoomed to 500 km: the same frame over California, Nevada and Arizona, from San Francisco to the Gulf of California](docs/img/map-radar-west.png)

![Propagation mode over North America: MUF(3000) in bands from 7 MHz over the night-side Pacific to 28 MHz over the Caribbean, the terminator dotted down the west coast; beneath the map, the band key, the sources (SWPC, PyIRI, IGRF-14, GIRO), when the field was computed and how old its data is, and the answer near Oro Valley, AZ: foF2 5.9 MHz, MUF(3000) 21.7 MHz, 160 m to 60 m within about 400 km, and 15 m the highest band open to North America](docs/img/propagation-muf.png)

![Zoomed to 500 km over California, Nevada and Arizona: MUF(3000) from 14 to 24.89 MHz, each contour labelled with its band edge, and the answer for the map's centre at 37.0°N 117.5°W: MUF(3000) 18.3 MHz, 160 m and 80 m within about 400 km, 15 m to North America](docs/img/propagation-muf-west.png)

![MUF(3000) across the Atlantic at 5000 km: 28 MHz over the daylit ocean, the Americas and Africa, lower beyond the terminator on each side, over Europe and over the Gulf of Alaska; the answer for the map's centre at 40.5°N 54.0°W: MUF(3000) 25.1 MHz, 160 m to 40 m within about 400 km](docs/img/propagation-muf-atlantic.png)

![The foF2 layer across the Pacific and North America, 180° in view: the North Pacific's night under 3.5 MHz, rising across North America to 7 MHz and to 10.1 MHz over South America's day; the answer for the map's centre at 40.5°N 110.5°W: foF2 7.3 MHz, MUF(3000) 25.1 MHz, 160 m to 40 m within about 400 km, and 15 m to North America](docs/img/propagation-fof2-pacific.png)

![The foF2 layer (`L`) across the Atlantic: the daylit side over Africa and the Atlantic at the 30 m band's 10.1 MHz, Asia's night side far lower; the answer near Osuna, Spain: foF2 9.0 MHz, MUF(3000) 31.0 MHz, 160 m to 40 m within about 400 km, and 15 m to Europe](docs/img/propagation-fof2-atlantic.png)

![foF2 from the Atlantic to the western Pacific, centred at 40.5°N 58.5°E: Africa and the Atlantic in the day at 10.1 MHz, Europe and Asia in the night at 3.5 MHz and below; the answer there: foF2 2.9 MHz, MUF(3000) 8.6 MHz, and only 160 m within about 400 km](docs/img/propagation-fof2-asia.png)

The layers are temperature, feels-like, wind, rain and snow, UV, air quality, waves, fire, earthquakes,
buoys and tides. Switch them in the Overlays menu (`O`) or in Settings. Out of the box the radar, alert
areas, fire, earthquakes, and rain and snow are on, and the rest are off. A badge above the map names
each layer drawn and its source.

![The Overlays menu (`O`) over the radar: one shaded overlay at a time (temperature, UV index, air quality or radio propagation); the data points (wind, waves, buoys, tides), the hazards (quakes, fire, hotspots) and the alert areas by kind, each group switched as a whole; and the map's detail (borders, lakes, rivers, place names, major roads, rail, parks, day and night), with the zoom at which rail and parks appear](docs/img/map-overlays.png)

The **Description** box (`A`) describes the map in words. It says which alerts cover the place, which
come near it, and every other alert in view, most severe first; then what each layer drawn shows there -
the temperature, the radar and which way its heavier rain moves, the nearest quake or fire - in the
Overlays menu's order. The description can also replace the picture, where the loop's line, the status
and the region beyond an edge are said as text too, or be switched off (Settings, *Description*).

| Key (map open) | Does |
|-----|------|
| `↑` `↓` `←` `→` | pan; at a region's edge a chip names the next region, and a second press crosses to it |
| `+` `=` / `-` | zoom in / out |
| `[` `]` | the previous / next location on your list |
| `1`–`6` | jump to a region: Continental US, Alaska, Hawaii, US Caribbean, American Samoa, Guam & N. Marianas |
| `R` | Radar mode on / off (off is Forecast mode) |
| `space` | play / stop the loop, or the forecast's steps |
| `shift+←` `shift+→` · `n` | step back / on · back to now |
| `<` `>` | Forecast mode: the days' highs or lows |
| `A` · `O` | the Description box · the Overlays menu (`↑` `↓` move, `←` `→` change a choice, `space` switches, `esc` closes it; these keys inside the menu are fixed) |
| `P` | the Propagation mode on / off |
| `L` · `U` · `B` · `F` · `/` | Propagation mode: the layer (MUF or foF2) · refresh now · the bands chart · your frequency · find a place anywhere |
| `↑` `↓` (the bands chart open) | the chart's previous / next target, in the chart's own scope (Help shows them beside Pan) |
| `PgUp` `PgDn` | scroll the window when it is longer than the screen (in the bands chart window, fixed) |

While the map is open these keys are the map's. Any other key works as it does on the dashboard. Each
command is a keymap action, so `[keys]` in `config.toml` can rebind it by the action's name; the keys
inside a window over the map (the Overlays menu, find, your frequency, the acknowledgement, and the
bands chart's `esc`, `PgUp` and `PgDn`) are fixed. The map's action names begin
`map.` (`map.pan.left`, `map.zoom.in`, `map.propagation`, …) and the bands chart's are `chart.prev` and
`chart.next`.

**Settings, Maps and Map Layers tabs** (`s`, then `tab` to *Maps*; each tab is one column):

- **MAP:** maps on or off; where the description goes; the scale the map opens at (State, County or
  Region); the distance that counts as nearby; the radar source (MRMS, or IEM for the lower 48); the
  hours of radar ahead; which earthquakes (a USGS feed); the temperature source (NDFD or Open-Meteo);
  how dense the rain is from day 4; how many cities show UV; and for the Propagation mode, the
  near-vertical radius (*NVIS radius*), the receiver's noise (*RX noise*), how often it refreshes
  (*HF refresh*: Hourly by default, Every 10 min, or On demand), what it draws while no station readings are held (*No readings*), whether GIRO's
  stations are asked at all (*HF stations*), the map's *Colours* (automatic, or a depth chosen; none
  under the Monochrome theme while automatic), and the *Playback speed* of the radar's loop and the
  forecast's steps (1000 to 200 ms a frame, 500 by default; the two fastest say they pass the flash limit).
- **MAP - LAYERS** (on *Map Layers*): each layer on or off.
- **MAP - DETAIL** (on *Map Layers*): the basemap's detail (borders, lakes, rivers, place names, major roads, rail and
  parks), *Day / night* (the night side shaded and its edge dotted; always drawn in the Propagation
  mode) and *Map data*, which clears what the map keeps on disk.

The foot of the tab warns when a choice costs a lot: when Open-Meteo is chosen, because it bills per
location, and when the layers switched on would fetch more than 3 MB or 25 requests in one refresh. It
also states the HF refresh's cost on the wire and GIRO's terms beside the rows they concern.

**A font without braille.** The picture is drawn in braille characters. If your terminal's font has
none, the map shows empty boxes. Run `watchpost --ascii` and the window gives the map's description
in words in place of the picture.

The window needs room for a map 69 columns by 12 rows. In a smaller terminal it says what size it
needs, then gives the description.

**What the map contacts.** Nothing is fetched for the map until you press `g`, and nothing for the
Propagation mode until you open it. The Status window (`S`)
lists every host the app contacts, grouped by what it serves - common data, weather, adverse events,
map drawing - each named by its source's badge, with whether it is answering. What each map host
is sent:

| Host | For | Sent |
|---|---|---|
| `tiles.openfreemap.org` | basemap | the tiles in view |
| `api.weather.gov` | alert areas | the states, marine areas and alert zones in view |
| `opengeo.ncep.noaa.gov` (MRMS), `mesonet.agron.iastate.edu` (IEM) | radar, radar ahead | fixed boxes, never the view |
| `graphical.weather.gov` (NDFD), `api.open-meteo.com`, `marine-api.open-meteo.com` | temperature, feels-like, wind, UV, rain and snow, waves | points on fixed boxes, never the view |
| `services3.arcgis.com` (NIFC WFIGS), `www.ospo.noaa.gov` (HMS) | fire | fixed boxes; HMS's national file |
| `files.airnowtech.org` (AirNow) | air quality | nothing: national files |
| `data.epa.gov` (EPA) | UV | the names of the largest cities in view |
| `www.ndbc.noaa.gov`, `api.tidesandcurrents.noaa.gov` | buoys, tides | nothing for buoys (a national file); the tide stations in view |
| `earthquake.usgs.gov` | earthquakes | nothing: the national feed chosen in Settings |
| `services.swpc.noaa.gov` (NOAA SWPC) | Propagation mode | nothing: GloTEC's newest grid, the daily solar indices, D-RAP and the space-weather scales: hourly by default, at most every ten minutes |
| `lgdc.uml.edu` (GIRO) | Propagation mode, unless *HF stations* is off | the stations' codes and a time window, at most one burst an hour; GIRO records the address it is asked from, and its data is for non-commercial use |

**The history recorder runs whatever the maps setting.** While watchpost runs, in any mode, it records
the station's region every hour: NDFD's forecast for the region, AirNow's national file and the USGS
feed. It also records the region the map last showed, the cities the map read UV for, and - for the
places you watch - the NWS's observations and alerts, the buoys, the tide stations, and the fire and
earthquake feeds. The map uses the record to draw past hours when a source does not answer. Settings'
*Data* tab sets how long the record is kept, shows its size, and clears it; *Clear map data* also
clears the cities the map read. When several copies of watchpost run, each hour is fetched only once.
The record is kept in `~/.local/share/watchpost/weather/history` (under `$XDG_DATA_HOME` when it is set);
Open-Meteo's spent-quota mark (`quota.json`), the sea points Open-Meteo Marine has no answer for
(`marine-land.json`) and GIRO's throttle across restarts (`propagation-throttle.json`: times, NOAA's
solar flux mean, the stations' codes and the rotation's place, never a GIRO reading) are in `~/.local/state/watchpost` (under `$XDG_STATE_HOME`).

## Radio

`space` tunes the focused location. **Synth** is a broadcast the correspondent composes for that place,
in the order NOAA Weather Radio uses: the notice and the station lead, current conditions, active
alerts, the forecast office's products, then — when there is something to say — the Marine report on
the coast, the Fire and Hotspot report and the Seismic Activity report, and the sign-off.
**Nearest Relay** (`m`) plays the real transmitter, streamed by the community relays. `r` cycles
Repeat: Off · One · Watchlist; `v` puts the visualizer inside the marquee. A **breaking event**
always speaks first: the broadcast dips, the attention tone sounds, the event is read; a `space` read
in progress pauses for it and carries on afterwards; the broadcast comes back up when nothing else
is waiting.

![Nearest Relay: the live transmitter streamed — KIG78 Coachella, CA on 162.400 MHz, 81 miles away, LIVE RADIO across the band](docs/img/relay.png)


## Broadcaster

`ctrl+b` (or `B`) opens the **Broadcaster** console: the same radio, run as a *station* rather than
listened to as a place. You set a **transmitter** — where the station broadcasts from — and a **service
radius**, and the console keeps a **line-up**: a main track of location reports for the places inside
the radius, in rotation, and a priority track for alerts, which always drains first. The station is
**STOPPED** until you start it, then **STANDBY** or **ON AIR**; the state is written in words as well as colour, and ON AIR means the
programme is going to the audio out of this machine — Watchpost does not observe a real transmitter.
Every card shows where its words came from and when its data last arrived; you can promote, demote and
drop cards, cut the main track over to a live relay on the **bed**, and nothing is ever shown as taken
unless the schedule took it. Your tower's position stays on this machine, in `config.toml`, and is
never written to a debug dump — the opt-in radio diagnostic names places by their labels, never by
coordinate — and goes to no one but the National Weather Service, in the same forecast request every
place on your watchlist makes. A listener hears location reports in rotation, alerts taking over
the moment they arrive, and the live relay underneath when the bed is on. `ctrl+o` (or `O`) returns
to the Observer, and is refused while the station is ON AIR.

![The Broadcaster console on STANDBY: the station banner with the transmitter, its position, the service radius and the gain; LIVE NOW and RELAY BED rows both idle; the UP NEXT card for Oceanside with its read manifest — the NWS forecast, the marine report, the fire report — beside an empty ALERT TAKEOVER slot; the SCHEDULED LINE-UP of fourteen location reports by distance, and the LOCATION POOL beneath with each place's weather station, distance, population, today and tomorrow](docs/img/broadcaster.png)

![ON AIR: the banner turns red and says in words that audio is leaving this program and that Watchpost cannot verify a transmitter is carrying it; LIVE NOW carries the Oceanside report, and the card window shows it READING with management locked while it can still be taken over by an alert — the full read below is the words going to air](docs/img/broadcaster-on-air.png)

![The Line-Up Request window: a location, the reports to include — NWS forecast, marine, fire and hotspot, seismic — and where the card lands: PRIORITIZE to UP NEXT, or a numbered line-up slot](docs/img/broadcaster-request.png)

![Managing a slot: the Carlsbad card's window with Change Position open — move it to any position from 2 to 15 and everything below shifts down — and the keys to close, scroll, change position or drop it from the line-up](docs/img/broadcaster-manage.png)

![The console's own Settings: the station's transmitter (following the default location until you set one) with the sentence that its position never leaves this machine, and its service radius from 2 to 100 miles, shown as one window before Settings had tabs, above the theme, units, clock, alert tones and correspondents the console shares with the Observer](docs/img/broadcaster-settings.png)

| Key | Does |
|-----|------|
| `shift+enter` | **ON AIR / STANDBY** — the station toggle (ignored while a window is open) |
| `↑` `↓` / `enter` | scroll the running order · open the slot: the card in full; inside it `P` moves the card to a position and `k` drops it from the line-up |
| `0`-`9` / `A` | open a card by its handle (the first ten; the running order scrolls to the rest) / the takeover's card |
| `r` | **Line-Up Request** — ask for a place inside the radius, by name |
| `l` | look up any city or ZIP |
| `g` | the station's own map: centred on the transmitter, the service radius drawn in red in every mode; `P` its Propagation mode, the box over the map answering for the map's centre from the station |
| `b` / `shift+←` `shift+→` / `space` | cut the main track over to the **bed** (the live relay) / previous and next relay / play or pause the bed's relay |
| `+` `=` `-` | gain up and down — one level, mirrored with the Observer's volume |
| `ctrl+d` | Diagnostics — **send a test alert** to check your station's alerting end to end, as a radio station tests its own: it asks ARE YOU SURE?, reads "This is a test of the Watchpost alert events system" before and after, is marked TEST EVENT on the ticker and in the severe window, and is gone in two minutes |
| `s` `a` `S` `?` `q` | Settings · About · the status of every data source · help · quit |
| `ctrl+o` / `O` | back to the Observer (refused while the station is ON AIR — go to STANDBY first) |

## Quakes

Every location watches for earthquakes the way it watches for alerts: a row wears a violet mark for
the strongest quake in reach — `○` below feeling, `●` felt (M 3.5 and up), `◉` significant (M 5.0 and
up) — and the location's details have a SEISMIC section listing the week's quakes with magnitude,
distance, bearing, depth and age. "In reach" scales with strength: a small tremor counts within 3
miles, a great quake within 1 000, over a seven-day lookback. The radio's Seismic Activity report reads
the same list. Source: the USGS real-time feed, no key.

## Fire

Every location watches for wildfire the way it watches for alerts: a row wears an orange `◆` with a
count (named incidents nearby, or 1 for unnamed hotspots; bold when a hotspot is burning hard) and the
location's details have a FIRE section — satellite hotspots inside a 25 km ring (bearing, distance,
strength, satellite, age), named incidents within 50 km (acres, % contained) and the Red Flag / Fire
Weather alert when one is active. Two sources need no key: NOAA's Hazard Mapping System
(analyst-curated satellite detections, refreshed every 10 minutes) and NIFC's incident list.

**NASA FIRMS (optional, free key).** FIRMS adds detections minutes old, straight from the satellites,
before an analyst has looked at them. Get a MAP_KEY at
<https://firms.modaps.eosdis.nasa.gov/api/map_key/> (it arrives by email at once), press `s`, `↓` to
the key line on the Data tab and paste it — it is masked, `ctrl+r` shows it, and the window tells you whether FIRMS
accepts it. The key takes effect at once and only ever travels to NASA's FIRMS servers; without one,
FIRMS simply reads `off` in the status window and the other two sources carry the default.

## Themes and looks

`t` opens Settings at the theme picker: Watchpost, Watchpost Light (for a light terminal), High Contrast,
Monochrome and nine more, applied live and remembered. Every colour pair the themes paint TEXT with is held to
the WCAG AA contrast level, in every theme, by a gate that fails the build. The tokens outside
it are listed, each with its reason, in `platform/render/aa_completeness_test.go`: the radio ground is
the terminal's own default with no colour to measure, the key chips carry foreground and background
together, the title gradient is large display text held to 3:1, the visualizer bars are decorative and
repeat what the play mark already says (F-57), and the map's source badges choose black or white words
for each ground and are measured by their own test. `watchpost --ascii` draws every mark with plain characters
(`>` pointer, `*` playing, `R` on repeat, `n*` fires, `n!` alerts, `.`/`o`/`O` quakes, `+ - |` box
rules, arrow keys named in words) and spells out headers a screen reader would read letter by letter,
for terminals or screen readers that mishandle the glyphs. It covers the marks, the box rules, the
legend and those headers — **not** the weather text itself, which is the forecast offices' words and
is printed as they wrote them; punctuation inside an alert's own title travels with it. With
`NO_COLOR` set, every state still reads in text — the meaning never rides on colour alone. The
terminal's cursor stands on whatever has focus — the focused row, a field being typed into, a window's
first words, the map's words — without blinking, its cell lightly tinted with the colour drawn there
while the terminal has focus, so a screen reader that follows the cursor follows the app; Settings is one
column a tab, and *Reduce motion* stills everything that moves on its own.

![Watchpost Light: the dashboard with Location Details open, then the severe window — every ground light, every colour pair checked for contrast](docs/img/light.gif)

## Good to know

**Not a substitute for official warnings.** Everything here is fetched on a schedule and can lag;
for life safety use NOAA Weather Radio and Wireless Emergency Alerts. Weather coverage is US-only (the
National Weather Service); places outside the US resolve but carry no weather data yet. The
Propagation mode alone covers the whole world.

**Data and credits.** Watchpost reads public sources and shows their credits in the About window
(`a`), a group a provider, each source once: NOAA - the National Weather Service, NDBC buoys, CO-OPS
tides and currents, HMS fire detections, NHC storms, the NWR transmitter list, MRMS radar, HRRR radar
ahead and NDFD forecasts (public domain); NASA FIRMS active fires (<https://earthdata.nasa.gov/firms>,
credited to LANCE FIRMS); NIFC WFIGS incidents; the NWR audio relays of wxradio.org and weatherUSA
(community relays - relayed audio lags and is not for life-safety use); U.S. EPA AirNow (preliminary
data, not fully verified) and EPA Envirofacts UV; the USGS earthquake feed; the Iowa Environmental
Mesonet's radar; Open-Meteo's geocoding and forecasts and GeoNames' places (CC BY 4.0,
<https://creativecommons.org/licenses/by/4.0/>; Open-Meteo's grids are interpolated); OpenFreeMap's
basemap (© OpenMapTiles, © OpenStreetMap contributors, ODbL); for the Propagation mode, NOAA SWPC's
GloTEC, D-RAP and solar indices (public domain), the Lowell GIRO Data Center's ionosonde stations
(CC BY-NC-SA 4.0, non-commercial use only; Reinisch & Galkin 2011) and each station's data provider, as
GIRO lists them, the PyIRI ionosphere climatology
(MIT, ported), IGRF-14's magnetic coordinates, ITUHFProp's P.533 absorption factors and ITU-R P.372's
noise levels; and the Piper voices (rhasspy/piper-voices, MIT). Watchpost is not affiliated with NOAA, NIFC, the USGS, the EPA or NASA.

**What it talks to, and when.** Watchpost fetches only from the providers above, on the schedule the
dashboard shows, and sends each only what its answer needs: the places you watch, for the station, and
what is in view, for the map (the Map section's table says which host is sent what). One further connection is available and
is **off unless you turn it on**: `update_check = true` asks `api.github.com`, **once at startup**, whether a
newer release has been published. It is a plain GET — no version, no identifier, nothing about your
machine — and the answer is compared locally; the `S` window shows the result. Left off, the app never
contacts GitHub at all.

**Where things live.** Your settings are in `~/.config/watchpost/config.toml` (written so only you can
read it). **Settings rewrites that file when it saves: keys it does not know are kept, but hand-written
comments are dropped.** If you keep notes in there, keep a copy — a comment-preserving writer is a
later job, not this release's. The download cache and the voice live under `~/.cache/watchpost/` (`~/Library/Caches/watchpost/`
on macOS) and are safe to delete at any time.

## For tinkerers

Everything below is optional — the app needs none of it.

**Thresholds** (`config.toml`; the defaults shown):

```toml
[fire]
radius_km          = 25   # hotspot ring around each location
incident_radius_km = 50   # named-incident ring
min_frp_mw         = 5    # hotspots below this fire radiative power are noise
bold_frp_mw        = 50   # at or above this the mark and the strength read bold
min_confidence     = "nominal"   # low | nominal | high — FIRMS points; HMS points are analyst-curated and always pass

[providers.firms]
key = "your-32-character-map-key"   # or paste it in Settings
```

**Display and behaviour** (`config.toml`; every one of these is also a row in Settings):

```toml
units         = "imperial"   # imperial (°F/mi) | metric (°C/km)
clock         = "12h"        # 12h | 24h | mil — how times are written AND spoken
update_check  = false        # true asks GitHub ONCE at startup whether a newer release exists
```

**The Propagation mode, the map's colours and its playback** (`config.toml`; each is a row on the Maps tab):

```toml
map_propagation_refresh     = ""   # "" hourly | "every-10-min" each new GloTEC grid | "on-demand" the refresh key alone
map_propagation_radius_km   = 0    # 0 is 400 | 200 | 600: the near-vertical radius
map_propagation_noise       = ""   # "" residential | "city" | "rural" | "quiet-rural"
map_propagation_no_readings = ""   # "" GloTEC as is | "corrected" by the typical offset
map_propagation_stations    = ""   # "" ask GIRO | "none" NOAA and the climatology alone
map_colour_depth            = ""   # "" automatic | "truecolor" | "256" | "16" | "none"
map_playback_ms             = 0    # 0 is 500 | 1000 | 750 | 400 | 300 | 200: ms a frame
```

**Reduce motion** (Settings, *Watchpost UI*; `reduce_motion = true` in `config.toml`) stills everything
that moves on its own: the map's loops and the forecast do not play, the ticker shows one item at a time,
the visualiser's bars are not drawn, the loading dots and the radio line hold still, and a pressed key's
chip stays marked until the next key rather than blinking.

**The radio's own keys** (`[radio]`). Most are Settings rows, so you never have to write them by
hand — **four are not, deliberately**; see below the block.

```toml
[radio]
mode = "synth"            # synth (the correspondent reads) | relay (a live NOAA stream)
cast = ""                 # "" one voice reads everything | "cast" each role has its own

[radio.voices.alerts]     # one table per role: alerts, breaking, severe_read, standard,
macos = "Samantha"        # weather, maritime, fire, seismic, station. A role you leave out
piper = "en_US-amy"       # inherits from the level above it, so setting `alerts` alone is fine.

[radio.tones]
mode  = ""                # "" every class sounds | "mute" silence the classes below
muted = ["warning"]       # class keys; EMPTY under mute means every class
```

A word outside its list — `mode`, `cast` or the tones' `mode` — stops Watchpost at start, and the error
names the key and the words it takes.

**The station's own keys** (`[broadcaster]`; the transmitter and the service radius are rows in the console's Settings, the bed radius is config-only):

```toml
[broadcaster]
service_radius_mi = 25    # how far the line-up reaches, 2–100; the pool footer says how many places are in reach
bed_radius_mi     = 100   # how far the bed looks for a relay, 25–150 — wider than the service area because relays are sparse

```

`[broadcaster.transmitter]` is where the station broadcasts from, with the same fields as the default
location — `label`, `tag`, `zip`, `lat`, `lon`, `tz`. Set it from the console's Settings rather than by
hand: a table without `lat` and `lon` is ignored, and the station follows the default location.

The transmitter and the default location are two settings because they are two jobs: the default
location is where the listener lives, the transmitter is where the station broadcasts from. They may
be the same place, and on an existing install they start that way.

**Four voice roles are config-only, on purpose.** Settings has a row for the five a listener picks
between — *Alerts / Takeovers*, *Location Report*, *Marine Report*, *Fire/Hotspots*, *Seismic
Reports* — and **`breaking`, `severe_read`, `standard` and `station` have no row**. They are set by
hand or not at all, and each inherits from the level above it if you leave it out, so the app is
fully usable without ever naming one. They stay out of the window because a picker for every role
was tried and rejected: fine-grained controls for the five that get chosen, rather than nine rows
where four are almost always inherited. Write them the same way as the block above —
`[radio.voices.station]`, and so on.

**`[M]` silences tones, never words.** Muting a class stops its attention tone; the alert is still
read aloud. There is no setting that stops the words — that is deliberate.

`[seismic]` holds the earthquake rule — the magnitude → radius bands, the lookback in days and the
USGS event types — with the same shape as the defaults in the app.

**Your own theme.** Drop a JSON file of colour tokens in `~/.config/watchpost/themes/<name>.json`;
it appears in the picker. Every colour has a token, the tables' included (`table.muted`, `table.name`).

**What the correspondent says.** Every report script is a text file, not code:
`domains/radio/script/scripts/<report>/<part>.txt` (Go text/template; each file's first line names its
data), plus `scripts/global/head.txt` and `tail.txt`, which any report inherits when it has none of its
own. Today: `weather-radio/` (the broadcast's lead, conditions, alerts, sign-off), `fire-report/`,
`seismic-report/` and `marine-report/`, `event-report/` (the `space` read), `breaking/` (the takeover),
`handover/` (one correspondent passing to another), `test-alert/` (the diagnostics window's injected
test event) and `voice-preview/`. There is also
`transition/`, written and pinned but **not yet on air** — it is the line between a takeover and the
programme resuming, and it arrives with the wiring in a later release.
A new part is spoken only where the code asks for it by name ([`docs/extending.md`](docs/extending.md), Walkthrough 7).
To re-word a phrase, put the same `<report>/<part>.txt` under `~/.config/watchpost/scripts/`; it
replaces that phrase alone. How the correspondent *pronounces* things is data too:
`domains/radio/pronounce/rules/<table>.txt` — `zones` (PDT → "Pacific Daylight Time"), `states`,
`states-ambiguous` (the codes that are also words), `abbreviations`, `words` (voice-only spellings) — one
`KEY<TAB>spoken form` per line (a bare `KEY` for a set).

**One-shot and scripting.** `watchpost report "El Cajon, CA"` prints the report as text; `--json` gives
the same as JSON (schema `1.1.0-rc`; a release candidate may still change shape — `watchpost schema` prints it; the checked-in
copy is `pkg/schema/`). Exit codes: `0` ok · `1` no usable data or bad arguments · `2` a provider is
degraded (an unkeyed `off` FIRMS does not count). `watchpost completion bash|zsh|fish|powershell`
installs shell completion.

**Diagnostics.** `WATCHPOST_DEBUG_TIMING=1` prints launch→full-view time on exit.
`WATCHPOST_DEBUG_PPROF=1` serves pprof on `127.0.0.1:6060` (or `WATCHPOST_DEBUG_PPROF_ADDR`), plus
`/debug/counters` (live request, publish and memory counters as JSON) and `/debug/dump` (**POST** —
it writes a profile set to disk, so a GET is refused). Every route answers only a request addressed to
`127.0.0.1:<port>` or `localhost:<port>` that carries no `Origin` header, so a web page cannot reach it. The `S` window shows the request counters per host since launch and the severe index
against its 500-row cap. A running dashboard writes a diagnostic dump — heap, allocs, goroutine and
threadcreate profiles with `counters.json` — under the cache directory's `profiles/` on
`kill -USR1 <pid>` (macOS/Linux; on Windows use `curl -X POST .../debug/dump`); dumps are at least a minute apart and
the newest twelve are kept. `watchpost report <loc> --verbose` appends one request-counter line per
host, then the cast and tone answers the `S` window gives. `WATCHPOST_DEBUG_RADIO=1` writes one line per radio engine state change, one per
synthesized segment as it reaches the air, one when a cycle ends (the voice's error, if that is why),
and one when a read is ended for not finishing — the first thing to send when a relay "plays nothing"
or a broadcast ends before its sign-off. It lands at `<cache>/watchpost/debug/radio.log`, mode 0600,
rotated once past 8 MiB. **The variable names the LOG, not a path**: set it to a lower-case name
(`WATCHPOST_DEBUG_RADIO=soak`) to keep a run's log beside the others, and anything that is not a name
falls back to `radio`.
`WATCHPOST_DEBUG_MAPFRAMES=<file>` appends one JSON record per map frame drawn to that file (mode 0600),
and `WATCHPOST_DEBUG_MAPFRAMES_TEXT=1` keeps each frame's text in it too.
`WATCHPOST_WATCHLIST_DWELL=<duration>` (Go's form, `90s`, `10m`) sets how long the watchlist's relay
rotation stays on each place; the default is five minutes, and a value that does not parse is ignored
and logged under `WATCHPOST_DEBUG_RADIO`. `WATCHPOST_MAINTRACK=dark` composes the console's main-track
cards and publishes them without putting them on the air, for comparing the schedule with the live
rotation; any other value, and the default, is off (F-158).

## Building from source

**1. What you need.** Go 1.26.11 or newer (`go.mod`). Below it the standard library carries a
vulnerability watchpost's code reaches, GO-2026-6859 the latest (0.19.6 D-12), and `make vuln-floor`
checks the floor under its own toolchain. CI and the releases build with 1.27.4, and `make verify` needs
that go run from the module cache: gcprobe's tree tests, in `make race`, refuse any other go, a system
1.27.4 included (0.19.6 D-75). `make toolchain` fetches it and prints the line to export (0.19.6 D-134).
You also need git, python3 and GNU make
3.82 or newer. macOS ships 3.81, so `brew install make` and put its `gnubin` first on your `PATH`
(`export PATH="$(brew --prefix)/opt/make/libexec/gnubin:$PATH"`). The first `make verify` needs the
network, to fetch the pinned golangci-lint and govulncheck. The terminal UI kit (`go-studs`, MIT, same
author) is carried in the tree under `third_party/go-studs`, with its LICENSE and NOTICE.md and its
import paths rewritten, so the tree builds anywhere with no private access.

**2. The inner loop.** Run `go test ./<package>` for what you are changing, and `make build` for the
binary (in `./dist`, its version stamped from `git describe`). `modes/tty/mapview` is the slowest
package: about five to eight minutes under `-race` on GitHub's runners, and up to eighteen on its Intel Mac.

**3. Before a pull request: `make verify`.**
- It runs every gate: fmt, vet, tidy, lint, the import and authoring rules, the watermark check,
  vulnerabilities, race, the gates' own controls and the mutant check, over the mutants the change
  reaches (0.19.6 D-38). The fast gates run first (0.19.6 D-137). It runs from a clean clone, with
  `make toolchain`'s go first on the path.
- `make verify-full` judges the whole corpus, 1,071 mutants; CI and the release job run it.
- Its time depends on what the change reaches: 0.19.6's closing commits took 1,539 to
  5,811 s at a low priority on the developer's machine. `06_docs/verify-runs.md` has every run.
- **It appends a line to the tracked `06_docs/verify-runs.md`**, so the tree is changed afterwards.
  Commit that line with the change it verified, and never remove a FAILED one.
- **A second `make verify` while one runs is refused, not queued.** `make tree-free` says whether one
  is running.
- `make hooks` installs a pre-push hook that runs the tests reading the record, in seconds, from the
  tree, and refuses a push while a hosted run is in progress on the branch (0.19.6 D-118). It refuses
  to replace a hook already set up, and says how to keep both.

**4. A Markdown-only change: `make verify-docs`.** It runs every test that reads a document and the
document lints, in about two and a half minutes. It refuses a change that holds any file that is not
Markdown.

**The other targets.** `make release-matrix` builds every target, CGO off. `make install-test` runs
the installer end to end against a local server. `make quality-bench` is the soak and benchmark harness
in `scripts/quality/`. `make quality` is the phase-exit set: `ci-state`, which reads the hosted run on HEAD (0.19.6
D-118), and the Power-of-Ten gate `p10`, which
needs the out-of-tree `a2dh` CLI and its two local files, `.a2dh.yml` and `.a2dh-p10-exemptions.yml`.
Both are git-ignored, and the exemptions' rows are mirrored in `06_docs/p10-ledger.md`. It fails loud
without them rather than skipping, runs at every phase exit, and its result goes in the release's gate
roster (D-252). `06_docs/code-standards.md` lists its rules.

**Start here**, reading the code for the first time:
1. [`docs/architecture.md`](docs/architecture.md) — the program's shape as built: what feeds it, its
   layers, and a map of the packages. The [architecture atlas](06_docs/architecture-atlas.html)
   draws it with the as-built maps.
2. [`docs/where-things-happen.md`](docs/where-things-happen.md) — where each thing happens, and the
   vocabulary (the five roles, duck, burst, pool, lane and the rest).
3. [`docs/extending.md`](docs/extending.md) — how to add a detail row, a provider, a radio control, a
   report kind, a map layer, a Setting, a spoken phrase or a line on a Broadcaster card, site by
   site, with what fails when one is missed.
4. [`06_docs/code-standards.md`](06_docs/code-standards.md) — the rules, and which gate holds each.
5. Before touching the Broadcaster:
   [`06_docs/02_features/0.16.0-broadcaster-ui/00-REQUIRED-READING.md`](06_docs/02_features/0.16.0-broadcaster-ui/00-REQUIRED-READING.md),
   the rulings the code cannot tell you.

**The code standards are written down and machine-checked**, in
[`06_docs/code-standards.md`](06_docs/code-standards.md) — what comments are for, when a discard needs
a reason, how a doc comment binds to its declaration, and which gates hold what. Every check runs with
the Go toolchain alone: `make lint-authoring`, or `go run ./tools/authoring`. Each one also carries
`-self-test`, which proves the instrument can fail before anyone quotes a number from it — a checker
that reported nothing on any input would print a clean bill of health for ever.

## Licence

MIT — see `LICENSE`. Use it freely; keep the copyright and permission notice (attribution).
