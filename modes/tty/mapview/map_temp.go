package mapview

// map_temp.go — the map's temperature and its two modes (0.18.0 W10, F-182,
// D-93 to D-98).
//
// THE MAP HAS TWO MODES (0.18.0 D-94). RADAR (R on): everything drawn matches the
// radar frame's time - each frame its own hour's temperature (0.18.0 D-96), an alert
// only once it has begun (D-98). FORECAST (R off): Now, Today, Tomorrow and
// Day 3 to Day 7, stepped with the radar's keys; each day its high or, with
// < or >, its low (0.18.0 D-97), and the alerts in effect during it (D-98).
//
// NOTHING IS SWAPPED IN AT A STEP. Every hour's and every day's grid is handed
// to the library up front, each with its span (go-tuiMaps L-15.1), and the
// library draws the one the moment meets - the loop's frame, or the step the
// host says (L-15.2). A grid handed in at the step would blank until Work
// prepared it: 0.18.0 U1-28's blink, once a step.

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/term"
)

// TemperatureLayer is temperature's key: the app registers the layer under
// it, and its overlays' ids begin with it.
const TemperatureLayer = "temperature"

// WindLayer is the wind's (W11, 0.18.0 D-110).
const WindLayer = "wind"

// BuoyLayer and TideLayer are the sea's stations (0.18.0 D-127, D-128): each its
// own row, off by default, asked only while on.
const (
	BuoyLayer = "buoys"
	TideLayer = "tides"
)

// WaveLayer is wave height's (0.18.0 D-126): its own row, off by default, drawn
// over the sea alone.
const WaveLayer = "waves"

// UVLayer is the UV index's (0.18.0 D-137) and AirLayer air quality's (D-139): each
// its own row, off by default, one tint with temperature and feels-like;
// asked only while on.
const (
	UVLayer  = "uv"
	AirLayer = "air"
)

// FireLayer is fire's (0.18.0 D-121): the perimeters, the named incidents and the
// satellite hotspots, one row, on by default.
const FireLayer = "fire"

// FeelsLayer is feels-like temperature's (0.18.0 D-119): its own row, off by
// default, never on with temperature - the two share one tint.
const FeelsLayer = "feels"

// RainLayer is Forecast mode's rain and snow (0.18.0 W12.3, D-117): on by default,
// drawn in Forecast mode alone - Radar mode's rain is the radar.
const RainLayer = "rain"

// tempSourceOpenMeteo is the file's word for Open-Meteo; anything else is
// NDFD, the default (0.18.0 D-185, D-190).
const tempSourceOpenMeteo = "open-meteo"

// MapTemperature is the temperature the map draws (W10): Radar mode's every
// hour, or Forecast mode's Now, each grid with its span; Forecast mode's
// days, high and low, each with its day's; the source drawn, and the notes -
// Open-Meteo's credit (CC BY 4.0), or a day a source has no value for.
type MapTemperature struct {
	Overlays  []tuimaps.Overlay
	High, Low []tuimaps.Overlay
	// Wind and WindDays are the wind's (W11, 0.18.0 D-108): Radar mode's every hour,
	// or Forecast mode's Now; Forecast mode's each day's peak.
	Wind, WindDays []tuimaps.Overlay
	// Rain is Forecast mode's rain and snow (0.18.0 W12.3, D-116): Now's hour and
	// each day's heaviest in radar's scale, each day's totals marked on it;
	Rain []tuimaps.Overlay
	// Feels, FeelsHigh and FeelsLow are feels-like's (0.18.0 D-119), as Overlays,
	// High and Low are temperature's.
	Feels, FeelsHigh, FeelsLow []tuimaps.Overlay
	// Waves are wave height's (0.18.0 D-126): Radar mode's every hour, or Forecast
	// mode's Now; WaveDays Forecast mode's each day's highest.
	Waves, WaveDays []tuimaps.Overlay
	// UV and UVDays are the UV index's (0.18.0 D-137), Air and AirDays the model's
	// US AQI (D-139): Radar mode's every hour, or Forecast mode's Now; each
	// day's highest, or worst.
	UV, UVDays   []tuimaps.Overlay
	Air, AirDays []tuimaps.Overlay
	// Chips are the sources each of these layers is drawn from, by the
	// layer's key, as its badge names them (0.18.0 D-133): [O-METEO], [NDFD].
	Chips map[string][]string
	// Problems are what went wrong that the listener cannot act on: the
	// diagnostics', never said to them (0.18.0 D-124).
	Problems []string
	Source   string
	Notes    []string // temperature's, feels like's and wind's
	// LayerNotes are another layer's notes, by its key: shown while that
	// layer is on (0.18.0 U2-52, D-203). Each of these turns temperature off, so
	// their notes cannot ride on Notes.
	LayerNotes map[string][]string
	// Quota is a source's spent quota, while one is (0.18.0 W18.1, D-165): the map
	// says it in its notice. Nil when nothing is refused.
	Quota *MapQuota
	// Filled are the days Open-Meteo filled where the source had nothing
	// (0.18.0 D-100), as "‹day›/high" or "‹day›/low", the day counted from today.
	Filled map[string]bool
}

