package mapview

// map_model.go — the map's model (0.19.6 design MS-1): the state the map
// window owns, a field of the Dashboard, and the values it is called with
// and answers in (0.19.6 D-77, D-79, D-81).

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/internal/controls"
	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	"github.com/branden-thompson/watchpost/platform/term"
)

// MapModel is the map's own state, the Dashboard's mapModel field (0.19.6
// D-81): the Dashboard reads it as d.mapModel.mapPane and the rest, and
// calls its methods with an Env it builds (observer_map.go).
type MapModel struct {
	mapPane mapPane
	// mapCloses counts the map's closings: a release carries the count it was
	// scheduled at, so only the newest close's lets the map go (0.18.0 D-221).
	mapCloses uint64
	// mapReleaseAfter is how long the map stays closed before it is let go.
	mapReleaseAfter time.Duration
	// mapChoices are the map's Settings, built from the Config by their own
	// keyed literal (0.19.5 D-14, A-16). Embedded, so mm.mapDesc and the rest
	// read as one of the model's own fields.
	mapChoices
	// mapCost is the last estimate of a refresh's cost, asked in Update and read
	// by the frame (0.18.0 batch 9).
	mapCost   MapCost
	mapKeys   term.KeyMap
	chartKeys term.KeyMap // the Bands chart window's own scope (0.19.0 D-256)
	// ackSeen is the acknowledgement's wording last seen (0.19.0 A-9, W2.5),
	// from Config.PropagationAck at launch and the map's own once it is
	// closed (0.19.6 design MS-1).
	ackSeen int
	// mapHooks is the map's hooks, held once (0.19.6 A-31, D-77): copies of
	// the Dashboard share it, so a hook is changed only by replacing the
	// pointer, never written through it.
	mapHooks *Hooks
}

// MapModal is which of the map's windows is open on top (0.19.6 design MS-2,
// D-79): the Dashboard's modal as the map sees it, mapped in one switch each
// way (observer_map.go).
type MapModal uint8

// The map's windows; MapModalNone is any window that is not the map's.
const (
	MapModalNone MapModal = iota
	MapModalMap
	MapModalPropAck
	MapModalPropChart
	MapModalPropFind
	MapModalPropFreq
)

// MapStation is the station the map draws its service area for.
type MapStation struct {
	Transmitter *snapshot.LocationRef
	RadiusMi    int
}

// MapEnv is what the map reads of the Dashboard, built for each call by
// Dashboard.mapEnv (0.19.6 design MS-2, A-31, D-21): plain values, no size
// derived from them, no hook, and no func field but the Dashboard's own
// clock and tick hook.
type MapEnv struct {
	Window       MapModal
	Shown        bool // the map window is open, on top or under another
	Width        int
	Height       int
	Opts         render.Opts
	ReduceMotion bool
	NoColor      bool
	Surface      frame.Surface
	Pick         frame.Pick
	Station      MapStation
	Layers       []MapLayer
	Keys         term.KeyMap
	Scroll       int // the open window's scroll, lent: MapWant.Scroll returns it
	Now          func() time.Time
	Ticks        func(time.Duration, tea.Msg) tea.Cmd
}

// rows is the open window's body budget, derived as the Dashboard derives
// it (0.19.6 A-31): no size is lent.
func (e MapEnv) rows() int { return frame.ModalRows(e.Height, e.Window == MapModalMap) }

// ceiling is the Map window's body budget.
func (e MapEnv) ceiling() int { return frame.FlushRows(e.Height) }

// cols is the Map window's width.
func (e MapEnv) cols() int { return mapWindowColsAt(e.Width) }

// modalWidth is the open map window's width.
func (e MapEnv) modalWidth() int { return MapWindowWidth(e.Window, e.Width) }

// MapWindowWidth is a map window's width at a terminal's width: the map's
// share of it, or a Propagation window's own.
func MapWindowWidth(w MapModal, width int) int {
	switch w {
	case MapModalMap:
		return mapWindowColsAt(width)
	case MapModalPropAck:
		return propAckWidth
	case MapModalPropChart:
		return propChartWidth
	case MapModalPropFreq:
		return propFreqWidth
	case MapModalPropFind:
		return propFindWidth
	}
	return 0
}

