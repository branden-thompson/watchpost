package mapdata

// maptemp.go — the map's temperature (0.18.0 W10, F-182, D-93 to D-98): a
// lattice a radar box - the same fixed boxes as the radar's, never the view
// (D-47) - from the listener's choice of source in both modes (D-190: NDFD by
// default, Open-Meteo where NDFD does not reach), interpolated into grids the library
// draws, each grid carrying its span: Radar mode's every hour, Forecast
// mode's Now and each day's high and low (go-tuiMaps L-15.1).

import (
	"context"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/domains/radar"
	"github.com/branden-thompson/watchpost/domains/temperature"
	"github.com/branden-thompson/watchpost/domains/uv"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/agememo"
	"github.com/branden-thompson/watchpost/platform/geo"
	"github.com/branden-thompson/watchpost/platform/history"
	"github.com/branden-thompson/watchpost/platform/httpx"
	"github.com/branden-thompson/watchpost/platform/units"
)

// The temperature, registered: OFF BY DEFAULT (0.18.0 D-99), and loaded in the
// background while the map is open so switching it on in the Overlays menu
// draws at once. The wind rides the same requests, off by default too (0.18.0 D-110);
// its cost is temperature's, so it registers none of its own.
func init() {
	registerMapLayer(mapLayer{key: mapview.TemperatureLayer, label: "Temperature", on: false, cost: tempLayerCost})
	registerMapLayer(mapLayer{key: mapview.FeelsLayer, label: "Feels like", on: false}) // 0.18.0 D-119: in temperature's requests
	registerMapLayer(mapLayer{key: mapview.WindLayer, label: "Wind", on: false})        // in temperature's requests
	// UV and Air quality ride temperature's source (0.18.0 D-137, D-139): off by
	// default, after wind in the Overlays menu.
	registerMapLayer(mapLayer{key: mapview.UVLayer, label: "UV", on: false})                                                          // its chip is the answer's, while it draws (0.18.0 D-183)
	registerMapLayer(mapLayer{key: mapview.AirLayer, label: "Air quality", on: false, cost: airLayerCost, chips: []string{"AIRNOW"}}) // AirNow's contours and monitors (0.18.0 D-193)
}

// tempSources is the temperature the app holds: both sources over one
// hardened client.
type tempSources struct {
	ndfd, om temperature.Source
	gate     *temperature.QuotaGate // Open-Meteo's asks, held while a quota is spent (0.18.0 W18.1, D-165)
	uvCities *uvCities              // UV's first source: EPA's index for the cities in view (0.18.0 D-167, D-186)
	land     *landPoints            // the points Open-Meteo Marine answered nothing for (0.18.0 D-194)
}

// openMeteo is Open-Meteo's own API behind om - the rain and snow (0.18.0 D-118),
// UV (0.18.0 D-137), the waves beyond NDFD (D-125) - or nil where om is another
// source.
func (ts *tempSources) openMeteo() *temperature.OpenMeteo {
	om, _ := ts.om.(*temperature.OpenMeteo)
	return om
}

// ndfdAPI is NDFD's own API behind ndfd - its rain totals and the waves where
// it reaches (0.18.0 D-125, D-192) - or nil where ndfd is another source.
func (ts *tempSources) ndfdAPI() *temperature.NDFD {
	n, _ := ts.ndfd.(*temperature.NDFD)
	return n
}

// tempSourcesOver is both sources over one temperature client (overClient).
func tempSourcesOver(c *httpx.Client) *tempSources {
	return tempSourcesAt(c, "", "", temperature.DefaultQuotaState())
}

// tempSourcesAt is both sources over one getter, at the hosts given ("" the
// production ones): Open-Meteo's asks go through the quota gate - its holds
// shared with every instance through state ("" for none, design 4b) - NDFD's
// not.
func tempSourcesAt(c temperature.Getter, omBase, ndfdBase, state string) *tempSources {
	gate := temperature.NewSharedQuotaGate(c, time.Now, state)
	om, ndfd := temperature.NewOpenMeteo(gate, omBase), temperature.NewNDFD(c, ndfdBase)
	return &tempSources{ndfd: ndfd, om: om, gate: gate, uvCities: &uvCities{epa: uv.NewEPA(c, "")}, land: landPointsAt(landStatePath(state), time.Now)}
}

// quotaSpent is Open-Meteo's spent quota as the map says it, or nil.
func (ts *tempSources) quotaSpent() *mapview.MapQuota {
	if ts == nil || ts.gate == nil {
		return nil
	}
	q, ok := ts.gate.Refused()
	if !ok {
		return nil
	}
	return &mapview.MapQuota{Source: "Open-Meteo", Period: q.Period, Resets: q.Resets}
}

// sourceFor is the listener's choice in both modes (0.18.0 D-190) where it covers
// the region, Open-Meteo otherwise.
func (ts *tempSources) sourceFor(ask mapview.MapAsk) temperature.Source {
	if ask.TempNDFD && ts.ndfd.Covers(ask.Region) { // both modes, the listener's (0.18.0 D-190); keyless first (D-185)
		return ts.ndfd
	}
	return ts.om
}

// answeredFor is a source that keeps the boxes it answered for: Open-Meteo
// as NDFD's filler, whose forecast UV's grid may ride (0.18.0 D-191).
type answeredFor struct {
	temperature.Source
	mu    sync.Mutex
	boxes map[string]bool
}

// Fetch asks the source, and keeps the box when it answers.
func (a *answeredFor) Fetch(ctx context.Context, l temperature.Lattice, now time.Time) (temperature.Series, error) {
	ask := a.Source.Fetch // the wrapped source's, not this one
	s, err := ask(ctx, l, now)
	if err == nil {
		a.mu.Lock()
		a.boxes[l.Name] = true
		a.mu.Unlock()
	}
	return s, err
}