// MapQuota is a source's spent quota (0.18.0 W18.1, D-165): whose, which period's
// limit - Daily, Hourly - and when it resets.
type MapQuota struct {
	Source, Period string
	Resets         time.Time
}

// mapTempMsg is a temperature answer, to the ask it was made in.
type mapTempMsg struct {
	temp   MapTemperature
	anchor time.Time
}

// ForecastStep is one of Forecast mode's steps: its words, and the span the
// map's moment is set to while it shows.
type ForecastStep struct {
	Label string
	Span  tuimaps.Span
}

// ForecastSteps are Forecast mode's steps from an anchor, the start of the
// listener's hour (0.18.0 D-94, D-97): Now, the anchor itself; Today, the rest of the
// anchor's day; then Tomorrow and Day 3 to Day 7, each a whole day in the
// anchor's zone. The app builds each day's grids with the same spans.
func ForecastSteps(anchor time.Time) []ForecastStep {
	loc := anchor.Location()
	day0 := time.Date(anchor.Year(), anchor.Month(), anchor.Day(), 0, 0, 0, 0, loc)
	out := []ForecastStep{{Label: "Now", Span: tuimaps.Span{From: anchor, Until: anchor}}}
	for k := range forecastDays {
		from, until := day0.AddDate(0, 0, k), day0.AddDate(0, 0, k+1).Add(-time.Nanosecond)
		label := from.Format("Mon")
		switch k {
		case 0:
			from, label = anchor.Add(time.Nanosecond), "Today"
		case 1:
			label = "Tomorrow"
		}
		out = append(out, ForecastStep{Label: label, Span: tuimaps.Span{From: from, Until: until}})
	}
	return out
}

// forecastDays is Today and the six days after it (0.18.0 D-94: Today, Tomorrow,
// Day 3 to Day 7).
const forecastDays = 7

// mapMode is the map's mode (0.18.0 D-94). A place that decides by it names the
// modes it means - == a mode, or a switch listing every mode - so a mode
// added later falls into no other's behaviour (0.19.0 W2.0, C-M2).
type mapMode uint8

// The map's modes.
const (
	modeRadar       mapMode = iota + 1 // the radar loop: the radar layer on
	modeForecast                       // the days ahead: the radar layer off
	modePropagation                    // MUF and foF2 over the world: P, never saved (0.19.0 D-153, D-154)
)

// mapMode is the mode the map is in: Propagation while P holds it (0.19.0 D-153),
// else Radar while the radar layer is on (0.18.0 D-94), else Forecast.
func (mm MapModel) mapMode(e MapEnv) mapMode {
	if mm.mapPane.prop {
		return modePropagation
	}
	if mm.chosen(RadarLayer, e) {
		return modeRadar
	}
	return modeForecast
}

// tempAnchor is the start of the listener's hour: Forecast mode's Now, and
// what its days are counted from.
func (mm MapModel) tempAnchor(e MapEnv) time.Time {
	now := e.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, now.Location())
}

// forecastSteps are the steps as the window stands.
func (mm MapModel) forecastSteps(e MapEnv) []ForecastStep { return ForecastSteps(mm.tempAnchor(e)) }

// toggleTempSource switches the map's temperature, both modes, between NDFD
// and Open-Meteo (0.18.0 D-93, D-190).
func (mm MapModel) toggleTempSource() (MapModel, MapWant) {
	mm.mapTempNDFD = !mm.mapTempNDFD
	return mm.wantTouched() // the next ask is for the source chosen
}

// tempSourceKey is the file's word: empty for NDFD, the default, or
// "open-meteo".
func tempSourceKey(ndfd bool) string {
	if ndfd {
		return ""
	}
	return tempSourceOpenMeteo
}

// meteredNote is said under the Temperature row while Open-Meteo is chosen
// (0.18.0 D-190): its quota is billed a point at a time (D-185).
const meteredNote = "Open-Meteo is metered: every point of the map is a call, and 10,000 a day are shared by this machine's address. NDFD has no quota."

// rainDetailFull is the file's word for the rain's full density (0.18.0 D-192).
const rainDetailFull = "full"

// rainDetailKey is the file's word: "full", or empty for coarse.
func rainDetailKey(full bool) string {
	if full {
		return rainDetailFull
	}
	return ""
}

// rainDetailLabel is the row's words.
func rainDetailLabel(full bool) string {
	if full {
		return "Full"
	}
	return "Coarse"
}

// rainFullNote is said under the row while the full density is chosen
// (0.18.0 D-192, D-23): what it costs.
const rainFullNote = "Full density asks Open-Meteo about four times the calls for the rain from Day 4 on: it bills every point of the map."