// Lines are one of the map's windows' whole body, unwrapped: the map's own,
// or a Propagation window's; nil for a window that is not the map's.
func (mm MapModel) Lines(w MapModal, o render.Opts, e MapEnv) []string {
	switch w {
	case MapModalMap:
		return mm.mapBodyLines(e)
	case MapModalPropAck:
		return mm.propAckLines(o)
	case MapModalPropChart:
		return mm.propChartLines(o, e)
	case MapModalPropFreq:
		return mm.propFreqLines(o)
	case MapModalPropFind:
		return mm.propFindLines(o)
	}
	return nil
}

// WindowLines is the open map window's whole body, wrapped exactly as the
// window draws it: what its scroll is bounded by (view.go's modalLines).
func (mm MapModel) WindowLines(e MapEnv) []string {
	if e.Window == MapModalNone {
		return nil // not the map's window
	}
	o := e.Opts
	raw, w := mm.Lines(e.Window, o, e), e.modalWidth()
	if e.Window == MapModalMap {
		o.Width = w // measured at the width the map window is drawn at, not the dashboard's
	}
	out, _ := frame.WrapModalRows(raw, min(o.Width, w), e.Window == MapModalMap, e.rows())
	return out
}

// MapSettingsView is what the map's Settings rows read of the Settings
// window (0.19.6 design MS-4): its focus, the layers row's cursor, the
// focused chip's blink as of the call, and whether each of the map's three
// groups is shown, read from the row that opens it.
//
// A FIELD FOR EACH ROW THE MAP ASKS ABOUT, not a mask of all its rows: the
// window's width builds this for every group of every tab, and asking all 31
// rows costs the Settings window's redraw 6 % for three answers (0.19.6
// D-87). A row the map has not asked about has no field to read.
type MapSettingsView struct {
	Focus            MapRow
	LayerAt          int
	Flash            controls.Flash // the focused row's chip blinking now, or controls.FlashNone
	MapsOnShown      bool           // MapRowOn, which opens the MAP group
	LayersShown      bool           // MapRowLayers, the MAP - LAYERS group's one row
	DetailLevelShown bool           // MapRowDetailLevel, which opens the MAP - DETAIL group
}

// flashFor is row id's chip blinking: only the focused row's can be.
func (v MapSettingsView) flashFor(id MapRow) controls.Flash {
	if id != v.Focus {
		return controls.FlashNone
	}
	return v.Flash
}

// MapStep is what the map does once the root has acted on its MapWant
// (0.19.6 design MS-1's split sites, D-79): each a direct call on the model.
type MapStep uint8

// The map's continuations.
const (
	MapStepNone MapStep = iota
	MapStepRender
	MapStepSetPropRender
	MapStepFoundRecentre
	MapStepAckAsk
	MapStepPlaceMoved
	MapStepMenuFocus
)

// MapWant is what the map asks of the Dashboard (0.19.6 design MS-2): every
// field a plain value, applied by Dashboard.applyMapWant after the call, in
// the order the map asked for them.
type MapWant struct {
	Close     bool        // the window on top closed
	Open      MapModal    // a window opened over the map
	Nav       term.Action // a key the Dashboard's selection walks (S5)
	ModalNav  term.Action // a key the open window's scroll walks (S6)
	Scroll    int         // the open window's scroll, when ScrollSet (S7)
	ScrollSet bool
	Then      MapStep // the map's own step once the rest is done
	Settings  MapSettingsWant
}

// MapSettingsWant is what the map asks of the Settings window (0.19.6
// design MS-4): the save's flag, a touch, the layers row's cursor, a note
// beside a row, and the save itself, first or last in the call's batch.
type MapSettingsWant struct {
	Dirty      bool // a display preference changed and is not yet written
	Touched    bool // uiTouched: dirty, and the window settled
	Settled    bool
	LayerAt    int
	LayerAtSet bool
	Note       string
	NoteRow    MapRow
	NoteTone   controls.Tone
	NoteSet    bool
	Save       bool       // the save runs, its command first in the batch
	SaveLast   bool       // and last instead
	Led        [3]tea.Cmd // the call's commands the save leads, in the one batch with it
}

