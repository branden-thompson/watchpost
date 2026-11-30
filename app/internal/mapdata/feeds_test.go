package mapdata

import (
	"testing"

	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/platform/config"
)

// TestTheMapDataIsNilSafeBeforeWiring is the map data's half of
// TestLivePipelinesAreNilSafeBeforeWiring: a root with no map data fills no
// map rows, counts nothing and has nothing to settle.
func TestTheMapDataIsNilSafeBeforeWiring(t *testing.T) {
	var fd *Feeds
	var c tty.Config
	fd.FillConfig(&c, config.Default(), nil)
	if c.Map != nil || c.SetHistory != nil {
		t.Error("no map data, yet the window is handed the map's hooks")
	}
	var st tty.Stats
	fd.FillStats(&st)
	if len(st.MapRequests.Hosts) != 0 || st.MapProblems != nil {
		t.Errorf("no map data, yet map rows: %+v", st)
	}
	if fd.PropagationWireBytes() != 0 || fd.TimingRecords() != nil {
		t.Error("no map data counts bytes or keeps timings")
	}
	fd.SettlePropagation()
}
