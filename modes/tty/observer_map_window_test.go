package tty

// observer_map_window_test.go — the map window as the Dashboard opens,
// routes and draws it (0.19.6 D-109): its key, its frame and title, what Help
// lists, and what the Dashboard draws of the map, read through the map's
// exported entry points.

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"
	"github.com/mattn/go-runewidth"

	"github.com/branden-thompson/watchpost/internal/allocpin"
	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/declset"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	"github.com/branden-thompson/watchpost/platform/term"
	"github.com/branden-thompson/watchpost/third_party/go-studs/rendering"
)

// TestTheMapKeyOpensAndClosesTheWindow is W1.1 (FR-1.1): g opens the map
// window and closes it again, and esc closes it too.
func TestTheMapKeyOpensAndClosesTheWindow(t *testing.T) {
	d := mapDash(t, Config{})
	d, _ = dashKey(d, "g")
	if d.modal != modalMap {
		t.Fatalf("g opened %s, want the map", modalName(d.modal))
	}
	if !strings.Contains(ttytest.StripANSI(d.View().Content), "Map · Oceanside, CA") {
		t.Errorf("the window is not titled with the place:\n%s", ttytest.StripANSI(d.View().Content))
	}
	d, _ = dashKey(d, "g")
	if d.modal != modalNone {
		t.Errorf("a second g left %s open", modalName(d.modal))
	}
	d, _ = dashKey(d, "g")
	d, _ = dashKey(d, "esc")
	if d.modal != modalNone {
		t.Errorf("esc left %s open", modalName(d.modal))
	}
}

// TestHelpListsTheMapKey is W1.1 (FR-1.1): the key is a keymap action Help
// shows.
func TestHelpListsTheMapKey(t *testing.T) {
	d := mapDash(t, Config{})
	help := strings.Join(d.helpLines(d.opts()), "\n")
	if !strings.Contains(help, "g ") || !strings.Contains(help, "Map") {
		t.Errorf("Help does not list the map key:\n%s", help)
	}
}

// TestAKeysOverrideRebindsTheMap is W1.1 (FR-1.1): [keys] rebinds it.
func TestAKeysOverrideRebindsTheMap(t *testing.T) {
	d := mapDash(t, Config{KeyOverrides: term.KeyMap{actMap: {Keys: []string{"G"}, Help: "Map"}}})
	d, _ = dashKey(d, "g")
	if d.modal == modalMap {
		t.Error("g still opens the map after it was rebound")
	}
	d, _ = dashKey(d, "G")
	if d.modal != modalMap {
		t.Errorf("the rebound key opened %s, want the map", modalName(d.modal))
	}
}

// TestTheFrameDrawsTheSettledMap is the Dashboard's half of
// TestTheMapIsDrawnInUpdate (0.19.6 D-83): the map opened and its work run as
// Bubble Tea runs it, the frame prints the picture.
func TestTheFrameDrawsTheSettledMap(t *testing.T) {
	d := mapDash(t, Config{})
	d, cmd := dashKey(d, "g")
	d = settleDash(t, d, cmd)
	if !strings.ContainsFunc(ttytest.StripANSI(d.View().Content), func(r rune) bool { return r > 0x2800 && r <= 0x28ff }) {
		t.Error("the window prints no braille after the map settled")
	}
}

// mapDrawing are the map's entry points the Dashboard's frame calls (0.19.6
// D-83): each draws or reads what Update already worked out. The list is the
// map's testdata, which the map's TestTheMapIsDrawnInUpdate runs whole with the
// library's recorder on (red team RR F1).
func mapDrawing(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile("mapview/testdata/frame-drawing.txt")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, l := range strings.Split(string(b), "\n") { // bounded by the file (P10-02)
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			names = append(names, l)
		}
	}
	if len(names) < 10 {
		t.Fatalf("COULD NOT RUN: the frame's drawing list holds %d names", len(names))
	}
	return names
}

// frameMapCalls are the map's methods the frame calls: every method a
// Dashboard or Router method reached from View calls on a map model.
func frameMapCalls(files []*ast.File) []string {
	decls := map[string]*ast.FuncDecl{}
	for _, f := range files { // bounded by the files (P10-02)
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			decls[recvName(fd)+fd.Name.Name] = fd
		}
	}
	seen, found := map[string]bool{}, map[string]bool{}
	queue := []string{"Dashboard.View", "Router.View"}
	for len(queue) > 0 { // each declaration once (P10-02)
		name := queue[0]
		queue = queue[1:]
		fd := decls[name]
		if seen[name] || fd == nil || fd.Body == nil {
			continue
		}
		seen[name] = true
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				if x, ok := fn.X.(*ast.SelectorExpr); ok && x.Sel.Name == "mapModel" {
					found[fn.Sel.Name] = true
					return true
				}
				queue = append(queue, "Dashboard."+fn.Sel.Name, "Router."+fn.Sel.Name)
			case *ast.Ident:
				queue = append(queue, fn.Name)
			}
			return true
		})
	}
	var out []string
	for m := range found {
		out = append(out, m)
	}
	slices.Sort(out)
	return out
}

