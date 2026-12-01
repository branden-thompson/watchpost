package mapview

// map_prop_words_test.go — 0.19.0 W6.1: the Propagation mode's words
// without the picture, in D-136's order, written for speech (FR-3.1, FR-3.2,
// FR-3.5 to FR-3.7).

import (
	"context"
	"github.com/branden-thompson/watchpost/platform/propanswers"
	"slices"

	tea "charm.land/bubbletea/v2"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	ionomaps "github.com/branden-thompson/go-ionomaps"
	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/render"
)

// propWordsFrom are the description's lines from the Propagation mode's
// first on: the place's own heading and the map's lines before it aside.
func propWordsFrom(t *testing.T, d host) []string {
	t.Helper()
	all := d.mapModel.describeLinesAll(d.mapEnv())
	for i, l := range all {
		if strings.HasPrefix(l, "The Propagation mode") {
			return all[i:]
		}
	}
	t.Fatalf("the words have no Propagation mode line:\n%s", strings.Join(all, "\n"))
	return nil
}

// lineWith is the index of the first line holding the text, or -1.
func lineWith(lines []string, text string) int {
	for i, l := range lines {
		if strings.Contains(l, text) {
			return i
		}
	}
	return -1
}

// targetLine is the index of the line that says a target, its name among
// the names that begin it (0.19.0 D-210: targets with the same answer share a
// line), or -1.
func targetLine(lines []string, name string) int {
	name = spoken(name)
	for i, l := range lines {
		names, _, ok := strings.Cut(l, ": ")
		if !ok {
			continue
		}
		if names == name || strings.HasPrefix(names, name+", ") || strings.HasPrefix(names, name+" and ") || strings.HasSuffix(names, " "+name) || strings.Contains(names, ", "+name+",") || strings.Contains(names, ", "+name+" and") {
			return i
		}
	}
	return -1
}

// heldDash is stationDash with a frequency held and the centre answered.
func heldDash(t *testing.T) host {
	t.Helper()
	d := stationDash(t)
	d.mapModel.mapPane.propFreqMHz, d.mapModel.mapPane.propFreqLabel = 7.2, "7.2 MHz"
	return workCentre(t, d)
}

// TestTheWordsFollowTheRuledOrder is 0.19.0 D-136: the origin and its MUF and
// foF2; day or night there; the status block; the best bands, one line per
// target; the frequency held; the centre.
func TestTheWordsFollowTheRuledOrder(t *testing.T) {
	words := propWordsFrom(t, heldDash(t))
	order := []string{
		"Oceanside, CA (no transmitter set), now: MUF(3000) 18.0 megahertz",
		"It is night at Oceanside, CA (no transmitter set); the sun rises there at ",
		"Status: ",
		"Local, about 400 kilometres",
		"North America: ",
		"Oceania: ",
		"7.2 megahertz held",
		"The map's centre",
	}
	at := -1
	for _, want := range order {
		i := lineWith(words, want)
		if i <= at {
			t.Fatalf("%q is at line %d, not after line %d:\n%s", want, i, at, strings.Join(words, "\n"))
		}
		at = i
	}
}

// TestThePropagationWordsAnswerWithoutThePicture is 0.19.0 FR-3.1 (D-64, D-127,
// D-210): the words say the origin's answer wherever the view is, and each
// target's bands, on a line its name begins - with the other targets that
// have the same answer - the open before the closed.
func TestThePropagationWordsAnswerWithoutThePicture(t *testing.T) {
	d := chartDash(t)
	d.mapModel.mapDesc = mapDescInstead
	words := propWordsFrom(t, d)
	if lineWith(words, ", now: MUF(3000) 18.0 megahertz, foF2 6.0 megahertz.") < 0 {
		t.Errorf("the origin's answer is not said:\n%s", strings.Join(words, "\n"))
	}
	names, _ := d.mapModel.propChartRows()
	for _, n := range names {
		i := targetLine(words, n)
		if i < 0 {
			t.Errorf("no line starts with the target %q:\n%s", n, strings.Join(words, "\n"))
			continue
		}
		line := words[i]
		if open, closed := strings.Index(line, "open on "), strings.Index(line, "above the upper limit"); open >= 0 && closed >= 0 && open > closed {
			t.Errorf("a target's closed bands are said before its open: %q", line)
		}
	}
	if na := lineWith(words, "North America: open on "); na < 0 || !strings.Contains(words[na], "20 metres;") {
		t.Errorf("North America, open on 20 m in the fixture, is not said so:\n%s", strings.Join(words, "\n"))
	}
}

