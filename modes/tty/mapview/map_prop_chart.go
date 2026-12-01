// map_prop_chart.go — the map's propagation chart (0.19.0 W5.1): its keys, the work
// that computes each continent's bands off the UI goroutine, and the shaded
// rows and legend it draws.

package mapview

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	ionomaps "github.com/branden-thompson/go-ionomaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/propanswers"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/term"
)

// actMapChart opens the reference chart over the map (0.19.0 D-176).
const actMapChart term.Action = "map.chart"

// The chart window's own actions (0.19.0 FR-1.14, D-256): moving between its
// targets, rebindable in [keys] as every control in the mode is, in a scope
// of the window's own - the map's arrows pan, and only while the chart is
// open are they its rows.
const (
	actChartPrev term.Action = "chart.prev"
	actChartNext term.Action = "chart.next"
)

// defaultChartKeyMap is the chart window's bindings: up and down, as every
// open window owns its arrows (0.18.0 D-61, D-62).
func defaultChartKeyMap() term.KeyMap {
	return term.KeyMap{
		actChartPrev: {Keys: []string{"up"}, Help: "Previous Target"},
		actChartNext: {Keys: []string{"down"}, Help: "Next Target"},
	}
}

// chartKeysFrom merges the [keys] entries that name the chart's actions
// into its own scope, as mapKeysFrom does for the map's.
func chartKeysFrom(overrides term.KeyMap) (term.KeyMap, error) {
	return scopeKeysFrom(defaultChartKeyMap(), overrides)
}

// ChartKeys is the chart's bindings as the listener has them; the
// defaults for a hand-built dashboard.
func (mm MapModel) ChartKeys() term.KeyMap {
	if mm.chartKeys == nil {
		return defaultChartKeyMap()
	}
	return mm.chartKeys
}

// propChartKey is what the chart's answers are worked out from.
type propChartKey struct {
	made     propMade // the snapshot as kept: a rebuild, or a new noise, is another (L-F3, 0.19.0 D-187)
	hour     time.Time
	origin   ionomaps.LatLon
	radiusKm float64
	found    propanswers.Target // the place found, a target beside the continents on the Observer (0.19.0 D-204); zero for none
}

// targets are the chart's targets: the continents, and the place found
// after them (0.19.0 D-204).
func (k propChartKey) targets() []propanswers.Target {
	if k.found.Name == "" {
		return propanswers.Continents
	}
	return append(append([]propanswers.Target(nil), propanswers.Continents...), k.found)
}

// propChart is the chart's answers (0.19.0 W5.1): the near-vertical area's bands
// and each continent's, each band with its typical day; or why there are
// none, which is ours to fix (0.18.0 D-124).
type propChart struct {
	key     propChartKey
	local   ionomaps.Answer
	targets []ionomaps.Answer // by the key's targets: the continents, then the place found
	err     error
}

// propChartMsg is a chart worked out.
type propChartMsg struct{ chart propChart }

// propChartWanted is the chart the window wants: for the snapshot shown and
// the mode's origin (0.19.0 D-193), in the Propagation mode with the map shown;
// false when there is nothing to work it out from.
func (mm MapModel) propChartWanted(e MapEnv) (propChartKey, bool) {
	shown, ok := mm.propShown()
	origin := mm.mapPane.propOrigin
	if !ok || !e.Shown || !mm.inPropagation(e) || !origin.ok {
		return propChartKey{}, false
	}
	key := propChartKey{made: mm.madeFromHeld(shown), hour: shown.Now.At, origin: origin.at, radiusKm: float64(mm.propRadiusKm(e))}
	if f := mm.mapPane.propFound; f != nil && !mm.propRole(e).target {
		key.found = propanswers.Target{Name: f.Label, Short: "FOUND", At: ionomaps.LatLon{Lat: f.Lat, Lon: f.Lon}} // on the Observer a target row; on the Broadcaster the centre is the target (0.19.0 D-204)
	}
	return key, true
}

// ArmPropChart asks for the chart when what it is worked out from has
// changed, once, in a command (0.19.0 FR-1.17): after every Update, as the map's
// clock is armed. A chart from the map's centre waits for the view to settle -
// unless the chart's own window is open: it holds the keys, so the view cannot
// move under it, and the settle it would wait for waits in turn for the map to
// be in front again (applyViewSettled), so the chart would never be asked.
func (mm MapModel) ArmPropChart(e MapEnv) (MapModel, tea.Cmd) {
	if mm.viewSettling() && mm.propRole(e).origin == propFromCentre && e.Window != MapModalPropChart {
		return mm, nil
	}
	key, ok := mm.propChartWanted(e)
	cmd := askAnswer(&mm, key, ok, mm.mapPane.propChart.key, &mm.mapPane.propChartAsked, func(snap ionomaps.Snapshot, key propChartKey) tea.Msg {
		return propChartMsg{chart: workPropChart(snap, key)}
	})
	return mm, cmd
}

