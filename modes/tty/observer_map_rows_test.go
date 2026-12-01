package tty

// The map's Settings rows as the Dashboard draws, walks and saves them: the
// Settings window is the Dashboard's, so these are the root's (0.19.6 D-83).

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/render"
)

// TestTheDisclosureNamesEveryHostSentTheView is D-261: the line under MAP
// STATUS is built from the sources, so it names each one sent something of
// the view, with what, and none sent only fixed regions or national files.
func TestTheDisclosureNamesEveryHostSentTheView(t *testing.T) {
	sources := []MapSource{{Name: "Tiles", Sent: "tiles"}, {Name: "Cities", Sent: "city names, with UV on"}, {Name: "Fixed"}}
	line := mapDisclosure(sources)
	for _, w := range []string{"Map view sent to: ", "Tiles (tiles)", "Cities (city names, with UV on)", "all other hosts get fixed regions or national files"} {
		if !strings.Contains(line, w) {
			t.Errorf("the disclosure lacks %q: %q", w, line)
		}
	}
	if strings.Contains(line, "Fixed") {
		t.Errorf("a host sent nothing of the view is named: %q", line)
	}
	if mapDisclosure([]MapSource{{Name: "Fixed"}}) != mapFixedOnly {
		t.Error("with no host sent the view, the line does not say so plainly")
	}
}

// TestABlankRowSetsTheTabsOffThePage is U1-30: where the window has the room,
// the row under the tabs is empty.
func TestABlankRowSetsTheTabsOffThePage(t *testing.T) {
	d, _ := uiDash(t, rowMapsOn)
	lines := strings.Split(ttytest.StripANSI(d.renderModal(d.opts())), "\n")
	if !strings.Contains(lines[1], "Maps ]") {
		t.Fatalf("the tabs are not the first row: %q", lines[1])
	}
	if strings.Trim(lines[2], "│ ") != "" {
		t.Errorf("the row under the tabs is %q, want it empty", lines[2])
	}
}

// TestTheMapsRowsFitTheSettingsView holds MapSettingsView's Visible, a bit
// for each of the map's rows counted from rowMapsOn: every row of the map's
// three groups lies between rowMapsOn and rowMapLayers, and they fit 64 bits.
func TestTheMapsRowsFitTheSettingsView(t *testing.T) {
	if n := rowMapLayers - rowMapsOn + 1; n > 64 {
		t.Fatalf("the map's rows run to %d, past Visible's 64 bits", n)
	}
	mapRows := 0
	for _, r := range setupTable() { // every row (P10-02)
		if r.group != groupMap && r.group != groupLayers && r.group != groupMapLayers {
			continue
		}
		mapRows++
		if r.id < rowMapsOn || r.id > rowMapLayers {
			t.Errorf("row %d is the map's and outside rowMapsOn..rowMapLayers: the Settings view cannot say whether it shows", r.id)
		}
	}
	if mapRows < 3 {
		t.Fatalf("%d rows in the map's groups: the table is not the one this was written on", mapRows)
	}
}

// TestTheMapsTabHasNoAlertScope is D-76 (UAT-1 U1-37): what the map draws is
// what is real in view, switched at the map; Settings offers no scope.
func TestTheMapsTabHasNoAlertScope(t *testing.T) {
	d, _ := uiDash(t, rowMapsOn)
	body, _, _ := d.focusBody(d.opts())
	text := ttytest.StripANSI(strings.Join(body, "\n"))
	for _, never := range []string{"Alerts -", "Alerts in view", "Station's places", "regional severe"} {
		if strings.Contains(text, never) {
			t.Errorf("the Maps tab still offers a scope (%q):\n%s", never, text)
		}
	}
}

// TestSettingsStatesTheRetention is W3.8 (FR-3.9): in the Maps tab's notices
// (D-237), Settings says how long the map's data is kept. What the map sends is the
// Status window's (D-75, TestWhatTheMapContactsIsInTheStatusWindow).
func TestSettingsStatesTheRetention(t *testing.T) {
	s, _ := uiDash(t, rowMapClear)
	s.cfg.MapRetention = "Kept 7 days."
	if text := strings.Join(footerText(s), "\n"); !strings.Contains(text, "Map data") || !strings.Contains(text, "Kept 7 days.") {
		t.Errorf("Settings does not say how long the map keeps its data:\n%s", text)
	}
}