// uvAsked is where Open-Meteo's forecast was asked anyway, which UV's grid
// may ride (0.18.0 D-191): every box where it is the source, else those it filled.
func uvAsked(isSource bool, filled *answeredFor) func(box string) bool {
	if isSource {
		return func(string) bool { return true }
	}
	return filled.answered
}

// answered reports whether the source answered for a box.
func (a *answeredFor) answered(box string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.boxes[box]
}

// tempChips are the chips temperature, feels-like and wind - one request -
// are credited by on their badges (0.18.0 D-133): Open-Meteo's alone, NDFD's with
// Open-Meteo's where it filled what NDFD lacked, or NDFD's alone.
func tempChips(source string, filled bool) map[string][]string {
	chips := []string{"NDFD"}
	switch {
	case source == "Open-Meteo":
		chips = []string{"O-METEO"}
	case filled:
		chips = []string{"NDFD", "O-METEO"}
	}
	return map[string][]string{mapview.TemperatureLayer: chips, mapview.FeelsLayer: chips, mapview.WindLayer: chips}
}

// tempFrameNote is what Radar mode says of its temperature (0.18.0 D-96).
const tempFrameNote = "Temperature drawn per radar frame's hour"

// mapTemperature is the window's temperature for the mode, every grid built
// with its span. Where the chosen source has nothing for a day, Open-Meteo
// fills it (0.18.0 D-100).
func (fd *Feeds) mapTemperature(ctx context.Context, ask mapview.MapAsk) mapview.MapTemperature {
	if fd.temp == nil || ask.Region == "" {
		return mapview.MapTemperature{}
	}
	fd.lastMapRegion.Store(ask.Region) // the history records the map's region too (0.18.0 D-172)
	src := fd.temp.sourceFor(ask)
	var fill temperature.Source
	filled := &answeredFor{Source: fd.temp.om, boxes: map[string]bool{}}
	if src != fd.temp.om {
		fill = filled // the boxes it answered for, UV's grid rides along there (0.18.0 D-191)
	}
	rescue := &fallback{past: recordedHour(fd.HistoryStore())} // NDFD has no hour before the current one: the history's are the loop's past (0.18.0 W19.1)
	if src == fd.temp.om && fd.temp.ndfd != nil && fd.temp.ndfd.Covers(ask.Region) {
		rescue.src = fd.temp.ndfd // Open-Meteo refused: NDFD draws what it can, the history the hours before (0.18.0 W18.2, W18.3b)
	}
	now := time.Now()
	key := fd.tempKeyFor(ask, src, now)
	kept := fd.tempAnswers.memo(tempAnswerRules)
	core, ok := kept.Get(key)
	if !ok {
		core = fd.tempCoreFor(ctx, ask, src, fill, rescue, now)
		if core.whole {
			kept.Put(key, core)
		}
	}
	t := keptCopy(core.t)
	if fd.temp.openMeteo() != nil { // Open-Meteo: the UV and the model's US AQI (0.18.0 D-137, D-139)
		t = withUV(ctx, t, fd.temp.openMeteo(), uvAsked(src == fd.temp.om, &answeredFor{boxes: core.omBoxes}), ask, now, fd.HistoryStore(), fd.temp.uvCities) // EPA's cities first (0.18.0 D-186); valid UV kept, and replayed when refused (D-167)
		t = withAir(ctx, t, fd.airnow, &fd.airGrids, ask, now)                                                                                                // AirNow's contours (0.18.0 D-193)
	}
	t.Quota = fd.temp.quotaSpent() // the map says it (0.18.0 D-165)
	return t
}

// tempAnswerRules keep a whole temperature answer for its hour: the key
// carries the hour, so an answer is never drawn for the next; a few kept, a
// pan back over the boxes of the last views asking nothing.
var tempAnswerRules = agememo.Options{Fresh: time.Hour, Max: 8}

// tempKey is everything a temperature answer's grids are built from: the
// region and its boxes in view, the source and whether Open-Meteo is held,
// the mode, the units, the rain's density, the hours ahead and the hour.
type tempKey struct {
	region, boxes, source string
	held                  bool
	forecast, fahrenheit  bool
	rainFull              bool
	radarAhead            int
	anchor                time.Time
}

// tempCore is a temperature answer's grids before UV and air quality - which
// read the exact view - with the boxes Open-Meteo answered for, and whether
// every source answered every box.
type tempCore struct {
	t       mapview.MapTemperature
	omBoxes map[string]bool
	whole   bool
}

// tempKeyFor is an ask's key.
func (fd *Feeds) tempKeyFor(ask mapview.MapAsk, src temperature.Source, now time.Time) tempKey {
	var boxes []string
	for _, b := range fieldBoxes(ask.Region, geo.Box(ask.View)) { // a region's boxes (P10-02)
		boxes = append(boxes, b.Name)
	}
	return tempKey{region: ask.Region, boxes: strings.Join(boxes, ","), source: src.Name(), held: fd.temp.quotaSpent() != nil,
		forecast: ask.Forecast, fahrenheit: ask.Fahrenheit, rainFull: ask.RainFull, radarAhead: ask.RadarAhead, anchor: askAnchor(ask, now)}
}

