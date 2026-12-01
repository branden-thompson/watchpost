package mapview

import (
	"slices"
	"testing"
)

// A LAYER'S NOTES SHOW WHILE THAT LAYER IS ON (0.18.0 UAT-2 U2-52, D-203): Air
// quality, UV, Rain and Waves each turn Temperature and Feels like off, so
// each layer's notes go with it, and temperature's with temperature.
func TestALayersNotesShowWhileItIsOn(t *testing.T) {
	d := mapHost(t, hostConfig{MapLayers: []MapLayer{
		{Key: AirLayer, Label: "Air quality", On: true}, {Key: UVLayer, Label: "UV", On: false},
		{Key: TemperatureLayer, Label: "Temperature", On: false}, {Key: FeelsLayer, Label: "Feels like", On: false}, {Key: RadarLayer, Label: "Radar", On: true}}}) // Radar mode: temperature is the listener's alone (0.18.0 D-103)
	d.mapModel.mapPane.temp.Notes = []string{"temperature's note"}
	d.mapModel.mapPane.temp.LayerNotes = map[string][]string{AirLayer: {"air's note"}, UVLayer: {"uv's note"}}
	got := d.mapModel.mapNotesNow(d.mapEnv())
	if !slices.Contains(got, "air's note") {
		t.Errorf("Air quality is on and its note is not shown: %v", got)
	}
	if slices.Contains(got, "uv's note") || slices.Contains(got, "temperature's note") {
		t.Errorf("a layer that is off has its note shown: %v", got)
	}
}
