package mapview

// map_describe.go — the map's text description (0.18.0 W1.4, FR-7.4; W9.2
// folded by D-60: it is built on the library's Report, not Describe).
//
// IT IS WRITTEN IN THE WORDS M1 ASKS ABOUT. For every alert on the map the
// description says whether it covers the selected place, stops short of it or
// lies to one side, how far its nearest edge is and which way, how severe it
// is and until when - so a listener who cannot see the picture answers the
// same question from the text alone (M1b). It names the place and never says
// "you" (0.18.0 D-29), and writes units and directions as words, because the voice
// will read it (FR-7.3).

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
	zones "github.com/branden-thompson/watchpost/platform/tz"
	"github.com/branden-thompson/watchpost/platform/units"
)

// Relation is M1's word for an alert against a place: it covers the place,
// stops short of it (its edge within the nearby distance), or lies to one
// side. An alert whose missing zone holds the place covers it by that zone,
// and the words say the zone could not be drawn.
func Relation(pa tuimaps.PlaceAlert, inMissing bool) string {
	switch {
	case inMissing:
		return "covers-missing"
	case pa.Where == tuimaps.Inside:
		return "covers"
	case pa.Where == tuimaps.Nearby:
		return "stops short"
	}
	return "lies to one side"
}

// describeLinesAll is the whole description: every alert in view. It is what
// the window shows in place of the picture, and what a screen reader reads.
func (mm MapModel) describeLinesAll(e MapEnv) []string { return mm.describeUpTo(0, e) }

// describeUpTo is the description of what is in view (0.18.0 D-78): while the
// selected place is in view, its conditions and the alerts that cover it or
// come near it, in M1's words; away from it, the view's name and nothing of
// the place - no information is better than information that does not match
// the map. Then every other alert in view, most severe first. With most over
// zero, at most that many alerts are said, and the last line says how many
// more there are.
func (mm MapModel) describeUpTo(most int, e MapEnv) []string {
	loc := mm.mapPlace(e)
	if loc == nil {
		return mm.layerWords(e) // no place to say: what the layers draw is still said (0.19.0 FR-3.3)
	}
	v := mm.viewBox(mm.mapBodySize(e))
	here := mm.mapPane.m == nil || v.Contains(loc.Lat, loc.Lon)
	out := append([]string{mm.viewHeading(*loc, here, e)}, mm.layerWords(e)...) // before the alerts' early returns (0.19.0 FR-3.3)
	if mm.mapMode(e) == modePropagation {
		return append(mm.propWords(loc.Lat, loc.Lon, e), spokenAll(out)...) // no alert is drawn in it (0.19.0 D-21); the mode and its answers before the place's weather and the night (D-210)
	}
	var layers []string // after the alerts, what each layer drawn says of the place (0.19.0 D-363)
	if here {
		layers = mm.layerAnswerWords(*loc, e)
	}
	if !mm.layerOn(AlertLayer, e) {
		return append(append(out, alertLayerOffText), layers...) // off is said, never "nothing is there"
	}
	if !mm.alertsLanded(e) {
		return append(append(out, mapAlertsLoadingText), layers...) // not in yet: never "no alert covers" (0.18.0 D-266)
	}
	failed := mm.mapPane.feed != nil && mm.mapPane.feed.AlertsFailed
	var said []string
	told := map[string]bool{}
	if here {
		for _, pa := range mm.mapPane.report.Alerts {
			if Relation(pa, mm.mapPane.inMissing[pa.Feature]) == "lies to one side" {
				continue // said below with the view's others, if it is in view
			}
			said, told[pa.Feature] = append(said, mm.alertSentence(*loc, pa, e)), true
		}
		switch {
		case len(said) > 0:
		case failed:
			said = append(said, alertsFailedText) // unasked, not none (0.18.0 D-266)
		default:
			said = append(said, "No alert on the map covers or comes near "+loc.Label+".")
		}
	}
	for _, a := range mm.alertsInView(v) {
		if !told[a.id] {
			said = append(said, mm.viewAlertSentence(*loc, a, e))
		}
	}
	switch {
	case len(said) == 0 && failed:
		said = append(said, alertsFailedText)
	case len(said) == 0:
		said = append(said, "No alerts in view.")
	case failed && !slices.Contains(said, alertsFailedText):
		said = append(said, alertsFailedText) // what is said is the station's own; the view's could not be asked
	}
	if most > 0 && len(said) > most {
		said = append(said[:most-1], "And "+strconv.Itoa(len(said)-most+1)+" more in view.")
	}
	return append(append(out, said...), layers...)
}

