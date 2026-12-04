package tty

// setup_rows.go — the Settings window's row table (0.14.0 P4 Task 4.4).
//
// The rows, in their groups, cannot be driven by a focus enum that is a
// small state machine, each key handler knowing which question it is in and
// what comes next — the keyboard rule, the focus order, the › mark and the
// scroll would each end up with their own idea of the order, and they would
// drift.
//
// So there is ONE TABLE. It says what every focusable row is, which group it
// belongs to, how it is operated and what it edits; the focus becomes an INDEX
// into it rather than a state. Everything else reads the table.

import (
	"github.com/branden-thompson/watchpost/modes/tty/internal/controls"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
)

// setupGroupID names a group of rows — the headings the mock draws.
type setupGroupID int

const (
	groupData setupGroupID = iota
	groupUI
	groupEvents
	groupTone
	groupCast
	groupRelay
	groupStation
	groupMap
	groupLayers    // the map's weather layers, a picker each (HUM LEAD, 2026-09-30)
	groupMapLayers // UAT-1 U1-25: the map's own detail
	groupHistory   // W18: the local history (D-171, D-175, D-177)
)

// setupRowKind is how a row is operated. It decides which keys do anything on
// it, so the keyboard rule is written once and read from here.
type setupRowKind int

const (
	// rowInput takes typed text (the location query, the FIRMS key, the miles).
	rowInput setupRowKind = iota
	// rowRadio is one option of a mutually exclusive set: space selects it.
	rowRadio
	// rowCheck is an independent toggle: space flips it.
	rowCheck
	// rowPicker cycles a list with ←→ and previews with p.
	rowPicker
	// rowToggle is a two-state control shown as its STATE, not as a box, and
	// the row says which state it is in. ←, → and space all flip it, through
	// the row's owner: the map's SettingArrow for a map row, else toggleClass, which
	// answers only the tone rows. A new rowToggle row is answered by neither
	// until one of them knows it.
	rowToggle
)

// setupRowID names each row. The ORDER OF THESE CONSTANTS IS THE FOCUS ORDER:
// ↑↓ walk them, and tab moves between the tabs. Nothing else defines
// the order, so nothing else can disagree about it.
type setupRowID int

