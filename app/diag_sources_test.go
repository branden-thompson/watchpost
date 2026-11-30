package app

import (
	"testing"

	"github.com/branden-thompson/watchpost/domains/fire"
	"github.com/branden-thompson/watchpost/domains/fire/firms"
	"github.com/branden-thompson/watchpost/domains/fire/hms"
	"github.com/branden-thompson/watchpost/domains/fire/wfigs"
	"github.com/branden-thompson/watchpost/domains/seismic"
	"github.com/branden-thompson/watchpost/domains/seismic/usgs"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

// TestDiagnosticsFindsEachFireAndQuakeSource is 0.19.5 Q2.13 (RN's minor list):
// the Diagnostics window reads each fire and quake provider by its type, and a
// provider the switch dropped would blank its line there.
func TestDiagnosticsFindsEachFireAndQuakeSource(t *testing.T) {
	lp := &livePipelines{providerFamilies: providerFamilies{
		fire:    []snapshot.Provider{hms.New(nil, "", fire.Rules{}), wfigs.New(nil, "", fire.Rules{}), firms.New(nil, "", "", fire.Rules{})},
		seismic: []snapshot.Provider{usgs.New(nil, "", seismic.Rules{})},
	}}
	src := lp.sources()
	for name, found := range map[string]bool{"HMS": src.hms != nil, "WFIGS": src.wfigs != nil, "FIRMS": src.firms != nil, "USGS": src.usgs != nil} {
		if !found {
			t.Errorf("Diagnostics does not find the %s provider", name)
		}
	}
}
