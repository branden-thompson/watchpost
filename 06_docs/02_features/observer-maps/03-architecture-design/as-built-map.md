---
title: "0.18.0 Observer maps — AS BUILT: where the map lives"
date: 2026-09-25
phase: BUILD exit
sev: SEV-0
authority: HUM LEAD
status: "LIVE — Batches 1–138, drawn against go-tuiMaps v0.2.0; and 0.19.0 batches 1–83, against go-ionomaps v0.1.0 and go-tuiMaps v0.3.0, with 0.19.1 on go-tuiMaps v0.3.1 and 0.19.2 on v0.3.2; then 0.19.3 and 0.19.5. Each release's build log says what each batch moved."
---

# As built: where the map lives

**This page is kept in step with the code, batch by batch** (the build log, `04-development/build-log.md`,
says what each batch moved). The atlas draws from its diagrams (`go run ./tools/atlas`). It opens on
what the listener sees - the window, then Settings - and the parts follow (D-260). The map's keys
are in the parts diagram's keymap box, and in the README's *Map* section.

## What the window's body is

```mermaid
flowchart TB
  S{"selected place?"} -- "none" --> N["stated: no location is selected (FR-1.3)"]
  S -- "in no region" --> O["stated: outside every region, nothing wider drawn (FR-2.5)"]
  S -- "maps off in Settings" --> OFF["stated: maps are off, and where to turn them on (FR-1.6)"]
  S -- "in a region" --> A{"--ascii, or the description instead?"}
  A -- "yes" --> T["the description in place of the picture (FR-1.7)\n(under --ascii, first: the picture is braille and the remedy; outside --ascii Help says it, 0.19.0 F-191)\nthe Overlays menu, when open, drawn as text in its place (D-267)\nthen the picture's rows as text: the region beyond an edge, the status, the loop's line (0.19.0 AX-5)"]
  A -- "no" --> F{"a 69x12 map fits? (mapMinBody, the one owner)"}
  F -- "no" --> FL["stated: the size needed and the size present,\nthen the description (FR-1.4)"]
  F -- "yes" --> DS{"description with the picture?"}
  DS -- "yes (the default)" --> D1["the description in the Description box on the first rows (D-55 as D-63 keeps it; 0.19.0 D-365)"] --> M
  DS -- "off" --> M["the map, bound to the region (FR-2.1)\nthe window 85% of the terminal's width, from the top inset to the bottom one (0.19.0 D-194; U1-13's 80% before), never under what 69x12 needs\non the Broadcaster opened by g on the console, on the station (0.19.0 D-195)\nthe picture flush to the borders (U1-27)"]
  M --> BXS["the boxes over it: Description (A, D-63, 0.19.0 D-365) and MAP DETAILS / OVERLAYS (O, U2-39):\nthe warning; the tints a radio group (Temperature ← Actual/Feels like →, UV Index, Air Quality);\nData Points, Hazards (Fire ← All/Named/Hotspots →) and Alert Areas, each ← Enabled → over its boxes;\nthe detail preset (Minimal/Standard/All) over its switches (D-141 to D-146);\nevery choice the app's picker, [←] value [→], its chip blinking as pressed (D-147)"] --> BG["the badge row (D-131, D-133): a badge a layer drawn, LABEL [SRC], the Overlays menu's order\nthe full credits About's (D-148); what never changes about the data the Status window's (D-132)"]
  BG --> NT["the notes that come and go, only while one applies: a source that did not answer with its Setting, what a source lacks; an area not fully drawn is the diagnostics' alone, said once while it lasts (D-240)"]
  NT --> CW["the cost warning, when the overlays switched on would cost more than 3,000,000 bytes or 25 requests a refresh (FR-9.2, D-149)\ncounted over the overlays chosen alone: radar is the mode, not counted\none line, the HUM LEAD's words (D-133); the estimate under the timeline's right end"]
  CW --> ST["under the map (D-103, D-105): the colour row, with OUTLINES keying the alert digits drawn (0.19.0 AX-8), the loop's row and timeline with the controls beside them, MAPS: 1-6 with the region shown said, the chips with A's state (0.19.0 AX-6); no legend (retired, D-103)\nthe status line: loading · offline · coarser · blank when whole (FR-3.4)\nPgUp and PgDn scroll the body when it is longer than the window"]
```

## Settings, in tabs (D-62)