const (
	// DATA
	rowLocation setupRowID = iota

	// THE STATION'S OWN TWO (D-115, F-87). Where it transmits from and how far
	// it serves — the settings the whole console is derived from.
	//
	// HUM LEAD, 2026-09-13: "we need [them] exposed so I can also UAT the
	// re-derivation logic."
	//
	// THEY SIT WITH THE LISTENER'S DEFAULT LOCATION, in DATA, because they answer
	// the same question about a different subject — and they are `scopeBroadcaster`
	// so the two never appear together. D-72 split the facts; this keeps the
	// split visible in the one window that writes them.
	rowTransmitter
	rowServiceRadius

	rowFIRMSKey

	// WATCHPOST UI — the display preferences: the theme as one picker row, and
	// the units and the clock, each remembered and read by every site.
	rowTheme
	rowUnitsImperial
	rowUnitsMetric
	rowClock12
	rowClock24
	rowClockMil
	rowReduceMotion // nothing moves on its own clock (0.19.0 D-360)

	// ALERTS - EVENTS
	rowEventsAll
	rowEventsWithin

	// HISTORY (W18; D-171, D-175, D-177): how long the local history keeps its
	// hours and its trends, and clearing it. Recorded in any mode (D-172), so
	// every surface shows it.
	rowHistoryHours
	rowHistoryTrends
	rowHistoryClear

	// ALERTS - TONE. No mode radio: each class carries its own state, so the
	// row says whether that class will sound rather than leaving a listener to
	// combine a mode with a checkbox.
	rowClassDisaster
	rowClassWarning
	rowClassWatch
	rowClassAdvisory
	rowClassStatement
	rowClassStorm

	// WATCHPOST RADIO - CORRESPONDENTS. Five pickers, no mode radio and no
	// enabling checkbox: each row is a thing a listener hears and the voice
	// that reads it. A row with no assignment of
	// its own shows the voice it INHERITS, so every row always names whoever
	// will actually speak.
	rowCastAlerts
	rowCastWeather
	rowCastMaritime
	rowCastFire
	rowCastSeismic

	// WATCHPOST RADIO - RELAY REPLAY. One picker today, and a group of its own
	// because the rotation is a different question from who reads: the rows
	// above are voices, this is pacing. Asked for as a group rather than a
	// sixth correspondent so the next pacing setting has somewhere to land.
	rowRelayDwell
	rowRelayLang

	// MAP (0.18.0 W1.8, W1.10, W1.11, W1.12, W3.8): on or off, the
	// description's mode, the scale it opens at, the nearby distance, the
	// layers, and the action that empties the map's data.
	rowMapsOn
	rowMapDesc
	rowMapScale
	rowMapColours  // the map's colour depth: Automatic, Truecolor, 256, 16 or None (0.19.0 D-207)
	rowMapPlayback // the playback speed, 1000 to 200 ms a frame (0.19.0 D-361)
	rowMapNearby
	// IN THE ORDER THEY ARE DRAWN: focus walks this order, and a row declared out
	// of drawn order is one ↓ skips (HUM LEAD, 2026-09-30).
	rowMapRadarSource  // the lower 48's radar: MRMS or IEM (0.18.0 D-83)
	rowMapRadarAhead   // the radar loop's hours ahead (0.18.0 D-114)
	rowMapQuakes       // the quakes drawn: M2.5+ or M1.0+, the past week or day (0.18.0 D-122)
	rowMapTempSource   // the map's temperature, both modes: NDFD or Open-Meteo (0.18.0 D-93, D-190)
	rowMapRainDetail   // the rain's density past NDFD's reach: coarse or full (0.18.0 D-192)
	rowMapUVCities     // how many cities UV asks EPA for: 8, 24 or 48 (0.18.0 D-202)
	rowMapPropRadius   // the Propagation mode's near-vertical radius: 200, 400 or 600 km (0.19.0 D-100)
	rowMapPropNoise    // the Propagation mode's reference circuit's noise: city, residential, rural or quiet rural (0.19.0 D-187)
	rowMapPropRefresh  // how often an open Propagation mode asks again (0.19.0 D-120)
	rowMapPropReadings // while no station readings are held: GloTEC as is or corrected (0.19.0 D-105)
	rowMapPropStations // GIRO's stations asked, or none (0.19.0 D-214)
	rowMapDetailLevel
	// THE MAP'S DETAIL, A ROW EACH (UAT-1 U1-35): the "← Enabled →" pattern
	// every other on/off row has, in mapDetailLayers' order.
	rowMapDetailBorders
	rowMapDetailWater
	rowMapDetailRivers
	rowMapDetailNames
	rowMapDetailRoads
	rowMapDetailRail
	rowMapDetailParks
	rowMapDetailNight // Day / night (D-199): last of the detail, its row in mapDetailLayers' order
	rowMapClear
	rowMapLayers // MAP - LAYERS, drawn after MAP - DETAIL on the Map Layers tab (D-364)

	setupRowCount
)

// setupScope is which surface a row belongs to (D-92), and it is D-18's ruling
// made structural.
//
// HUM LEAD, 2026-09-12: "Settings that are unique and specific to their mode
// should only appear in the settings modal of their mode, and should not be able
// to leak into the mode."
//
// THE ZERO VALUE IS UNRULED, DELIBERATELY. A row added without a scope is a row
// nobody has decided about, and the gate fails on it — the same shape as
// `reachabilityBaseline`. It still RENDERS at runtime, because a settings row
// that vanishes silently is worse than one that appears where it should not:
// the first is invisible, the second is reportable.
type setupScope int