// wantTouched is the map after a Setting changed: the Settings window marks
// it to save and settles (setup_ui.go's uiTouched).
func (mm MapModel) wantTouched() (MapModel, MapWant) {
	return mm, MapWant{Settings: MapSettingsWant{Touched: true}}
}

// wantDirty is the map after a choice the UI's save writes changed: the
// Settings window marks it to save (setup.uiDirty).
func (mm MapModel) wantDirty() (MapModel, MapWant) {
	return mm, MapWant{Settings: MapSettingsWant{Dirty: true}}
}

// and is w with v's asks after it: flags add, and a later ask of a kind
// replaces an earlier one, as a later write did.
func (w MapWant) and(v MapWant) MapWant {
	w.Close = w.Close || v.Close
	if v.Open != MapModalNone {
		w.Open = v.Open
	}
	if v.Nav != "" {
		w.Nav = v.Nav
	}
	if v.ModalNav != "" {
		w.ModalNav = v.ModalNav
	}
	if v.ScrollSet {
		w.Scroll, w.ScrollSet = v.Scroll, true
	}
	if v.Then != MapStepNone {
		w.Then = v.Then
	}
	s, t := &w.Settings, v.Settings
	s.Dirty, s.Touched, s.Settled = s.Dirty || t.Dirty, s.Touched || t.Touched, s.Settled || t.Settled
	if t.LayerAtSet {
		s.LayerAt, s.LayerAtSet = t.LayerAt, true
	}
	if t.NoteSet {
		s.Note, s.NoteRow, s.NoteTone, s.NoteSet = t.Note, t.NoteRow, t.NoteTone, true
	}
	if t.Save {
		s.Save, s.SaveLast, s.Led = true, t.SaveLast, t.Led
	}
	return w
}

// lent is e with the scroll w returns, for what the map reads next in the
// same call (0.19.6 design MS-1's S7: lent, and returned).
func (e MapEnv) lent(w MapWant) MapEnv {
	if w.ScrollSet {
		e.Scroll = w.Scroll
	}
	return e
}

// Press is a key in one of the map's windows (0.19.6 design MS-6): the map's
// answer, what it asks of the Dashboard, and whether the key was the map's.
func (mm MapModel) Press(w MapModal, key tea.KeyPressMsg, e MapEnv) (MapModel, tea.Cmd, MapWant, bool) {
	var cmd tea.Cmd
	var want MapWant
	switch w {
	case MapModalMap:
		return mm.onMapKey(key, e)
	case MapModalPropAck:
		mm, cmd, want = mm.onPropAckKey(key, e)
	case MapModalPropChart:
		mm, cmd, want = mm.onPropChartKey(key)
	case MapModalPropFind:
		mm, cmd, want = mm.onPropFindKey(key, e)
	case MapModalPropFreq:
		mm, cmd, want = mm.onPropFreqKey(key)
	default:
		return mm, nil, MapWant{}, false
	}
	return mm, cmd, want, true
}

// Continue is the map's own step once the Dashboard has done what the
// map asked (0.19.6 design MS-1's split sites): each a direct call.
func (mm MapModel) Continue(s MapStep, e MapEnv) (MapModel, tea.Cmd, MapWant) {
	var cmd tea.Cmd
	switch s {
	case MapStepRender:
		mm = mm.renderMap(e)
	case MapStepSetPropRender:
		mm = mm.setProp(e).renderMap(e)
	case MapStepFoundRecentre:
		mm, cmd = mm.foundRecentre(e)
	case MapStepAckAsk:
		mm, cmd = mm.ackAsked(e)
	case MapStepPlaceMoved:
		mm, cmd = mm.placeMoved(e)
	case MapStepMenuFocus:
		var w MapWant
		mm, w = mm.followMenuFocus(e)
		return mm, nil, w
	}
	return mm, cmd, MapWant{}
}