// recvName is a method's receiver type and a dot, or nothing for a function.
func recvName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return ""
	}
	t := fd.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		t = s.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name + "."
	}
	return ""
}

// TestTheFrameReachesTheMapOnlyThroughItsDrawing is D-83's guard on the join
// (0.19.6): what the Dashboard's and the Router's View reach of the map is
// its drawing entry points, mapDrawing, so the frame makes no library call
// the map's own test does not hold. Seen failing on a planted frame that lets
// the map go.
func TestTheFrameReachesTheMapOnlyThroughItsDrawing(t *testing.T) {
	planted := "package tty\n\nfunc (d Dashboard) View() string { d.frameBody(); return \"\" }\n\nfunc (d Dashboard) frameBody() { d.mapModel.Release() }\n"
	pf, err := parser.ParseFile(token.NewFileSet(), "planted.go", planted, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := frameMapCalls([]*ast.File{pf}); !slices.Equal(got, []string{"Release"}) {
		t.Fatalf("control: the planted frame reached %v; the walk must find Release", got)
	}
	_, files, err := declset.Tree(".")
	if err != nil {
		t.Fatal(err)
	}
	got, drawing := frameMapCalls(files), mapDrawing(t)
	for _, m := range got {
		if !slices.Contains(drawing, m) {
			t.Errorf("the frame calls the map's %s, which is none of its drawing (mapDrawing): a library call the map's tests do not hold", m)
		}
	}
	if len(got) < 10 {
		t.Errorf("the frame reaches %d of the map's methods %v; the walk has stopped short", len(got), got)
	}
}

// mapAllocBudget pins the map window over the 133×44 fixture: the modal-memo
// HIT (every frame between events - the marquee's ticks keep drawing it) and
// the MISS (a draw, a key), measured and set at × 1.05, as the other pins
// are.
//
// The hit is above the severe window's (1,590): the map's braille lines carry
// their colour spans, and the overlay compositor walks every one. Measured and
// recorded, not optimised (D-53: function before performance). UAT-1's
// boxes (U1-7, U1-11), the Description box and the controls' key caps, are
// more spans for the compositor to walk.
var mapAllocBudget = map[string]float64{"hit": 3_095 * 1.05, "miss": 3_654 * 1.05}

func TestMapFrameAllocBudget(t *testing.T) {
	if raceEnabled {
		t.Skip("allocation counts are measured without the race detector (make alloc-budget)")
	}
	d := mapBench(t)
	if !strings.ContainsRune(d.View().Content, '⠀') && !strings.ContainsAny(d.View().Content, "⣿⠿") {
		t.Fatal("the fixture drew no map: this measures nothing")
	}
	hit := allocpin.Pin(t, "map window hit", 20, func() { _ = d.View().Content })
	miss := allocpin.Pin(t, "map window miss", 20, func() { d.mmemo.ok = false; _ = d.View().Content })
	t.Logf("map window: hit %.0f allocs (budget %.0f) · miss %.0f allocs (budget %.0f)", hit, mapAllocBudget["hit"], miss, mapAllocBudget["miss"])
	if hit > mapAllocBudget["hit"] {
		t.Errorf("the map window (memo hit) allocates %.0f per View(), budget %.0f", hit, mapAllocBudget["hit"])
	}
	if miss > mapAllocBudget["miss"] {
		t.Errorf("the map window (memo miss) allocates %.0f per View(), budget %.0f", miss, mapAllocBudget["miss"])
	}
}

func BenchmarkFrame_133x44_Map(b *testing.B) {
	d := mapBench(b)
	b.ReportAllocs()
	for b.Loop() {
		_ = d.View().Content
	}
}

func TestPropagationFrameAllocBudget(t *testing.T) {
	if raceEnabled {
		t.Skip("allocation counts are measured without the race detector (make alloc-budget)")
	}
	d := propDashBench(t) // that a frame asks nothing of the library is TestAPropagationFrameAsksNoLibrary's (0.19.6 D-22)
	if !strings.Contains(ttytest.StripANSI(d.View().Content), "MODE:") {
		t.Fatal("the fixture drew no Propagation block: this measures nothing")
	}
	for _, colour := range []bool{false, true} {
		rendering.SetColorEnabledForTest(colour)
		name := map[bool]string{false: "", true: " colour"}[colour]
		hit := allocpin.Pin(t, "Propagation window"+name+" hit", 20, func() { _ = d.View().Content })
		miss := allocpin.Pin(t, "Propagation window"+name+" miss", 20, func() { d.mmemo.ok = false; _ = d.View().Content })
		t.Logf("Propagation window%s: hit %.0f allocs (budget %.0f) · miss %.0f allocs (budget %.0f)", name, hit, propAllocBudget["hit"+name], miss, propAllocBudget["miss"+name])
		if hit > propAllocBudget["hit"+name] {
			t.Errorf("the Propagation window%s (memo hit) allocates %.0f per View(), budget %.0f", name, hit, propAllocBudget["hit"+name])
		}
		if miss > propAllocBudget["miss"+name] {
			t.Errorf("the Propagation window%s (memo miss) allocates %.0f per View(), budget %.0f", name, miss, propAllocBudget["miss"+name])
		}
	}
	rendering.SetColorEnabledForTest(false)
}

func BenchmarkFrame_133x44_MapPropagation(b *testing.B) {
	d := propDashBench(b)
	b.ReportAllocs()
	for b.Loop() {
		d.mmemo.ok = false
		_ = d.View().Content
	}
}

// TestHelpFitsWithThePropagationKeys is W2.4: Help with the new rows lists
// every map row and fits the terminal at the floor and at the 133x44 size.
func TestHelpFitsWithThePropagationKeys(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {133, 44}} {
		d := mapDash(t, Config{})
		m, _ := d.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		d = m.(Dashboard).open(modalHelp)
		text := strings.Join(strings.Fields(ttytest.StripANSI(strings.Join(d.modalLines(), " "))), " ") // wrapped at the floor: read as one text
		for _, want := range []string{"R Radar Mode, space Play, </> Forecast Hi-Lo", "⇧← Back, ⇧→ On (an hour in Propagation), n Now", "P Propagation, L Layer, U Refresh, / Find", "+/= Zoom In"} {
			if !strings.Contains(text, want) {
				t.Errorf("%dx%d: Help lacks %q", size[0], size[1], want)
			}
		}
		for _, l := range strings.Split(ttytest.StripANSI(d.View().Content), "\n") {
			if w := len([]rune(l)); w > size[0] {
				t.Errorf("%dx%d: a line of the frame with Help open is %d wide: %q", size[0], size[1], w, l)
			}
		}
	}
}

