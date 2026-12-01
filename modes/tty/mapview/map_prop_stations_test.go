package mapview

import (
	"context"
	"fmt"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/propanswers"
	"regexp"
	"strings"
	"testing"
	"time"

	ionomaps "github.com/branden-thompson/go-ionomaps"
)

// TestStationsNextAsksAgainAtOnce is go-ionomaps D-63 (watchpost 0.19.0 D-183):
// NOAA's snapshot said StationsNext is shown at once, said as asking GIRO's
// stations, and the next update is asked straight away, not at the refresh
// tick; any other snapshot waits for the tick.
func TestStationsNextAsksAgainAtOnce(t *testing.T) {
	s := &seam{answer: PropagationResult{Snapshot: ttytest.StationsSnap(0, ionomaps.StationsNext)}}
	d, cmd := keyCmd(t, propDash(t, s, true), "P")
	msgs := propMsgs(cmd)
	if len(msgs) != 1 {
		t.Fatalf("P carried %d results; want one", len(msgs))
	}
	m, next := d.Update(msgs[0])
	d = m
	if words := ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())); !strings.Contains(words, "asking GIRO's stations") {
		t.Errorf("NOAA's snapshot, stations next, says %q", words)
	}
	if again := propMsgs(next); len(again) != 1 || s.count() != 2 {
		t.Fatalf("after StationsNext the update was asked %d times in all, its next result %d; want it asked again at once", s.count(), len(again))
	}
	s.answer = PropagationResult{Snapshot: ttytest.StationsSnap(40, ionomaps.Fresh)}
	m, next = d.Update(propUpdatedMsg{gen: d.mapModel.mapPane.propGen, res: s.answer})
	if propMsgs(next) != nil {
		t.Error("a fresh snapshot asked again at once; it waits for the refresh tick")
	}
	d = m
	words := ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv()))
	if !strings.Contains(words, "40 stations, oldest 11:55 UTC") {
		t.Errorf("a snapshot fed by 40 stations says %q", words)
	}
}

// TestTheStationsAreCreditedWhenTheyFedIt is 0.19.0 FR-4.1 (D-168): GIRO's badge is
// lit for a snapshot its stations fed, and absent from the words when none
// did; with none, the words say the background alone.
func TestTheStationsAreCreditedWhenTheyFedIt(t *testing.T) {
	d := propDash(t, &seam{}, true)
	snap := ttytest.StationsSnap(12, ionomaps.Fresh)
	d.mapModel.mapPane.propSnap = &snap
	if got := strings.Join(d.mapModel.propBadges(false), " "); !strings.Contains(got, "GIRO") {
		t.Errorf("12 stations fed the snapshot and the badges are %q", got)
	}
	none := ttytest.StationsSnap(0, ionomaps.Fresh)
	d.mapModel.mapPane.propSnap = &none
	if got := strings.Join(d.mapModel.propBadges(false), " "); strings.Contains(got, "GIRO") {
		t.Errorf("no stations fed the snapshot and the badges are %q", got)
	}
	if w := snapshotWords(none, 0); !strings.Contains(w, "no station readings this hour: the background alone") {
		t.Errorf("a snapshot no station fed says %q", w)
	}
}

// TestEverySnapshotsStateIsSaid is 0.19.0 FR-5.2 and the BUILD red team's L-F5,
// L-F6: a snapshot the stations' burst left paused,
// one an update left unfinished, NOAA's files not read, and no stations by
// the listener's choice (D-214) are each said - never read as a fresh field.
// 0.19.0 D-239: no word says more than happened - a GloTEC outage with no grid
// held is said with the climatology as its source, never "the last held",
// and nothing fetched from NOAA is never "NOAA not reached" when NOAA
// answered.
func TestEverySnapshotsStateIsSaid(t *testing.T) {
	paused, unfinished := ttytest.StationsSnap(3, ionomaps.GIROPaused), ttytest.StationsSnap(0, ionomaps.Unfinished)
	unread, chosen := ttytest.StationsSnap(0, ionomaps.Partial), ttytest.StationsSnap(0, ionomaps.Fresh)
	unread.Inputs.Unread = []string{"GloTEC", "D-RAP"}
	unread.Background.FoF2 = ionomaps.Climatology
	offline := ttytest.StationsSnap(0, ionomaps.Offline)
	chosen.Inputs.NoStations = true
	for _, c := range []struct {
		s           ionomaps.Snapshot
		want, never string
	}{
		{paused, "GIRO paused after a refusal", "NOAA not reached"},
		{unfinished, "the update stopped before every file came", "NOAA not reached"},
		{unread, "NOAA's GloTEC, D-RAP not read this update · no station readings this hour", "the last held"},
		{unread, "foF2 from the climatology: no GloTEC grid", "the last held"},
		{offline, "nothing came back from NOAA: built from what is held", "NOAA not reached"},
		{chosen, "no stations by choice: the background alone", "not read"},
	} {
		w := snapshotWords(c.s, 0)
		if !strings.Contains(w, c.want) || strings.Contains(w, c.never) {
			t.Errorf("%v: %q does not say %q, or says %q", c.s.Reason, w, c.want, c.never)
		}
	}
}