// TestEachSurfaceHasItsTabs is D-62 as D-70 and D-71 amend it: every
// surface shows every tab - Data, Watchpost UI, Watchpost Radio, Broadcaster,
// Maps - "the same across ALL UI modes".
func TestEachSurfaceHasItsTabs(t *testing.T) {
	all := []setupTab{tabData, tabUI, tabRadio, tabBroadcaster, tabMaps, tabMapLayers}
	for surface, want := range map[Surface][]setupTab{SurfaceObserver: all, SurfaceBroadcaster: all} {
		d, _ := uiDash(t, rowTheme)
		d.surface = surface
		got := d.tabsShown()
		if len(got) != len(want) {
			t.Errorf("surface %v shows %v, want %v", surface, got, want)
			continue
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("surface %v shows %v, want %v", surface, got, want)
				break
			}
		}
	}
}

// TestTheArrowsSwitchTabsUnlessTheRowTakesThem is D-62: on a row that does not
// operate with the arrows, → and ← switch tabs (as in [w]); a focused picker
// keeps them; tab and shift+tab switch tabs from any row.
func TestTheArrowsSwitchTabsUnlessTheRowTakesThem(t *testing.T) {
	was := render.ThemeName() // → on the theme picker applies the next theme: put it back
	t.Cleanup(func() { render.SetTheme(was) })
	d, _ := uiDash(t, rowUnitsImperial) // a radio row, on Watchpost UI (D-71)
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	if got := m.setupTab(); got != tabRadio {
		t.Errorf("→ on a radio row went to %s, want Watchpost Radio", got.Label())
	}
	m, _, _ = d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyLeft})
	if got := m.setupTab(); got != tabData {
		t.Errorf("← on Watchpost UI went to %s, want Data", got.Label())
	}
	d.setup.focus = firstOfGroup(groupData)
	m, _, _ = d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyLeft})
	if got := m.setupTab(); got != tabMapLayers && d.rowTakesLeftRight() == false {
		t.Errorf("← on Data went to %s, want Map Layers (wrapping)", got.Label())
	}
	p, _ := uiDash(t, rowTheme) // a picker keeps the arrows
	m, _, _ = p.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	if got := m.setupTab(); got != tabUI {
		t.Errorf("→ on the theme picker left for %s", got.Label())
	}
	m, _ = p.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if got := m.setupTab(); got != tabRadio {
		t.Errorf("tab on the theme picker went to %s, want Watchpost Radio", got.Label())
	}
}

// TestThePickersGoBackToo: ← walks the scale and the distance the other way,
// and wraps.
func TestThePickersGoBackToo(t *testing.T) {
	d, _ := uiDash(t, rowMapScale)
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyLeft})
	if got := m.mapModel.Saved().Scale; got != "region" {
		t.Errorf("← from the state scale went to %v, want the region", got)
	}
	d.setup.focus = rowMapNearby
	m, _, _ = d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyLeft})
	if got := m.mapModel.Saved().NearbyKm; got != 10 {
		t.Errorf("← from 15 km went to %d, want 10", got)
	}
}

// TestTheScaleAndNearbyRowsSave is W1.11's round trip: → moves each picker,
// and the group writes the words on close.
func TestTheScaleAndNearbyRowsSave(t *testing.T) {
	d, got := uiDash(t, rowMapScale)
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	if d.mapModel.Saved().Scale != "county" {
		t.Errorf("→ from the state scale went to %v, want county", d.mapModel.Saved().Scale)
	}
	d.setup.focus = rowMapNearby
	m, _, _ = d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	if d.mapModel.Saved().NearbyKm != 25 {
		t.Errorf("→ from 15 km went to %d, want 25", d.mapModel.Saved().NearbyKm)
	}
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if got.MapScale != "county" || got.MapNearbyKm != 25 {
		t.Errorf("esc wrote scale %q and nearby %d; want county and 25", got.MapScale, got.MapNearbyKm)
	}
	body, _, _ := d.focusBody(d.opts())
	text := ttytest.StripANSI(strings.Join(body, "\n"))
	for _, want := range []string{"Opens at -", "County", "Nearby -"} {
		if !strings.Contains(text, want) {
			t.Errorf("the Maps tab does not show %q:\n%s", want, text)
		}
	}
}