const (
	// scopeUnruled is "nobody has decided". Only the gate treats it specially.
	scopeUnruled setupScope = iota
	// scopeShared is both surfaces, ONE value — D-18's S.
	scopeShared
	// scopeObserver is the listener's own — D-18's O.
	scopeObserver
	// scopeBroadcaster is the station's own — D-18's B.
	scopeBroadcaster
	// scopeSplit is both surfaces, INDEPENDENT values — D-18's SPLIT. It renders
	// like scopeShared; the separate storage is D-18's own additive migration and
	// is not built yet.
	scopeSplit
)

// setupScope has no count sentinel. Its values come only from the table
// below, and the completeness that matters, that no row is scopeUnruled, is
// TestEverySettingsRowIsRuledForItsSurface's. A sentinel would also enrol the
// type in the wires gate, which asks every member for a production writer that
// a static classification never has; setupRowKind and setupGroupID are the same.

// setupRow describes one focusable row.
type setupRow struct {
	id    setupRowID
	group setupGroupID
	scope setupScope
	kind  setupRowKind

	// picker is true when the row carries a voice picker in addition to its
	// own control. The Single Voice row is a radio AND a picker (the mock draws
	// "○ Single Voice │ System Voice │ ▾ │"); an override row is a checkbox and
	// a picker.
	picker bool

	// role is the cast role key this row assigns, "" when it assigns none.
	// The KEYS COME FROM THE APP (the registry's own words) — modes/tty may not
	// import a domain, so they arrive as strings and a parity test in app pins
	// them to the registry.
	role string

	// class is the tone-class key this row mutes, "" when it mutes none.
	class string

	// mapRow is the map's own name for the row (0.19.6 D-25), RowNone for
	// a row that is not the map's: the one place the two are mapped.
	mapRow mapview.Row
}

