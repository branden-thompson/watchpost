package mapview

// map_feed.go — the map's feed: asking for each lane, merging the lanes'
// answers and drawing what landed. Moved from map_pane.go whole, to hold that
// file to its size (0.19.6 D-130).

import (
	"context"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// requestFeed marks newer data wanted: on opening, on new data, when the
// view or the place changes. askFeed asks for it.
func (mm Model) requestFeed() Model {
	mm.mapPane.feedGen++
	return mm
}

// feedKey is the place and view an ask made now would be for.
func (mm Model) feedKey(e Env) feedKey {
	k := feedKey{view: mm.mapPane.viewGen}
	if loc := mm.mapPlace(e); loc != nil {
		k.place = snapshot.Key(frame.RefOf(*loc))
	}
	return k
}

// keptSeqs is the lanes' ask numbers, carried over a release so an answer
// to an ask made before it is never taken for a new one.
func keptSeqs(lanes [feedLanes]feedLane) [feedLanes]feedLane {
	var out [feedLanes]feedLane
	for i := range lanes {
		out[i].seq = lanes[i].seq
	}
	return out
}

// askFeed asks the app for the map's feed, each lane apart (0.18.0 D-268): the
// alerts and the other layers, so a slow layer never holds the alerts back.
func (mm Model) askFeed(e Env) (Model, tea.Cmd) {
	if mm.mapHooks.MapFeed == nil || mm.mapPane.m == nil || e.Window != WindowMap || mm.mapPlace(e) == nil {
		return mm, nil
	}
	cmds := make([]tea.Cmd, 0, feedLanes)
	for lane := range feedLanes { // the two lanes (P10-02)
		var cmd tea.Cmd
		mm, cmd = mm.askLane(lane, e)
		cmds = append(cmds, cmd)
	}
	return mm, tea.Batch(cmds...)
}

// askLane asks for one lane - ONE ASK IN FLIGHT (0.18.0 D-157). While one runs for
// this place and view, new data marks the lane wanted again, and one fresh ask
// follows its answer. One made stale - the place or the view has changed - is
// cancelled, and the new one asked at once. Asking anew on every snapshot
// would drop the answer being waited for, so a feed slower than the
// snapshots would never be drawn (W14's C-1).
func (mm Model) askLane(lane int, e Env) (Model, tea.Cmd) {
	key, l := mm.feedKey(e), &mm.mapPane.lanes[lane]
	if l.busy && key == l.asked {
		l.again = true
		return mm, nil
	}
	if l.stop != nil {
		l.stop() // stale: its place or view has gone
	}
	l.seq++
	l.ctx, l.stop = context.WithCancel(context.Background())
	l.busy, l.again, l.asked = true, false, key
	return mm, mm.mapFeedCmd(lane, e)
}

// mapFeedCmd is a lane's ask in flight's command, off the UI goroutine (the
// zones the alerts name may be fetched), cancelled with it.
func (mm Model) mapFeedCmd(lane int, e Env) tea.Cmd {
	feed, loc := mm.mapHooks.MapFeed, mm.mapPlace(e)
	if feed == nil || mm.mapPane.m == nil || e.Window != WindowMap || loc == nil {
		return nil
	}
	l := mm.mapPane.lanes[lane]
	gen, seq, ask, place, workers := mm.mapPane.feedGen, l.seq, mm.mapAsk(e), *loc, mm.mapPane.workers
	asked := l.ctx
	if asked == nil {
		asked = context.Background()
	}
	ask.Place, ask.Part = &place, laneParts[lane]                      // the command's own copy: the model may move on while it runs
	return workers.cmd(asked, nil, func(ctx context.Context) tea.Msg { // a stale ask stops it too
		return mapFeedMsg{gen: gen, seq: seq, lane: lane, feed: feed(ctx, ask)}
	})
}

// alertsLanded reports whether the alerts' lane has drawn an answer for the
// place and view as they are now: until it has, the description says the
// alerts are loading, never that none is there (0.18.0 D-266).
func (mm Model) alertsLanded(e Env) bool {
	if mm.mapHooks.MapFeed == nil {
		return true // no feed to wait for: the window draws no alerts at all
	}
	l := mm.mapPane.lanes[laneAlerts]
	return l.landed && l.landedFor == mm.feedKey(e)
}

// partOf is a lane's answer kept to its own part (0.18.0 D-268): the alert areas
// and their words from the alerts' lane, every other overlay from the
// layers', whatever an answer carries.
func partOf(f MapFeed, lane int) MapFeed {
	out := MapFeed{}
	if lane == laneAlerts {
		out = MapFeed{Notes: f.Notes, Undrawn: f.Undrawn, InMissing: f.InMissing, InView: f.InView, AlertsFailed: f.AlertsFailed}
	}
	for _, o := range f.Overlays { // the answer's overlays (P10-02)
		key, _, _ := strings.Cut(o.ID, "/")
		if (key == AlertLayer) != (lane == laneAlerts) {
			continue
		}
		out.Overlays = append(out.Overlays, o)
		if t, ok := f.Times[o.ID]; ok {
			if out.Times == nil {
				out.Times = map[string]TimedOverlay{}
			}
			out.Times[o.ID] = t
		}
	}
	return out
}

// mergedFeed is the lanes' newest answers as one feed: the alerts' areas and
// words, and the other layers' overlays (0.18.0 D-268).
func mergedFeed(lanes [feedLanes]feedLane) MapFeed {
	var out MapFeed
	if a := lanes[laneAlerts].feed; a != nil {
		out = *a
		out.Overlays = append([]tuimaps.Overlay(nil), a.Overlays...)
		out.Times = make(map[string]TimedOverlay, len(a.Times))
		for id, t := range a.Times {
			out.Times[id] = t
		}
	}
	if l := lanes[laneLayers].feed; l != nil {
		out.Overlays = append(out.Overlays, l.Overlays...)
		out.Notes = append(append([]string(nil), out.Notes...), l.Notes...)
		for id, t := range l.Times {
			if out.Times == nil {
				out.Times = map[string]TimedOverlay{}
			}
			out.Times[id] = t
		}
	}
	return out
}

// applyMapFeed sets the feed's overlays, takes off the ones it no longer
// has, keeps its notes, and draws.
func (mm Model) applyMapFeed(v mapFeedMsg, e Env) (Model, tea.Cmd) {
	m := mm.mapPane.m
	if m == nil || v.lane < 0 || v.lane >= feedLanes || v.seq != mm.mapPane.lanes[v.lane].seq {
		return mm, nil // a cancelled ask's answer: the ask in flight is newer
	}
	l := &mm.mapPane.lanes[v.lane]
	l.busy = false
	if l.stop != nil {
		l.stop() // its context let go
		l.stop, l.ctx = nil, nil
	}
	if mm.feedKey(e) != l.asked { // the view moved since it was asked: its settle tick asks for the new one
		return mm.feedAgainCmd(v.lane, nil, e)
	}
	v.feed = mm.feedForLayers(partOf(v.feed, v.lane), e) // its own part; a layer switched off draws nothing (0.18.0 W1.11)
	l.applied, l.landed, l.landedFor, l.feed = v.gen, true, l.asked, &v.feed
	if v.lane == laneAlerts {
		mm = mm.timed("answered:feed", e)
	} else {
		mm = mm.timed("answered:layers", e)
	}
	mm = mm.RefreshCost(e)
	merged := mergedFeed(mm.mapPane.lanes)
	mm.mapPane.feed = &merged
	mm = mm.setFeed(merged, e)
	return mm.feedAgainCmd(v.lane, mm.mapWorkCmd(e), e)
}

// feedAgainCmd is after a lane's answer: the one fresh ask new data wanted
// while it ran, if any (0.18.0 D-157), beside cmd.
func (mm Model) feedAgainCmd(lane int, cmd tea.Cmd, e Env) (Model, tea.Cmd) {
	if !mm.mapPane.lanes[lane].again {
		return mm, cmd
	}
	mm, again := mm.askLane(lane, e)
	return mm, tea.Batch(cmd, again)
}

// setFeed sets the feed's overlays, each with its span in the mode (0.18.0 D-98),
// takes off the ones it no longer has, keeps its notes, and draws.
func (mm Model) setFeed(feed MapFeed, e Env) Model {
	notes := append([]string(nil), feed.Notes...)
	refused := map[string]int{} // a layer's refusals, said once (0.18.0 U2-29)
	firstErr := map[string]string{}
	var order []string
	want := make([]tuimaps.Overlay, 0, len(feed.Overlays))
	for _, o := range feed.Overlays {
		if t, ok := feed.Times[o.ID]; ok {
			o.During = mm.spanFor(t, e)
		}
		want = append(want, o)
	}
	// One loop with radar's and temperature's (0.18.0 D-257): an unchanged overlay
	// is not handed in again (U1-28), and a refused one keeps the area drawn
	// before it (U2-14).
	given, _ := mm.reconcile(mm.mapPane.given, want, func(o tuimaps.Overlay, err error) {
		key, _, _ := strings.Cut(o.ID, "/")
		if refused[key] == 0 {
			order, firstErr[key] = append(order, key), err.Error()
		}
		refused[key]++
	})
	for _, key := range order { // ours to fix, never the listener's: the diagnostics', once a layer (0.18.0 U2-29, D-124)
		mm.problem(mm.layerLabel(key, e)+": "+strconv.Itoa(refused[key])+" not drawn - "+firstErr[key], e)
	}
	mm.mapPane.undrawn = mm.sayUndrawn(feed.Undrawn, e)
	mm.mapPane.given, mm.mapPane.notes, mm.mapPane.inMissing, mm.mapPane.inView = given, notes, feed.InMissing, feed.InView
	mm.mapPane.drawnSev = map[string]bool{}
	for _, o := range feed.Overlays {
		for _, f := range o.Features {
			if w := strings.ToLower(f.Severity.Word()); w != "" {
				mm.mapPane.drawnSev[w] = true
			}
		}
	}
	return mm.renderMap(e)
}
