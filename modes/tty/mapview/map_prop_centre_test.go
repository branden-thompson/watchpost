package mapview

import (
	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/propanswers"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	ionomaps "github.com/branden-thompson/go-ionomaps"
)

// workCentre runs the centre's command, when one is due, and applies it.
func workCentre(t *testing.T, d host) host {
	t.Helper()
	d = settled(t, d)
	d.mapModel.mapPane.propCentreAsked = propCentreKey{}
	var cmd tea.Cmd
	d.mapModel, cmd = d.mapModel.ArmPropCentre(d.mapEnv())
	if cmd == nil {
		return d
	}
	m, _ := d.Update(cmd())
	return m
}

// stationDash is chartDash on the Broadcaster (0.19.0 D-193): the station the
// origin - here none is set, so the selected place, said - and the map's
// centre the target.
func stationDash(t *testing.T) host {
	t.Helper()
	d := chartDash(t)
	d.surface = frame.SurfaceBroadcaster
	return workChart(t, withModel(d, d.mapModel.renderMap(d.mapEnv())))
}

// TestTheCentreIsAnsweredAsTheMapPans is 0.19.0 FR-1.11 (D-37, D-180, D-193): on the
// Broadcaster the map's centre is the target, answered in a box over the
// map's upper left - its place, its MUF(3000) and foF2, and from the station
// the distance, the bands usable and the limits - and a pan moves the answer
// with it.
func TestTheCentreIsAnsweredAsTheMapPans(t *testing.T) {
	d := workCentre(t, stationDash(t))
	box := ttytest.StripANSI(strings.Join(d.mapModel.propCentreBox(d.mapEnv()), "\n"))
	for _, want := range []string{"Centre", "MUF(3000) 18.0", "foF2 6.0", "OCEANSIDE, CA (NO TRANSMITTER SET)", "usable ", "best ~"} { // the LUF only at hours the absorption closes a band
		if !strings.Contains(box, want) {
			t.Errorf("the centre box does not say %q:\n%s", want, box)
		}
	}
	if !regexp.MustCompile(`usable [^\n│]* · foF2 `).MatchString(box) {
		t.Errorf("a centre within the near-vertical radius is not answered from the area, its limit foF2:\n%s", box)
	}
	window := ttytest.StripANSI(strings.Join(d.mapModel.mapBodyLines(d.mapEnv()), "\n"))
	if !strings.Contains(window, "┌─ Centre") {
		t.Errorf("the centre box is not over the map:\n%s", window)
	}
	before := d.mapModel.mapPane.propCentre.key.centre
	for range 6 {
		d = pressMap(t, d, "right")
	}
	d = workCentre(t, d)
	if after := d.mapModel.mapPane.propCentre.key.centre; after == before {
		t.Errorf("six pans east left the centre answered at %v", after)
	}
	pathLimit := regexp.MustCompile(`usable[^\n│]* · MUF \d`) // the usable line's limit: the best frequency's words say "MUF" too
	if box := ttytest.StripANSI(strings.Join(d.mapModel.propCentreBox(d.mapEnv()), "\n")); !strings.Contains(box, "From OCEANSIDE, CA (NO TRANSMITTER SET): ") || !pathLimit.MatchString(box) {
		t.Errorf("a centre far from the place is not given its distance and the path's MUF:\n%s", box)
	}
}

// TestTheCentreAnswerIsSaid is 0.19.0 FR-1.11 and FR-3.1: without the picture the
// centre's answer is said, the last of the mode's words - the place's
// weather and the night after them (D-210) - naming the station as it is
// written, not in the box's capitals (AX-8).
func TestTheCentreAnswerIsSaid(t *testing.T) {
	d := workCentre(t, stationDash(t))
	loc := d.mapModel.mapPlace(d.mapEnv())
	mode := d.mapModel.propWords(loc.Lat, loc.Lon, d.mapEnv())
	last := mode[len(mode)-1]
	if !strings.Contains(last, "The map's centre") || !strings.Contains(last, "MUF(3000) 18.0") {
		t.Errorf("the mode's words do not end with the centre's answer: %q", last)
	}
	if !strings.Contains(last, "near-vertical from Oceanside, CA") || strings.Contains(last, "OCEANSIDE") || strings.Contains(last, "; No station") {
		t.Errorf("the centre's words name the station in capitals, or begin a clause with one: %q", last)
	}
	words := d.mapModel.describeLinesAll(d.mapEnv())
	if at := lineWith(words, "The map's centre"); at != len(mode)-1 || !strings.HasPrefix(words[at+1], "Oceanside, CA") {
		t.Errorf("the place's weather heading is not after the mode's words:\n%s", strings.Join(words, "\n"))
	}
}

