package tty

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

func TestEnterOpensFloatingForecastDetails(t *testing.T) {
	// UAT 10.6: enter floats the forecast window for the focused location.
	m := dash(t)
	m2, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	v := m2.View().Content
	// location-detail-mock.txt anatomy (UAT 27).
	for _, want := range []string{
		"Oceanside, CA 92057", "Updated:",
		"CURRENTLY │", "TODAY │", "FORECAST │",
		"HIGH", "LOW", "Scroll", "+ Watchlist", "− Watchlist",
	} {
		if !strings.Contains(v, want) {
			t.Fatalf("details modal missing %q:\n%s", want, v)
		}
	}
	if !strings.Contains(v, "WATCHPOST Observer") {
		t.Fatal("dashboard must stay visible beneath the details window")
	}
	m3, _ := m2.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if v := m3.View().Content; strings.Contains(v, "CURRENTLY │") {
		t.Fatal("esc must close the details window")
	}
}

func TestDetailCtrlAAddsViewedLocation(t *testing.T) {
	// UAT 27: ctrl+a inside the detail view adds the viewed location to the
	// watchlist (inert when already watched).
	h := &fakeHooks{resolved: snapshot.LocationRef{Label: "Boise, ID", Zip: "83702"}}
	m := dashWithHooks(t, h)
	rs := &snapshot.Snapshot{SchemaVersion: snapshot.SchemaVersion,
		Locations: []snapshot.Location{{Label: "Boise, ID", Zip: "83702", TZ: "America/Boise"}, {Label: "Portland, ME", Zip: "04101"}}}
	m, _ = m.Update(RecentSnapshotMsg{Snap: rs})
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown}) // focus the recent row
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m2, cmd := m.Update(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	_ = drain(t, m2, cmd)
	if len(h.committed) != 1 {
		t.Fatalf("ctrl+a in details must commit once, got %d", len(h.committed))
	}
	watch, recent := h.committed[0][0], h.committed[0][1]
	if len(watch) != 2 || watch[1].Zip != "83702" {
		t.Fatalf("viewed location must append to the watchlist: %+v", watch)
	}
	// UAT 106: promoted, not copied — it leaves RECENT, the rest move up.
	if len(recent) != 1 || recent[0].Zip != "04101" {
		t.Fatalf("promoted location must leave the recent list: %+v", recent)
	}
	// The add modal's resolve path promotes the same way.
	h.committed = nil
	m5, cmd := m.Update(resolvedMsg{mode: "add", ref: snapshot.LocationRef{Label: "Boise, ID", Zip: "83702"}})
	_ = drain(t, m5, cmd)
	if len(h.committed) != 1 || len(h.committed[0][1]) != 1 || h.committed[0][1][0].Zip != "04101" {
		t.Fatalf("add via search must also drop the location from RECENT: %+v", h.committed)
	}
	// Already-watched: inert. Close the details modal first (Up scrolls a
	// modal, not the list), navigate to Oceanside (watched), open details.
	m3, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m3, _ = m3.Update(tea.KeyPressMsg{Code: tea.KeyUp}) // focus Oceanside (watched)
	m3, _ = m3.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m4, cmd := m3.Update(tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	_ = drain(t, m4, cmd)
	if len(h.committed) != 1 {
		t.Fatalf("ctrl+a must be inert for an already-watched location, committed=%d", len(h.committed))
	}
}

func TestDetailHiLoColumnAlignsAndPads(t *testing.T) {
	// UAT 28.1/28.2: TODAY's HIGH/LOW lands on the forecast rows' column;
	// temps occupy fixed 5-cell slots so 2- and 3-digit values align.
	m := dash(t)
	s2 := ttytest.Snap()
	s2.Locations[0].Daily = []snapshot.Daily{
		{Date: "2026-08-24", TempMax: new(36.7), TempMin: new(36.7), Condition: "clear"}, // 98°F / 98°F
		{Date: "2026-08-25", TempMax: new(42.2), TempMin: new(37.8), Condition: "rain"},  // 108°F / 100°F
	}
	m2, _ := m.Update(SnapshotMsg{Snap: s2})
	d := m2.(Dashboard)
	d.modal = modalDetails
	var today, fc string
	for _, l := range d.detailLines() {
		if strings.Contains(l, "TODAY │") {
			today = l
		}
		if strings.Contains(l, "FORECAST │") {
			fc = l
		}
	}
	if !strings.Contains(today, "HIGH  98°F /  98°F LOW") || !strings.Contains(fc, "HIGH 108°F / 100°F LOW") {
		t.Fatalf("fixed 5-cell temp slots:\n%q\n%q", today, fc)
	}
	if strings.Index(today, "HIGH") != strings.Index(fc, "HIGH") {
		t.Fatalf("HIGH/LOW must share one column:\n%q\n%q", today, fc)
	}
}

func TestDetailGridAlignsCurrentlyWithForecast(t *testing.T) {
	// UAT 32.1/32.5: CURRENTLY temps sit on the FORECAST condition column;
	// humidity sits on the HIGH/LOW column.
	m := dash(t)
	s2 := ttytest.Snap()
	s2.Locations[0].Harmonized.Feels = new(24.4)
	s2.Locations[0].Harmonized.HumidityPct = new(float64(65))
	m2, _ := m.Update(SnapshotMsg{Snap: s2})
	d := m2.(Dashboard)
	d.modal = modalDetails
	var cur, feels, fc string
	for _, l := range d.detailLines() {
		p := ttytest.StripANSI(l)
		switch {
		case strings.Contains(p, "CURRENTLY │"):
			cur = p
		case strings.Contains(p, "Feels Like"):
			feels = p
		case strings.Contains(p, "FORECAST │"):
			fc = p
		}
	}
	content := func(l string) string { return strings.SplitN(l, "│ ", 2)[1] }
	col := func(l, tok string) int { // display column, not byte offset (° is 2 bytes)
		b := strings.Index(l, tok)
		if b < 0 {
			return -1
		}
		return len([]rune(l[:b]))
	}
	if col(content(cur), "73°F") != colVal || col(content(fc), "RAIN") != colVal {
		t.Fatalf("temps must share the FORECAST condition column:\n%q\n%q", cur, fc)
	}
	if col(content(feels), "Humidity") != forecastHiLoCol || col(content(fc), "HIGH") != forecastHiLoCol {
		t.Fatalf("humidity must share the HIGH/LOW column:\n%q\n%q", feels, fc)
	} // FEELS LIKE SAYS HOW FAR FROM THE AIR, AS A DIFFERENCE (W14 S-6): 24.4 °C
	// against 22.8 is 1.6 °C, scaled to +3 °F - never offset by 32.
	if !strings.Contains(feels, "(+3°F)") {
		t.Errorf("the feels-like row does not say +3°F from the air: %q", feels)
	}
}

func TestDetailDividerEndsBeforeRail(t *testing.T) {
	// UAT 66 (supersedes 33.1): the divider runs to 3 cells before the
	// vertical scroll rail; alert text wraps to that same right edge.
	m := dash(t)
	s2 := ttytest.Snap()
	s2.Locations[0].Alerts = []snapshot.Alert{{Event: "Heat Advisory", Severity: "minor",
		Description: strings.Repeat("Dangerous heat across the valleys and foothills. ", 6) + "\n\n* " + strings.Repeat("BULLET TEXT THAT WRAPS ", 6)}}
	m2, _ := m.Update(SnapshotMsg{Snap: s2})
	d := m2.(Dashboard)
	d.modal = modalDetails
	inner := min(d.opts().Width, d.modalWidth()) - 7 // ScrollPanel content width; the rail sits at inner+1
	var div string
	longest := 0
	for _, l := range d.detailLines() {
		p := ttytest.StripANSI(l)
		if strings.HasPrefix(p, "───") {
			div = p
		}
		if strings.Contains(p, "Dangerous heat") || strings.Contains(p, "BULLET TEXT") {
			longest = max(longest, len([]rune(p)))
		}
	}
	if got := len([]rune(div)); got != inner-2 {
		t.Fatalf("divider must end 3 cells before the rail: %d cols, want %d", got, inner-2)
	}
	if longest > inner-2 || longest < inner-2-24 {
		t.Fatalf("alert text must use the width up to the divider's edge: longest %d, edge %d", longest, inner-2)
	}
}

func TestDetailShowsStationAndDistance(t *testing.T) {
	// UAT 60.2: the observing station and its distance are always one
	// drill-in away, on the CURRENTLY grid (label / col 14 / col 37).
	m := dash(t)
	s2 := ttytest.Snap()
	s2.Locations[0].Harmonized.Source = snapshot.SourceInfo{Provider: "nws", ModelOrStation: "KCRQ", DistanceKm: new(5.7)}
	m2, _ := m.Update(SnapshotMsg{Snap: s2})
	d := m2.(Dashboard)
	d.modal = modalDetails
	joined := strings.Join(d.detailLines(), "\n")
	want := "Station   :   KCRQ" + strings.Repeat(" ", 19) + "Distance  :  4 mi"
	if !strings.Contains(joined, want) {
		t.Fatalf("CURRENTLY must carry %q:\n%s", want, joined)
	}
	loading := dash(t).(Dashboard)
	loading.modal = modalDetails
	if strings.Contains(strings.Join(loading.detailLines(), "\n"), "Station") {
		t.Fatal("no station row before an observation lands")
	}
}

func TestDetailsOnRecentRowHydratesHourly(t *testing.T) {
	// UAT 72: the RECENT list skips the hourly forecast on its cadence;
	// opening Details on a recent row without one asks the app for it, once
	// per open; priority rows (which have their own hourly tier) never do.
	var got []string
	m, err := NewDashboard(Config{Version: "t", Hydrate: func(ref snapshot.LocationRef) { got = append(got, ref.Label) }})
	if err != nil {
		t.Fatal(err)
	}
	var model tea.Model = m
	model, _ = model.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	model, _ = model.Update(SnapshotMsg{Snap: ttytest.Snap()})
	rs := ttytest.Snap()
	rs.Locations[0].Label, rs.Locations[0].Lat = "Recent Town", 35.0
	rs.Locations[0].Hourly = nil
	model, _ = model.Update(RecentSnapshotMsg{Snap: rs})
	d := model.(Dashboard)
	d.selected = d.numPriority() // first recent row
	m2, cmd := d.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m2.(Dashboard).modal != modalDetails || cmd == nil {
		t.Fatal("details on a recent row without hourly must return the hydrate cmd")
	}
	runCmd(cmd)
	if len(got) != 1 || got[0] != "Recent Town" {
		t.Fatalf("hydrate hook must be called for the recent row, got %v", got)
	}
	// A priority row never hydrates through the hook (the command that
	// comes back is the Details tick — Q3 — not a hydrate).
	d.selected = 0
	_, cmd = d.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	runCmd(cmd)
	if len(got) != 1 {
		t.Fatalf("priority rows have their own hourly tier, got %v", got)
	}
}

// THE CARD SAYS WHEN THE STATION IS NOT YOURS.
//
// UAT 2026-09-05: a station far enough away reads another place's weather — Lone
// Pine, observed from Death Valley. Beyond twenty miles the provider refuses the
// observation outright;
// between ten and twenty it is used and the listener is told, because a reading
// from the far side of a ridge is a different microclimate.
//
// The three cases are the rule: local says nothing, far-but-usable warns,
// unknown says nothing — an absent distance is not evidence of distance.
func TestTheCardWarnsWhenTheStationIsNotLocal(t *testing.T) {
	const note = "not your local station"
	near, far, edge := 2.0, render.StationFarKM+1, render.StationFarKM
	for _, tc := range []struct {
		name string
		km   *float64
		want bool
	}{
		{"a local station", &near, false},
		{"exactly at the line", &edge, false}, // exceeded, not reached
		{"past the line", &far, true},
		{"no distance known", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := dash(t).(Dashboard)
			d.width, d.height = 133, 44
			loc := &snapshot.Location{Label: "Lone Pine, CA"}
			loc.Harmonized.Source = snapshot.SourceInfo{Provider: "nws", ModelOrStation: "KO26", DistanceKm: tc.km}
			got := ttytest.StripANSI(strings.Join(d.currentlyRows(d.opts(), loc, 65), "\n"))
			if has := strings.Contains(got, note); has != tc.want {
				t.Errorf("note present=%v, want %v:\n%s", has, tc.want, got)
			}
			// The station itself is always named: provenance is not the warning.
			if !strings.Contains(got, "KO26") {
				t.Errorf("the station is always named:\n%s", got)
			}
		})
	}
}

