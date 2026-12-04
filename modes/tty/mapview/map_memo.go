package mapview

// map_memo.go — the map's part of the window memo's key (0.19.6 design MS-2):
// what the map draws that moves, as one comparable value the Dashboard's
// modalKey holds.

import (
	"strings"

	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/platform/geo"
	"github.com/branden-thompson/watchpost/platform/term"
)

// Key is the map's part of the window memo's key (0.19.6 design MS-2): a
// comparable value holding what a map window draws that moves, the Settings
// it draws among them, and each map window's own. The Settings window redraws
// by Setup's own generation (setupGen, modes/tty/memo.go), so a map Setting
// joins Key only when a map window draws it.
type Key struct {
	mapsOff bool // the map's Settings, drawn by Settings and by the map window
	mapDesc mapDescMode
	// The Maps tab's others and the estimate: Settings draws
	// them, and the map window draws the warning.
	mapScale      mapScaleMode
	mapNearby     int
	mapLayers     string
	mapCost       MapCost
	mapDetail     string
	mapLevel      string // the detail level (0.18.0 D-67)
	mapPropRadius int    // the near-vertical radius the block says (0.19.0 D-100)
	// The boxes over the map (UAT-1): which are open, the menu's cursor and
	// the key blinking in the controls.
	mapAlerts, mapMenu bool
	mapMenuAt          int // position: a row of the menu, whose rows mapLayers, mapDetail, mapLevel and the mode carry (#12)
	mapFlash           term.Action
	mapEdge            geo.Direction // the edge's chip (0.18.0 D-81): which side, and whether it shows
	mapEdgeOn          bool
	mapRadarSource     string // the radar's chip and its line (W8, 0.18.0 D-83)
	mapTemp            string // the temperature and Forecast mode: the source, notes, refusal, step, high or low, playback and timeline (W10)
	mapRadarLine       string
	mapRadarTimeline   string
	mapTitle           string // what is in view, in the window's title (0.18.0 D-64)

	// THE MAP'S DRAW, by generation, and why it could not draw (0.18.0 W2.1).
	// The lines are drawn in Update and raise the generation each time, so the
	// key moves with every frame the library gave (0.14.0 F-30's rule, 0.18.0 D-45).
	mapGen                        uint64
	mapFailed                     string
	mapOffline                    bool           // the status line's offline note
	mapStatus                     tuimaps.Status // and whether the picture is whole
	mapPending                    bool           // and whether it is still loading
	mapOutside                    string         // the place in no region, which the window states instead
	mapProp                       bool           // the Propagation mode
	mapPropSay                    string         // its status, as said
	mapPropLyr                    int            // its layer
	propChart                     propChartKey   // the chart window's answers (0.19.0 D-176)
	freqQuery                     string         // the frequency entry as typed, why it was not taken, and the frequency held (0.19.0 D-178)
	findQuery, findErr, findLabel string         // the place finder's: what is typed, why none was found, the place marked (0.19.0 FR-1.10)
	findBusy                      bool
	freqErr                       string
	freqHeld                      float64
	chartRow                      int    // and the row its typical day is drawn for; position: a row of the chart's fixed targets (#12)
	mapNotes                      string // the feed's notes, printed under the map
	mapLegend                     bool   // the legend over the map
}

// MemoKey is the map's part of the window memo's key for the window open on
// top (e.Window): its Settings, and for each of its windows everything that
// window draws that moves; with no map window open, the Settings alone.
func (mm Model) MemoKey(e Env) Key {
	k := Key{
		mapsOff: mm.mapsOff, mapDesc: mm.mapDesc,
		mapScale: mm.mapScale, mapNearby: mm.mapNearbyKm, mapPropRadius: mm.propRadiusKm(e), mapLayers: mm.mapLayerChoice, mapCost: mm.mapCost, mapDetail: mm.mapDetailChoice, mapLevel: mm.mapDetailLevel.String(),
	}
	switch e.Window {
	case WindowPropChart:
		k.propChart, k.chartRow, k.mapGen = mm.mapPane.propChart.key, mm.mapPane.propChartRow, mm.mapPane.gen
		k.freqHeld = mm.mapPane.propFreqMHz
	case WindowPropFreq:
		k.freqQuery, k.freqErr, k.freqHeld = mm.mapPane.propFreqQuery, mm.mapPane.propFreqErr, mm.mapPane.propFreqMHz
	case WindowPropFind:
		k.findQuery, k.findErr, k.findBusy = mm.mapPane.propFindQuery, mm.mapPane.propFindErr, mm.mapPane.propFindBusy
		if f := mm.mapPane.propFound; f != nil {
			k.findLabel = f.Label
		}
	case WindowMap:
		k.mapGen, k.mapFailed = mm.mapPane.gen, mm.mapPane.failed
		k.mapOffline, k.mapStatus, k.mapPending = mm.mapPane.offline, mm.mapPane.status, mm.mapPane.pending
		k.mapOutside, k.mapNotes, k.mapProp = mm.mapPane.outside, strings.Join(mm.mapPane.notes, "\n"), mm.mapPane.prop
		k.mapPropSay, k.mapPropLyr = mm.propStatusWords(e), mm.mapPane.propLayer // the words carry the age, to the minute, and STALE past the hour (0.19.0 D-166, FR-5.1)
		k.mapLegend = mm.mapPane.modeChip
		k.mapAlerts, k.mapMenu, k.mapMenuAt, k.mapFlash = mm.mapPane.alertsOn, mm.mapPane.menuOn, mm.mapPane.menuAt, mm.mapPane.flash
		k.mapEdge, k.mapEdgeOn = mm.mapPane.edge, mm.mapPane.edgeShown
		k.mapRadarSource, k.mapRadarLine = mm.mapPane.radarSource+"|"+mm.mapPane.radarAhead, mm.mapPane.radarLine
		k.mapRadarTimeline = strings.Join(mm.mapPane.radarTimeline, "\n") + "\n" + mm.mapPane.radarBadgeTime
		k.mapTitle = mm.mapPane.title
		k.mapTemp = mm.tempMemoKey(e)
	}
	return k
}