// viewSettling is whether the view or the hour is still moving: an answer
// from or to the map's centre, and the reach, are asked once it settles, not
// at every step (P-1, 0.19.0 D-227).
func (mm MapModel) viewSettling() bool { return mm.mapPane.viewGen != mm.mapPane.viewAsked }

// applyPropAnswer keeps an answer when it is to the ask made last - an older
// ask's is dropped - and draws it; a reach is handed to the map as well.
func (mm MapModel) applyPropAnswer(msg tea.Msg, e MapEnv) MapModel {
	switch v := msg.(type) {
	case propChartMsg:
		if v.chart.key != mm.mapPane.propChartAsked {
			return mm
		}
		mm.mapPane.propChart = v.chart
		return mm.answered(v.chart.err, "the chart not worked out", e)
	case propReachMsg:
		if v.reach.key != mm.mapPane.propReachAsked {
			return mm
		}
		mm.mapPane.propReach = v.reach
		return mm.setProp(e).answered(v.reach.err, "the reach not worked out", e)
	case propCentreMsg:
		if v.centre.key != mm.mapPane.propCentreAsked {
			return mm
		}
		mm.mapPane.propCentre = v.centre
		return mm.answered(v.centre.err, "the centre not answered", e)
	}
	return mm
}

// askAnswer is how each of the Propagation mode's answers - the chart, the
// reach, the centre - is asked for: in a command, never in Update
// (0.19.0 FR-1.17), when what it is worked out from has changed, and once; the
// snapshot on screen is copied for it only then (P-5).
func askAnswer[K comparable](mm *MapModel, wanted K, ok bool, held K, asked *K, work func(ionomaps.Snapshot, K) tea.Msg) tea.Cmd {
	if !ok || wanted == held || wanted == *asked {
		return nil
	}
	*asked = wanted
	snap := mm.propOnScreen()
	return func() tea.Msg { return work(snap, wanted) }
}

// answered draws an answer kept, and says a refused one in diagnostics
// (0.18.0 D-124), never to the listener.
func (mm MapModel) answered(err error, what string, e MapEnv) MapModel {
	if err != nil {
		mm.problem("Propagation: "+what+" - "+err.Error(), e)
	}
	mm.mapPane.gen++
	if e.Window == MapModalMap {
		return mm.renderMap(e)
	}
	return mm
}

// workPropChart works the chart out off the UI goroutine (0.19.0 W5.1): the answers
// package's, for the key's origin, radius and targets (D-212).
func workPropChart(snap ionomaps.Snapshot, key propChartKey) propChart {
	got, err := propanswers.WorkChart(snap, propanswers.Ask{Origin: key.origin, RadiusKm: key.radiusKm, Targets: key.targets()})
	return propChart{key: key, local: got.Local, targets: got.Targets, err: err}
}

// propChartShown reports whether the chart answers for what the window
// shows now.
func (mm MapModel) propChartShown(e MapEnv) bool {
	key, ok := mm.propChartWanted(e)
	c := mm.mapPane.propChart
	return ok && key == c.key && c.err == nil && len(c.targets) == len(key.targets())
}

// propChartFailed reports whether the chart wanted could not be worked out.
func (mm MapModel) propChartFailed(e MapEnv) bool {
	key, ok := mm.propChartWanted(e)
	c := mm.mapPane.propChart
	return ok && key == c.key && c.err != nil
}

// propNotAvailable is what is said for an answer that could not be worked
// out (AX-9): not "being worked out" for ever, and the key that asks again
// (0.18.0 D-124: never an error without a way to resolve it).
func (mm MapModel) propNotAvailable() string {
	return "not available; " + mm.firstKey(actMapRefresh) + " tries again"
}

