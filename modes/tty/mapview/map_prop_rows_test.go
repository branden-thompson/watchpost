package mapview

import (
	"strings"
	"testing"
	"time"

	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	"github.com/branden-thompson/watchpost/third_party/go-studs/rendering"
)

// TestThePropagationRowsFollowTheMock is 0.19.0 D-157: under the Propagation map,
// the header with the sources' badges, the mode and computed line, and the
// answer for the selected place now - its foF2 and MUF(3000), the bands
// under foF2 - said as upper limits, then the continents (D-176, D-177);
// the map's height as in the weather mode it came from.
func TestThePropagationRowsFollowTheMock(t *testing.T) {
	computed := time.Now().UTC().Add(-12 * time.Minute).Truncate(time.Minute)
	s := &seam{answer: PropagationResult{Snapshot: ttytest.PropSnapAt(computed, 18)}}
	var asked []string // radar configured, as the app's is: the rows under the map are drawn only with its timeline
	d := openMap(t, hostConfig{Map: &Hooks{PropagationUpdate: s.update, MapRadar: radarFeed(t, "MRMS", &asked)}, PropagationAck: propAckVersion}, 133, 44)
	d.now = func() time.Time { return computed.Add(12 * time.Minute) } // the ages read the same at any minute the test starts
	if !d.mapModel.radarTimelineOn() {
		t.Fatal("the fixture holds no timeline rows: the rows under the map would not be drawn")
	}
	weather := d.mapModel.mapBodySize(d.mapEnv())
	d, cmd := keyCmd(t, d, "P")
	d = workChart(t, runProp(t, d, cmd))
	rows := ttytest.StripANSI(strings.Join(d.mapModel.scrubRows(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv()), "\n"))
	for _, want := range []string{"RADIO FREQUENCY PROPAGATION", "SWPC", "PYIRI", "IGRF-14",
		"MODE:   MUF(3000)   · COMPUTED", "(data 42 min old) · residential noise", // the fields as chips (0.19.0 D-165); the circuit's noise (D-187)
		"NOW ·   foF2   6.0 MHz ·   MUF(3000)   18.0 MHz",
		"Local, to ~400 km (NVIS): 160m 80m 60m",
		"Up to: NA ", " · OC ", "B chart"} {
		if !strings.Contains(rows, want) {
			t.Errorf("the rows under the map do not say %q:\n%s", want, rows)
		}
	}
	block := d.mapModel.propBlock(d.mapModel.scrubW(d.mapEnv()), d.mapEnv()) // 0.19.0 D-163: a blank row between the mode and the place; the answer under NOW
	label := strings.ToUpper(d.mapModel.mapPane.propOrigin.name)             // 0.19.0 D-193: on Observer the map's centre, named for the view
	if !strings.HasPrefix(block[1], "MODE:") || strings.TrimSpace(block[2]) != "" || !strings.HasPrefix(block[3], label+"   NOW · ") {
		t.Errorf("the block is not header, mode, a blank row, then the place:\n%s", strings.Join(block, "\n"))
	}
	under := cellIndex(block[3], "NOW") // under NOW, or a short indent under a name too long for the column (0.19.0 A-51)
	if len([]rune(label)) > propPlaceColMax {
		under = propLongIndent
	}
	for _, l := range block[4:6] {
		if cellIndex(l, "Local") != under && cellIndex(l, "Up to:") != under {
			t.Errorf("%q is not aligned at %d", l, under)
		}
	}
	st := d // a name that fits its column: the answers stand under NOW (0.19.0 D-163)
	st.surface, st.cfg.Transmitter = frame.SurfaceBroadcaster, &snapshot.LocationRef{Label: "KXYZ", Lat: 33.2, Lon: -117.3}
	st = workChart(t, withModel(st, st.mapModel.renderMap(st.mapEnv())))
	short := st.mapModel.propBlock(st.mapModel.scrubW(st.mapEnv()), st.mapEnv())
	at := strings.Index(short[3], "NOW")
	if !strings.HasPrefix(short[3], "KXYZ   NOW · ") || strings.Index(short[4], "Local") != at || strings.Index(short[5], "Up to:") != at {
		t.Errorf("under a short name the answers do not stand under NOW (%d):\n%s", at, strings.Join(short, "\n"))
	}
	lg := st // a name wider than its column: the answers at the short indent, the block's rows unchanged (0.19.0 A-51)
	long := "Big Bear Lake Relay Station West"
	if len(long) <= propPlaceColMax {
		t.Fatalf("%q fits the place's column, so this measures nothing", long)
	}
	lg.cfg.Transmitter = &snapshot.LocationRef{Label: long, Lat: 34.2, Lon: -116.9}
	lg = workChart(t, withModel(lg, lg.mapModel.renderMap(lg.mapEnv())))
	wide := lg.mapModel.propBlock(lg.mapModel.scrubW(lg.mapEnv()), lg.mapEnv())
	if !strings.HasPrefix(wide[3], strings.ToUpper(long)+"   NOW · ") || cellIndex(wide[4], "Local") != propLongIndent || cellIndex(wide[5], "Up to:") != propLongIndent {
		t.Errorf("under a long name the answers are not at the short indent (%d):\n%s", propLongIndent, strings.Join(wide, "\n"))
	}
	if lines, holds := len(d.mapModel.mapBodyLines(d.mapEnv())), d.modalMax(); lines != holds {
		t.Errorf("the window's body is %d lines and the window holds %d: the rows under the map and the map's size disagree", lines, holds)
	}
	for _, l := range strings.Split(rows, "\n") {
		if strings.Contains(l, "NVIS") && strings.Contains(l, "40m") {
			t.Errorf("40m (7 MHz) is above foF2 6 MHz, yet listed: %q", l)
		}
	}
	words := strings.Join(d.mapModel.describeLinesAll(d.mapEnv()), " ")
	for _, want := range []string{", now: MUF(3000) 18.0 megahertz, foF2 6.0 megahertz.", "Local, about 400 kilometres: ", "North America: "} { // the bands open follow the hour: this fixture reads the clock
		if !strings.Contains(words, want) {
			t.Errorf("without the picture the words do not say %q: %q", want, words)
		}
	}
	if got := d.mapModel.mapBodySize(d.mapEnv()); got.Rows > weather.Rows || got.Rows < weather.Rows-2 {
		t.Errorf("the map is %v in the Propagation mode and %v in the weather mode; D-163 takes a row or two", got, weather)
	}
}

