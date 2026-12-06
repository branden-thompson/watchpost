package mapview

// map_host_test.go — the map's tests' host (0.19.6 D-109, design MS-7): what
// the Dashboard is to the map, standing in for it where the map's own tests
// run. It lends the map an Env and applies what the map asks as
// observer_map.go does, keeps the windows as a stack as the Dashboard does
// (0.18.0 D-106, D-107), offers a key to the map's window first and then to its own
// bindings (F-184), and after every message keeps the reader's place and runs
// the nine arms in the Dashboard's order (MS-5). It names nothing of the
// root's, so it moves with the map.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	"github.com/branden-thompson/watchpost/platform/term"
)

// hostConfig is what a map test builds its host with: the fields of the
// Dashboard's Config the map reads, under the Config's names.
type hostConfig struct {
	Version      string
	Map          *Hooks
	KeyOverrides term.KeyMap
	MapLayers    []MapLayer
	Transmitter  *snapshot.LocationRef
	NoColor      bool
	ASCII        bool
	ReduceMotion bool
	Units        string
	Clock        string
	// Save is where the host writes the map's Settings when the map asks it
	// to, as the Dashboard writes them to the file (its SetUI).
	Save func(Words) error

	ServiceRadiusMi   int
	PropagationAck    int
	Maps              string
	MapDescription    string
	MapScale          string
	MapNearbyKm       int
	MapLayerChoice    map[string]bool
	MapDetailChoice   map[string]bool
	MapDetailLevel    string
	MapRadarSource    string
	MapRadarAhead     int
	MapQuakeFeed      string
	MapTempSource     string
	MapRainDetail     string
	MapUVCities       int
	MapPropRadius     int
	MapPropNoise      string
	MapPropRefresh    string
	MapPropNoReadings string
	MapPropStations   string
	MapColourDepth    string
	MapPlaybackMs     int
}

// words is the map's Settings as the host's Config has them.
func (c hostConfig) words() Words {
	return Words{
		Maps: c.Maps, Description: c.MapDescription, Scale: c.MapScale, NearbyKm: c.MapNearbyKm,
		Layers: c.MapLayerChoice, Detail: c.MapDetailChoice, DetailLevel: c.MapDetailLevel,
		RadarSource: c.MapRadarSource, RadarAhead: c.MapRadarAhead, QuakeFeed: c.MapQuakeFeed,
		TempSource: c.MapTempSource, RainDetail: c.MapRainDetail, UVCities: c.MapUVCities,
		PropRadius: c.MapPropRadius, PropNoise: c.MapPropNoise, PropRefresh: c.MapPropRefresh,
		PropNoReadings: c.MapPropNoReadings, PropStations: c.MapPropStations,
		ColourDepth: c.MapColourDepth, PlaybackMs: c.MapPlaybackMs, PropagationAck: c.PropagationAck,
	}
}

// hostOther is a window over the map that is not one of the map's - Details,
// say - which the map sees as none of its own while it stays shown under it.
const hostOther Window = 0xff

// hostStacked is a window under the one shown, and where its scroll was left.
type hostStacked struct {
	window Window
	scroll int
}

// host is the Dashboard as the map sees it: the window shown and the stack
// under it, the size, the selection, the surface on screen, the display
// choices and the clock, and the map's model.
type host struct {
	mapModel     Model
	cfg          hostConfig
	keys         term.KeyMap
	width        int
	height       int
	modal        Window
	modalScroll  int
	under        []hostStacked
	resumed      Window
	snap, recent *snapshot.Snapshot
	lookupRef    *snapshot.LocationRef
	selected     int
	surface      frame.Surface
	units        render.Units
	clockFmt     render.Clock
	reduceMotion bool
	uiDirty      bool   // a Setting changed and is not yet written
	note         string // the note the map last asked the Settings window to show beside its row
	now          func() time.Time
	ticks        func(time.Duration, tea.Msg) tea.Cmd
	pendingCmd   tea.Cmd
}

