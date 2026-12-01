package mapview

// map_settings.go — the map's Settings rows (0.18.0 W1.8, W1.10, FR-9.1) and
// the one owner of the map's size floor (W1.5, FR-1.4).

import (
	"errors"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/controls"
	"github.com/branden-thompson/watchpost/platform/render"
)

// mapMinBody is the smallest map the window draws (0.18.0 FR-1.4, D-16). THE ONLY
// PLACE THE NUMBER IS WRITTEN: the decision and the notice's words both read it.
var mapMinBody = tuimaps.Size{Cols: 69, Rows: 12}

// mapsOffText is what g says with maps off in Settings (0.18.0 FR-1.6): where the
// switch is - the Maps tab's MAP group (D-262).
const mapsOffText = "Maps are off. Turn them on in Settings (s), on the Maps tab."

// mapDescMode is where the description goes: with the picture, first in
// reading order (0.18.0 D-55); instead of it; or not at all.
type mapDescMode int

const (
	mapDescWith mapDescMode = iota // the default: words for everyone, the picture below them
	mapDescInstead
	mapDescOff
)

// Key is the word the file keeps.
func (m mapDescMode) Key() string {
	switch m {
	case mapDescInstead:
		return "instead"
	case mapDescOff:
		return "off"
	}
	return "with"
}

// mapDescByKey reads the file's word; anything unrecognised is the default,
// as every display preference is (a preference is not worth refusing to
// start over).
func mapDescByKey(key string) mapDescMode {
	switch key {
	case "instead":
		return mapDescInstead
	case "off":
		return mapDescOff
	}
	return mapDescWith
}

// CycleDesc moves the description's picker: with the picture, instead of
// it, off, and round again. Live, and written with the group on close.
func (mm MapModel) CycleDesc(forward bool) (MapModel, MapWant) {
	step := 1
	if !forward {
		step = 2
	}
	mm.mapDesc = (mm.mapDesc + mapDescMode(step)) % 3
	return mm.wantTouched()
}

// Label is the picker's words.
func (m mapDescMode) Label() string {
	switch m {
	case mapDescInstead:
		return "Instead of the map"
	case mapDescOff:
		return "Off"
	}
	return "With the map, on A" // the box waits for A (0.18.0 D-87, 0.19.0 D-365)
}

func mapsKey(off bool) string {
	if off {
		return "off"
	}
	return "on"
}

// The MAP group's pickers line up (0.18.0 UAT-1 U1-24): every label padded to the
// widest, "Playback speed -", every picker's value to the longest, a fast
// speed's, so the arrows stand in one column as the other groups' do.
var (
	mapLabelW = len("Playback speed -")
	mapValueW = render.Width(playbackLabel(playbackChoices[len(playbackChoices)-1]))
)

// mapDetailValueW is the second column's value width: its longest value,
// "Essential" or "Disabled", so its arrows line up among themselves (0.18.0 U1-24)
// and the column stays narrow enough to sit beside the first (U1-25).
var mapDetailValueW = len("Essential")

// mapRow is one row of the Maps tab, its label padded to the tab's width.
func (mm MapModel) mapRow(o render.Opts, sv MapSettingsView, lines []string, at int, id MapRow, label, cell string) ([]string, int) {
	return mm.mapRowW(o, sv, lines, at, id, label, cell, mapLabelW)
}

// mapRowW is mapRow with its group's label width: a group's labels pad to its
// widest, so its pickers line up (HUM LEAD, 2026-09-30).
func (mm MapModel) mapRowW(o render.Opts, sv MapSettingsView, lines []string, at int, id MapRow, label, cell string, labelW int) ([]string, int) {
	focus := sv.Focus
	if focus == id {
		at = len(lines)
	}
	return append(lines, "  "+controls.Mark(o, focus == id)+controls.Label(render.PadTo(label, labelW), focus == id)+"  "+cell), at
}

// mapPicker is a picker's cell at the tab's value width.
func (mm MapModel) mapPicker(o render.Opts, sv MapSettingsView, id MapRow, value string) string {
	return mm.mapPickerW(o, sv, id, value, mapValueW)
}

// mapPickerW is a picker's cell at a column's own value width: each column
// lines its arrows up within itself, and the second is no wider than its
// longest value, or the two columns stop fitting side by side (0.18.0 U1-25).
func (mm MapModel) mapPickerW(o render.Opts, sv MapSettingsView, id MapRow, value string, w int) string {
	return controls.PickerCellW(value, controls.NewArrowChips(o), sv.flashFor(id), w)
}