// setupTable builds the table: setupRows holds the one the package reads, and
// a test that wants a table of its own builds one here.
func setupTable() [setupRowCount]setupRow {
	return [setupRowCount]setupRow{
		// THE DEFAULT LOCATION IS THE LISTENER'S (D-18 row 1). The station's
		// epicentre is a different fact with a different owner — D-72 split them.
		rowLocation: {id: rowLocation, group: groupData, scope: scopeObserver, kind: rowInput},

		// THE STATION'S EPICENTRE AND ITS REACH (D-115). Broadcaster-only: a
		// listener has no transmitter, and Observer's own default location is the
		// row above. `rowInput` for both — the HUM LEAD asked for the transmitter
		// to "function like the Default location setting for Observer" and the
		// radius "like the Service alerts radius filter option in Settings just
		// without the 'all alerts' option (so no radio button)".
		rowTransmitter:   {id: rowTransmitter, group: groupStation, scope: scopeBroadcaster, kind: rowInput},
		rowServiceRadius: {id: rowServiceRadius, group: groupStation, scope: scopeBroadcaster, kind: rowInput},

		rowFIRMSKey: {id: rowFIRMSKey, group: groupData, scope: scopeShared, kind: rowInput},

		// DISPLAY PREFERENCES ARE ONE APP'S (D-18 rows 19, 21, 22).
		rowTheme:         {id: rowTheme, group: groupUI, scope: scopeShared, kind: rowPicker, picker: true},
		rowUnitsImperial: {id: rowUnitsImperial, group: groupUI, scope: scopeShared, kind: rowRadio},
		rowUnitsMetric:   {id: rowUnitsMetric, group: groupUI, scope: scopeShared, kind: rowRadio},
		rowClock12:       {id: rowClock12, group: groupUI, scope: scopeShared, kind: rowRadio},
		rowClock24:       {id: rowClock24, group: groupUI, scope: scopeShared, kind: rowRadio},
		rowClockMil:      {id: rowClockMil, group: groupUI, scope: scopeShared, kind: rowRadio},
		rowReduceMotion:  {id: rowReduceMotion, group: groupUI, scope: scopeShared, kind: rowPicker, picker: true}, // both surfaces move (0.19.0 D-360)

		// THE MAP IS THE LISTENER'S (0.18.0): Observer draws it, the console does not.
		// ONE LINE EACH: the WATCHPOST UI group must still fit the window unscrolled.
		rowMapsOn:          {id: rowMapsOn, group: groupMap, scope: scopeObserver, kind: rowToggle, mapRow: mapview.RowOn},
		rowMapDesc:         {id: rowMapDesc, group: groupMap, scope: scopeShared, kind: rowPicker, picker: true, mapRow: mapview.RowDesc}, // "Instead of the map" is one Setting for both UI modes (0.19.0 D-121)
		rowMapScale:        {id: rowMapScale, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowScale},
		rowMapColours:      {id: rowMapColours, group: groupMap, scope: scopeShared, kind: rowPicker, picker: true, mapRow: mapview.RowColours},   // both UI modes draw a map (0.19.0 D-195)
		rowMapPlayback:     {id: rowMapPlayback, group: groupMap, scope: scopeShared, kind: rowPicker, picker: true, mapRow: mapview.RowPlayback}, // both UI modes play the map (0.19.0 D-195)
		rowMapNearby:       {id: rowMapNearby, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowNearby},
		rowMapRadarSource:  {id: rowMapRadarSource, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowRadarSource},
		rowMapTempSource:   {id: rowMapTempSource, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowTempSource},
		rowMapRainDetail:   {id: rowMapRainDetail, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowRainDetail},
		rowMapUVCities:     {id: rowMapUVCities, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowUVCities},
		rowMapPropRadius:   {id: rowMapPropRadius, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowPropRadius}, // the Broadcaster keeps its service radius (0.19.0 D-121)
		rowMapPropNoise:    {id: rowMapPropNoise, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowPropNoise},
		rowMapPropRefresh:  {id: rowMapPropRefresh, group: groupMap, scope: scopeShared, kind: rowPicker, picker: true, mapRow: mapview.RowPropRefresh},   // one Setting for both UI modes (0.19.0 D-121)
		rowMapPropReadings: {id: rowMapPropReadings, group: groupMap, scope: scopeShared, kind: rowPicker, picker: true, mapRow: mapview.RowPropReadings}, // one Setting for both UI modes (0.19.0 D-121)
		rowMapPropStations: {id: rowMapPropStations, group: groupMap, scope: scopeShared, kind: rowPicker, picker: true, mapRow: mapview.RowPropStations}, // one Setting for both UI modes (0.19.0 D-121)
		rowMapRadarAhead:   {id: rowMapRadarAhead, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowRadarAhead},
		rowMapQuakes:       {id: rowMapQuakes, group: groupMap, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowQuakes},
		// A BOX PER LAYER THE REGISTRY NAMES (0.18.0 W1.13): space switches the one
		// under the cursor; ←→ move it when there is more than one.
		rowMapLayers: {id: rowMapLayers, group: groupLayers, scope: scopeObserver, kind: rowCheck, mapRow: mapview.RowLayers},
		// THE MAP'S OWN DETAIL (D-65): the library's basemap layers, weather-first.
		rowMapDetailLevel:   {id: rowMapDetailLevel, group: groupMapLayers, scope: scopeObserver, kind: rowPicker, picker: true, mapRow: mapview.RowDetailLevel}, // go-tuiMaps D-82, D-67
		rowMapDetailBorders: {id: rowMapDetailBorders, group: groupMapLayers, scope: scopeObserver, kind: rowToggle, mapRow: mapview.RowDetailBorders},
		rowMapDetailWater:   {id: rowMapDetailWater, group: groupMapLayers, scope: scopeObserver, kind: rowToggle, mapRow: mapview.RowDetailWater},
		rowMapDetailRivers:  {id: rowMapDetailRivers, group: groupMapLayers, scope: scopeObserver, kind: rowToggle, mapRow: mapview.RowDetailRivers},
		rowMapDetailNames:   {id: rowMapDetailNames, group: groupMapLayers, scope: scopeObserver, kind: rowToggle, mapRow: mapview.RowDetailNames},
		rowMapDetailRoads:   {id: rowMapDetailRoads, group: groupMapLayers, scope: scopeObserver, kind: rowToggle, mapRow: mapview.RowDetailRoads},
		rowMapDetailRail:    {id: rowMapDetailRail, group: groupMapLayers, scope: scopeObserver, kind: rowToggle, mapRow: mapview.RowDetailRail},
		rowMapDetailParks:   {id: rowMapDetailParks, group: groupMapLayers, scope: scopeObserver, kind: rowToggle, mapRow: mapview.RowDetailParks},
		rowMapDetailNight:   {id: rowMapDetailNight, group: groupMapLayers, scope: scopeObserver, kind: rowToggle, mapRow: mapview.RowDetailNight},
		// AN ACTION, operated by space: it empties the map's data (W3.8).
		rowMapClear: {id: rowMapClear, group: groupMapLayers, scope: scopeObserver, kind: rowCheck, mapRow: mapview.RowClear},

		// OBSERVER'S ALERT RADIUS (D-18 row 25, per D-20): it bounds ARRIVALS over
		// an unbounded location set. The station's service radius is a HARD bound
		// on LOOKUPS and a separate setting — two radii, not one.
		rowEventsAll:     {id: rowEventsAll, group: groupEvents, scope: scopeObserver, kind: rowRadio},
		rowHistoryHours:  {id: rowHistoryHours, group: groupHistory, scope: scopeShared, kind: rowPicker, picker: true},
		rowHistoryTrends: {id: rowHistoryTrends, group: groupHistory, scope: scopeShared, kind: rowPicker, picker: true},
		rowHistoryClear:  {id: rowHistoryClear, group: groupHistory, scope: scopeShared, kind: rowCheck}, // an action, as Map data's (space)
		rowEventsWithin:  {id: rowEventsWithin, group: groupEvents, scope: scopeObserver, kind: rowRadio},

		// TONES ARE SPLIT (D-18 rows 8, 9): both surfaces have them, with
		// INDEPENDENT values. They render on both today; the separate storage is
		// D-18's own additive migration and is not built yet.
		rowClassDisaster:  {id: rowClassDisaster, group: groupTone, scope: scopeSplit, kind: rowToggle, class: "disaster"},
		rowClassWarning:   {id: rowClassWarning, group: groupTone, scope: scopeSplit, kind: rowToggle, class: "warning"},
		rowClassWatch:     {id: rowClassWatch, group: groupTone, scope: scopeSplit, kind: rowToggle, class: "watch"},
		rowClassAdvisory:  {id: rowClassAdvisory, group: groupTone, scope: scopeSplit, kind: rowToggle, class: "advisory"},
		rowClassStatement: {id: rowClassStatement, group: groupTone, scope: scopeSplit, kind: rowToggle, class: "statement"},
		rowClassStorm:     {id: rowClassStorm, group: groupTone, scope: scopeSplit, kind: rowToggle, class: "storm"},

		// ONE STATION, ONE SOUND (D-18 rows 6, 7, settled by D-11): the main track
		// is the rotation, so Broadcaster drives the same reads through the same
		// voices. The cast is SHARED.
		rowCastAlerts:   {id: rowCastAlerts, group: groupCast, scope: scopeShared, kind: rowPicker, picker: true, role: roleAlerts},
		rowCastWeather:  {id: rowCastWeather, group: groupCast, scope: scopeShared, kind: rowPicker, picker: true, role: roleWeather},
		rowCastMaritime: {id: rowCastMaritime, group: groupCast, scope: scopeShared, kind: rowPicker, picker: true, role: roleMaritime},
		rowCastFire:     {id: rowCastFire, group: groupCast, scope: scopeShared, kind: rowPicker, picker: true, role: roleFire},
		rowCastSeismic:  {id: rowCastSeismic, group: groupCast, scope: scopeShared, kind: rowPicker, picker: true, role: roleSeismic},

		// THE WATCHLIST ROTATION'S PACING IS THE MONITOR'S. Not in D-18's table
		// because neither is persisted — they live on the deck — but the rotation
		// they pace is `advancesMonitor()`'s, which cannot advance at all while the
		// console holds the air (D-74). A pacing control for something that cannot
		// happen is a control that lies.
		//
		// picker:true is what makes ←→ cycle this row. The field's name says
		// "voice picker", but setup.go gates the arrow keys on it for EVERY
		// picker — the theme row sets it for the same reason. False here draws a
		// perfect, inert control.
		rowRelayDwell: {id: rowRelayDwell, group: groupRelay, scope: scopeObserver, kind: rowPicker, picker: true},
		rowRelayLang:  {id: rowRelayLang, group: groupRelay, scope: scopeObserver, kind: rowPicker, picker: true},
	}
}