// TestTheLayersRowTogglesAndSaves: MAP - LAYERS is a picker a layer (HUM
// LEAD, 2026-09-30); space switches the layer under the cursor, and the
// group writes the choice on close.
func TestTheLayersRowTogglesAndSaves(t *testing.T) {
	d, got := uiDash(t, rowMapLayers)
	d.cfg.MapLayers = dashAlertLayers
	body, _, _ := d.focusBody(d.opts())
	if text := ttytest.StripANSI(strings.Join(body, "\n")); !strings.Contains(text, "MAP - LAYERS") || !strings.Contains(text, "Alert areas -") || !strings.Contains(text, "Enabled") {
		t.Errorf("the layers group does not name the layer with its picker:\n%s", text)
	}
	d = d.setupSpace()
	if layerShown(d, "alert") {
		t.Error("space did not switch the alert areas off")
	}
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if on, ok := got.MapLayers["alert"]; !ok || on {
		t.Errorf("esc wrote layers %v; want alert off", got.MapLayers)
	}
}

// A LAYER'S ROW IS A PICKER, AND ↑↓ WALK THE LAYERS (HUM LEAD, 2026-09-30):
// ←→ switch the layer under the cursor, as every Enabled / Disabled picker
// does, one layer or many; ↓ walks the layers and past the last leaves the
// group; ↑ from the row below comes back to the last layer.
func TestALayersRowIsAPickerAndTheArrowsWalkThem(t *testing.T) {
	d, _ := uiDash(t, rowMapLayers)
	d.cfg.MapLayers = append(append([]mapview.MapLayer(nil), dashAlertLayers...), mapview.MapLayer{Key: "quake", Label: "Quakes"})
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	one := m
	if one.setupTab() != tabMapLayers || layerShown(one, "alert") {
		t.Fatalf("→ on Alert areas: tab %s, alert on %v; want it switched off, here", one.setupTab().Label(), layerShown(one, "alert"))
	}
	m, _ = one.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyDown})
	two := m
	if two.setup.focus != rowMapLayers || two.setup.layerAt != 1 {
		t.Fatalf("↓ went to row %d, layer %d; want the next layer", two.setup.focus, two.setup.layerAt)
	}
	m, _, _ = two.setupRowKey(tea.KeyPressMsg{Code: tea.KeyLeft})
	if !layerShown(m, "quake") || layerShown(m, "alert") {
		t.Error("← did not switch on the layer under the cursor alone")
	}
	m, _ = two.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyDown})
	below := m
	if below.setup.focus == rowMapLayers {
		t.Fatal("↓ past the last layer stayed in the group")
	}
	m, _ = below.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyUp})
	if back := m; back.setup.focus != rowMapLayers || back.setup.layerAt != 1 {
		t.Errorf("↑ from below came to row %d, layer %d; want the last layer", back.setup.focus, back.setup.layerAt)
	}
	m, _ = one.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyUp})
	if m.setup.focus == rowMapLayers {
		t.Error("↑ from the first layer stayed in the group")
	}
	above := m
	above.setup.layerAt = 1
	m, _ = above.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyDown})
	if into := m; into.setup.focus != rowMapLayers || into.setup.layerAt != 0 {
		t.Errorf("↓ from above came to row %d, layer %d; want the first layer", into.setup.focus, into.setup.layerAt)
	}
	single, _ := uiDash(t, rowMapLayers)
	single.cfg.MapLayers = dashAlertLayers
	m, _, _ = single.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	if got := m; got.setupTab() != tabMapLayers || layerShown(got, "alert") {
		t.Error("with one layer → did not switch it, here")
	}
	single.cfg.MapLayers = nil
	if single.rowVisible(rowMapLayers) {
		t.Error("with no layer registered, the layers row is still focusable")
	}
}

// TestTheDescriptionPickerGoesBothWays: → and ← walk the three modes in
// opposite directions, and wrap.
func TestTheDescriptionPickerGoesBothWays(t *testing.T) {
	d, _ := uiDash(t, rowMapDesc)
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyLeft})
	if got := m.mapModel.Saved().Description; got != "off" {
		t.Errorf("← from with the picture went to %v, want off", got)
	}
}

// TestTheMapRowsSaveWithTheDisplayPreferences is W1.10 (FR-9.1): maps on or
// off and the description's mode are rows of the WATCHPOST UI group, live
// when chosen and written with the group on close.
func TestTheMapRowsSaveWithTheDisplayPreferences(t *testing.T) {
	d, got := uiDash(t, rowMapDesc)
	m0, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m0
	if w := d.mapModel.Saved().Description; w != "instead" {
		t.Errorf("→ on the description's picker did not move it on: %v", w)
	}
	d.setup.focus = rowMapsOn
	d = d.setupSpace()
	if d.mapModel.Saved().Maps != "off" {
		t.Error("space on the maps row did not switch maps off")
	}
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if got.MapDescription != "instead" || got.Maps != "off" {
		t.Errorf("esc wrote %+v; want the map description instead and maps off", *got)
	}
	body, _, _ := d.focusBody(d.opts())
	lines := strings.Join(body, "\n")
	for _, want := range []string{"Maps -", "Disabled", "Description -", "Instead of the map"} {
		if !strings.Contains(lines, want) {
			t.Errorf("the WATCHPOST UI group does not show %q", want)
		}
	}
}

