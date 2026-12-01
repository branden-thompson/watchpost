package mapview

// map_window_test.go — 0.18.0 W1.1, W1.3, W2.1, W2.2: the map window opens on
// its key, draws in Update, and never calls the library from View.

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/declset"
)

// settleMap runs the map's work as Bubble Tea would - each Work command's
// message fed back through Update - until nothing more is pending.
func settleMap(t testing.TB, d host) host {
	t.Helper()
	for range 50 {
		cmd := d.mapModel.mapWorkCmd(d.mapEnv())
		if cmd == nil {
			return d
		}
		m, _ := d.Update(cmd())
		d = m
	}
	t.Fatal("the map's work never settled")
	return d
}

// TestNoSelectionIsAStatedState is 0.18.0 W1.3 (FR-1.3): before the first snapshot
// there is no selection, and the window says so rather than drawing a blank
// or a guess; no map is built for it.
func TestNoSelectionIsAStatedState(t *testing.T) {
	built := 0
	d, err := newHost(hostConfig{Version: "t", Map: &Hooks{NewMap: func(size tuimaps.Size) (*tuimaps.Map, error) { built++; return ttytest.EmbeddedMap(size) }}})
	if err != nil {
		t.Fatal(err)
	}
	d, _ = d.Update(tea.WindowSizeMsg{Width: 133, Height: 44})
	d, _ = pressKey(d, "g")
	out := ttytest.StripANSI(strings.Join(d.modalLines(), "\n"))
	if !strings.Contains(out, noSelectionText) {
		t.Errorf("with no selection the window does not say so:\n%s", out)
	}
	if built != 0 {
		t.Errorf("a map was built %d times with nothing to centre it on", built)
	}
}

// TestTheMapIsDrawnInUpdate is 0.18.0 W2.1 and W2.2 (D-41, FR-8.4, C-7): the map is
// rendered in Update and its lines stored on the model; its drawing entry
// points, what the Dashboard's frame calls (0.19.6 D-83), only print them,
// calling the library not at all; Work runs as a command and what it lands is
// drawn by the Update its message reaches. That the frame reaches the map
// through these alone is TestTheFrameReachesTheMapOnlyThroughItsDrawing's.
func TestTheMapIsDrawnInUpdate(t *testing.T) {
	d := mapHost(t, hostConfig{})
	d, _ = pressKey(d, "g")
	if len(d.mapModel.mapPane.lines) == 0 {
		t.Fatal("opening the window drew nothing into the pane")
	}
	calls := &[]string{}
	d.mapModel.mapPane.calls = calls
	e := d.mapEnv()
	_, _, _, _, _ = d.mapModel.Lines(MapModalMap, e.Opts, e), d.mapModel.Title(e), d.mapModel.BadgeWords(e), d.mapModel.WindowLines(e), d.mapModel.MemoKey(e)
	if len(*calls) != 0 {
		t.Errorf("the map's drawing called the library: %v", *calls)
	}
	before := strings.Join(d.mapModel.mapPane.lines, "\n")
	d = settleMap(t, d)
	if len(*calls) == 0 {
		t.Fatal("settling called nothing, so this proves nothing")
	}
	for _, c := range *calls {
		if c == "Work" {
			continue
		}
		if !strings.HasPrefix(c, "Render") && c != "Pending" && c != "NextCall" && c != "Warnings" && c != "Report" && c != "Units" && c != "ColourDepth" && c != "ReduceMotion" && c != "Legend" { // the Settings' hints each frame, as the units (0.19.0 D-207, D-360)
			t.Errorf("an unexpected library call: %s", c)
		}
	}
	after := strings.Join(d.mapModel.mapPane.lines, "\n")
	if after == before {
		t.Error("the tiles work landed were never drawn")
	}
	if !strings.ContainsFunc(ttytest.StripANSI(strings.Join(d.modalLines(), "\n")), func(r rune) bool { return r > 0x2800 && r <= 0x28ff }) {
		t.Error("the window prints no braille after the map settled")
	}
	if d.mapModel.mapPane.changed == 0 {
		t.Error("the pane did not store the counter its lines were drawn at")
	}
}

// TestTheMapIsCentredOnTheSelection is the first half of 0.18.0 W1.2 (FR-1.2): the
// window opens on the selected place.
func TestTheMapIsCentredOnTheSelection(t *testing.T) {
	d := mapHost(t, hostConfig{})
	d, _ = pressKey(d, "g")
	at, _ := d.mapModel.mapPane.m.Centre()
	if absf(at.Lat-33.2) > 0.01 || absf(at.Lon+117.38) > 0.01 {
		t.Errorf("the map opened at %+v, want Oceanside, CA", at)
	}
}

func absf(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// TestTheMapReleasesOnClose is 0.18.0 W2.6 in part (FR-8.2): the map is closed with
// the window's owner, and a closed pane builds again on the next open.
func TestTheMapReleasesOnClose(t *testing.T) {
	d := mapHost(t, hostConfig{})
	d, _ = pressKey(d, "g")
	m := d.mapModel.mapPane.m
	d.mapModel.Release()
	if _, err := m.Render(tuimaps.Size{Cols: 10, Rows: 5}, time.Time{}); err == nil {
		t.Error("the map still renders after the pane was closed")
	}
}

// TestMapTestsReachNoSocket is 0.18.0 W0.2's check on the map packages: no map test
// opens a listener or dials. They draw from the embedded
// tiles and answer requests in memory; net/http is allowed for the
// RoundTripper type alone, never its default client or transport.
func TestMapTestsReachNoSocket(t *testing.T) {
	all, err := declset.TestPaths(".") // the whole modes/tty tree (0.19.6 TG-2)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range all {
		if strings.HasPrefix(filepath.Base(p), "map_") {
			names = append(names, p)
		}
	}
	if len(names) < 72 { // the map's test files at 0.19.6 B0: 72
		t.Fatalf("%d map test files found; fewer than the 72 this rule was fixed on, so it proves less than it did", len(names))
	}
	for _, name := range names {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if path == "net" || path == "net/http/httptest" {
				t.Errorf("%s imports %s: a map test reaches no socket", name, path)
			}
		}
		for _, reach := range []string{"http." + "DefaultTransport", "http." + "DefaultClient", "http." + "Get(", "http." + "ListenAndServe"} {
			if strings.Contains(string(src), reach) {
				t.Errorf("%s uses %s: a map test reaches no socket", name, reach)
			}
		}
	}
}
