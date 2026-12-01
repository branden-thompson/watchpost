package frame

// window.go — the floating window's chrome both surfaces and the map draw by
// (0.19.6 design MS-3): the frame's insets, the panel's frame and the air
// inside it, a window's row budget and its wrap, and the scroll rail's width.

import (
	"strings"

	"github.com/branden-thompson/watchpost/platform/render"
)

// The frame's top padding (UAT 10.3), which BottomInset mirrors.
const (
	TopInset    = 2
	BottomInset = 2
)

// PanelFrame is what the panel spends around a body that fits: its frame, 4.
// PanelSide is that chrome on ONE side — what the panel has already inset a
// body line by before the window adds anything of its own.
//
// DERIVED, and the ONE owner of it: no window restates its own `= 2` for this,
// which is the panel's number and not theirs to restate (D-1, red team
// 2026-09-05).
const (
	PanelFrame = 4
	PanelSide  = PanelFrame / 2
)

// ModalInset is the air between a floating window's border and its content, on
// BOTH sides (HUM LEAD: UAT 2026-08-28 for the left, 2026-09-05 for the right).
//
// ONE OWNER (D-1). Without it each window keeps its own margin or none, and
// nothing holds the right — so a window whose content happens to be short looks
// correct, and the same window with a real station name in it runs into the
// border.
const ModalInset = 3

// InsetModalLines puts a window's body inside its margins: ModalInset cells of
// air on the left, and WRAPPED — never cut — so no line reaches within
// ModalInset of the right.
//
// THE SINGLE OWNER IS A HELPER, NOT A CONSTANT (red team 2026-09-05). ModalInset
// alone cannot be one: windows that each do their own arithmetic against it, in
// the panel's coordinates rather than the body's, each get a different answer —
// 2, 3 or 4 cells — with the right-hand margin unenforced. The number is not the
// rule; APPLYING it is.
//
// content is the room between the two margins; the panel's own chrome
// (PanelSide) is already there, so this makes up only the difference. It is NOT
// a parameter: every caller would pass the same 2, which is the panel's number
// rather than any window's, and a knob nothing turns is one more thing that can
// be turned wrongly (P10-07).
//
// A blank line stays blank: there is nothing to inset, and padding it would
// make the window's air visible to anything measuring trailing space.
func InsetModalLines(lines []string, content int) []string {
	pad := strings.Repeat(" ", max(ModalInset-PanelSide, 0))
	out := make([]string, 0, len(lines))
	for _, l := range lines { // bounded by the body (P10-02)
		if strings.TrimSpace(l) == "" {
			out = append(out, l)
			continue
		}
		for _, w := range render.WrapLines([]string{strings.TrimLeft(l, " ")}, content) {
			out = append(out, pad+w)
		}
	}
	return out
}

// ProseWidth is the width this window's prose wraps to: the panel's RAIL
// budget, less the window's own inset.
//
// WRAPPED ONCE, AND WITH A MARGIN LEFT. Wrapping to the box width lets the panel
// wrap a second time three columns narrower, and at 80 columns the prose comes
// apart into orphan lines reading "a", "and", "correctly". Leaving the wrap to
// the panel costs the right margin — the panel wraps to its border, and every
// other window in the app clears it by three. Wrapping to the
// NARROWER of the two budgets does both: the panel's wrap is then a no-op, and
// on a frame with no scroll rail the text is three cells short of what it could
// be, which is invisible.
func ProseWidth(o render.Opts, box int) int {
	return max(min(o.Width, box)-7-(ModalInset-PanelSide), 8)
}

// ModalRows is that budget at a height, the map's window or another's, for
// the Dashboard and the map alike (0.19.6 A-31: the map derives its sizes).
func ModalRows(height int, flush bool) int {
	if flush {
		return FlushRows(height) // D-194: the Map window runs from the top inset to the bottom one
	}
	return max(5, height-12)
}

// FlushRows is the Map window's body budget at a terminal's height
// (D-194): every row between the frame's top and bottom insets but its two
// borders; never fewer than five. The window's height, the map's rows and the
// notes' collapse (D-159) all read it.
func FlushRows(height int) int {
	return max(5, height-TopInset-BottomInset-2)
}

// WrapModalRows is that wrap for a window rows high, the map's flush or
// another's inset, for the Dashboard and the map alike.
func WrapModalRows(lines []string, w int, flush bool, rows int) ([]string, int) {
	used := 4 // the two borders and the panel's inset
	if flush {
		used = 2 // the map window is flush: its borders alone (UAT-1 U1-27)
	}
	if full := render.WrapLines(lines, w-used); len(full) <= rows {
		return full, w - used
	}
	return render.WrapLines(lines, w-used-ModalRailCols), w - used - ModalRailCols
}

// ModalRailCols are the columns a scrolling window's rail takes from its
// text (wrapModalAt).
const ModalRailCols = 3

// tabMinLeft is the least of the frame's top edge a tab leaves to the
// window's title.
const tabMinLeft = 12

// TitleChrome is the top edge around a window's title up to the tab: the
// corner and its rule before the title, a space and a rule after it.
const TitleChrome = 6

// TabCol is the column a badge's tab opens at on a window's frame.
func TabCol(rows []string, words string) int {
	if len(rows) == 0 {
		return 0
	}
	return render.Width(rows[0]) - render.Width(words) - 2
}

// WithTab joins a badge to a window's frame as a tab on its top right
// (D-120): the frame's top edge opens into it, its words on the first row
// against the frame's right side, and its bottom edge closes into that side.
// As wide as its words; where the window is too narrow to leave its title
// room, the frame is left as it is.
func WithTab(rows []string, words string, g render.BoxGlyphs) []string {
	w := render.Width(words)
	if len(rows) < 3 || w == 0 {
		return rows
	}
	col := TabCol(rows, words)
	if col < tabMinLeft {
		return rows
	}
	return SpliceBox(rows, []string{g.T, g.Rail + words, g.BL + strings.Repeat(g.Rule, w) + g.R}, 0, col)
}

// SpliceBox lays a box over lines with its top-left cell at (row, col). Rows
// past the lines are not drawn: the box is cut, the map never grows.
func SpliceBox(lines, box []string, row, col int) []string {
	out := append([]string(nil), lines...)
	for i, b := range box {
		if r := row + i; r >= 0 && r < len(out) {
			out[r] = render.SpliceCells(out[r], b, col)
		}
	}
	return out
}
