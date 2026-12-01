package mapview

// map_badges_test.go — 0.18.0 D-131 to D-133 (UAT-2 U2-36): with every layer
// on, notes under the map would run to six lines. One row of badges credits
// the layers drawn; the full credits are the Status window's.

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/third_party/go-studs/rendering"
)

// badgeMap is the map in Radar mode with alerts, fire, temperature and
// waves on, buoys off; the temperature's answer names its sources.
func badgeMap(t *testing.T, cost MapCost) host {
	t.Helper()
	var asked []string
	var asks []MapAsk
	cfg := hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false), MapRadar: radarFeed(t, "MRMS", &asked), MapTemperature: tempAnswer(&asks), MapCost: func(MapAsk, func(string) bool) MapCost { return cost }},

		MapLayers: []MapLayer{{Key: AlertLayer, Label: "Alert areas", On: true, Chips: []string{"NWS"}}, {Key: RadarLayer, Label: "Radar", On: true},
			{Key: FireLayer, Label: "Fire", On: true, Chips: []string{"NIFC", "HMS"}}, {Key: TemperatureLayer, Label: "Temperature", On: true},
			{Key: WaveLayer, Label: "Waves", On: true}, {Key: BuoyLayer, Label: "Buoys", Chips: []string{"NDBC"}}, {Key: UVLayer, Label: "UV"}, {Key: AirLayer, Label: "Air quality"}}}
	d := mapHost(t, cfg)
	d.now = func() time.Time { return time.Date(2026, 8, 24, 1, 0, 0, 0, time.UTC) }
	m, cmd := d.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	return settleRadar(t, feedAndSettle(t, m), cmd)
}

// underTheMap is the rows under the map, without colour.
func underTheMap(d host) []string {
	var out []string
	for _, l := range d.mapModel.scrubRows(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv()) {
		out = append(out, ttytest.StripANSI(l))
	}
	return out
}

// TestTheBadgeRowCreditsEachLayerDrawn is 0.18.0 D-131 and D-133: one row, a badge
// a layer on and drawn in the Overlays menu's order, each naming its sources
// as drawn - never a layer off, never the radar (its chip stays where it is) -
// and no credit sentence under the map.
func TestTheBadgeRowCreditsEachLayerDrawn(t *testing.T) {
	d := badgeMap(t, MapCost{})
	rows := underTheMap(d)
	want := "ALERTS   NWS      FIRE   NIFC    HMS      TEMP   O-METEO      WAVES   NDFD    O-METEO  " // each chip "  NAME  " on its ground, no brackets, side by side (0.18.0 D-134, D-174)
	found := false
	for _, r := range rows {
		r = strings.Replace(r, d.mapModel.outlineKey(d.mapEnv()), "", 1) // the outline digits' key follows the credits (AX-8)
		if strings.TrimSpace(r) == strings.TrimSpace(want) {             // the last chip's padding ends the row
			found = true
		}
	}
	all := strings.Join(rows, "\n")
	if !found {
		t.Errorf("no badge row %q under the map:\n%s", want, all)
	}
	for _, gone := range []string{"BUOYS", "CC BY", "Each radar frame", "RADAR [", "approximate"} {
		if strings.Contains(all, gone) {
			t.Errorf("%q is under the map:\n%s", gone, all)
		}
	}
}

// TestTheBadgesWrapOnlyWhenNarrow is 0.18.0 D-133: a second row only when the
// window cannot hold them on one, and never a badge cut in two.
func TestTheBadgesWrapOnlyWhenNarrow(t *testing.T) {
	d := badgeMap(t, MapCost{})
	one := d.mapModel.badgeRows(200, d.mapEnv())
	two := d.mapModel.badgeRows(40, d.mapEnv())
	if len(one) != 1 || len(two) < 2 {
		t.Fatalf("200 columns: %d rows; 40 columns: %d rows; want one, then more", len(one), len(two))
	}
	for _, r := range two {
		r = ttytest.StripANSI(r)
		if strings.Count(r, "[")-strings.Count(r, "]") != 0 || len(r) > 40 {
			t.Errorf("a wrapped row %q cuts a badge or passes the width", r)
		}
	}
}

