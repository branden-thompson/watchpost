package mapview

// map_settings_test.go — 0.18.0 W1.5, W1.6, W1.8, W1.10: the map's Settings
// rows, what they change, and what the window shows at every size.

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// TestTheConfigWordsOpenTheWindowAsChosen is 0.18.0 W1.10's round trip: what the file
// says is what the window opens with.
func TestTheConfigWordsOpenTheWindowAsChosen(t *testing.T) {
	d := mapHost(t, hostConfig{Maps: "off", MapDescription: "off"})
	if !d.mapModel.mapsOff || d.mapModel.mapDesc != mapDescOff {
		t.Errorf("maps off and description off in the file opened as %v, %v", d.mapModel.mapsOff, d.mapModel.mapDesc)
	}
	if d := mapHost(t, hostConfig{}); d.mapModel.mapsOff || d.mapModel.mapDesc != mapDescWith {
		t.Errorf("an empty file opened as maps off %v, description %v; want on, with the picture", d.mapModel.mapsOff, d.mapModel.mapDesc)
	}
}

// TestMapsOffSaysSoAndBuildsNothing is 0.18.0 W1.8 (FR-1.6, NFR-3): with maps off, g
// says so in one line and no map is built.
func TestMapsOffSaysSoAndBuildsNothing(t *testing.T) {
	built := 0
	d := mapHost(t, hostConfig{Maps: "off", Map: &Hooks{NewMap: func(size tuimaps.Size) (*tuimaps.Map, error) { built++; return ttytest.EmbeddedMap(size) }}})
	d, _ = pressKey(d, "g")
	out := windowText(d)
	if !strings.Contains(out, "Maps are off. Turn them on in Settings (s), on the Maps tab.") { // the switch's tab (0.18.0 D-262)
		t.Errorf("with maps off the window does not say so, and where to turn them on:\n%s", out)
	}
	if built != 0 {
		t.Errorf("a map was built %d times with maps off", built)
	}
}

// TestTheDescriptionComesFirstWithThePicture is 0.18.0 W1.6 (D-55) as D-63 and D-87
// keep it: with the description's mode "with the picture", the description
// is in the Description box on the window's first rows once A opens it, the
// map around it; "instead" shows no braille; "off" shows no description.
func TestTheDescriptionComesFirstWithThePicture(t *testing.T) {
	for _, c := range []struct {
		mode           string
		words, braille bool
	}{{"", true, true}, {"instead", true, false}, {"off", false, true}} {
		t.Run("mode "+c.mode, func(t *testing.T) {
			d := mapHost(t, hostConfig{MapDescription: c.mode, Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)}})
			d, _ = pressKey(d, "g")
			d = feedAndSettle(t, d)
			if c.mode == "" {
				d = pressCode(d, 'A', "A") // 0.18.0 D-87: the box waits for A
			}
			body := d.mapModel.mapBodyLines(d.mapEnv())
			text := ttytest.StripANSI(strings.Join(body, "\n"))
			words := strings.Index(text, "Oceanside, CA - Currently:")
			braille := strings.IndexFunc(text, func(r rune) bool { return r > 0x2800 && r <= 0x28ff })
			if (words >= 0) != c.words || (braille >= 0) != c.braille {
				t.Fatalf("words %v, braille %v; want %v, %v:\n%s", words >= 0, braille >= 0, c.words, c.braille, text)
			}
			if row := strings.Count(text[:max(words, 0)], "\n"); c.words && c.braille && row > 2 {
				t.Errorf("the description starts on row %d, not the window's first rows", row)
			}
		})
	}
}

