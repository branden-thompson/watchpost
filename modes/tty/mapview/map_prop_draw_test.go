package mapview

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	ionomaps "github.com/branden-thompson/go-ionomaps"
	tuimaps "github.com/branden-thompson/go-tuimaps"
	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/term"
)

// drawnAt is the moment drawnDash's snapshot is made and its clock reads:
// one in the morning at Oceanside in October, the absorption at its least,
// so the answers that hang on the sun - the LUF, the best frequency - are the
// same at every hour the tests are run.
var drawnAt = time.Date(2026, 10, 11, 8, 0, 0, 0, time.UTC)

// drawnDash is the map in the Propagation mode with a snapshot drawn, its
// clock held at drawnAt.
func drawnDash(t *testing.T) (host, *seam) {
	t.Helper()
	s := &seam{answer: PropagationResult{Snapshot: ttytest.PropSnapAt(drawnAt, 18)}}
	d := propDash(t, s, true)
	d.now = func() time.Time { return drawnAt }
	d, cmd := keyCmd(t, d, "P")
	return runProp(t, d, cmd), s
}

// propGrid is the one Propagation grid handed to the library, and its preset.
func propGrid(t *testing.T, d host) *tuimaps.Grid {
	t.Helper()
	var grids []*tuimaps.Grid
	for _, o := range d.mapModel.mapPane.propGiven {
		if o.Grid != nil {
			grids = append(grids, o.Grid)
		}
	}
	if len(grids) != 1 {
		t.Fatalf("%d Propagation fields handed in; want one, the hour on screen (D-112)", len(grids))
	}
	return grids[0]
}

// TestBothPropagationLayersDrawWithTheirUnits is 0.19.0 W3.1 (FR-1.5, D-24): the
// hour's MUF(3000) is drawn in MHz with its preset and legend; L draws foF2
// in its place; the legend row names the layer drawn.
func TestBothPropagationLayersDrawWithTheirUnits(t *testing.T) {
	d, _ := drawnDash(t)
	g := propGrid(t, d)
	if g.Type.Preset != "muf" || g.Type.Unit != "MHz" || g.Cols != 180 || g.Rows != 90 || g.Values[0] != 18 {
		t.Errorf("the grid is %+v at %v", g.Type, g.Values[0])
	}
	if rows := d.mapModel.scrubRows(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv()); !strings.Contains(ttytest.StripANSI(rows[0]), "MUF(3000) │") || !strings.Contains(ttytest.StripANSI(rows[1]), "MHz │") {
		t.Errorf("the legend does not key MUF(3000) in MHz: %q, %q", ttytest.StripANSI(rows[0]), ttytest.StripANSI(rows[1]))
	}
	d = pressMap(t, d, "L")
	if g = propGrid(t, d); g.Type.Preset != "fof2" || g.Type.Unit != "MHz" || g.Values[0] != 6 {
		t.Errorf("after L the grid is %+v at %v; want foF2", g.Type, g.Values[0])
	}
	if row := ttytest.StripANSI(d.mapModel.scrubRows(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv())[0]); !strings.Contains(row, "foF2 │") {
		t.Errorf("after L the legend row does not key foF2: %q", row)
	}
	if row := ttytest.StripANSI(d.mapModel.propLegendRows(40)[0]); !strings.Contains(row, "foF2, MHz │") { // too narrow for a band a class: one line (0.19.0 D-160)
		t.Errorf("after L the narrow legend row does not key foF2: %q", row)
	}
	if d = pressMap(t, d, "P"); len(d.mapModel.mapPane.propGiven) != 0 {
		t.Errorf("leaving the mode left %d Propagation overlays drawn", len(d.mapModel.mapPane.propGiven))
	}
}

// TestAPropagationFieldCrossesTheSea is 0.19.0 W3.1 (FR-1.6, D-32): the field
// continues over the sea; a cell with no data is no value, never a number.
func TestAPropagationFieldCrossesTheSea(t *testing.T) {
	d, _ := drawnDash(t)
	if g := propGrid(t, d); !g.OverWater {
		t.Error("the Propagation field stops at the shore")
	}
	f := ttytest.PropSnapAt(time.Now(), 9).Now.MUF3000
	f.NoData = ionomaps.Bitset{}
	if g := fieldGrid(f); len(g.Values) != 180*90 || math.IsNaN(g.Values[5]) {
		t.Fatalf("a whole field converted to %d values, the sixth %v", len(g.Values), g.Values[5])
	}
}