// toggleRainDetail switches the rain's density past NDFD's reach (0.18.0 D-192).
func (mm MapModel) toggleRainDetail() (MapModel, MapWant) {
	mm.mapRainFull = !mm.mapRainFull
	return mm.wantTouched() // the next ask is at the density chosen
}

// tempSourceLabel is the row's words: the source of both modes (0.18.0 D-190).
func (mm MapModel) tempSourceLabel() string {
	if mm.mapTempNDFD {
		return "NDFD (NWS)"
	}
	return "Open-Meteo"
}

// tempRefresh is how long a temperature answer stands before new data asks
// again; the hour turning asks at once (both sources move on the hour).
const tempRefresh = 20 * time.Minute

// askTemp asks the app for the temperature, off the UI goroutine, one
// request at a time as the radar is (0.18.0 D-85). ASKED EVEN WITH THE LAYER OFF
// while the map is open (0.18.0 D-99): held, so switching it on draws at once.
func (mm MapModel) askTemp(e MapEnv) (MapModel, tea.Cmd) {
	temp := mm.mapHooks.MapTemperature
	if temp == nil || mm.mapPane.m == nil || e.Window != MapModalMap {
		return mm, nil
	}
	if mm.mapPane.tempBusy {
		mm.mapPane.tempAgain = true
		return mm, nil
	}
	anchor := mm.tempAnchor(e)
	mm.mapPane.tempBusy, mm.mapPane.tempAt = true, e.Now()
	ask, workers := mm.mapAsk(e), mm.mapPane.workers
	return mm, workers.cmd(context.Background(), nil, func(ctx context.Context) tea.Msg {
		return mapTempMsg{temp: temp(ctx, ask), anchor: anchor}
	})
}

// refreshTemp asks again once the answer has stood, or at once when the
// listener's hour has turned: the steps and the hours move with it.
func (mm MapModel) refreshTemp(e MapEnv) (MapModel, tea.Cmd) {
	if e.Now().Sub(mm.mapPane.tempAt) < tempRefresh && mm.mapPane.tempAnchor.Equal(mm.tempAnchor(e)) {
		return mm, nil
	}
	return mm.askTemp(e)
}

// applyMapTemp keeps the answer and hands its grids in.
func (mm MapModel) applyMapTemp(v mapTempMsg, e MapEnv) (MapModel, tea.Cmd) {
	mm.mapPane.tempBusy = false
	if mm.mapPane.m == nil || e.Window != MapModalMap {
		return mm, nil
	}
	mm = mm.timed("answered:temp", e)
	mm.mapPane.temp, mm.mapPane.tempAnchor = v.temp, v.anchor // held whether or not it is drawn (0.18.0 D-99)
	for _, p := range v.temp.Problems {
		mm.problem(p, e) // 0.18.0 D-124: the diagnostics', never the listener's
	}
	mm = mm.setTemp(e)
	if !mm.mapPane.tempHanded || mm.mapPane.m.Pending() == 0 {
		mm = mm.renderMap(e) // else the work's answer draws it, whole (0.18.0 D-85)
	}
	cmds := []tea.Cmd{mm.mapWorkCmd(e)}
	if mm.mapPane.tempAgain {
		mm.mapPane.tempAgain = false
		var again tea.Cmd
		mm, again = mm.askTemp(e)
		cmds = append(cmds, again)
	}
	return mm, tea.Batch(cmds...)
}

// tempOverlays are the grids the mode draws: Radar mode's hours; Forecast
// mode's Now and each day's high, or low (0.18.0 D-97).
func (mm MapModel) tempOverlays(e MapEnv) []tuimaps.Overlay {
	t := mm.mapPane.temp
	var out []tuimaps.Overlay
	if mm.layerOn(TemperatureLayer, e) { // held, not drawn, while off (0.18.0 D-99)
		out = append(out, t.Overlays...)
		switch {
		case mm.mapMode(e) == modeForecast && mm.mapPane.fcLow:
			out = append(out, t.Low...)
		case mm.mapMode(e) == modeForecast:
			out = append(out, t.High...)
		}
	}
	if mm.layerOn(FeelsLayer, e) { // feels-like, as temperature (0.18.0 D-119)
		out = append(out, t.Feels...)
		switch {
		case mm.mapMode(e) == modeForecast && mm.mapPane.fcLow:
			out = append(out, t.FeelsLow...)
		case mm.mapMode(e) == modeForecast:
			out = append(out, t.FeelsHigh...)
		}
	}
	if mm.layerOn(WindLayer, e) { // the wind's, beside it or alone (0.18.0 D-110)
		out = append(out, t.Wind...)
		if mm.mapMode(e) == modeForecast {
			out = append(out, t.WindDays...)
		}
	}
	if mm.layerOn(WaveLayer, e) { // the waves, over the sea alone (0.18.0 D-126)
		out = append(out, t.Waves...)
		if mm.mapMode(e) == modeForecast {
			out = append(out, t.WaveDays...)
		}
	}
	if mm.layerOn(RainLayer, e) && mm.mapMode(e) == modeForecast { // Forecast mode's rain and snow (0.18.0 D-117)
		out = append(out, t.Rain...)
	}
	for _, m := range []struct {
		layer      string
		hours, day []tuimaps.Overlay
	}{{UVLayer, t.UV, t.UVDays}, {AirLayer, t.Air, t.AirDays}} { // 0.18.0 D-137, D-139
		if mm.layerOn(m.layer, e) {
			out = append(out, m.hours...)
			if mm.mapMode(e) == modeForecast {
				out = append(out, m.day...)
			}
		}
	}
	return out
}

