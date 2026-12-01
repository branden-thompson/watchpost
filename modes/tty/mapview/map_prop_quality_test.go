package mapview

import (
	"errors"
	"strings"
	"testing"
	"time"

	ionomaps "github.com/branden-thompson/go-ionomaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/third_party/go-studs/rendering"
)

// TestOnlyTheLatestRefreshTickAsks is 0.19.0 FR-4.10 (D-94): each result sets the
// next refresh tick, and only the latest set asks - an update U asked for
// starts no second chain of ticks beside the first.
func TestOnlyTheLatestRefreshTickAsks(t *testing.T) {
	s := &seam{answer: PropagationResult{Err: errors.New("offline")}}
	d, cmd := keyCmd(t, propDash(t, s, true), "P")
	d = runProp(t, d, cmd)
	first := propTickMsg{gen: d.mapModel.mapPane.propGen, seq: d.mapModel.mapPane.propTickSeq}
	d, cmd = keyCmd(t, d, "U")
	d = runProp(t, d, cmd)
	if s.count() != 2 {
		t.Fatalf("U asked %d in all; want a second ask", s.count())
	}
	m, cmd := d.Update(first)
	if d = runProp(t, m, cmd); s.count() != 2 {
		t.Errorf("the tick set before U asked too: %d asks; one chain of ticks, not two", s.count())
	}
	m, cmd = d.Update(propTickMsg{gen: d.mapModel.mapPane.propGen, seq: d.mapModel.mapPane.propTickSeq})
	if runProp(t, m, cmd); s.count() != 3 {
		t.Errorf("the latest tick asked %d in all; want a third ask", s.count())
	}
}

// TestAReleasedMapDropsTheOldSessionsTick is 0.19.0 FR-4.10: a tick from a session
// before the map was released asks nothing in a session after it.
func TestAReleasedMapDropsTheOldSessionsTick(t *testing.T) {
	s := &seam{answer: PropagationResult{Err: errors.New("offline")}}
	d, cmd := keyCmd(t, propDash(t, s, true), "P")
	d = runProp(t, d, cmd)
	stale := propTickMsg{gen: d.mapModel.mapPane.propGen, seq: d.mapModel.mapPane.propTickSeq}
	d = d.toggleMap()
	d = withModel(d, d.mapModel.releaseMap()).toggleMap()
	d, cmd = keyCmd(t, feedAndSettle(t, d), "P")
	d = runProp(t, d, cmd)
	asked := s.count()
	m, cmd := d.Update(stale)
	if runProp(t, m, cmd); s.count() != asked {
		t.Errorf("a tick from before the release asked again (%d asks, %d before)", s.count(), asked)
	}
}

// TestAReopenedMapDrawsNoPropagationField is 0.19.0 D-154: every open is a weather
// mode, so a map reopened before it is released draws no field of the
// Propagation mode it was closed in.
func TestAReopenedMapDrawsNoPropagationField(t *testing.T) {
	d, _ := drawnDash(t)
	if len(d.mapModel.mapPane.propGiven) != 1 || len(d.mapModel.mapPane.nightGiven) != 1 {
		t.Fatalf("the fixture drew %d Propagation overlays and %d nights; want the field and the night", len(d.mapModel.mapPane.propGiven), len(d.mapModel.mapPane.nightGiven))
	}
	d = d.toggleMap().toggleMap()
	if d.mapModel.mapMode(d.mapEnv()) == modePropagation || len(d.mapModel.mapPane.propGiven) != 0 || len(d.mapModel.mapPane.nightGiven) != 0 {
		t.Errorf("reopened in mode %d with %d Propagation overlays and %d nights still drawn (Day / night is off)", d.mapModel.mapMode(d.mapEnv()), len(d.mapModel.mapPane.propGiven), len(d.mapModel.mapPane.nightGiven))
	}
}