// TestPropagationWordsCarryUnitsForSpeech is 0.19.0 FR-3.2 (D-34, AX-K): no
// "MHz", no "40m", no "~" or "km"; megahertz and metres written out, and
// the layer's full name said once.
func TestPropagationWordsCarryUnitsForSpeech(t *testing.T) {
	words := strings.Join(propWordsFrom(t, heldDash(t)), "\n")
	for _, bad := range []*regexp.Regexp{
		regexp.MustCompile(`MHz`), regexp.MustCompile(`\b\d+m\b`), regexp.MustCompile(`~`),
		regexp.MustCompile(`\bkm\b`), regexp.MustCompile(`%`), regexp.MustCompile(`°`),
		regexp.MustCompile(`\d\.\d(,|\.|;|$| [^dmkp])`), // a figure with no unit after it
	} {
		if m := bad.FindString(words); m != "" {
			t.Errorf("the words carry %q, not written for speech:\n%s", m, words)
		}
	}
	for _, want := range []string{"megahertz", " metres", "kilometres"} {
		if !strings.Contains(words, want) {
			t.Errorf("the words do not say %q:\n%s", want, words)
		}
	}
	if n := strings.Count(words, "the maximum usable frequency over 3,000 kilometres"); n != 1 {
		t.Errorf("the layer's full name is said %d times; once:\n%s", n, words)
	}
}

// TestSpokenWritesTheFiguresOut is 0.19.0 FR-3.2: the windows' short forms, as the
// words say them.
func TestSpokenWritesTheFiguresOut(t *testing.T) {
	for in, want := range map[string]string{
		"usable 160m-60m · foF2 6.0 MHz":      "usable 160 to 60 metres, foF2 6.0 megahertz",
		"best ~5.1 MHz (80m), 85% of the MUF": "best about 5.1 megahertz (80 metres), 85 percent of the MUF",
		"33.0°N 117.5°W; MUF(3000) 18.0":      "33.0 degrees north 117.5 degrees west; MUF(3000) 18.0 megahertz",
		"Local, ~400 km":                      "Local, about 400 kilometres",
		"data 1 min old":                      "data 1 minute old",
		"STALE: data 2 h 5 min old":           "STALE: data 2 hours 5 minutes old",
		"a station 250 mi away":               "a station 250 miles away",
		// AX-2: a figure no frequency's name leads keeps its own unit
		"Found 33.2000, -117.3800: marked":                 "Found 33.2000 degrees north 117.3800 degrees west: marked",
		"Found -33.8700, 151.2100: marked":                 "Found 33.8700 degrees south 151.2100 degrees east: marked",
		"1.5 hours":                                        "1.5 hours",
		"Oceanside, CA - Currently: 73°F, clear":           "Oceanside, CA - Currently: 73 degrees Fahrenheit, clear",
		"MUF 14.2 · LUF 3.1 · D-RAP 5.0":                   "MUF 14.2 megahertz, LUF 3.1 megahertz, D-RAP 5.0 megahertz",
		"above the MUF - come down under 14.2":             "above the MUF - come down under 14.2 megahertz",
		"absorbed - go up to 3.1+":                         "absorbed - go up to 3.1 megahertz or higher",
		"disturbed (D-RAP to 5.0)":                         "disturbed (D-RAP to 5.0 megahertz)",
		"best ~5.1 (80m)":                                  "best about 5.1 megahertz (80 metres)",
		"its typical error at the place is 1.2 MHz in MUF": "its typical error at the place is 1.2 megahertz in MUF",
	} {
		if got := spoken(in); got != want {
			t.Errorf("spoken(%q) = %q; want %q", in, got, want)
		}
	}
}

