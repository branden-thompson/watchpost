package mapview

// map_uat1c_test.go — 0.18.0 UAT-1's fourth pass, the Settings window: air
// between the tabs and the page (U1-30), the map's detail as a row per layer
// in the "← Enabled →" pattern (U1-35), and a window no wider than 80% of the
// terminal with its two columns still side by side (U1-36).

import (
	"context"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// TestTheWaterSwitchIsTheLakes is 0.18.0 UAT-1 U1-39 (go-tuiMaps D-85): the switch
// takes the lakes and inland water, and says so; the sea and its coast are
// the library's to keep, so no row offers them.
func TestTheWaterSwitchIsTheLakes(t *testing.T) {
	for _, l := range mapDetailLayers() {
		if l.key == "water" && l.label != "Lakes" {
			t.Errorf("the water switch is labelled %q; it takes the lakes, never the sea", l.label)
		}
		if strings.Contains(strings.ToLower(l.label), "ocean") || strings.Contains(strings.ToLower(l.label), "sea") {
			t.Errorf("a detail row offers the sea: %q", l.label)
		}
	}
}

// TestTheAlertCategoriesSwitchTheirAlerts is 0.18.0 D-80 (UAT-1 U1-43): the Overlays
// menu lists [w]'s categories under the alert areas - not Disasters, not
// Forecasts - and a category switched off takes its alerts off the map, and
// only its alerts; the choice is written with the map's settings.
func TestTheAlertCategoriesSwitchTheirAlerts(t *testing.T) {
	var labels []string
	for _, c := range AlertCategories() {
		labels = append(labels, c.Label)
	}
	if got := strings.Join(labels, ", "); got != "Emergency, Warnings, Watches, Advisories, Spec. Statements, Marine" {
		t.Errorf("the categories are %s", got)
	}
	feed := func(ctx context.Context, ask MapAsk) MapFeed {
		f := MapFeed{}
		for _, o := range []tuimaps.Overlay{alertAt("w", "Wind Warning", -117.5, 33.1, tuimaps.SeveritySevere), alertAt("a", "Small Craft Advisory", -117.9, 33.0, tuimaps.SeverityMinor)} {
			cat := map[string]string{"alert/w": "warnings", "alert/a": "advisories"}[o.ID]
			o.ID = AlertLayer + "/" + cat + "/" + strings.TrimPrefix(o.ID, "alert/")
			f.Overlays = append(f.Overlays, o)
		}
		return f
	}
	var saved MapWords
	d := mapHost(t, hostConfig{MapLayers: alertLayers, Map: &Hooks{MapFeed: feed}})
	d.cfg.Save = func(p MapWords) error { saved = p; return nil }
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	if len(d.mapModel.mapPane.given) != 2 {
		t.Fatalf("both categories on, %d overlays drawn", len(d.mapModel.mapPane.given))
	}
	d = pressCode(d, 'O', "O")
	var keys []string
	for _, r := range d.mapModel.overlayRows(d.mapEnv()) {
		keys = append(keys, r.key)
	}
	d.mapModel.mapPane.menuAt = slices.Index(keys, AlertCategorySwitch("advisories"))
	if d.mapModel.mapPane.menuAt < 0 {
		t.Fatalf("the menu has no Advisories row: %v", keys)
	}
	m, cmd, _ := d.handleMapKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	d = feedAndSettle(t, m)
	if _, ok := d.mapModel.mapPane.given["alert/advisories/a"]; ok {
		t.Error("the advisory is still drawn with Advisories off")
	}
	if _, ok := d.mapModel.mapPane.given["alert/warnings/w"]; !ok {
		t.Error("switching Advisories off took the warning too")
	}
	for _, msg := range ttytest.MsgsOf(t, cmd) {
		if _, ok := msg.(hostSaved); ok && saved.Layers != nil && !saved.Layers[AlertCategorySwitch("advisories")] {
			return
		}
	}
	t.Errorf("the switch was not written: %+v", saved.Layers)
}

// TestEachDetailLayerIsAnEnabledRow is 0.18.0 U1-35 as the map holds it: each detail
// layer is a row of its own, and ← and → each switch it and touch the Settings window to save it;
// that the row is drawn "← Enabled →" and space switches it too is
// TestEachDetailRowIsAnEnabledPicker's (0.19.6 D-22).
func TestEachDetailLayerIsAnEnabledRow(t *testing.T) {
	for i, l := range mapDetailLayers() {
		d := mapHost(t, hostConfig{})
		row := MapRowDetailBorders + MapRow(i)
		was := d.mapModel.detailOn(l.key) // the Weather preset's (0.18.0 D-79)
		for _, forward := range []bool{true, false} {
			m, w, ok := d.mapModel.SettingArrow(forward, row, 0, d.mapEnv())
			if !ok || m.detailOn(l.key) == was {
				t.Errorf("%s: an arrow (forward %v) left it as it was", l.key, forward)
			}
			if !w.Settings.Touched {
				t.Errorf("%s: switched, the Settings window is not touched to save it", l.key)
			}
			if on, saved := m.Saved().Detail[l.key]; !saved || on == was {
				t.Errorf("%s: switched, the saved detail is %v", l.key, m.Saved().Detail)
			}
		}
	}
}
