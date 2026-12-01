package tty

// dashboard_choices.go — the Settings the model is built with (0.19.5 D-14,
// A-16): the UI's and the radio's, each a struct embedded in Dashboard, so its
// fields read as the model's own, and each built from the Config by one keyed
// literal, one field per line; and the map's words, handed to the map's model
// (map_choices.go). A new Setting lands in its group's struct and its builder.

import (
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
	"github.com/branden-thompson/watchpost/platform/render"
)

// mapWordsOf is the map's Settings as the Config has them, for the map to
// read; a word the file does not offer is the Setting's default there.
func mapWordsOf(cfg Config) mapview.MapWords {
	return mapview.MapWords{
		Maps:           cfg.Maps,
		Description:    cfg.MapDescription,
		Scale:          cfg.MapScale,
		NearbyKm:       cfg.MapNearbyKm,
		Layers:         cfg.MapLayerChoice,
		Detail:         cfg.MapDetailChoice,
		DetailLevel:    cfg.MapDetailLevel,
		RadarSource:    cfg.MapRadarSource,
		TempSource:     cfg.MapTempSource,
		RainDetail:     cfg.MapRainDetail,
		UVCities:       cfg.MapUVCities,
		PropRadius:     cfg.MapPropRadius,
		PropNoise:      cfg.MapPropNoise,
		PropRefresh:    cfg.MapPropRefresh,
		PropNoReadings: cfg.MapPropNoReadings,
		PropStations:   cfg.MapPropStations,
		ColourDepth:    cfg.MapColourDepth,
		PlaybackMs:     cfg.MapPlaybackMs,
		RadarAhead:     cfg.MapRadarAhead,
		QuakeFeed:      cfg.MapQuakeFeed,
		PropagationAck: cfg.PropagationAck,
	}
}

// uiChoices are the display Settings both surfaces share.
type uiChoices struct {
	units        render.Units
	clockFmt     render.Clock // how times of day are written (render/clock.go); `clock()` is the wall clock
	reduceMotion bool         // nothing moves on its own clock (D-360)
}

// uiChoicesOf reads the display Settings from the Config.
func uiChoicesOf(cfg Config) uiChoices {
	return uiChoices{
		units:        render.UnitsByKey(cfg.Units),
		clockFmt:     render.ClockByKey(cfg.Clock),
		reduceMotion: cfg.ReduceMotion,
	}
}

// radioChoices are the radio's Settings: the correspondent, and the player's
// controls, which the radio panel sets.
type radioChoices struct {
	radioVoice  string     // the chosen correspondent (chip label)
	radioVolume int        // 0-100 (D-19); [+]/[-] step 5, bar cells step at the 10s (UAT 41)
	radioRepeat RepeatMode // [r] Off | One | Watchlist (UAT 93)
	radioMode   RadioMode  // [m] Synth | Nearest Relay (UAT 97)
	radioViz    bool
}

// radioChoicesOf reads the radio's Settings from the Config; the player's
// controls open at their defaults, the volume at 55.
func radioChoicesOf(cfg Config) radioChoices {
	return radioChoices{
		radioVoice:  cfg.Voice,
		radioVolume: 55,
	}
}
