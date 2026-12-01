package tty

// map_uat1_test.go — 0.18.0 UAT-1's first findings: the window at about 80%
// of the terminal (U1-13), the [A] Description box (U1-7, D-63), the controls
// box with its blinking chips (U1-11), the title that follows the view
// (U1-12, D-64) and the [O] Overlays menu with the map's detail (U1-9, U1-10,
// D-65).

import (
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/third_party/go-studs/rendering"
)

// openMap is the window open at a size with one alert over Oceanside.
func openMap(t testing.TB, cfg Config, w, h int) Dashboard {
	t.Helper()
	if h := configHooks(&cfg); h.MapFeed == nil {
		h.MapFeed = boxFeed(-117.6, -117.1, false)
	}
	d := mapDash(t, cfg)
	m, _ := d.Update(tea.WindowSizeMsg{Width: w, Height: h})
	d, _ = pressKey(m.(Dashboard), "g")
	return feedAndSettle(t, d)
}

func bodyText(d Dashboard) string {
	return ttytest.StripANSI(strings.Join(d.mapModel.mapBodyLines(d.mapEnv()), "\n"))
}

// TestTheMapWindowLeavesTheDashboardInSight is U1-13 as D-194 widens it: on
// a large terminal the window is 85% of its width, so the dashboard shows
// either side, and inside the insets top and bottom; on a small one it still
// leaves the 69×12 map room (FR-1.4).
func TestTheMapWindowLeavesTheDashboardInSight(t *testing.T) {
	d := openMap(t, Config{}, 133, 44)
	if w := d.modalWidth(); w != 133*85/100 {
		t.Errorf("at 133 columns the window is %d wide; want 85%%, %d", w, 133*85/100)
	}
	if rows := len(strings.Split(ttytest.StripANSI(d.renderModal(d.opts())), "\n")); rows > 44-frame.TopInset-frame.BottomInset {
		t.Errorf("at 44 rows the window is %d tall; past the insets' %d", rows, 44-frame.TopInset-frame.BottomInset)
	}
	small := openMap(t, Config{MapDescription: "off"}, 80, 24)
	if !small.mapModel.mapFits(small.mapEnv()) {
		t.Errorf("at 80×24 the map is %+v, under the floor", small.mapModel.mapBodySize(small.mapEnv()))
	}
}

// TestTheDescriptionBoxWaitsForA is U1-7 and D-63 as D-87 amends it (UAT-2
// U2-4): the box is closed when the map opens; A opens it, a box over the
// map's upper left with its words in the window's first rows and the map
// around it; A closes it; the next open is closed again.
func TestTheDescriptionBoxWaitsForA(t *testing.T) {
	d := openMap(t, Config{}, 133, 44)
	if strings.Contains(bodyText(d), "Oceanside, CA - Currently:") {
		t.Fatal("the box is open on opening (D-87: it waits for A)")
	}
	d = pressCode(d, 'A', "A")
	lines := strings.Split(bodyText(d), "\n")
	if !strings.Contains(lines[0], "Description") {
		t.Fatalf("the first row is %q, not the Description box", lines[0])
	}
	first := -1
	for i, l := range lines {
		if strings.Contains(l, "Oceanside, CA - Currently:") {
			first = i
			break
		}
	}
	if first < 0 || first > 2 {
		t.Errorf("the description starts on row %d; D-63 keeps it in the first rows", first)
	}
	if !strings.ContainsFunc(lines[first], func(r rune) bool { return r >= 0x2800 && r <= 0x28ff }) {
		t.Errorf("the box's row carries no map beside it: %q", lines[first])
	}
	if !strings.Contains(ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())), "Description") {
		t.Error("the status line has no Description chip")
	}
	d = pressCode(d, 'A', "A")
	if strings.Contains(bodyText(d), "Oceanside, CA - Currently:") {
		t.Error("A did not close the box")
	}
	d = pressCode(d, 'A', "A")
	d, _ = pressKey(d, "g")
	d, _ = pressKey(d, "g")
	if strings.Contains(bodyText(d), "Oceanside, CA - Currently:") {
		t.Error("the next open opened the box (D-87: closed on every open)")
	}
	instead := openMap(t, Config{MapDescription: "instead"}, 133, 44)
	if strings.Contains(bodyText(instead), "┌─ Description") || !strings.Contains(bodyText(instead), "Oceanside, CA - Currently:") {
		t.Error("instead of the picture, the words are not the full text")
	}
}

