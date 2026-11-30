package mapdata

import (
	"testing"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
)

// NO TEST WRITES THE DEVELOPER'S CONFIG OR STATE: apptest.Main gives the run
// directories of its own (0.18.0 D-214, D-218), the ground every package under app
// stands on (0.19.6 TG-3).
func TestMain(m *testing.M) {
	apptest.Main(m)
}
