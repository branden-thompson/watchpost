package tty

// observer_map_settings_test.go — the map as the Dashboard's Settings, Status
// and Help windows show it (0.19.6 D-109): its rows, its notes and the words
// the Status window gives it, the keys Help lists, read through the map's
// exported entry points.

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/httpx"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/term"
)

// TestMapStatusSaysWhetherTheMapWorks is D-150 and D-151: MAP STATUS is a
// row a host - its layers, OK while its last answer is its latest word, FAIL
// while a failure is, or one in the same clock tick (0.19.6 A-96), IDLE before
// it is asked, its counters - under it the notes about the data (D-132) and
// one line of what the map sends.
func TestMapStatusSaysWhetherTheMapWorks(t *testing.T) {
	now := time.Now()
	stats := Stats{MapRequests: httpx.RequestStats{Hosts: []httpx.HostStats{
		{Host: "tiles.openfreemap.org", Attempts: 212, Net: 180, BytesNet: 24 << 20, LastOK: now.Add(-12 * time.Second)},
		{Host: "mesonet.agron.iastate.edu", Attempts: 12, Net: 2, LastOK: now.Add(-10 * time.Minute), LastFail: now.Add(-6 * time.Minute)},
		{Host: "tile.coarse.example", Attempts: 2, Net: 1, LastOK: now.Add(-30 * time.Second), LastFail: now.Add(-30 * time.Second)}}}}
	d := mapDash(t, Config{Stats: func() Stats { return stats }, MapSources: []MapSource{
		{Name: "OpenFreeMap", Host: "tiles.openfreemap.org", Layers: "basemap", Badge: "OFM", Sent: "tiles"},
		{Name: "IEM", Host: "mesonet.agron.iastate.edu", Layers: "radar", Badge: "IEM"},
		{Name: "IEM again", Host: "mesonet.agron.iastate.edu", Layers: "radar ahead", Badge: "IEM"},
		{Name: "AirNow", Host: "files.airnowtech.org", Layers: "air", Badge: "AIRNOW"},
		{Name: "Coarse", Host: "tile.coarse.example", Layers: "basemap", Badge: "TIE"},
		{Name: "MRMS", Host: "mrms.ncep.noaa.gov", Layers: "radar", Badge: "MRMS", Notes: []string{"MRMS colors approximate; scale read from legend"}}}})
	d.width = 140
	block := ttytest.StripANSI(strings.Join(d.statusBlocks(0).sources, "\n"))
	row := func(host string) string {
		for _, l := range strings.Split(block, "\n") {
			if strings.Contains(l, host) {
				return l
			}
		}
		t.Fatalf("no row for %s:\n%s", host, block)
		return ""
	}
	if r := row("tiles.openfreemap.org"); !strings.Contains(r, "OFM") || !strings.Contains(r, "OK") || !strings.Contains(r, "212") {
		t.Errorf("the tiles' row: %q", r)
	}
	if r := row("mesonet.agron.iastate.edu"); !strings.Contains(r, "FAIL") || strings.Count(r, "IEM") != 1 {
		t.Errorf("a host failing since its last answer: %q; want FAIL, its badge once", r)
	}
	if r := row("tile.coarse.example"); !strings.Contains(r, "FAIL") {
		t.Errorf("a host that answered and failed in one clock tick: %q; want FAIL", r)
	}
	if r := row("files.airnowtech.org"); !strings.Contains(r, "IDLE") {
		t.Errorf("a host not asked: %q; want IDLE", r)
	}
	for _, w := range []string{"MAP DRAWING DATA", "SOURCES", "MRMS colors approximate; scale read from legend", "Map view sent to"} {
		if !strings.Contains(block, w) {
			t.Errorf("the map's hosts lack %q:\n%s", w, block)
		}
	}
	if strings.Count(block, "mesonet.agron.iastate.edu") != 1 {
		t.Errorf("a host is a row once:\n%s", block)
	}
}

// TestTheSharedDeviceIsSaid is FR-2.2 (D-80, D-85): on the Broadcaster,
// Help and the Settings window's Broadcaster tab say the broadcast and a
// screen reader share the default sound output; Observer's Help does not.
func TestTheSharedDeviceIsSaid(t *testing.T) {
	d := mapDash(t, Config{})
	if strings.Contains(strings.Join(d.helpLines(d.opts()), " "), sharedDeviceNote) {
		t.Error("Observer's Help speaks of the broadcast's sound output")
	}
	d.surface = SurfaceBroadcaster
	if help := strings.Join(d.helpLines(d.opts()), " "); !strings.Contains(strings.Join(strings.Fields(help), " "), "the same one a screen reader speaks on") {
		t.Errorf("the console's Help does not say the device is shared:\n%s", help)
	}
	d = d.openSetup()
	for range setupTabs() { // at most once round the tabs
		if d.setupTab() == tabBroadcaster {
			break
		}
		m, _ := d.Update(tea.KeyPressMsg{Code: tea.KeyTab})
		d = m.(Dashboard)
	}
	if d.setupTab() != tabBroadcaster {
		t.Fatal("Tab never reached the Broadcaster tab")
	}
	said := false
	for _, s := range d.tabNoticeSlots() {
		said = said || s.notice.text == sharedDeviceNote
	}
	if !said {
		t.Error("the Broadcaster tab does not say the device is shared")
	}
}