// TestThePropagationLegendIsBandOverMHz is 0.19.0 D-160: the legend is two lines,
// each class by its band, its lower edge in MHz under it, nothing cut.
func TestThePropagationLegendIsBandOverMHz(t *testing.T) {
	d, _ := drawnDash(t)
	rows := d.mapModel.scrubRows(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv())
	bands, mhz := ttytest.StripANSI(rows[0]), ttytest.StripANSI(rows[1])
	for _, want := range []string{"MUF(3000)", "160m", "80m", "60m", "40m", "30m", "20m", "17m", "15m", "12m", "10m"} {
		if !strings.Contains(bands, want) {
			t.Errorf("the bands line %q lacks %q", bands, want)
		}
	}
	for _, want := range []string{"MHz", "1.8", "3.5", "5.3", "7", "10.1", "14", "18.07", "21", "24.89", "28"} {
		if !strings.Contains(mhz, want) {
			t.Errorf("the MHz line %q lacks %q", mhz, want)
		}
	}
	if i, j := strings.Index(bands, "20m"), strings.Index(mhz, "14"); i < 0 || i != j {
		t.Errorf("20m stands at %d and its 14 MHz at %d: not one over the other", i, j)
	}
	d = pressMap(t, d, "L")
	if bands := ttytest.StripANSI(d.mapModel.scrubRows(d.mapModel.mapTextW(d.mapEnv()), d.mapEnv())[0]); !strings.Contains(bands, "foF2") || strings.Contains(bands, "17m") {
		t.Errorf("foF2's legend %q: want its six bands, 160m to 20m", bands)
	}
	var classes []tuimaps.Class
	for _, e := range d.mapModel.mapPane.legend {
		if e.Preset == "fof2" {
			classes = e.Classes
		}
	}
	if len(classes) != fof2Bands+1 {
		t.Fatalf("foF2's legend has %d classes; the test reads %d, under 1.8 MHz first", len(classes), fof2Bands+1)
	}
	aligned, ok := bandClasses(classes, fof2Bands)
	if !ok || !strings.HasPrefix(aligned[0].Label, "1.8") || !strings.HasPrefix(aligned[fof2Bands-1].Label, "14") {
		t.Errorf("foF2's bands are keyed by %+v; want 160m by 1.8 MHz and 20m by 14 MHz, the class under 1.8 keying none", aligned)
	}
	if muf, ok := bandClasses(classes[:3], fof2Bands); ok || muf != nil {
		t.Error("a legend of three classes was aligned to six bands")
	}
}