// propBestLine is the block's line for the continents (0.19.0 D-176): each one's
// highest open band, and the key that opens the chart.
func (mm MapModel) propBestLine(e MapEnv) string {
	if !mm.propChartShown(e) {
		return ""
	}
	parts := make([]string, len(propanswers.Continents))
	for i, t := range propanswers.Continents {
		parts[i] = t.Short + " " + propanswers.HighestOpen(mm.mapPane.propChart.targets[i].Bands)
	}
	line := "Up to: " + strings.Join(parts, " · ")
	if keys := mm.mapKeys[actMapChart].Keys; len(keys) > 0 {
		line += "   " + keys[0] + " chart"
	}
	return line
}

// propChartWidth is the chart window's width: within the 80-column floor.
const propChartWidth = 78

// The chart's glyphs (0.19.0 D-192): open, disturbed (open, its lower edge under
// D-RAP's 1 dB frequency), absorbed and weak (closed by the lower limit:
// the day's absorption, or too faint even without it), and above the upper
// limit; no data is blank.
const (
	propOpenGlyph      = '●'
	propDisturbedGlyph = '◐'
	propAbsorbedGlyph  = '○'
	propWeakGlyph      = '◌'
	propClosedGlyph    = '·'
	propNowGlyph       = '▼' // the typical day's hour shown
)

// propASCIIMarks are the chart's glyphs under --ascii (AX-4): letters a
// screen reader says, where the circles are read as their Unicode names;
// above the upper limit a dash, the dot being the station shade's.
var propASCIIMarks = map[rune]string{propOpenGlyph: "O", propDisturbedGlyph: "D", propAbsorbedGlyph: "A", propWeakGlyph: "W", propClosedGlyph: "-", propNowGlyph: "v"}

// mark is a chart glyph as the window draws it: under --ascii, its letter.
func (mm MapModel) mark(g rune, e MapEnv) string {
	if e.Opts.ASCII {
		return propASCIIMarks[g]
	}
	return string(g)
}

// propChartRows are the chart's rows: the near-vertical area, then each
// continent.
func (mm MapModel) propChartRows() (names []string, rows []ionomaps.Answer) {
	names = []string{fmt.Sprintf("Local, ~%d km", int(mm.mapPane.propChart.key.radiusKm))}
	rows = []ionomaps.Answer{mm.mapPane.propChart.local}
	for i, t := range mm.mapPane.propChart.key.targets() {
		if i < len(mm.mapPane.propChart.targets) {
			names, rows = append(names, t.Name), append(rows, mm.mapPane.propChart.targets[i])
		}
	}
	return names, rows
}

// propChartLines are the chart window's lines (0.19.0 D-176): the origin and the
// hour; each row's bands now and its limit; the selected row's typical day,
// band by hour, and whether now differs from it (D-135).
func (mm MapModel) propChartLines(o render.Opts, e MapEnv) []string {
	if mm.propChartFailed(e) {
		return frame.InsetModalLines([]string{"The chart is " + mm.propNotAvailable() + "."}, frame.ProseWidth(o, propChartWidth))
	}
	if !mm.propChartShown(e) {
		return frame.InsetModalLines([]string{"The chart is being worked out."}, frame.ProseWidth(o, propChartWidth))
	}
	c := mm.mapPane.propChart
	name := "the selected place"
	if o := mm.mapPane.propOrigin; o.ok {
		name = strings.ToUpper(o.name)
	}
	out := []string{"From " + name + " · " + c.key.hour.UTC().Format("15:04 UTC") + " · 100 W, 0 dBi, +13 dB · " + strings.ToLower(propNoiseLabel(c.key.made.opts.Noise)) + " noise", ""}
	if s := mm.mapPane.propSnap; s != nil && propOffsetNote(s.Offset) != "" {
		out[1] = propOffsetNote(s.Offset) // 0.19.0 FR-5.4: the chart's status label, under its header
	}
	if s := mm.mapPane.propSnap; s != nil {
		if l := propScalesLine(s.Scales); l != "" {
			out = append(out[:1], l, out[1]) // 0.19.0 FR-1.18: under the header, before the offset's row
		}
	}
	head := render.PadTo("", propNameW+4) // the pointer and the shade (0.19.0 D-198) before the names
	for _, b := range hfBands {
		head += fmt.Sprintf("%3s", strings.TrimSuffix(b.name, "m")) // each band's number over its glyph
	}
	out = append(out, head)
	names, rows := mm.propChartRows()
	row := min(mm.mapPane.propChartRow, len(names)-1)
	for i, a := range rows {
		pointer := "  "
		if i == row {
			pointer = o.Glyphs().Pointer + " "
		}
		line := pointer + propShade(a.Nearest, o.ASCII) + " " + render.PadTo(names[i], propNameW) + mm.propBandCells(a.Bands, e)
		if w := propanswers.RowWords(a.Bands); w != "" {
			line += " " + w
		}
		out = append(out, line)
	}
	out = append(out, mm.mark(propOpenGlyph, e)+" open   "+mm.mark(propDisturbedGlyph, e)+" disturbed (D-RAP)   "+mm.mark(propAbsorbedGlyph, e)+" absorbed   "+mm.mark(propWeakGlyph, e)+" weak",
		mm.mark(propClosedGlyph, e)+" above the upper limit   blank: no data   figures in MHz",
		propShadeLegend(o.ASCII), // 0.19.0 D-198
		propAgreementLine)        // 0.19.0 D-330
	if f := mm.propFreqLine(e); f != "" {
		out = append(out, f) // 0.19.0 D-178: what is held
	}
	out = append(out, "")
	out = append(out, "TYPICAL DAY, UTC: "+names[row])
	if propanswers.Differs(rows[row].Bands, c.key.hour) {
		out[len(out)-1] += " · now differs from a typical day"
	}
	out = append(out, mm.propDayHead(c.key.hour, e))
	out = append(out, mm.propDayRows(rows[row].Bands, e)...)
	if e.Opts.ASCII {
		for i := range out {
			out[i] = strings.ReplaceAll(out[i], " · ", " "+o.Glyphs().Dot+" ") // the separators too (AX-4)
		}
	}
	return append(out, "", mm.propChartControls(o))
}

