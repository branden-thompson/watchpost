package mapview

// map_playback_test.go — 0.18.0 F-192 to F-194 (0.19.0 FR-7.2, D-361): the map's playback
// speed, a Setting of 1000 to 200 ms a frame, 500 by default, the flash limit
// said past 400 ms; the radar's loop and Forecast mode both step at it.

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// TestPlaybackSpeedIsASettingOf500ByDefault is 0.19.0 D-361: the row's choices, its
// default, the file's word for each, and the save.
func TestPlaybackSpeedIsASettingOf500ByDefault(t *testing.T) {
	d := mapHost(t, hostConfig{})
	if d.mapModel.mapPlayback != 500*time.Millisecond || playbackLabel(d.mapModel.mapPlayback) != "500 ms a frame" {
		t.Fatalf("by default the speed is %v, %q", d.mapModel.mapPlayback, playbackLabel(d.mapModel.mapPlayback))
	}
	want := []time.Duration{1000, 750, 500, 400, 300, 200}
	for i, c := range playbackChoices {
		if c != want[i]*time.Millisecond {
			t.Errorf("choice %d is %v; want %v ms", i, c, want[i])
		}
	}
	if d = d.withMap(d.mapModel.cycleMapPlayback(true)); d.mapModel.mapPlayback != 400*time.Millisecond || d.mapModel.Saved().PlaybackMs != 400 {
		t.Errorf("one step on is %v, saved as %d", d.mapModel.mapPlayback, d.mapModel.Saved().PlaybackMs)
	}
	if d = d.withMap(d.mapModel.cycleMapPlayback(false)); d.mapModel.Saved().PlaybackMs != 0 {
		t.Errorf("the default is saved as %d; want it left out", d.mapModel.Saved().PlaybackMs)
	}
	for ms, speed := range map[int]time.Duration{0: 500 * time.Millisecond, 1000: time.Second, 200: 200 * time.Millisecond, 123: 500 * time.Millisecond} {
		if got := playbackByKey(ms); got != speed {
			t.Errorf("the file's %d reads as %v; want %v", ms, got, speed)
		}
	}
	if got := mapHost(t, hostConfig{MapPlaybackMs: 750}).mapModel.mapPlayback; got != 750*time.Millisecond {
		t.Errorf("a file saying 750 opens at %v", got)
	}
}

// TestThePlaybackSpeedReachesTheLoop is 0.19.0 D-361: the library plays the radar's
// loop at the speed chosen, and a change reaches it at once.
func TestThePlaybackSpeedReachesTheLoop(t *testing.T) {
	var asked []string
	d := openRadarMap(t, "MRMS", &asked)
	if got := d.mapModel.mapPane.m.Loop().Step; got != 500*time.Millisecond {
		t.Fatalf("the loop steps every %v; want the default 500 ms", got)
	}
	d = d.withMap(d.mapModel.cycleMapPlayback(false)) // to 750
	if got := d.mapModel.mapPane.m.Loop().Step; got != 750*time.Millisecond {
		t.Errorf("after the change the loop steps every %v; want 750 ms", got)
	}
}

// TestTheFastSpeedsSayTheFlashLimit is 0.19.0 D-361 (0.18.0 D-59): the two choices
// past the library's 2.5-changes-a-second ceiling say so beside them.
func TestTheFastSpeedsSayTheFlashLimit(t *testing.T) {
	for _, c := range playbackChoices {
		past := strings.Contains(playbackLabel(c), "past the flash limit")
		if want := c < 400*time.Millisecond; past != want {
			t.Errorf("%v: says the flash limit %v; want %v (%q)", c, past, want, playbackLabel(c))
		}
	}
}

// TestForecastStepsAtThePlaybackSpeed is 0.19.0 D-361: Forecast mode steps at the
// speed chosen and holds its last day 2 s whatever the speed.
func TestForecastStepsAtThePlaybackSpeed(t *testing.T) {
	for _, c := range playbackChoices {
		if n := forecastHoldSteps(c); time.Duration(n)*c < 2*time.Second || time.Duration(n-1)*c >= 2*time.Second {
			t.Errorf("at %v the last day is held %d steps, %v; want the least that makes 2 s", c, n, time.Duration(n)*c)
		}
	}
	var asks []MapAsk
	d := openTempMap(t, false, &asks)
	m, _, _ := d.handleMapKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	d = m
	last := len(d.mapModel.forecastSteps(d.mapEnv())) - 1
	for range last {
		mm, _ := d.Update(forecastTickMsg{gen: d.mapModel.mapPane.fcGen})
		d = mm
	}
	held := 0
	for d.mapModel.mapPane.fcStep == last && held < 10 {
		mm, _ := d.Update(forecastTickMsg{gen: d.mapModel.mapPane.fcGen})
		d = mm
		held++
	}
	if held != forecastHoldSteps(500*time.Millisecond) {
		t.Errorf("at 500 ms the last day held %d ticks; want %d, 2 s", held, forecastHoldSteps(500*time.Millisecond))
	}
}

// TestReduceMotionStillsTheMap is 0.19.0 D-360: Reduce motion on, the library's ReduceMotion is on, so
// the radar's loop does not play and says why; Forecast mode does not play.
func TestReduceMotionStillsTheMap(t *testing.T) {
	var asked []string
	d := reduced(openRadarMap(t, "MRMS", &asked))
	d.mapModel = d.mapModel.renderMap(d.mapEnv())
	m, _, _ := d.handleMapKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	d = m
	if st := d.mapModel.mapPane.m.Loop(); st.Playing || st.Off != tuimaps.OffReduceMotion {
		t.Errorf("space under Reduce motion left the loop %+v", st)
	}
	if row := ttytest.StripANSI(strings.Join(d.mapModel.scrubRows(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv()), "\n")); !strings.Contains(row, "REDUCE MOTION") {
		t.Errorf("the timeline does not say why the loop is still:\n%s", row)
	}
	var asks []MapAsk
	f := reduced(openTempMap(t, false, &asks))
	if m, cmd, _ := f.handleMapKey(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}); m.mapModel.mapPane.fcPlaying || cmd != nil {
		t.Error("space under Reduce motion played the forecast")
	}
}

// reduced is h with Reduce motion switched on, as the Dashboard switches it
// for the map.
func reduced(h host) host {
	h.reduceMotion = true
	h.mapModel = h.mapModel.MotionChanged(h.mapEnv())
	return h
}