// rainRowHead is the colour row's head while Forecast mode draws its rain:
// it looks like radar, and it is not (0.18.0 D-117).
const rainRowHead = "MODEL RAIN · NOT RADAR │ "

// totalsRowHead is the colour row's head while the rain drawn is NDFD's
// daily totals alone (0.18.0 D-168, D-184): amounts in their own scale.
const totalsRowHead = "NDFD TOTALS · NOT RADAR │ "

// rainKey is the colour row's head and the scale it keys: a model's rain in
// radar's colours wherever any is drawn, else NDFD's totals in theirs.
func (mm MapModel) rainKey() (head, preset string) {
	for _, e := range mm.mapPane.legend {
		if e.Preset == "radar" {
			return rainRowHead, "radar"
		}
	}
	for _, e := range mm.mapPane.legend {
		if e.Preset == "qpf" {
			return totalsRowHead, "qpf"
		}
	}
	return rainRowHead, "radar"
}

// rainOn reports whether Forecast mode draws its rain and snow now.
func (mm MapModel) rainOn(e MapEnv) bool {
	if mm.mapMode(e) == modeRadar || !mm.layerOn(RainLayer, e) {
		return false
	}
	for id := range mm.mapPane.tempGiven {
		if strings.HasPrefix(id, RainLayer+"/") {
			return true
		}
	}
	return false
}

// setTemp hands in the grids the mode draws and takes off the rest; an
// unchanged grid is not handed in again (0.18.0 U1-28). Whether it handed any in is
// kept as tempHanded, for the caller that draws only when the library will not.
func (mm MapModel) setTemp(e MapEnv) MapModel {
	given, set := mm.reconcile(mm.mapPane.tempGiven, mm.tempOverlays(e), func(o tuimaps.Overlay, err error) {
		mm.problem("Temperature: "+o.ID+" not drawn - "+err.Error(), e) // never swallowed (0.18.0 U2-5), never the listener's to act on (D-124)
	})
	mm.mapPane.tempGiven, mm.mapPane.tempHanded = given, set
	return mm
}

// reconcile hands the library the overlays wanted that changed, and takes
// off the ones no longer wanted: radar's loops, the temperature's grids and
// the feed's overlays (W14, 0.18.0 S-5, D-257). An unchanged overlay is not handed in
// again - that would drop what was prepared (0.18.0 U1-28); one refused keeps the
// form drawn before it (U2-14), and refused is told. It returns what is given now, and whether anything was
// set.
func (mm MapModel) reconcile(had map[string]tuimaps.Overlay, want []tuimaps.Overlay, refused func(tuimaps.Overlay, error)) (given map[string]tuimaps.Overlay, set bool) {
	m := mm.mapPane.m
	given = map[string]tuimaps.Overlay{}
	for _, o := range want {
		if prev, ok := had[o.ID]; ok && SameOverlay(prev, o) {
			given[o.ID] = o
			continue
		}
		var err error
		mm.mapPane.call("Set", func() { _, err = m.Set(o) })
		if err != nil {
			refused(o, err)
			if prev, ok := had[o.ID]; ok {
				given[o.ID] = prev
			}
			continue
		}
		given[o.ID], set = o, true
	}
	for id := range had {
		if _, ok := given[id]; !ok {
			mm.mapPane.call("Remove", func() { _, _ = m.Remove(id) })
		}
	}
	return given, set
}

// tempOn reports whether temperature - or feels-like, its other measure
// (0.18.0 D-119) - is drawn now.
func (mm MapModel) tempOn(e MapEnv) bool {
	return (mm.layerOn(TemperatureLayer, e) || mm.layerOn(FeelsLayer, e)) && len(mm.mapPane.tempGiven) > 0
}

// feelsOn reports whether feels-like is the tint drawn (0.18.0 D-119).
func (mm MapModel) feelsOn(e MapEnv) bool {
	return mm.layerOn(FeelsLayer, e) && !mm.layerOn(TemperatureLayer, e)
}

// The mode's keys: R switches Radar mode on and off (0.18.0 D-94); < and > flip
// Forecast mode's days between high and low (D-97).
const (
	actMapRadar   term.Action = "map.radar"
	actMapHighLow term.Action = "map.highlow"
	forecastLabel             = "FORECAST"
)