// TestTheStatusIsSaidWithoutThePicture is 0.19.0 FR-3.5 and FR-5.2: asking, a
// failure with the key that asks again, the age and the fallback are all
// said in the words; a failed refresh is said over the field it kept.
func TestTheStatusIsSaidWithoutThePicture(t *testing.T) {
	d := propDash(t, &seam{}, true)
	d.cfg.ASCII = true
	d = pressMap(t, d, "P")
	d.mapModel.mapPane.propSess.busy, d.mapModel.mapPane.propSnap = true, nil
	if words := strings.Join(propWordsFrom(t, d), "\n"); !strings.Contains(words, "asking NOAA for the newest grid") {
		t.Errorf("asking is not said:\n%s", words)
	}
	d.mapModel.mapPane.propSess.busy, d.mapModel.mapPane.propErr = false, errors.New("ionomaps: NOAA not reached")
	if words := strings.Join(propWordsFrom(t, d), "\n"); !strings.Contains(words, "NOAA not reached") || !strings.Contains(words, "U refreshes now") {
		t.Errorf("a failure is not said with its path:\n%s", words)
	}
	held, _ := drawnDash(t)
	held.mapModel.mapPane.propErr = errors.New("ionomaps: NOAA not reached")
	words := propWordsFrom(t, held)
	status := words[lineWith(words, "Status: ")]
	for _, want := range []string{"data 30 minutes old", "the last update failed: NOAA not reached", "U refreshes now", "foF2 from GloTEC"} {
		if !strings.Contains(status, want) {
			t.Errorf("the status does not say %q: %q", want, status)
		}
	}
	held.mapModel.mapPane.propErr = context.Canceled
	if w := strings.Join(propWordsFrom(t, held), "\n"); strings.Contains(w, "failed") {
		t.Errorf("an update ended by leaving the mode is said as failed:\n%s", w)
	}
	held.mapModel.mapPane.propErr = errors.New("ionomaps: NOAA not reached")
	if !strings.Contains(ttytest.StripANSI(held.mapModel.mapStatusLine(held.mapEnv())), "the last update failed") {
		t.Errorf("a failed refresh over a field kept is not said on the status line: %q", ttytest.StripANSI(held.mapModel.mapStatusLine(held.mapEnv())))
	}
}

// refreshed is drawnDash with a second update applied, five minutes on.
func refreshed(t *testing.T, d host) host {
	t.Helper()
	later := drawnAt.Add(5 * time.Minute)
	d.now = func() time.Time { return later }
	m, _ := d.Update(propUpdatedMsg{gen: d.mapModel.mapPane.propGen, res: PropagationResult{Snapshot: ttytest.PropSnapAt(later, 18)}})
	return m
}

