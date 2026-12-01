package mapdata

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// TestTheTimingLogIsOnlyThereWhenAskedFor is W14's instrument (0.18.0 D-154): under
// WATCHPOST_DEBUG_TIMING=1 the dashboard is handed a keeper; otherwise it is
// handed nothing, and nothing is measured.
func TestTheTimingLogIsOnlyThereWhenAskedFor(t *testing.T) {
	t.Setenv("WATCHPOST_DEBUG_TIMING", "")
	if l := newTimingLog(); l != nil || l.hook() != nil || l.last() != nil {
		t.Error("with the switch off there must be no keeper and no hook")
	}
	t.Setenv("WATCHPOST_DEBUG_TIMING", "1")
	if l := newTimingLog(); l == nil || l.hook() == nil {
		t.Error("with the switch on the dashboard must be handed a keeper")
	}
}

// TestTheTimingLogKeepsTheNewestInOrder: each interval kept in order with a
// rising sequence number - so a reader polling /debug/counters loses and
// repeats nothing - the newest timingsKept of them, each saying when it was
// measured. The counters' half is TestTheTimingsReachTheCounters.
func TestTheTimingLogKeepsTheNewestInOrder(t *testing.T) {
	t.Setenv("WATCHPOST_DEBUG_TIMING", "1")
	l := newTimingLog()
	for i := range timingsKept + 3 {
		l.hook()(mapview.Timing{Trigger: "open", Event: "settled", After: time.Duration(i) * time.Millisecond})
	}
	got := l.last()
	if len(got) != timingsKept || got[0].Seq != 4 || got[len(got)-1].Seq != timingsKept+3 {
		t.Fatalf("kept %d, seq %d..%d; want the newest %d, 4..%d", len(got), got[0].Seq, got[len(got)-1].Seq, timingsKept, timingsKept+3)
	}
	if got[len(got)-1].At.IsZero() {
		t.Error("each interval says when it was measured, so a reader can place it in a phase")
	}
	if got[len(got)-1].MS != float64(timingsKept+2) || got[0].Trigger != "open" || got[0].Event != "settled" {
		t.Errorf("a record says %+v", got[len(got)-1])
	}
}

// TestTheFeedTimesItsStages is W14's stage measure: with the instrument on, a
// feed ask says how long each stage took - each input, the zones, the
// overlays - so a change to the alerts' cold answer (~5.3 s) is aimed at a
// measured stage rather than a guessed one.
func TestTheFeedTimesItsStages(t *testing.T) {
	t.Setenv("WATCHPOST_DEBUG_TIMING", "1")
	loc, srv := m1Fixture(t, "01-covers-oak-ridge")
	fd := &Feeds{mu: &sync.Mutex{}, zoneShapes: zoneStore(t, srv.URL), timings: newTimingLog()}
	fd.mapFeed(context.Background(), mapview.MapAsk{Snap: &snapshot.Snapshot{Locations: []snapshot.Location{loc}}, Place: &loc})
	got := map[string]bool{}
	for _, r := range fd.timings.last() {
		if r.Trigger == "feed" {
			got[r.Event] = true
		}
	}
	for _, want := range []string{"inputs", "input:alerts", "zones", "overlays", "whole"} {
		if !got[want] {
			t.Errorf("the feed did not time %q: %v", want, got)
		}
	}
	quiet := &Feeds{mu: &sync.Mutex{}, zoneShapes: zoneStore(t, srv.URL)} // the instrument off: nothing kept, nothing asked of it
	quiet.mapFeed(context.Background(), mapview.MapAsk{Snap: &snapshot.Snapshot{Locations: []snapshot.Location{loc}}, Place: &loc})
	if quiet.timings.last() != nil {
		t.Error("with the instrument off the feed kept timings")
	}
}