// switchMode turns Radar mode on or off (0.18.0 D-94): the radar layer's switch,
// saved as the Overlays menu saves it. The loop, the temperature and every
// timed overlay are asked or set again for the mode, and Forecast mode opens
// on Now, stopped. From the Propagation mode it goes to Radar (0.19.0 D-153).
func (mm MapModel) switchMode(e MapEnv) (MapModel, tea.Cmd, MapWant) {
	choice := choicesOf(mm.mapLayerChoice)
	if choice == nil {
		choice = map[string]bool{}
	}
	leaving := false
	switch mm.mapMode(e) {
	case modeRadar:
		choice[RadarLayer] = false
	case modeForecast:
		choice[RadarLayer] = true
	case modePropagation:
		choice[RadarLayer], leaving = true, true
	}
	mm.mapLayerChoice = layerChoiceKey(choice)
	saved := MapWant{Settings: MapSettingsWant{Dirty: true, Save: true}} // saved at once, its command first in the batch
	if leaving {
		mm.mapPane.prop = false
		mm, cmd := mm.enterMode(e) // the region's bound back, and the weather's data asked again
		return mm, cmd, saved
	}
	mm = mm.resetPlayback() // the automatic temperature is Forecast mode's alone (0.18.0 D-104)
	mm = mm.ensureMainOverlay(e)
	mm = mm.setTemp(e) // what is held, drawn or taken off at once (0.18.0 D-99)
	mm = mm.RefreshCost(e).showStep(e).retimeDrawn(e)
	mm, radar := mm.askRadar(e)
	mm, temp := mm.askTemp(e)
	saved.Settings.Led = [3]tea.Cmd{radar, temp, mm.mapWorkCmd(e)}
	return mm, nil, saved
}

// ensureMainOverlay turns temperature on when Forecast mode would otherwise
// draw no main overlay (0.18.0 D-103) - a blank map reads as broken - and shows the
// chip that says so. It is Forecast mode's alone, never saved (0.18.0 D-104).
func (mm MapModel) ensureMainOverlay(e MapEnv) MapModel {
	mainOn := mm.layerOn(TemperatureLayer, e) || mm.layerOn(WindLayer, e) || mm.layerOn(FeelsLayer, e) || mm.layerOn(UVLayer, e) || mm.layerOn(AirLayer, e) // temperature, feels-like, wind, UV or air quality (0.18.0 D-110, D-119, D-137, D-139)
	if mm.mapMode(e) == modeForecast && mm.mapHooks.MapTemperature != nil && !mainOn {
		mm.mapPane.tempAuto, mm.mapPane.modeChip = true, true
		mm.mapPane.gen++
	}
	return mm
}

// showStep sets the library's moment for the mode: Forecast mode's step, or
// in Radar mode none - the loop's frame is the moment (L-15.2).
func (mm MapModel) showStep(e MapEnv) MapModel {
	m := mm.mapPane.m
	if m == nil {
		return mm
	}
	var sp tuimaps.Span
	if mm.mapMode(e) == modeForecast {
		steps := mm.forecastSteps(e)
		sp = steps[min(mm.mapPane.fcStep, len(steps)-1)].Span
	}
	mm.mapPane.call("ShowMoment", func() { _ = m.ShowMoment(sp.From, sp.Until) })
	return mm
}

// resetPlayback is a mode's start: Forecast mode's playback on Now and
// stopped, a step in flight dropped, and no automatic temperature until the
// mode asks for one (0.18.0 D-94, D-104).
func (mm MapModel) resetPlayback() MapModel {
	mm.mapPane.fcStep, mm.mapPane.fcPlaying = 0, false
	mm.mapPane.fcGen++
	mm.mapPane.tempAuto = false
	return mm
}

// flipHighLow switches Forecast mode's days between high and low (0.18.0 D-97).
func (mm MapModel) flipHighLow(e MapEnv) MapModel {
	if mm.mapMode(e) == modeForecast {
		mm.mapPane.fcLow = !mm.mapPane.fcLow
		return mm.setTemp(e).renderMap(e)
	}
	return mm
}

// forecastTickMsg is Forecast mode's playback step, to the play it belongs to.
type forecastTickMsg struct{ gen uint64 }

// forecastTick is the next step's tick.
func (mm MapModel) forecastTick(e MapEnv) tea.Cmd {
	gen := mm.mapPane.fcGen
	return frame.TickAfter(e.Ticks, mm.mapPlayback, forecastTickMsg{gen: gen}) // at the speed chosen (0.19.0 D-361)
}