// TestTheConsoleKeysDoNotClash is FR-2.1: no console key means two things,
// and g is the map's on the console as on Observer (D-56).
func TestTheConsoleKeysDoNotClash(t *testing.T) {
	owner := map[string]term.Action{}
	for act, b := range broadcasterKeyMap() {
		for _, k := range b.Keys {
			if other, ok := owner[k]; ok {
				t.Errorf("%q is bound to both %s and %s on the console", k, other, act)
			}
			owner[k] = act
		}
	}
	if owner["g"] != actMap {
		t.Errorf("g on the console is %q, not the map", owner["g"])
	}
	d := mapDash(t, Config{})
	d.surface = SurfaceBroadcaster // the console's Help
	help := ttytest.StripANSI(strings.Join(d.helpLines(d.opts()), "\n"))
	if !regexp.MustCompile(`\bg\s+- Map\b`).MatchString(help) {
		t.Errorf("the console's Help does not list the map's key:\n%s", help)
	}
}

// TestWhatTheMapContactsIsInTheStatusWindow is D-69, D-75 and D-151: neither
// the map nor Settings carries words about what the map sends; the Status
// window names each host the map contacts, and one line says
// what it is sent.
func TestWhatTheMapContactsIsInTheStatusWindow(t *testing.T) {
	sources := []MapSource{{Name: "OpenFreeMap", Host: "tiles.openfreemap.org", Layers: "basemap", Sent: "tiles"},
		{Name: "National Weather Service", Host: "api.weather.gov", Layers: "alert areas", Sent: "states, alert zones, marine areas"}}
	for _, mode := range []string{"with", "off", "instead"} {
		d := openDashMap(t, Config{MapSources: sources, MapDescription: mode}, 133, 44)
		if strings.Contains(ttytest.StripANSI(d.View().Content), "tiles.openfreemap.org") {
			t.Errorf("description %s: the map says what it sends", mode)
		}
	}
	s, _ := uiDash(t, rowMapsOn)
	s.cfg.MapSources = sources
	body, _, _ := s.focusBody(s.opts())
	if strings.Contains(ttytest.StripANSI(strings.Join(body, "\n")), "tiles.openfreemap.org") {
		t.Error("Settings still carries what the map sends (U1-33)")
	}
	s.cfg.MapSources = sources
	status := strings.Join(strings.Fields(ttytest.StripANSI(strings.Join(s.statusLines(), "\n"))), " ") // wrapped to the table (D-151): read as one text
	for _, want := range []string{"MAP DRAWING DATA", "tiles.openfreemap.org", "api.weather.gov", "National Weather Service (states, alert zones, marine areas)"} {
		if !strings.Contains(status, want) {
			t.Errorf("the Status window does not name %q:\n%s", want, status)
		}
	}
}

// TestSettingsIsNoWiderThanFourFifths is U1-36: at every size the window is
// no wider than 80% of the terminal, or the one-column floor on a terminal
// too small for that.
func TestSettingsIsNoWiderThanFourFifths(t *testing.T) {
	for _, size := range [][2]int{{133, 44}, {160, 50}, {100, 30}, {80, 24}} {
		d, _ := uiDash(t, rowMapsOn)
		m, _ := d.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		d = m.(Dashboard)
		for _, tab := range d.tabsShown() {
			on := d
			if id, ok := d.firstRowOfTab(tab); ok {
				on.setup.focus = id
			}
			if w, most := on.modalWidth(), max(setupOneColWidth, size[0]*80/100); w > most {
				t.Errorf("%dx%d tab %d: the window is %d wide, over %d", size[0], size[1], tab, w, most)
			}
		}
	}
}