// setupRows is the Settings table, built once and read in place: written
// nowhere and never addressed, which TestTheSettingsTableIsNeverWritten holds
// (0.19.6 D-88). A frame asks it about hundreds of rows, and building a copy
// of its 4 KB for each was a fifth of the Settings window's redraw.
var setupRows = setupTable()

// setupRowOf is row id of the Settings table.
func setupRowOf(id setupRowID) setupRow { return setupRows[id] }

// rowOfMap is the Settings row the map names (0.19.6 D-25), read back
// through the table's mapRow column; setupRowCount for one it does not have.
func rowOfMap(r mapview.Row) setupRowID {
	for id := range setupRows { // bounded by the table (P10-02)
		if r != mapview.RowNone && setupRows[id].mapRow == r {
			return setupRowID(id)
		}
	}
	return setupRowCount
}

// The role keys, as the registry spells them. They are duplicated here as
// STRINGS because modes/tty may not import domains/radio/cast
// (make lint-imports); TestSetupRoleKeysMatchTheRegistry in app pins them, so
// a rename in the registry fails a test rather than silently unassigning a row.
const (
	roleRoot     = "voice"
	roleAlerts   = "alerts"
	roleWeather  = "weather"
	roleMaritime = "maritime"
	roleFire     = "fire"
	roleSeismic  = "seismic"
)

