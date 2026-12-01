package mapview

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// feedAsks counts the feed answers a command's messages carry: each is one
// ask the command made.
func feedAsks(t *testing.T, cmd tea.Cmd) []mapFeedMsg {
	t.Helper()
	var out []mapFeedMsg
	for _, m := range ttytest.MsgsOf(t, cmd) {
		if f, ok := m.(mapFeedMsg); ok && f.lane == laneAlerts { // the alerts' lane; the layers' keeps the same rule (0.18.0 D-268)
			out = append(out, f)
		}
	}
	return out
}

// TestAFeedAskIsOneAtATime is 0.18.0 D-157: with an ask in flight, new data asks
// nothing more - it marks the feed wanted again - and when the answer lands it
// is drawn, and one fresh ask follows; then no more. A snapshot that asked anew
// would drop the answer it was waiting for, so under a feed slower than the
// snapshots nothing would ever be drawn (W14's C-1).
func TestAFeedAskIsOneAtATime(t *testing.T) {
	asked := 0
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: squareFeed(&asked, "Wind Warning")}})
	d, open := pressKey(d, "g")
	for range 3 { // three publishes while the opening's ask is in flight
		m, cmd := d.Update(hostSnapshot{Snap: ttytest.PlacedSnap()})
		d = m
		if n := len(feedAsks(t, cmd)); n != 0 {
			t.Fatalf("new data asked the feed %d times with an ask in flight", n)
		}
	}
	answers := feedAsks(t, open)
	if len(answers) != 1 {
		t.Fatalf("the opening asked %d times, want once", len(answers))
	}
	m, cmd := d.Update(answers[0])
	d = m
	if _, drawn := d.mapModel.mapPane.given["alert/Wind Warning"]; !drawn {
		t.Error("the answer for the place and view in view was not drawn")
	}
	again := feedAsks(t, cmd)
	if len(again) != 1 {
		t.Fatalf("after the answer, %d asks followed; want the one the new data wanted", len(again))
	}
	m, cmd = d.Update(again[0])
	d = m
	if n := len(feedAsks(t, cmd)); n != 0 {
		t.Errorf("with nothing new wanted, the answer asked again %d times", n)
	}
}

// TestAStaleFeedAskIsCancelled is 0.18.0 D-157's other half: a move makes the ask in
// flight stale, so its settle tick cancels it and asks for the new view; the
// stale ask's answer, landing late, is never drawn.
func TestAStaleFeedAskIsCancelled(t *testing.T) {
	cancelled := make(chan struct{}, 4)
	var asked atomic.Int64
	feed := func(ctx context.Context, ask MapAsk) MapFeed {
		if ask.Part == FeedLayers {
			return MapFeed{} // the layers' lane answers at once; the alerts' is the one under test
		}
		if asked.Add(1) == 1 { // the opening's alerts ask: hangs until cancelled
			<-ctx.Done()
			cancelled <- struct{}{}
			return MapFeed{Notes: []string{"stale"}}
		}
		return MapFeed{Notes: []string{"fresh"}}
	}
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: feed}})
	d, open := pressKey(d, "g")
	stale := make(chan tea.Msg, 4)
	go runEach(open, stale) // the opening's commands, each on its own goroutine as Bubble Tea runs them
	m, _ := d.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	m, cmd := d.Update(mapViewSettledMsg{gen: d.mapModel.mapPane.viewGen})
	d = m
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("the move's settle did not cancel the stale ask")
	}
	for msg := range stale { // the alerts' lane's late answer; the layers' may land first
		m, _ = d.Update(msg)
		d = m
		if f, ok := msg.(mapFeedMsg); ok && f.lane == laneAlerts {
			break
		}
	}
	for _, n := range d.mapModel.mapPane.notes {
		if n == "stale" {
			t.Error("the cancelled ask's answer was drawn")
		}
	}
	fresh := feedAsks(t, cmd)
	if len(fresh) != 1 {
		t.Fatalf("the settled view asked %d times, want once", len(fresh))
	}
	m, _ = d.Update(fresh[0])
	d = m
	if len(d.mapModel.mapPane.notes) != 1 || d.mapModel.mapPane.notes[0] != "fresh" {
		t.Errorf("the new view's answer was not drawn: %v", d.mapModel.mapPane.notes)
	}
}

// runEach runs a command as Bubble Tea does - a batch's commands each on its
// own goroutine - and sends any feed answer on out. A timer's command just
// sleeps on its goroutine.
func runEach(cmd tea.Cmd, out chan<- tea.Msg) {
	if cmd == nil {
		return
	}
	switch m := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range m {
			go runEach(c, out)
		}
	case mapFeedMsg:
		out <- m
	}
}

// TestAMoveAsksTheFeedOnceWhenItSettles is W14's P-2, 0.18.0 D-66 as ruled: "never on
// every key". A pan, zoom or region key asks nothing; its settle tick asks
// once.
func TestAMoveAsksTheFeedOnceWhenItSettles(t *testing.T) {
	asked := 0
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: squareFeed(&asked, "Wind Warning")}})
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyRight}, {Code: '+', Text: "+"}, {Code: '1', Text: "1"}} {
		m, cmd := d.Update(key)
		d = m
		if n := len(feedAsks(t, cmd)); n != 0 {
			t.Errorf("%s asked the feed %d times before the view settled", key.String(), n)
		}
		m, cmd = d.Update(mapViewSettledMsg{gen: d.mapModel.mapPane.viewGen})
		d = m
		asks := feedAsks(t, cmd)
		if len(asks) != 1 {
			t.Errorf("%s's settle asked %d times, want once", key.String(), len(asks))
			continue
		}
		m, _ = d.Update(asks[0])
		d = m
	}
}