// propChartControls is the chart window's controls line (AX-6), as every
// window has: the arrows choose the row whose typical day is drawn, PgUp and
// PgDn scroll, Esc or the chart's key closes it.
func (mm MapModel) propChartControls(o render.Opts) string {
	closeKeys := "esc"
	if k := mm.firstKey(actMapChart); k != "" {
		closeKeys = k + "/esc"
	}
	return "  " + o.Controls("   ", render.Ctl("↑↓", "Row"), render.Ctl("pgup/pgdn", "Scroll"), render.Ctl(closeKeys, "Close"))
}

// The nearest reporting station's distances the shades break at (0.19.0 D-116,
// D-198): beyond the far one an answer is about as good as typical, or
// worse (D-129), the legend's "~typical".
const (
	propNearKm = 500
	propFarKm  = 2000
)

// propShade is a chart row's nearest reporting station as a shade (0.19.0 D-198),
// go-tuiMaps' own no-colour key: within 500 km, 500 to 2000 km, farther or
// none; ? where the nearest is unscored. Under --ascii, #, + and . for them.
func propShade(n ionomaps.Nearest, ascii bool) string {
	shades := [3]string{"▓", "▒", "░"}
	if ascii {
		shades = [3]string{"#", "+", "."}
	}
	switch {
	case !n.Known:
		return shades[2]
	case n.Unscored:
		return "?"
	case n.Km < propNearKm:
		return shades[0]
	case n.Km < propFarKm:
		return shades[1]
	}
	return shades[2]
}

// propShadeLegend is the shades' key (0.19.0 D-198).
func propShadeLegend(ascii bool) string {
	near, mid, far := propShade(ionomaps.Nearest{Known: true}, ascii), propShade(ionomaps.Nearest{Known: true, Km: propNearKm}, ascii), propShade(ionomaps.Nearest{}, ascii)
	return "nearest station: " + near + " <500 km   " + mid + " 500-2000 km   " + far + " farther, ~typical   ? unscored"
}

// propAgreementLine is how often the chart's answers agreed with what WSPR
// heard (0.19.0 D-330): the graded run on the fresh days (D-221, D-328), each band
// drawn half open and half not, so a constant answer scores 50%. The Local
// row is M1's scenario and the continents M4's; the climatology alone beside
// them.
const propAgreementLine = "agrees with WSPR: Local 54%, continents 68% (typical alone 52%, 64%)"

// propNameW is the chart's name column: the longest row name and a space.
const propNameW = 16