// TestBelowTheFloorTheNoticeCarriesTheDescription is 0.18.0 W1.5 (FR-1.4): a map
// body under 69x12 is never drawn; the window names the size it needs and
// has, and carries the description.
func TestBelowTheFloorTheNoticeCarriesTheDescription(t *testing.T) {
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)}})
	m, _ := d.Update(tea.WindowSizeMsg{Width: 70, Height: 22})
	d = m
	calls := &[]string{}
	d.mapModel.mapPane.calls = calls
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	text := ttytest.StripANSI(strings.Join(d.mapModel.mapBodyLines(d.mapEnv()), "\n"))
	if !strings.Contains(text, "69 × 12") || !strings.Contains(text, "Wind Warning") {
		t.Errorf("below the floor the window says:\n%s", text)
	}
	if strings.IndexFunc(text, func(r rune) bool { return r > 0x2800 && r <= 0x28ff }) >= 0 {
		t.Error("a map smaller than the floor was drawn")
	}
	for _, c := range *calls {
		if c == "Render" {
			t.Fatal("a map under the floor was rendered, to be thrown away")
		}
	}
}

// TestTheMapDrawsAtTheDocumentedFloor is 0.18.0 W1.5 against the app's own floor:
// at 80x24 a 69x12 map fits, the description off and on (scrolling then).
func TestTheMapDrawsAtTheDocumentedFloor(t *testing.T) {
	for _, mode := range []string{"off", "with"} {
		d := mapHost(t, hostConfig{MapDescription: mode, Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)}})
		m, _ := d.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		d = m
		d, _ = pressKey(d, "g")
		d = feedAndSettle(t, d)
		if !d.mapModel.mapFits(d.mapEnv()) {
			t.Errorf("description %s: at 80x24 the map is %+v, under the floor", mode, d.mapModel.mapBodySize(d.mapEnv()))
		}
		text := ttytest.StripANSI(strings.Join(d.mapModel.mapBodyLines(d.mapEnv()), "\n"))
		if strings.IndexFunc(text, func(r rune) bool { return r > 0x2800 && r <= 0x28ff }) < 0 {
			t.Errorf("description %s: no map at 80x24:\n%s", mode, text)
		}
	}
}

// TestEverySizeShowsAStatedStateAndNeverOverflows is 0.18.0 W1.5 and W1.6's sweep
// (FR-1.4, FR-1.9): from 20x10 to 200x80 every frame is a map at least 69x12
// or words; that no line of the frame is wider than the terminal is
// TestTheMapFrameNeverOverflows's (0.19.6 D-22).
func TestEverySizeShowsAStatedStateAndNeverOverflows(t *testing.T) {
	d := mapHost(t, hostConfig{Map: &Hooks{MapFeed: boxFeed(-117.6, -117.1, false)}})
	d, _ = pressKey(d, "g")
	d = feedAndSettle(t, d)
	for w := 20; w <= 200; w += 9 {
		for h := 10; h <= 80; h += 7 {
			m, _ := d.Update(tea.WindowSizeMsg{Width: w, Height: h})
			sized := m
			body := ttytest.StripANSI(strings.Join(sized.mapModel.mapBodyLines(sized.mapEnv()), "\n"))
			if strings.TrimSpace(body) == "" {
				t.Fatalf("%dx%d: the window body is empty", w, h)
			}
			hasMap := strings.IndexFunc(body, func(r rune) bool { return r > 0x2800 && r <= 0x28ff }) >= 0
			if hasMap && (sized.mapModel.mapBodySize(sized.mapEnv()).Cols < mapMinBody.Cols || sized.mapModel.mapBodySize(sized.mapEnv()).Rows < mapMinBody.Rows) {
				t.Errorf("%dx%d: a %+v map was drawn under the floor", w, h, sized.mapModel.mapBodySize(sized.mapEnv()))
			}
			if !hasMap && !strings.ContainsAny(body, "abcdefghijklmnopqrstuvwxyz") {
				t.Errorf("%dx%d: no map and no words", w, h)
			}
		}
	}
}

// TestEveryJoinedErrorIsCountedOnce: errors joined within joins are each one
// failure, in order.
func TestEveryJoinedErrorIsCountedOnce(t *testing.T) {
	a, b, c := errors.New("a"), errors.New("b"), errors.New("c")
	got := leafErrors(errors.Join(a, errors.Join(b, nil, c)))
	if len(got) != 3 || got[0] != a || got[1] != b || got[2] != c {
		t.Errorf("leafErrors gave %v; want a, b, c", got)
	}
	if leafErrors(nil) != nil {
		t.Error("no error gave failures")
	}
}