// TestTheHeldFrequencyIsJudgedOnThePath is 0.19.0 D-193's Broadcaster answer: from
// the station, the frequency held is judged against the path's limits and
// told which way to move - and with the LUF at or over the MUF, that none
// serves, never "come down" into the absorption.
func TestTheHeldFrequencyIsJudgedOnThePath(t *testing.T) {
	for _, c := range []struct {
		f    float64
		l    propanswers.Limits
		want string
	}{
		{20, propanswers.Limits{Upper: 14}, "above the MUF - come down under 14.0"},
		{14, propanswers.Limits{Upper: 14}, "above the MUF - come down under 14.0"},
		{20, propanswers.Limits{Upper: 14, LUF: 15}, "too weak at 100 W on this path"},
		{20, propanswers.Limits{Upper: 14, LUF: 14}, "too weak at 100 W on this path"},
		{3, propanswers.Limits{Upper: 14, LUF: 5, Weak: true}, "too weak at 100 W - go up to 5.0+"},
		{3, propanswers.Limits{Upper: 14, LUF: 5}, "absorbed - go up to 5.0+"},
		{7, propanswers.Limits{Upper: 14, LUF: 5, DRAP: 9}, "disturbed (D-RAP to 9.0)"},
		{10, propanswers.Limits{Upper: 14, LUF: 5, DRAP: 9}, "open"},
		{10, propanswers.Limits{}, "open"},
	} {
		if got := propanswers.FreqVerdict(c.f, "7.2 MHz", c.l); got != "7.2 MHz: "+c.want {
			t.Errorf("%.1f MHz under %+v: %q; want %q", c.f, c.l, got, c.want)
		}
	}
}

// TestTheTargetSaysWhatIsUsable is 0.19.0 D-193's first line: the usable bands from
// the station, one or a span, or nothing; then the path's limits; and the
// held frequency's verdict only when one is held.
func TestTheTargetSaysWhatIsUsable(t *testing.T) {
	band := func(s ionomaps.Status) ionomaps.BandStatus { return ionomaps.BandStatus{Status: s} }
	bands := make([]ionomaps.BandStatus, len(hfBands))
	for i := range bands {
		bands[i] = band(ionomaps.AboveUpper)
	}
	bands[0] = ionomaps.BandStatus{Status: ionomaps.Absorbed, Limit: ionomaps.LimitAbsorption, LimitMHz: 4}
	bands[9] = ionomaps.BandStatus{Status: ionomaps.AboveUpper, Limit: ionomaps.LimitMUF, LimitMHz: 16}
	named := func() { // each band named, as go-ionomaps names it: its words read the band, never its place (L-F8)
		for i := range bands {
			bands[i].Band = ionomaps.Band(i + 1)
		}
	}
	named()
	var d host
	if got := d.mapModel.propTarget(bands); len(got) != 2 || got[0] != "nothing usable at 100 W · MUF 16.0 MHz · LUF 4.0 MHz" || got[1] != "best ~13.6 MHz (30m), 85% of the MUF" {
		t.Errorf("no band open: %q", got)
	}
	bands[3] = band(ionomaps.Open)
	named()
	if got := d.mapModel.propTarget(bands); got[0] != "usable 40m · MUF 16.0 MHz · LUF 4.0 MHz" {
		t.Errorf("one band open: %q", got[0])
	}
	bands[5] = band(ionomaps.Disturbed)
	named()
	d.mapModel.mapPane.propFreqMHz, d.mapModel.mapPane.propFreqLabel = 7.2, "7.2 MHz"
	got := d.mapModel.propTarget(bands)
	if got[0] != "usable 40m-20m · MUF 16.0 MHz · LUF 4.0 MHz" || len(got) != 3 || got[2] != "7.2 MHz: open" {
		t.Errorf("40m open and 20m disturbed, 7.2 MHz held: %q", got)
	}
	bands[0].Limit, d.mapModel.mapPane.propFreqMHz, d.mapModel.mapPane.propFreqLabel = ionomaps.LimitCircuit, 3, "3.0 MHz"
	if got := d.mapModel.propTarget(bands); got[len(got)-1] != "3.0 MHz: too weak at 100 W - go up to 4.0+" {
		t.Errorf("under a LUF the circuit decides, 3 MHz held: %q", got)
	}
}

// TestTheCentreBoxIsForWhatIsShown is the BUILD red team's P-6: the Centre
// box is the answer for the hour, the noise and the station shown - after an
// hour step it is gone until the hour's answer is worked out, never the
// hour before's.
func TestTheCentreBoxIsForWhatIsShown(t *testing.T) {
	d := workCentre(t, stationDash(t))
	if d.mapModel.propCentreBox(d.mapEnv()) == nil {
		t.Fatal("control: the centre is not answered")
	}
	d = stepAhead(t, d, "shift+right")
	if box := d.mapModel.propCentreBox(d.mapEnv()); box != nil {
		t.Errorf("after an hour step the box shows the hour before's answer:\n%s", strings.Join(box, "\n"))
	}
	if d = workCentre(t, d); d.mapModel.propCentreBox(d.mapEnv()) == nil {
		t.Error("the hour's answer, worked out, is not shown")
	}
}