// handleForecastPlayback is the playback keys in Forecast mode: the host
// steps, since there is no loop for the library to play (L-15.2).
func (mm MapModel) handleForecastPlayback(act term.Action, e MapEnv) (MapModel, tea.Cmd, bool) {
	last := len(mm.forecastSteps(e)) - 1
	var cmd tea.Cmd
	switch act {
	case actMapPlay:
		if e.ReduceMotion { // nothing plays under Reduce motion; the timeline says so (0.19.0 D-360)
			return mm.showStep(e), nil, true
		}
		mm.mapPane.fcPlaying = !mm.mapPane.fcPlaying
		mm.mapPane.fcGen++
		if mm.mapPane.fcPlaying {
			mm.mapPane.fcHeld = 0
			cmd = mm.forecastTick(e)
		}
	case actMapBack:
		mm.mapPane.fcStep, mm.mapPane.fcPlaying = max(mm.mapPane.fcStep-1, 0), false
	case actMapOn:
		mm.mapPane.fcStep, mm.mapPane.fcPlaying = min(mm.mapPane.fcStep+1, last), false
	case actMapNewest:
		mm.mapPane.fcStep, mm.mapPane.fcPlaying = 0, false
	default:
		return mm, nil, false
	}
	return mm.showStep(e).retimeDrawn(e), cmd, true
}

// applyForecastTick advances a playing forecast one step, holding the last.
func (mm MapModel) applyForecastTick(v forecastTickMsg, e MapEnv) (MapModel, tea.Cmd) {
	playing := v.gen == mm.mapPane.fcGen && mm.mapPane.fcPlaying && e.Window == MapModalMap && mm.mapMode(e) == modeForecast
	if !playing {
		return mm, nil
	}
	last := len(mm.forecastSteps(e)) - 1
	switch {
	case mm.mapPane.fcStep < last:
		mm.mapPane.fcStep++
	case mm.mapPane.fcHeld < forecastHoldSteps(mm.mapPlayback)-1: // 2 s, whatever the speed (0.19.0 D-361)
		mm.mapPane.fcHeld++
		return mm, mm.forecastTick(e)
	default:
		mm.mapPane.fcStep, mm.mapPane.fcHeld = 0, 0
	}
	return mm.showStep(e).retimeDrawn(e), mm.forecastTick(e)
}

// TimedOverlay is when an overlay of the feed is: its onset and its end, and
// whether it is a thing that has happened - a quake - rather than one in
// effect for a while.
type TimedOverlay struct {
	From, Until time.Time
	Happened    bool
}

// timedAnchor is the moment the mode calls now: in Radar mode the newest
// observed frame, else the start of the listener's hour.
func (mm MapModel) timedAnchor(e MapEnv) time.Time {
	if mm.mapMode(e) == modeRadar && mm.mapPane.m != nil {
		if st := mm.mapPane.m.Loop(); st.Count > 0 {
			return st.Now
		}
		return e.Now()
	}
	return mm.tempAnchor(e)
}

// spanFor is an overlay's span in the mode (0.18.0 D-98): from its onset to its end.
// AN ALERT IN EFFECT NOW IS ON NOW'S FRAME, whenever it was issued: one
// issued after the newest radar frame, or inside the listener's hour, is
// drawn from the mode's now - the map never hides a warning in effect. A
// quake has happened: from its time on, and in Forecast mode on Now alone.
func (mm MapModel) spanFor(t TimedOverlay, e MapEnv) tuimaps.Span {
	anchor := mm.timedAnchor(e)
	sp := tuimaps.Span{From: t.From, Until: t.Until}
	if !t.From.IsZero() && !t.From.After(e.Now()) && t.From.After(anchor) {
		sp.From = anchor
	}
	if t.Happened && mm.mapMode(e) == modeForecast {
		sp.Until = anchor
	}
	if !sp.Until.IsZero() && sp.Until.Before(sp.From) {
		sp.Until = sp.From
	}
	return sp
}

// retime sets the feed's overlays again with the mode's spans: after a mode
// switch, a step, or a new loop. Only an overlay whose span changed is
// handed in again.
func (mm MapModel) retime(e MapEnv) MapModel {
	if mm.mapPane.m == nil || mm.mapPane.feed == nil {
		return mm
	}
	return mm.setFeed(mm.feedForLayers(*mm.mapPane.feed, e), e) // the mode's layers: none of the weather's in the Propagation mode
}

// retimeDrawn is retime, drawn once: the feed's overlays set again with the
// mode's spans, which draws, or with no feed yet, the frame drawn alone - so a
// step, a tick and the mode's switch draw the frame once, not twice (W14, P-9).
func (mm MapModel) retimeDrawn(e MapEnv) MapModel {
	if mm.mapPane.feed == nil {
		return mm.renderMap(e)
	}
	return mm.retime(e)
}

// forecastBadge is Forecast mode's badge in the radar badge's place (0.18.0 D-92),
// the HUM LEAD's layout (UAT-2 U2-19), three rows flush right: FORECAST; the
// temperature's source as a chip, O-METEO or NDFD on its ground, when it is drawn;
// the step in capitals, NOW or FRI HIGHS.
func (mm MapModel) forecastBadge(e MapEnv) string {
	chip := ""
	if mm.tempOn(e) {
		chip = frame.ChipFace(mm.tempFace(e)) // no brackets (0.18.0 D-174)
	}
	return mapBadge(render.Tint(forecastLabel, render.Tok(render.ModalTitle)), chip, mm.badgeStep(e))
}