// TestARefreshKeepsTheReadersPlace is 0.19.0 FR-3.6 (D-127) and D-211: a reader
// scrolled to a sentence finds it still at the window's top - or, near the
// words' end, in view with the window scrolled to it - after a refresh,
// which drops the opening's sentences above it and adds "updated at", and
// after an hour step, which adds the hour's; a target being worked out again
// is found again once it is answered; the menu's focus is kept; the reader's
// own scroll moves the place.
func TestARefreshKeepsTheReadersPlace(t *testing.T) {
	d := chartDash(t)
	d.mapModel.mapDesc = mapDescInstead
	d.mapModel.mapPane.menuAt = 2
	m, _ := d.Update(tea.WindowSizeMsg{Width: 100, Height: 20}) // the words longer than the window
	d = m
	rowOf := func(d host, prefix string) int {
		for i, l := range d.modalLines() {
			if strings.HasPrefix(strings.TrimSpace(render.Plain(l)), prefix) {
				return i
			}
		}
		t.Fatalf("no row begins %q:\n%s", prefix, strings.Join(d.modalLines(), "\n"))
		return -1
	}
	kept := func(d host, prefix string) bool {
		at, end := rowOf(d, prefix), max(len(d.modalLines())-d.modalMax(), 0)
		return d.modalScroll == at || (d.modalScroll == end && at > end && at < end+d.modalMax())
	}
	if body, rows := d.mapModel.mapBodyLines(d.mapEnv()), d.modalLines(); len(rows) != len(body) {
		t.Errorf("the window wrapped the words again into %d rows from %d: text that scrolls is wrapped clear of the rail", len(rows), len(body))
	}
	d.modalScroll = rowOf(d, "Status: ")
	before := d.modalScroll
	d = workChart(t, refreshed(t, d))
	if !kept(d, "Status: ") || d.mapModel.mapPane.menuAt != 2 {
		t.Errorf("after a refresh the scroll is %d, the status block at row %d, the menu's focus %d; the block at the top and 2 kept", d.modalScroll, rowOf(d, "Status: "), d.mapModel.mapPane.menuAt)
	}
	d = workChart(t, stepAhead(t, d, "shift+right"))
	if !kept(d, "Status: ") {
		t.Errorf("after an hour step the scroll is %d, the status block at row %d; the block kept at the top", d.modalScroll, rowOf(d, "Status: "))
	}
	if d.modalScroll == before {
		t.Errorf("the fixture moved nothing above the reader: the scroll is %d before and after", before)
	}
	d = workChart(t, stepAhead(t, d, "n")) // back to now: a target, being worked out again after a refresh
	d.modalScroll = rowOf(d, "North America: ")
	d.mapModel.mapPane.wordsAt, _ = d.mapModel.wordsTop(d.mapEnv())
	later := drawnAt.Add(10 * time.Minute)
	d.now = func() time.Time { return later }
	m, _ = d.Update(propUpdatedMsg{gen: d.mapModel.mapPane.propGen, res: PropagationResult{Snapshot: ttytest.PropSnapAt(later, 18)}})
	d = m
	if lineWith(d.modalLines(), "being worked out") < 0 {
		t.Fatal("control: after a refresh the targets are not being worked out again")
	}
	if d = workChart(t, d); !kept(d, "North America: ") {
		t.Errorf("once answered again, North America's sentence is at row %d and the scroll %d; at the top", rowOf(d, "North America: "), d.modalScroll)
	}
	m, _ = d.Update(mapKeyMsg(t, "pgup"))
	if d = m; d.mapModel.mapPane.wordsAt.keys != nil && slices.Contains(d.mapModel.mapPane.wordsAt.keys, "target:North America") && d.modalScroll > 0 {
		t.Errorf("after the reader's own scroll the place kept is still %v", d.mapModel.mapPane.wordsAt.keys)
	}
}

// TestARefreshIsSaidOnce is 0.19.0 FR-3.6 (D-127): the words say once that they
// were updated, and when - not on the first answer, and in one line after a
// refresh; GIRO's stations following NOAA's field at once are no refresh.
func TestARefreshIsSaidOnce(t *testing.T) {
	d, _ := drawnDash(t)
	if w := strings.Join(propWordsFrom(t, d), "\n"); strings.Contains(w, "updated at") {
		t.Errorf("the first answer says it was updated:\n%s", w)
	}
	d = refreshed(t, d)
	w := strings.Join(propWordsFrom(t, d), "\n")
	if n := strings.Count(w, "updated at "+d.clockFmt.Time(drawnAt.Add(5*time.Minute))); n != 1 {
		t.Errorf("after a refresh \"updated at\" is said %d times; once:\n%s", n, w)
	}
	first := propDash(t, &seam{}, true)
	first.now = func() time.Time { return drawnAt }
	first = pressMap(t, first, "P")
	for _, snap := range []ionomaps.Snapshot{ttytest.StationsSnap(0, ionomaps.StationsNext), ttytest.StationsSnap(12, ionomaps.Fresh)} {
		m, _ := first.Update(propUpdatedMsg{gen: first.mapModel.mapPane.propGen, res: PropagationResult{Snapshot: snap}})
		first = m
	}
	if w := strings.Join(propWordsFrom(t, first), "\n"); strings.Contains(w, "updated at") {
		t.Errorf("GIRO's stations following NOAA's field at once are said as a refresh:\n%s", w)
	}
}