// tempCoreFor builds the grids: temperature, feels-like and wind; Forecast
// mode's rain and snow; the waves - each held whether or not its row is on
// (0.18.0 D-99).
func (fd *Feeds) tempCoreFor(ctx context.Context, ask mapview.MapAsk, src temperature.Source, fill temperature.Source, rescue *fallback, now time.Time) tempCore {
	t, whole := buildTemperatureWhole(ctx, src, fill, ask, now, rescue)
	if ask.Forecast && fd.temp.openMeteo() != nil { // Forecast mode's rain and snow (0.18.0 W12.3)
		rescue := &rainRescue{store: fd.HistoryStore()} // recorded days, then NDFD's totals where it reaches (0.18.0 D-168)
		if fd.temp.ndfdAPI() != nil && fd.temp.ndfdAPI().Covers(ask.Region) {
			rescue.ndfd = fd.temp.ndfdAPI() // NDFD's client
		}
		var rainWhole bool
		t, rainWhole = withRainDaysWhole(ctx, t, fd.temp.openMeteo(), ask, now, rescue)
		whole = whole && rainWhole
	}
	if fd.temp.ndfdAPI() != nil && fd.temp.openMeteo() != nil && ask.Region != geo.RegionSamoa { // the waves (0.18.0 D-125); NDFD has no Samoa
		var wavesWhole bool
		t, wavesWhole = withWavesWhole(ctx, t, fd.temp.ndfdAPI(), fd.temp.openMeteo(), ask, now, waveKeep{store: fd.HistoryStore(), land: fd.temp.land}) // NDFD first, the history its hours, Open-Meteo past its reach (0.18.0 D-194)
		whole = whole && wavesWhole
	}
	omBoxes := map[string]bool{}
	if a, ok := fill.(*answeredFor); ok && a != nil {
		a.mu.Lock()
		for box := range a.boxes { // the boxes it answered for (P10-02)
			omBoxes[box] = true
		}
		a.mu.Unlock()
	}
	return tempCore{t: t, omBoxes: omBoxes, whole: whole}
}

// buildTemperatureWhole fetches each box's lattice and makes its grids. EVERY
// ANSWER WITHIN AN HOUR IS THE SAME (UAT-2 0.18.0 U2-13): what a grid says of itself
// is worked out from the hour's start, never the clock, so the window hands
// nothing in again and nothing blinks.
//
// A BOX OPEN-METEO DOES NOT ANSWER IS NDFD'S, where rescue is given (0.18.0 W18.2,
// 0.18.0 D-165): a spent quota refuses every box. NDFD has no hour before the
// current one, so in Radar mode its current hour is drawn under the loop's
// earlier frames too (0.18.0 D-166's cold start) - the chips say NDFD.
// It also says whether every box was drawn by the source asked: false where
// one was refused or filled by another.
func buildTemperatureWhole(ctx context.Context, src, fill temperature.Source, ask mapview.MapAsk, now time.Time, rescue *fallback) (mapview.MapTemperature, bool) {
	t := tempBuild{ctx: ctx, src: src, fill: fill, rescue: rescue, ask: ask, now: now,
		out: mapview.MapTemperature{Source: src.Name()}, missing: map[string]bool{}, credit: src.Name() == "Open-Meteo"}
	boxes := fieldBoxes(ask.Region, ask.View)
	if len(boxes) == 0 {
		t.out.Notes = []string{"No temperature is drawn for " + ask.Region + "."}
		return t.out, true
	}
	t.anchor = askAnchor(ask, now)
	t.unit = tuimaps.Celsius
	if ask.Fahrenheit {
		t.unit = tuimaps.Fahrenheit
	}
	got := t.fetchAll(boxes)
	for i, b := range boxes { // in the boxes' order, whatever order they answered in (P10-02)
		s, from, err := t.tally(got[i])
		if err != nil {
			t.refused(b.Name, err)
			continue
		}
		if !ask.Forecast {
			keyless := from == fromRescue || (src.Name() == "NDFD" && from != fromFill) // NDFD drew this box: it has no hour before the current one
			t.radar(s, b.Name, keyless)
			continue
		}
		t.forecast(s, b)
	}
	return t.finish(len(boxes)), t.refusals == 0 && t.fellBack == 0
}

// tempBuild is buildTemperatureWhole's work: its sources and ask, what it has
// drawn, and the tallies its chips and notes are made from.
type tempBuild struct {
	ctx         context.Context
	src, fill   temperature.Source
	rescue      *fallback
	ask         mapview.MapAsk
	now, anchor time.Time
	unit        tuimaps.Unit
	out         mapview.MapTemperature
	missing     map[string]bool // the notes, each said once
	credit      bool            // Open-Meteo drew some of it
	fellBack    int             // boxes the fill drew
	rescued     int             // boxes the rescue drew
	refusals    int             // boxes no source drew
	replayed    int             // hours from the history
}

// boxFrom is which source drew a box.
type boxFrom int

const (
	fromSource boxFrom = iota
	fromFill
	fromRescue
)

// boxAnswer is one box's fetch: its series, which source drew it, or why
// none did.
type boxAnswer struct {
	s    temperature.Series
	from boxFrom
	err  error
}

// fetchAll is every box's fetch, asked together (0.18.0 REVIEW's PF-5, observer-maps/08-reports/review-report.md): a view across
// the lower 48's seam takes several boxes, and one after another the map
// waited out their sum. Each request still goes through its client's pacing,
// so no host is asked faster; the answers keep the boxes' order.
func (t *tempBuild) fetchAll(boxes []fieldBox) []boxAnswer {
	out := make([]boxAnswer, len(boxes))
	var wg sync.WaitGroup
	for i, b := range boxes { // a view's boxes, at most four (P10-02)
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i].s, out[i].from, out[i].err = t.fetch(b)
		}()
	}
	wg.Wait()
	return out
}