// TestThePropagationAgeMovesWithTheClock is D-166: the snapshot's age and
// its tone follow the clock with the window open and nothing else changing.
func TestThePropagationAgeMovesWithTheClock(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Minute)
	clock := at.Add(20 * time.Second)
	s := &dashSeam{answer: mapview.PropagationResult{Snapshot: ttytest.PropSnapAt(at, 18)}}
	var asked []string // radar configured, as the app's is: the block under the map is drawn only with its timeline
	d := openDashMap(t, Config{Map: &mapview.Hooks{PropagationUpdate: s.update, MapRadar: dashRadarFeed(t, "MRMS", &asked)}, PropagationAck: ackSeenAny}, 133, 44)
	d.now = func() time.Time { return clock }
	d.ticks = ttytest.HeldTicks
	d, cmd := dashKey(d, "P")
	d = settleDash(t, d, cmd)
	d.mapModel = d.mapModel.ClearMarks() // P's blink spent: the age alone needs the tick now, and the frame is memoised without it
	if !strings.Contains(ttytest.StripANSI(d.View().Content), "(data 30 min old)") {
		t.Fatal("the fixture's grid, valid 30 min before its snapshot, is not said 30 min old")
	}
	if !d.tickNeeded() {
		t.Error("no tick is armed while the age is shown: it would not move")
	}
	clock = at.Add(2*time.Minute + 10*time.Second)
	if view := ttytest.StripANSI(d.View().Content); !strings.Contains(view, "(data 32 min old)") {
		t.Errorf("two minutes on, the frame still says %q", between(view, "COMPUTED", "noise"))
	}
}

// between is the text of s from one mark to the next, for a short message.
func between(s, from, to string) string {
	i := strings.Index(s, from)
	if i < 0 {
		return ""
	}
	j := strings.Index(s[i:], to)
	if j < 0 {
		return s[i:]
	}
	return s[i : i+j]
}

// TestALongTitleGivesWayToTheTab is D-120 in a narrow window: the tab keeps
// its words - the moment and STALE are never hidden (FR-5.4) - and the
// window's title, shortened if it must be, ends before the tab begins.
func TestALongTitleGivesWayToTheTab(t *testing.T) {
	var asked []string
	d := mapDash(t, Config{Map: &mapview.Hooks{MapFeed: alertFeed, MapRadar: dashRadarFeed(t, "MRMS", &asked)},
		MapLayers: []mapview.MapLayer{{Key: mapview.AlertLayer, Label: "Alert areas", On: true}, {Key: mapview.RadarLayer, Label: "Radar", On: true}}})
	d.now = func() time.Time { return time.Date(2026, 8, 24, 1, 0, 0, 0, time.UTC) }
	s := ttytest.PlacedSnap()
	s.Locations[0].Label = "Oceanside, California, far too long a name" // the title names the place the map opens on
	m, _ := d.Update(SnapshotMsg{Snap: s})
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	d, cmd := dashKey(m.(Dashboard), "g")
	d = settleDash(t, d, cmd)
	rows := strings.Split(ttytest.StripANSI(d.mapWindow(d.opts())), "\n")
	top := []rune(strings.TrimRight(rows[0], " "))
	tee := strings.LastIndex(string(top), "┬")
	if tee < 0 || !strings.Contains(rows[1], "  MRMS≈  ") {
		t.Fatalf("at 80 columns the tab is gone:\n%s\n%s", rows[0], rows[1])
	}
	before := strings.TrimRight(string(top)[:tee], "─")
	if !strings.HasPrefix(string(top), "┌── Map") || !strings.HasSuffix(string(top)[:tee], "─") || strings.HasSuffix(before, "┬") {
		t.Errorf("the title runs into the tab: %q", string(top))
	}
	if !strings.Contains(before, "…") {
		t.Errorf("the shortened title %q does not say it was shortened", before)
	}
}