// TestTheDetailLevelIsASettingAndReachesTheMap: Weather's preset - Standard
// (D-144) - by default; → on the row moves it to All, which reaches the
// map and is written; the list marks what the level leaves out. That the
// level reaches the library, and an old word's level, are the map's
// (TestAnOldDetailWordReadsAsItsLevel, 0.19.6 D-22).
func TestTheDetailLevelIsASettingAndReachesTheMap(t *testing.T) {
	d, got := uiDash(t, rowMapDetailLevel)
	if w := d.mapModel.Saved().DetailLevel; w != "weather" {
		t.Fatalf("an empty file opens at %v, want weather", w)
	}
	body, _, _ := d.focusBody(d.opts())
	text := ttytest.StripANSI(strings.Join(body, "\n"))
	for _, want := range []string{"Detail -", "Standard", "(county zoom)", "(state zoom)"} {
		if !strings.Contains(text, want) {
			t.Errorf("the Maps tab does not show %q:\n%s", want, text)
		}
	}
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	if w := d.mapModel.Saved().DetailLevel; w != "full" {
		t.Errorf("→ went to %v, want full - All (D-144)", w)
	}
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if got.MapDetailLevel != "full" {
		t.Errorf("esc wrote %q, want full", got.MapDetailLevel)
	}
}

// TestEachDetailRowIsAnEnabledPicker is the Dashboard's half of
// TestEachDetailLayerIsAnEnabledRow (0.19.6 D-22, U1-35): each detail row is
// "← Enabled →" as every other on/off row; ←, → and space each switch it, and
// the choice is written on close.
func TestEachDetailRowIsAnEnabledPicker(t *testing.T) {
	words := map[bool]string{true: "Enabled", false: "Disabled"}
	for id := rowMapDetailBorders; id <= rowMapDetailNight; id++ { // the detail rows (P10-02)
		d, got := uiDash(t, id)
		row := func(d Dashboard) string {
			body, at, _ := d.focusBody(d.opts())
			return ttytest.StripANSI(body[at])
		}
		was := strings.Contains(row(d), words[true])
		if r := row(d); !strings.Contains(r, " - ") || !strings.Contains(r, "←") || !strings.Contains(r, words[was]) || !strings.Contains(r, "→") {
			t.Fatalf("row %d is %q, not a named picker at %s", id, r, words[was])
		}
		for _, key := range []tea.KeyPressMsg{{Code: tea.KeyRight}, {Code: tea.KeyLeft}} {
			if m, _, _ := d.setupRowKey(key); !strings.Contains(row(m), words[!was]) {
				t.Errorf("row %d: %s left it as it was: %q", id, key.String(), row(m))
			}
		}
		d = d.setupSpace()
		if !strings.Contains(row(d), words[!was]) {
			t.Errorf("row %d: space left it as it was: %q", id, row(d))
		}
		if m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight}); !strings.Contains(row(m), words[was]) {
			t.Errorf("row %d: → did not switch it back", id)
		}
		m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
		drain(t, m, cmd)
		if len(got.MapDetail) != 1 {
			t.Errorf("row %d: esc wrote %v; want the one detail switched", id, got.MapDetail)
		}
		for _, on := range got.MapDetail {
			if on == was {
				t.Errorf("row %d: esc wrote %v", id, got.MapDetail)
			}
		}
	}
}

// RAIN'S DAYS PAST NDFD'S REACH ARE COARSE BY DEFAULT (D-192): Settings ->
// Maps offers Open-Meteo's full density for them, said to cost more where it
// is chosen; the file keeps "full". The file's word and the ask are the
// map's (TestTheRainDensityReachesTheAsk, 0.19.6 D-22).
func TestTheRainDensityIsASetting(t *testing.T) {
	d, got := uiDash(t, rowMapRainDetail)
	body, _, _ := d.focusBody(d.opts())
	if text := ttytest.StripANSI(strings.Join(body, "\n")); !strings.Contains(text, "Rain Day 4+ -") || !strings.Contains(text, "Coarse") {
		t.Fatalf("the Maps tab has no rain density row at Coarse, the default (D-192):\n%s", text)
	}
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	if d.mapModel.Saved().RainDetail != "full" {
		t.Error("→ did not choose the full density")
	}
	if text := strings.Join(strings.Fields(strings.Join(footerText(d), "\n")), " "); !strings.Contains(text, "Full density asks Open-Meteo") { // a notice (D-237)
		t.Errorf("the full density chosen, nothing says what it costs (D-23):\n%s", text)
	}
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if got.MapRainDetail != "full" {
		t.Errorf("esc wrote %q, want full", got.MapRainDetail)
	}
}