// fetch is a box's series: the source's on its own lattice (0.18.0 D-201: NDFD's
// twice as dense, keyless; Open-Meteo's 80 points, each billed, 0.18.0 D-185); else
// the fill's, Open-Meteo's (0.18.0 D-101: NDFD refuses Hawaii's whole lattice,
// which straddles its grid's edge); else the rescue's, NDFD's. It changes
// nothing of t: tally counts what drew, in the boxes' order.
func (t *tempBuild) fetch(b fieldBox) (temperature.Series, boxFrom, error) {
	omLat, ndfdLat := temperature.LatticeFor(b.Name, b.Box), temperature.NDFDLatticeFor(b.Name, b.Box)
	lat := omLat
	if t.src.Name() == "NDFD" {
		lat = ndfdLat
	}
	s, err := t.src.Fetch(t.ctx, lat, t.now)
	if err == nil {
		return s, fromSource, nil
	}
	if t.fill != nil {
		if s, err = t.fill.Fetch(t.ctx, omLat, t.now); err == nil {
			return s, fromFill, nil
		}
	}
	if t.rescue != nil && t.rescue.src != nil {
		if s, err = t.rescue.src.Fetch(t.ctx, ndfdLat, t.now); err == nil {
			return s, fromRescue, nil
		}
	}
	return s, fromSource, err
}

// tally counts a box's answer: a fill's draws Open-Meteo's credit and note,
// a rescue's its count.
func (t *tempBuild) tally(a boxAnswer) (temperature.Series, boxFrom, error) {
	if a.err != nil {
		return a.s, a.from, a.err
	}
	switch a.from {
	case fromFill:
		t.fellBack++
		t.credit = true
		t.missing[t.src.Name()+" did not answer for part of the map; Open-Meteo is drawn there."] = true
	case fromRescue:
		t.rescued++
	}
	return a.s, a.from, nil
}

// refused says a box no source drew: NDFD's in a note naming the Setting that
// draws another (0.18.0 D-124), any other source's to the diagnostics.
func (t *tempBuild) refused(box string, err error) {
	t.refusals++
	if t.src.Name() == "NDFD" {
		t.missing["Temperature is unavailable: NDFD did not answer. Settings → Maps → Temperature: Open-Meteo draws it instead."] = true
		return
	}
	t.out.Problems = append(t.out.Problems, "Temperature: "+t.src.Name()+" did not answer for "+box+" - "+httpx.Brief(err))
}

// radar is a box's hours for Radar mode: temperature, feels-like and wind,
// with the hours before the current one from the history where NDFD drew it
// (0.18.0 D-166, W19.1), and every observed frame drawn (U2-55 to U2-57).
func (t *tempBuild) radar(s temperature.Series, box string, keyless bool) {
	horizon := radarHorizon(t.ask, t.anchor)
	temp := func(values [][]float64) func(i int, id string, valid time.Time) (tuimaps.Overlay, bool) {
		return func(i int, id string, valid time.Time) (tuimaps.Overlay, bool) {
			return unitGrid(id, s.Lattice.InterpolateWide(values[i]), convertIf(t.unit == tuimaps.Fahrenheit, units.FahrenheitOf), t.unit, valid, t.anchor, tuimaps.TemperatureGrid)
		}
	}
	if keyless && t.rescue != nil {
		var past int
		s, past = withRecorded(s, t.rescue.past, box, t.anchor)
		t.replayed += past
	}
	hours, feels, wind := hourGrids(mapview.TemperatureLayer, box, s.Hours, len(s.Hourly), t.anchor, horizon, temp(s.Hourly)),
		hourGrids(mapview.FeelsLayer, box, s.Hours, len(s.Feels), t.anchor, horizon, temp(s.Feels)), windHourGrids(s, box, t.anchor, horizon, t.ask.Fahrenheit)
	fillPast(hours, t.anchor)
	fillPast(feels, t.anchor)
	fillPast(wind, t.anchor)
	t.out.Overlays, t.out.Feels, t.out.Wind = append(t.out.Overlays, hours...), append(t.out.Feels, feels...), append(t.out.Wind, wind...)
}

// forecast is a box's days for Forecast mode: an empty Today from the hours
// recorded (0.18.0 D-189), else Open-Meteo for that day; the feels-like hour now
// from the history, NDFD's starting at the next hour (0.18.0 D-188).
func (t *tempBuild) forecast(s temperature.Series, b fieldBox) {
	if t.rescue != nil && recordedToday(&s, t.rescue.past, b.Name, t.anchor) {
		t.replayed++
	}
	if t.fill != nil && fillDays(t.ctx, &s, t.fill, temperature.LatticeFor(b.Name, b.Box), t.now, &t.out) {
		t.credit = true
	}
	if t.rescue != nil && recordedFeelsNow(&s, t.rescue.past, b.Name, t.anchor) {
		t.replayed++
	}
	forecastGrids(&t.out, s, b.Name, t.anchor, t.unit, t.missing)
	feelsForecastGrids(&t.out, s, b.Name, t.anchor, t.unit)
	windForecastGrids(&t.out, s, b.Name, t.anchor, t.ask.Fahrenheit)
}

// finish names the sources in the chips and says the notes: the fill's chip
// where it drew every box; NDFD's where it drew where Open-Meteo did not
// (0.18.0 W18.2), alone or beside Open-Meteo's.
func (t *tempBuild) finish(boxes int) mapview.MapTemperature {
	out, credit := t.out, t.credit
	if t.fellBack == boxes {
		out.Source = t.fill.Name()
	}
	switch {
	case t.rescued > 0 && t.rescued == boxes:
		out.Source, credit = t.rescue.src.Name(), false
	case t.rescued > 0:
		out.Source, credit = t.rescue.src.Name(), true
	}
	out.Chips = tempChips(out.Source, credit)                                                                                                                                                                                                              // the credit is the badge's, in full the Status window's (0.18.0 D-131)
	for key, drew := range map[string]int{mapview.TemperatureLayer: len(out.Overlays) + len(out.High) + len(out.Low), mapview.FeelsLayer: len(out.Feels) + len(out.FeelsHigh) + len(out.FeelsLow), mapview.WindLayer: len(out.Wind) + len(out.WindDays)} { // three (P10-02)
		if drew == 0 {
			delete(out.Chips, key) // a layer drawing nothing names no source (0.18.0 D-183)
		} else if t.replayed > 0 {
			out.Chips[key] = append(append([]string(nil), out.Chips[key]...), recordedChip) // some of it from the history (0.18.0 D-173)
		}
	}
	var said []string
	for n := range t.missing {
		said = append(said, n)
	}
	sort.Strings(said)
	out.Notes = append(out.Notes, said...)
	return out
}