// TestTheRadarBadgeIsATab is D-92 as D-120 redraws it: one line, a tab
// joined to the map frame's top right - the frame's top edge opens into it,
// its bottom edge closes into the frame's right side - reading RADAR DATA,
// the source's chip in its colours, and the frame's time in the listener's
// clock, STALE before it when the newest frame is old. The library's stamp is
// handed to it (go-tuiMaps D-87).
func TestTheRadarBadgeIsATab(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	rendering.SetColorEnabledForTest(true)
	t.Cleanup(rendering.ResetColorEnabledForTest)
	var asked []string
	d := dashRadarMap(t, "MRMS", &asked) // the library's stamp handed to the badge is TestTheLibrarysStampIsTheBadges's
	rows := strings.Split(d.mapWindow(d.opts()), "\n")
	plain := func(i int) string { return strings.TrimRight(ttytest.StripANSI(rows[i]), " ") }
	words := " RADAR DATA    MRMS≈    12:55 AM "
	top, tab, foot := plain(0), plain(1), plain(2)
	at := strings.Index(tab, "│"+words+"│")
	if at < 0 || !strings.HasSuffix(tab, "│"+words+"│") {
		t.Fatalf("the tab's row is %q; want it to end │%s│", tab, words)
	}
	cells := []rune(top)
	col := len([]rune(tab[:at]))
	if col >= len(cells) || string(cells[col]) != "┬" || !strings.HasSuffix(top, "┐") {
		t.Errorf("the frame's top edge is %q; want it to open into the tab with ┬ above its left side", top)
	}
	if !strings.HasSuffix(foot, "└"+strings.Repeat("─", len([]rune(words)))+"┤") {
		t.Errorf("the tab's bottom is %q; want it to close into the frame's right side with ┤", foot)
	}
	if !strings.Contains(rows[1], render.Tok(render.MapRadarMRMSBG)) {
		t.Error("the badge's chip is not in the source's colours")
	}
	d.now = func() time.Time { return time.Date(2026, 8, 24, 1, 30, 0, 0, time.UTC) }
	d.mapModel = d.mapModel.Redrawn(d.mapEnv())
	if tab := ttytest.StripANSI(strings.Split(d.mapWindow(d.opts()), "\n")[1]); !strings.Contains(tab, "STALE 12:55 AM") {
		t.Errorf("an old loop's tab reads %q", tab)
	}
}

func TestTheSourcesChipIsInTheUpperRight(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	rendering.SetColorEnabledForTest(true)
	t.Cleanup(rendering.ResetColorEnabledForTest)
	var asked []string
	for source, ground := range map[string]render.Token{"MRMS": render.MapRadarMRMSBG, "IEM": render.MapRadarIEMBG} {
		d := dashRadarMap(t, source, &asked)
		row := strings.Split(d.mapWindow(d.opts()), "\n")[1] // the tab's row (D-120)
		plain := ttytest.StripANSI(row)
		face := map[string]string{"MRMS": "MRMS≈", "IEM": "IEM"}[source] // MRMS's colours approximate (D-132)
		if !strings.Contains(plain, "  "+face+"    ") || !strings.HasSuffix(strings.TrimRight(plain, " "), "│") {
			t.Errorf("%s: the tab's row is %q, no chip at its right", source, plain)
		}
		if !strings.Contains(row, render.Tok(ground)) {
			t.Errorf("%s: the chip is not on its own ground", source)
		}
	}
}

