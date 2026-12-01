package mapview

import (
	"time"

	tuimaps "github.com/branden-thompson/go-tuimaps"
)

// The night's roles on the map (go-tuiMaps P4): the night side's shade and
// its dotted edge, the terminator.
const (
	terminatorRole = tuimaps.TerminatorLine
	nightRole      = tuimaps.NightTint
)

// nightStep is how far the night drawn may lag the moment shown: the line
// moves about a quarter of a degree a minute.
const nightStep = 5 * time.Minute

// nightDetailKey is Day / night's key among the map's detail (0.19.0 D-199), and
// mapNightID its overlay's.
const (
	nightDetailKey = "night"
	mapNightID     = "map/night"
)

// mapNight is the night side and its edge at a moment (L-4.1 to L-4.3): no
// words of its own, the edge dotted at every depth - go-tuiMaps' own
// composition of the two, in its roles.
func mapNight(at time.Time) tuimaps.Overlay { return tuimaps.NightOverlay(mapNightID, at) }

// nightWanted is whether the night is drawn and for what moment (0.19.0 D-174,
// D-199): in the Propagation mode always once it has a snapshot, for the hour
// shown; in the weather modes while Day / night is on - Forecast mode's for
// the middle of its step, Radar mode's for the clock.
func (mm MapModel) nightWanted(e MapEnv) (time.Time, bool) {
	switch {
	case mm.inPropagation(e):
		return mm.propNightMoment(e), mm.mapPane.propSnap != nil
	case !mm.detailOn(nightDetailKey):
		return time.Time{}, false
	case mm.mapMode(e) == modeForecast:
		steps := mm.forecastSteps(e)
		if len(steps) == 0 {
			return e.Now().UTC().Truncate(nightStep), true
		}
		sp := steps[min(mm.mapPane.fcStep, len(steps)-1)].Span
		return sp.From.Add(sp.Until.Sub(sp.From) / 2).UTC().Truncate(nightStep), true
	}
	return e.Now().UTC().Truncate(nightStep), true
}

// setNight hands the library the night as wanted, or takes it off.
func (mm MapModel) setNight(e MapEnv) MapModel {
	if mm.mapPane.m == nil {
		return mm
	}
	var want []tuimaps.Overlay
	at, on := mm.nightWanted(e)
	if on {
		want = []tuimaps.Overlay{mapNight(at)}
	}
	mm.mapPane.nightGiven, _ = mm.reconcile(mm.mapPane.nightGiven, want, func(o tuimaps.Overlay, err error) {
		mm.problem("Day / night: "+o.ID+" not drawn - "+err.Error(), e) // ours to fix, never the listener's (0.18.0 D-124)
	})
	mm.mapPane.nightAt = at
	return mm
}

// FollowNight hands the night in again when the moment it is for has moved a
// step, or takes it off or on, while the map is shown.
func (mm MapModel) FollowNight(e MapEnv) MapModel {
	if e.Window != MapModalMap || mm.mapPane.m == nil {
		return mm
	}
	at, on := mm.nightWanted(e)
	if on == (len(mm.mapPane.nightGiven) > 0) && (!on || at.Equal(mm.mapPane.nightAt)) {
		return mm
	}
	return mm.setNight(e).renderMap(e)
}

// nightWords say the night on the map (0.19.0 FR-3.1, D-199): its shade and dotted
// edge - the edge alone in the Propagation mode, whose field the shade does
// not darken (AX-13) - and the moment they are for, by the window's clock
// as every other time in the words (AX-8); none where it is not drawn.
func (mm MapModel) nightWords(e MapEnv) string {
	if len(mm.mapPane.nightGiven) == 0 {
		return ""
	}
	at := mm.mapPane.nightAt.In(e.Now().Location())
	when := e.Opts.Clock.Time(at) + " " + at.Format("MST")
	if mm.mapMode(e) == modePropagation {
		return "The night side's edge is dotted, as at " + when + "."
	}
	return "The night side is shaded and its edge dotted, as at " + when + "."
}