```mermaid
flowchart LR
  subgraph S["Settings: one window, the tab is the focused row's"]
    DA["Data (D-71)\nDATA · ALERTS - EVENTS · HISTORY (D-175)"]
    UI["Watchpost UI (D-71)\nWATCHPOST UI"]
    R["Watchpost Radio\nALERTS - TONE · CORRESPONDENTS · RELAY REPLAY"]
    B["Broadcaster\nSTATION: transmitter · service radius"]
    M["Maps (0.19.0 D-364)\nMAP"]
    ML["Map Layers (0.19.0 D-364)\nMAP - LAYERS · MAP - DETAIL, in one column"]
    NA["setup_notices.go · the notice area (D-237)\nat the foot of every tab, over the controls: ! label - words, wrapped under the words\nthe mark's colour its kind: a cost, an outcome, a failure, a fact\nas tall as the most the tab can say; the held room gives way to the body (fitFooter)"]
  end
  O(["Observer"]) --> DA & UI & R & B & M & ML
  C(["the console"]) --> DA & UI & R & B & M & ML
  N["D-70: every surface shows every tab and row;\neach row still writes only its own values"] -.-> O & C
  K["keys: ←→ switch tabs unless the focused row is a picker or toggle\ntab / shift+tab switch tabs from any row · ↑↓ walk a tab's rows"] -.-> S
```

**Every tab's notes are notices at its foot** (D-237), over the controls: the Data tab's history size or
what clearing it did, the Radio tab's voice note, the Maps tab's Open-Meteo, rain, UV and HF notes, and
the Map Layers tab's costs and the map's retention or what clearing it did (0.19.0 D-364). The area is as tall as the most its tab can say, so a notice arriving or following the
cursor moves neither the groups nor the controls; the window is centred, so where a tab does not fit, the
held room gives way to the body and the window is the screen's height whatever the notices say. The
transmitter's storage sentence stays with its question (FR-9.4).

Each tab fits unscrolled at 133×44 while it has no notice to show, **in one column** (0.19.0 D-364), so a
line reader hears one setting a line: the map's groups are two tabs, Maps (MAP) and Map Layers (MAP - DETAIL
and MAP - LAYERS). The window is as wide as its widest group or its tab row, and **no wider than 80% of the
terminal** (U1-36) - the one-column floor on a terminal too small for that; a tab row too wide takes short
names (UI, Radio, Layers). A blank row sets the tabs off the page where the height allows (U1-30). Within a
group the labels and the pickers' values are padded to one width, so the arrows line up (U1-24).

## The parts, and who may name whom

`app/` and the packages under it are the only ones that may name a domain and what draws (the
import rule, `scripts/lint-imports.sh`), so the zone store and the weather service are reached from
the map data alone, `app/internal/mapdata` since 0.19.6 B7, and the window is handed functions.