// fillDays puts Open-Meteo's values in every day the series has nothing for
// (0.18.0 D-100), asking it only when one is empty, and marks each day filled;
// true when anything was. Open-Meteo is asked on its own lattice and its
// values put on the series' points (0.18.0 D-201): NDFD's lattice is denser.
func fillDays(ctx context.Context, s *temperature.Series, fill temperature.Source, lat temperature.Lattice, now time.Time, out *mapview.MapTemperature) bool {
	var got *temperature.Series
	filled := false
	for k := range temperature.Days {
		for _, side := range []struct {
			name string
			vals *[]float64
			from func(*temperature.Series) []float64
		}{{"high", &s.High[k], func(f *temperature.Series) []float64 { return f.High[k] }},
			{"low", &s.Low[k], func(f *temperature.Series) []float64 { return f.Low[k] }},
			{"wind", &s.PeakSpeed[k], func(f *temperature.Series) []float64 { return f.PeakSpeed[k] }},
			{"feelshigh", &s.FeelsHigh[k], func(f *temperature.Series) []float64 { return f.FeelsHigh[k] }},
			{"feelslow", &s.FeelsLow[k], func(f *temperature.Series) []float64 { return f.FeelsLow[k] }}} {
			if !allMissing(*side.vals) {
				continue
			}
			if got == nil {
				f, err := fill.Fetch(ctx, lat, now)
				if err != nil {
					return filled
				}
				got = &f
			}
			if allMissing(side.from(got)) {
				continue
			}
			onto := func(v []float64) []float64 { return got.Lattice.Resample(v, s.Lattice) }
			*side.vals = onto(side.from(got))
			if side.name == "wind" {
				s.PeakFrom[k], s.PeakGust[k] = got.Lattice.ResampleNearest(got.PeakFrom[k], s.Lattice), onto(got.PeakGust[k]) // the direction - never blended - and the gust with the speed they came with (0.18.0 D-136)
			}
			if out.Filled == nil {
				out.Filled = map[string]bool{}
			}
			out.Filled[strconv.Itoa(k)+"/"+side.name], filled = true, true
		}
	}
	return filled
}

// recordedFeelsNow puts the history's recorded hour in the current hour's
// feels-like where the source has none - NDFD answers it from the next hour,
// and the recorder keeps that next hour as the hour's own (0.18.0 D-188) - and on a
// cold start NDFD's next hour; true when the history's was drawn.
func recordedFeelsNow(s *temperature.Series, past func(string, time.Time) (history.Record, bool), box string, anchor time.Time) bool {
	if vals, ok := s.FeelsAt(anchor); ok && !allMissing(vals) {
		return false
	}
	i := s.HourIndex(anchor)
	if i < 0 || i >= len(s.Feels) {
		return false
	}
	n := s.Lattice.Cols * s.Lattice.Rows
	if past != nil {
		if rec, ok := past(box, anchor); ok {
			if v, ok := onLattice(rec, s.Lattice); ok && len(v["feels"]) == n && !allMissing(v["feels"]) {
				s.Feels[i] = v["feels"]
				return true
			}
		}
	}
	if next, ok := s.FeelsAt(anchor.Add(time.Hour)); ok && len(next) == n {
		s.Feels[i] = next // the cold start: NDFD's next hour
	}
	return false
}

// recordedToday fills Today's empty high, low, feels-like and peak wind from
// the hours the history recorded since the day began - their highest and
// lowest (0.18.0 D-189): NDFD drops a day's maximum once it has passed. True when
// anything was.
func recordedToday(s *temperature.Series, past func(string, time.Time) (history.Record, bool), box string, anchor time.Time) bool {
	if past == nil {
		return false
	}
	n := s.Lattice.Cols * s.Lattice.Rows
	high, low, feelsHigh, feelsLow, wind := missingRow(n), missingRow(n), missingRow(n), missingRow(n), missingRow(n)
	day := time.Date(anchor.Year(), anchor.Month(), anchor.Day(), 0, 0, 0, 0, anchor.Location())
	for h := day; !h.After(anchor); h = h.Add(time.Hour) { // a day's hours (P10-02)
		rec, ok := past(box, h)
		if !ok {
			continue
		}
		v, ok := onLattice(rec, s.Lattice)
		if !ok {
			continue
		}
		extremes(high, low, v["temp"])
		extremes(feelsHigh, feelsLow, v["feels"])
		extremes(wind, nil, v["wind"])
	}
	filled := false
	for _, side := range []struct {
		into *[]float64
		from []float64
	}{{&s.High[0], high}, {&s.Low[0], low}, {&s.FeelsHigh[0], feelsHigh}, {&s.FeelsLow[0], feelsLow}, {&s.PeakSpeed[0], wind}} { // five (P10-02)
		if allMissing(*side.into) && !allMissing(side.from) {
			*side.into, filled = side.from, true
		}
	}
	return filled
}

// extremes widens hi and lo, point by point, to an hour's values.
func extremes(hi, lo, vals []float64) {
	for p, v := range vals { // a lattice's points (P10-02)
		if math.IsNaN(v) || p >= len(hi) {
			continue
		}
		if math.IsNaN(hi[p]) || v > hi[p] {
			hi[p] = v
		}
		if lo != nil && (math.IsNaN(lo[p]) || v < lo[p]) {
			lo[p] = v
		}
	}
}