// TestTheConsoleOpensTheMapOnTheStation is FR-2.1 (D-195): on the console, g
// opens the map window - with no window open and over one - on the station:
// the transmitter set in Settings.
func TestTheConsoleOpensTheMapOnTheStation(t *testing.T) {
	tx := dashStation
	base := NewRouter(mapDash(t, Config{Transmitter: &tx, ServiceRadiusMi: 100}))
	base.active, base.observer.surface = SurfaceBroadcaster, SurfaceBroadcaster
	for _, keys := range [][]string{{"g"}, {"a", "g"}, {"a", "S", "g"}} {
		r := base
		for _, k := range keys {
			r = press(t, r, k)
		}
		t.Cleanup(r.observer.mapModel.Release)
		if r.observer.modal != modalMap {
			t.Errorf("%v on the console: the window shown is %v, not the map", keys, r.observer.modal)
			continue
		}
		o := r.observer
		if drawn := o.mapModel.Title(o.mapEnv()); !strings.Contains(drawn, tx.Label) {
			t.Errorf("%v: the map window does not name the station, %s, it is on:\n%s", keys, tx.Label, drawn) // the centre on the station is TestTheServiceAreaIsAlwaysDrawn's (0.19.6 D-22)
		}
	}
}

// TestTheMapWindowLeavesTheDashboardInSight is U1-13 as D-194 widens it: on
// a large terminal the window is 85% of its width, so the dashboard shows
// either side, and inside the insets top and bottom; on a small one it still
// leaves the 69×12 map room (FR-1.4).
func TestTheMapWindowLeavesTheDashboardInSight(t *testing.T) {
	d := openDashMap(t, Config{}, 133, 44)
	if w := d.modalWidth(); w != 133*85/100 {
		t.Errorf("at 133 columns the window is %d wide; want 85%%, %d", w, 133*85/100)
	}
	if rows := len(strings.Split(ttytest.StripANSI(d.renderModal(d.opts())), "\n")); rows > 44-frame.TopInset-frame.BottomInset {
		t.Errorf("at 44 rows the window is %d tall; past the insets' %d", rows, 44-frame.TopInset-frame.BottomInset)
	}
}

// TestTheMapRunsBorderToBorder is U1-27: the map window has no inset - the
// map's cells begin at the left border and end at the right one, and the map
// is as wide as the window less its borders.
func TestTheMapRunsBorderToBorder(t *testing.T) {
	d := openDashMap(t, Config{MapDescription: "off"}, 133, 44) // that the map is the window less its borders is TestTheMapIsTheWindowLessItsBorders's
	braille := func(r rune) bool { return r >= 0x2800 && r <= 0x28ff }
	for _, row := range strings.Split(ttytest.StripANSI(d.renderModal(d.opts())), "\n") {
		cells := []rune(strings.TrimSpace(row))
		// A row of picture at both borders (the top row ends in the library's
		// own furniture, the stale word and the time, which is fine).
		if len(cells) > 3 && cells[0] == '│' && braille(cells[1]) && braille(cells[len(cells)-2]) {
			return
		}
	}
	t.Fatal("no map row runs from the left border to the right one")
}

// TestTheRouterClosesObserversMap: the app closes the map through the model
// the program ends with.
func TestTheRouterClosesObserversMap(t *testing.T) {
	var lib *tuimaps.Map // the library's map, as the hook builds it (0.19.6 D-22)
	build := func(s tuimaps.Size) (*tuimaps.Map, error) {
		m, err := ttytest.EmbeddedMap(s)
		lib = m
		return m, err
	}
	d := mapDash(t, Config{Map: &mapview.Hooks{NewMap: build}})
	d, _ = dashKey(d, "g")
	if lib == nil {
		t.Fatal("control: opening the map built no library map")
	}
	r := NewRouter(d)
	r.CloseMap()
	if err := lib.Recentre(tuimaps.LonLat{Lon: -100, Lat: 40}); err == nil {
		t.Error("the map still moves after the router closed it")
	}
}

// TestARecentPlacesAlertsReachTheMap is U1-14: a place selected from RECENT /
// SEARCHED holds its alerts in the recent snapshot, not the watchlist's; the
// map is asked with them, so their areas are drawn.
func TestARecentPlacesAlertsReachTheMap(t *testing.T) {
	var asked mapview.MapAsk
	d := mapDash(t, Config{Map: &mapview.Hooks{MapFeed: func(_ context.Context, ask mapview.MapAsk) mapview.MapFeed { asked = ask; return mapview.MapFeed{} }}})
	ny := snapshot.Location{Label: "New York, NY", Lat: 40.71, Lon: -74.01,
		Alerts: []snapshot.Alert{{ID: "ny1", Event: "Heat Advisory", Severity: "Moderate"}}}
	m, _ := d.Update(RecentSnapshotMsg{Snap: &snapshot.Snapshot{Locations: []snapshot.Location{ny}}})
	d = m.(Dashboard)
	d.selected = d.numPriority() // the first RECENT row
	if loc := d.selectedLocation(); loc == nil || loc.Label != "New York, NY" {
		t.Fatalf("the selection is %v, not the recent place", loc)
	}
	d, cmd := dashKey(d, "g")
	settleDash(t, d, cmd) // the map's asks, run as Bubble Tea runs them
	found := false
	if asked.Snap != nil {
		for _, l := range asked.Snap.Locations {
			for _, a := range l.Alerts {
				found = found || a.ID == "ny1"
			}
		}
	}
	if !found {
		t.Error("the map was asked without the recent place's alerts, so none is drawn")
	}
	if n := len(ttytest.PlacedSnap().Locations); asked.Snap == nil || len(asked.Snap.Locations) != n+1 {
		got := -1
		if asked.Snap != nil {
			got = len(asked.Snap.Locations)
		}
		t.Errorf("the ask holds %d locations; want the watchlist's %d and the selected recent place", got, n)
	}
}