// TestCaveatsAreSaidOncePerOpen is 0.19.0 D-136: the status block's caveats - the
// offset, a disagreement with the typical day, the origin's station - are
// said once, in it; a target's line carries only its own "about typical",
// and none at all when every row's station reads the same (D-210).
func TestCaveatsAreSaidOncePerOpen(t *testing.T) {
	d := chartDash(t)
	words := propWordsFrom(t, d)
	status := lineWith(words, "Status: ")
	if status < 0 {
		t.Fatalf("no status block:\n%s", strings.Join(words, "\n"))
	}
	for i, l := range words {
		if i == status {
			continue
		}
		for _, caveat := range []string{" old", "typical offset", "differs from a typical day", "computed at"} {
			if strings.Contains(l, caveat) {
				t.Errorf("line %d says the status block's %q again: %q", i, caveat, l)
			}
		}
	}
	if _, once := d.mapModel.propStationOnce(d.mapEnv()); !once || !strings.Contains(words[status], "for the origin and every target, no reporting station") {
		t.Fatalf("every row's station reads the same, and the status block does not say it once: %q", words[status])
	}
	d.mapModel.mapPane.propChart.targets[1].Nearest = ionomaps.Nearest{Known: true, Km: 300} // one row's station near: each row says its own
	words = propWordsFrom(t, d)
	names, rows := d.mapModel.propChartRows()
	for i, n := range names {
		line := words[targetLine(words, n)]
		far := !rows[i].Nearest.Known || rows[i].Nearest.Km >= propFarKm
		if says := strings.Contains(line, "about as good as typical"); says != far {
			t.Errorf("%s's line says about typical %v; its station is far %v: %q", n, says, far, line)
		}
	}
}

// TestIdenticalTargetsShareALine is 0.19.0 D-210: targets with the same answer are
// said once, on one line their names begin; the local area keeps its own
// line; when every row's station reads the same it is on no row.
func TestIdenticalTargetsShareALine(t *testing.T) {
	d := chartDash(t)
	words := propWordsFrom(t, d)
	names, rows := d.mapModel.propChartRows()
	lines := map[int]bool{}
	for _, n := range names {
		lines[targetLine(words, n)] = true
	}
	distinct := map[string]bool{}
	for _, a := range rows[1:] {
		distinct[propanswers.BandsSaid(a.Bands)+propanswers.RowWords(a.Bands)] = true
	}
	if len(lines) != 1+len(distinct) {
		t.Errorf("%d targets with %d distinct rows are said on %d lines; %d:\n%s", len(names)-1, len(distinct), len(lines), 1+len(distinct), strings.Join(words, "\n"))
	}
	said := map[string]bool{}
	for _, l := range words {
		if said[l] {
			t.Errorf("a line is said twice: %q", l)
		}
		said[l] = true
	}
	if !strings.HasPrefix(words[targetLine(words, names[0])], spoken(names[0])+": ") {
		t.Errorf("the local area does not keep its own line:\n%s", strings.Join(words, "\n"))
	}
	if n := strings.Count(strings.Join(words, "\n"), "no reporting station"); n != 1 {
		t.Errorf("the station every row shares is said %d times; once:\n%s", n, strings.Join(words, "\n"))
	}
}

// TestTheDayAndItsTurnAreSaid is 0.19.0 FR-3.1 (AX-E): whether it is day or night
// at the origin and when the sun next rises or sets there; where it does
// neither, that is said.
func TestTheDayAndItsTurnAreSaid(t *testing.T) {
	d := chartDash(t)
	place := propPlace{at: ionomaps.LatLon{Lat: 33.2, Lon: -117.38}, name: "Oceanside", ok: true}
	if w := d.mapModel.propDayWords(place, time.Date(2026, 10, 11, 20, 0, 0, 0, time.UTC), d.mapEnv()); !strings.HasPrefix(w, "It is day at Oceanside; the sun sets there at ") {
		t.Errorf("Oceanside at its noon: %q", w)
	}
	pole := propPlace{at: ionomaps.LatLon{Lat: 89}, name: "the pole", ok: true}
	if w := d.mapModel.propDayWords(pole, time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC), d.mapEnv()); w != "It is night at the pole, and the sun neither rises nor sets there today." {
		t.Errorf("the pole at the solstice: %q", w)
	}
}

