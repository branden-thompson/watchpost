package mapview

// map_api.go — what the root calls the map by, beside the nine arms and the
// keys (0.19.6 design MS-6): the model built from the file's words and given
// back as them, and the model at each moment the Dashboard has one for it -
// a new size, new data, a return to its window, its close, the tick and
// Reduce motion.

import (
	"maps"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/internal/controls"
	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/term"
)

// NewMapModel is the map's model as the Dashboard is built: its hooks, its
// Settings read from the file's words, and its two keymaps with the
// listener's overrides. Nil hooks are a map with none.
func NewMapModel(h *Hooks, w MapWords, overrides term.KeyMap) (MapModel, error) {
	mapKeys, err := mapKeysFrom(overrides)
	if err != nil {
		return MapModel{}, err
	}
	chartKeys, err := chartKeysFrom(overrides)
	if err != nil {
		return MapModel{}, err
	}
	if h == nil {
		h = &noHooks // every read sees nil, as an unset Config field did
	}
	return MapModel{mapHooks: h, mapChoices: mapChoicesOf(w), mapKeys: mapKeys, chartKeys: chartKeys, mapReleaseAfter: mapReleaseAfter, ackSeen: w.PropagationAck}, nil
}

// Saved is the map's Settings as the file has them, the values the map draws
// by (0.18.0 U2-61), and the acknowledgement's wording last seen.
func (mm MapModel) Saved() MapWords {
	return MapWords{
		Maps:           mapsKey(mm.mapsOff),
		Description:    mm.mapDesc.Key(),
		Scale:          mm.mapScale.Key(),
		NearbyKm:       mm.mapNearbyKm,
		RadarSource:    radarSourceKey(mm.mapRadarIEM),
		TempSource:     tempSourceKey(mm.mapTempNDFD),
		RainDetail:     rainDetailKey(mm.mapRainFull),
		UVCities:       mm.mapUVCities,
		PropRadius:     mm.mapPropRadiusKm,
		PropNoise:      propNoiseKey(mm.mapPropNoise),
		PropRefresh:    propRefreshKey(mm.mapPropRefresh),
		PropNoReadings: noReadingsKey(mm.mapPropCorrect),
		PropStations:   stationsKey(mm.mapPropNoGIRO),
		ColourDepth:    mapDepthKey(mm.mapDepth),
		PlaybackMs:     playbackKey(mm.mapPlayback),
		RadarAhead:     mm.mapRadarAhead,
		QuakeFeed:      mm.mapQuakeFeed,
		Layers:         mm.layerChoices(),
		Detail:         choicesOf(mm.mapDetailChoice),
		DetailLevel:    mm.mapDetailLevel.String(),
		PropagationAck: mm.ackSeen,
	}
}

// Resized is the map at the terminal's new size (0.18.0 D-45's size row):
// bound again, since the least zoom depends on the size, marked moved so its
// alerts are asked once it settles (D-66), and drawn at the window's new
// size, in Update (D-41).
func (mm MapModel) Resized(e MapEnv) (MapModel, tea.Cmd) {
	mm, settle := mm.boundMap(e).viewMoved(e)
	return mm.renderMap(e), settle
}

// SnapshotLanded is the map once new data has landed (0.18.0 D-45's data
// row): its alerts asked again, one ask in flight (D-157), its radar once its
// loop has stood two minutes (D-85), and its temperature as it stands or the
// hour turns (W10). The three commands come back apart, for the Dashboard's
// one batch.
func (mm MapModel) SnapshotLanded(e MapEnv) (next MapModel, feed, radar, temp tea.Cmd) {
	mm, feed = mm.requestFeed().askFeed(e)
	mm, radar = mm.refreshRadar(e)
	mm, temp = mm.refreshTemp(e)
	return mm, feed, radar, temp
}

// Resumed is the map returned to (0.18.0 D-107): drawn again, its work asked for,
// and what has stood - its radar, its temperature - asked again. A map never
// built has nothing to resume.
func (mm MapModel) Resumed(e MapEnv) (MapModel, tea.Cmd) {
	if mm.mapPane.m == nil {
		return mm, nil
	}
	mm = mm.renderMap(e)
	mm, radar := mm.refreshRadar(e)
	mm, temp := mm.refreshTemp(e)
	return mm, tea.Batch(mm.mapWorkCmd(e), radar, temp)
}

