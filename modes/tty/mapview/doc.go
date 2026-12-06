// Package mapview is the map window: the Observer's map and the
// Broadcaster's on g, centred on the station, with their modes (Radar,
// Forecast, Propagation), layers, Settings rows and the Overlays menu (0.18.0,
// 0.19.0; 0.19.6 D-25, design MS-1 to MS-7).
//
// The Dashboard in modes/tty holds the map's model, Model, as a field and
// calls it through the entry points map_api.go and map_model.go declare. It
// lends a Env, what the map reads of its host, and does what the Want
// the map hands back asks: a window opened or closed, a Settings state, a
// save, a step after. The map imports nothing of the Dashboard's, which the
// compiler holds, since modes/tty imports it; app reaches it through Hooks
// (map_hooks.go), the map's way to its data. Like every package under
// modes/tty it imports no domain (make lint-imports). What it draws as the
// surfaces do is the kit's, internal/frame; the 0.18.0 D-147 controls its Overlays
// menu shares with Settings are internal/controls'.
//
// Under the map, one row is the legend, by mode, and map_scrub.go's scrubRows
// picks it: Radar's, radarLegendRow (map_radar.go); Forecast's, tempLegendRow
// (map_temp.go), which keys UV, air quality, feels-like and wind as well as
// temperature; rain's, rainRow (map_radar.go), in radar's colours; and the
// Propagation mode's, propLegendRows (map_prop_draw.go), its bands over their
// MHz. A key is added to the legend in its mode's row. Below the legend are
// the layers' notes, the picture's status, the timeline with the controls
// beside it, the region keys and the chips.
//
// The Overlays menu ([O]; map_boxes.go's overlayRows) has two sections:
// OVERLAYS, the tints and the Propagation mode's row, then Data Points,
// Hazards and Alert Areas, each its switch over its boxes; and MAP DETAIL, the
// detail preset over its switches.
//
// The files, by what they own. TestEveryFileIsInItsPackagesMap holds every
// non-test file in this package to a row.
//
//	`map_api.go`, `map_model.go`               what the root calls the map by: the model, its Env and Want, the entry points
//	`map_memo.go`                              the map's part of the window memo's key
//	`map_hooks.go`                             the hooks app fills, the map's way to its data
//	`map_pane.go`, `map_parts.go`              the map window's pane and the parts it draws one way in every mode
//	`map_boxes.go`                             what sits over the map: the Description box, the controls, the Overlays menu, the title
//	`map_feed.go`                              the map's feed: each lane asked for, the lanes merged, what landed drawn
//	`map_scrub.go`                             the rows under the map: the legend, the notes, the timeline, the region keys, the chips
//	`map_radar.go`, `map_playback.go`          the radar's loop and its legend, and the playback speed
//	`map_temp.go`                              the temperature and Forecast mode's fields, and their legend
//	`map_describe.go`, `map_layer_words.go`    the map's words: the description, a sentence a layer
//	`map_night.go`                             the night's shade over the map and its edge, the terminator
//	`map_zone.go`                              the station's marks: its service area and the tower
//	`map_depth.go`                             the map's colour depth
//	`map_role.go`                              whose place each UI mode's map is on: the listener's or the station's
//	`map_choices.go`, `map_prefs.go`,          the map's Settings: the choices and the file's words they come from,
//	`map_settings.go`, `map_rows.go`           the Maps tab's rows, the size floor, the rows the map names
//	`map_prop*`                                the Propagation mode: its field, chart, words, finder, frequency's reach and acknowledgement
//	`map_work.go`, `map_timing.go`             the map's commands and its clock, and its half of the timing instrument
//	`map_framelog.go`                          the frame recorder
package mapview