// TestTheBandsAreSaidOpenFirst is 0.19.0 D-127: a target's bands by state, the
// open first, then each closed state; with none open, that is said first.
func TestTheBandsAreSaidOpenFirst(t *testing.T) {
	bands := make([]ionomaps.BandStatus, len(hfBands))
	for i := range bands {
		bands[i].Status, bands[i].Band = ionomaps.AboveUpper, ionomaps.Band(i+1)
	}
	if got := propanswers.BandsSaid(bands); got != "nothing open; above the upper limit on 160, 80, 60, 40, 30, 20, 17, 15, 12 and 10m" {
		t.Errorf("every band above the upper limit: %q", got)
	}
	bands[0].Status, bands[2].Status, bands[5].Status = ionomaps.Absorbed, ionomaps.Disturbed, ionomaps.Open
	if got := propanswers.BandsSaid(bands); !strings.HasPrefix(got, "open on 20m; disturbed on 60m; absorbed on 160m; above the upper limit on 80, 40, 30") {
		t.Errorf("open, disturbed and closed bands: %q", got)
	}
	if got := propanswers.List([]string{"a"}); got != "a" {
		t.Errorf("one item listed: %q", got)
	}
}

// TestEachTargetSaysItsStation is 0.19.0 D-116, D-129 and D-198: each target's line
// says its nearest station's distance; with none, or beyond the far
// distance, that the answer is about as good as typical here, or worse; an
// unscored one, to verify on air.
func TestEachTargetSaysItsStation(t *testing.T) {
	d := chartDash(t)
	for _, c := range []struct {
		n    ionomaps.Nearest
		want string
	}{
		{ionomaps.Nearest{}, "no reporting station, about as good as typical here, or worse"},
		{ionomaps.Nearest{Known: true, Km: 300}, "nearest station " + d.mapModel.roundDistance(300, d.mapEnv()) + " away"},
		{ionomaps.Nearest{Known: true, Km: propFarKm}, "nearest station " + d.mapModel.roundDistance(propFarKm, d.mapEnv()) + " away, about as good as typical here, or worse"},
		{ionomaps.Nearest{Known: true, Km: 300, Unscored: true}, "nearest station " + d.mapModel.roundDistance(300, d.mapEnv()) + " away, unscored: verify on air"},
	} {
		if got := d.mapModel.propStationWords(c.n, d.mapEnv()); got != c.want {
			t.Errorf("%+v: %q; want %q", c.n, got, c.want)
		}
	}
}

// TestTheNightIsSaidAsItIsDrawn is BUILD red team AX-13 and AX-8: in the
// Propagation mode the night's shade does not darken the field, so the words
// say its dotted edge alone; its moment is said by the window's clock, as
// the sun's turn is.
func TestTheNightIsSaidAsItIsDrawn(t *testing.T) {
	d := chartDash(t)
	words := d.mapModel.describeLinesAll(d.mapEnv())
	i := lineWith(words, "The night side")
	if i < 0 {
		t.Fatalf("the fixture's night is not said:\n%s", strings.Join(words, "\n"))
	}
	at := d.mapModel.mapPane.nightAt.In(d.now().Location())
	if want := "The night side's edge is dotted, as at " + d.clockFmt.Time(at) + " " + at.Format("MST") + "."; words[i] != want {
		t.Errorf("the night is said %q; %q", words[i], want)
	}
}

// TestTheShortNamesAreSaidInFull is BUILD red team AX-8: the short names the
// words use are said in full on opening the mode, not again after a refresh,
// and in full again when the mode is left and opened again (0.19.0 FR-3.7).
func TestTheShortNamesAreSaidInFull(t *testing.T) {
	d, _ := drawnDash(t)
	words := propWordsFrom(t, d)
	if lineWith(words, propTerms) < 0 {
		t.Errorf("on opening, the short names are not said in full:\n%s", strings.Join(words, "\n"))
	}
	for _, short := range []string{"foF2", "LUF", "M(3000)F2", "D-RAP", "GloTEC"} {
		if !strings.Contains(propTerms, short+", ") {
			t.Errorf("%s is not said in full", short)
		}
	}
	d = refreshed(t, d)
	if lineWith(propWordsFrom(t, d), propTerms) >= 0 {
		t.Error("the short names are said again after a refresh")
	}
	d, _ = keyCmd(t, d, "P") // left, and opened again: a new session, so its first answer is an opening
	d, cmd := keyCmd(t, d, "P")
	if d = runProp(t, d, cmd); lineWith(propWordsFrom(t, d), propTerms) < 0 {
		t.Error("the short names are not said on opening the mode again")
	}
}