// TestMapWindowGoldens pins the window at each width the plan names, with
// one alert on the map, every piece of work landed, and the boxes over it as
// they open (UAT-1: the Description box, the controls).
func TestMapWindowGoldens(t *testing.T) {
	for _, size := range []struct{ w, h int }{{80, 24}, {120, 40}, {133, 44}} {
		t.Run(strconv.Itoa(size.w), func(t *testing.T) {
			d := goldenDashWith(t, false, &mapview.Hooks{NewMap: ttytest.EmbeddedMap, MapFeed: alertFeed})
			m, _ := d.Update(tea.WindowSizeMsg{Width: size.w, Height: size.h})
			d, cmd := dashKey(m.(Dashboard), "g")
			d = settleDash(t, d, cmd)
			frame := ttytest.StripANSI(d.View().Content)
			if strings.IndexFunc(frame, func(r rune) bool { return r > 0x2800 && r <= 0x28ff }) < 0 {
				t.Fatal("no map in the frame: this pins nothing")
			}
			checkWidthGolden(t, "map-"+strconv.Itoa(size.w)+"x"+strconv.Itoa(size.h)+".golden", frame, size.w)
		})
	}
}

// TestTheCursorStandsOnTheAcknowledgement is the Dashboard's half of
// TestTheCursorIsPlacedOnTheAcknowledgement (0.19.6 D-22): the terminal
// cursor stands, steady, at the start of the window's first words; once it
// closes the cursor leaves it for the map's words (D-362).
func TestTheCursorStandsOnTheAcknowledgement(t *testing.T) {
	d := openDashMap(t, Config{Map: &mapview.Hooks{SavePropagationAck: func(int) error { return nil }}}, 133, 44)
	d, _ = dashKey(d, "P")
	if d.modal != modalPropAck {
		t.Fatalf("P opened %s; want the acknowledgement", modalName(d.modal))
	}
	v := d.View()
	if v.Cursor == nil {
		t.Fatal("no cursor on the acknowledgement")
	}
	lines := strings.Split(ttytest.StripANSI(v.Content), "\n")
	if v.Cursor.Y >= len(lines) {
		t.Fatalf("the cursor is on row %d of %d", v.Cursor.Y, len(lines))
	}
	row := []rune(lines[v.Cursor.Y])
	if v.Cursor.X >= len(row) || row[v.Cursor.X] == ' ' || (v.Cursor.X > 0 && !strings.ContainsRune(" "+frame.Sides, row[v.Cursor.X-1])) {
		t.Errorf("the cursor is at %d,%d on %q; want the start of the window's first words", v.Cursor.X, v.Cursor.Y, string(row))
	}
	if v.Cursor.Blink {
		t.Error("the cursor blinks")
	}
	on := *v.Cursor // the frame's cursor is set in place: keep this one's value
	closed, _ := dashKey(d, "esc")
	if c := closed.View().Cursor; c == nil || (c.X == on.X && c.Y == on.Y) {
		t.Errorf("after the acknowledgement closed the cursor is %v; want it on the map's words", c)
	}
}

// TestTheMapsBlinkKeepsATick is the Dashboard's half of
// TestTheControlsBoxBlinksThePressedKey and TestTheMenuBlinkKeepsATickUntilItEnds
// (0.19.6 D-22): while the map's pressed chip blinks a tick is kept armed,
// nothing else needing one, and the tick after the blink's time ends it.
func TestTheMapsBlinkKeepsATick(t *testing.T) {
	at := time.Date(2026, 8, 24, 1, 0, 0, 0, time.UTC)
	d := openDashMap(t, Config{}, 133, 44)
	d.now = func() time.Time { return at }
	d.setTicker(nil)
	if d.tickNeeded() {
		t.Fatal("control: something else keeps a tick armed here, so this test proves nothing")
	}
	m, _ := d.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m.(Dashboard)
	if !d.mapModel.Blinking() || !d.tickNeeded() {
		t.Fatalf("→ blinks %v with tick needed %v; want both", d.mapModel.Blinking(), d.tickNeeded())
	}
	d.now = func() time.Time { return at.Add(time.Second) } // past the blink's 350 ms
	if d = d.applyTick(); d.mapModel.Blinking() {
		t.Error("the blink did not end on the tick after it expired")
	}
}