// THE CARD SAYS WHEN THE NUMBER IS MODELLED RATHER THAN MEASURED.
//
// A location with no observing station within twenty miles is filled from the
// NWS hourly grid for its own point (UAT 2026-09-05). The note does two jobs:
// it sets the expectation that this is modelled, and it explains why feels-like,
// station and distance are absent rather than broken.
//
// The two notes are MUTUALLY EXCLUSIVE and that is the rule: a card either has
// a station (and may doubt its distance) or has none (and says where the number
// came from). Both at once would be contradictory — "not your local station"
// about a station that does not exist.
func TestTheCardSaysWhenTheNumberIsFromTheGridForecast(t *testing.T) {
	const gridNote, farNote = "NWS hourly grid forecast", "not your local station"
	near, far := 2.0, render.StationFarKM+1
	for _, tc := range []struct {
		name              string
		station           string
		km                *float64
		wantGrid, wantFar bool
	}{
		{"no station at all", "", nil, true, false},
		{"a local station", "KO26", &near, false, false},
		{"a far station", "DEVC1", &far, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := dash(t).(Dashboard)
			d.width, d.height = 133, 44
			loc := &snapshot.Location{Label: "Lone Pine, CA"}
			loc.Harmonized.Temp = new(float64(15))
			loc.Harmonized.Source = snapshot.SourceInfo{Provider: "nws", ModelOrStation: tc.station, DistanceKm: tc.km}
			got := ttytest.StripANSI(strings.Join(d.currentlyRows(d.opts(), loc, 65), "\n"))
			if has := strings.Contains(got, gridNote); has != tc.wantGrid {
				t.Errorf("grid note present=%v, want %v:\n%s", has, tc.wantGrid, got)
			}
			if has := strings.Contains(got, farNote); has != tc.wantFar {
				t.Errorf("far note present=%v, want %v:\n%s", has, tc.wantFar, got)
			}
		})
	}
}

