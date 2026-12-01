package tty

// observer_map_test.go — the root's side of the map's seam, as the root's own
// tests build it (0.19.6 D-109): a Dashboard with the map's hooks and a
// placed location, keys pressed on it, and the commands an update hands back
// run as Bubble Tea runs them. The map's own tests have its host
// (map_host_test.go).

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	ionomaps "github.com/branden-thompson/go-ionomaps"
	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// configHooks gives cfg hooks of its own to change before NewDashboard: a
// copy of the ones it carries, or new ones.
func configHooks(cfg *Config) *mapview.Hooks {
	var h mapview.Hooks
	if cfg.Map != nil {
		h = *cfg.Map
	}
	cfg.Map = &h
	return &h
}

// mapDash is the dashboard at 133x44 with a placed location and maps on, the
// library's map embedded.
func mapDash(t testing.TB, cfg Config) Dashboard {
	t.Helper()
	if cfg.Version == "" {
		cfg.Version = "0.18.0-test"
	}
	if h := configHooks(&cfg); h.NewMap == nil {
		h.NewMap = ttytest.EmbeddedMap
	}
	m, err := NewDashboard(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(SnapshotMsg{Snap: ttytest.PlacedSnap()})
	d := model.(Dashboard)
	t.Cleanup(d.mapModel.Release)
	return d
}

// dashKey is a key pressed on the dashboard.
func dashKey(d Dashboard, key string) (Dashboard, tea.Cmd) {
	msg := tea.KeyPressMsg{Code: rune(key[0]), Text: key}
	if key == "esc" {
		msg = tea.KeyPressMsg{Code: tea.KeyEscape}
	}
	m, cmd := d.Update(msg)
	return m.(Dashboard), cmd
}

// settleDash runs what an update handed back as Bubble Tea would - each
// command's messages fed back through Update - until nothing more comes, a
// timer never waited out.
func settleDash(t testing.TB, d Dashboard, cmd tea.Cmd) Dashboard {
	t.Helper()
	queue := ttytest.MsgsOf(t, cmd)
	for i := 0; len(queue) > 0 && i < 256; i++ { // bounded (P10-02): a map that answers itself forever is a test bug
		msg := queue[0]
		queue = queue[1:]
		if msg == nil {
			continue
		}
		m, next := d.Update(msg)
		d = m.(Dashboard)
		queue = append(queue, ttytest.MsgsOf(t, next)...)
	}
	return d
}

// alertFeed is one Severe alert over a box around Oceanside's latitude, as
// the map's own tests draw it.
func alertFeed(context.Context, mapview.MapAsk) mapview.MapFeed {
	ring := []tuimaps.LonLat{{Lon: -117.6, Lat: 33.0}, {Lon: -117.1, Lat: 33.0}, {Lon: -117.1, Lat: 33.4}, {Lon: -117.6, Lat: 33.4}, {Lon: -117.6, Lat: 33.0}}
	return mapview.MapFeed{Overlays: []tuimaps.Overlay{{ID: "alert/w1", Valid: time.Date(2026, 8, 24, 1, 0, 0, 0, time.UTC), Keeps: 6 * time.Hour,
		Features: []tuimaps.Feature{{Kind: tuimaps.Polygon, Rings: [][]tuimaps.LonLat{ring}, Role: tuimaps.AlertSevere,
			Label: "Wind Warning", Severity: tuimaps.SeveritySevere, Expires: time.Date(2026, 8, 24, 7, 0, 0, 0, time.UTC), ID: "w1"}}}}}
}

// mapBench is the map window open over the benchmark fixture, one alert on
// the map, every piece of work landed as Bubble Tea lands it.
func mapBench(tb testing.TB) Dashboard {
	tb.Helper()
	d := benchDashWith(tb, 133, 44, Config{Version: "bench", Map: &mapview.Hooks{NewMap: ttytest.EmbeddedMap, MapFeed: alertFeed}}).(Dashboard)
	d, cmd := dashKey(d, "g")
	return settleDash(tb, d, cmd)
}

// openDashMap is the map window open on a w x h dashboard, one alert on the
// map, every piece of work landed as Bubble Tea lands it.
func openDashMap(t testing.TB, cfg Config, w, h int) Dashboard {
	t.Helper()
	if hooks := configHooks(&cfg); hooks.MapFeed == nil {
		hooks.MapFeed = alertFeed
	}
	d := mapDash(t, cfg)
	m, _ := d.Update(tea.WindowSizeMsg{Width: w, Height: h})
	d, cmd := dashKey(m.(Dashboard), "g")
	return settleDash(t, d, cmd)
}

// dashCode is a key pressed on the dashboard by its code and its text.
func dashCode(d Dashboard, code rune, text string) Dashboard {
	m, _ := d.Update(tea.KeyPressMsg{Code: code, Text: text})
	return m.(Dashboard)
}

// dashSeam is the Propagation update the root's tests hand the map: it
// answers at once with the result it holds, and keeps each ask's options.
type dashSeam struct {
	mu     sync.Mutex
	opts   []ionomaps.UpdateOptions
	answer mapview.PropagationResult
}

// update is the seam's hook.
func (s *dashSeam) update(_ context.Context, opts ionomaps.UpdateOptions) <-chan mapview.PropagationResult {
	s.mu.Lock()
	s.opts = append(s.opts, opts)
	answer := s.answer
	s.mu.Unlock()
	out := make(chan mapview.PropagationResult, 1)
	out <- answer
	return out
}

// ackSeenAny is an acknowledgement seen at a wording no later one reaches:
// the Propagation mode opens without it.
const ackSeenAny = 1 << 30

// dashProp is the map open on Oceanside with the seam's Propagation update,
// the acknowledgement seen and the map's ticks held.
func dashProp(t testing.TB, s *dashSeam) Dashboard {
	t.Helper()
	d := openDashMap(t, Config{Map: &mapview.Hooks{PropagationUpdate: s.update, SavePropagationAck: func(int) error { return nil }}, PropagationAck: ackSeenAny}, 133, 44)
	d.ticks = ttytest.HeldTicks
	return d
}

// dashRadarFeed answers with a loop of twelve frames over southern
// California from the source named, as the map's own tests' radar does;
// asked records each ask.
func dashRadarFeed(t testing.TB, source string, asked *[]string) func(context.Context, mapview.MapAsk) mapview.MapRadar {
	t.Helper()
	png, err := os.ReadFile("../../domains/radar/testdata/iem-frame.png")
	if err != nil {
		t.Fatal(err)
	}
	return func(_ context.Context, ask mapview.MapAsk) mapview.MapRadar {
		*asked = append(*asked, "loop")
		newest := time.Date(2026, 8, 24, 0, 55, 0, 0, time.UTC)
		var frames []tuimaps.LoopFrame
		for i := 11; i >= 0; i-- {
			frames = append(frames, tuimaps.LoopFrame{Valid: newest.Add(-time.Duration(i) * 5 * time.Minute), PNG: png})
		}
		o := tuimaps.RadarImage(mapview.RadarLayer+"/us-a", tuimaps.Image{Frames: frames, Provider: tuimaps.ProviderIEM,
			West: -126, South: 23, East: -65, North: 51, Projection: tuimaps.PlateCarree}, newest)
		return mapview.MapRadar{Overlays: []tuimaps.Overlay{o}, Source: source}
	}
}

// dashRadarMap is the map open with the alert areas and the radar on, its
// clock held at the loop's hour, every answer landed as Bubble Tea lands it.
func dashRadarMap(t testing.TB, source string, asked *[]string) Dashboard {
	t.Helper()
	d := mapDash(t, Config{Map: &mapview.Hooks{MapFeed: alertFeed, MapRadar: dashRadarFeed(t, source, asked)},
		MapLayers: []mapview.MapLayer{{Key: mapview.AlertLayer, Label: "Alert areas", On: true}, {Key: mapview.RadarLayer, Label: "Radar", On: true}}})
	d.now = func() time.Time { return time.Date(2026, 8, 24, 1, 0, 0, 0, time.UTC) }
	d, cmd := dashKey(d, "g")
	return settleDash(t, d, cmd)
}

// propDashBench is the map open in the Propagation mode over a shaped field
// at 133x44, the radar configured, its clock seven minutes past the
// snapshot, every answer and piece of work landed as Bubble Tea lands it.
func propDashBench(tb testing.TB) Dashboard {
	tb.Helper()
	at := time.Date(2026, 10, 11, 12, 0, 0, 0, time.UTC)
	s := &dashSeam{answer: mapview.PropagationResult{Snapshot: ttytest.PropShaped(at)}}
	var asked []string
	d := openDashMap(tb, Config{Map: &mapview.Hooks{PropagationUpdate: s.update, MapRadar: dashRadarFeed(tb, "MRMS", &asked)}, PropagationAck: ackSeenAny}, 133, 44)
	d.now = func() time.Time { return at.Add(7 * time.Minute) }
	d, cmd := dashKey(d, "P")
	return settleDash(tb, d, cmd)
}

// layerShown is whether the map draws a layer as its saved Settings say
// (0.19.6 D-22): the layer switched from its default, or its default.
func layerShown(d Dashboard, key string) bool {
	if on, ok := d.mapModel.Saved().Layers[key]; ok {
		return on
	}
	for _, l := range d.cfg.MapLayers { // the layers registered (P10-02)
		if l.Key == key {
			return l.On
		}
	}
	return false
}

// dashAlertLayers is the alert areas, on, as the only layer registered.
var dashAlertLayers = []mapview.MapLayer{{Key: "alert", Label: "Alert areas", On: true}}

// dashStation is the Broadcaster's transmitter the root's map tests set.
var dashStation = snapshot.LocationRef{Label: "Bonsall, CA", Lat: 33.28, Lon: -117.23}

// rainFull is d with Rain Day 4+'s density full or coarse, set through the
// map's own picker.
func rainFull(d Dashboard, full bool) Dashboard {
	if (d.mapModel.Saved().RainDetail == "full") != full {
		d.mapModel, _, _ = d.mapModel.SettingArrow(true, mapview.MapRowRainDetail, 0, d.mapEnv())
	}
	return d
}

// tempNDFD is d with the temperature's source NDFD or Open-Meteo, set through
// the map's own picker.
func tempNDFD(d Dashboard, ndfd bool) Dashboard {
	if (d.mapModel.Saved().TempSource != "open-meteo") != ndfd {
		d.mapModel, _, _ = d.mapModel.SettingArrow(true, mapview.MapRowTempSource, 0, d.mapEnv())
	}
	return d
}

// TestTheMapsWindowsTranslateBothWays holds the one switch each way between
// the Dashboard's windows and the map's (0.19.6 design MS-2, A-31): each of
// the map's is one of the Dashboard's and back, and no other window of the
// Dashboard's is the map's.
func TestTheMapsWindowsTranslateBothWays(t *testing.T) {
	theMaps := 0
	for m := modalNone; m < numModals; m++ { // every window (P10-02)
		w := mapModalOf(m)
		if w == mapview.MapModalNone {
			continue
		}
		theMaps++
		if back := modalOfMap(w); back != m {
			t.Errorf("the Dashboard's %s is the map's %d, which is the Dashboard's %s again", modalName(m), w, modalName(back))
		}
	}
	for w := mapview.MapModalMap; w <= mapview.MapModalPropFreq; w++ { // the map's five (P10-02)
		if mapModalOf(modalOfMap(w)) != w {
			t.Errorf("the map's window %d is the Dashboard's %s, which is the map's %d", w, modalName(modalOfMap(w)), mapModalOf(modalOfMap(w)))
		}
	}
	if modalOfMap(mapview.MapModalNone) != modalNone {
		t.Errorf("the map's none is the Dashboard's %s", modalName(modalOfMap(mapview.MapModalNone)))
	}
	if theMaps != 5 {
		t.Fatalf("%d of the Dashboard's windows are the map's; the map has 5 (design MS-2): a window added on one side only", theMaps)
	}
}