// setupGroupTitle is the heading the mock draws above a group. The Tone group
// names the key that toggles it, as the mock does.
func setupGroupTitle(g setupGroupID) string {
	switch g {
	case groupData:
		return "DATA"
	case groupUI:
		return "WATCHPOST UI"
	case groupEvents:
		return "ALERTS - EVENTS"
	case groupTone:
		// "ALERTS - TONE", not the sketch's bare "ALERTS": there is an
		// "ALERTS - EVENTS" group directly above it, and two adjacent groups
		// both called ALERTS would be ambiguous. There is no "( [M] toggles )"
		// note — the rows say Enabled or MUTED outright, so there is nothing
		// for it to explain.
		return "ALERTS - TONE"
	case groupCast:
		return "WATCHPOST RADIO - CORRESPONDENTS"
	case groupRelay:
		return "WATCHPOST RADIO - RELAY REPLAY"
	case groupMap:
		return "MAP"
	case groupLayers:
		return "MAP - LAYERS"
	case groupMapLayers:
		return "MAP - DETAIL"
	case groupStation:
		return "STATION"
	case groupHistory:
		return "HISTORY"
	}
	return ""
}

// firstOfGroup is a group's first row: where a deep link into Settings (t, V, M)
// lands, whatever tab that puts it on (D-62: the tab follows the focus).
func firstOfGroup(g setupGroupID) setupRowID {
	if id, ok := visibleRowOfGroup(g, func(setupRowID) bool { return true }); ok {
		return id
	}
	return 0 // a group with no rows: no row to land on
}