// Redrawn is the map drawn again for a change it draws by and does not hold,
// the units (0.18.0 D-45's units row): the description's distances follow.
func (mm MapModel) Redrawn(e MapEnv) MapModel { return mm.renderMap(e) }

// Closed is the map once its window has gone from the stack (0.18.0 D-162): the app
// told, nothing fetched for a map no longer shown (0.19.0 FR-4.2), and its release
// scheduled (0.18.0 D-221), carrying the count of closings it was scheduled at.
func (mm MapModel) Closed(e MapEnv) (MapModel, tea.Cmd) {
	if mm.mapHooks.MapClosed != nil {
		mm.mapHooks.MapClosed()
	}
	mm = mm.stopPropagation(e)
	mm.mapCloses++
	return mm, frame.TickAfter(e.Ticks, mm.mapReleaseAfter, mapReleaseMsg{gen: mm.mapCloses})
}

// Blinking reports whether a pressed control's blink is lit, the controls'
// (0.18.0 U1-11) or the Overlays menu's picker's (D-147): the frame changes when it
// ends, with no message arriving.
func (mm MapModel) Blinking() bool {
	return mm.mapPane.flash != "" || mm.mapPane.menuFlash != controls.FlashNone
}

// Tick is the map on the frame's tick: a blink whose time is up ends, the
// controls' on the tick after it expires (0.18.0 U1-11), the menu's picker's as
// Settings' does (D-147), each read on the model's clock.
func (mm MapModel) Tick(now func() time.Time) MapModel {
	if mm.mapPane.flash != "" && !frame.ClockOf(now).Before(mm.mapPane.flashEnd) {
		mm.mapPane.flash = ""
	}
	if mm.mapPane.menuFlash != controls.FlashNone && !frame.ClockOf(now).Before(mm.mapPane.menuFlashEnd) {
		mm.mapPane.menuFlash = controls.FlashNone
		mm.mapPane.gen++
	}
	return mm
}

// ClearMarks ends the map's pressed chips' marks, as a key arrives under
// Reduce motion.
func (mm MapModel) ClearMarks() MapModel {
	mm.mapPane.flash, mm.mapPane.menuFlash = "", controls.FlashNone
	return mm
}

// MotionChanged is the map once Reduce motion is switched: on, a playing
// forecast stops where it is, and the library's map takes the choice at its
// next frame.
func (mm MapModel) MotionChanged(e MapEnv) MapModel {
	if e.ReduceMotion {
		mm.mapPane.fcPlaying, mm.mapPane.fcGen = false, mm.mapPane.fcGen+1
	}
	return mm.applyMotion(e)
}

// applyMotion hands the map the listener's choice; the same answer again
// changes nothing.
func (mm MapModel) applyMotion(e MapEnv) MapModel {
	m := mm.mapPane.m
	if m == nil {
		return mm
	}
	on := e.ReduceMotion
	mm.mapPane.call("ReduceMotion", func() { m.ReduceMotion(on) })
	return mm
}

// MapNotice is one of the map's Settings notices (0.18.0 D-237): the Setting it is
// about, its words and their tone, whether it shows now, and the widest words
// it can hold, which its slot keeps room for so nothing moves as notices come
// and go.
type MapNotice struct {
	Label, Text string
	Tone        controls.Tone
	Shown       bool
	Room        string
}

// Notices are the Maps tab's: what Open-Meteo bills, Rain Day 4+, and while
// their rows are focused the UV cities' asks and the HF refresh and stations.
func (mm MapModel) Notices(focus MapRow) [5]MapNotice {
	return [5]MapNotice{
		{Label: "Temperature", Text: meteredNote, Tone: controls.ToneWarn, Shown: !mm.mapTempNDFD},
		{Label: "Rain Day 4+", Text: rainFullNote, Tone: controls.ToneWarn, Shown: mm.mapRainFull},
		{Label: "UV cities", Text: uvCitiesNote(mm.mapUVCities), Tone: controls.ToneInfo, Shown: focus == MapRowUVCities, Room: uvCitiesNote(uvCityChoices[len(uvCityChoices)-1])},
		{Label: "HF refresh", Text: propRefreshNote(mm.mapPropRefresh), Tone: controls.ToneInfo, Shown: focus == MapRowPropRefresh, Room: propRefreshNote(refreshEvery10)},
		{Label: "HF stations", Text: stationsNote(mm.mapPropNoGIRO), Tone: controls.ToneInfo, Shown: focus == MapRowPropStations, Room: stationsNote(false)},
	}
}

