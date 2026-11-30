package app

import (
	"reflect"
	"testing"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/app/internal/deck"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/render"
)

// A SAVED SETTING IS THE SETTING AFTER A RESTART (UAT-2 U2-61): every display
// preference the window saves is written to the file and handed back to the
// window the next run - the other half of the tty's guard, which proves the
// window saves what is in effect.
//
// DERIVED, NOT LISTED: every field of UIPrefs carries a value here other than
// its zero, and each is compared by the name the window's Config gives it.
func TestASavedSettingIsTheSettingAfterARestart(t *testing.T) {
	want := tty.UIPrefs{Theme: render.ThemeNames()[len(render.ThemeNames())-1], Units: "metric", Clock: "mil", ReduceMotion: true, Maps: "off", MapDescription: "instead", MapScale: "county",
		MapNearbyKm: 25, MapRadarSource: "iem", MapTempSource: "open-meteo", MapRainDetail: "full", MapUVCities: 48, MapPropRadius: 600, MapPropNoise: "quiet-rural",
		MapPropRefresh: "hourly", MapPropNoReadings: "corrected", MapPropStations: "none", MapColourDepth: "16", MapPlaybackMs: 750,
		MapRadarAhead: 6, MapQuakeFeed: "1.0_day", MapLayers: map[string]bool{"radar": false},
		MapDetail: map[string]bool{"parks": true}, MapDetailLevel: "full"}
	v := reflect.ValueOf(want)
	for i := range v.NumField() {
		if f := v.Type().Field(i); v.Field(i).IsZero() {
			t.Fatalf("UIPrefs.%s has no value other than its default here: the guard cannot see it kept", f.Name)
		}
	}
	was := render.ThemeName()
	t.Cleanup(func() { render.SetTheme(was) }) // the save applies the theme, process-wide
	apptest.WithConfigFile(t)
	if err := setUIHook(want); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	lp := &livePipelines{}
	lp.maps = New(Config{Mu: &lp.mu})
	got := lp.ttyConfig("t", Options{}, false, cfg, nil, nil, nil, nil)
	back := map[string]any{"Theme": cfg.Theme, "Units": got.Units, "Clock": got.Clock, "ReduceMotion": got.ReduceMotion, "Maps": got.Maps, "MapDescription": got.MapDescription,
		"MapScale": got.MapScale, "MapNearbyKm": got.MapNearbyKm, "MapRadarSource": got.MapRadarSource,
		"MapTempSource": got.MapTempSource, "MapRainDetail": got.MapRainDetail, "MapUVCities": got.MapUVCities, "MapPropRadius": got.MapPropRadius, "MapPropNoise": got.MapPropNoise,
		"MapPropRefresh": got.MapPropRefresh, "MapPropNoReadings": got.MapPropNoReadings, "MapPropStations": got.MapPropStations, "MapColourDepth": got.MapColourDepth,
		"MapPlaybackMs": got.MapPlaybackMs, "MapRadarAhead": got.MapRadarAhead, "MapQuakeFeed": got.MapQuakeFeed, "MapLayers": got.MapLayerChoice,
		"MapDetail": got.MapDetailChoice, "MapDetailLevel": got.MapDetailLevel}
	for i := range v.NumField() {
		name := v.Type().Field(i).Name
		b, ok := back[name]
		if !ok {
			t.Errorf("UIPrefs.%s is not handed back to the window here: the guard cannot see it kept", name)
			continue
		}
		if !reflect.DeepEqual(b, v.Field(i).Interface()) {
			t.Errorf("%s came back as %v; it was saved as %v", name, b, v.Field(i).Interface())
		}
	}
}

// THE OTHER KEPT SETTINGS SURVIVE A RESTART (D-214): each one's own setter
// writes the file, and the next launch hands the window what was written - the
// alert radius, through the deck's row, and the history's retention. The
// radio's source is the deck's own (TestTheRadiosSourceSurvivesARestart).
func TestTheOtherKeptSettingsSurviveARestart(t *testing.T) {
	apptest.WithConfigFile(t)
	lp := &livePipelines{}
	lp.deck = deck.New(deck.Config{Mu: &lp.mu})
	lp.maps = New(Config{Mu: &lp.mu})
	var rows tty.Config
	lp.deck.FillConfig(&rows)
	lp.maps.FillConfig(&rows, config.Config{}, nil)
	rows.SetAlertRadius(40)
	rows.SetHistory(tty.HistoryRetention{Hours: "7d", Trends: "1y"})
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	got := lp.ttyConfig("t", Options{}, false, cfg, nil, nil, nil, nil)
	if got.AlertRadiusMi != 40 {
		t.Errorf("the alert radius came back %d; it was saved 40", got.AlertRadiusMi)
	}
	if got.History != (tty.HistoryRetention{Hours: "7d", Trends: "1y"}) {
		t.Errorf("the history's retention came back %+v; it was saved 7d, 1y", got.History)
	}
}