// badgeStep is the step as the badge says it: NOW, or the day and HIGHS or
// LOWS - TODAY HIGHS, FRI LOWS.
func (mm MapModel) badgeStep(e MapEnv) string {
	if mm.mapPane.fcStep == 0 {
		switch {
		case mm.layerOn(UVLayer, e):
			return "NOW UV" // 0.18.0 D-137
		case mm.layerOn(AirLayer, e):
			return "NOW AIR" // 0.18.0 D-139
		case mm.feelsOn(e):
			return "NOW FEELS LIKE" // 0.18.0 D-119
		}
		return "NOW"
	}
	steps := mm.forecastSteps(e)
	s := steps[min(mm.mapPane.fcStep, len(steps)-1)]
	day := strings.ToUpper(s.Span.From.Format("Mon"))
	if mm.mapPane.fcStep == 1 {
		day = "TODAY"
	}
	if mm.feelsOn(e) {
		day += " FEELS" // 0.18.0 D-119: room on D-120's one line
	}
	switch {
	case mm.layerOn(UVLayer, e):
		return day + " UV" // the day's highest (0.18.0 D-137)
	case mm.layerOn(AirLayer, e):
		return day + " AIR" // the day's worst (0.18.0 D-139)
	}
	tint := mm.layerOn(TemperatureLayer, e) || mm.layerOn(FeelsLayer, e)
	if !tint && mm.layerOn(WindLayer, e) {
		return day + " PEAK" // the day's peak wind (0.18.0 D-108)
	}
	if !tint && mm.rainOn(e) {
		return day + " RAIN" // the day's rain and snow alone (0.18.0 D-116)
	}
	if mm.mapPane.fcLow {
		return day + " LOWS"
	}
	return day + " HIGHS"
}

// stepSource is the source of the step shown: Open-Meteo on a day it filled
// (0.18.0 D-100), else the source asked.
func (mm MapModel) stepSource(e MapEnv) string {
	if at := mm.mapPane.fcStep; at > 0 && mm.mapMode(e) == modeForecast {
		side := "high"
		switch {
		case !mm.layerOn(TemperatureLayer, e) && !mm.layerOn(FeelsLayer, e) && mm.layerOn(WindLayer, e):
			side = "wind"
		case mm.mapPane.fcLow:
			side = "low"
		}
		if mm.feelsOn(e) && side != "wind" {
			side = "feels" + side // 0.18.0 D-119: filled as temperature's are
		}
		if mm.mapPane.temp.Filled[strconv.Itoa(at-1)+"/"+side] {
			return "Open-Meteo"
		}
	}
	return mm.mapPane.temp.Source
}

// tempFace is the temperature source as its chip says it: O-METEO or NDFD.
func (mm MapModel) tempFace(e MapEnv) string {
	if mm.stepSource(e) == "Open-Meteo" {
		return "O-METEO"
	}
	return strings.ToUpper(mm.stepSource(e))
}

// stepWords are the step shown, short: "Now", "Sun high", "Tmrw low".
func (mm MapModel) stepWords(e MapEnv) string {
	steps := mm.forecastSteps(e)
	s := steps[min(mm.mapPane.fcStep, len(steps)-1)]
	if mm.mapPane.fcStep == 0 {
		return s.Label
	}
	word := s.Span.From.Format("Mon")
	if mm.mapPane.fcLow {
		return word + " low"
	}
	return word + " high"
}

// forecastStatus is Forecast mode's line in the radar line's place: the step,
// where it is among the steps, and whether it plays.
func (mm MapModel) forecastStatus(e MapEnv) string {
	steps := mm.forecastSteps(e)
	at := min(mm.mapPane.fcStep, len(steps)-1)
	state := "stopped"
	if mm.mapPane.fcPlaying {
		state = "playing"
	}
	words := "Forecast · " + steps[at].Label
	if at > 0 && mm.tempOn(e) {
		words += " (" + mm.stepWords(e) + ")"
	}
	return strings.Join([]string{words, "step " + strconv.Itoa(at+1) + " of " + strconv.Itoa(len(steps)), state}, " · ")
}

// forecastTimeline is Forecast mode's three rows in the radar timeline's
// place (0.18.0 D-94): the step's words above its mark; the steps as a bar, the step
// keys at its ends; beneath, each step's short name where it fits, and the
// high/low keys.
func (mm MapModel) forecastTimeline(width int, e MapEnv) []string {
	steps := mm.forecastSteps(e)
	n := float64(len(steps) - 1)
	cur := min(mm.mapPane.fcStep, len(steps)-1)
	s := scrubber{cursor: float64(cur) / n, above: steps[cur].Label}
	for i, st := range steps {
		name := st.Label
		if i > 1 {
			name = st.Span.From.Format("Mon")
		}
		s.ticks = append(s.ticks, float64(i)/n)
		s.below = append(s.below, scrubLabel{name, float64(i) / n, alignCentre})
	}
	if width < 2*len(steps)+20 {
		return []string{"", "", ""}
	}
	return mm.draw(s, width, e)
}

