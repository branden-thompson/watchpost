package tty

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/mapview"
)

// TestAKeyIsTimedToItsFrame is M6's second half: a key, from its arrival to
// the frame it produced, said once - a frame with no key before it says
// nothing.
func TestAKeyIsTimedToItsFrame(t *testing.T) {
	var got []mapview.Timing
	d := goldenDash(t, false)
	d.cfg.FrameTimed = func(t mapview.Timing) { got = append(got, t) } // the Router's ear; the map's is the map's tests'
	r := NewRouter(d)
	m, _ := r.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	r = m.(Router)
	_ = r.View()
	_ = r.View()
	keys := 0
	for _, e := range got {
		if e.Event == "key" {
			keys++
		}
	}
	if keys != 1 {
		t.Errorf("one key and two frames said %d key timings, want 1", keys)
	}
}

// TestTheFrameRateIsMeasured is W14's next measure: with the map open the
// station costs ~7-8 % of a core (the sampler's cumulative CPU; the Go profiler
// undercounted it ~15x on this machine), and redrawing the frame - the
// terminal's width and grapheme work on every line - was the largest part a
// native sampler saw. How often the frame is drawn is the number that
// decides it: every hundredth frame says how long the hundred took.
func TestTheFrameRateIsMeasured(t *testing.T) {
	var got []mapview.Timing
	d := goldenDash(t, false)
	d.cfg.FrameTimed = func(t mapview.Timing) { got = append(got, t) } // the Router's ear; the map's is the map's tests'
	r := NewRouter(d)
	for range 250 {
		_ = r.View()
	}
	n := 0
	for _, e := range got {
		if e.Event == "frames100" {
			n++
			if e.After <= 0 {
				t.Errorf("a hundred frames took %v", e.After)
			}
		}
	}
	if n != 2 {
		t.Errorf("250 frames said %d hundreds, want 2", n)
	}
}

// TestTheMapsInstrumentChangesNothingInTheFrame is the root's half of the
// map's TestTheInstrumentChangesNothingItMeasures (red team RR F2): the whole
// frame, the map opened and settled at one clock, is the same with the map's
// timing hook on and off, so the instrument changes nothing the Dashboard
// draws around the map either.
func TestTheMapsInstrumentChangesNothingInTheFrame(t *testing.T) {
	at := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	frame := func(timed func(mapview.Timing)) (string, int) {
		n := 0
		hook := timed
		if timed != nil {
			hook = func(tm mapview.Timing) { n++; timed(tm) }
		}
		d := mapDash(t, Config{Map: &mapview.Hooks{Timed: hook, MapFeed: alertFeed, MapRadar: dashRadarFeed(t, "MRMS", new([]string))},
			MapLayers: []mapview.MapLayer{{Key: mapview.AlertLayer, Label: "Alert areas", On: true}, {Key: mapview.RadarLayer, Label: "Radar", On: true}}})
		d.now = func() time.Time { return at }
		for _, k := range []string{"g", "1"} { // open the map, then zoom to a region: an ask its answers are timed against
			var cmd tea.Cmd
			d, cmd = dashKey(d, k)
			d = settleDash(t, d, cmd)
		}
		return d.View().Content, n
	}
	on, heard := frame(func(mapview.Timing) {})
	off, _ := frame(nil)
	if heard == 0 {
		t.Fatal("the hook heard nothing, so this proves nothing")
	}
	if on != off {
		t.Error("the map's instrument changed the frame it measured")
	}
}
