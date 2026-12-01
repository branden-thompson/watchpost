package mapview

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// notedFeed is a feed with three notes, as the heavy workload's answers
// carry: what pushes the map under its floor at 149x38.
func notedFeed(n int) func(context.Context, MapAsk) MapFeed {
	return func(context.Context, MapAsk) MapFeed {
		var notes []string
		for i := range n {
			notes = append(notes, strings.Repeat("A note the feed carries about the alerts in view. ", 1)+string(rune('A'+i)))
		}
		return MapFeed{Notes: notes}
	}
}

// sizedMap opens the map at a terminal size with the radar timeline held and
// the feed's notes in.
func sizedMap(t *testing.T, w, h, notes int) host {
	t.Helper()
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: notedFeed(notes), MapRadar: radarFeed(t, "MRMS", new([]string))}})
	m, _ := d.Update(tea.WindowSizeMsg{Width: w, Height: h})
	d = m
	d, _ = pressKey(d, "g")
	return feedAndSettle(t, d)
}

// TestTheMapKeepsItsFloorWhenTheTerminalCanHoldIt is 0.18.0 D-159 as 0.19.0 D-194 sizes it:
// the window runs from the top inset to the bottom one, so its own status,
// notes and radar timeline never push the map under 69x12 where the terminal
// can hold it (W14, C-7).
func TestTheMapKeepsItsFloorWhenTheTerminalCanHoldIt(t *testing.T) {
	d := sizedMap(t, 149, 38, 3)
	if len(d.mapModel.mapPane.notes) != 3 || !d.mapModel.radarTimelineOn() {
		t.Fatal("control: the notes or the radar timeline are not in, so this proves nothing")
	}
	if !d.mapModel.mapFits(d.mapEnv()) {
		t.Fatalf("at 149x38 the map is %v, under its floor %v", d.mapModel.mapBodySize(d.mapEnv()), mapMinBody)
	}
	if d.modalMax() != 38-frame.TopInset-frame.BottomInset-2 {
		t.Errorf("the window is %d rows; its ceiling is the rows between the insets but its borders (32)", d.modalMax())
	}
	if strings.Contains(windowText(d), "The map needs") {
		t.Error("the window shows the floor's notice in place of the map")
	}
	// The ceiling holds them: here the notes still show in full, nothing collapsed.
	if notes := ttytest.StripANSI(strings.Join(d.mapModel.noteLines(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv()), "\n")); !strings.Contains(notes, "A note the feed carries") {
		t.Errorf("the notes collapsed where the window could grow to hold them:\n%s", notes)
	}
}

// TestTheWindowNeverPassesItsCeiling: on a terminal too short even with the
// notes yielded, the window stops at the bottom inset (0.19.0 D-194) and the
// floor's notice says so honestly (0.18.0 FR-1.4) - the dashboard is never covered.
func TestTheWindowNeverPassesItsCeiling(t *testing.T) {
	d := sizedMap(t, 149, 26, 3) // ceiling 20: 2 status, 9 timeline, 1 note line need 24
	if d.modalMax() != 26-frame.TopInset-frame.BottomInset-2 {
		t.Errorf("the window is %d rows; it stops at the ceiling, 20", d.modalMax())
	}
	if d.mapModel.mapFits(d.mapEnv()) {
		t.Fatal("control: the map fits here, so this proves nothing about the ceiling")
	}
}

// TestAMapNotDrawnIsReportedToTheInstrument is the render check W14's
// workload owes (the HUM LEAD: "everything that's supposed to render,
// ACTUALLY renders"): a draw that falls under the floor - the notice shown in
// the map's place - is said to the instrument, so a run that loses its map
// cannot pass for one that drew it.
func TestAMapNotDrawnIsReportedToTheInstrument(t *testing.T) {
	var got []Timing
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: notedFeed(3), MapRadar: radarFeed(t, "MRMS", new([]string)), Timed: func(tm Timing) { got = append(got, tm) }}})
	m, _ := d.Update(tea.WindowSizeMsg{Width: 149, Height: 28})
	d = m
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	under := 0
	for _, tm := range got {
		if tm.Trigger == "render" && tm.Event == "below-floor" {
			under++
		}
	}
	if d.mapModel.mapFits(d.mapEnv()) || under == 0 {
		t.Errorf("the map was not drawn (fits %v) and the instrument was told %d times", d.mapModel.mapFits(d.mapEnv()), under)
	}
	got = nil
	d = sizedMap(t, 149, 38, 3)
	ownHooks(&d).Timed = func(tm Timing) { got = append(got, tm) }
	d.mapModel = d.mapModel.renderMap(d.mapEnv())
	for _, tm := range got {
		if tm.Event == "below-floor" {
			t.Error("a map that was drawn was reported below its floor")
		}
	}
}

// TestTheNotesYieldWhereTheWindowCannot is 0.18.0 D-159's last step: where even the
// ceiling cannot hold the floor, the notes collapse to one line naming the
// Status window, before the map is given up; that the Status window carries
// them is TestTheStatusWindowCarriesTheMapsNotes's (0.19.6 D-22).
func TestTheNotesYieldWhereTheWindowCannot(t *testing.T) {
	d := sizedMap(t, 149, 31, 3) // ceiling 25: 2 status, 9 timeline, 3 notes leave 11; one note line leaves 13
	if !d.mapModel.mapFits(d.mapEnv()) {
		t.Fatalf("at 149x31 the notes did not yield: the map is %v", d.mapModel.mapBodySize(d.mapEnv()))
	}
	notes := d.mapModel.noteLines(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv())
	joined := ttytest.StripANSI(strings.Join(notes, "\n"))
	if !strings.Contains(joined, "Status") || strings.Contains(joined, "A note the feed carries") {
		t.Errorf("the notes did not collapse to one line naming Status:\n%s", joined)
	}
}

// TestTheMapFitsInsetToInset is the map's half of
// TestTheMapWindowRunsInsetToInset (0.19.6 D-83): in the window the frame
// gives the Map window, inset to inset, the map is drawn above its floor.
func TestTheMapFitsInsetToInset(t *testing.T) {
	for _, h := range []int{38, 44, 60} {
		if d := sizedMap(t, 200, h, 3); !d.mapModel.mapFits(d.mapEnv()) {
			t.Errorf("at 200x%d the map is under its floor", h)
		}
	}
}
