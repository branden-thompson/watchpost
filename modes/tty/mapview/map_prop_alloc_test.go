package mapview

// map_prop_alloc_test.go — the Propagation mode's frame pinned as the
// weather modes' is (0.18.0 FR-8.3): a memo hit, a miss, colour off and on, and a
// draw.

import (
	"strings"
	"testing"
	"time"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// propBench is the map in the Propagation mode, a shaped snapshot drawn, its
// clock pinned so the age holds still, every piece of work landed.
func propBench(tb testing.TB) host {
	tb.Helper()
	t := tb
	at := time.Date(2026, 10, 11, 12, 0, 0, 0, time.UTC)
	s := &seam{answer: PropagationResult{Snapshot: ttytest.PropShaped(at)}}
	var asked []string
	d := openMap(t, hostConfig{Map: &Hooks{PropagationUpdate: s.update, MapRadar: radarFeed(t, "MRMS", &asked)}, PropagationAck: propAckVersion}, 133, 44)
	d.now = func() time.Time { return at.Add(7 * time.Minute) }
	d, cmd := keyCmd(t, d, "P")
	d = runProp(t, d, cmd)
	return settleWork(d)
}

// settleWork lands every piece of the map's work.
func settleWork(d host) host {
	for cmd := d.mapModel.mapWorkCmd(d.mapEnv()); cmd != nil; cmd = d.mapModel.mapWorkCmd(d.mapEnv()) {
		m, _ := d.Update(cmd())
		d = m
	}
	return d
}

// BenchmarkPropRenderMap is the frame the host draws as the map moves
// (0.19.0 D-282): each op pans one step, west and east in turn, lands the work the
// pan asks for, and draws the map over the shaped field - never an unchanged
// view, which measures the row cache rather than a frame.
func BenchmarkPropRenderMap(b *testing.B) {
	d := propBench(b)
	b.ReportAllocs()
	west := true
	for b.Loop() {
		key := map[bool]string{true: "left", false: "right"}[west]
		west = !west
		d, _ = keyCmd(b, d, key)
		d = settleWork(d)
		_ = d.mapModel.renderMap(d.mapEnv())
	}
}

// TestAPropagationFrameAsksNoLibrary is the map's half of
// TestPropagationFrameAllocBudget (0.19.6 D-22): drawing the Propagation
// window, as a frame whose memo missed does, asks nothing of the library.
func TestAPropagationFrameAsksNoLibrary(t *testing.T) {
	d := propBench(t)
	calls := &[]string{}
	d.mapModel.mapPane.calls = calls
	if text := windowText(d); !strings.Contains(ttytest.StripANSI(text), "MODE:") {
		t.Fatal("the fixture drew no Propagation block: this proves nothing")
	}
	_ = windowText(d)
	if len(*calls) != 0 {
		t.Errorf("a frame called the library: %v", *calls)
	}
}
