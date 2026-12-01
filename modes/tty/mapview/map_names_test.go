package mapview

// map_names_test.go — 0.18.0 F-205 AX-6 and AX-9 (0.19.0 FR-7.4; D-365, A-107 (8)): every
// map control says its state, the description has one name, and the line
// that cuts it short names the remedy.

import (
	"strings"
	"testing"

	tuimaps "github.com/branden-thompson/go-tuimaps"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
)

// TestEveryMapControlSaysItsState is AX-6: the Description chip says
// whether its box is open, every chip's state is whole on the smallest
// window, and the region row says which region the map is bound to.
func TestEveryMapControlSaysItsState(t *testing.T) {
	chips := func(d host) string { return ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())) }
	for _, size := range [][2]int{{133, 44}, {80, 24}} {
		d := openMap(t, hostConfig{}, size[0], size[1])
		for _, want := range []string{"A] Description Off", "R] Radar On", "P] Propagation Off", "O] Overlays"} {
			if !strings.Contains(chips(d), want) {
				t.Errorf("%dx%d: on opening the chips %q do not say %q", size[0], size[1], chips(d), want)
			}
		}
		if got := chips(pressCode(d, 'A', "A")); !strings.Contains(got, "A] Description On") {
			t.Errorf("%dx%d: with the box open the chips say %q", size[0], size[1], got)
		}
	}
	d := openMap(t, hostConfig{}, 133, 44)
	row := ttytest.StripANSI(d.mapModel.regionsRow(200, d.mapEnv()))
	if strings.Count(row, "(shown)") != 1 || !strings.Contains(row, "CONT. US (shown)") {
		t.Errorf("the region row does not say the region shown once, after CONT. US: %q", row)
	}
	if row := ttytest.StripANSI(d.mapModel.regionsRow(60, d.mapEnv())); !strings.Contains(row, "(shown)") {
		t.Errorf("the short region row drops the region shown: %q", row)
	}
}

// TestTheDescriptionHasOneName is AX-9 (0.19.0 D-365): the box, its chip, its key's
// help, Help and Settings all call the text "Description"; the Settings
// choice says the box waits for A.
func TestTheDescriptionHasOneName(t *testing.T) {
	d := pressCode(openMap(t, hostConfig{}, 133, 44), 'A', "A")
	if lines := strings.Split(bodyText(d), "\n"); !strings.Contains(lines[0], "Description") {
		t.Errorf("the box's title is %q", lines[0])
	}
	if got := d.mapModel.mapKeys[actMapAlerts].Help; got != "Description" {
		t.Errorf("A's help is %q", got)
	}
	help := ""
	for _, r := range MapHelpRows(d.mapModel.mapKeys, false) {
		help += r.Keys + " " + r.Help + "\n"
	}
	if !strings.Contains(help, "A Description") {
		t.Errorf("Help does not name A's text Description:\n%s", help)
	}
	all := bodyText(d) + ttytest.StripANSI(d.mapModel.mapStatusLine(d.mapEnv())) + help
	for _, other := range []string{"Area Alerts", "A Alerts"} {
		if strings.Contains(all, other) {
			t.Errorf("the text is still called %q", other)
		}
	}
	if got := mapDescWith.Label(); got != "With the map, on A" {
		t.Errorf("the Setting's choice is %q", got)
	}
}

// TestTheOverflowLineNamesItsRemedy is AX-9 (0.19.0 D-365): a description longer
// than the box ends with a line naming where the whole text is.
func TestTheOverflowLineNamesItsRemedy(t *testing.T) {
	d := openMap(t, hostConfig{}, 133, 44)
	box := d.mapModel.descriptionBox(tuimaps.Size{Cols: 40, Rows: 6}, d.mapEnv())
	text := strings.Join(strings.Fields(strings.NewReplacer("│", " ", "┌", " ", "┐", " ", "└", " ", "┘", " ", "─", " ").Replace(ttytest.StripANSI(strings.Join(box, "\n")))), " ") // the box's words, its wrapping undone
	if !strings.Contains(text, "the rest: Settings, Maps, Description, Instead of the map") {
		t.Errorf("the cut box does not name its remedy:\n%s", text)
	}
}

// TestTheOutlineDigitsAreKeyed is AX-8 (0.19.0 A-107 (9)): while the picture draws
// an alert's outline with its severity digit, a badge under the map keys
// each digit drawn to its word; that Help keys them all is
// TestHelpKeysTheOutlineDigits's (0.19.6 D-22).
func TestTheOutlineDigitsAreKeyed(t *testing.T) {
	d := openMap(t, hostConfig{}, 133, 44)
	badges := ttytest.StripANSI(strings.Join(d.mapModel.badgeRows(200, d.mapEnv()), "\n"))
	if !strings.Contains(badges, outlineKeyLabel) || !strings.Contains(badges, "3 severe") {
		t.Errorf("the badges do not key the severe outline's digit: %q", badges)
	}
	if strings.Contains(badges, "4 extreme") {
		t.Errorf("the key names a digit the map did not draw: %q", badges)
	}
	if instead := openMap(t, hostConfig{MapDescription: "instead"}, 133, 44); strings.Contains(ttytest.StripANSI(strings.Join(instead.mapModel.badgeRows(200, instead.mapEnv()), "\n")), outlineKeyLabel) {
		t.Error("without the picture the badges key digits nobody sees")
	}
}

// TestTheTitleAndTheDescriptionNameOneArea is 0.19.5 Q5.6 (DR-10): the map's
// title and its spoken description ask the area namer about the same view, so
// they hand it the same width and name the same area.
func TestTheTitleAndTheDescriptionNameOneArea(t *testing.T) {
	var widths []float64
	namer := func(_ tuimaps.LonLat, widthKm float64) string {
		widths = append(widths, widthKm)
		return "Southern California"
	}
	d := openMap(t, hostConfig{Map: &Hooks{MapAreaName: namer}}, 133, 44)
	widths = nil
	_ = d.mapModel.mapTitleAt(d.mapModel.mapBodySize(d.mapEnv()), d.mapEnv())
	_ = d.mapModel.viewName(d.mapEnv())
	if len(widths) != 2 {
		t.Fatalf("the namer was asked %d time(s); want once by the title and once by the description", len(widths))
	}
	if widths[0] <= 0 || widths[0] != widths[1] {
		t.Errorf("the title asks about a view %.1f km wide and the description one %.1f km wide", widths[0], widths[1])
	}
}
