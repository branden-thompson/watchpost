package deck

import (
	"sync"
	"testing"
)

// TestARunWithNoDeckStarts is C-6's split of RunDashboard: WireRadio builds no
// player when one cannot be built, and attaching then tells it nothing -
// where its clock and air were set without asking - while the severe index is
// built all the same.
func TestARunWithNoDeckStarts(t *testing.T) {
	dk := &Deck{mu: &sync.Mutex{}}
	dk.Attach(nil)
	if dk.player != nil || dk.severe == nil {
		t.Errorf("with no player, the deck holds player %v and severe index %v", dk.player, dk.severe)
	}
}