// TestHelpListsTheMapsKeys is the Dashboard's half of
// TestTheMapKeysAreActionsHelpShows (0.19.6 D-22): Help has a MAP group
// listing the map's keys, an override among them.
func TestHelpListsTheMapsKeys(t *testing.T) {
	d := mapDash(t, Config{KeyOverrides: term.KeyMap{"map.zoom.in": {Keys: []string{"z"}, Help: "Zoom In"}}})
	help := strings.Join(d.helpLines(d.opts()), "\n")
	if !strings.Contains(help, "MAP") || !strings.Contains(help, "Pan") || !strings.Contains(help, "Zoom") {
		t.Errorf("Help has no MAP group listing the map's keys:\n%s", help)
	}
}

// TestClearMapDataIsSettingsAndSaysWhatWent is the Dashboard's half of
// TestClearMapDataEmptiesTheLiveMapAndAsksTheApp (0.19.6 D-83): space on
// Settings' Clear map data runs the map's action, and once the app has
// answered the notice area says what went.
func TestClearMapDataIsSettingsAndSaysWhatWent(t *testing.T) {
	asked := 0
	d := openDashMap(t, Config{Map: &mapview.Hooks{ClearMapData: func() mapview.MapCleared { asked++; return mapview.MapCleared{Files: 7, Zones: 3} }}}, 133, 44)
	d, _ = dashKey(d, "esc")
	d = d.openSetupAt(rowMapClear)
	m, cmd, handled := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if !handled || cmd == nil {
		t.Fatal("space on Clear map data did nothing")
	}
	m, _ = m.update(cmd())
	if asked != 1 {
		t.Errorf("the app was asked %d times", asked)
	}
	if notes := strings.Join(footerText(m), "\n"); !strings.Contains(notes, "Map data") || !strings.Contains(notes, "Cleared: 7 tile files and 3 zone outlines") {
		t.Errorf("Settings' notices do not say what clearing removed (D-237):\n%s", notes)
	}
}

// TestHelpKeysTheOutlineDigits is the Dashboard's half of
// TestTheOutlineDigitsAreKeyed (0.19.6 D-22): Help keys every outline digit.
func TestHelpKeysTheOutlineDigits(t *testing.T) {
	d := openDashMap(t, Config{}, 133, 44)
	help := strings.Join(d.helpLines(render.Opts{Width: 200}), "\n")
	for _, want := range []string{"4 extreme", "3 severe", "2 moderate", "1 minor", "? unknown"} {
		if !strings.Contains(help, want) {
			t.Errorf("Help does not key %q", want)
		}
	}
}

// TestSettingsWarnsOfTheLayersCost is the Dashboard's half of
// TestTheCostWarningShowsBesideTheLayersAndOnTheMap (0.19.6 D-22): over the
// threshold, Settings' notices warn of the layers' cost; with the layer off
// the warning goes, the estimate asked with the layers as chosen.
func TestSettingsWarnsOfTheLayersCost(t *testing.T) {
	asked := map[bool]int{}
	cost := func(_ mapview.MapAsk, on func(string) bool) mapview.MapCost {
		asked[on("alert")]++
		if on("alert") {
			return mapview.MapCost{Bytes: 5_000_000, Requests: 515}
		}
		return mapview.MapCost{}
	}
	d := openDashMap(t, Config{MapLayers: dashAlertLayers, Map: &mapview.Hooks{MapCost: cost}}, 133, 44)
	d, _ = dashKey(d, "esc")
	d = d.openSetupAt(rowMapLayers)
	if text := strings.Join(footerText(d), "\n"); !strings.Contains(text, "Map layers") || !strings.Contains(text, "Est. 5.0MB") {
		t.Errorf("Settings does not warn of the layers' cost in its notices (D-237):\n%s", text)
	}
	d = d.setupSpace()
	if text := strings.Join(footerText(d), "\n"); strings.Contains(text, "Est. 5.0MB") {
		t.Errorf("the warning stayed after the layer went off:\n%s", text)
	}
	if asked[false] == 0 {
		t.Error("the estimate was never asked with the layer off")
	}
}

// TestOpeningSettingsAsksTheEstimate is the Dashboard's half of
// TestTheEstimateIsAskedWhereItCanChange (0.19.6 D-22): opening Settings asks
// the map's estimate.
func TestOpeningSettingsAsksTheEstimate(t *testing.T) {
	asked := 0
	cost := func(mapview.MapAsk, func(string) bool) mapview.MapCost { asked++; return mapview.MapCost{} }
	d := mapDash(t, Config{MapLayers: dashAlertLayers, Map: &mapview.Hooks{MapCost: cost}})
	d.openSetupAt(rowMapLayers)
	if asked == 0 {
		t.Error("opening Settings did not ask the estimate")
	}
}