// LayersNotice is the Map Layers tab's (0.19.0 D-364): what the layers cost, kept
// room for the largest estimate.
func (mm MapModel) LayersNotice() MapNotice {
	head, detail := costWarningParts(mm.mapCost)
	worstHead, worstDetail := costWarningParts(worstMapCost)
	return MapNotice{Label: "Map layers", Text: strings.TrimSpace(head + " " + detail), Tone: controls.ToneWarn, Shown: true, Room: worstHead + " " + worstDetail}
}

// worstMapCost is the largest estimate the layers' notice is kept room for.
var worstMapCost = MapCost{Bytes: 999_900_000, Requests: 99_999}

// Keys is the map window's own keymap, the listener's overrides applied: the
// keys it binds while it is open (0.18.0 D-61).
func (mm MapModel) Keys() term.KeyMap { return mm.mapKeys }

// KeysInto writes the map's keys into out as its role binds them (0.18.0 D-61,
// 0.19.0 D-195) - [ and ] only where the role steps through the places - and the
// Bands chart's own scope (D-256): what Help lists for the map.
func (mm MapModel) KeysInto(out term.KeyMap, e MapEnv) {
	placeKeys := mm.mapRole(e).placeKeys
	for act, bind := range mm.mapKeys { // the map window's own scope (P10-02)
		if placeKeys || (act != actMapPrev && act != actMapNext) {
			out[act] = bind
		}
	}
	maps.Copy(out, mm.ChartKeys())
}

// HelpNotes are Help's lines on the map's picture: the outline digits
// keyed (AX-8) and, outside --ascii, that the picture is braille and the
// remedy for a font without it (0.18.0 F-191); none with the map off.
func (mm MapModel) HelpNotes(ascii bool) []string {
	if mm.mapsOff {
		return nil
	}
	notes := []string{"", " " + outlineKeyHelp()}
	if ascii {
		return notes
	}
	return append(notes, "", " "+mapBrailleNote)
}

// TilesHeld is the tiles the map holds on disk, for the Status window's map
// drawing data's title: "  (tiles held … of …)", or nothing with no map or
// no disk cache.
func (mm MapModel) TilesHeld() string {
	if m := mm.mapPane.m; m != nil {
		if disk := m.CacheUse().Disk; disk.Limit > 0 {
			return "  (tiles held " + render.HumanBytes(disk.Held) + " of " + render.HumanBytes(disk.Limit) + ")"
		}
	}
	return ""
}

// AppendStatusNotes is words with the map's notes as they stand (0.18.0 D-159) and,
// while a Propagation snapshot is held, its live offset beside its typical
// value (0.19.0 FR-5.4): the Status window's words about the map.
func (mm MapModel) AppendStatusNotes(words []string, e MapEnv) []string {
	words = append(words, mm.mapNotesNow(e)...)
	if s := mm.mapPane.propSnap; s != nil {
		words = append(words, propOffsetWords(s.Offset))
	}
	return words
}

// AlertsShown reports whether the Description box is open over the map
// (0.19.0 D-365), which the cursor's words start in (A-107 (12)).
func (mm MapModel) AlertsShown() bool { return mm.mapPane.alertsOn }

// SwitchMaps is the map with Maps switched: on, or off, when g says so and
// builds nothing (0.18.0 W1.8).
func (mm MapModel) SwitchMaps() MapModel {
	mm.mapsOff = !mm.mapsOff
	return mm
}

// StationMoved is the map once the station's place or reach has changed
// (0.19.0 D-195): a built map whose role draws the service area follows it.
func (mm MapModel) StationMoved(e MapEnv) MapModel {
	if mm.mapPane.m == nil || !mm.mapRole(e).zone {
		return mm
	}
	return mm.followSelection(e).setZone(e)
}