// mapLayerSentences are the layers that add a sentence to the description
// (0.19.0 FR-3.3, AX-C): the service area's circle (D-195) and the night (D-199);
// a layer added later adds its own here, said in every case the alerts'
// words return early from.
var mapLayerSentences = []func(MapModel, MapEnv) string{MapModel.zoneWords, MapModel.nightWords}

// layerWords are the sentences the layers drawn add, in order.
func (mm MapModel) layerWords(e MapEnv) []string {
	var out []string
	for _, say := range mapLayerSentences {
		if w := say(mm, e); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// viewHeading is the description's first line: the place and how it is now
// while it is in view, and the view's name when it is not.
func (mm MapModel) viewHeading(loc snapshot.Location, here bool, e MapEnv) string {
	if here {
		return mm.placeFacts(loc, e)
	}
	name := mm.viewName(e)
	return strings.ToUpper(name[:1]) + name[1:] + "."
}

// viewName is what the view is called: the namer's name for its centre and
// width; in the Propagation mode, away from every region, its centre's name
// (AX-1); else the region it is in.
func (mm MapModel) viewName(e MapEnv) string {
	size := mm.mapBodySize(e)
	if mm.mapHooks.MapAreaName != nil && mm.mapPane.m != nil {
		centre, _ := mm.mapPane.m.Centre()
		v := mm.viewBox(size)
		if name := mm.mapHooks.MapAreaName(centre, viewWidthKm(v, centre.Lat)); name != "" {
			return name
		}
	}
	if c, ok := mm.propCentreAt(); ok && mm.mapMode(e) == modePropagation {
		return mm.propCentreName(c) // the world's map: the region last drawn is not where it looks
	}
	if mm.mapPane.region.Name != "" {
		return mm.mapPane.region.Name
	}
	return "the map"
}

// viewAlert is an alert drawn in view: its id, its name and severity as the
// map has them, and its end.
type viewAlert struct {
	id, label string
	sev       tuimaps.Severity
	expires   time.Time
}

// alertsInView is every alert area drawn that meets the view, once each,
// the most severe first.
func (mm MapModel) alertsInView(v MapView) []viewAlert {
	seen := map[string]bool{}
	var out []viewAlert
	for id, o := range mm.mapPane.given {
		if !strings.HasPrefix(id, AlertLayer+"/") {
			continue
		}
		for _, f := range o.Features {
			if f.ID == "" || seen[f.ID] || !featureMeets(f, v) {
				continue
			}
			seen[f.ID] = true
			out = append(out, viewAlert{id: f.ID, label: f.Label, sev: f.Severity, expires: f.Expires})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].sev != out[j].sev {
			return out[i].sev > out[j].sev
		}
		if out[i].label != out[j].label {
			return out[i].label < out[j].label
		}
		return out[i].id < out[j].id
	})
	return out
}

// featureMeets reports whether a feature's outline's box meets the view.
func featureMeets(f tuimaps.Feature, v MapView) bool {
	w, s, e, n := 180.0, 90.0, -180.0, -90.0
	for _, ring := range f.Rings {
		for _, p := range ring {
			w, s, e, n = min(w, p.Lon), min(s, p.Lat), max(e, p.Lon), max(n, p.Lat)
		}
	}
	return w <= v.E && e >= v.W && s <= v.N && n >= v.S
}

// viewAlertSentence is an alert in view that neither covers the place nor
// comes near it: "<event> in effect for <areas> until <time>." (0.18.0 D-74).
func (mm MapModel) viewAlertSentence(loc snapshot.Location, a viewAlert, e MapEnv) string {
	event, areas, until := a.label, "", a.expires
	if own := mm.alertOnRecord(loc, a.id, e); own != nil {
		if own.Event != "" {
			event = own.Event
		}
		areas = areasInWords(own.AreaDesc)
		if !own.Expires.IsZero() {
			until = own.Expires
		}
	}
	if areas == "" {
		areas = "the area it covers"
	}
	s := event + " in effect for " + areas
	if !until.IsZero() {
		s += " until " + mm.untilWords(loc, until, e)
	}
	return s + "."
}

// placeFacts is the place's own weather, in words.
func (mm MapModel) placeFacts(loc snapshot.Location, e MapEnv) string {
	h := loc.Harmonized
	var now []string
	if h.Temp != nil {
		temp, unit := *h.Temp, "°C"
		if e.Opts.Units == render.UnitF {
			temp, unit = units.FahrenheitOf(temp), "°F"
		}
		now = append(now, strconv.Itoa(int(math.Round(temp)))+unit)
	}
	if h.Condition != "" {
		now = append(now, strings.ReplaceAll(strings.ToLower(h.Condition), "_", " "))
	}
	if len(now) == 0 {
		return loc.Label + "."
	}
	return loc.Label + " - Currently: " + strings.Join(now, ", ") + "." // 0.18.0 D-74: the place, then how it is now
}

// alertSentence is one alert against the place.
func (mm MapModel) alertSentence(loc snapshot.Location, pa tuimaps.PlaceAlert, e MapEnv) string {
	own := mm.alertOnRecord(loc, pa.Feature, e)
	event := pa.Label
	if own != nil && own.Event != "" {
		event = own.Event
	}
	var areas string
	if own != nil {
		areas = areasInWords(own.AreaDesc)
	}
	// 0.18.0 D-74: WHERE IT IS IN EFFECT, IN THE WORDS A LISTENER KNOWS - this area,
	// or the Weather Service's own names for the areas, nearby or not - and
	// never a distance and a bearing. The relation underneath is M1's.
	var s string
	switch Relation(pa, mm.mapPane.inMissing[pa.Feature]) {
	case "covers-missing":
		s = event + " in effect for this area; its outline could not be drawn"
	case "covers":
		s = event + " in effect for this area"
	case "stops short":
		if areas == "" {
			areas = "areas"
		}
		s = event + " in effect for nearby " + areas
	default:
		if areas == "" {
			areas = "the area it covers"
		}
		s = event + " in effect for " + areas
	}
	if own != nil && !own.Expires.IsZero() {
		s += " until " + mm.untilWords(loc, own.Expires, e)
	}
	return s + "."
}

// alertOnRecord is the alert as watchpost holds it, by id: among the selected
// place's, the station's other places', or the in-view ones the feed drew - its name, its areas and its end time.
func (mm MapModel) alertOnRecord(loc snapshot.Location, id string, e MapEnv) *snapshot.Alert {
	if a := alertByID(loc, id); a != nil {
		return a
	}
	if e.Pick.Snap != nil {
		for _, l := range e.Pick.Snap.Locations {
			if a := alertByID(l, id); a != nil {
				return a
			}
		}
	}
	return alertByID(snapshot.Location{Alerts: mm.mapPane.inView}, id)
}

// areaWords are the generic words of the Weather Service's area names, said
// in lower case: "San Diego County Coastal Areas" reads "San Diego County
// coastal areas".
var areaWords = map[string]bool{"Coastal": true, "Areas": true, "Area": true, "Beaches": true, "Waters": true,
	"Valleys": true, "Valley": true, "Mountains": true, "Inland": true, "Foothills": true, "Deserts": true, "Including": true}

// areasInWords is an alert's area description as the description says it
// (0.18.0 D-74): its first two places, joined by "and", their generic words in
// lower case.
func areasInWords(desc string) string {
	var places []string
	for _, p := range strings.Split(desc, ";") {
		if p = strings.TrimSpace(p); p != "" {
			places = append(places, p)
		}
		if len(places) == 2 {
			break
		}
	}
	for i, p := range places {
		words := strings.Fields(p)
		for j, w := range words {
			if areaWords[w] {
				words[j] = strings.ToLower(w)
			}
		}
		places[i] = strings.Join(words, " ")
	}
	return strings.Join(places, " and ")
}

// untilWords is a time as the place keeps it, with its day.
func (mm MapModel) untilWords(loc snapshot.Location, t time.Time, e MapEnv) string {
	if loc.TZ != "" { // no zone: the time as given
		if zone, err := zones.Location(loc.TZ); err == nil { // the memo, not a zoneinfo read a sentence (W14, P-8)
			t = t.In(zone)
		}
	}
	return e.Opts.Clock.Time(t) + " on " + t.Weekday().String()
}

// alertByID is the place's own alert with an id, if it has it.
func alertByID(loc snapshot.Location, id string) *snapshot.Alert {
	for i := range loc.Alerts {
		if loc.Alerts[i].ID == id {
			return &loc.Alerts[i]
		}
	}
	return nil
}