// TestEveryPropagationControlIsAnAction is 0.19.0 W2.4 (FR-1.14, D-153, D-155,
// D-156): P, L and U are map actions Help lists and [keys] can rebind; in
// the weather modes L and U do nothing.
func TestEveryPropagationControlIsAnAction(t *testing.T) {
	km := defaultMapKeyMap()
	for act, key := range map[term.Action]string{actMapProp: "P", actMapLayer: "L", actMapRefresh: "U", actMapFind: "/"} {
		if !slices.Equal(km[act].Keys, []string{key}) || !slices.Contains(MapActions, act) || km[act].Help == "" {
			t.Errorf("%s is %+v, listed %v; want %s", act, km[act], slices.Contains(MapActions, act), key)
		}
		if keys, err := mapKeysFrom(term.KeyMap{act: {Keys: []string{"ctrl+t"}}}); err != nil || !slices.Equal(keys[act].Keys, []string{"ctrl+t"}) {
			t.Errorf("[keys] did not rebind %s: %v %v", act, keys[act].Keys, err)
		}
	}
	var help []string
	for _, r := range MapHelpRows(km, false) {
		help = append(help, r.Keys+"  "+r.Help)
	}
	text := strings.Join(help, "\n")
	for _, want := range []string{"L", "U", "Layer", "Refresh"} {
		if !strings.Contains(text, want) {
			t.Errorf("Help does not list %q:\n%s", want, text)
		}
	}
	s := &seam{answer: PropagationResult{Err: errors.New("offline")}}
	d := propDash(t, s, true)
	before := d.mapModel.mapPane.propLayer
	for _, k := range []string{"L", "U"} {
		var cmd tea.Cmd
		d, cmd = keyCmd(t, d, k)
		d = runProp(t, d, cmd)
	}
	if s.count() != 0 || d.mapModel.mapPane.propLayer != before {
		t.Errorf("in a weather mode L and U asked %d times and set the layer to %d", s.count(), d.mapModel.mapPane.propLayer)
	}
}

// TestEachControlsStateIsSaid is 0.19.0 W2.4 (FR-1.14): the chips say the layer
// drawn and that the mode is on; the status says an update in flight.
func TestEachControlsStateIsSaid(t *testing.T) {
	d, _ := drawnDash(t)
	chips := ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv()))
	for _, want := range []string{"L] MUF(3000)", "U] Refresh Now", "P] Propagation On"} {
		if !strings.Contains(chips, want) {
			t.Errorf("the chips %q do not say %q", chips, want)
		}
	}
	if d = pressMap(t, d, "L"); !strings.Contains(ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())), "L] foF2") {
		t.Errorf("after L the chips say %q", ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())))
	}
	busy := &seam{wait: true}
	d, _ = keyCmd(t, propDash(t, busy, true), "P")
	if !strings.Contains(ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())), "asking") {
		t.Errorf("an update in flight is not said: %q", ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())))
	}
	_ = d.mapModel.stopPropagation(d.mapEnv()) // its context ended: the waiting seam returns
}

// TestURefreshesNowUnderTheThrottle is 0.19.0 W2.4 (D-120, D-156): U asks for an
// update now; while one is in flight it asks nothing more; the library's
// early answer is said with its reason.
func TestURefreshesNowUnderTheThrottle(t *testing.T) {
	d, s := drawnDash(t)
	early := ttytest.PropSnapAt(time.Now().UTC().Truncate(time.Minute), 18)
	early.Reason = ionomaps.TooSoon
	s.mu.Lock()
	s.answer = PropagationResult{Snapshot: early}
	s.mu.Unlock()
	d, cmd := keyCmd(t, d, "U")
	if d = runProp(t, d, cmd); s.count() != 2 {
		t.Fatalf("U asked %d in all; want a second ask", s.count())
	}
	if !strings.Contains(ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())), "too soon") {
		t.Errorf("the early answer's reason is not said: %q", ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())))
	}
	held := &seam{wait: true}
	d, _ = keyCmd(t, propDash(t, held, true), "P")
	d, cmd = keyCmd(t, d, "U")
	if cmd != nil && len(propMsgs(cmd)) > 0 || d.mapModel.mapPane.propSess.busy != true {
		t.Error("U with an update in flight asked again")
	}
	_ = d.mapModel.stopPropagation(d.mapEnv())
}

// TestThePropagationModesFocusPointsPlaceTheCursor is 0.19.0 D-362 for the four
// D-110 named, as the map draws them for the Dashboard's cursor to find
// (0.19.6 D-22): the chart's target with the row pointer, the place finder's
// and the frequency's fields with the caret, and an hour ahead the map's
// words under the picture. That the cursor goes where these marks are is the
// root's cursor tests'.
func TestThePropagationModesFocusPointsPlaceTheCursor(t *testing.T) {
	d := chartDash(t)
	g := d.opts().Glyphs()
	chart := pressMap(t, d, "B")
	if !slices.ContainsFunc(chart.modalLines(), func(l string) bool { _, ok := frame.FocusMark(l, g.Pointer); return ok }) {
		t.Error("the chart draws no row pointer on its target")
	}
	for key, want := range map[string]MapModal{"/": MapModalPropFind, "F": MapModalPropFreq} {
		w := pressMap(t, d, key)
		if w.modal != want {
			t.Fatalf("%s opened window %d", key, w.modal)
		}
		if !slices.ContainsFunc(w.modalLines(), func(l string) bool { return strings.Contains(l, g.Cursor) }) {
			t.Errorf("%s: the field draws no caret", key)
		}
	}
	ahead, _, _ := d.handleMapKey(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift})
	lines, under := ahead.modalLines(), false
	for i := 1; i < len(lines); i++ { // the picture's last row, then words (P10-02)
		if strings.ContainsFunc(lines[i-1], ttytest.IsBraille) && !strings.ContainsFunc(lines[i], ttytest.IsBraille) && strings.TrimSpace(ttytest.StripANSI(lines[i])) != "" {
			under = true
		}
	}
	if !under {
		t.Error("an hour ahead, the map draws no words under its picture")
	}
}
