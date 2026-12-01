package controls

// chips.go — the ←→ chips a picker and a toggle are operated by (D-147): the
// cells, the blink a press makes, and when a blink ends.

import (
	"time"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/render"
)

// ToggleCell draws a two-state control as `[←] STATE [→]` — the same chips as a
// voice picker, because it is the same gesture, and the STATE rather than a box.
//
// A checkbox makes a listener combine two things to know an answer: the box's
// tick and the group's mode. The state word answers it outright, which is what
// the group is for.
func ToggleCell(state string, c ArrowChips, flash Flash) string {
	left, right := c.Pick(flash)
	return left + " " + render.PadTo(state, ToggleStateW) + " " + right
}

// ArrowChips are the ←→ key caps, rendered ONCE per frame and shared by every
// row that draws them.
//
// Thirteen controls draw two chips each, and a chip is a styled span: building
// twenty-six of them per frame — twenty-four of which are byte-identical —
// would be the single largest thing this window allocates. The flashed pair is
// still built per press, which is one chip on one row.
type ArrowChips struct{ left, right, litLeft, litRight string }

func NewArrowChips(o render.Opts) ArrowChips {
	return ArrowChips{
		left: o.KeyCap("←"), right: o.KeyCap("→"),
		litLeft: o.KeyCapInverted("←"), litRight: o.KeyCapInverted("→"),
	}
}

func (c ArrowChips) Pick(flash Flash) (left, right string) {
	switch flash {
	case FlashLeft:
		return c.litLeft, c.right
	case FlashRight:
		return c.left, c.litRight
	}
	return c.left, c.right
}

// ToggleStateW holds the widest state word, so a column of toggles lines up.
const ToggleStateW = 7 // "Enabled"

// PickerCell draws a voice picker as `[←] <name> [→]` — key chips, not the
// mock's `│ <name> │ ▾ │` dropdown.
//
// The mock draws a dropdown as though a sub-panel opens. None does: `←→`
// cycle the list in place. A control that LOOKS like a dropdown and
// is not is a promise the window cannot keep, and the chips say exactly which
// keys move it — the same shape as the player's volume control, which is the
// other place in the app where two keys step through a value in place.
//
// The name is padded to PickerNameW so a column of pickers lines up, and
// truncated there when it is too long — the full name goes in the row's note
// (Task 4.6), never lost. PlainLine here, once: a voice name can come from a
// hand-edited config, and this is the one place it is drawn (NFR-6).
func PickerCell(name string, c ArrowChips, flash Flash) string {
	// The press acknowledgement is an INVERSION, not a colour.
	//
	// The volume's chips blink green up and red down because those directions
	// mean something and either can be at its end. A voice list WRAPS: neither
	// direction is more than the other and neither can be exhausted, so a
	// colour would be saying something untrue. An inversion says only "that
	// landed" — and reads the same on a light terminal as a dark one, because
	// it swaps whatever the chip's own colours already are.
	return PickerCellW(name, c, flash, PickerNameW)
}

// PickerCellW is PickerCell at a stated width. The voice pickers all want the
// same wide cell so their chips line up down the column; a picker whose values
// are SHORT (a duration, say) wants a cell its values fit, because a cell
// sized for "Samantha (Enhanced)" carrying "30s" is eleven columns of nothing
// — and eleven columns is the difference between the window fitting in two
// balanced columns at 133 and needing a scroll rail.
func PickerCellW(name string, c ArrowChips, flash Flash, w int) string {
	left, right := c.Pick(flash)
	return left + " " + render.PadTo(render.TruncateCells(render.PlainLine(name), w), w) + " " + right
}

// Flash is which chip is blinking on a picker.
type Flash int

const (
	FlashNone Flash = iota
	FlashLeft
	FlashRight
)

// PickerNameW is the picker's name column: "System Voice" plus room for the
// longer catalogue names without widening the window.
const PickerNameW = 17

// FlashDur is how long a press's blink lasts, matching the volume chips'
// 350 ms (UAT 41).
const FlashDur = 350 * time.Millisecond

// steadyMark is how long a pressed chip stays marked under Reduce motion:
// until the next key clears it, which comes long before this.
const steadyMark = 24 * time.Hour

// MarkEnds is when a pressed chip's acknowledgement ends, on a model's clock
// (the kit's ClockOf): after the blink, or under Reduce motion at the next
// key. The Dashboard and the map alike.
func MarkEnds(now func() time.Time, reduce bool) time.Time {
	if reduce {
		return frame.ClockOf(now).Add(steadyMark)
	}
	return frame.ClockOf(now).Add(FlashDur)
}