// tempLegendRow is the temperature's colours under the map in Forecast mode,
// as the radar's row is (0.18.0 W10.10): a swatch a band, coldest to warmest, each
// band's lower bound written where colour is off.
func (mm MapModel) tempLegendRow(width int, e MapEnv) string {
	switch { // the key of what is drawn: its scale is in the map's legend
	case mm.layerOn(UVLayer, e) && mm.legendHas("uv"):
		return mm.presetRow("uv", "UV │ ", "LOW ", " EXTREME", width) // 0.18.0 D-137, D-140: the key the bands are read by
	case mm.layerOn(AirLayer, e) && mm.legendHas("aqi"):
		return mm.presetRow("aqi", "AIR QUALITY │ ", "GOOD ", " HAZARDOUS", width) // 0.18.0 D-139, D-140
	}
	if mm.feelsOn(e) {
		return mm.presetRow("temperature", "FEELS LIKE │ ", "COLDER ", " WARMER", width) // 0.18.0 D-119
	}
	if !mm.layerOn(TemperatureLayer, e) && mm.layerOn(WindLayer, e) {
		return mm.presetRow("wind", "WIND │ ", "CALMER ", " STRONGER", width) // the wind's colours, where temperature's are not shown (0.18.0 D-109)
	}
	return mm.presetRow("temperature", "TEMPERATURE │ ", "COLDER ", " WARMER", width)
}

// legendHas reports whether a preset is in the map's legend: drawn.
func (mm MapModel) legendHas(preset string) bool {
	return slices.ContainsFunc(mm.mapPane.legend, func(e tuimaps.LegendEntry) bool { return e.Preset == preset })
}

// legendClasses are a preset's classes in the map's legend, low to high:
// none where it is not drawn.
func (mm MapModel) legendClasses(preset string) []tuimaps.Class {
	for _, e := range mm.mapPane.legend {
		if e.Preset == preset {
			return e.Classes
		}
	}
	return nil
}

// rainIsRadar reports whether a layer is rain and snow in Radar mode, where
// the radar is the rain: the layer is Forecast mode's alone (0.18.0 D-117). The
// caller's mode, decided once for its loop (0.19.6 D-82).
func rainIsRadar(key string, mode mapMode) bool {
	return key == RainLayer && mode == modeRadar
}

// presetRow is a preset's colours as a row of swatches, low to high, each
// class's words on it in black or white, whichever reads (0.18.0 U2-18).
func (mm MapModel) presetRow(preset, head, colder, warmer string, width int) string {
	classes := mm.legendClasses(preset)
	room := width - render.Width(head+colder+warmer)
	if len(classes) == 0 || room < len(classes)*2 {
		return ""
	}
	each := room / len(classes)
	var row strings.Builder
	for _, c := range classes {
		label := render.PadTo(render.TruncateCells(c.Label, each-1), each-1)
		row.WriteString(render.SwatchText(label, c.Colour.R, c.Colour.G, c.Colour.B) + " ") // words that read on the band (0.18.0 U2-18)
	}
	return head + colder + strings.TrimRight(row.String(), " ") + warmer
}

// tempMemoKey is everything of the temperature and Forecast mode the frame
// shows, as one word for the window's memo (0.14.0 F-30).
//
// fcStep is a position (#12): a step of the forecast, whose steps the
// timeline's words beside it carry.
func (mm MapModel) tempMemoKey(e MapEnv) string {
	p := mm.mapPane
	return strings.Join([]string{p.temp.Source, strings.Join(p.temp.Notes, "\n"), fmt.Sprint(p.temp.LayerNotes), fmt.Sprint(p.temp.Chips), strconv.FormatBool(mm.rainOn(e)),
		strconv.Itoa(p.fcStep), strconv.FormatBool(p.fcLow), strconv.FormatBool(p.fcPlaying),
		strconv.Itoa(len(p.tempGiven)), strings.Join(p.fcTimeline, "\n"), mm.stepSource(e)}, "|")
}

// tempNotes are the words temperature says under the map: what its source
// lacks, while it does. Its credit is its badge's, in full the Status
// window's (0.18.0 D-131, D-132).
func (mm MapModel) tempNotes(e MapEnv) []string {
	var out []string
	if mm.layerOn(TemperatureLayer, e) || mm.layerOn(FeelsLayer, e) {
		out = append(out, mm.mapPane.temp.Notes...)
	}
	for _, key := range notedLayers { // in one order, not the map's (0.18.0 D-203)
		if mm.layerOn(key, e) {
			out = append(out, mm.mapPane.temp.LayerNotes[key]...)
		}
	}
	return out
}

// notedLayers are the layers with notes of their own, in the order said.
var notedLayers = [...]string{RainLayer, WaveLayer, UVLayer, AirLayer}