// TestADisturbedBandIsDrawnAndNamed is R-2.5 (watchpost 0.19.0 D-73): a band under
// D-RAP's 1 dB frequency has its own glyph in the chart, the legend names
// it, and the row's words keep its upper limit and add D-RAP's.
func TestADisturbedBandIsDrawnAndNamed(t *testing.T) {
	d := pressMap(t, chartDash(t), "B")
	c := &d.mapModel.mapPane.propChart
	bands := append([]ionomaps.BandStatus(nil), c.local.Bands...)
	bands[0] = ionomaps.BandStatus{Band: bands[0].Band, Status: ionomaps.Disturbed, Limit: ionomaps.LimitDRAP, LimitMHz: 2.5}
	c.local.Bands = bands
	text := ttytest.StripANSI(strings.Join(d.mapModel.propChartLines(d.opts(), d.mapEnv()), "\n"))
	var local string
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, "Local, ~") && local == "" { // the row, not the typical day's heading
			local = l
		}
	}
	if !strings.Contains(local, string(propDisturbedGlyph)) || !strings.Contains(local, "D-RAP 2.5 · best ~") || !strings.Contains(local, "foF2 6.0 · ") {
		t.Errorf("the local row, 160 m disturbed, reads %q", local)
	}
	if !strings.Contains(text, string(propDisturbedGlyph)+" disturbed (D-RAP)") {
		t.Errorf("the legend does not name the disturbed glyph:\n%s", text)
	}
	if w := propanswers.LimitWords(bands[:1], " MHz"); w != "D-RAP 2.5 MHz" {
		t.Errorf("a row whose only band is disturbed says %q", w)
	}
}

// TestAnUnscoredNearestStationIsSaid is 0.19.0 D-181 (go-ionomaps R-2.11): the
// chart names the rows whose nearest station is unscored, to verify on air;
// the centre's answer says its nearest station's distance, or that none fed
// it.
func TestAnUnscoredNearestStationIsSaid(t *testing.T) {
	d := pressMap(t, chartDash(t), "B")
	c := &d.mapModel.mapPane.propChart
	unscoredRow := regexp.MustCompile(`(?m)^[ ▸] \? `) // 0.19.0 D-198: an unscored nearest station is the row's ? shade
	if text := ttytest.StripANSI(strings.Join(d.mapModel.propChartLines(d.opts(), d.mapEnv()), "\n")); unscoredRow.MatchString(text) {
		t.Errorf("no answer's station is unscored, yet a row says so:\n%s", text)
	}
	c.targets[2].Nearest = ionomaps.Nearest{Km: 300, Unscored: true, Known: true}
	text := ttytest.StripANSI(strings.Join(d.mapModel.propChartLines(d.opts(), d.mapEnv()), "\n"))
	if !regexp.MustCompile(`(?m)^  \? `+regexp.QuoteMeta(propanswers.Continents[2].Name)).MatchString(text) || !strings.Contains(text, "? unscored") {
		t.Errorf("%s's nearest station is unscored and its row's shade, or the legend, does not say so:\n%s", propanswers.Continents[2].Name, text)
	}
	if w := d.mapModel.propNearestWords(ionomaps.Nearest{}, d.mapEnv()); w != "No station fed this answer" {
		t.Errorf("no station: %q", w)
	}
	if w := d.mapModel.propNearestWords(ionomaps.Nearest{Km: 300, Unscored: true, Known: true}, d.mapEnv()); !strings.HasPrefix(w, "Nearest station ") || !strings.HasSuffix(w, ", unscored: verify on air") {
		t.Errorf("an unscored station 300 km away: %q", w)
	}
	box := workCentre(t, stationDash(t))
	if lines := ttytest.StripANSI(strings.Join(box.mapModel.propCentreBox(box.mapEnv()), "\n")); !strings.Contains(lines, "No station fed this answer") {
		t.Errorf("the centre box, no station fed, does not say so:\n%s", lines)
	}
}

