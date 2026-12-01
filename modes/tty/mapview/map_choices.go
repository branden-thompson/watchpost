package mapview

// map_choices.go — the map's Settings (0.18.0 onward): the choices the model
// holds and the file's words they are read from (0.19.6 design MS-4, MS-6).

import (
	"time"

	ionomaps "github.com/branden-thompson/go-ionomaps"
	tuimaps "github.com/branden-thompson/go-tuimaps"
)

// MapWords are the map's Settings as the file has them (0.19.6 design MS-6):
// the words the map is built from (NewMapModel) and gives back for the save
// (MapModel.Saved), with the Propagation acknowledgement's wording last seen.
type MapWords struct {
	Maps           string          // "on" (the default) or "off"
	Description    string          // "with" (the default), "instead" or "off"
	Scale          string          // the scale the map opens at: "state" (the default), "county" or "region"
	NearbyKm       int             // the nearby distance; 0 is the default
	Layers         map[string]bool // the layers switched from their defaults, by key
	Detail         map[string]bool // the map's detail switched from its defaults, by key (0.18.0 D-65)
	DetailLevel    string          // "essential", "weather" (the default), "standard" or "full" (0.18.0 D-67)
	RadarSource    string          // "iem", or MRMS by default (0.18.0 D-83)
	RadarAhead     int             // the radar loop's hours ahead (0.18.0 D-114)
	QuakeFeed      string          // the quakes drawn, USGS's feed by its name (0.18.0 D-122)
	TempSource     string          // "open-meteo", or NDFD by default (0.18.0 D-93, D-190)
	RainDetail     string          // "full", or coarse by default (0.18.0 D-192)
	UVCities       int             // UV's EPA cities: 8, 24 or 48; anything else is 24 (0.18.0 D-202)
	PropRadius     int             // the Propagation mode's near-vertical radius, km: 200, 400 or 600; anything else is 400 (0.19.0 D-100)
	PropNoise      string          // the reference circuit's noise; anything not offered is residential (0.19.0 D-187)
	PropRefresh    string          // empty or "hourly", "every-10-min" or "on-demand" (0.19.0 D-120, D-332)
	PropNoReadings string          // "corrected" by the typical offset while no readings are held, or GloTEC as is (0.19.0 D-105)
	PropStations   string          // "none" for no GIRO, or GIRO asked (0.19.0 D-214)
	ColourDepth    string          // "truecolor", "256", "16", "none", or Automatic (0.19.0 D-207)
	PlaybackMs     int             // the playback speed, ms a frame; 0 is the default, 500 (0.19.0 D-361)
	PropagationAck int             // the acknowledgement's wording last seen (0.19.0 A-9, W2.5)
}

// mapChoices are the map's Settings (0.18.0 onward). The Maps tab's scale the
// map opens at, its nearby distance and its layer and detail choices as
// comparable words (0.18.0 batch 9) are among them.
type mapChoices struct {
	mapsOff         bool        // the Setting; g says so and builds nothing (0.18.0 W1.8)
	mapDesc         mapDescMode // the description with the picture, instead of it, or off (0.18.0 W1.10)
	mapScale        mapScaleMode
	mapNearbyKm     int
	mapLayerChoice  string
	mapDetailChoice string         // the map's detail choices as one comparable word (0.18.0 D-65)
	mapDetailLevel  tuimaps.Detail // how much of the basemap is drawn (0.18.0 D-67, go-tuiMaps D-82)
	mapRadarIEM     bool           // IEM for the lower 48's radar, else MRMS (0.18.0 D-83)
	mapTempNDFD     bool           // NDFD for the map's temperature, both modes, else Open-Meteo (0.18.0 D-93, D-190)
	mapRainFull     bool           // Open-Meteo's full density for the rain past NDFD's reach (0.18.0 D-192)
	mapUVCities     int            // how many cities UV asks EPA for: 8, 24 or 48 (0.18.0 D-202)
	mapPropRadiusKm int            // the Propagation mode's near-vertical radius: 200, 400 or 600 km (0.19.0 D-100)
	mapPropNoise    ionomaps.Noise // the reference circuit's noise environment (0.19.0 D-187)
	mapPropRefresh  propRefresh    // how often an open mode asks again (0.19.0 D-120)
	mapPropCorrect  bool           // GloTEC corrected by the typical offset while no readings are held (0.19.0 D-105)
	mapPropNoGIRO   bool           // GIRO not asked: NOAA's and the climatology's field alone (0.19.0 D-214)
	mapDepth        mapDepth       // the map's colour depth (0.19.0 D-207)
	mapPlayback     time.Duration  // how long each frame of the map's playback shows (0.19.0 D-361)
	mapRadarAhead   int            // the radar loop's hours ahead: 1, 3, 6 or 12 (0.18.0 D-114)
	mapQuakeFeed    string         // the quakes drawn: USGS's feed by its name (0.18.0 D-122)
}

// mapChoicesOf reads the map's Settings from the file's words; a word the
// file does not offer is the Setting's default.
func mapChoicesOf(w MapWords) mapChoices {
	return mapChoices{
		mapsOff:         w.Maps == "off",
		mapDesc:         mapDescByKey(w.Description),
		mapScale:        mapScaleByKey(w.Scale),
		mapNearbyKm:     mapNearbyByKm(w.NearbyKm),
		mapLayerChoice:  layerChoiceKey(w.Layers),
		mapDetailChoice: layerChoiceKey(w.Detail),
		mapDetailLevel:  detailLevelByKey(w.DetailLevel),
		mapRadarIEM:     w.RadarSource == "iem",
		mapTempNDFD:     w.TempSource != tempSourceOpenMeteo,
		mapRainFull:     w.RainDetail == rainDetailFull,
		mapUVCities:     UVCitiesByCount(w.UVCities),
		mapPropRadiusKm: propRadiusByKm(w.PropRadius),
		mapPropNoise:    propNoiseByKey(w.PropNoise),
		mapPropRefresh:  propRefreshByKey(w.PropRefresh),
		mapPropCorrect:  w.PropNoReadings == noReadingsCorrected,
		mapPropNoGIRO:   w.PropStations == noStationsKey,
		mapDepth:        mapDepthByKey(w.ColourDepth),
		mapPlayback:     playbackByKey(w.PlaybackMs),
		mapRadarAhead:   radarAheadByHours(w.RadarAhead),
		mapQuakeFeed:    quakeFeedByKey(w.QuakeFeed),
	}
}
