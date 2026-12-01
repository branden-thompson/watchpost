package controls

// tone.go — what kind of thing a notice says (D-237), which its mark's colour
// tells.

import "github.com/branden-thompson/watchpost/platform/render"

// Tone is what kind of thing a notice says, which its mark's colour
// tells.
type Tone int

const (
	ToneInfo Tone = iota // a fact: a size, a rate, a place
	ToneWarn             // a cost to weigh before choosing
	ToneDone             // an action's outcome
	ToneFail             // an action that did not finish
)

// Code is the tone's colour; a fact keeps the window's own.
func (t Tone) Code() string {
	switch t {
	case ToneWarn:
		return render.Tok(render.AlertLabel)
	case ToneDone:
		return render.Tok(render.ProviderOK)
	case ToneFail:
		return render.Tok(render.AlertDanger)
	}
	return ""
}
