package tty

import (
	"testing"
	"unsafe"

	"github.com/branden-thompson/watchpost/modes/tty/console"
	"github.com/branden-thompson/watchpost/modes/tty/mapview"
)

// modelSizes are the models' sizes on a 64-bit platform at 0.19.6's BUILD
// close, so the release's gains hold (D-147, red team PH P-6); at DISCOVER
// (PB-2) Router was 7,136 bytes and Dashboard 6,584. Each is copied into and
// out of every call on a value receiver, and a field that moves by value into
// two places shows here first.
var modelSizes = map[string]uintptr{"Router": 7_032, "Dashboard": 6_480, "Broadcaster": 472, "mapModel": 3_440}

// TestTheModelsAreNoLarger is 0.19.6 D-28's "model sizes not larger": a batch
// that moves state may shrink a model and never grow one. A new sub-model
// joins the list in the batch that creates it, at its size there.
func TestTheModelsAreNoLarger(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("the sizes are a 64-bit platform's; every leg the gates run on is one")
	}
	for name, size := range map[string]uintptr{"Router": unsafe.Sizeof(Router{}), "Dashboard": unsafe.Sizeof(Dashboard{}), "Broadcaster": unsafe.Sizeof(console.Broadcaster{}), "mapModel": unsafe.Sizeof(mapview.Model{})} { // the models (P10-02)
		was := modelSizes[name]
		t.Logf("%s: %d bytes (at most %d)", name, size, was)
		if size > was {
			t.Errorf("%s is %d bytes, larger than its recorded %d: a model may not grow (0.19.6 D-28)", name, size, was)
		}
	}
}
