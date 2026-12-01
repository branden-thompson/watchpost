package mapview

// map_inview_test.go — 0.18.0 D-66 (UAT-1 U1-15) and D-76: the map draws
// every alert in view, and there is no scope to choose. The ask carries the
// view's box; the feed is asked again once panning stops - 600 ms after the
// last move - never on every key.

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTheAskCarriesTheView(t *testing.T) {
	d := openMap(t, hostConfig{}, 133, 44)
	v := d.mapModel.mapAsk(d.mapEnv()).View
	if !(v.W < v.E && v.S < v.N) {
		t.Fatalf("the ask's view is %+v", v)
	}
	if !(v.W < -117.38 && -117.38 < v.E && v.S < 33.2 && 33.2 < v.N) {
		t.Errorf("the view %+v does not hold the place it is centred on", v)
	}
}

func TestTheFeedIsAskedOnceThePanningStops(t *testing.T) {
	asked := 0
	feed := func(ctx context.Context, ask MapAsk) MapFeed {
		asked++
		return boxFeed(-117.6, -117.1, false)(ctx, ask)
	}
	d := openMap(t, hostConfig{Map: &Hooks{MapFeed: feed}}, 133, 44)
	before := asked
	m, cmd := d.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	m, _ = d.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	if cmd == nil || d.mapModel.mapPane.viewGen < 2 {
		t.Fatalf("panning scheduled nothing (view generation %d)", d.mapModel.mapPane.viewGen)
	}
	m, _ = d.Update(mapViewSettledMsg{gen: d.mapModel.mapPane.viewGen - 1}) // the first pan's settling: superseded
	if md := m; md.mapModel.mapFeedCmd(laneAlerts, md.mapEnv()) != nil && md.mapModel.mapPane.feedGen != d.mapModel.mapPane.feedGen {
		t.Error("a superseded settling asked the feed")
	}
	m, cmd = d.Update(mapViewSettledMsg{gen: d.mapModel.mapPane.viewGen})
	d = m
	if d.mapModel.mapPane.feedGen == 0 || cmd == nil {
		t.Fatal("the settled view did not ask the feed")
	}
	d = feedAndSettle(t, d)
	if asked <= before {
		t.Error("the feed was not asked once the panning stopped")
	}
	closed, _ := pressKey(d, "g")
	gen := closed.mapModel.mapPane.feedGen
	m, _ = closed.Update(mapViewSettledMsg{gen: closed.mapModel.mapPane.viewGen})
	if m.mapModel.mapPane.feedGen != gen {
		t.Error("a settling that lands after the map closed asked the feed")
	}
}
