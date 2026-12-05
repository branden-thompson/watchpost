package deck

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/branden-thompson/watchpost/app/internal/apptest"
	"github.com/branden-thompson/watchpost/domains/temperature"
	"github.com/branden-thompson/watchpost/modes/tty"
	"github.com/branden-thompson/watchpost/platform/config"
)

// THE RADIO PANEL'S CHOICES SURVIVE A RESTART (0.18.0 D-214): what the panel saves is
// written to the file and read back as the panel opens - a muted volume, zero,
// kept as zero and not the default.
func TestTheRadioPanelsChoicesSurviveARestart(t *testing.T) {
	for _, want := range []tty.RadioPrefs{{Volume: 30, Repeat: tty.RepeatWatchlist, Viz: true}, {Volume: 0, Repeat: tty.RepeatOne}} {
		apptest.WithConfigFile(t)
		if err := saveRadioPrefs(want); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load()
		if err != nil {
			t.Fatal(err)
		}
		if got := radioPrefsFrom(cfg); got != want {
			t.Errorf("the panel opens on %+v; it saved %+v", got, want)
		}
	}
	if got := radioPrefsFrom(config.Config{}); got.Volume != 55 || got.Repeat != tty.RepeatOff || got.Viz {
		t.Errorf("with nothing kept the panel opens on %+v; want 55, Off, no visualizer", got)
	}
}

// THE RELAY'S PACING AND LANGUAGE SURVIVE A RESTART (0.18.0 D-214): Settings' choice
// is written to the file as well as handed to the deck, and the deck is given
// it at the next launch.
func TestTheRelaysPacingAndLanguageSurviveARestart(t *testing.T) {
	apptest.WithConfigFile(t)
	dk := &Deck{mu: &sync.Mutex{}}
	dk.setRelayDwell()(10 * time.Minute)
	dk.setRelayLang()("es")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	dwell, lang := relayPrefsFrom(cfg)
	if dwell != 10*time.Minute || lang != "es" {
		t.Errorf("the next launch's relay is %v, %q; it saved 10m, es", dwell, lang)
	}
}

// NO TEST WRITES THE DEVELOPER'S CONFIG: the package's TestMain points the
// config at a directory of the run's own, so a setter that keeps a preference
// never reaches the real file.
func TestNoTestWritesTheDevelopersConfig(t *testing.T) {
	path, err := config.Path()
	if err != nil {
		t.Fatal(err)
	}
	home, _ := os.UserHomeDir()
	if home != "" && strings.HasPrefix(path, home) {
		t.Errorf("the config is %s, under the home directory: a test that keeps a preference writes the real file", path)
	}
	for _, state := range []string{temperature.DefaultQuotaState(), config.StatePath("propagation-throttle.json")} {
		if home != "" && strings.HasPrefix(state, home) {
			t.Errorf("the state is %s, under the home directory: a test that holds a quota, learns land or keeps GIRO's throttle writes the real files", state)
		}
	}
}

// THE KEPT RADIO REACHES THE DECK AND THE PANEL AT LAUNCH: what the file holds
// is the deck's relay pacing and language and the panel's choices.
func TestTheKeptRadioReachesTheDeckAndThePanelAtLaunch(t *testing.T) {
	vol := 20
	cfg := config.Config{Radio: config.Radio{Volume: &vol, Repeat: "one", Visualizer: true, RelayDwell: "10m", RelayLang: "es"}}
	model, err := tty.NewDashboard(tty.Config{})
	if err != nil {
		t.Fatal(err)
	}
	deck := &radioDeck{}
	got := withKeptRadio(model, deck, cfg).RadioPrefs()
	if got != (tty.RadioPrefs{Volume: 20, Repeat: tty.RepeatOne, Viz: true}) {
		t.Errorf("the panel opens on %+v; the file holds 20, One, visualizer on", got)
	}
	if deck.relayDwell != 10*time.Minute || deck.relayLang != "es" {
		t.Errorf("the deck has %v, %q; the file holds 10m, es", deck.relayDwell, deck.relayLang)
	}
	// With no player, nothing takes the choices and the model goes on as it
	// was (0.19.6 D-145).
	if got := withKeptRadio(model, nil, cfg).RadioPrefs(); got != model.RadioPrefs() {
		t.Errorf("with no player the panel opens on %+v; want the model's own %+v", got, model.RadioPrefs())
	}
}

// TestTheRadiosSourceSurvivesARestart is the deck's half of
// TestTheOtherKeptSettingsSurviveARestart (0.18.0 D-214): [m]'s save writes the
// radio's source, and the next launch reads what was written.
func TestTheRadiosSourceSurvivesARestart(t *testing.T) {
	apptest.WithConfigFile(t)
	if err := saveRadioMode(tty.ModeRelay); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if tty.ParseRadioMode(cfg.Radio.Mode) != tty.ModeRelay {
		t.Errorf("the radio's source came back %q; it was saved relay", cfg.Radio.Mode)
	}
}