// SettingLines are the MAP group's rows (0.18.0 UAT-1 U1-25: the first of the
// Maps tab's two columns): maps on or off and what the map sends, the
// description's mode, the scale it opens at, the nearby distance, the alerts.
func (mm MapModel) SettingLines(o render.Opts, sv MapSettingsView, lines []string, at int, e MapEnv) ([]string, int) {
	if !sv.MapsOnShown {
		return lines, at
	}
	state := "Enabled"
	if mm.mapsOff {
		state = "Disabled"
	}
	lines, at = mm.mapRow(o, sv, lines, at, MapRowOn, "Maps -", mm.mapPicker(o, sv, MapRowOn, state)) // what it contacts is the Status window's (0.18.0 D-75)
	lines, at = mm.mapRow(o, sv, lines, at, MapRowDesc, "Description -", mm.mapPicker(o, sv, MapRowDesc, mm.mapDesc.Label()))
	lines, at = mm.mapRow(o, sv, lines, at, MapRowScale, "Opens at -", mm.mapPicker(o, sv, MapRowScale, mm.mapScale.Label()))
	lines, at = mm.mapRow(o, sv, lines, at, MapRowColours, "Colours -", mm.mapPicker(o, sv, MapRowColours, mapDepthLabel(mm.mapDepth)))             // 0.19.0 D-207
	lines, at = mm.mapRow(o, sv, lines, at, MapRowPlayback, "Playback speed -", mm.mapPicker(o, sv, MapRowPlayback, playbackLabel(mm.mapPlayback))) // 0.19.0 D-361
	// NO ALERTS SCOPE (0.18.0 D-76): the map draws every alert in view, and what it
	// draws is switched at the map, in the Overlays menu.
	lines, at = mm.mapRow(o, sv, lines, at, MapRowNearby, "Nearby -", mm.mapPicker(o, sv, MapRowNearby, mm.nearbyLabel(e)))
	lines, at = mm.mapRow(o, sv, lines, at, MapRowRadarSource, "Radar -", mm.mapPicker(o, sv, MapRowRadarSource, mm.radarSourceLabel()))                      // 0.18.0 D-83
	lines, at = mm.mapRow(o, sv, lines, at, MapRowRadarAhead, "Radar ahead -", mm.mapPicker(o, sv, MapRowRadarAhead, radarAheadLabel(mm.mapRadarAhead)))      // 0.18.0 D-114
	lines, at = mm.mapRow(o, sv, lines, at, MapRowQuakes, "Quakes -", mm.mapPicker(o, sv, MapRowQuakes, quakeFeedLabel(mm.mapQuakeFeed)))                     // 0.18.0 D-122
	lines, at = mm.mapRow(o, sv, lines, at, MapRowTempSource, "Temperature -", mm.mapPicker(o, sv, MapRowTempSource, mm.tempSourceLabel()))                   // 0.18.0 D-93, D-190
	lines, at = mm.mapRow(o, sv, lines, at, MapRowRainDetail, "Rain Day 4+ -", mm.mapPicker(o, sv, MapRowRainDetail, rainDetailLabel(mm.mapRainFull)))        // 0.18.0 D-192
	lines, at = mm.mapRow(o, sv, lines, at, MapRowUVCities, "UV cities -", mm.mapPicker(o, sv, MapRowUVCities, strconv.Itoa(mm.mapUVCities)))                 // 0.18.0 D-202; its cost is a notice while it is chosen (D-23, D-237)
	lines, at = mm.mapRow(o, sv, lines, at, MapRowPropRadius, "NVIS radius -", mm.mapPicker(o, sv, MapRowPropRadius, mm.propRadiusLabel(e)))                  // 0.19.0 D-100: the Propagation mode's near-vertical area
	lines, at = mm.mapRow(o, sv, lines, at, MapRowPropNoise, "RX noise -", mm.mapPicker(o, sv, MapRowPropNoise, propNoiseLabel(mm.mapPropNoise)))             // 0.19.0 D-187: the reference circuit's noise
	lines, at = mm.mapRow(o, sv, lines, at, MapRowPropRefresh, "HF refresh -", mm.mapPicker(o, sv, MapRowPropRefresh, mm.propRefreshLabel()))                 // 0.19.0 D-120: its cost a notice while it is chosen
	lines, at = mm.mapRow(o, sv, lines, at, MapRowPropReadings, "No readings -", mm.mapPicker(o, sv, MapRowPropReadings, noReadingsLabel(mm.mapPropCorrect))) // 0.19.0 D-105: while no station readings are held
	lines, at = mm.mapRow(o, sv, lines, at, MapRowPropStations, "HF stations -", mm.mapPicker(o, sv, MapRowPropStations, stationsLabel(mm.mapPropNoGIRO)))    // 0.19.0 D-214: GIRO's terms a notice beside it
	return lines, at
}

