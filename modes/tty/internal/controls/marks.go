package controls

// marks.go — the marks a row is read by (0.14.0 P4 Task 4.4, D-147): the
// list-focus mark and label, the support grey, the checkbox and the radio.

import "github.com/branden-thompson/watchpost/platform/render"

// Mark and Label are the shared list-focus pattern
// (platform/render/list.go), which is also where the reason it differs from the
// dashboard table's focus is written down.
func Mark(o render.Opts, focused bool) string { return o.ListMark(focused) }

func Label(text string, focused bool) string { return render.ListLabel(text, focused) }

// Support is the grey a note beside a VALUE reads in.
//
// QUESTIONS READ WHITE, SUPPORT GREY (UAT 111.5), and this is the one note that
// does not get its own support LINE: "(following your default location)" is
// about the value it follows, so it sits on the value's row and takes the
// support tone to say it is an explanation rather than part of the answer.
func Support(text string) string { return render.Tint(text, render.Tok(render.TableMuted)) }

// CheckMark is a checkbox: [✔] ticked, [ ] not.
//
// A TICK, not an ✘ or an x. These boxes say "this class IS muted" and "this
// report HAS its own correspondent" — they enable a thing. An x reads as
// crossing something out, which inverts the metaphor exactly where the two
// groups are least alike: one silences, the other assigns (HUM LEAD, UAT
// 2026-08-30).
//
// The mark carries the state without colour (R-12a), and it goes through the
// glyph set so --ascii has its own form.
func CheckMark(o render.Opts, ticked bool) string {
	if !ticked {
		return "[ ]"
	}
	return "[" + o.Glyphs().OK + "]"
}

// RadioMark is a radio-button glyph: ● selected / ○ not (or * / o under
// --ascii) — the mark carries the choice without colour (R-12a).
func RadioMark(selected, ascii bool) string {
	switch {
	case selected && ascii:
		return "*"
	case selected:
		return "●"
	case ascii:
		return "o"
	default:
		return "○"
	}
}

// Row is one Settings row: its mark, its label padded to its group's label
// width so the group's cells line up (HUM LEAD, 2026-09-30), and its cell.
func Row(o render.Opts, focused bool, label string, labelW int, cell string) string {
	return "  " + Mark(o, focused) + Label(render.PadTo(label, labelW), focused) + "  " + cell
}