// TestADeadlineIsSaidInWords is 0.19.0 FR-5.2: an update that ran out of time is
// said as NOAA not answering in time, with the key that asks again, never as
// the context's own error text.
func TestADeadlineIsSaidInWords(t *testing.T) {
	d := propDash(t, &seam{}, true)
	d.mapModel.mapPane.propSnap, d.mapModel.mapPane.propErr = nil, fmt.Errorf("ionomaps: no field; update again: %w", context.DeadlineExceeded)
	if w := d.mapModel.propStatusWords(d.mapEnv()); !strings.Contains(w, "NOAA did not answer in time") || strings.Contains(w, "deadline") {
		t.Errorf("an update out of time is said %q", w)
	}
}

// TestThinOrStaleStationsAreSaid is 0.19.0 D-316 and D-319: when fewer than half
// the stations holding a reading gave one in the last 3 hours, or the
// newest is older than that, the status says first that the map is a best
// approximation, to be relied on warily, as kc2g's banner does; with enough
// recent readings, none held, or no stations by choice, it says nothing of
// it; one station is said as one.
func TestThinOrStaleStationsAreSaid(t *testing.T) {
	snap := ttytest.PropSnapAt(drawnAt, 18)
	snap.Inputs.StationsHeld, snap.Inputs.StationsRecent, snap.Inputs.NewestReading = 40, 40, drawnAt.Add(-5*time.Minute)
	if w := snapshotWords(snap, 0); strings.Contains(w, "BEST APPROXIMATION") {
		t.Errorf("every station recent: %q; want no notice", w)
	}
	snap.Inputs.StationsRecent = 15
	if w := snapshotWords(snap, 0); !strings.Contains(w, "BEST APPROXIMATION: 15 of 40 stations reported in the last 3 hours; rely on this map warily") || strings.Index(w, "BEST") > strings.Index(w, "foF2") {
		t.Errorf("15 of 40 recent: %q; want the notice, said first", w)
	}
	snap.Inputs.StationsRecent, snap.Inputs.NewestReading = 40, drawnAt.Add(-4*time.Hour)
	if w := snapshotWords(snap, 0); !strings.Contains(w, "BEST APPROXIMATION: the newest station reading is") {
		t.Errorf("the newest reading 4 hours old: %q; want the notice", w)
	}
	for _, c := range []struct {
		recent int
		age    time.Duration
		said   bool
	}{
		{20, time.Hour, false},                 // exactly half reporting
		{19, time.Hour, true},                  // under half
		{40, 3*time.Hour - time.Minute, false}, // the newest 2 h 59 m old
		{40, 3*time.Hour + time.Minute, true},  // 3 h 01 m
	} {
		snap.Inputs.StationsRecent, snap.Inputs.NewestReading = c.recent, drawnAt.Add(-c.age)
		if w := snapshotWords(snap, 0); strings.Contains(w, "BEST APPROXIMATION") != c.said {
			t.Errorf("%d of 40 recent, the newest %v old: %q; want the notice %v", c.recent, c.age, w, c.said)
		}
	}
	for name, in := range map[string]ionomaps.Inputs{"none held": {}, "no stations by choice": {NoStations: true, StationsHeld: 40}} {
		snap.Inputs = in
		if w := snapshotWords(snap, 0); strings.Contains(w, "BEST APPROXIMATION") {
			t.Errorf("%s: %q; want no notice", name, w)
		}
	}
	snap.Inputs = ionomaps.Inputs{Stations: 1, OldestReading: drawnAt.Add(-10 * time.Minute)}
	if w := snapshotWords(snap, 0); !strings.Contains(w, "1 station, at") || strings.Contains(w, "1 stations") {
		t.Errorf("one station: %q; want it said as one", w)
	}
}