// TestTheControlsBoxBlinksThePressedKey is U1-11: a box over the map's lower
// right shows the map's keys, and the one pressed blinks, as the other chips
// do, until the tick after its blink ends.
func TestTheControlsBoxBlinksThePressedKey(t *testing.T) {
	t.Setenv("TERM", "xterm-256color") // a blink is an inversion: it shows only in colour
	rendering.SetColorEnabledForTest(true)
	t.Cleanup(rendering.ResetColorEnabledForTest)
	d := openMap(t, Config{}, 133, 44)
	text := bodyText(d)
	for _, want := range []string{"Controls", "←", "→", "↑", "↓", "+", "-"} {
		if !strings.Contains(text, want) {
			t.Errorf("the controls box does not show %q", want)
		}
	}
	before := strings.Join(d.mapModel.controlsBox(d.mapEnv()), "\n")
	m, _ := d.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m.(Dashboard)
	if d.mapModel.mapPane.flash != actMapPanRight || !d.tickNeeded() {
		t.Fatalf("→ blinks %q (tick needed %v)", d.mapModel.mapPane.flash, d.tickNeeded())
	}
	if strings.Join(d.mapModel.controlsBox(d.mapEnv()), "\n") == before {
		t.Error("the pressed chip is drawn as it was")
	}
	d.mapModel.mapPane.flashEnd = time.Now().Add(-time.Millisecond)
	d = d.applyTick()
	if d.mapModel.mapPane.flash != "" {
		t.Error("the blink did not end on the tick after it expired")
	}
}

// TestTheTitleNamesWhatIsInView is U1-12 and D-64: the title names the view
// by scale, from the app's namer, with the selected place while it is in
// view.
func TestTheTitleNamesWhatIsInView(t *testing.T) {
	namer := func(_ tuimaps.LonLat, widthKm float64) string {
		switch {
		case widthKm < 80:
			return "Oceanside, CA"
		case widthKm < 700:
			return "Southern California"
		}
		return "California"
	}
	d := openMap(t, Config{Map: &Hooks{MapAreaName: namer}}, 133, 44)
	if got := d.mapModel.Title(d.mapEnv()); got != "Map · Southern California · Oceanside, CA" {
		t.Errorf("at the state scale the title is %q", got)
	}
	for range 3 {
		d = pressCode(d, '+', "+")
	}
	if got := d.mapModel.Title(d.mapEnv()); got != "Map · Oceanside, CA" {
		t.Errorf("zoomed in the title is %q", got)
	}
	for range 12 {
		m, _ := d.Update(tea.KeyPressMsg{Code: tea.KeyRight})
		d = m.(Dashboard)
	}
	if got := d.mapModel.Title(d.mapEnv()); strings.Contains(got, "· Oceanside, CA") && got != "Map · Oceanside, CA" {
		t.Errorf("panned away, the title still names the place: %q", got)
	}
	if got := MapModel.Title(envOf(openMap(t, Config{}, 133, 44))); got != "Map · Oceanside, CA" {
		t.Errorf("with no namer the title is %q, want the place", got)
	}
}

// TestTheOverlaysMenuSwitchesLayersAndDetail is U1-9, U1-10 and D-65: O opens
// a menu of the weather layers and the map's detail; while it is open it owns
// ↑↓ and space; the detail opens weather-first; a switch reaches the library
// and is written with the map's Settings.
func TestTheOverlaysMenuSwitchesLayersAndDetail(t *testing.T) {
	calls := &[]string{}
	d := mapDash(t, Config{MapLayers: alertLayers, Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)}})
	d.mapModel.mapPane.calls = calls
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	joined := strings.Join(*calls, " ")
	for _, want := range []string{"SetDetail:full", "Layers:roads:on", "Layers:minor-roads:off", "Layers:borders:on", "Layers:names:on", "Layers:rail:off"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the map was not built weather-first (D-67, D-79): no %s in %v", want, *calls)
		}
	}
	d = pressCode(d, 'O', "O")
	text := bodyText(d)
	for _, want := range []string{"OVERLAYS", "Alert Areas", "Warnings", "Statements", "Preset:", "Standard", "Major roads", "Rail from county zoom", "Parks from", "Place names"} {
		if !strings.Contains(text, want) {
			t.Errorf("the menu does not list %q", want)
		}
	}
	centre, _ := d.mapModel.mapPane.m.Centre()
	var rows []string
	for i := range d.mapModel.overlayRows(d.mapEnv()) {
		rows = append(rows, d.mapModel.overlayRows(d.mapEnv())[i].key)
	}
	for range slices.Index(rows, "roads") {
		m, _ := d.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		d = m.(Dashboard)
	}
	if now, _ := d.mapModel.mapPane.m.Centre(); now != centre {
		t.Error("↓ panned the map while the menu was open")
	}
	*calls = nil
	m, _ := d.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	d = m.(Dashboard)
	if !strings.Contains(strings.Join(*calls, " "), "Layers:roads:off") {
		t.Errorf("space on Major roads did not reach the library: %v", *calls)
	}
	if on, ok := d.uiForSave().MapDetail["roads"]; !ok || on {
		t.Errorf("the choice is not written with the map's Settings: %v", d.uiForSave().MapDetail)
	}
	d = pressCode(d, 'O', "O")
	if strings.Contains(bodyText(d), "Parks from") {
		t.Error("O did not close the menu")
	}
}

