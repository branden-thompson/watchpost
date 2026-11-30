package app

import (
	"testing"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
)

// NO TEST WRITES THE DEVELOPER'S CONFIG OR STATE: apptest.Main gives the run
// directories of its own (D-214, D-218), the ground every package under app
// stands on (0.19.6 TG-3). The platform seam is the deck's, and so is the
// TestMain that runs its suite as another platform (0.19.6 D-24).
func TestMain(m *testing.M) {
	apptest.Main(m)
}