// TestAFailedAnswerSaysHowToAskAgain is BUILD red team AX-9 (0.18.0 D-124): an
// answer that could not be worked out - the chart, the reach, the centre -
// is said as not available, with the key that asks again, never as being
// worked out for ever; that key asks for it again.
func TestAFailedAnswerSaysHowToAskAgain(t *testing.T) {
	refused := errors.New("refused")
	d := heldDash(t)
	d.mapModel.mapPane.propChart.err = refused
	d.mapModel.mapPane.propReach = propReach{key: d.mapModel.mapPane.propReachAsked, err: refused}
	d.mapModel.mapPane.propCentre.err, d.mapModel.mapPane.propCentre.bands = refused, nil
	again := "not available; " + d.mapModel.firstKey(actMapRefresh) + " tries again"
	words := strings.Join(propWordsFrom(t, d), "\n")
	for _, want := range []string{"The best bands are " + again + ".", "its reach: " + again, "The map's centre is " + again + "."} {
		if !strings.Contains(words, want) {
			t.Errorf("the words do not say %q:\n%s", want, words)
		}
	}
	if strings.Contains(words, "being worked out") {
		t.Errorf("a failed answer is said as being worked out:\n%s", words)
	}
	if chart := strings.Join(d.mapModel.propChartLines(d.opts(), d.mapEnv()), "\n"); !strings.Contains(chart, "The chart is "+again) {
		t.Errorf("the chart window does not say how to ask again:\n%s", chart)
	}
	m, _ := d.Update(mapKeyMsg(t, d.mapModel.firstKey(actMapRefresh)))
	d = m
	if d.mapModel.mapPane.propChart.err != nil || d.mapModel.mapPane.propReach.err != nil || d.mapModel.mapPane.propCentre.err != nil || d.mapModel.mapPane.propChart.key != (propChartKey{}) {
		t.Error("the refresh key left a failed answer held, so it is never asked again")
	}
	if !MapModel.propChartShown(envOf(workChart(t, d))) {
		t.Error("asked again, the chart is not answered")
	}
}

// TestAnHourIsSaidSingly: one hour ahead is "1 hour", not "1 hours".
func TestAnHourIsSaidSingly(t *testing.T) {
	if hoursWords(1) != "1 hour" || hoursWords(3) != "3 hours" {
		t.Errorf("hours said %q and %q", hoursWords(1), hoursWords(3))
	}
}

// TestDayAndNightAreSaidAsTheLineIsDrawn is the BUILD red team's L-F9 and
// 0.19.0 D-258, D-263: the words say day or night by go-tuiMaps' sun, the one the
// night is drawn with, at the moment drawn - a minute before the drawn line
// passes the place it is day there and a minute after it night, nine hours
// ahead as now - and say nothing for no moment.
func TestDayAndNightAreSaidAsTheLineIsDrawn(t *testing.T) {
	d := chartDash(t)
	place := propPlace{at: ionomaps.LatLon{Lat: 33.2, Lon: -117.38}, name: "Oceanside", ok: true}
	at := tuimaps.LonLat{Lon: -117.38, Lat: 33.2}
	for _, from := range []time.Time{time.Date(2026, 10, 11, 20, 0, 0, 0, time.UTC), time.Date(2026, 10, 12, 5, 0, 0, 0, time.UTC)} {
		turn := tuimaps.DaylightAt(at, from)
		if turn.Turns.IsZero() || !turn.Turns.After(from) {
			t.Fatalf("control: no turn after %v: %+v", from, turn)
		}
		before, after := "It is day at Oceanside", "It is night at Oceanside"
		if !turn.Day {
			before, after = after, before
		}
		if w := d.mapModel.propDayWords(place, turn.Turns.Add(-time.Minute), d.mapEnv()); !strings.HasPrefix(w, before) {
			t.Errorf("a minute before the line passes, from %v: %q; want %q", from, w, before)
		}
		if w := d.mapModel.propDayWords(place, turn.Turns.Add(time.Minute), d.mapEnv()); !strings.HasPrefix(w, after) {
			t.Errorf("a minute after the line passes, from %v: %q; want %q", from, w, after)
		}
	}
	if w := d.mapModel.propDayWords(place, time.Time{}, d.mapEnv()); w != "" {
		t.Errorf("no moment is said %q", w)
	}
}