// shapeOf is a lattice's shape as the history keeps it.
func shapeOf(l temperature.Lattice) history.Shape {
	return history.Shape{Box: l.Box, Cols: l.Cols, Rows: l.Rows}
}

// allMissing reports whether a source had nothing at any point.
func allMissing(vals []float64) bool {
	for _, v := range vals {
		if !math.IsNaN(v) {
			return false
		}
	}
	return true
}

// fieldBox is a fixed box temperature and wind are asked for.
type fieldBox struct {
	Name string
	geo.Box
}

// fieldBoxes are the fixed boxes a view's temperature and wind are asked for
// (0.18.0 D-111) - never the view itself (D-47). In the lower 48 the radar's boxes;
// outside it the whole map region, so no part of a region the map shows goes
// without (MRMS's box ends inside Hawaii's map), split at the
// antimeridian, which a grid cannot cross (Alaska).
func fieldBoxes(region string, view geo.Box) []fieldBox {
	if region == geo.RegionContiguous {
		// THE RADAR'S BOXES, THE OUTER ONES GROWN TO THE REGION'S EDGES (UAT-2
		// 0.18.0 U2-30): the radar stops at 126W and 65W and the region reaches 130W
		// and 64W - on the radar's boxes alone the waves stop at a line in the Pacific.
		reach, whole := geo.Box{W: 180, S: 90, E: -180, N: -90}, regionBox(region)
		for _, b := range radar.BoxesFor(region, geo.Box{W: -180, S: -90, E: 180, N: 90}) {
			reach = geo.Box{W: min(reach.W, b.W), S: min(reach.S, b.S), E: max(reach.E, b.E), N: max(reach.N, b.N)}
		}
		var out []fieldBox
		for _, b := range radar.BoxesFor(region, view) {
			fb := fieldBox{Name: b.Name, Box: geo.Box{W: b.W, S: b.S, E: b.E, N: b.N}}
			if b.W == reach.W {
				fb.W = min(fb.W, whole.W)
			}
			if b.E == reach.E {
				fb.E = max(fb.E, whole.E)
			}
			if b.S == reach.S {
				fb.S = min(fb.S, whole.S)
			}
			if b.N == reach.N {
				fb.N = max(fb.N, whole.N)
			}
			out = append(out, fb)
		}
		return out
	}
	for _, r := range geo.Regions() {
		if r.Name != region {
			continue
		}
		name := strings.ToLower(strings.Fields(r.Name)[0])
		if r.W > r.E { // across the antimeridian: two boxes
			return []fieldBox{{name + "-w", geo.Box{W: r.W, S: r.S, E: 180, N: r.N}}, {name + "-e", geo.Box{W: -180, S: r.S, E: r.E, N: r.N}}}
		}
		return []fieldBox{{name, geo.Box{W: r.W, S: r.S, E: r.E, N: r.N}}}
	}
	return nil
}

// regionBox is a region's box, the zero box for a region not known.
func regionBox(name string) geo.Box {
	for _, r := range geo.Regions() {
		if r.Name == name {
			return geo.Box{W: r.W, S: r.S, E: r.E, N: r.N}
		}
	}
	return geo.Box{}
}

// askAnchor is the hour an ask is drawn from: the listener's, or with none
// given, the current hour.
func askAnchor(ask mapview.MapAsk, now time.Time) time.Time {
	if ask.Anchor.IsZero() {
		return now.Truncate(time.Hour)
	}
	return ask.Anchor
}

// hourGrids are a layer's Radar-mode grids - temperature's, feels-like's
// (0.18.0 D-119), wind's, UV's and air's, waves' - every hour to the loop's
// horizon, each drawn during its hour (0.18.0 D-96). n is how many hours have
// values; grid builds hour i's, under its id and valid time.
func hourGrids(layer, box string, hours []time.Time, n int, anchor, horizon time.Time, grid func(i int, id string, valid time.Time) (tuimaps.Overlay, bool)) []tuimaps.Overlay {
	var out []tuimaps.Overlay
	for i, h := range hours {
		if h.After(horizon) || i >= n {
			continue // past the loop's hours ahead: no radar frame is in it (0.18.0 U2-32)
		}
		if o, ok := grid(i, layer+"/"+box+"/"+h.UTC().Format("2006-01-02T15"), stampOf(h, anchor)); ok {
			o.During = tuimaps.Span{From: h, Until: h.Add(time.Hour - time.Nanosecond)}
			out = append(out, o)
		}
	}
	return out
}

// fillPast draws something on every frame of the loop (UAT-2 0.18.0 U2-55 to
// 0.18.0 U2-57): an hour with no grid of its own - before the current one NDFD has
// none and the history only what it recorded (0.18.0 D-166); NDFD's current hour
// can come back with no wind - is drawn from the next newer grid, back to
// pastHours before the hour - so no frame of the loop, observed or ahead, is
// drawn with nothing.
func fillPast(grids []tuimaps.Overlay, anchor time.Time) {
	order := make([]int, 0, len(grids))
	for i := range grids { // bounded by the grids (P10-02)
		order = append(order, i)
	}
	slices.SortFunc(order, func(a, b int) int { return grids[a].During.From.Compare(grids[b].During.From) })
	reach := anchor.Add(-pastHours * time.Hour) // the earliest moment nothing has yet been drawn for
	for _, i := range order {                   // the past and the current hour (P10-02)
		if grids[i].During.From.After(reach) {
			grids[i].During.From = reach
		}
		if !grids[i].During.Until.IsZero() {
			reach = grids[i].During.Until.Add(time.Nanosecond)
		}
	}
}