// TestTheMapFrameNeverOverflows is the Dashboard's half of
// TestEverySizeShowsAStatedStateAndNeverOverflows (0.19.6 D-22): from 20x10
// to 200x80, with the map open, no line of the map's window is wider than
// the terminal.
func TestTheMapFrameNeverOverflows(t *testing.T) {
	d := openDashMap(t, Config{}, 133, 44)
	for w := 20; w <= 200; w += 9 {
		for h := 10; h <= 80; h += 7 {
			m, _ := d.Update(tea.WindowSizeMsg{Width: w, Height: h})
			sized := m.(Dashboard) // the window: the whole frame's fit is the frame's tests
			for _, l := range strings.Split(ttytest.StripANSI(sized.renderModal(sized.opts())), "\n") {
				if n := runewidth.StringWidth(l); n > w {
					t.Fatalf("%dx%d: a line is %d wide", w, h, n)
				}
			}
		}
	}
}

// TestTheDescriptionSettingIsOnTheConsole is the Dashboard's half of
// TestInsteadOfTheMapIsShared (0.19.6 D-22): the description's Setting is
// drawn on the console.
func TestTheDescriptionSettingIsOnTheConsole(t *testing.T) {
	d := mapDash(t, Config{MapDescription: "instead"})
	d.surface = SurfaceBroadcaster
	if !d.shownOnSurface(rowMapDesc) {
		t.Error("the Setting is not drawn on the console")
	}
}

// checkWidthGolden is checkGolden with the frame's width invariants: no line
// is wider than the terminal, and the window's right border stands in one
// column from its top corner to its bottom one - a map line one cell too wide
// would push it, and the rows beside it would shear.
func checkWidthGolden(t *testing.T, name, frame string, width int) {
	t.Helper()
	if problem := widthProblem(frame, width); problem != "" {
		t.Fatalf("%s: %s", name, problem)
	}
	checkGolden(t, name, frame)
}

// propAllocBudget pins the Propagation window over the 133×44 fixture, its
// block under the map drawn, over the shaped field (D-282): measured and set
// at × 1.05, as the other pins are. D-194's window, inset to inset and 85%
// wide, draws more map rows than U1-13's, and every row costs its
// allocations.
var propAllocBudget = map[string]float64{"hit": 1_210 * 1.05, "miss": 1_674 * 1.05, "hit colour": 1_581 * 1.05, "miss colour": 3_194 * 1.05}

// TestTheMapWindowRunsInsetToInset is D-194: the Map window alone reaches
// the global inset at the top and the bottom - its top border on the frame's
// first row under the top padding, its bottom border on the last row above
// the bottom one - wherever the map is drawn. (Under the floor the window holds
// only the floor's notice, from the top inset down.) That the map is drawn at
// these sizes is TestTheMapFitsInsetToInset's (0.19.6 D-83).
func TestTheMapWindowRunsInsetToInset(t *testing.T) {
	notes := func(context.Context, mapview.MapAsk) mapview.MapFeed {
		return mapview.MapFeed{Notes: []string{"A note the feed carries about the alerts in view. A", "A note the feed carries about the alerts in view. B", "A note the feed carries about the alerts in view. C"}}
	}
	var asked []string
	for _, h := range []int{38, 44, 60} {
		d := openDashMap(t, Config{Map: &mapview.Hooks{MapFeed: notes, MapRadar: dashRadarFeed(t, "MRMS", &asked)}}, 200, h)
		if want := h - frame.TopInset - frame.BottomInset - 2; d.modalMax() != want {
			t.Errorf("at 200x%d the window's body is %d rows, want %d", h, d.modalMax(), want)
		}
		rows := strings.Split(ttytest.StripANSI(d.View().Content), "\n")
		top, bottom := -1, -1
		for i, r := range rows {
			if strings.Contains(r, "┌") && top < 0 {
				top = i
			}
			if strings.Contains(r, "┘") {
				bottom = i
			}
		}
		if top != frame.TopInset || bottom != h-frame.BottomInset-1 {
			t.Errorf("at 200x%d the window runs rows %d to %d; want %d to %d", h, top, bottom, frame.TopInset, h-frame.BottomInset-1)
		}
	}
}

// widthProblem is what breaks the invariants, or nothing.
func widthProblem(frame string, width int) string {
	lines := strings.Split(frame, "\n")
	top, border := -1, -1
	for i, line := range lines {
		if w := render.Width(line); w > width {
			return "line " + strconv.Itoa(i) + " is " + strconv.Itoa(w) + " cells wide, the terminal " + strconv.Itoa(width)
		}
		if top < 0 && strings.Contains(line, "┐") && strings.Contains(line, "┌") {
			top, border = i, cellOf(line, '┐')
		}
	}
	if top < 0 {
		return "no window in the frame"
	}
	for i := top + 1; i < len(lines); i++ {
		cells := []rune(padCells(lines[i], border+1))
		if cells[border] == '┘' {
			return ""
		}
		if cells[border] != '│' {
			return "line " + strconv.Itoa(i) + " has " + strconv.QuoteRune(cells[border]) + " where the window's right border stands (column " + strconv.Itoa(border) + ")"
		}
	}
	return "the window has no bottom corner"
}