// LayerLines are the MAP - LAYERS group's rows: a picker each, Enabled or
// Disabled, its label padded to the group's longest so the pickers line up -
// ↑↓ walk them, ←→ and space switch the one the cursor is on (HUM LEAD,
// 2026-09-30) - and what they would cost under them. The focused line is the
// layer under the cursor.
func (mm MapModel) LayerLines(o render.Opts, sv MapSettingsView, e MapEnv) ([]string, int) {
	if !sv.LayersShown {
		return nil, 0
	}
	focused := sv.Focus == MapRowLayers
	labelW := 0
	for _, l := range e.Layers { // the registry's (P10-02)
		labelW = max(labelW, render.Width(l.Label+" -"))
	}
	var lines []string
	at := 0
	for i, l := range e.Layers {
		here := focused && i == min(sv.LayerAt, len(e.Layers)-1)
		if here {
			at = len(lines)
		}
		state := "Disabled"
		if mm.layerOn(l.Key, e) {
			state = "Enabled"
		}
		var flash controls.Flash
		if here {
			flash = sv.flashFor(MapRowLayers)
		}
		lines = append(lines, "  "+controls.Mark(o, here)+controls.Label(render.PadTo(l.Label+" -", labelW), here)+"  "+controls.PickerCellW(state, controls.NewArrowChips(o), flash, mapDetailValueW))
	}
	return lines, at
}

// DetailLines are the MAP - DETAIL group's rows: the map's own detail as a
// list, and the action that empties the map's data.
func (mm MapModel) DetailLines(o render.Opts, sv MapSettingsView, lines []string, at int) ([]string, int) {
	if !sv.DetailLevelShown {
		return lines, at
	}
	lines, at = mm.mapRow(o, sv, lines, at, MapRowDetailLevel, "Detail -", mm.mapPickerW(o, sv, MapRowDetailLevel, mm.detailLevelShown(), mapDetailValueW))
	for i, l := range mapDetailLayers() { // A ROW EACH, "← Enabled →" (0.18.0 U1-35)
		state := "Disabled"
		if mm.detailOn(l.key) {
			state = "Enabled"
		}
		lines, at = mm.mapRow(o, sv, lines, at, MapRowDetailBorders+MapRow(i), l.label+" -",
			mm.mapPickerW(o, sv, MapRowDetailBorders+MapRow(i), state, mapDetailValueW)+controls.Support(strings.TrimPrefix(detailShows(l), " ")))
	}
	return mm.mapExtraLines(o, sv, lines, at)
}

// belowFloorText names the size the map needs and the size it has (0.18.0 FR-1.4).
func belowFloorText(has tuimaps.Size) string {
	return "The map needs " + strconv.Itoa(mapMinBody.Cols) + " × " + strconv.Itoa(mapMinBody.Rows) +
		" cells and this window has " + strconv.Itoa(has.Cols) + " × " + strconv.Itoa(has.Rows) + ". What the map would show:"
}

// MapCleared is what "Clear map data" removed: tile files, and zone outlines
// held or cached (0.18.0 W3.8).
type MapCleared struct {
	Files, Zones int
	Err          error
}

// mapClearedMsg is the app's answer to "Clear map data".
type mapClearedMsg struct{ r MapCleared }

// ClearData empties the window's live map's memory on the UI goroutine
// and asks the app for the rest off it: the tile files on disk, the zone
// outlines held and cached (0.18.0 W3.8, W9.5 folded). THE DISK IS NEVER
// TOUCHED HERE (0.18.0 PF-4): the live map lets its disk cache go first, so its
// Purge empties memory alone, and it names the cache again when the app has
// answered. What the live map refused is kept for the answer (IS-M5).
func (mm MapModel) ClearData() (MapModel, tea.Cmd, MapWant) {
	mm.mapPane.clearErr = nil
	if m := mm.mapPane.m; m != nil {
		var off, purged error
		mm.mapPane.call("CacheRoot:off", func() { off = m.CacheRoot("", 0) })
		mm.mapPane.call("Purge", func() { _, purged = m.Purge() })
		if kind, ok := tuimaps.KindOf(purged); ok && kind == tuimaps.CacheRefused {
			purged = nil // the disk was let go first: "no disk to purge" is the memory emptied alone
		}
		mm.mapPane.clearErr, mm.mapPane.diskOff = errors.Join(off, purged), off == nil
	}
	w := MapWant{Settings: MapSettingsWant{Note: "Clearing map data…", NoteRow: MapRowClear, NoteTone: controls.ToneInfo, NoteSet: true, Settled: true}}
	clear := mm.mapHooks.ClearMapData
	if clear == nil {
		return mm.diskBack(), nil, w
	}
	return mm, func() tea.Msg { return mapClearedMsg{r: clear()} }, w
}