```mermaid
flowchart LR
  subgraph app["app/internal/mapdata — the map data (0.19.6 B7)"]
    MB["maps.go · mapBuilder\nthe registered basemap (OpenFreeMap)\nwatchpost/‹version›, 256 MiB, 7 days\n4 MiB shared memory cache\nseeds zone outlines on the first map"]
    REG["maplayers.go · the registry (W1.13)\nlayers and sources register from their own files\nalert areas (mapfeed.go) · OpenFreeMap (maps.go)\nrefreshCost: each layer's own, summed"]
    MF["mapfeed.go · mapFeed, by part (D-268)\nthe alerts: one overlay per alert, severity → role, zones under their own bound\npartial areas labelled; what is undrawn in words, for the diagnostics alone (D-124, D-240)\nwhich alerts' missing zones hold the place (the description says so); a failed ask said (D-266)\nthe other layers: fire, the sea's stations, AirNow, quakes, each input bounded at 10 s"]
    MG["mapgeometry.go · resolveAlertAreas"]
    MV["mapinview.go · the alerts in view (D-66; no scope to choose, D-76)\nthe states and marine areas the view touches (a 5x5 sample)\none request, remembered 2 minutes; kept to the view\nthe estimate reads the memory, never fetches"]
    MS["maps.go · mapSourceList (D-75)\neach host the map contacts, and what it is sent"]
    HI["history.go · the recorder (D-172, D-234)\nwhenever watchpost runs, in any mode, maps on or off\na pass every five minutes; each hour claimed by one instance\nNDFD's hour and totals for the station's region and the map's last; AirNow's national file; the USGS feed\nreplayed when a source does not answer (D-166)\nin memory: the days a map replays, 256 and 8 MB at most; recording's index, each hour and its issue alone (0.19.0 D-242)"]
    MQ["mapquakes.go · the earthquakes (D-80, D-122, D-123)\nthe USGS feed chosen, in view: rings by magnitude, coloured by age\nNEW within the loop's hours; one overlay for all (D-129)"]
    MR["mapradar.go · the radar (W8)\nMRMS by default, IEM for the lower 48 if chosen (D-83); none in American Samoa\n24 five-minute slots over two hours, a missing one a stated gap\nnewest first, six at a time (D-130); an all-empty loop checked against the other source (D-84)\ntrimmed of its oldest frames to fit the 24 MiB image budget (D-88)\nmeasured once, live, the lower 48 cold (batch 44): the loop in 1.26 s, 1.45 s with three hours ahead\neach frame's check kept by the frame - source, region, box, time, size (P-17)\nthe hours ahead (D-113): HRRR's quarter-hours from IEM, fetched alongside (D-130), a forecast loop a box,\nthe same boxes' last standing in while a new fetch runs (U2-59),\nthe observed drawn until now and the forecast after it; the farthest trimmed to fit\nbeyond the lower 48 (maprain.go, D-115): Open-Meteo's hourly rain in radar's scale, painted with a table of its own, a frame an hour"]
    MT["maptemp.go · the temperature (W10)\nUV: EPA's cities first (D-186) - the spread asked and every city read today in view, no two within the spacing (D-225); each city's hours kept in the history's epa-uv-cities (D-224)\na whole answer kept for its hour, by region, boxes, source, mode, units and hour (P-16) - UV and air added to a copy\none Temperature picker for both modes (D-190): NDFD by default where it covers, else Open-Meteo; a box NDFD refuses is Open-Meteo's\nRadar mode: every hour up to now, each grid during its hour\none look in both modes: labelled isotherms over faint bands (D-102, Grid.Lines)\nNow and each day's high and low, each during its step (D-94, D-97)\na lattice a fixed box of the fields' own (D-111): the radar's in the lower 48, the whole region elsewhere, split at the antimeridian; a day the source lacks filled from Open-Meteo (D-100), else said\noff by default, fetched and held while the map is open (D-99)\nwind in the same requests (W11): Radar mode's every hour, Forecast mode's Now and each day's peak (D-108);\nits direction interpolated as a vector; off by default (D-110)\nan answer the same all hour: nothing handed in again (U2-13)\nfeels-like in the same requests (W13.1, D-119): drawn as temperature is; NDFD's days worked out, Now filled from Open-Meteo\nForecast mode's rain and snow (maprain.go, W12.3, D-192): NDFD's totals for today and three days on; past them Open-Meteo's heaviest hour in radar's scale, the day's total marked on it (D-116, go-tuiMaps L-17)"]
  end
  subgraph domains["domains/"]
    ZS["nws/zones · Store\n512 at once, reported past it; six in flight (W3.9)\nshapes refetched after 7 days"]
    RD["radar · IEM, MRMS (W8.3)\nfixed boxes, never the view (D-47); outside the lower 48 each MRMS product's whole extent; only advertised times, always sent (D-84)\nits own client: memory only, 1 MiB cap, public addresses, https"]
    TD["temperature · NDFD, Open-Meteo (W10.2)\na lattice of at most 80 points a box, never the view (D-47)\nNDFD: the hour sent with its zone; offshore missing, never zero\na cell drawn only where its nearest point has a value (D-101)\nwind: hourly speed and direction; each day's peak worked out from NDFD's hours\nits own client: 2 MiB cap, public addresses, https; 24 MiB in memory and a 64 MiB disk cache at map-http, in the stated total (D-219)\nOpen-Meteo through the quota gate: while held, what is in the cache is served; only a network answer frees it (D-217)\nwaves: NDFD first; Open-Meteo Marine only for the points past NDFD's reach, the land it answered nothing for left out - kept by lattice in marine-land.json beside quota.json, merged across instances, asked again after 90 days, gone with Clear map data (D-194, D-218)"]
    PD["propagation · Service (0.19.0 W4.1)\nthe one go-ionomaps object, made on the first update (FR-4.8)\neach ask's update its own, go-ionomaps running one at a time; its own 60 s deadline, a Deadline under go-ionomaps' least 32 s refused, the least itself asking (D-298, D-301); the mode's context ends it, and the app's at its end, before the wait (R6T-1)\nGIRO's throttle state and the kept solar flux kept after each update and restored at start, each part on its own, a part refused named in the diagnostics (D-213, R3L-6); at the app's end an update in flight is waited for (Settle)\nits fetcher: https to go-ionomaps' own hosts alone (FR-4.7); of each reply the status, the rate headers and the validators (FR-4.5); a status D-247, D-260 and D-272 do not name - a 404 and a 410 named - noted once by host (D-272)"]
    WS["nws · Provider.ZonesFor\nthe place's own zone codes\nProvider.AlertsInAreas: /alerts/active?area= (D-66)"]
  end
  subgraph tty["modes/tty/mapview — the map window (0.19.6 B8); modes/tty — the Observer"]
    MW["map_pane.go · the map window\ng opens at the chosen scale, nearby as chosen\n1-6 snap to a region; at an edge a chip names the neighbour, the next press crosses (D-77, D-81)\nowns its keys while open (D-61)\ndraws in Update, View prints (D-41)\nunits follow the station's\na layer off: its overlays not set (key before the slash)\nthe view moved: the feed asked again once it settles (600 ms)\na radar answer swaps its loops all or none, the leaving ones first (U2-59)\nclosed: the app forgets the zone shapes (D-162); closed five minutes, the window lets its map go - the library's map and the pictures handed in - and the next open builds a new one, generations carried on (D-221)"]
    MD["map_describe.go · the description follows the view (D-74, D-78)\nthe place - Currently: … only while the place is in view; else the view's name\n‹event› in effect for this area · for nearby ‹areas› · for ‹areas›, until ‹time›\nevery alert in view, most severe first; the box ends 'And N more in view.'\nthen a sentence for each layer drawn at the place, in the Overlays menu's order, from the library's answers for the moment shown, and the radar's motion (0.19.0 D-363)"]
    MK["map keymap scope\narrows pan · + − zoom · [ ] place · 1-6 region · PgUp/PgDn scroll\nA Description (closed on open, D-87; 0.19.0 D-365) · R Radar mode on/off (D-94), from the Propagation mode to Radar · P the Propagation mode on/off (0.19.0 D-153) · O Overlays · in the Propagation mode, L the layer, U refresh now, B the chart, F your frequency (D-155, D-156, D-176, D-178)\nspace play · shift+← shift+→ step · n now (D-86): the loop in Radar mode, the days in Forecast mode\n< > the days' high or low (D-97)\nunder the map (D-103, D-105): the colour row, the notes, the picture's status and estimate,\nthe loop's row RADAR · FRAME · NEWEST · STOPPED (yellow) or PLAYING (green) over the timeline, the controls beside them,\na blank, MAPS: 1-6, a blank, the chips\nthe terminal cursor, steady, at the focus: the Overlays menu's row, a field's caret, else the Description's first line or the first line under the picture (0.19.0 D-362), its cell tinted with 15 % of its glyph's colour while the terminal is focused, a block in that colour while not (0.19.0 D-366, D-367)"]
    PT["map_parts.go · the parts, one each whatever the mode (D-103)\nchipBox: the edge chip, the mode's chip · chipFace: every source's chip, "  NAME  " bold on its own ground, black or white words (D-134) · mapBadge + withTab: the badge, one line, a tab on the frame's top right (D-120)\nscrubber: radar's loop and Forecast mode's steps, one bar\nmap_scrub.go lays the rows under the map from them"]
    MP["map_prop.go · the Propagation mode (0.19.0 D-21, D-153, D-154)\nmapMode: Radar, Forecast or Propagation; each place that decides by it names the modes it means (W2.0)\nP enters it and returns to the mode it came from; R leaves it for Radar; never saved, every open a weather mode\nno weather layer drawn or asked for in it (layerOn); its block under the map in the weather's rows and one more, counted without drawing its legend\nno region's bound: the whole world, any meridian crossed; the least zoom, the world filling the map, held by the host\na place in no region: no weather map, its words name P; the Propagation mode draws there\nthe badge RADIO FREQ. PROPAGATION (D-167); the chips [L] the layer, [U] Refresh Now, [P] Propagation On/Off; the description says the mode\nthe night and its dotted edge always, for the hour shown (go-tuiMaps P4, D-174)\nmap_role.go: each UI mode's map role in one table (D-193, D-195, A-51, A-52) - whose place the map is on (Observer the selected place; the Broadcaster its station: the transmitter, the watchlist's own record where one is there, or the selected place standing in), whether the service area is drawn, whether [ and ] step the places, and the Propagation role; a UI mode with no row fails its test (Analyst, D-27, is a row); mapPlace is every map site's place\nmap_night.go: the night the map's own overlay in every mode (D-199) - always in the Propagation mode; in the weather modes while the Day / night detail is on, Radar mode's for the clock, Forecast mode's for the step shown; said in the words by go-tuiMaps' DaylightAt at the moment drawn, the sun the night is drawn with (D-258, D-263)\nmap_zone.go: on the Broadcaster the service area - go-tuiMaps' Zone circle of the service radius, red, tinted inside and stippled over a field its tint cannot blend with (D-196) - and the tower's diamond, in every mode, handed in through reconcile; a swap of UI modes or a Settings save that moves the station puts an open map back on it; the near-vertical answers to the service radius (FR-2.3); the words say the red circle\nmap_prop_origin.go: the Propagation origin by the role - the map's centre, named for the view, or the station, '(no transmitter set)' where the selected place stands in, the centre its target; worked out in Update, for the frame to read; one set of limit words (propanswers.LimitsOf) for the chart and the target\nmap_prop_chart.go: the chart's answers - go-ionomaps' Bands and Path from the origin to the six continents (A-45), each band's typical day - worked out in a command when the snapshot, the origin or the radius changes (FR-1.17); B the chart window over the map: the bands by target, the limit that decided each, a row's typical day by hour, 'now differs from a typical day' (D-135, D-176); a band under D-RAP's 1 dB frequency drawn disturbed in the advisory tone; a band the lower limit closes ○ absorbed or ◌ weak, muted (D-192); the row's words its upper limit, the LUF and D-RAP's, figures in MHz, and its best frequency, 85% of the upper limit and the band that fits above the LUF (D-197); each row's shade for its nearest reporting station, keyed - within 500 km, 500 to 2000 km, farther (about typical), ? unscored (D-198); the header the reference circuit and its noise, under it the offset's state when unusual or corrected (FR-5.4)\nmap_prop_freq.go: F the frequency entry over the map - MHz or a band, 1.8 to 30 MHz (D-178); go-ionomaps' Reach from the origin worked out in a command, handed in after the layer as a two-class host field, its edge broken over the filled field (go-tuiMaps L-2.6); the frequency held said in the block's blank row, the chart and the words (D-179)\nmap_prop_ahead.go: shift+right, shift+left and n step the hours ahead, to 24 (FR-1.13, A-48); each hour the climatology's (go-ionomaps Ahead), worked out in a command and kept for the snapshot; propOnScreen is the hour every reader takes - the field, the night, the block, the chart, the reach; said TYPICAL, NOT A FORECAST with its typical error and basis\nmap_prop_centre.go: a + at the map's centre in every UI mode; on the Broadcaster alone the centre a target (D-193), to half a degree - from the station the path's bands, or the area's within the radius - in a Centre box over the map's upper left: the usable bands and the limits, the held frequency judged on the path and which way to move it (A-51), said last (FR-1.11, D-180), its last line the nearest station's distance, unscored said (R-2.11, batch 21); the chart, the reach and the centre each asked by its own arm through one askAnswer, the reach and the centre once the view settles (viewSettling), and kept through one applyPropAnswer (RC-10)\nthe Maps tab's RX noise picker - Residential, City, Rural, Quiet rural (D-187); HF refresh - every 10 minutes, hourly, on demand, its cost a notice (D-120, D-141); No readings - GloTEC as is or the typical offset (D-105); the three shared with the console (D-121)\nmap_prop_ack.go: the acknowledgement (D-46, D-81), a window over the map at the first P - Enter or Esc, the cursor on its first line, its version kept (A-9)\nmap_prop_draw.go: the hour on screen as MUFGrid or FoF2Grid over the sea; L the layer (D-155), U refresh now (D-156); the legend, band over MHz (D-160)\nmap_prop_update.go: one refresh tick live at a time, the latest set (FR-4.10); a snapshot said StationsNext shown and the update asked again at once, for GIRO's burst (D-183); the update asked with the Settings' options (go-ionomaps' UpdateOptions: the noise, the correction), and again after any Update whose snapshot was made with others (D-187, D-105); the refresh tick by the Setting, none on demand (D-120); the live offset in the Status window's notes and the diagnostics (FR-5.4); the status the stations used and the oldest reading's time, GIRO's last burst's end said all hour and a denial noted once (D-247), each station that failed counted, the kept solar flux's age (D-249); the burst's rows and replies refused, readings refused as implausible, and M(3000)F2 alone refused each noted in the diagnostics when its count changes (FR-5.2, D-248, D-279, R3L-7); a burst the update's deadline cut short said with its stations not reached, asked first next hour, in the status and once in the diagnostics (D-297); a reopened map draws none of the mode's field (D-154)\nunder the map (D-157, D-163): the sources' chips, the mode and its time - its age on render.FreshnessTone's ramp, moving with the clock (D-166) - a blank row, the origin's name in bold (D-164, D-193) in its own column - a long one with its answers under it (A-51) - foF2 and MUF(3000) as chips (D-165), the bands under foF2 to the Setting's radius, then each continent's highest open band and the chart's key (D-176, D-177), aligned under NOW; the rows below the Controls box take the full width\nthe Overlays menu: Radio Propagation among the tints (D-158); in the mode, the tints and detail alone (D-159)"]
    MTW["map_temp.go · the two weather modes (D-94)\nevery grid handed in up front with its span; a step moves the moment, never a Set (L-15.1, L-15.2)\nthe feed's overlays - alerts, quakes, fire, the sea's stations - on every frame of both modes (D-275)\nForecast mode: the host steps and plays, the last day held\nwind beside temperature or alone: braille arrows, every other with its speed (D-109, go-tuiMaps L-16)\nno main overlay on: temperature turned on for Forecast mode alone, a chip says so (D-103, D-104)\nan arrow in the Overlays menu moves its cursor alone; a refused refresh keeps what is drawn (U2-13, U2-14)\nrain and snow: Forecast mode's row, on by default; the colour row says MODEL RAIN · NOT RADAR (D-117)\nfeels like: its own row, never on with temperature - one tint; FEELS on the badge's step and the colour row (D-119)"]
    BX["map_boxes.go · over the map (UAT-1)\nthe radar's badge, upper right: RADAR DATA, the source's chip, the frame's time (D-92)\nin Forecast mode: FORECAST, the temperature's source, the step\nthe library's stamp handed to it (ShowStamp, go-tuiMaps D-87)\nDescription, upper left (D-63, 0.19.0 D-365), a long one ending with where the whole text is · the Controls moved under the map (D-103), the pressed chip blinks\nMAP DETAILS / OVERLAYS, in Settings' heading style (D-103): alert areas and [w]'s categories, earthquakes, temperature, the map's detail (D-65, D-80); radar is R's (D-94)\ndetail: the level is a preset, the switches the truth; the library at Full (D-79)\nthe title names the view by scale (D-64)"]
    ST2["Settings, the Maps and Map Layers tabs (D-62; one column, 0.19.0 D-364)\nMAP: Maps on/off · Description · Opens at · Colours (0.19.0 D-207; Automatic is none under the Monochrome theme, F-196) · Playback speed (0.19.0 D-361) · Nearby (no alert scope, D-76) · Radar · Radar ahead · Quakes · Temperature (D-190) · Rain Day 4+ · UV cities · NVIS radius (D-100) · RX noise, HF refresh, no readings, HF stations (0.19.0 D-187, D-120, D-105, D-214)\nMAP - LAYERS: a picker a registered layer, Enabled or Disabled\nMAP - DETAIL: the preset (D-67); a row per detail layer, ← Enabled → (U1-35); Lakes, never the sea (U1-39) · Map data: clear\nNOTICES at the bottom (D-237): Open-Meteo metered · Rain Day 4+ · UV cities · the layers' cost · the retention or what clearing did"]
    SW["status.go, status_sources.go · the Status window\nDATA SOURCES (0.19.0 D-170): a row a host, in one group - COMMON, WEATHER, ADVERSE EVENTS, MAP DRAWING - named by its badges\nthe station's and the map's counters together; a map host OK, FAIL, or IDLE until asked (D-150)\nthe notes about the data (D-132); what opening the map sends (D-151)"]
  end
  subgraph plat["platform/"]
    RG["geo · RegionOf\nsix regions with their waters; Hawaii and the Caribbean wide enough to see their weather (D-91)\narrangement.go: Neighbour, RegionNumbered (D-77)"]
    PA["propanswers · the answers (0.19.0 D-212)\nthe chart (WorkChart), the centre (WorkCentre), the limits and their words, from a snapshot and an ask; go-ionomaps' own checks refuse an ask off the globe (D-215)\nthe TTY renders them; a later mode asks with targets of its own"]
    HP["httpx · Plain (0.19.0 FR-4.4)\nthe propagation client: every reply handed back as it came, a 429 included; no retry, no cache, no shared pacing\nhttps alone, no private address; each host's cap go-ionomaps' bound for its source, 8 MB at most (0.19.0 A-56)\nthe bytes read off its connections counted, compressed as they came: G1's downloads in the debug counters (0.19.0 DN-12)"]
    HX["httpx · DiskCacheBytes, with temperature's CacheBytes and the tiles' cap, the one stated total\nConfig.MemBytes / DiskBytes size a client's tiers; Cached reads the cache, never the network (D-217, D-219)\nClear map data empties the map clients' caches, memory and disk"]
  end
  IO["go-ionomaps v0.1.0\nLibrary.Update: the solar file daily, GloTEC's newest grid through its index, D-RAP and NOAA's scales; GIRO's burst at most hourly, its readings assimilated (G9), or none by the host's choice (D-214); how it ended - answered, unavailable, denied for a day - carried until the next (D-247)\nthe last F10.7 mean kept for 7 days when the solar file cannot be read (D-249)\nD-39: NOAA asked every ten minutes, six grids an hour, a 429 or a 5xx backs off; each NOAA ask 20 s and each GIRO ask 15 s, whole or none, each keeping a 1 s margin (internal/deadline), an update's least deadline 32 s; GIRO's stations asked in turn, one that gives no data a miss and the burst moving on, one that misses three in a row flagged and asked every 6 hours until it returns, GIRO paused only for a 429 or a 401/403; the snapshot's count of stations reporting and how recently, for the best-approximation notice (D-298, D-301, D-316 to D-319: the update's timing model); the answers - bands, paths, reach, hours ahead - pure functions of a snapshot\nthe day's climatology cells kept, the hours ahead read from them (D-222); the reach's lower limit on a polar grid (D-227)"]
  L["go-tuiMaps v0.3.2\nSetBound · Source · Set/Remove · Work · Render · Warnings · DaylightAt"]
  MB -- "Config.NewMap(size)" --> MW
  MF -- "Config.MapFeed(ask: snap, place, view, part)\ntwo lanes: the alerts first and on their own, the layers after (D-268)\nuntil the alerts land: 'Alerts for the map are loading.' (D-266)\nan unchanged overlay is not handed in again; a refused one keeps its last (U1-28, D-257)" --> MW
  MF --> MG --> ZS
  MF -- "ask.View" --> MV --> WS
  MR --> RD
  MT --> TD
  HI --> TD
  MT -- "the hours recorded" --> HI
  MT --> RD
  MT -- "Config.MapTemperature(ask: mode, source, unit, the hour's start)\none request at a time; asked only while on (D-25)" --> MW
  MW --> MTW
  MW --> MP
  MPU["mapprop.go · the Propagation update's seam (0.19.0 W4.1)\nthe Status window's GIRO and NOAA SWPC rows, read from go-ionomaps' own hosts (FR-4.3), its client's asks counted (D-169)"] -- "Config.PropagationUpdate(ctx, options)\nasked once the mode is open and its acknowledgement closed (FR-4.2, D-81), with the Settings' noise and correction (D-187, D-105); by the refresh Setting while open (FR-4.10, D-120)" --> MP
  MPU --> PD --> IO
  MP --> PA --> IO
  PD --> HP
  MR -- "Config.MapRadar(ask): the whole loop\none request at a time; shown once in (D-85); a region left cancelled (D-130)\nits own command: the alerts never wait (W8.12)" --> MW
  SD["maplayers.go · lp.mapQuakes.fetch\nthe quake feed the map chose, not the ticker's (D-122)"] --> MQ --> MF
  MF -- "alert/‹category›/‹id›: [w]'s Classify; forecasts not drawn (D-80)\nTimes: each overlay's onset and end (D-98)" --> MW
  MS -- "Config.MapSources" --> SW
  MF --> WS
  MB -. "first g" .-> ZS
  MW --> RG
  MW --> MK
  MW --> PT
  MW --> BX
  NM["mapnames.go · mapAreaNamer\nthe city index: a town · part of a state · the state · the region"] -- "Config.MapAreaName" --> BX
  ST2 --> MW
  ST2 -- "Config.ClearMapData" --> CL["app clearMapData\nPurge on a bare map (no source, no seed)\nzone store Forget + ForgetCached\n(httpx ForgetPrefix: zones only)"]
  MW -- "Report(place) at every draw" --> MD
  MW --> L
  MB --> L
  MB --> HX
  MF -. "registers alert areas" .-> REG
  MB -. "registers OpenFreeMap" .-> REG
  REG -- "Config.MapLayers · Config.MapCost" --> ST2
  REG -- "Config.MapCost" --> MW
```