// TestTheCostWarningIsOneLineAndTheEstimateSitsUnderTheScrubber is 0.18.0 D-133:
// the warning one line in the HUM LEAD's words, the estimate under the
// timeline's right end, as drawn - and neither under the map at or under the
// thresholds.
func TestTheCostWarningIsOneLineAndTheEstimateSitsUnderTheScrubber(t *testing.T) {
	d := badgeMap(t, MapCost{Bytes: 2_800_000, Requests: 174})
	rows := underTheMap(d)
	warn, est := -1, -1
	for i, r := range rows {
		if strings.Contains(r, "Map may experience performance issues at this zoom level. Adjust layers/zoom to improve experience.") {
			warn = i
		}
		if strings.Contains(r, "Est. 2.8MB / 174 Requests") {
			est = i
		}
	}
	scrub := d.mapModel.scrubW(d.mapEnv())
	if warn < 0 || est < 0 || est <= warn+radarRows {
		t.Fatalf("warning at row %d, estimate at %d:\n%s", warn, est, strings.Join(rows, "\n"))
	}
	if end := strings.Index(rows[est], "Requests") + len("Requests"); end != scrub+1 {
		t.Errorf("the estimate ends at column %d; want under the timeline's right end, %d", end, scrub+1)
	}
	if strings.Contains(strings.Join(rows, "\n"), "Switch off layers") {
		t.Error("the old advice is still said")
	}
	quiet := underTheMap(badgeMap(t, MapCost{Bytes: 1, Requests: 1}))
	if s := strings.Join(quiet, "\n"); strings.Contains(s, "performance") || strings.Contains(s, "Est.") {
		t.Errorf("under the thresholds the cost is said:\n%s", s)
	}
}

// TestTheMRMSChipIsMarkedApproximate is 0.18.0 D-132: MRMS's colours are read from
// its legend, so its chip reads MRMS≈ where it is shown.
func TestTheMRMSChipIsMarkedApproximate(t *testing.T) {
	d := badgeMap(t, MapCost{})
	if w := ttytest.StripANSI(d.mapModel.BadgeWords(d.mapEnv())); !strings.Contains(w, "MRMS≈") {
		t.Errorf("the badge reads %q; want MRMS≈", w)
	}
	if r := ttytest.StripANSI(d.mapModel.loopRow(d.mapModel.scrubW(d.mapEnv()), d.mapEnv())); !strings.Contains(r, "MRMS≈") {
		t.Errorf("the loop's row reads %q; want MRMS≈", r)
	}
}

// TestEveryChipIsOneFormatOnItsOwnGround is 0.18.0 D-134: every source's chip is
// "  NAME  " - two spaces either side - bold, on a ground no other source's
// chip has; the words black or white as read the more there.
func TestEveryChipIsOneFormatOnItsOwnGround(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	rendering.SetColorEnabledForTest(true)
	t.Cleanup(rendering.ResetColorEnabledForTest)
	grounds := map[string]string{}
	for _, name := range []string{"MRMS", "IEM", "HRRR", "NWS", "NDFD", "O-METEO", "USGS", "NIFC", "HMS", "NDBC", "CO-OPS"} {
		if !ChipKnown(name) {
			t.Fatalf("%s has no chip of its own", name)
		}
		c := frame.ChipFace(name)
		if ttytest.StripANSI(c) != "  "+name+"  " {
			t.Errorf("%s's chip reads %q; want two spaces either side", name, ttytest.StripANSI(c))
		}
		sgr := strings.TrimPrefix(strings.SplitN(c, "m", 2)[0], "\x1b[")
		ground := strings.SplitN(sgr, ";1;38;2;", 2)[0]
		if !strings.Contains(sgr, ";1;38;2;") || !strings.HasPrefix(ground, "48;2;") {
			t.Errorf("%s's chip is %q; want its own ground and bold words", name, sgr)
		}
		if other, ok := grounds[ground]; ok {
			t.Errorf("%s and %s share the ground %s", name, other, ground)
		}
		grounds[ground] = name
	}
	if ttytest.StripANSI(frame.ChipFace("MRMS≈")) != "  MRMS≈  " || frame.ChipFace("MRMS≈") == "  MRMS≈  " {
		t.Error("MRMS≈ is not drawn on MRMS's ground")
	}
}

// THE RECORDED CHIP IS ONE CHIP ON ITS OWN GROUND (0.18.0 D-173, D-174, D-178):
// appended after a layer's source, `  RECORDED  ` on the muted violet no
// source uses.
func TestTheRecordedChipIsItsOwn(t *testing.T) {
	rendering.SetColorEnabledForTest(true)
	t.Cleanup(rendering.ResetColorEnabledForTest)
	face := frame.ChipFace("RECORDED")
	if !strings.Contains(face, render.Tok(render.MapChipRecordedBG)) || ttytest.StripANSI(face) != "  RECORDED  " {
		t.Errorf("the RECORDED chip is %q; want \"  RECORDED  \" on its own ground", face)
	}
	if !ChipKnown("RECORDED") {
		t.Error("RECORDED has no chip of its own")
	}
}
