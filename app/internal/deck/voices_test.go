package deck

// The voices (voices.go): the preview an audition plays.

import "testing"

// TestAPreviewIsRefusedWhileTheStationHoldsTheAir is 0.19.5 Q2.13 (RN's minor
// list, D-91): an audition mixes into the output, which on the console is the
// station's, so it is refused and the chooser says why.
func TestAPreviewIsRefusedWhileTheStationHoldsTheAir(t *testing.T) {
	var said []string
	d := &radioDeck{air: func() bool { return false }, note: func(s string) { said = append(said, s) }}
	d.PreviewVoice("Samantha")
	if len(said) != 1 || said[0] != "preview is unavailable while the station holds the air" {
		t.Errorf("a preview with the station on the air says %q", said)
	}
}