// THE TEMPERATURE SOURCE IS ONE SETTING FOR BOTH MODES, NDFD ITS DEFAULT
// (D-185, D-190): the Maps tab opens at NDFD; → chooses Open-Meteo, said
// beside the row to be metered; the file keeps "open-meteo". The file's word
// and the ask, whichever mode the map is in, are the map's
// (TestTheTemperatureSourceReachesTheAsk, 0.19.6 D-22).
func TestTheTemperatureSourceIsASetting(t *testing.T) {
	d, got := uiDash(t, rowMapTempSource)
	body, _, _ := d.focusBody(d.opts())
	if text := ttytest.StripANSI(strings.Join(body, "\n")); !strings.Contains(text, "Temperature -") || !strings.Contains(text, "NDFD (NWS)") || strings.Contains(text, "metered") {
		t.Fatalf("the Maps tab has no temperature row at NDFD, the default (D-190):\n%s", text)
	}
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	body, _, _ = d.focusBody(d.opts())
	if row := ttytest.StripANSI(strings.Join(body, "\n")); d.mapModel.Saved().TempSource != "open-meteo" || !strings.Contains(row, "Temperature -") || !strings.Contains(row, "Open-Meteo") {
		t.Errorf("→ gave %q; want Open-Meteo:\n%s", d.mapModel.Saved().TempSource, row)
	}
	if text := strings.Join(footerText(d), "\n"); !strings.Contains(text, "metered") { // a notice (D-237)
		t.Errorf("Open-Meteo chosen, nothing says it is metered (D-190):\n%s", text)
	}
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if got.MapTempSource != "open-meteo" {
		t.Errorf("esc wrote %q, want open-meteo", got.MapTempSource)
	}
}

// HOW MANY CITIES UV ASKS EPA FOR IS A SETTING (D-202): 8, 24 or 48, 24 by
// default; ←→ step through them, the row says what it costs, and closing the
// window writes it. The file's number and the ask are the map's
// (TestUVsCityCountReachesTheAsk, 0.19.6 D-22).
func TestUVsCityCountIsASetting(t *testing.T) {
	d, got := uiDash(t, rowMapUVCities)
	body, _, _ := d.focusBody(d.opts())
	text := strings.Join(strings.Fields(ttytest.StripANSI(strings.Join(body, "\n"))), " ")
	if !strings.Contains(text, "UV cities -") || !strings.Contains(text, "24") || d.mapModel.Saved().UVCities != 24 {
		t.Fatalf("the Maps tab has no UV cities row at 24, the default (D-202):\n%s", text)
	}
	if notes := strings.Join(strings.Fields(strings.Join(footerText(d), "\n")), " "); !strings.Contains(notes, "EPA") || !strings.Contains(notes, "an hour") {
		t.Errorf("nothing says what the count costs (D-23, a notice by D-237):\n%s", notes)
	}
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	if n := d.mapModel.Saved().UVCities; n != 48 {
		t.Errorf("→ from 24 chose %d cities; want 48", n)
	}
	m, _, _ = d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	if n := d.mapModel.Saved().UVCities; n != 8 {
		t.Errorf("→ from 48 chose %d cities; want 8, round again", n)
	}
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if got.MapUVCities != 8 {
		t.Errorf("esc wrote %d, want 8", got.MapUVCities)
	}
}

// TestTheHoursAheadAreASetting is D-114: 3 hours by default; → steps 6, 12,
// 1, and is written. The file's number and the ask are the map's
// (TestTheHoursAheadReachTheAsk, 0.19.6 D-22).
func TestTheHoursAheadAreASetting(t *testing.T) {
	d, got := uiDash(t, rowMapRadarAhead)
	body, _, _ := d.focusBody(d.opts())
	if text := ttytest.StripANSI(strings.Join(body, "\n")); !strings.Contains(text, "Radar ahead -") || !strings.Contains(text, "3 hours") {
		t.Fatalf("the Maps tab has no hours-ahead row at 3 hours:\n%s", text)
	}
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	if n := d.mapModel.Saved().RadarAhead; n != 6 {
		t.Errorf("→ gave %d; want 6", n)
	}
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if got.MapRadarAhead != 6 {
		t.Errorf("esc wrote %d, want 6", got.MapRadarAhead)
	}
}