// THE HOURLY WINDOW IS A ROLLING TWELVE (HUM LEAD, 2026-09-07).
//
// A WINDOW, NOT "THE REST OF TODAY": the rest of today is 23 rows at one in the
// morning and one row at eleven at night, so the section — and every section
// under it — walks down the report as the day goes on. A fixed window is the
// same height whenever it is read.
//
// NOT THE WHOLE FEED EITHER: NWS /forecast/hourly returns about 156 periods and
// nothing caps them on the way in, so "every hour available" is a 156-row table
// inside a section headed TODAY.
func TestTheHourlyWindowRollsTwelveHoursFromNow(t *testing.T) {
	tz := time.Local
	now := time.Date(2026, 9, 7, 20, 40, 0, 0, tz) // late enough that the window crosses midnight
	f := func(v float64) *float64 { return &v }
	var hrs []snapshot.Hourly
	for i := range 40 { // a feed with far more than a day in it
		at := time.Date(2026, 9, 7, 0, 0, 0, 0, tz).Add(time.Duration(i) * time.Hour)
		hrs = append(hrs, snapshot.Hourly{Time: at, Condition: "clear", PrecipProb: f(0), Temp: f(20)})
	}
	loc := &snapshot.Location{Label: "Oceanside, CA", Hourly: hrs,
		Daily: []snapshot.Daily{{Date: "2026-09-07", Condition: "clear", TempMax: f(30), TempMin: f(20)}}}

	got := nextHours(loc.Hourly, now, tz, hourlyWindow)
	if len(got) != hourlyWindow {
		t.Fatalf("the window is %d hours, want %d", len(got), hourlyWindow)
	}
	// FROM THE HOUR SOMEONE IS STANDING IN: 20:40 asks about 20:00, whose
	// period is the forecast for the rest of it.
	if h := got[0].Time.In(tz).Hour(); h != 20 {
		t.Errorf("the window starts at %02d:00, and the listener is in 20:00", h)
	}
	if !got[len(got)-1].Time.After(now) {
		t.Error("the window ends before it starts")
	}

	d := dash(t).(Dashboard)
	d.now = func() time.Time { return now }
	body := ttytest.StripANSI(strings.Join(d.todayRows(render.Opts{Width: 85, Clock: render.Clock24}, loc, 65), "\n"))
	if !strings.Contains(body, "Next 12 Hours:") {
		t.Errorf("the heading carries the count:\n%s", body)
	}
	// AND THE DAY IS NAMED WHEN IT TURNS OVER. Without it the column reads
	// 22:00, 23:00, 00:00, 01:00 and the times look like they run backwards.
	// The day is its own column, so it sits two cells from the hour — the
	// gap the mock draws, and the reason the hour does not move on that row.
	if !strings.Contains(body, "Tue  00:00") {
		t.Errorf("the window crosses midnight and does not say so:\n%s", body)
	}
}

