package mapview

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	tuimaps "github.com/branden-thompson/go-tuimaps"
)

// map_radar_swap_test.go — 0.18.0 UAT-2 U2-59: a zoom that changes the radar's boxes
// keeps the radar on the map. The lower 48 is one box when the view is wide
// and up to four closer boxes when it is narrow, so a zoom across that line
// hands in loops under new ids and takes the old ones off.

// overBudget is the "N over its image budget" a refused hand-in says.
var overBudget = regexp.MustCompile(`([\d,]+) over its image budget`)

// renamed is the answer's loops under the ids of other boxes, and frames
// times as many frames: what a zoom across the wide line brings.
func renamed(r MapRadar, box string, frames int) MapRadar {
	out := r
	out.Overlays = nil
	for _, o := range r.Overlays {
		img := *o.Image
		for range frames - 1 {
			img.Frames = append(img.Frames, o.Image.Frames...)
		}
		o.Image, o.ID = &img, RadarLayer+"/"+box
		out.Overlays = append(out.Overlays, o)
	}
	return out
}

// budgetForOne sets the map's image budget to what it holds now plus the
// next loop, less one byte: the held loop fits, and the held loop and the
// next one together do not. The library says by how much a hand-in goes
// over, so the figure is read from a refusal made at a budget of one.
func budgetForOne(t *testing.T, d host, next tuimaps.Overlay) {
	t.Helper()
	var err error
	d.mapModel.mapPane.call("SetImageBudget", func() { _ = d.mapModel.mapPane.m.SetImageBudget(1) })
	d.mapModel.mapPane.call("Set", func() { _, err = d.mapModel.mapPane.m.Set(next) })
	if err == nil {
		t.Fatal("a budget of one byte took a loop; the probe measures nothing")
	}
	m := overBudget.FindStringSubmatch(err.Error())
	if m == nil {
		t.Fatalf("the refusal does not say by how much: %v", err)
	}
	n, perr := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
	if perr != nil {
		t.Fatal(perr)
	}
	d.mapModel.mapPane.call("SetImageBudget", func() { _ = d.mapModel.mapPane.m.SetImageBudget(int64(n)) })
}

// TestAZoomAcrossTheBoxesKeepsTheRadar is 0.18.0 U2-59: the closer boxes' loops are
// taken in although the budget cannot hold them beside the loops they
// replace, because the replaced loops go first. Taking the new ones in
// first refuses them, and with nothing of theirs held before, the radar
// leaves the map.
func TestAZoomAcrossTheBoxesKeepsTheRadar(t *testing.T) {
	var asked, problems []string
	d := openRadarMap(t, "MRMS", &asked)
	ownHooks(&d).MapProblem = func(p string) { problems = append(problems, p) }
	var frames []MapFrame
	ownHooks(&d).MapFrame = func(f MapFrame) { frames = append(frames, f) }
	r := renamed(radarFeed(t, "MRMS", &asked)(context.Background(), d.mapModel.mapAsk(d.mapEnv())), "us-b", 1)
	budgetForOne(t, d, r.Overlays[0])

	m := d
	var cmd tea.Cmd
	m.mapModel, cmd = d.mapModel.applyMapRadar(mapRadarMsg{radar: r, region: d.mapModel.mapPane.region.Name}, d.mapEnv())
	d = settleRadar(t, m, cmd)
	if _, ok := d.mapModel.mapPane.radarGiven[RadarLayer+"/us-b"]; !ok || len(d.mapModel.mapPane.radarGiven) != 1 {
		t.Errorf("the radar holds %v; want the closer box's loop alone", d.mapModel.radarGivenIDs())
	}
	if st := d.mapModel.mapPane.m.Loop(); st.Count == 0 {
		t.Error("the map draws no loop after the zoom")
	}
	// The recorder says which boxes a frame was drawn from, which is how
	// 0.18.0 U2-59 is seen in a live run.
	if len(frames) == 0 || strings.Join(frames[len(frames)-1].Radar, ",") != RadarLayer+"/us-b" {
		t.Errorf("the last frame recorded is drawn from %v; want the closer box's loop", lastRadar(frames))
	}
	if d.mapModel.radarChipText(d.mapEnv()) == "" || len(problems) != 0 {
		t.Errorf("the chip reads %q and the diagnostics %q; want the source and no refusal", d.mapModel.radarChipText(d.mapEnv()), problems)
	}
}

// TestARefusedSwapKeepsTheLoopsItHad is 0.18.0 U2-59's other half: where the new
// loops do not fit even alone, the loops the map had are put back, so the
// listener keeps the coarser radar rather than none - and the refusal is the
// diagnostics' (D-124).
func TestARefusedSwapKeepsTheLoopsItHad(t *testing.T) {
	var asked, problems []string
	d := openRadarMap(t, "MRMS", &asked)
	ownHooks(&d).MapProblem = func(p string) { problems = append(problems, p) }
	var frames []MapFrame
	ownHooks(&d).MapFrame = func(f MapFrame) { frames = append(frames, f) }
	feed := radarFeed(t, "MRMS", &asked)(context.Background(), d.mapModel.mapAsk(d.mapEnv()))
	budgetForOne(t, d, renamed(feed, "us-b", 1).Overlays[0])
	big := renamed(feed, "us-b", 3) // three times the frames: over the budget alone

	m := d
	var cmd tea.Cmd
	m.mapModel, cmd = d.mapModel.applyMapRadar(mapRadarMsg{radar: big, region: d.mapModel.mapPane.region.Name}, d.mapEnv())
	d = settleRadar(t, m, cmd)
	if _, ok := d.mapModel.mapPane.radarGiven[RadarLayer+"/us-a"]; !ok || len(d.mapModel.mapPane.radarGiven) != 1 {
		t.Errorf("the radar holds %v; want the loop it had, put back", d.mapModel.radarGivenIDs())
	}
	if st := d.mapModel.mapPane.m.Loop(); st.Count == 0 {
		t.Error("the map draws no loop: the one it had was lost")
	}
	if d.mapModel.radarChipText(d.mapEnv()) == "" {
		t.Error("the chip went with the refused loops; the loop it had is still drawn")
	}
	if len(problems) != 1 || !strings.HasPrefix(problems[0], "Radar") {
		t.Errorf("the diagnostics were told %q; want the one refusal", problems)
	}
	// The recorder keeps the refusal between the frames it fell between,
	// and each loop's frames and gaps, which is how a live run tells a
	// refused loop from a cancelled one (0.18.0 U2-59, U2-60).
	said, counts := false, map[string]string(nil)
	for _, f := range frames {
		said = said || strings.HasPrefix(f.Problem, "Radar")
		if f.Problem == "" {
			counts = f.RadarFrames
		}
	}
	if !said {
		t.Error("the recorder has no record of the refusal")
	}
	if counts[RadarLayer+"/us-a"] != "12/0" {
		t.Errorf("the last frame records the loops' frames as %v; want the loop put back, 12 frames and no gaps", counts)
	}
}

// lastRadar is the radar loops the last frame recorded names, or none.
func lastRadar(frames []MapFrame) []string {
	if len(frames) == 0 {
		return nil
	}
	return frames[len(frames)-1].Radar
}