// hostKeys are the Dashboard's bindings the map reads from its Env (the
// scroll keys an acknowledgement passes on, the diagnostics' key) and the
// ones the host answers itself: its own, as the Dashboard's keymap has them.
func hostKeys() term.KeyMap {
	return term.KeyMap{
		"debug":      {Keys: []string{"ctrl+d"}, Help: "Diagnostics"},
		"nav-up":     {Keys: []string{"up"}, Help: "Navigate"},
		"nav-down":   {Keys: []string{"down"}, Help: "Navigate"},
		"alert-prev": {Keys: []string{"left"}, Help: "Previous Alert"},
		"alert-next": {Keys: []string{"right"}, Help: "Next Alert"},
		"close":      {Keys: []string{"esc"}, Help: "Close"},
		"units-f":    {Keys: []string{"f"}, Help: "°F"},
		"units-c":    {Keys: []string{"c"}, Help: "°C"},
		hostMapKey:   {Keys: []string{"g"}, Help: "Map"},
	}
}

// hostMapKey opens and closes the map window, as the Dashboard's own key does.
const hostMapKey term.Action = "map.toggle"

// newHost is the host at 80x24 with the map's model built from cfg, as the
// Dashboard is built.
func newHost(cfg hostConfig) (host, error) {
	keys, _, err := term.Merge(hostKeys(), cfg.KeyOverrides)
	if err != nil {
		return host{}, err
	}
	mm, err := New(cfg.Map, cfg.words(), cfg.KeyOverrides)
	if err != nil {
		return host{}, err
	}
	h := host{mapModel: mm, cfg: cfg, keys: keys, width: 80, height: 24, now: time.Now,
		units: render.UnitsByKey(cfg.Units), clockFmt: render.ClockByKey(cfg.Clock), reduceMotion: cfg.ReduceMotion}
	h.cfg.Map = nil
	return h, nil
}

// mapEnv is what the map reads of the host, for one call: the Dashboard's
// lending (observer_map.go).
func (h host) mapEnv() Env {
	w := h.modal
	if w == hostOther {
		w = WindowNone
	}
	return Env{
		Window:       w,
		Shown:        h.mapShown(),
		Width:        h.width,
		Height:       h.height,
		Opts:         h.opts(),
		ReduceMotion: h.reduceMotion,
		NoColor:      h.cfg.NoColor,
		Surface:      h.surface,
		Pick:         frame.Pick{Snap: h.snap, Recent: h.recent, Lookup: h.lookupRef, Selected: h.selected},
		Station:      Station{Transmitter: h.cfg.Transmitter, RadiusMi: h.cfg.ServiceRadiusMi},
		Layers:       h.cfg.MapLayers,
		Keys:         h.keys,
		Scroll:       h.modalScroll,
		Now:          h.now,
		Ticks:        h.ticks,
	}
}

// opts is the layout's options, sized as the Dashboard sizes them: the
// terminal less its padding and the recent rail's gutter.
func (h host) opts() render.Opts {
	raw := max(h.width-5, 40)
	return render.Opts{Width: raw - 2, Units: h.units, Clock: h.clockFmt, ASCII: h.cfg.ASCII}
}

// mapShown reports whether the map window is open: shown, or in the stack
// under the window shown.
func (h host) mapShown() bool {
	if h.modal == WindowMap {
		return true
	}
	for _, s := range h.under { // the stack (P10-02)
		if s.window == WindowMap {
			return true
		}
	}
	return false
}

// modalMax is the open window's body budget.
func (h host) modalMax() int { return frame.ModalRows(h.height, h.modal == WindowMap) }

// windowText is the open map window as the map draws it for the Dashboard to
// frame: its title and its tab's words (view.go's map window), and its body
// wrapped as drawn, without colour (0.19.6 D-22: what the Dashboard's View
// shows of the map, the frame aside).
func windowText(h host) string { return ttytest.StripANSI(windowDrawn(h)) }

// windowDrawn is windowText with its colour: a blink is an inversion, seen
// only in colour.
func windowDrawn(h host) string {
	e := h.mapEnv()
	return h.mapModel.Title(e) + "  " + h.mapModel.BadgeWords(e) + "\n" + strings.Join(h.modalLines(), "\n")
}

// modalLines is the open window's whole body, wrapped as it is drawn.
func (h host) modalLines() []string { return h.mapModel.WindowLines(h.mapEnv()) }

// hostIdle is a message the Dashboard reads that the map does not answer,
// as the visualiser's tick: it passes through the words' place and the
// night as every message does, and changes nothing else.
type hostIdle struct{}

// hostSaved is the host's write's answer, as the Dashboard's uiSavedMsg.
type hostSaved struct {
	words Words
	err   error
}

