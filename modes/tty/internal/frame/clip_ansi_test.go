package frame

// clip_ansi_test.go — clipping must count CELLS, not bytes.
//
// `CenterText`'s clip MUST SKIP THE ESCAPE, not measure it. Walking runes and calling
// render.Width per rune, a lone \x1b is 0 but '[', '1' and 'm' each measure 1 —
// so every bold span costs eight phantom cells. Text that fits is cut anyway, and
// the cut lands mid-escape, leaving the SGR unterminated so the weight bleeds
// into whatever follows.
//
// IT IS 0.16.0 D-138's DEFECT ONE FUNCTION LATER. `CenterText` takes the clip
// branch whenever the text measures at least the width — exactly what
// `WrapText` produces on a full line — so a clip that charges escapes cuts the
// held-hazard band's tail at the widths where it fits most tightly, which a
// sample of a few widths can miss. The sweep over every width is the
// console's broadcaster_heldband_test.go's (modes/tty/console).

import (
	"strings"
	"testing"

	"github.com/branden-thompson/watchpost/modes/tty/internal/ttytest"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/third_party/go-studs/rendering"
)

func TestClippingCountsCellsAndNotEscapeBytes(t *testing.T) {
	rendering.SetColorEnabledForTest(true)
	t.Cleanup(func() { rendering.SetColorEnabledForTest(false) })

	// TWELVE VISIBLE CELLS, wearing a bold span in the middle.
	text := "ab " + render.Bold("HAZARD") + " cd"
	if got := render.Width(ttytest.StripANSI(text)); got != 12 {
		t.Fatalf("fixture is %d cells, expected 12", got)
	}
	// A WIDTH THAT FITS IT EXACTLY must lose nothing.
	if got := ttytest.StripANSI(CenterText(text, 12)); got != "ab HAZARD cd" {
		t.Errorf("clipping at the exact width dropped visible text: %q", got)
	}
	// AND A NARROWER ONE must keep exactly that many cells — not fewer because
	// the escapes were charged against the budget.
	for _, w := range []int{4, 8, 11} {
		if got := render.Width(ttytest.StripANSI(CenterText(text, w))); got != w {
			t.Errorf("clipping to %d kept %d visible cells", w, got)
		}
	}
}

// AND THE STYLING IS CLOSED. A cut that lands inside or after an open span must
// not leave the weight running into the rest of the frame.
func TestClippingNeverLeavesTheStylingOpen(t *testing.T) {
	rendering.SetColorEnabledForTest(true)
	t.Cleanup(func() { rendering.SetColorEnabledForTest(false) })

	text := "ab " + render.Bold("HAZARD") + " cd"
	for w := 1; w <= 12; w++ {
		got := CenterText(text, w)
		if strings.Count(got, "\x1b[1m") > strings.Count(got, "\x1b[0m") {
			t.Errorf("clipping to %d left the bold open: %q", w, got)
		}
	}
}