// TestAKeptPlaceLaysOutNoWordsWhileNothingChanges is 0.19.0 D-211 at its cost: a
// message that changes none of what the words are made from - the
// visualiser's tick - leaves the scroll where it is, laying out no words,
// and the next answer finds the place again.
func TestAKeptPlaceLaysOutNoWordsWhileNothingChanges(t *testing.T) {
	d := chartDash(t)
	d.mapModel.mapDesc = mapDescInstead
	m, _ := d.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	d = m
	d.modalScroll = 3
	d.mapModel.mapPane.wordsAt, _ = d.mapModel.wordsTop(d.mapEnv())
	m, _ = d.Update(hostIdle{}) // anchors the place
	d = m
	kept := d.modalScroll
	d.modalScroll = 0 // moved by nothing the words are made from
	m, _ = d.Update(hostIdle{})
	if d = m; d.modalScroll != 0 {
		t.Errorf("a message that changed nothing laid the words out again: the scroll moved to %d", d.modalScroll)
	}
	d.mapModel.mapPane.gen++ // an answer, a refresh or an hour step
	m, _ = d.Update(hostIdle{})
	if d = m; d.modalScroll != kept {
		t.Errorf("after the words changed the place is at %d; found again at %d", d.modalScroll, kept)
	}
}

// TestAnHourAheadIsNotSaidBeforeItIsWorkedOut is 0.19.0 FR-3.1:
// while an hour ahead is being worked out the words say so, never now's
// figures under that hour's name.
func TestAnHourAheadIsNotSaidBeforeItIsWorkedOut(t *testing.T) {
	d := chartDash(t)
	d.mapModel.mapPane.propAhead, d.mapModel.mapPane.propAheadSnaps = 3, nil
	w := strings.Join(d.mapModel.propOriginWords(d.mapEnv()), " ")
	if !strings.Contains(w, "3 hours ahead: being worked out") || strings.Contains(w, "MUF(3000)") {
		t.Errorf("an hour ahead not yet worked out is said %q", w)
	}
}

// TestTheWordsAndTheNightShareAMoment is the REVIEW red team's R2C-8: the
// night is drawn at the hour's moment to its 5-minute step, and the words
// say day or night at that same moment - so in the minutes after the line
// passes the place, before the next step draws it, they agree with the
// picture, not with the clock.
func TestTheWordsAndTheNightShareAMoment(t *testing.T) {
	d := chartDash(t)
	if !d.mapModel.mapPane.propOrigin.ok {
		t.Fatal("control: the chart's fixture has no origin")
	}
	place := tuimaps.LonLat{Lon: d.mapModel.mapPane.propOrigin.at.Lon, Lat: d.mapModel.mapPane.propOrigin.at.Lat}
	turn := tuimaps.DaylightAt(place, d.mapModel.mapPane.propSnap.Computed).Turns
	at := turn.Add(10 * time.Second)
	if turn.IsZero() || !at.Truncate(nightStep).Before(turn) {
		t.Fatalf("control: the turn at %v falls on the night's step; the check needs one inside a step", turn)
	}
	m, _ := d.Update(propUpdatedMsg{gen: d.mapModel.mapPane.propGen, res: PropagationResult{Snapshot: ttytest.PropSnapAt(at, 18)}, correct: d.mapModel.mapPane.propSnapCorrect})
	d = m
	drawn := tuimaps.DaylightAt(place, d.mapModel.propNightMoment(d.mapEnv()))
	if drawn.Day == tuimaps.DaylightAt(place, at).Day {
		t.Fatalf("control: the drawn moment %v and the hour's %v say the same", d.mapModel.propNightMoment(d.mapEnv()), at)
	}
	want := map[bool]string{true: "It is day at ", false: "It is night at "}[drawn.Day]
	if words := strings.Join(d.mapModel.propOriginWords(d.mapEnv()), " "); !strings.Contains(words, want) {
		t.Errorf("ten seconds after the line passed, the night drawn at %v: %q; want %q, as drawn", d.mapModel.propNightMoment(d.mapEnv()), words, want)
	}
}