// forecastDays are Forecast mode's steps from an anchor: Now's, and each
// day's as far as both the steps and the sources' days reach (0.18.0 D-94).
func forecastDays(anchor time.Time) (now mapview.ForecastStep, days []mapview.ForecastStep) {
	steps := mapview.ForecastSteps(anchor)
	return steps[0], steps[1:min(len(steps), 1+temperature.Days)]
}

// radarHorizon is the last hour Radar mode's hourly fields draw: the loop's
// hours ahead past the current one (0.18.0 D-113). Stopping at the current hour,
// the fields would come and go as the loop plays into the forecast (UAT-2
// 0.18.0 U2-32).
func radarHorizon(ask mapview.MapAsk, anchor time.Time) time.Time {
	return anchor.Add(time.Duration(ask.RadarAhead) * time.Hour)
}

// stampOf is when an hour's grid says its data was valid: the hour, or for
// an hour ahead the current one - the forecast was made now, and a time
// ahead would leave it no currency (the library's refusal, 0.18.0 U2-29's kind).
func stampOf(h, anchor time.Time) time.Time {
	if h.After(anchor) {
		return anchor
	}
	return h
}

// forecastGrids are Forecast mode's grids: Now, and each day's high and low,
// each drawn during its step (0.18.0 D-94, D-97). A day no source has anything for
// is said, not drawn empty.
func forecastGrids(out *mapview.MapTemperature, s temperature.Series, box string, anchor time.Time, unit tuimaps.Unit, missing map[string]bool) {
	nowStep, days := forecastDays(anchor)
	if vals, _, ok := s.HourAt(anchor); ok {
		if o, ok := unitGrid(mapview.TemperatureLayer+"/"+box+"/now", s.Lattice.InterpolateWide(vals), convertIf(unit == tuimaps.Fahrenheit, units.FahrenheitOf), unit, anchor, anchor, tuimaps.TemperatureGrid); ok {
			o.During = nowStep.Span
			out.Overlays = append(out.Overlays, o)
		}
	}
	for k, step := range days {
		for _, side := range []struct {
			name string
			vals []float64
			into *[]tuimaps.Overlay
		}{{"high", s.High[k], &out.High}, {"low", s.Low[k], &out.Low}} {
			o, ok := unitGrid(mapview.TemperatureLayer+"/"+box+"/d"+strconv.Itoa(k)+"/"+side.name, s.Lattice.InterpolateWide(side.vals), convertIf(unit == tuimaps.Fahrenheit, units.FahrenheitOf), unit, anchor, anchor, tuimaps.TemperatureGrid)
			if !ok {
				missing["No "+side.name+" for "+step.Label+" from this source: it has passed, or is past the source's reach."] = true
				continue
			}
			o.During = step.Span
			*side.into = append(*side.into, o)
		}
	}
}

// feelsForecastGrids are Forecast mode's feels-like (0.18.0 D-119): Now, and each
// day's high and low, each during its step, as temperature's are. A day
// without is simply not drawn: temperature's grids say what is missing.
func feelsForecastGrids(out *mapview.MapTemperature, s temperature.Series, box string, anchor time.Time, unit tuimaps.Unit) {
	nowStep, days := forecastDays(anchor)
	if vals, ok := s.FeelsAt(anchor); ok {
		if o, ok := unitGrid(mapview.FeelsLayer+"/"+box+"/now", s.Lattice.InterpolateWide(vals), convertIf(unit == tuimaps.Fahrenheit, units.FahrenheitOf), unit, anchor, anchor, tuimaps.TemperatureGrid); ok {
			o.During = nowStep.Span
			out.Feels = append(out.Feels, o)
		}
	}
	for k, step := range days {
		for _, side := range []struct {
			name string
			vals []float64
			into *[]tuimaps.Overlay
		}{{"high", s.FeelsHigh[k], &out.FeelsHigh}, {"low", s.FeelsLow[k], &out.FeelsLow}} {
			if o, ok := unitGrid(mapview.FeelsLayer+"/"+box+"/d"+strconv.Itoa(k)+"/"+side.name, s.Lattice.InterpolateWide(side.vals), convertIf(unit == tuimaps.Fahrenheit, units.FahrenheitOf), unit, anchor, anchor, tuimaps.TemperatureGrid); ok {
				o.During = step.Span
				*side.into = append(*side.into, o)
			}
		}
	}
}

// windHourGrids are Radar mode's wind grids: every hour up to the current
// one, each drawn during its hour (0.18.0 D-108), as temperature's are.
func windHourGrids(s temperature.Series, box string, anchor, horizon time.Time, mph bool) []tuimaps.Overlay {
	return hourGrids(mapview.WindLayer, box, s.Hours, len(s.WindSpeed), anchor, horizon, func(i int, id string, valid time.Time) (tuimaps.Overlay, bool) {
		var gust []float64
		if i < len(s.WindGust) {
			gust = s.WindGust[i]
		}
		return windGrid(id, s.Lattice, s.WindSpeed[i], s.WindFrom[i], gust, mph, valid, anchor)
	})
}

// windForecastGrids are Forecast mode's wind grids: Now's wind, and each
// day's peak with its dominant direction, each during its step (0.18.0 D-108).
func windForecastGrids(out *mapview.MapTemperature, s temperature.Series, box string, anchor time.Time, mph bool) {
	nowStep, days := forecastDays(anchor)
	if speed, from, _, ok := s.WindAt(anchor); ok {
		gust, hasGust := s.GustAt(anchor)
		if !hasGust {
			gust = nil // the series carries no gusts this hour: the wind is drawn without them
		}
		if o, ok := windGrid(mapview.WindLayer+"/"+box+"/now", s.Lattice, speed, from, gust, mph, anchor, anchor); ok {
			o.During = nowStep.Span
			out.Wind = append(out.Wind, o)
		}
	}
	for k, step := range days {
		if o, ok := windGrid(mapview.WindLayer+"/"+box+"/d"+strconv.Itoa(k), s.Lattice, s.PeakSpeed[k], s.PeakFrom[k], s.PeakGust[k], mph, anchor, anchor); ok {
			o.During = step.Span
			out.WindDays = append(out.WindDays, o)
		}
	}
}

