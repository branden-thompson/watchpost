package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/app/internal/deck"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/platform/config"
	"github.com/branden-thompson/watchpost/platform/render"
	"github.com/branden-thompson/watchpost/platform/snapshot"
)

func TestRestoreRecentKeepsTheSavedStackAboveTheSeeds(t *testing.T) {
	// UAT 96: the saved RECENT stack comes back on top in its saved order;
	// the seeds fill below; anything now a favourite drops out; duplicates
	// by zip collapse; the cap holds.
	ref := func(label, zip string) snapshot.LocationRef { return snapshot.LocationRef{Label: label, Zip: zip} }
	saved := []snapshot.LocationRef{ref("El Cajon, CA", "92020"), ref("Boise, ID", "83702"), ref("Oceanside, CA", "92057")}
	watch := []snapshot.LocationRef{ref("Oceanside, CA", "92057")}
	seeds := []snapshot.LocationRef{ref("New York, NY", "10001"), ref("Boise, ID", "83702"), ref("Chicago, IL", "60601"), ref("Houston, TX", "77002")}
	got := restoreRecent(saved, watch, seeds, 4)
	want := []string{"92020", "83702", "10001", "60601"}
	if len(got) != len(want) {
		t.Fatalf("got %d refs %v, want %v", len(got), got, want)
	}
	for i, zip := range want {
		if got[i].Zip != zip {
			t.Fatalf("position %d: got %s want %s (%v)", i, got[i].Zip, zip, got)
		}
	}
	if r := restoreRecent(nil, nil, seeds, 10); len(r) != 4 || r[0].Zip != "10001" {
		t.Fatalf("no history: the seeds alone, in order: %v", r)
	}
}

func TestCommitPersistsFavouritesAndTheRecentStack(t *testing.T) {
	// UAT 96: every commit writes both lists — favourites and the RECENT
	// stack, newest first — so a lookup survives quit and relaunch.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	seed := config.Default()
	seed.Locations = []config.Location{{Label: "Oceanside, CA", Zip: "92057", Lat: 33.24, Lon: -117.29}}
	if err := config.Save(seed); err != nil {
		t.Fatal(err)
	}
	lp := &livePipelines{} // no pipelines: persistence alone
	watch := []snapshot.LocationRef{{Label: "Oceanside, CA", Zip: "92057", Lat: 33.24, Lon: -117.29, TZ: "America/Los_Angeles"}}
	recent := []snapshot.LocationRef{{Label: "El Cajon, CA", Zip: "92020", Lat: 32.79, Lon: -116.96}, {Label: "Boise, ID", Zip: "83702", Lat: 43.62, Lon: -116.2}}
	if err := lp.commit(watch, recent); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Locations) != 1 || cfg.Locations[0].Zip != "92057" || cfg.Locations[0].Tag == "" {
		t.Fatalf("favourites persisted with a derived tag: %+v", cfg.Locations)
	}
	if len(cfg.Recent) != 2 || cfg.Recent[0].Zip != "92020" || cfg.Recent[1].Zip != "83702" || cfg.Recent[0].Label != "El Cajon, CA" {
		t.Fatalf("the recent stack persisted newest first: %+v", cfg.Recent)
	}
	if got := refsFromConfig(cfg.Recent); got[0].Zip != "92020" || got[0].Lat != 32.79 {
		t.Fatalf("round trip through the one conversion pair: %+v", got)
	}
}

func TestLoadUserThemesRegistersJSONFiles(t *testing.T) {
	// UAT 53: <config>/themes/<name>.json registers a theme (token overrides).
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Ocean.json"), []byte(`{"tokens": {"temp.hi": "39"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "broken.json"), []byte(`not json`), 0o644)
	loadUserThemes(dir)
	defer render.SetTheme(render.DefaultThemeName)
	if !render.SetTheme("Ocean") || render.Tok(render.TempHi) != "39" {
		t.Fatalf("user theme must register and resolve: %q", render.Tok(render.TempHi))
	}
	if render.SetTheme("broken") {
		t.Fatal("unreadable theme files must be skipped")
	}
}

// TestARunWithNoPlayerStillWatchesForReleases is the root's half of C-6's
// split: a run whose deck could build no player still starts its release
// watch.
func TestARunWithNoPlayerStillWatchesForReleases(t *testing.T) {
	lp := &livePipelines{}
	lp.deck = deck.New(deck.Config{Mu: &lp.mu})
	lp.attachDeck(context.Background(), nil, nil, false, "v0", time.Now())
	if lp.release == nil {
		t.Error("with no player, the run holds no release watch")
	}
}

func TestCurrentWatchIsALiveStableSnapshot(t *testing.T) {
	lp := &livePipelines{}
	lp.setWatch([]snapshot.LocationRef{{Label: "A"}})
	snap := lp.currentWatch()
	if len(snap) != 1 || snap[0].Label != "A" {
		t.Fatalf("currentWatch returns the set: %v", snap)
	}
	// A Commit-style replacement re-homes the tie; a prior read stays stable.
	lp.setWatch([]snapshot.LocationRef{{Label: "B"}})
	if snap[0].Label != "A" {
		t.Fatal("an earlier snapshot must not change under a later setWatch")
	}
	if lp.currentWatch()[0].Label != "B" {
		t.Fatal("currentWatch reflects the latest watchlist (live tie)")
	}
}

// TestTheMapIsClosedWhenTheProgramEnds is 0.18.0 W2.6's wiring: the model the
// program ends with has Observer's map closed, its workers joined; any other
// model is left alone.
func TestTheMapIsClosedWhenTheProgramEnds(t *testing.T) {
	closed := 0
	closeOnExit(closerFunc(func() { closed++ }))
	if closed != 1 {
		t.Errorf("the router's map was closed %d times", closed)
	}
	closeOnExit(nil) // a program that ended with no model
	var final tea.Model = tty.NewRouter(tty.Dashboard{})
	if _, ok := final.(interface{ CloseMap() }); !ok {
		t.Error("the model the program ends with cannot close the map")
	}
}

// closerFunc is a model that records the close.
type closerFunc func()

func (f closerFunc) CloseMap()                         { f() }
func (closerFunc) Init() tea.Cmd                       { return nil }
func (closerFunc) Update(tea.Msg) (tea.Model, tea.Cmd) { return nil, nil }
func (closerFunc) View() tea.View                      { return tea.NewView("") }