// TestRoundFourMarksStandOut is 0.19.0 D-164 to D-167: the place's name in the
// window title's bold bright tone; MUF(3000) and foF2 as chips of their own
// wherever the block names them; the snapshot's age on the freshness ramp;
// the badge "RADIO FREQ. PROPAGATION".
func TestRoundFourMarksStandOut(t *testing.T) {
	rendering.SetColorEnabledForTest(true)
	defer rendering.SetColorEnabledForTest(false)
	for _, c := range []struct {
		age  time.Duration
		says string
	}{{20 * time.Second, "(data 30 min old)"}, {9 * time.Minute, "(data 39 min old)"}, {105 * time.Minute, "(STALE: data 2 h 15 min old)"}} { // 0.19.0 FR-5.1: the fixture's grid is valid 30 min before its snapshot; past 2 h is stale on Hourly, the default
		now := time.Now()
		s := &seam{answer: PropagationResult{Snapshot: ttytest.PropSnapAt(now.Add(-c.age), 27)}}
		held := propDash(t, s, true)
		held.now = func() time.Time { return now } // the age reads the same however long the test runs
		d, cmd := keyCmd(t, held, "P")
		d = runProp(t, d, cmd)
		block := d.mapModel.propBlock(d.mapModel.scrubW(d.mapEnv()), d.mapEnv())
		label := strings.ToUpper(d.mapModel.mapPane.propOrigin.name) // 0.19.0 D-193
		if !strings.Contains(block[3], render.Tint(label, render.Tok(render.MapPropPlace))) {
			t.Errorf("the place is not in the bold bright tone: %q", block[3])
		}
		for _, chip := range []string{frame.ChipFace("foF2"), frame.ChipFace("MUF(3000)")} {
			if !strings.Contains(block[3], chip) {
				t.Errorf("the place's line does not carry the chip %q: %q", chip, block[3])
			}
		}
		if !strings.Contains(block[1], frame.ChipFace("MUF(3000)")) {
			t.Errorf("the mode line does not carry its layer's chip: %q", block[1])
		}
		tone := render.FreshnessTone(c.age + 30*time.Minute)
		if c.age+30*time.Minute > refreshHourly.staleAfter() {
			tone = render.AlertLabel // 0.19.0 FR-5.2
		}
		if want := render.Tint(c.says, render.Tok(tone)); !strings.Contains(block[1], want) {
			t.Errorf("%v: the age is not %q on its rung of the ramp: %q", c.age, c.says, block[1])
		}
		for _, w := range d.mapModel.describeLinesAll(d.mapEnv()) { // the words without the picture are plain (0.19.0 FR-3.5)
			if strings.Contains(w, "\x1b[") && strings.Contains(w, "NOW") {
				t.Errorf("the words carry styling: %q", w)
			}
		}
	}
	if b := ttytest.StripANSI(propDash(t, &seam{}, true).mapModel.propagationBadge()); !strings.Contains(b, "RADIO FREQ. PROPAGATION") {
		t.Errorf("the badge says %q", b)
	}
}

// cellIndex is the column a text starts at in a line, in cells - a name in
// coordinates carries degree signs, two bytes each - or -1.
func cellIndex(line, text string) int {
	at := strings.Index(line, text)
	if at < 0 {
		return -1
	}
	return render.Width(line[:at])
}