## The windows, a stack (D-106, D-107)

`Dashboard.modal` is the window shown, and `under` the windows beneath it. Every open and close
goes through `open` and `close`, so every place that asks which window is shown reads the
top of the stack, and needs nothing else.

**The keys (F-184).** Each window declares, once, in `window_keys.go`, how much of the keyboard it
claims: every key (a form or a search: Setup, Add, Remove, Request), the keys it binds (the map), or
none (the Observer's bindings reach it, and its own nav walks its scroll or rows). Only the window
shown is asked; the windows under it never see a key. Help's groups for a window's own keys come from
the same declaration. `window_keys_test.go` derives the windows from the constants and holds every one
to it: declared, its arrows its own, left by esc, no key bound twice, forms taking every key. The
Router, above the stack, keeps the surface's keys - the swap and the console's windows.

```mermaid
flowchart LR
  K["a key"] --> RT["Router: the swap, the console's keys"]
  RT --> W{"the window shown claims..."}
  W -- "every key (Setup, Add, Remove, Request)" --> ALL["its handler: nothing reaches the Observer"]
  W -- "the keys it binds (the map)" --> B{"bound?"}
  B -- "yes" --> MAPK["the window's"]
  B -- "no" --> OBS["the Observer's bindings"]
  W -- "none" --> OBS
  OBS --> NAV["a nav action: the shown window's own nav,\nelse the table"]
```

```mermaid
flowchart TB
  O["open(m)"] --> Q{"m?"}
  Q -- "none" --> CLR["the stack emptied: nothing shown"]
  Q -- "the one shown" --> SAME["no change"]
  Q -- "already under" --> BACK["returned to: the windows over it left behind\nits scroll as it was; resumed"]
  Q -- "a new one" --> T{"the one shown is a search or a confirmation?\n(Add, Remove)"}
  T -- "yes" --> REP["replaced: it is done, never returned to"]
  T -- "no" --> PUSH["pushed under, with its scroll; m shown over it"]
  C["close() - esc, or the key that opened it"] --> E{"a window under?"}
  E -- "yes" --> POP["the one below shown again, its scroll restored; resumed"]
  E -- "no" --> NONE["nothing shown: the dashboard"]
  POP --> R["resume, at the end of the Update: the map drawn again,\nits work, its radar and temperature asked as they have stood"]
  BACK --> R
```

## The map's commands, its clock and its close (W2)

```mermaid
flowchart LR
  U["Update (the Bubble Tea goroutine)\nevery library call but Work, each recovered"] -- "Pending > 0" --> W["Work command\nadmitted by mapWorkers\nat most four loops in flight (PF-3)"]
  U -- "the feed asked" --> F["feed commands, one a lane\nalerts · layers (D-268)\nadmitted by mapWorkers"]
  W -- "mapWorkedMsg" --> U
  F -- "mapFeedMsg, by lane" --> U
  W & F -. "a panic: mapPanicMsg\nthe map released and marked failed, the diagnostics told (QA-11)" .-> U
  U -- "after every Update: NextCall" --> T["one tick outstanding\n(50 ms floor)"]
  U -- "pan, zoom, resize" --> VS["the settle tick, 600 ms\nby view generation (D-66)"]
  VS -- "mapViewSettledMsg: the newest" --> U
  T -- "mapTickMsg at the time still wanted" --> U
  Q["the program ends\ncloseOnExit → Router.CloseMap"] --> C["closeMap\ncancel · join (≤ 2 s) · Close"]
  C -. "refuses what starts after" .-> W & F
```

## Cut to 0.19.0, built in 0.19.3

Each by a ruling (`../02-analysis/rulings.md`); 0.19.0 moved them to 0.19.3 (0.19.0 D-122, D-355, D-359).

| Requirement | What it is | Ruling | Built |
|---|---|---|---|
| FR-1.8 | The window says, outside `--ascii`, that the picture is braille and names the remedy | D-244 | Help's line (F-191) |
| FR-5.8, FR-5.9, FR-9.6 | A motion Setting, loop rates and a speed row | D-245 | One *Playback speed* row, 500 ms a frame by default (0.19.0 D-361) |
| FR-9.5 | The radar's step as a Setting. The five-minute step, 24 slots, stays | D-246 | Not built: F-195, outside O2 (0.19.0 D-15) |
| FR-7.1, FR-7.2, FR-7.5 | The Monochrome theme drawing the map without colour, a guard on colour literals, a palette and depth test matrix | D-247 | F-196, F-197, F-198 |
| Reduce motion | The library's `ReduceMotion` behind a Setting | D-255 | One switch for the whole app (0.19.0 D-360) |

W8.11's goldens of radar over alert areas are drawn at each depth (`TestRadarOverAnAlertAtEachDepth`).