// visibleRowOfGroup is the first row of a group that THIS SURFACE draws, and
// whether the group draws one at all (D-92).
//
// ONE FUNCTION FOR BOTH FACTS, because they are one walk. Two functions would
// share an identical loop and differ only in the return — twins to the `dupes`
// gate, and two places for the visibility rule to drift.
//
// THE BOOL IS NOT REDUNDANT WITH THE ID. `rowLocation` is a real row AND the
// zero value, so "found rowLocation" and "found nothing" are indistinguishable
// without it.
func visibleRowOfGroup(g setupGroupID, visible func(setupRowID) bool) (setupRowID, bool) {
	for id := setupRowID(0); id < setupRowCount; id++ { // bounded by the table (P10-02)
		if setupRows[id].group == g && visible(id) {
			return id, true
		}
	}
	return rowLocation, false
}

// setupGroups is every group, in draw order.
func setupGroups() []setupGroupID {
	return []setupGroupID{groupData, groupUI, groupEvents, groupHistory, groupTone, groupCast, groupRelay, groupStation, groupMap, groupMapLayers, groupLayers}
}

// nextRow is ↓ and prevRow is ↑. Both WRAP: ↓ on the last row returns to the
// first, ↑ on the first goes to the last.
//
// A carousel, because the window is a ring of rows over its tabs and there is
// nothing below the last one to reach. Stopping dead at an end reads
// as a stuck key — the listener presses again, nothing moves, and they have no
// way to tell that from a hung app.
//
// It matters MOST in the two-column layout, where the reading order is not
// obvious from the screen: ↓ walks the left column to its end and then jumps
// to the top of the right one, which nothing on the frame announces. A
// listener who over-shoots must be able to keep pressing and come back round,
// rather than having to work out which key retraces their steps.
func nextRow(cur setupRowID, visible func(setupRowID) bool) setupRowID {
	return stepRow(cur, 1, visible)
}

func prevRow(cur setupRowID, visible func(setupRowID) bool) setupRowID {
	return stepRow(cur, -1, visible)
}

// stepRow walks one visible row in either direction, wrapping.
//
// It is counter-bounded rather than looping until it finds one (P10-02): with
// every row hidden — which nothing can currently produce, but a future
// rowVisible could — an unbounded walk would spin forever rather than simply
// leaving the focus alone.
func stepRow(cur setupRowID, step int, visible func(setupRowID) bool) setupRowID {
	n := int(setupRowCount)
	for i := 1; i <= n; i++ {
		id := setupRowID(((int(cur)+step*i)%n + n) % n)
		if visible(id) {
			return id
		}
	}
	return cur
}

// enterSaves reports whether enter on this row SAVES rather than advancing.
//
// The rule is one sentence: ENTER ON A TEXT FIELD COMMITS IT AND MOVES ON;
// ENTER ANYWHERE ELSE SAVES.
//
// "Enter saves on the last row of its group" would be wrong for exactly the
// rows a listener types into. The FIRMS key row is the last row of DATA, so
// arriving there and pressing enter (the natural "let me into this field"
// gesture) would save and close the window, and the field could never be
// reached (UAT 2026-08-30 #12).
//
// With this rule the DATA flow is: type a location, enter, type a key, enter,
// enter to save.
func enterSaves(cur setupRowID) bool { return setupRowOf(cur).kind != rowInput }

// pickerFlashFor is the blink state of one row's picker: only the FOCUSED row
// can blink, and only while its window is open.
func (d Dashboard) pickerFlashFor(id setupRowID) controls.Flash {
	if d.setup.focus != id || d.setup.flash == controls.FlashNone || !d.clock().Before(d.setup.flashEnd) {
		return controls.FlashNone
	}
	return d.setup.flash
}