// TestAWeatherTintFromPropagationAsksOnce is 0.19.0 FR-4.2 and the Open-Meteo
// quota: a weather tint chosen in the Propagation mode asks the temperature
// once for the weather mode it returns to, never twice.
func TestAWeatherTintFromPropagationAsksOnce(t *testing.T) {
	var asks []MapAsk
	d := openTempMap(t, false, &asks)
	ownHooks(&d).PropagationUpdate = (&seam{answer: PropagationResult{Err: errors.New("offline")}}).update
	d.mapModel.ackSeen = propAckVersion
	d = pressMap(t, d, "P")
	before := len(asks)
	d = pressMap(t, menuOn(t, d, UVLayer), "space")
	if d.mapModel.mapMode(d.mapEnv()) != modeForecast || !d.mapModel.tintChosen(UVLayer, d.mapEnv()) {
		t.Fatalf("mode %d, UV chosen %v", d.mapModel.mapMode(d.mapEnv()), d.mapModel.tintChosen(UVLayer, d.mapEnv()))
	}
	if n := len(asks) - before; n != 1 {
		t.Errorf("the tint asked the temperature %d times; want once", n)
	}
}

// TestTheNoteRowsAreCountedAsDrawn: the rows the map's size leaves for its
// notes are the notes drawn, in every mode, with a picture or without.
func TestTheNoteRowsAreCountedAsDrawn(t *testing.T) {
	d, _ := drawnDash(t)
	for _, mode := range []string{"propagation", "radar"} {
		if mode == "radar" {
			d = pressMap(t, d, "P")
		}
		for _, c := range []struct {
			ascii   bool
			instead bool
		}{{false, false}, {true, false}, {false, true}} {
			e := d
			e.cfg.ASCII = c.ascii
			if c.instead {
				e.mapModel.mapDesc = mapDescInstead
			}
			for _, w := range []int{40, e.mapModel.mapTextW(e.mapEnv())} {
				if got, want := e.mapModel.noteRowCount(w, e.mapEnv()), len(e.mapModel.noteLines(w, e.mapEnv())); got != want {
					t.Errorf("%s, ASCII %v, description instead %v, width %d: %d note rows counted, %d drawn", mode, c.ascii, c.instead, w, got, want)
				}
			}
		}
	}
}

// TestTheSourcesBadgesSayWhatFedTheSnapshot is 0.19.0 D-168 (A-42): before any
// snapshot every source's badge is dimmed; with one, PYIRI and IGRF-14 are
// lit, and SWPC is lit when foF2 is GloTEC's and dimmed when it is the
// climatology's.
func TestTheSourcesBadgesSayWhatFedTheSnapshot(t *testing.T) {
	rendering.SetColorEnabledForTest(true)
	defer rendering.SetColorEnabledForTest(false)
	climatology := ttytest.PropSnapAt(time.Now().UTC(), 18)
	climatology.Background.FoF2 = ionomaps.Climatology
	for _, c := range []struct {
		name string
		snap *ionomaps.Snapshot
		lit  map[string]bool
	}{
		{"no snapshot", nil, map[string]bool{"SWPC": false, "PYIRI": false, "IGRF-14": false}},
		{"foF2 from GloTEC", ptr(ttytest.PropSnapAt(time.Now().UTC(), 18)), map[string]bool{"SWPC": true, "PYIRI": true, "IGRF-14": true}},
		{"foF2 from the climatology", &climatology, map[string]bool{"SWPC": false, "PYIRI": true, "IGRF-14": true}},
	} {
		d := propDash(t, &seam{answer: PropagationResult{Err: errors.New("offline")}}, true)
		d.mapModel.mapPane.prop, d.mapModel.mapPane.propSnap = true, c.snap
		head := d.mapModel.propBlock(d.mapModel.scrubW(d.mapEnv()), d.mapEnv())[0]
		for badge, lit := range c.lit {
			want := chipDimmed(badge)
			if lit {
				want = frame.ChipFace(badge)
			}
			if !strings.Contains(head, want) {
				t.Errorf("%s: %s is not %s: %q", c.name, badge, map[bool]string{true: "lit", false: "dimmed"}[lit], head)
			}
			if plain := ttytest.StripANSI(head); strings.Contains(plain, "("+badge+")") == lit {
				t.Errorf("%s: without colour %s does not read %s: %q", c.name, badge, map[bool]string{true: "lit", false: "dimmed"}[lit], plain)
			}
		}
	}
}

func ptr[T any](v T) *T { return &v }