// saveCmd writes the map's Settings as they stand, when a Setting changed
// and a save is set: the Dashboard's uiApplyCmd.
func (h host) saveCmd() tea.Cmd {
	if !h.uiDirty || h.cfg.Save == nil {
		return nil
	}
	save, words := h.cfg.Save, h.mapModel.Saved()
	return func() tea.Msg { return hostSaved{words: words, err: save(words)} }
}

// hostSnapshot lands a watchlist snapshot, as the Dashboard's SnapshotMsg
// does; hostRecent the RECENT one.
type (
	hostSnapshot struct{ Snap *snapshot.Snapshot }
	hostRecent   struct{ Snap *snapshot.Snapshot }
)

// Update is a message routed as the Dashboard routes it, the window returned
// to resumed, and the nine arms run, in the Dashboard's order (MS-5). The host
// is no tea.Model, so it draws no frame: what the Dashboard draws is the
// root's tests'.
func (h host) Update(msg tea.Msg) (host, tea.Cmd) {
	place, keep := h.mapModel.WordsPlace(msg, h.mapEnv())
	next, cmd := h.route(msg)
	mm, w := next.mapModel.FollowReader(msg, place, keep, next.mapEnv())
	next.mapModel = mm
	next, cmd = next.applyMapWant(w, cmd)
	next, resumeCmd := next.resume()
	e, mm := next.mapEnv(), next.mapModel
	mm = mm.MapPanicked(e)
	mm, mapCmd := mm.ArmMapTick(e)
	mm = mm.FollowNight(e)
	mm, chartCmd := mm.ArmPropChart(e)
	mm, reachCmd := mm.ArmPropReach(e)
	mm, aheadCmd := mm.ArmPropAhead()
	mm, centreCmd := mm.ArmPropCentre(e)
	mm, optsCmd := mm.ArmPropOptions(e)
	mm, refreshCmd := mm.ArmPropRefresh(e)
	next.mapModel = mm
	return next, tea.Batch(cmd, resumeCmd, mapCmd, chartCmd, reachCmd, aheadCmd, centreCmd, optsCmd, refreshCmd)
}

// route sends one message to its handler, as the Dashboard's route does.
func (h host) route(msg tea.Msg) (host, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		h.width, h.height = v.Width, v.Height
		if h.modal == WindowMap {
			mm, settle := h.mapModel.Resized(h.mapEnv())
			h.mapModel = mm
			return h, settle
		}
		return h, nil
	case hostSnapshot:
		h.snap = v.Snap
		if h.selected >= h.pick().PriorityRows()+len(h.pick().RecentList()) && h.lookupRef == nil {
			h.selected = 0
		}
		if h.modal == WindowMap {
			mm, feed, radar, temp := h.mapModel.SnapshotLanded(h.mapEnv())
			h.mapModel = mm
			return h, tea.Batch(feed, radar, temp)
		}
		return h, nil
	case hostRecent:
		h.recent = v.Snap
		return h, nil
	case tea.KeyPressMsg:
		return h.key(v)
	case hostSaved, hostIdle:
		return h, nil
	case frame.TickMsg:
		h.mapModel = h.mapModel.Tick(h.now) // the map's blinks end on the frame's tick (0.18.0 U1-11, D-147)
		return h, nil
	}
	mm, cmd, w, ok := h.mapModel.Answer(msg, h.mapEnv())
	if !ok && Answers(msg) {
		return h, nil // a reply the steps after it read, as the map's panic (QA-11)
	}
	if !ok {
		panic(fmt.Sprintf("the map's test host routes no %T: the Dashboard's handling of it is the root's tests'", msg))
	}
	h.mapModel = mm
	return h.applyMapWant(w, cmd)
}

// pick is the selection's ingredients.
func (h host) pick() frame.Pick {
	return frame.Pick{Snap: h.snap, Recent: h.recent, Lookup: h.lookupRef, Selected: h.selected}
}

// key is a key press: the map's window takes what it binds, a Propagation
// window every key, and the rest goes to the host's own bindings (0.18.0 F-184).
func (h host) key(k tea.KeyPressMsg) (host, tea.Cmd) {
	if h.reduceMotion {
		h.mapModel = h.mapModel.ClearMarks()
	}
	switch h.modal {
	case WindowPropAck, WindowPropChart, WindowPropFind, WindowPropFreq:
		h, cmd, _ := h.mapKey(h.modal, k)
		return h, cmd
	case WindowMap:
		if next, cmd, ok := h.mapKey(WindowMap, k); ok {
			return next, cmd
		}
	}
	act, bound := h.keys.Lookup(k.String())
	if !bound {
		return h, nil
	}
	switch act {
	case "close":
		return h.close().takeCmd()
	case hostMapKey:
		return h.toggleMap().takeCmd()
	case "units-f", "units-c":
		h.units = render.UnitF
		if act == "units-c" {
			h.units = render.UnitC
		}
		if h.modal == WindowMap {
			h.mapModel = h.mapModel.Redrawn(h.mapEnv()) // 0.18.0 D-45's units row
		}
		return h, nil
	}
	return h.handleNav(act), nil
}