// TestTheStatusWindowCarriesTheMapsNotes is the Dashboard's half of
// TestTheNotesYieldWhereTheWindowCannot (0.19.6 D-22): the Status window
// carries the map's notes, under the map's hosts, so a collapsed note's
// pointer is true.
func TestTheStatusWindowCarriesTheMapsNotes(t *testing.T) {
	note := "A note the feed carries, which the Status window says in full."
	feed := func(context.Context, mapview.MapAsk) mapview.MapFeed { return mapview.MapFeed{Notes: []string{note}} }
	d := openDashMap(t, Config{MapSources: []MapSource{{Name: "tiles", Layers: "Basemap"}}, Map: &mapview.Hooks{MapFeed: feed}}, 149, 31)
	status := strings.Join(strings.Fields(ttytest.StripANSI(strings.Join(d.statusBlocks(0).sources, "\n"))), " ")
	if !strings.Contains(status, note) {
		t.Errorf("the Status window does not say the map's note %q:\n%s", note, status)
	}
}

// TestASavedRadiusReachesTheOpenMap is the Dashboard's half of
// TestTheServiceAreaIsAlwaysDrawn (0.19.6 D-22): a service radius saved in
// Settings is handed to the Broadcaster's open map, which draws it anew.
func TestASavedRadiusReachesTheOpenMap(t *testing.T) {
	tx := dashStation
	d := mapDash(t, Config{Transmitter: &tx, ServiceRadiusMi: 100, SetServiceRadius: func(int) {}, ServiceRadiusMinMi: 10, ServiceRadiusMaxMi: 500})
	d.surface = SurfaceBroadcaster
	d, cmd := dashKey(d, "g")
	d = settleDash(t, d, cmd)
	drawn := func(d Dashboard) string {
		return ttytest.StripANSI(strings.Join(d.mapModel.Lines(mapview.WindowMap, d.opts(), d.mapEnv()), "\n"))
	}
	before := drawn(d)
	d.setup.serviceMi = "60"
	if d = d.commitToModel(); d.cfg.ServiceRadiusMi != 60 {
		t.Fatalf("control: the radius saved is %d; want 60", d.cfg.ServiceRadiusMi)
	}
	if d.mapModel = d.mapModel.Redrawn(d.mapEnv()); drawn(d) == before { // drawn again, as the window's next frame of work does
		t.Error("the open map still draws the 100-mile service area after 60 was saved")
	}
}

// TestTheBroadcastersHelpListsNoPlaceKeys is the Dashboard's half of
// TestTheBroadcastersMapOffersNoPlaceKeys (0.19.6 D-22): the Broadcaster's
// Help lists the map's group without the place keys it does not bind.
func TestTheBroadcastersHelpListsNoPlaceKeys(t *testing.T) {
	tx := dashStation
	d := mapDash(t, Config{Transmitter: &tx, ServiceRadiusMi: 100})
	d.surface = SurfaceBroadcaster
	d, cmd := dashKey(d, "g")
	d = settleDash(t, d, cmd)
	if help := ttytest.StripANSI(strings.Join(d.helpLines(d.opts()), "\n")); strings.Contains(help, "Next Location") || !strings.Contains(help, " MAP") || !strings.Contains(help, "Pan") {
		t.Errorf("the Broadcaster's Help lists the place keys, or not the map's group:\n%s", help)
	}
}

// TestTheDashboardSavesFirstWhereTheMapAsks is the Dashboard's half of split
// site S10 (0.19.6 design MS-1's S8 to S10, A-31): R's switch, unsaved, is
// saved first in its batch, ahead of the map's own commands. That the map
// asks the save first is TestTheModeSwitchIsSavedFirst's.
func TestTheDashboardSavesFirstWhereTheMapAsks(t *testing.T) {
	var saved []UIPrefs
	var asked []string
	d := openDashMap(t, Config{Map: &mapview.Hooks{MapRadar: dashRadarFeed(t, "MRMS", &asked)},
		MapLayers: []mapview.MapLayer{{Key: mapview.AlertLayer, Label: "Alert areas", On: true}, {Key: mapview.RadarLayer, Label: "Radar"}}}, 133, 44)
	d.cfg.SetUI = func(p UIPrefs) error { saved = append(saved, p); return nil }
	d, cmd := dashKey(d, "R")
	msgs := ttytest.MsgsOf(t, cmd)
	if len(msgs) < 2 {
		t.Fatalf("R gave %d messages; want the save, then the map's own: the controls' blink among them", len(msgs))
	}
	if _, ok := msgs[0].(uiSavedMsg); !ok {
		t.Errorf("the batch's first message is %T; want the save, ahead of the map's", msgs[0])
	}
	if len(saved) != 1 {
		t.Errorf("saved %d times; want once", len(saved))
	}
}