// propBandCells are a row's bands now, a glyph each under its band's
// number, three cells a band: each band found by the band it names, never
// by its place in the answer, a band the answer lacks left blank.
func (mm MapModel) propBandCells(bands []ionomaps.BandStatus, e MapEnv) string {
	var b strings.Builder
	for _, hb := range hfBands {
		s, found := ionomaps.BandStatus{}, false
		for _, a := range bands {
			if a.Band.String() == hb.name {
				s, found = a, true
				break
			}
		}
		if !found {
			b.WriteString("   ")
			continue
		}
		g := mm.propGlyph(s.Status == ionomaps.Open, s.Status == ionomaps.StatusNoData, e)
		switch s.Status {
		case ionomaps.Disturbed:
			g = render.Tint(mm.mark(propDisturbedGlyph, e), render.Tok(render.NameAdvisory))
		case ionomaps.Absorbed:
			g = render.Tint(mm.mark(propAbsorbedGlyph, e), render.Tok(render.KeyChipMuted))
		case ionomaps.Weak:
			g = render.Tint(mm.mark(propWeakGlyph, e), render.Tok(render.KeyChipMuted))
		}
		b.WriteString(" " + g + " ")
	}
	return b.String()
}

// propGlyph is a band's mark: open in the providers' working tone, above the
// upper limit muted, no data blank.
func (mm MapModel) propGlyph(open, noData bool, e MapEnv) string {
	switch {
	case noData:
		return " "
	case open:
		return render.Tint(mm.mark(propOpenGlyph, e), render.Tok(render.ProviderOK))
	}
	return render.Tint(mm.mark(propClosedGlyph, e), render.Tok(render.KeyChipMuted))
}

// propDayHead marks the typical day's hours every three, and the hour shown.
func (mm MapModel) propDayHead(hour time.Time, e MapEnv) string {
	var b strings.Builder
	b.WriteString(render.PadTo("", 6))
	now := hour.UTC().Hour()
	for h := range 24 {
		switch {
		case h == now:
			b.WriteString(mm.mark(propNowGlyph, e) + " ")
		case h%3 == 0:
			b.WriteString(render.PadTo(fmt.Sprintf("%02d", h), 2))
		default:
			b.WriteString("  ")
		}
	}
	return strings.TrimRight(b.String(), " ")
}

// propDayRows are a target's typical day, a band a row, an hour a column:
// open where the band is typically open that hour (0.19.0 D-135).
func (mm MapModel) propDayRows(bands []ionomaps.BandStatus, e MapEnv) []string {
	out := make([]string, 0, len(bands))
	for _, s := range bands {
		var b strings.Builder
		b.WriteString(render.PadTo(s.Band.String(), 6))
		day := mm.mapPane.propChart.key.hour.UTC().Truncate(24 * time.Hour)
		for h := range 24 {
			b.WriteString(mm.propGlyph(propanswers.OpenAt(s.OpenHours, day.Add(time.Duration(h)*time.Hour)), false, e))
			if h < 23 {
				b.WriteString(" ")
			}
		}
		out = append(out, b.String())
	}
	return out
}

// openPropChart is B: the chart over the map, in the Propagation mode alone.
func (mm MapModel) openPropChart(e MapEnv) MapWant {
	if !mm.inPropagation(e) {
		return MapWant{}
	}
	return MapWant{Open: MapModalPropChart}
}

// inPropagation reports whether the map is in the Propagation mode, every
// mode named (0.19.0 W2.0).
func (mm MapModel) inPropagation(e MapEnv) bool {
	switch mm.mapMode(e) {
	case modePropagation:
		return true
	case modeRadar, modeForecast:
	}
	return false
}

// onPropChartKey is the chart window's keyboard: Esc or the chart's key
// closes it, back to the map; its own previous and next target keys - the
// arrows by default (0.19.0 D-256) - move the target its day is drawn for; the page
// keys scroll; every other key does nothing.
func (mm MapModel) onPropChartKey(key tea.KeyPressMsg) (MapModel, tea.Cmd, MapWant) {
	k := key.String()
	if act, ok := mm.mapKeys.Lookup(k); k == "esc" || (ok && act == actMapChart) {
		return mm, nil, MapWant{Close: true}
	}
	if act, ok := mm.ChartKeys().Lookup(k); ok && act == actChartPrev {
		mm.mapPane.propChartRow = max(mm.mapPane.propChartRow-1, 0)
		return mm, nil, MapWant{}
	}
	if act, ok := mm.ChartKeys().Lookup(k); ok && act == actChartNext {
		mm.mapPane.propChartRow = min(mm.mapPane.propChartRow+1, len(mm.mapPane.propChart.key.targets()))
		return mm, nil, MapWant{}
	}
	switch k {
	case "pgup":
		return mm, nil, MapWant{ModalNav: "nav-up"}
	case "pgdown":
		return mm, nil, MapWant{ModalNav: "nav-down"}
	}
	return mm, nil, MapWant{}
}