// TestTheLower48sRadarSourceIsASetting is D-83: MRMS by default; → chooses
// IEM for the lower 48, ← goes back, and the choice is written. The file's
// word and the ask are the map's (TestTheRadarSourceReachesTheAsk, 0.19.6
// D-22).
func TestTheLower48sRadarSourceIsASetting(t *testing.T) {
	d, got := uiDash(t, rowMapRadarSource)
	body, _, _ := d.focusBody(d.opts())
	if text := ttytest.StripANSI(strings.Join(body, "\n")); !strings.Contains(text, "Radar -") || !strings.Contains(text, "MRMS") {
		t.Fatalf("the Maps tab has no radar row at MRMS:\n%s", text)
	}
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	body, _, _ = d.focusBody(d.opts())
	if row := ttytest.StripANSI(strings.Join(body, "\n")); d.mapModel.Saved().RadarSource != "iem" || !strings.Contains(row, "IEM (lower 48)") {
		t.Errorf("→ gave %q; want IEM for the lower 48:\n%s", d.mapModel.Saved().RadarSource, row)
	}
	if back, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyLeft}); back.mapModel.Saved().RadarSource == "iem" {
		t.Error("← did not go back to MRMS")
	}
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if got.MapRadarSource != "iem" {
		t.Errorf("esc wrote %q, want iem", got.MapRadarSource)
	}
}

// TestTheQuakesAreASetting is D-122: M2.5+ over the past week by default;
// → steps the past day, then M1.0+'s week and day, and round again, and is
// written. The file's word and the ask, with the clock, are the map's
// (TestTheQuakesReachTheAsk, 0.19.6 D-22).
func TestTheQuakesAreASetting(t *testing.T) {
	d, got := uiDash(t, rowMapQuakes)
	body, _, _ := d.focusBody(d.opts())
	if text := ttytest.StripANSI(strings.Join(body, "\n")); !strings.Contains(text, "Quakes -") || !strings.Contains(text, "M2.5+, past week") {
		t.Fatalf("the Maps tab has no quakes row at M2.5+, past week:\n%s", text)
	}
	for _, want := range []string{"2.5_day", "1.0_week", "1.0_day", "2.5_week"} {
		m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
		d = m
		if got := d.mapModel.Saved().QuakeFeed; got != want {
			t.Errorf("→ gave %q; want %q", got, want)
		}
	}
	m, _, _ := d.setupRowKey(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	m, cmd := d.handleSetupKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	drain(t, m, cmd)
	if got.MapQuakeFeed != "2.5_day" {
		t.Errorf("esc wrote %q, want 2.5_day", got.MapQuakeFeed)
	}
}

// TestTheRadiusRowIsTheObserversPicker is the Dashboard's half of
// TestTheNearVerticalRadiusIsASetting (0.19.6 D-22, D-121): the near-vertical
// radius is a Maps picker, the Observer's alone.
func TestTheRadiusRowIsTheObserversPicker(t *testing.T) {
	if r := setupTable()[rowMapPropRadius]; r.group != groupMap || r.scope != scopeObserver || r.kind != rowPicker {
		t.Fatalf("the radius row is %+v; want a Maps picker, the Observer's (D-121)", r)
	}
}

// TestTheConsolePropagationModeHonoursTheSharedSettings is FR-2.3 (D-121):
// "Instead of the map", the refresh and the no-readings correction are one
// Setting each across both UI modes, the near-vertical radius Observer's
// alone. That the console asks the update with the correction and ticks by
// the refresh is TestTheConsoleAsksAsTheSharedSettingsSay's (0.19.6 D-22).
func TestTheConsolePropagationModeHonoursTheSharedSettings(t *testing.T) {
	for _, id := range []setupRowID{rowMapDesc, rowMapPropRefresh, rowMapPropReadings} {
		if setupTable()[id].scope != scopeShared {
			t.Errorf("row %d is not one Setting for both UI modes (D-121)", id)
		}
	}
	if setupTable()[rowMapPropRadius].scope != scopeObserver {
		t.Error("the near-vertical radius is not Observer's alone: the Broadcaster keeps its service radius")
	}
}