// msgsOf runs a command, and a batch's commands, and returns what they say.
//
// A TIMER IS NOT WAITED OUT, AND NOTHING ELSE IS ABANDONED. A tea.Tick's
// command sleeps its interval, and these tests do not look for it past a
// moment. Every other command runs to its end: a short fixed budget per
// command would drop the late ones silently - and under -race the radar's
// decode takes ~600 ms, so its answer would be dropped while its goroutine
// kept writing the map the test then reads. A command that does not end
// within cmdLimit fails the test, loudly.
func msgsOf(t *testing.T, cmd tea.Cmd) []tea.Msg {
	t.Helper()
	if cmd == nil {
		return nil
	}
	limit := cmdLimit
	if isTimer(cmd) {
		limit = 200 * time.Millisecond
	}
	out := make(chan tea.Msg, 1)
	go func() { out <- cmd() }()
	select {
	case msg := <-out:
		if batch, ok := msg.(tea.BatchMsg); ok {
			var all []tea.Msg
			for _, c := range batch {
				all = append(all, msgsOf(t, c)...)
			}
			return all
		}
		return []tea.Msg{msg}
	case <-time.After(limit):
		if limit != cmdLimit {
			return nil // a timer, not waited out
		}
		t.Fatalf("a command did not end within %v: %s", cmdLimit, cmdName(cmd))
		return nil
	}
}

// cmdLimit is how long msgsOf waits for a command that is not a timer: far
// past any honest one, so reaching it is a hang, not a slow machine.
const cmdLimit = 30 * time.Second

// isTimer: the command is bubbletea's Tick or Every, which sleep by design.
func isTimer(cmd tea.Cmd) bool {
	n := cmdName(cmd)
	return strings.HasPrefix(n, "charm.land/bubbletea/v2.Tick.") || strings.HasPrefix(n, "charm.land/bubbletea/v2.Every.")
}

func cmdName(cmd tea.Cmd) string {
	if f := runtime.FuncForPC(reflect.ValueOf(cmd).Pointer()); f != nil {
		return f.Name()
	}
	return "?"
}

// TestADetailSwitchChangesThePictureAndIsSaved: switching a detail layer in
// the menu redraws the map without it, and the choice is written at once -
// there is no Settings window to close.
func TestADetailSwitchChangesThePictureAndIsSaved(t *testing.T) {
	var saved UIPrefs
	d := mapDash(t, Config{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)}})
	d.cfg.SetUI = func(p UIPrefs) error { saved = p; return nil }
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	before := strings.Join(d.mapModel.mapPane.lines, "\n")
	d = pressCode(d, 'O', "O")
	var keys []string
	for _, r := range d.mapModel.overlayRows(d.mapEnv()) {
		keys = append(keys, r.key)
	}
	d.mapModel.mapPane.menuAt = slices.Index(keys, "borders")
	m, cmd, ok := d.handleMapKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if !ok {
		t.Fatal("space in the menu was not handled")
	}
	d = settleMap(t, m)
	if strings.Join(d.mapModel.mapPane.lines, "\n") == before {
		t.Error("switching the borders off left the picture as it was")
	}
	for _, msg := range msgsOf(t, cmd) {
		if _, ok := msg.(uiSavedMsg); ok && saved.MapDetail != nil && !saved.MapDetail["borders"] {
			return
		}
	}
	t.Errorf("the switch was not written: %+v", saved.MapDetail)
}