// The hours line up with the days below them. Both are drawn from one column
// spec (whenTail), so this holds by construction rather than by two
// functions agreeing about a number.
func TestTheHourlyRowsShareTheForecastColumns(t *testing.T) {
	tz := time.Local
	now := time.Date(2026, 9, 7, 8, 0, 0, 0, tz)
	f := func(v float64) *float64 { return &v }
	loc := &snapshot.Location{Label: "Oceanside, CA",
		Hourly: []snapshot.Hourly{{Time: now, Condition: "rain", PrecipProb: f(90), Temp: f(20)}},
		Daily: []snapshot.Daily{
			{Date: "2026-09-07", Condition: "clear", TempMax: f(30), TempMin: f(20)},
			{Date: "2026-09-08", Condition: "rain", TempMax: f(25), TempMin: f(18), PrecipProb: f(80)},
		}}
	d := dash(t).(Dashboard)
	d.now = func() time.Time { return now }
	o := render.Opts{Width: 85, Clock: render.Clock24}

	hourly := contentOf(t, d.todayRows(o, loc, 65), "RAIN")
	daily := contentOf(t, d.forecastRows(o, loc, 65), "RAIN")
	if a, b := strings.Index(hourly, "RAIN"), strings.Index(daily, "RAIN"); a != b {
		t.Errorf("the condition column is at %d in the hours and %d in the days:\n%q\n%q", a, b, hourly, daily)
	}
	if a, b := strings.Index(hourly, "( 90%)"), strings.Index(daily, "( 80%)"); a != b {
		t.Errorf("the precip column is at %d in the hours and %d in the days:\n%q\n%q", a, b, hourly, daily)
	}
}

// contentOf is the first line carrying want, past the detail's label gutter.
func contentOf(t *testing.T, lines []string, want string) string {
	t.Helper()
	for _, l := range lines {
		if plain := ttytest.StripANSI(l); strings.Contains(plain, want) {
			return plain[detailPrefixW:]
		}
	}
	t.Fatalf("no line carries %q:\n%s", want, ttytest.StripANSI(strings.Join(lines, "\n")))
	return ""
}