// diskBack names the live map's disk cache again after a clear let it go.
func (mm MapModel) diskBack() MapModel {
	m, disk := mm.mapPane.m, mm.mapHooks.MapDisk
	if !mm.mapPane.diskOff || m == nil || disk == nil {
		return mm
	}
	var err error
	mm.mapPane.call("CacheRoot:on", func() { err = disk(m) })
	mm.mapPane.diskOff, mm.mapPane.clearErr = false, errors.Join(mm.mapPane.clearErr, err)
	return mm
}

// applyMapCleared says, beside the row, what went. What could not be
// cleared is a count and the way to the diagnostics, which are told each
// error (IS-M8, 0.18.0 D-124): an OS error names paths in the listener's home.
func (mm MapModel) applyMapCleared(v mapClearedMsg, e MapEnv) (MapModel, MapWant) {
	mm = mm.diskBack()
	failed := errors.Join(v.r.Err, mm.mapPane.clearErr)
	mm.mapPane.clearErr = nil
	note, tone := ClearedNote(v.r), controls.ToneDone
	if partly, ok := mm.PartlyCleared("Clear map data", failed, e); ok {
		note, tone = partly, controls.ToneFail
	}
	return mm, MapWant{Settings: MapSettingsWant{Note: note, NoteRow: MapRowClear, NoteTone: tone, NoteSet: true, Settled: true}}
}

// PartlyCleared is what a clear that left some behind says: a count and the
// way to the diagnostics, which are told each error (IS-M8, 0.18.0 D-124) - an OS
// error names paths in the listener's home - each joined error one failure.
// ok is false when nothing failed.
func (mm MapModel) PartlyCleared(what string, err error, e MapEnv) (string, bool) {
	failed := leafErrors(err)
	if len(failed) == 0 {
		return "", false
	}
	for _, err := range failed { // each to the diagnostics (P10-02)
		mm.problem(what+": "+err.Error(), e)
	}
	key := "ctrl+d"
	if keys := e.Keys["debug"].Keys; len(keys) > 0 {
		key = keys[0]
	}
	return "Partly cleared: " + strconv.Itoa(len(failed)) + " could not be removed - see Diagnostics (" + key + ").", true
}

// maxLeafSteps bounds leafErrors' walk: a clear joins a few errors a store,
// never a thousand.
const maxLeafSteps = 1024

// leafErrors is every error an error holds, joined ones one by one.
func leafErrors(err error) []error {
	var out []error
	stack := []error{err}
	for steps := 0; len(stack) > 0 && steps < maxLeafSteps; steps++ { // each part once (P10-02)
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		joined, ok := e.(interface{ Unwrap() []error })
		switch {
		case ok:
			parts := joined.Unwrap()
			for i := len(parts) - 1; i >= 0; i-- { // pushed last first: taken in order
				stack = append(stack, parts[i])
			}
		case e != nil:
			out = append(out, e)
		}
	}
	return out
}

// mapExtraLines are the maps rows' words: what the map sends, how long it
// keeps its data, and the action that empties it (0.18.0 FR-9.4, FR-3.9).
func (mm MapModel) mapExtraLines(o render.Opts, sv MapSettingsView, lines []string, at int) ([]string, int) {
	focus := sv.Focus
	if focus == MapRowClear {
		at = len(lines)
	}
	lines = append(lines, "  "+controls.Mark(o, focus == MapRowClear)+controls.Label(render.PadTo("Map data -", mapLabelW), focus == MapRowClear)+"  "+o.KeyCap("space")+" clear now")
	return lines, at
}

// ClearedNote says what "Clear map data" removed, under the Map data
// label.
func ClearedNote(r MapCleared) string {
	return "Cleared: " + strconv.Itoa(r.Files) + " tile files and " + strconv.Itoa(r.Zones) + " zone outlines removed."
}