// mapKey is a key put to one of the map's windows and its asks applied.
func (h host) mapKey(w Window, k tea.KeyPressMsg) (host, tea.Cmd, bool) {
	mm, cmd, want, ok := h.mapModel.Press(w, k, h.mapEnv())
	h.mapModel = mm
	h, cmd = h.applyMapWant(want, cmd)
	return h, cmd, ok
}

// handleMapKey is the open map window's keys, as the Dashboard's window
// table names them.
func (h host) handleMapKey(k tea.KeyPressMsg) (host, tea.Cmd, bool) {
	return h.mapKey(WindowMap, k)
}

// withMap is the host with the map's answer to a Settings row: its model,
// and what it asked; the Settings window's own state is the root's.
func (h host) withMap(mm Model, w Want) host {
	h.mapModel = mm
	h, _ = h.applyMapAsks(w, nil)
	return h
}

// selectedLocation is the place the selection resolves to.
func (h host) selectedLocation() *snapshot.Location { return h.pick().Location() }

// recentLocations is the RECENT list as the table draws it.
func (h host) recentLocations() []snapshot.Location { return h.pick().RecentList() }

// modalWidth is the open map window's width.
func (h host) modalWidth() int { return Width(h.modal, h.width) }

// takeCmd is the host and the command queued with it.
func (h host) takeCmd() (host, tea.Cmd) {
	cmd := h.pendingCmd
	h.pendingCmd = nil
	return h, cmd
}

// toggleMap opens the map window, or closes it when it is open.
func (h host) toggleMap() host {
	if h.modal == WindowMap {
		return h.close()
	}
	h = h.open(WindowMap)
	mm, cmd, built := h.mapModel.Opened(h.mapEnv())
	h.mapModel = mm
	if built {
		h.pendingCmd = cmd
	}
	return h
}

// open shows w: new to the stack scrolled to the top, one already in it where
// it was left (0.18.0 D-106, D-107).
func (h host) open(w Window) host {
	was := h.mapShown()
	at := -1
	for i, s := range h.under { // the stack (P10-02)
		if s.window == w {
			at = i
		}
	}
	switch {
	case w == WindowNone:
		h.under = nil
	case w == h.modal:
	case at >= 0:
		h.modal, h.modalScroll, h.resumed = w, h.under[at].scroll, w
		h.under = h.under[:at:at]
		return h.tellMapClosed(was)
	case h.modal != WindowNone:
		h.under = append(append(make([]hostStacked, 0, len(h.under)+1), h.under...), hostStacked{h.modal, h.modalScroll})
	}
	h.modal, h.modalScroll = w, 0
	return h.tellMapClosed(was)
}

// close dismisses the window shown: back to the one under it, or to none.
func (h host) close() host {
	was := h.mapShown()
	if n := len(h.under); n > 0 {
		below := h.under[n-1]
		h.under = h.under[: n-1 : n-1]
		h.modal, h.modalScroll, h.resumed = below.window, below.scroll, below.window
		return h.tellMapClosed(was)
	}
	h.under, h.modal, h.modalScroll = nil, WindowNone, 0
	return h.tellMapClosed(was)
}

// tellMapClosed closes the map's model once its window is gone from the
// stack: the app told and its release scheduled (0.18.0 D-162, D-221).
func (h host) tellMapClosed(was bool) host {
	if !was || h.mapShown() {
		return h
	}
	mm, release := h.mapModel.Closed(h.mapEnv())
	h.mapModel = mm
	h.pendingCmd = tea.Batch(h.pendingCmd, release)
	return h
}

// resume draws the map again, and asks again what has stood, when the
// update returned to its window (0.18.0 D-107).
func (h host) resume() (host, tea.Cmd) {
	r := h.resumed
	h.resumed = WindowNone
	if r != WindowMap || h.modal != WindowMap {
		return h, nil
	}
	mm, cmd := h.mapModel.Resumed(h.mapEnv())
	h.mapModel = mm
	return h, cmd
}