// TestTheWidthInvariantCatchesAShear: a frame whose window row is one cell
// too wide, or wider than the terminal, is refused; a straight one passes.
func TestTheWidthInvariantCatchesAShear(t *testing.T) {
	straight := "x ┌──┐\n  │ab│\n  └──┘"
	if p := widthProblem(straight, 7); p != "" {
		t.Errorf("a straight window was refused: %s", p)
	}
	if widthProblem("x ┌──┐\n  │abc│\n  └──┘", 7) == "" {
		t.Error("a sheared border passed")
	}
	if widthProblem(straight, 5) == "" {
		t.Error("a frame wider than the terminal passed")
	}
}

// cellOf is the cell column of a rune's first appearance in a plain line.
func cellOf(line string, r rune) int {
	col := 0
	for _, c := range line {
		if c == r {
			return col
		}
		col += render.Width(string(c))
	}
	return -1
}

// padCells is a plain line as one rune per cell, at least n cells long.
func padCells(line string, n int) string {
	var b strings.Builder
	cells := 0
	for _, c := range line {
		b.WriteRune(c)
		cells++
		if render.Width(string(c)) == 2 {
			b.WriteRune(' ')
			cells++
		}
	}
	for ; cells < n; cells++ {
		b.WriteRune(' ')
	}
	return b.String()
}

// TestTheDashboardTakesTheMapsStepAfterItsAsks is the Dashboard's half of
// the map's split sites (0.19.6 design MS-1): where the map asks a step after
// what it asked of the Dashboard, the Dashboard takes it. Closing the
// acknowledgement asks for the Propagation mode's field once the window is
// the map's. That the map records the acknowledgement seen is
// TestClosingTheAcknowledgementRecordsItSeen's.
func TestTheDashboardTakesTheMapsStepAfterItsAsks(t *testing.T) {
	at := time.Date(2026, 10, 11, 12, 0, 0, 0, time.UTC)
	s := &dashSeam{answer: mapview.PropagationResult{Snapshot: ttytest.PropShaped(at)}}
	d := openDashMap(t, Config{Map: &mapview.Hooks{PropagationUpdate: s.update, SavePropagationAck: func(int) error { return nil }}}, 133, 44)
	d, _ = dashKey(d, "P")
	if d.modal != modalPropAck {
		t.Fatalf("COULD NOT RUN: P opened %s; want the acknowledgement", modalName(d.modal))
	}
	d, cmd := dashKey(d, "esc")
	d = settleDash(t, d, cmd)
	s.mu.Lock()
	asks := len(s.opts)
	s.mu.Unlock()
	if d.modal != modalMap || asks == 0 {
		t.Errorf("after the acknowledgement closed the window is %s and the field was asked %d times; want the map, asked", modalName(d.modal), asks)
	}
}

// TestTheDashboardKeepsTheReadersPlace is dispatch's half of D-211 (0.19.5
// Q3.1): a reader scrolled into the Propagation mode's words finds the same
// sentence at the window's top after an hour step adds the hour's words
// above it. How the map works the place out is
// TestARefreshKeepsTheReadersPlace's.
func TestTheDashboardKeepsTheReadersPlace(t *testing.T) {
	at := time.Date(2026, 10, 11, 12, 0, 0, 0, time.UTC)
	s := &dashSeam{answer: mapview.PropagationResult{Snapshot: ttytest.PropShaped(at)}}
	d := openDashMap(t, Config{MapDescription: "instead", Map: &mapview.Hooks{PropagationUpdate: s.update}, PropagationAck: ackSeenAny}, 100, 14) // the words longer than the window
	d.now = func() time.Time { return at.Add(7 * time.Minute) }
	d, cmd := dashKey(d, "P")
	d = settleDash(t, d, cmd)
	rowOf := func(d Dashboard, prefix string) int {
		for i, l := range d.modalLines() {
			if strings.HasPrefix(strings.TrimSpace(render.Plain(l)), prefix) {
				return i
			}
		}
		t.Fatalf("no row begins %q:\n%s", prefix, strings.Join(d.modalLines(), "\n"))
		return -1
	}
	d.modalScroll = rowOf(d, "Status: ")
	before := d.modalScroll
	m, cmd := d.Update(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift})
	d = settleDash(t, m.(Dashboard), cmd)
	at2, end := rowOf(d, "Status: "), max(len(d.modalLines())-d.modalMax(), 0)
	if at2 == before {
		t.Fatalf("COULD NOT RUN: the hour step moved nothing above the reader: the status block is at row %d before and after", before)
	}
	if d.modalScroll != at2 && (d.modalScroll != end || at2 <= end || at2 >= end+d.modalMax()) {
		t.Errorf("after an hour step the scroll is %d, the status block at row %d; the block kept at the top", d.modalScroll, at2)
	}
}
