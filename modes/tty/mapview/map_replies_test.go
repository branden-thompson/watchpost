package mapview

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/platform/declset"
)

// TestEveryMapReplyIsTheMapWindows is the map's half of
// TestEveryWindowReplyIsRoutedBackToTheWindow (0.19.6 D-83): every unexported
// message the map's files declare is a reply its window is owed, so MapAnswers
// names it and the Router carries it back to Observer whichever surface is
// shown. A new one MapAnswers does not name fails here, as it is written.
func TestEveryMapReplyIsTheMapWindows(t *testing.T) {
	fset, files, err := declset.Tree(".")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, f := range files { // the tree's files, the map's read (P10-02)
		if !strings.HasPrefix(filepath.Base(fset.Position(f.Pos()).Filename), "map_") {
			continue
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, sp := range gd.Specs {
				ts, ok := sp.(*ast.TypeSpec)
				if !ok || !strings.HasSuffix(ts.Name.Name, "Msg") {
					continue
				}
				if ast.IsExported(ts.Name.Name) {
					t.Errorf("%s is an exported message of the map's: the map sends none in, so it is a reply, and unexported", ts.Name.Name)
					continue
				}
				found++
				if !MapAnswers(reflect.New(mapMsgType(t, ts.Name.Name)).Elem().Interface()) {
					t.Errorf("%s is a reply of the map's that MapAnswers does not name: the Router would deliver it to the console, which cannot read it", ts.Name.Name)
				}
			}
		}
	}
	if found < 10 { // the map's replies at 0.19.6 B8: 18
		t.Fatalf("the guard read %d of the map's replies: it is measuring nothing", found)
	}
}

// mapMsgType maps a declared name to its reflect.Type: Go cannot build a value
// from a name, so the names are listed, and one missing fails loudly.
func mapMsgType(t *testing.T, name string) reflect.Type {
	t.Helper()
	known := map[string]any{
		"mapWorkedMsg":      mapWorkedMsg{},
		"mapTickMsg":        mapTickMsg{},        // 0.18.0 W2.2: the map's clock is owed to its window, not a cadence
		"mapViewSettledMsg": mapViewSettledMsg{}, // 0.18.0 D-66: the view's settling asks its window's alerts
		"mapFeedMsg":        mapFeedMsg{},
		"mapRadarMsg":       mapRadarMsg{},
		"mapRadarAgainMsg":  mapRadarAgainMsg{}, // 0.18.0 D-204: the hours ahead owed are asked again by the map window
		"mapTempMsg":        mapTempMsg{},       // W10
		"forecastTickMsg":   forecastTickMsg{},  // 0.18.0 D-94: Forecast mode's playback is owed to the map window
		"mapClearedMsg":     mapClearedMsg{},
		"mapReleaseMsg":     mapReleaseMsg{},  // 0.18.0 D-221: the map's release is owed to its window, whichever surface is shown
		"propUpdatedMsg":    propUpdatedMsg{}, // 0.19.0 W4.1: the Propagation mode's update is owed to the map window
		"propTickMsg":       propTickMsg{},    // and its refresh tick
		"propChartMsg":      propChartMsg{},   // 0.19.0 W5.1: the chart's answers, owed to the map and its chart window
		"propReachMsg":      propReachMsg{},   // 0.19.0 W5.2: the frequency's reach, owed to the map
		"propFoundMsg":      propFoundMsg{},   // 0.19.0 FR-1.10: a find's answer, owed to the map and its finder
		"propAheadMsg":      propAheadMsg{},   // 0.19.0 W5.4: the hour ahead, owed to the map
		"propCentreMsg":     propCentreMsg{},  // 0.19.0 W5.4: the centre's answer, owed to the map
		"mapPanicMsg":       mapPanicMsg{},    // QA-11: a map command stopped a panic, and its window is marked failed
	}
	v, ok := known[name]
	if !ok {
		t.Fatalf("%s is declared but this guard cannot build one: add it here", name)
	}
	return reflect.TypeOf(v)
}