// handleNav walks the selection across the two tables.
func (h host) handleNav(act term.Action) host {
	switch act {
	case "nav-up":
		if h.selected > 0 {
			h.selected--
		}
	case "nav-down":
		if h.selected < h.pick().PriorityRows()+len(h.pick().RecentList())-1 {
			h.selected++
		}
	}
	return h
}

// handleModalNav scrolls the window shown.
func (h host) handleModalNav(act term.Action) host {
	switch act {
	case "nav-up":
		h.modalScroll = max(0, h.modalScroll-1)
	case "nav-down":
		h.modalScroll = min(h.modalScroll+1, max(0, len(h.modalLines())-h.modalMax()))
	}
	return h
}

// applyMapWant does what the map asked, then the map's own step and what that
// step asks, as the Dashboard's applyMapWant does.
func (h host) applyMapWant(w Want, cmd tea.Cmd) (host, tea.Cmd) {
	h, cmd = h.applyMapAsks(w, cmd)
	if w.Then == StepNone {
		return h, cmd
	}
	mm, then, more := h.mapModel.Continue(w.Then, h.mapEnv())
	h.mapModel = mm
	h, then = h.applyMapAsks(more, then)
	return h, tea.Batch(cmd, then)
}

// applyMapAsks does what the map asked, in the Dashboard's order: the window
// stack, the selection, the scroll, and the save, first or last in the
// call's batch. A touch is the one ask out of that order: it marks the window
// dirty beside Dirty, first, where the Dashboard settles it after the scroll.
// The host keeps a note's text; its row and tone, the layers row and the
// settle are the Settings window's, the Dashboard's, which a map test reads
// through the root's tests.
func (h host) applyMapAsks(w Want, cmd tea.Cmd) (host, tea.Cmd) {
	s := w.Settings
	if s.Dirty || s.Touched {
		h.uiDirty = true
	}
	if s.NoteSet {
		h.note = s.Note
	}
	if w.Close {
		h = h.close()
		cmd = tea.Batch(cmd, h.pendingCmd)
		h.pendingCmd = nil
	}
	if w.Open != WindowNone {
		h = h.open(w.Open)
		cmd = tea.Batch(cmd, h.pendingCmd)
		h.pendingCmd = nil
	}
	if w.Nav != "" {
		h = h.handleNav(w.Nav)
	}
	if w.ModalNav != "" {
		h = h.handleModalNav(w.ModalNav)
	}
	if w.ScrollSet {
		h.modalScroll = w.Scroll
	}
	if s.Save {
		save := h.saveCmd()
		h.uiDirty = false
		if s.SaveLast {
			cmd = tea.Batch(cmd, save)
		} else {
			cmd = tea.Batch(save, cmd, s.AfterSave[0], s.AfterSave[1], s.AfterSave[2]) // one batch, the save first, as the Dashboard batches it
		}
	}
	return h, cmd
}

// withModel is h with its map model replaced by mm, the answer of one of the
// model's methods called with h's Env: the result folded back.
func withModel(h host, mm Model) host {
	h.mapModel = mm
	return h
}

// envOf is h's map model and the Env it is called with, for a method
// expression on what a helper returns.
func envOf(h host) (Model, Env) { return h.mapModel, h.mapEnv() }

// mapHost is the host at 133x44 with a placed location and maps on, the map's
// library map embedded.
func mapHost(t testing.TB, cfg hostConfig) host {
	t.Helper()
	if cfg.Version == "" {
		cfg.Version = "0.18.0-test"
	}
	if cfg.Map == nil {
		cfg.Map = &Hooks{}
	}
	if cfg.Map.NewMap == nil {
		hooks := *cfg.Map
		hooks.NewMap = ttytest.EmbeddedMap
		cfg.Map = &hooks
	}
	h, err := newHost(cfg)
	if err != nil {
		t.Fatal(err)
	}
	h, _ = h.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	h, _ = h.Update(hostSnapshot{Snap: ttytest.PlacedSnap()})
	t.Cleanup(h.mapModel.Release)
	return h
}

// pressKey is a key pressed on the host.
func pressKey(h host, key string) (host, tea.Cmd) {
	msg := tea.KeyPressMsg{Code: rune(key[0]), Text: key}
	if key == "esc" {
		msg = tea.KeyPressMsg{Code: tea.KeyEscape}
	}
	return h.Update(msg)
}