// gustMargin is how far a gust must beat the sustained wind to be said:
// 10 mph, the METAR rule (0.18.0 D-136), in km/h.
const gustMargin = 16.09344

// windGrid is one lattice's wind as the library's vector grid, in mph or
// km/h as the listener's units are, its gusts said where they beat the
// sustained wind by gustMargin (0.18.0 D-136); false when no point has any.
func windGrid(id string, l temperature.Lattice, speed, from, gust []float64, mph bool, valid, anchor time.Time) (tuimaps.Overlay, bool) {
	f, dirs := l.InterpolateWindWide(speed, from) // blank only where all four points are (0.18.0 D-201)
	if allMissing(f.Values) {
		return tuimaps.Overlay{}, false
	}
	var gusts []float64
	if len(gust) == len(speed) && !allMissing(gust) {
		gusts = l.InterpolateWide(gust).Values
		if len(gusts) != len(f.Values) {
			gusts = nil // never a grid the library would refuse
		}
		for i, g := range gusts {
			if !(g-f.Values[i] >= gustMargin) {
				gusts[i] = math.NaN() // no gust worth saying: the speed alone
			}
		}
	}
	unit := tuimaps.KilometresPerHour
	if mph {
		unit = tuimaps.MilesPerHour
		for i, v := range f.Values {
			f.Values[i] = units.MilesOf(v) // a missing value stays missing
		}
		for i, g := range gusts {
			gusts[i] = units.MilesOf(g)
		}
	}
	o := tuimaps.WindGrid(id, tuimaps.Grid{West: f.Box.W, South: f.Box.S, East: f.Box.E, North: f.Box.N,
		Cols: f.Cols, Rows: f.Rows, Values: f.Values, Gusts: gusts}, dirs, unit, valid)
	o.Keeps = anchor.Sub(valid) + 3*time.Hour // as temperature's: an hour past is that hour's, not stale
	return o, true
}

// unitGrid is linedGrid for a preset drawn in a unit: the library's grid for
// it made by preset, with the unit the values were converted to. The
// temperature and feels-like pass InterpolateWide (0.18.0 D-201) and TemperatureGrid,
// one look in both modes (0.18.0 D-102, go-tuiMaps L-15.4); the waves InterpolateOut,
// to the coast, the library drawing them over the sea alone (0.18.0 U2-31), and
// WaveGrid.
func unitGrid[U any](id string, f temperature.Field, convert func(float64) float64, unit U, valid, anchor time.Time, preset func(string, tuimaps.Grid, U, time.Time) tuimaps.Overlay) (tuimaps.Overlay, bool) {
	return linedGrid(id, f, convert, valid, anchor, func(id string, g tuimaps.Grid, valid time.Time) tuimaps.Overlay {
		return preset(id, g, unit, valid)
	})
}

// convertIf is convert where on, else nil: no conversion, the values as they are.
func convertIf(on bool, convert func(float64) float64) func(float64) float64 {
	if on {
		return convert
	}
	return nil
}

// linedGrid is an interpolated field as a preset's grid, lined - labelled
// contours over faint bands (0.18.0 D-102) - each value converted first where
// convert is given (a missing value stays missing); false when no point has
// any. Its currency counts from the hour's start: an hour past is that
// hour's, not stale (0.18.0 U2-13).
func linedGrid(id string, f temperature.Field, convert func(float64) float64, valid, anchor time.Time, preset func(string, tuimaps.Grid, time.Time) tuimaps.Overlay) (tuimaps.Overlay, bool) {
	if allMissing(f.Values) {
		return tuimaps.Overlay{}, false
	}
	if convert != nil {
		for i, v := range f.Values {
			f.Values[i] = convert(v)
		}
	}
	o := preset(id, tuimaps.Grid{West: f.Box.W, South: f.Box.S, East: f.Box.E, North: f.Box.N,
		Cols: f.Cols, Rows: f.Rows, Values: f.Values, Lines: true}, valid)
	o.Keeps = anchor.Sub(valid) + 3*time.Hour
	return o, true
}

// ndfdAskBytes is an NDFD answer for a hundred points: 110 KB (2026-09-26),
// the days'; the hour's is smaller, and counted as the days' - an estimate
// over, never under.
const ndfdAskBytes = 110_000

// tempLayerCost is what the temperature would fetch in a refresh as if
// nothing were held, from NDFD, the default source (0.18.0 D-190): each box's
// denser lattice a hundred points an ask, the days and the hour each (0.18.0 D-201).
func tempLayerCost(in mapInputs) (int64, int) {
	if in.region == "" {
		return 0, 0
	}
	asks := 0
	for _, b := range fieldBoxes(in.region, in.view) { // a region's boxes (P10-02)
		l := temperature.NDFDLatticeFor(b.Name, b.Box)
		asks += 2 * ((l.Cols*l.Rows + 99) / 100)
	}
	return int64(asks) * ndfdAskBytes, asks
}

// tempHosts are the temperature's entries for the Status window's MAP block.
func tempHosts() []tty.MapSource {
	return hostsFor(temperature.Hosts(), map[string]string{"NWS NDFD": "temperature, waves", "Open-Meteo": "temperature, UV, rain",
		"Open-Meteo Marine": "waves"},
		map[string][]string{"Open-Meteo": {tempFrameNote}}) // what never changes about its data (0.18.0 D-132); its credit is About's (D-148)
}