// TestAnAnswerForAViewLeftIsNotDrawn: a pan moves the view while the ask
// runs; its answer, landing before the pan's settle tick, is for a view no
// longer shown and is not drawn - the settle tick asks for the new one.
func TestAnAnswerForAViewLeftIsNotDrawn(t *testing.T) {
	calls := 0
	feed := func(_ context.Context, _ MapAsk) MapFeed {
		calls++
		return MapFeed{Notes: []string{fmt.Sprint("answer ", calls)}}
	}
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: feed}})
	d, open := pressKey(d, "g")
	answers := feedAsks(t, open) // asked for the view as it opened
	m, _ := d.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	d = m
	m, _ = d.Update(answers[0]) // lands after the pan, before its settle tick
	d = m
	for _, n := range d.mapModel.mapPane.notes {
		if n == "answer 1" {
			t.Error("the answer for the view the pan left was drawn")
		}
	}
	m, cmd := d.Update(mapViewSettledMsg{gen: d.mapModel.mapPane.viewGen})
	d = m
	if n := len(feedAsks(t, cmd)); n != 1 {
		t.Errorf("the settled view asked %d times, want once", n)
	}
}

// TestAnAnswerIsDrawnWhenOnlyTheMapsSizeChanged (W14): keyed on the view's
// box, an answer would be dropped and nothing asked again, because the box
// follows the map's size, which shrinks as notes and the description fill in
// - no move at all. A view is the listener's: a move or a resize, which is
// viewGen.
func TestAnAnswerIsDrawnWhenOnlyTheMapsSizeChanged(t *testing.T) {
	asked := 0
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: squareFeed(&asked, "Wind Warning")}})
	d, open := pressKey(d, "g")
	answers := feedAsks(t, open)
	before := d.mapModel.mapAsk(d.mapEnv()).View
	d.mapModel.mapPane.notes = []string{"a note", "another", "and a third, as the station's data fills in"}
	if d.mapModel.mapAsk(d.mapEnv()).View == before {
		t.Fatal("control: the notes did not change the map's size, so this proves nothing")
	}
	m, _ := d.Update(answers[0])
	d = m
	if _, drawn := d.mapModel.mapPane.given["alert/Wind Warning"]; !drawn {
		t.Error("an answer was dropped because the map's size changed, with no move")
	}
}

// TestTheAskSaysWhatIsSwitchedOff is the dashboard's half of W14's P-3 and
// 0.18.0 D-160: the feed's ask carries the Fire and Quakes rows and the alert
// switches as the listener set them, so what is off is never fetched.
func TestTheAskSaysWhatIsSwitchedOff(t *testing.T) {
	d := mapHost(t, hostConfig{MapLayers: []MapLayer{{Key: AlertLayer, On: true}, {Key: FireLayer, On: true}, {Key: QuakeLayer, On: true}}})
	if a := d.mapModel.mapAsk(d.mapEnv()); !a.Fire || !a.Quakes || a.AlertsOff || len(a.AlertCategoriesOff) != 0 {
		t.Fatalf("with everything on the ask says %+v", a)
	}
	off := AlertCategories()[0].Key
	d.mapModel.mapLayerChoice = layerChoiceKey(map[string]bool{FireLayer: false, QuakeLayer: false, AlertCategorySwitch(off): false})
	a := d.mapModel.mapAsk(d.mapEnv())
	if a.Fire || a.Quakes || len(a.AlertCategoriesOff) != 1 || a.AlertCategoriesOff[0] != off {
		t.Errorf("with Fire, Quakes and %s off the ask says Fire %v Quakes %v categories off %v", off, a.Fire, a.Quakes, a.AlertCategoriesOff)
	}
	d.mapModel.mapLayerChoice = layerChoiceKey(map[string]bool{AlertLayer: false})
	if !d.mapModel.mapAsk(d.mapEnv()).AlertsOff {
		t.Error("with the Alert areas layer off the ask does not say so")
	}
}

// TestClosingTheMapTellsTheApp is 0.18.0 D-162's signal: the app lets the zone
// store's memory go when the map is closed - really closed, not under a
// window opened over it (D-106's stack), which returns to it.
func TestClosingTheMapTellsTheApp(t *testing.T) {
	closed := 0
	d := mapHost(t, hostConfig{Map: &Hooks{MapClosed: func() { closed++ }}})
	d, _ = pressKey(d, "g")
	d = d.open(hostOther) // a window of the Dashboard's over the map, Help say: the map is under it, not closed (0.19.6 D-22)
	if closed != 0 {
		t.Fatalf("a window opened over the map was taken for its closing (%d)", closed)
	}
	d = d.close() // back to the map
	if closed != 0 || d.modal != MapModalMap {
		t.Fatalf("returning to the map closed it (%d times, window %d)", closed, d.modal)
	}
	d, _ = pressKey(d, "esc") // the map closed
	if closed != 1 {
		t.Errorf("the map closed and the app was told %d times, want once", closed)
	}
	d, _ = pressKey(d, "g")
	_, _ = pressKey(d, "g") // g closes it too
	if closed != 2 {
		t.Errorf("g closed the map and the app was told %d times in all, want 2", closed)
	}
}
