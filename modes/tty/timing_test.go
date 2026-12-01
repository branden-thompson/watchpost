package tty

import (
	"testing"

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
