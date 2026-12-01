package mapview

// map_parts.go — the map window's parts, each drawn one way whatever the
// mode (0.18.0 D-103, the HUM LEAD's "consolidated into re-usable
// components"): the chip box over the map, the badge a tab on its frame's
// upper right (D-120), and the scrubber under it. The modes hand them their words; nothing here knows
// radar from forecast.

import (
	"strings"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/render"
)

// chipBox is a one-line chip in a box over the map: the edge chip that names
// the region beyond (0.18.0 D-81) and the mode's (D-103).
func chipBox(text string) []string {
	w := render.Width(text) + 2
	return []string{"┌" + strings.Repeat("─", w) + "┐", "│ " + text + " │", "└" + strings.Repeat("─", w) + "┘"}
}

// ChipKnown reports whether a source has a chip of its own, so the app can
// hold every source it names to one (0.18.0 D-134): the kit's chips' (frame.ChipKnown).
func ChipKnown(name string) bool { return frame.HasChip(name) }

// chipDimmed is a chip whose source fed nothing shown: its words in the
// muted tone the app dims with (0.18.0 D-143), on no ground (0.19.0 D-168), and in
// brackets, the width of a lit chip, so it reads dimmed without colour too
// (AX-12).
func chipDimmed(face string) string {
	return render.Tint(" ("+face+") ", render.Tok(render.TableMuted))
}

// mapBadge is the badge's words, in either mode (0.18.0 D-92, U2-19), on one line
// (D-120): a title, a source chip and a moment, each where there is one.
func mapBadge(title, chip, moment string) string {
	var parts []string
	for _, p := range []string{title, chip, moment} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return " " + strings.Join(parts, "  ") + " "
}

// scrubAlign is where a label under the scrubber sits against its point.
type scrubAlign uint8

const (
	alignCentre scrubAlign = iota
	alignLeft
	alignRight
)

// scrubLabel is a word under the scrubber at a point along it, from 0 at its
// start to 1 at its end.
type scrubLabel struct {
	text  string
	at    float64
	align scrubAlign
}

// scrubber is a timeline the listener steps along (0.18.0 D-86, D-94): where the
// cursor is, the ticks on the bar, the words over the cursor and under the
// bar. Radar's loop and Forecast mode's steps are both one.
type scrubber struct {
	cursor float64
	ticks  []float64
	above  string
	below  []scrubLabel
}

// draw is the scrubber's three rows at a width: the words over the cursor;
// the bar between the step keys' chips, its ticks and its cursor; the words
// under it. Too narrow for a bar of ten cells, three blank rows.
func (mm MapModel) draw(s scrubber, width int, e MapEnv) []string {
	o := e.Opts
	arrow := strings.NewReplacer("shift+left", "shift+←", "shift+right", "shift+→") // the sketch's faces (0.18.0 D-86)
	if o.ASCII {
		arrow = strings.NewReplacer()
	}
	back, on := o.KeyCap(arrow.Replace(mm.firstKey(actMapBack))), o.KeyCap(arrow.Replace(mm.firstKey(actMapOn)))
	lead := render.Width(back) + 1
	bar := width - lead - render.Width(on) - 1 - 2 // the two end marks
	if bar < 10 {
		return []string{"", "", ""}
	}
	at := func(frac float64) int { return min(max(int(frac*float64(bar-1)+0.5), 0), bar-1) }
	cells := []rune(strings.Repeat("─", bar))
	for _, t := range s.ticks {
		cells[at(t)] = '┼'
	}
	cur := at(s.cursor)
	cells[cur] = '█'
	above := newPlacer(width)
	above.centre(s.above, lead+1+cur)
	below := newPlacer(width)
	for _, l := range s.below {
		col := lead + 1 + at(l.at)
		switch l.align {
		case alignLeft:
			below.left(l.text, col-1)
		case alignRight:
			below.right(l.text, col+1)
		default:
			below.centre(l.text, col)
		}
	}
	return []string{above.String(), back + " ├" + string(cells) + "┤ " + on, below.String()}
}