// Answer is the map's handling of its own messages - its feeds, its clock,
// the Propagation mode's update and answers - each set and drawn in Update
// (0.18.0 D-41); false for a message that is none of them (routeMap).
func (mm MapModel) Answer(msg tea.Msg, e MapEnv) (MapModel, tea.Cmd, MapWant, bool) {
	var cmd tea.Cmd
	var w MapWant
	switch v := msg.(type) {
	case mapClearedMsg:
		mm, w = mm.applyMapCleared(v, e) // 0.18.0 W3.8: Settings says what went
	case mapFeedMsg:
		mm, cmd = mm.applyMapFeed(v, e) // the alerts, set and drawn in Update (0.18.0 D-41)
	case mapRadarMsg:
		mm, cmd = mm.applyMapRadar(v, e) // W8: the radar, set and drawn in Update (0.18.0 D-41)
	case mapRadarAgainMsg:
		mm, cmd = mm.applyRadarAgain(v, e) // 0.18.0 D-204: the hours ahead owed
	case mapTempMsg:
		mm, cmd = mm.applyMapTemp(v, e) // W10: the temperature, set and drawn in Update (0.18.0 D-41)
	case forecastTickMsg:
		mm, cmd = mm.applyForecastTick(v, e) // 0.18.0 D-94: Forecast mode's playback
	case propChartMsg, propReachMsg, propCentreMsg:
		mm = mm.applyPropAnswer(v, e) // W5: the chart, the reach, the centre
	case propAheadMsg:
		mm = mm.applyPropAhead(v, e)
	case propFoundMsg:
		mm, cmd, w = mm.applyPropFound(v, e) // 0.19.0 FR-1.10: a find's answer, kept in Update
	case propUpdatedMsg:
		mm, cmd = mm.applyPropUpdated(v, e) // 0.19.0 W4.1: the Propagation mode's update, kept in Update
	case propTickMsg:
		mm, cmd = mm.applyPropTick(v, e) // 0.19.0 FR-4.10: its refresh
	case mapWorkedMsg:
		mm, cmd = mm.applyMapWorked(v, e) // what a Work command landed is drawn here, in Update (0.18.0 D-41)
	case mapTickMsg:
		mm = mm.applyMapTick(v, e) // 0.18.0 W2.2: the library asked to be drawn now
	case mapReleaseMsg:
		mm = mm.applyMapRelease(v, e) // 0.18.0 D-221: the map closed a while is let go
	case mapViewSettledMsg:
		mm, cmd = mm.applyViewSettled(v, e) // 0.18.0 D-66: the view stood still - its alerts are asked
	default:
		return mm, nil, MapWant{}, false
	}
	return mm, cmd, w, true
}

// mapWindowColsAt is the map window's width at a terminal's width: 85% of
// it (0.19.0 D-194, from 0.18.0 U1-13's 80%), at least a 69-column map and its borders
// (FR-1.4, U1-27), never past the frame. Its own function, so the map's
// sizing reads it without the switch above - whose Help arm leads back to
// the window's height, a cycle P10 forbids (W14, 0.18.0 D-159).
func mapWindowColsAt(width int) int {
	return max(min(width-2, max(width*mapWindowPct/100, mapMinBody.Cols+2)), 10)
}

// mapWindowPct is the Map window's share of the terminal's width (0.19.0 D-194).
const mapWindowPct = 85

// MapAnswers reports whether a message is one of the map's own replies (0.19.6
// design MS-2): unexported, to commands only the map's window issued, so only
// Observer's map can read them, and the router's observerScoped decides by
// the type alone. A type switch on a message already boxed.
func MapAnswers(msg tea.Msg) bool {
	switch msg.(type) {
	case mapWorkedMsg, mapFeedMsg, mapRadarMsg, mapRadarAgainMsg, mapClearedMsg, mapTickMsg, mapViewSettledMsg, // what the map's Work landed, its clock and its settling are owed to Observer's map window
		mapTempMsg, forecastTickMsg, // W10: the temperature, and Forecast mode's playback, are the map window's too
		mapReleaseMsg,               // 0.18.0 D-221: the map's release, due whichever surface is shown
		propUpdatedMsg, propTickMsg, // 0.19.0 W4.1: the Propagation mode's update and its refresh are the map window's
		propChartMsg,  // 0.19.0 W5.1: and its chart's answers
		propFoundMsg,  // 0.19.0 FR-1.10: and a find's answer
		propReachMsg,  // 0.19.0 W5.2: and the frequency's reach
		propAheadMsg,  // 0.19.0 W5.4: and the hour ahead
		propCentreMsg, // 0.19.0 W5.4: and the centre's answer
		mapPanicMsg:   // QA-11: a map command stopped a panic, and the map window is marked failed
		return true
	}
	return false
}
